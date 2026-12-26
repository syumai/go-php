package p26

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p20"
	"unsafe"
)

func Fn381(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, P, y, Q, R, z, g, au, b, av, aw, ax, ay, S, az, aA int32
	var T, aB, aC, aD, r, s, A, B, aE, aF, aG, U, aH, aI, aJ, V int32
	var W, aK, aL, X, aM, t, C, d, e, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, Z, a3, a4, a5, u, v int32
	var D, a6, E, a7, a8, a9, aa, ba, bb, bc, ab, ac, bd, be, F, bf int32
	var l, ad, n, ae, G, af, ag, H, h, bg, f, bh, bi, o, ah, I int32
	var ai, aj, J, i, bj, K, bk, p, bl, ak, al, bm, bn, bo, bp, bq int32
	var am, br, bs, bt, an, ao, bu, bv, ap, bw, w, L, bx, q, aq, N int32
	var ar, as, O, j, by, x, at int32
	var bz, bA, bB, bC int64
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 336 <= uint32(P-y) {
		goto h
	}
	Q = 352
	R = P - k
	if uint32(R) <= uint32(Q) {
		goto i
	}
	z = R
j:
	m.StepsLeft = c - 1
	g = Fn4978(m, z)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + z
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 352
	b = g + 16
k:
	base.MemoryCopy(m, b, l0, int32(332))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av & -129
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aw&128 != 0 {
		goto l
	}
	S = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	T = Fn4978(m, aA<<4)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = aC
	s = T
	A = aD << 4
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bA
	B = 16
	r = r + B
	s = s + B
	A = A - B
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 336
	b = y
	goto k
i:
	z = Q
	goto j
a:
	m.StepsLeft = c
	return 0
l:
	m.StepsLeft = c - 1
	ax = Fn4476(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = ax
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 157
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if aE&8 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	U = Fn4978(m, aF*24-aG<<2)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = aJ << 2
	W = aI*24 - V
	if W != 0 {
		goto o
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = U - aL<<2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = X
	C = aM * 24
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	e = Fn385(m, d, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aO == d {
		goto r
	}
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d == aP {
		goto t
	}
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d == aQ {
		goto v
	}
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d == aR {
		goto x
	}
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d == aS {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d == aT {
		goto B
	}
C:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d == aU {
		goto D
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d == aV {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if d == aW {
		goto H
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if d == aX {
		goto J
	}
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if d == aY {
		goto L
	}
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d == aZ {
		goto N
	}
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d == a0 {
		goto P
	}
Q:
	Y = 24
	t = t + Y
	C = C - Y
	goto q
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Z = Fn4978(m, a2<<4)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = a4
	v = Z
	D = a5 << 4
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = a6
	*(*int64)(unsafe.Add(a, uint32(v))) = bB
	E = 16
	u = u + E
	v = v + E
	D = D - E
	goto R
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryCopy(m, U, aK+V, W)
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if a7&8 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	aa = Fn4978(m, a8*24-a9<<2)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = bc << 2
	ac = bb*24 - ab
	if ac != 0 {
		goto S
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = aa - be<<2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = F
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == F+bf*24 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 40 <= uint32(ae-G) {
		goto V
	}
	af = 56
	ag = ae - n
	if uint32(ag) <= uint32(af) {
		goto W
	}
	H = ag
X:
	m.StepsLeft = c - 1
	h = Fn4978(m, H)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + H
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 56
	f = h + 16
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	base.MemoryCopy(m, f, ad, int32(40))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f
	m.StepsLeft = c - 1
	Fn376(m, f+24)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bi == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 8 <= uint32(ah-I) {
		goto Z
	}
	ai = 24
	aj = ah - o
	if uint32(aj) <= uint32(ai) {
		goto aa
	}
	J = aj
ab:
	m.StepsLeft = c - 1
	i = Fn4978(m, J)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + J
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	K = i + 16
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	bC = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bC
	p = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 8 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(bl+p)))
	if ak != 0 {
		goto ae
	}
af:
	p = p + 4
	goto ad
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bo&8 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m.StepsLeft = c - 1
	am = Fn4978(m, bp*24-bq<<2)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = bt << 2
	ao = bs*24 - an
	if ao != 0 {
		goto ag
	}
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ap = am - bv<<2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = ap
	L = bw * 24
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(aq-N) {
		goto aj
	}
	ar = 56
	as = aq - q
	if uint32(as) <= uint32(ar) {
		goto ak
	}
	O = as
al:
	m.StepsLeft = c - 1
	j = Fn4978(m, O)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + O
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 56
	x = j + 16
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	base.MemoryCopy(m, x, bx, int32(40))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = b
	at = 24
	w = w + at
	L = L - at
	goto ai
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, aa, bd+ab, ac)
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 40
	f = G
	goto Y
W:
	H = af
	goto X
f:
	l = l + 24
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 8
	K = I
	goto ac
aa:
	J = ai
	goto ab
ae:
	m.StepsLeft = c - 1
	al = Fn385(m, ak, b)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(bn+p))) = al
	goto af
g:
	m.StepsLeft = c
	return b
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	base.MemoryCopy(m, am, bu+an, ao)
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 40
	x = N
	goto am
ak:
	O = ar
	goto al
}
func Fn501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, c, d, bh, bi, bj, ae, B, bk, af, bl, ag, bm, bn, C, bo int32
	var bp, k, bq, br, bs, bt, g, ah, D, bu, ai, bv, aj, bw, bx, E int32
	var by, bz, l, bA, bB, bC, bD, h, ak, F, bE, al, bF, am, bG, bH int32
	var G, bI, bJ, bK, bL, bM, H, bN, I, bO, bP, bQ, bR, bS, an, bT int32
	var bU, bV, ao, bW, n, bX, ap, aq, J, K, ar, as, bY, bZ, at, u int32
	var au, v, av, aw, b0, w, b1, b2, ax, o, ay, b3, b4, L, N, az int32
	var b5, b6, b7, aA, b8, b9, aB, O, ca, aC, cb, aD, cc, cd, ce, cf int32
	var i, p, cg, aE, aF, P, Q, aG, aH, ch, ci, aI, x, aJ, y, aK int32
	var q, cj, aL, aM, R, S, aN, aO, ck, cl, aP, z, aQ, A, aR, aS int32
	var T, cm, aT, cn, aU, co, cp, U, cq, cr, r, cs, ct, cu, cv, e int32
	var aV, V, cw, aW, cx, aX, cy, cz, W, cA, cB, cC, cD, cE, X, cF int32
	var cG, cH, cI, aY, cJ, cK, cL, aZ, cM, a0, cN, cO, cP, cQ, a1, Y int32
	var cR, a2, cS, a3, cT, cU, Z, cV, cW, s, cX, cY, cZ, c0, j, a4 int32
	var aa, c1, a5, c2, a6, c3, c4, ab, c5, c6, t, c7, c8, c9, da, f int32
	var a7, ac, db, a8, dc, a9, dd, de, ad, df, dg, dh, di, dj, ba, dk int32
	var bb, bc, dl, dm, dn, bd, do, dp, dq, be, dr, ds, dt, du, bf, dv int32
	var dw, dx int32
	var dy int64
	bg = m.G0
	c = bg - 112
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	m.StepsLeft = b - 1
	Fn4647(m, 12716160)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	if bi != d {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if ae != B {
		goto u
	}
	ag = B
v:
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	m.StepsLeft = b - 1
	C = Fn793(m, ag, l0, bn, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bp == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn4671(m, C)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = bs
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah != D {
		goto x
	}
	aj = D
y:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	E = Fn793(m, aj, l0, bx, 1, c+96)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bz == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	bC = Fn4671(m, E)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = bC
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak != F {
		goto A
	}
	am = F
B:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	G = Fn793(m, am, l0, bH, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bJ == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	bL = Fn4660(m, G, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = bL
D:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == bN {
		goto E
	}
	I = 32832
F:
	m.StepsLeft = b - 1
	Fn502(m, I, h, H, g)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, I, h, H, g)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bR&64 != 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	an = bS - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
k:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bU&64 != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = bV - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = du - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf
	if bf == 0 {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
H:
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n != d {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+224))
	w = 0
	m.StepsLeft = b - 1
	Fn3205(m, b0, l0, aw, c+80, w, w, w, w)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b2 != 0 {
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ax == 10 {
		goto K
	}
	aA = ax
L:
	if aA&255 != 6 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if aB != O {
		goto N
	}
	aD = O
O:
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+120))
	m.StepsLeft = b - 1
	Fn784(m, aD, l0, cd, c+80)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == p {
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cg&1 != 0 {
		goto P
	}
	aI = d
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = base.B2i32(x == p)
	if x == p {
		y = aJ
		goto f
	}
	if x != 0 {
		aI = x
		goto Q
	}
	y = aJ
f:
	aK = y
R:
	if aK != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == q {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if cj&1 != 0 {
		goto S
	}
	aP = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(z == q)
	if z == q {
		A = aQ
		goto g
	}
	if z != 0 {
		aP = z
		goto T
	}
	A = aQ
g:
	aR = A
U:
	if aR == 0 {
		a0 = 0
		goto m
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if aS != T {
		goto V
	}
	aU = T
W:
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.StepsLeft = b - 1
	U = Fn793(m, aU, i, cp, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if cr == 6 {
		goto X
	}
	m.StepsLeft = b - 1
	cu = Fn4671(m, U)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = cu
n:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if aV != V {
		goto Y
	}
	aX = V
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	W = Fn793(m, aX, i, cz, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cB == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	cD = Fn4660(m, W, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	X = cD
ab:
	if e == 0 {
		a0 = X
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	if cF != 0 {
		goto ac
	}
	aY = 0
ad:
	m.StepsLeft = b - 1
	Fn503(m, 2, aY, X, 8700375, c+32)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cK&64 != 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if a1 != Y {
		goto ae
	}
	a3 = Y
af:
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+120))
	m.StepsLeft = b - 1
	Z = Fn793(m, a3, l0, cU, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cW == 6 {
		goto ag
	}
	m.StepsLeft = b - 1
	cZ = Fn4671(m, Z)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	j = cZ
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if a4 != aa {
		goto ah
	}
	a6 = aa
ai:
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.StepsLeft = b - 1
	ab = Fn793(m, a6, l0, c4, 1, c+96)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if c6 == 6 {
		goto aj
	}
	m.StepsLeft = b - 1
	c9 = Fn4671(m, ab)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f = c9
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if a7 != ac {
		goto ak
	}
	a9 = ac
al:
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	m.StepsLeft = b - 1
	ad = Fn793(m, a9, l0, de, 1, c+96)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if dg == 4 {
		goto am
	}
	m.StepsLeft = b - 1
	di = Fn4660(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ba = di
an:
	if f != 0 {
		goto ao
	}
	bc = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn503(m, l1|32768, bc, ba, 8483229, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dm&64 != 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = dn - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
q:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dp&64 != 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	be = dq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
s:
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	if d != bj {
		goto H
	}
	goto t
u:
	m.StepsLeft = b - 1
	bk = Fn4717(m, ae, B)
	a = m.M
	b = m.StepsLeft
	if bk&1 != 0 {
		goto aq
	}
	af = 12621812
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bl
	goto v
aq:
	af = 12621688
	goto ar
w:
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bq&64 != 0 {
		g = k
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = br + 1
	g = k
	goto i
x:
	m.StepsLeft = b - 1
	bu = Fn4717(m, ah, D)
	a = m.M
	b = m.StepsLeft
	if bu&1 != 0 {
		goto as
	}
	ai = 12621812
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bv
	goto y
as:
	ai = 12621688
	goto at
z:
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bA&64 != 0 {
		h = l
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bB + 1
	h = l
	goto j
A:
	m.StepsLeft = b - 1
	bE = Fn4717(m, ak, F)
	a = m.M
	b = m.StepsLeft
	if bE&1 != 0 {
		goto au
	}
	al = 12621812
av:
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bF
	goto B
au:
	al = 12621688
	goto av
C:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bK
	goto D
E:
	I = 32772
	goto F
aw:
	if base.B2i32(d == 12621836)|base.B2i32(d == 12622168) != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ds
	m.StepsLeft = b - 1
	Fn4464(m, l1, 8623122, c - -64)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
I:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bX&1 != 0 {
		goto ax
	}
	at = d
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(u == n)
	if u == n {
		v = au
		goto h
	}
	if u != 0 {
		at = u
		goto ay
	}
	v = au
h:
	av = v
az:
	if av == 0 {
		goto aw
	}
	goto J
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if ap == 0 {
		goto aA
	}
	aq = ap + 1
	J = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = aq - 1
	ar = 0
	as = base.B2i32(K != ar)
	if K == ar {
		v = as
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+J)))
	if bZ != n {
		aq = K
		J = J + 4
		goto aB
	}
	v = as
	goto h
aA:
	av = 0
	goto az
K:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay == 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay - 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	az = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = az
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	if az&65280 == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
r:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	aA = b7
	goto L
aC:
	dy = *(*int64)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b3
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dy
	m.StepsLeft = b - 1
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto r
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8526350, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = b - 1
	ca = Fn4717(m, aB, O)
	a = m.M
	b = m.StepsLeft
	if ca&1 != 0 {
		goto aD
	}
	aC = 12621812
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cb
	goto O
aD:
	aC = 12621688
	goto aE
m:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	m.StepsLeft = b - 1
	Fn503(m, 2, 0, a0, 8700375, c+16)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aE == 0 {
		goto aF
	}
	aF = aE + 1
	P = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aF - 1
	aG = 0
	aH = base.B2i32(Q != aG)
	if Q == aG {
		y = aH
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+P)))
	if ci != p {
		aF = Q
		P = P + 4
		goto aG
	}
	y = aH
	goto f
aF:
	aK = 0
	goto R
S:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aL == 0 {
		goto aH
	}
	aM = aL + 1
	R = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aM - 1
	aN = 0
	aO = base.B2i32(S != aN)
	if S == aN {
		A = aO
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+288))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+R)))
	if cl != q {
		aM = S
		R = R + 4
		goto aI
	}
	A = aO
	goto g
aH:
	aR = 0
	goto U
V:
	m.StepsLeft = b - 1
	cm = Fn4717(m, aS, T)
	a = m.M
	b = m.StepsLeft
	if cm&1 != 0 {
		goto aJ
	}
	aT = 12621812
aK:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cn
	goto W
aJ:
	aT = 12621688
	goto aK
X:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cs&64 != 0 {
		e = r
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
	e = r
	goto n
Y:
	m.StepsLeft = b - 1
	cw = Fn4717(m, aV, V)
	a = m.M
	b = m.StepsLeft
	if cw&1 != 0 {
		goto aL
	}
	aW = 12621812
aM:
	cx = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cx
	goto Z
aL:
	aW = 12621688
	goto aM
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	X = cC
	goto ab
ac:
	aY = e
	goto ad
ae:
	m.StepsLeft = b - 1
	cR = Fn4717(m, a1, Y)
	a = m.M
	b = m.StepsLeft
	if cR&1 != 0 {
		goto aN
	}
	a2 = 12621812
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cS
	goto af
aN:
	a2 = 12621688
	goto aO
ag:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cX&64 != 0 {
		j = s
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cY + 1
	j = s
	goto o
ah:
	m.StepsLeft = b - 1
	c1 = Fn4717(m, a4, aa)
	a = m.M
	b = m.StepsLeft
	if c1&1 != 0 {
		goto aP
	}
	a5 = 12621812
aQ:
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c2
	goto ai
aP:
	a5 = 12621688
	goto aQ
aj:
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c7&64 != 0 {
		f = t
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c8 + 1
	f = t
	goto p
ak:
	m.StepsLeft = b - 1
	db = Fn4717(m, a7, ac)
	a = m.M
	b = m.StepsLeft
	if db&1 != 0 {
		goto aR
	}
	a8 = 12621812
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dc
	goto al
aR:
	a8 = 12621688
	goto aS
am:
	dh = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = dh
	goto an
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dk != 0 {
		goto aT
	}
	bb = 0
aU:
	bc = bb
	goto ap
aT:
	bb = f
	goto aU
G:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn717(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aG, c, aH, aI, R, F, d, v, aJ, aK, aL, w, f, S, T int32
	var aM, aN, aO, aP, aQ, o, g, aR, U, V, aS, x, aT, p, i, aU int32
	var W, aV, aW, aX, aY, aZ, X, a0, y, Y, a1, Z, a2, aa, a3, a4 int32
	var q, z, ab, a5, A, a6, ac, a7, a8, a9, ba, j, bb, bc, ad, bd int32
	var B, ae, be, af, bf, ag, bg, bh, r, C, ah, bi, D, bj, ai, bk int32
	var bl, bm, bn, k, e, G, bo, bp, bq, br, bs, bt, bu, bv, h, bw int32
	var aj, bx, by, bz, bA, E, bB, ak, bC, bD, al, bE, bF, bG, bH, H int32
	var bI, am, bJ, an, bK, bL, bM, I, bN, ao, bO, J, ap, bP, bQ, bR int32
	var bS, aq, bT, bU, bV, bW, bX, ar, bY, bZ, b0, b1, as, b2, b3, K int32
	var l, b4, b5, b6, s, at, L, b7, au, b8, av, aw, N, ax, b9, ca int32
	var cb, cc, t, cd, ce, cf, cg, ay, ch, ci, O, n, cj, ck, cl, az int32
	var cm, cn, co, u, aA, P, cp, aB, cq, aC, aD, cr, aE, cs, ct, cu int32
	var cv, cw, aF, cx, cy int32
	var cz int64
	_, _, _, _ = br, bQ, bV, cx
	Q = 0
	aG = m.G0
	c = aG - 128
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = Q
	F = aH
	d = aI
	v = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ&4 != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = aL
	f = aK
	S = v
	T = d + 24
w:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM == 0 {
		goto c
	}
	if f != 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ax&8192 != 0 {
		goto y
	}
	if ax&32768 == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	t = Fn4665(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(ce) {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay != 0 {
		O = ay
		goto k
	}
	m.StepsLeft = b - 1
	ch = Fn4383(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	O = ch
k:
	m.StepsLeft = b - 1
	n = Fn4537(m, O, t, d)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ck&64 != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	az = cl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
l:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cn == 0 {
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(co != 10)|base.B2i32(aA != 1) == 0 {
		goto C
	}
	aC = aA
	aD = u
D:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
c:
	R = f
	F = F - 1
	d = T
	v = S
	goto u
f:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cu & -3
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cw
	cz = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(h))) = cz
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	m.StepsLeft = b - 1
	cx = Fn4537(m, aF, f, c+104)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
m:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cr != 10 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	cs = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if cs == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3277(m, aE+24, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
v:
	w = v
	f = R
	S = v + 1
	T = d + 16
	goto w
x:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aN == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 0
	be = m.G0
	af = be - 16
	m.G0 = af
	bf = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if bf != 0 {
		goto F
	}
G:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bg != 0 {
		k = ae
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bh == 0 {
		k = ae
		goto d
	}
	k = -1
d:
	m.G0 = af + 16
	e = k
n:
	if 4294967293 < uint32(e-1) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&16 != 0 {
		goto o
	}
	if G&512 != 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	h = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bw&33554431 != 0 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	if ao&65280 == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
	goto f
E:
	m.StepsLeft = b - 1
	aO = Fn4767(m, f, c+80, c+124, c+100)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		e = -1
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	o = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	g = Fn4978(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	U = g + 16
	if o != 0 {
		goto J
	}
K:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o+U))) = uint8(V)
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if x == V {
		goto g
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aT == 42 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn10596(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4978(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	W = i + 16
	if p != 0 {
		goto L
	}
M:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(p+W))) = uint8(aV)
	m.StepsLeft = b - 1
	aW = Fn3210(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = aW
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aY&64 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	X = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 0
	a1 = m.G0
	Z = a1 - 16
	m.G0 = Z
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+112))
	if a2 != 0 {
		goto N
	}
O:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if a3 != 0 {
		j = Y
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a4 == 0 {
		j = Y
		goto e
	}
	j = -1
e:
	m.G0 = Z + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bb&64 != 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[11])) = aS
	e = j
	goto n
a:
	m.StepsLeft = b
	return
J:
	base.MemoryCopy(m, U, aQ, o)
	goto K
L:
	base.MemoryCopy(m, W, x, p)
	goto M
P:
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if z&14 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab == 0 {
		goto Q
	}
	A = ab
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a6 == A {
		goto h
	}
	if z&8 != 0 {
		goto S
	}
T:
	if z&4 != 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	m.StepsLeft = b - 1
	ba = Fn4392(m, a9, A)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto q
	}
h:
	j = q
	goto e
N:
	m.StepsLeft = b - 1
	aa = Fn4503(m, y+88, g)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto P
	}
	goto O
q:
	j = -1
	goto e
Q:
	m.StepsLeft = b - 1
	a5 = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	A = a5
	goto R
S:
	m.StepsLeft = b - 1
	ac = Fn4391(m, A, y, g)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto V
	}
	if z&1 != 0 {
		goto h
	}
	goto T
V:
	j = ac
	goto e
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a7 != y {
		j = 0
		goto e
	}
	goto q
W:
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if C&14 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	if ah == 0 {
		goto X
	}
	D = ah
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bj == D {
		goto i
	}
	if C&8 != 0 {
		goto Z
	}
aa:
	if C&4 != 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	m.StepsLeft = b - 1
	bn = Fn4392(m, bm, D)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto r
	}
i:
	k = r
	goto d
F:
	m.StepsLeft = b - 1
	ag = Fn4503(m, B+88, f)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto W
	}
	goto G
r:
	k = -1
	goto d
X:
	m.StepsLeft = b - 1
	bi = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	D = bi
	goto Y
Z:
	m.StepsLeft = b - 1
	ai = Fn4391(m, D, B, f)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto ac
	}
	if C&1 != 0 {
		goto i
	}
	goto aa
ac:
	k = ai
	goto d
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bk != B {
		k = 0
		goto d
	}
	goto r
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if ap&8192 != 0 {
		goto ad
	}
	if ap&32768 == 0 {
		goto ae
	}
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(bZ) {
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as != 0 {
		K = as
		goto s
	}
	m.StepsLeft = b - 1
	b2 = Fn4383(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	K = b2
s:
	m.StepsLeft = b - 1
	l = Fn4537(m, K, f, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if b5 == 0 {
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(b6 != 10)|base.B2i32(at != 1) == 0 {
		goto ah
	}
	av = at
	aw = s
ai:
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
t:
	goto c
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	br = Fn4767(m, bq, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bp
	bt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8455501, c+32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
I:
	aj = G & 128
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bx == 10 {
		goto aj
	}
	if aj == 0 {
		goto j
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bF == 0 {
		goto j
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bG&2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
aj:
	if aj != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bz = Fn3276(m, e, d, 1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
	if ak&65280 != 0 {
		goto al
	}
	al = E
am:
	m.StepsLeft = b - 1
	Fn3271(m, al+24, e)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto m
ak:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
al:
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = bD
	goto am
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
	if am&65280 != 0 {
		goto an
	}
ao:
	an = c + 80
	m.StepsLeft = b - 1
	bK = Fn3237(m, e, an, 1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4647(m, an)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ + 1
	goto ao
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if e != -1 {
		goto ap
	}
	aq = 8762000
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bP
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8455556, c - -64)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
ap:
	m.StepsLeft = b - 1
	bQ = Fn4767(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = bS
	goto aq
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if e != -1 {
		goto ar
	}
	ar = 8762000
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584372, c+48)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto af
ar:
	m.StepsLeft = b - 1
	bV = Fn4767(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ar = bX
	goto as
ag:
	m.StepsLeft = b - 1
	b0 = Fn4381(m, l0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	K = b0
	goto s
ah:
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if au&65280 == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	av = b8
	aw = L
	goto ai
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8603227, c+16)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
z:
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586505, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	cf = Fn4381(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	O = cf
	goto k
C:
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if aB&65280 == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = cq
	aD = P
	goto D
}
func Fn970(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, b, aI, aJ, aK, aL, O, p, B, C, D, P, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, g, q, Q, R, S, aV, r, E, aW, aX, T int32
	var U, V, aY, s, W, aZ, d, a0, a1, X, a2, Y, a3, t, Z, a4 int32
	var l, a5, a6, aa, ab, a7, ac, a8, u, ad, a9, n, ba, bb, ae, e int32
	var af, ag, ah, ai, bc, aj int32
	var bd, be, ak, bf, bg, bh, bi, bj, bk, v, bl, al, w, am, an, bm int64
	var bn, ao, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, F, ap, aq, o, bD, bE, bF, j, bG, f, ar, as, h, at, bH int64
	var bI, bJ, au, bK, G, av, bL, bM, x, aw, ax, H, bN, bO, ay, bP int64
	var I, az, bQ, bR, y, aA, aB, J, bS, bT, z, aC, bU, bV, bW, bX int64
	var k, bY, bZ, b0, K, L, aD, b1, b2, A, N, aE, i, aF, aG int64
	_, _ = a6, bb
	aH = m.G0
	b = aH - 48
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	switch aJ - 2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aK - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
i:
	m.StepsLeft = c - 1
	Fn968(m, l0)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aL == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l0)))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	v = Fn958(m, bi, bj, bk, 0)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if O == 2 {
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = base.I64_extend_i32_s(D) - v
	am = 0
	P = 0
	if base.B2i32(am <= al&w)&(base.B2i32(al < am)|base.B2i32(base.I64_extend_i32_s(P-O) < w)) == P {
		goto t
	}
	an = w
u:
	if 0 <= D {
		goto v
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ao = bn + (base.I64_extend_i32_s(0-D) - v) - 7
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
j:
	m.StepsLeft = c - 1
	Fn968(m, l0)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aM != 0 {
		goto x
	}
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aN - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
k:
	m.StepsLeft = c - 1
	Fn968(m, l0)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aO == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aP != 1 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	ap = 5
	aq = base.I64_div_s(F, ap)
	o = F - aq*ap
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	j = Fn958(m, bD, bE, bF, 0)
	a = m.M
	c = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = bG + aq*7
	if 0 < F {
		goto B
	}
	if o == 0 {
		goto C
	}
	if j == 0 {
		goto D
	}
	if j+o <= 0 {
		goto E
	}
	as = f
F:
	h = as
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h + o
l:
	m.StepsLeft = c - 1
	Fn968(m, l0)
	a = m.M
	c = m.StepsLeft
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = at
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	au = bI*60 + bH*3600 + bJ
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = au
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < G {
		goto G
	}
	av = 9
H:
	bL = base.I64_div_s((av+G)*153+2, int64(5))
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	x = bM - base.I64_extend_i32_u(base.B2i32(G < 3))
	if x < 0 {
		goto I
	}
	aw = x
J:
	ax = base.I64_div_s(aw, int64(400))
	H = ax*-400 + x
	bN = base.I64_div_s(H, int64(4))
	bO = base.I64_div_s(H, int64(-100))
	ay = au + (bK+bL+ax*146097+bN+H*365+bO-719469)*43200
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = ay
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < I {
		goto K
	}
	az = 9
L:
	bQ = base.I64_div_s((az+I)*153+2, int64(5))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = bR - base.I64_extend_i32_u(base.B2i32(I < 3))
	if y < 0 {
		goto M
	}
	aA = y
N:
	aB = base.I64_div_s(aA, int64(400))
	J = aB*-400 + y
	bS = base.I64_div_s(J, int64(4))
	bT = base.I64_div_s(J, int64(-100))
	z = (bP+bQ+aB*146097+bS+J*365+bT-719469)*43200 + ay
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch aQ - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		g = l1
	}
R:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	if g == q {
		goto d
	}
	Q = b + 44
	R = b + 32
	S = b + 28
	aV = m.G0
	r = aV - 16
	m.G0 = r
	if g == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	E = Fn947(m, g, z, r+8)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto e
	}
	if Q != 0 {
		goto S
	}
T:
	if S != 0 {
		goto U
	}
V:
	if R == 0 {
		goto e
	}
	bU = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = bU
e:
	m.G0 = r + 16
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bW = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	T = b + 24
	U = 16
	V = b + U
	aY = m.G0
	s = aY - U
	m.G0 = s
	if g == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	W = Fn947(m, g, bV-bW, s+8)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto f
	}
	if T != 0 {
		goto W
	}
X:
	if V == 0 {
		goto f
	}
	bX = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = bX
f:
	m.G0 = s + 16
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != a0 {
		i = k
		e = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if a1 == 0 {
		i = k
		e = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(a2 == 0)|X != 0 {
		goto m
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Y = b + 12
	a3 = m.G0
	t = a3 - 16
	m.G0 = t
	if g == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Z = Fn947(m, g, bY-base.I64_extend_i32_u(d)-7200, t+8)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto g
	}
	if Y != 0 {
		goto Y
	}
Z:
	if b == 0 {
		goto g
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
g:
	m.G0 = t + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == a5 {
		i = k
		e = d
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	a6 = base.B2i32(L-base.I64_extend_i32_s(l) < K)
	if L-base.I64_extend_i32_s(l) < K {
		goto aa
	}
	aD = k
ab:
	if L-base.I64_extend_i32_s(l) < K {
		goto ac
	}
	aa = d
ad:
	i = aD
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if i != int64(-9223372036854775807-1) {
		goto ae
	}
	ai = e
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = aF + base.I64_extend_i32_s(0-ai)
	m.StepsLeft = c - 1
	Fn956(m, l0, g)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto ag
	}
d:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.G0 = b + 48
	m.StepsLeft = c
	return
p:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf + bg + ak
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd + be
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh + 1
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto i
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if v == 0 {
		goto ah
	}
	if p != 0 {
		C = p
		goto n
	}
	B = 7
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = B
	C = B
n:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(C) + (bl - v)
	goto j
ah:
	if p != 0 {
		B = p - 7
		goto ai
	}
	C = 0
	goto n
t:
	an = w + 7
	goto u
v:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ao = bm + an
	goto w
x:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bq + br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs + bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw + bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by + bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + bB
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC + 1
	goto k
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto k
B:
	if o == 0 {
		goto aj
	}
	if j == 6 {
		goto ak
	}
	if 5 < j+o {
		goto al
	}
	ar = f
am:
	h = ar
	goto a
aj:
	if j == 6 {
		h = f - 1
		goto a
	}
	if j != 0 {
		h = f
		goto a
	}
	h = f - 2
	goto a
ak:
	h = f + 1
	goto a
al:
	ar = f + 2
	goto am
C:
	if base.B2i32(j == 0) != 0 {
		h = f + 1
		goto a
	}
	if j != 6 {
		h = f
		goto a
	}
	h = f + 2
	goto a
D:
	h = f - 1
	goto a
E:
	as = f - 2
	goto F
G:
	av = -3
	goto H
I:
	aw = x - 399
	goto J
K:
	az = -3
	goto L
M:
	aA = y - 399
	goto N
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = aU
	goto R
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(aS*-3600-aT)
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(0-aR)
	goto d
S:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	goto T
U:
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	goto V
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ
	goto X
m:
	ab = 0
	if base.B2i32(X == ab)|base.B2i32(ab < d) != 0 {
		i = k
		e = d
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if a7 != 0 {
		i = k
		e = d
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ac = b + 12
	a8 = m.G0
	u = a8 - 16
	m.G0 = u
	if g == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	ad = Fn947(m, g, b1-base.I64_extend_i32_s(d)+7200, u+8)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		goto h
	}
	if ac != 0 {
		goto an
	}
ao:
	if b == 0 {
		goto h
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
h:
	m.G0 = u + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == ba {
		i = k
		e = d
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bb = base.B2i32(N-base.I64_extend_i32_s(n) < A)
	if N-base.I64_extend_i32_s(n) < A {
		goto ap
	}
	aE = A
aq:
	if N-base.I64_extend_i32_s(n) < A {
		goto ar
	}
	ae = n
as:
	i = aE
	e = ae
	goto b
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	goto Z
aa:
	aD = b0
	goto ab
ac:
	aa = l
	goto ad
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	goto ao
ap:
	aE = k
	goto aq
ar:
	ae = d
	goto as
ae:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = aF - base.I64_extend_i32_s(e)
	if i+base.I64_extend_i32_s(af-e) <= aG {
		goto at
	}
	ag = e
au:
	if aG < i {
		goto av
	}
	ah = e
aw:
	ai = ah
	goto af
at:
	ag = af
	goto au
av:
	ah = ag
	goto aw
ag:
	m.StepsLeft = c
	return
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a8, e, x, aj, a9, Q, ba, ak, bb, bc, R, al, am, S, bd int32
	var be, an, bf, bg, T, ao, ap, aq, ar, bh, as, at, U, bi, t, V int32
	var au, W, av, aw, ax, ay, bj, az, aA, X, bk, n, y, aB, aC, aD int32
	var aE, f, k, g, l, Y, bl, bm, bn, aF, bo, bp, aG, bq, aH, aI int32
	var br, bs, aJ, h, bt, c, bu, aK, o, d, bv, bw, Z, bx, aL, by int32
	var z, bz, A, aa, u, aM, ab, bA, ac, B, ad, ae, i, bB, aN, af int32
	var aO, C, aP, D, aQ, aR, aS, v, aT, bC, aU, aV, ag, E, ah, F int32
	var G, aW, p, H, q, w, aX, bD, I, J, bE, K, ai, bF, bG, bH int32
	var aY, bI, r, bJ, aZ, bK, bL, a0, a1, a2, L, N, O, P, bM int32
	var j, a3, a4, a5 float64
	var a6, a7 int64
	_ = bA
	s = 0
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-5) <= 4294967291 {
		goto r
	}
	Q = l0 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ba&254 == 4 {
		goto s
	}
	ak = 1
	m.StepsLeft = b - 1
	bb = Fn700(m, Q, e+12, ak)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto i
	}
	L = 9
	N = ak
	O = Q
	P = 22
c:
	m.StepsLeft = b - 1
	Fn672(m, L, N, 0, P, O)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
r:
	aj = 1
	m.StepsLeft = b - 1
	Fn671(m, aj, 4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		L = aj
		N = s
		O = s
		P = s
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	R = 1
	al = 8686470
	am = 8686401
	if x == R {
		goto t
	}
	S = l0 - -64
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bd == 4 {
		goto u
	}
	an = 2
	m.StepsLeft = b - 1
	bf = Fn696(m, S, e+8, an)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto j
	}
	L = 9
	N = an
	O = S
	P = 0
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	goto i
k:
	L = 9
	N = a1
	O = a2
	P = 5
	goto c
e:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if bl == 4 {
		goto v
	}
	j = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_ge(base.F64_abs(j), float64(4.503599627370496e+15)) == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		h = aH
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn1506(m, base.I32_trunc_sat_f64_s(j), aH, k, g, l, f)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	bs = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bs&64 != 0 {
		goto x
	}
	aJ = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	goto d
t:
	f = 1
	k = am
	g = R
	l = al
	goto e
j:
	if uint32(x) < 3 {
		f = 1
		k = am
		g = R
		l = al
		goto e
	}
	T = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao != 6 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as != 0 {
		U = as
		goto m
	}
	at = 0
	t = at
	V = at
n:
	if x != 4 {
		goto A
	}
	W = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av != 6 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az != 0 {
		X = az
		goto o
	}
	aA = 0
	n = aA
	y = aA
f:
	if n != 0 {
		goto C
	}
	aB = 1
D:
	if t != 0 {
		goto E
	}
	aC = 1
F:
	if n != 0 {
		goto G
	}
	aD = 8686470
H:
	if t != 0 {
		goto I
	}
	aE = 8686401
J:
	f = aB
	k = aE
	g = aC
	l = aD
	goto e
u:
	be = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	goto j
m:
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = U + 16
	V = bi
	goto n
z:
	ap = 0
	if ao == 1 {
		t = ap
		V = ap
		goto n
	}
	aq = 3
	m.StepsLeft = b - 1
	ar = Fn689(m, T, aq)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ar != 0 {
		U = ar
		goto m
	}
	a1 = aq
	a2 = T
	goto k
A:
	au = 0
	n = au
	y = au
	goto f
o:
	bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = X + 16
	y = bk
	goto f
B:
	aw = 0
	if av == 1 {
		n = aw
		y = aw
		goto f
	}
	ax = 4
	m.StepsLeft = b - 1
	ay = Fn689(m, W, ax)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ay == 0 {
		a1 = ax
		a2 = W
		goto k
	}
	X = ay
	goto o
C:
	aB = y
	goto D
E:
	aC = V
	goto F
G:
	aD = n
	goto H
I:
	aE = t
	goto J
v:
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aF = Fn1506(m, bm, bn, k, g, l, f)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bp&64 != 0 {
		goto K
	}
	aG = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	goto d
K:
	aG = 6
	goto L
l:
	bt = m.G0
	c = bt - 48
	m.G0 = c
	if base.F64_lt(j, float64(0)) != 0 {
		goto M
	}
	a3 = j
N:
	m.StepsLeft = b - 1
	a4 = Fn1462(m, a3, h, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a4
	aK = 0
	if aK < h {
		goto O
	}
	o = aK
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	m.StepsLeft = b - 1
	d = Fn4447(m, 0, 8640644, c+32)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if d == 0 {
		r = 0
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 9 < uint32((bw-48)&255) {
		goto Q
	}
	if h <= 0 {
		goto p
	}
	Z = d + 16
	m.StepsLeft = b - 1
	bx = Fn10591(m, Z, 8686461)
	a = m.M
	b = m.StepsLeft
	aL = bx + Z
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if by != 0 {
		goto R
	}
	z = 0
S:
	if z == 0 {
		goto p
	}
	A = z
	aa = 0
	u = z - Z
T:
	if l != 0 {
		goto U
	}
	ab = u
V:
	bA = base.B2i32(h <= 0)
	if h <= 0 {
		B = ab
		goto q
	}
	ac = o + ab
	if k == 0 {
		B = ac
		goto q
	}
	a7 = base.I64_extend_i32_u(ac) + base.I64_extend_i32_u(g)
	if 4294967296 <= uint64(a7) {
		goto W
	}
	B = base.I32_wrap_i64(a7)
q:
	a5 = float64(0)
	ad = base.F64_ne(a4, a5) & base.F64_lt(j, a5)
	ae = B + ad
	m.StepsLeft = b - 1
	i = Fn4978(m, ae&-8+24)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	af = i + ae
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aO + 15
	if h <= 0 {
		goto X
	}
	aP = 0
	D = d + C - A
	aQ = o - D
	if uint32(aQ) <= uint32(o) {
		goto Y
	}
	aR = aP
Z:
	if aa != 0 {
		goto aa
	}
	aS = aR
ab:
	v = s
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = v + af
	if v != aP-aS {
		goto ad
	}
	if aa != 0 {
		goto ae
	}
	aU = i + (B + A + ad - aO - d) + v
	if D != 0 {
		goto af
	}
ag:
	ag = aU
	E = C + (D ^ -1)
ah:
	if k == 0 {
		F = ag
		G = E
		goto g
	}
	ah = ag - g
	if g == 0 {
		F = ah
		G = E
		goto g
	}
	base.MemoryCopy(m, ah+1, k, g)
	F = ah
	G = E
g:
	aW = 0
	p = F
	H = aW
	q = G
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = p + w
	if w+q < 16 {
		goto aj
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+q+w))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bD)
	I = w - 1
	if l == 0 {
		w = I
		goto ai
	}
	J = H + 1
	bE = base.I32_rem_u_s(J, int32(3))
	K = I + q
	if bE|base.B2i32(K == 15) != 0 {
		p = p + I
		H = J
		q = K
		goto h
	}
	ai = p + (aW - f) + I
	if f == 0 {
		p = ai
		H = J
		q = K
		goto h
	}
	base.MemoryCopy(m, ai+1, l, f)
	p = ai
	H = J
	q = K
	goto h
w:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = bq
	goto l
x:
	aJ = 6
	goto y
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bL&64 != 0 {
		goto al
	}
	a0 = 262
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	goto d
M:
	a3 = base.F64_neg(j)
	goto N
O:
	o = h
	goto P
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 8523783
	m.StepsLeft = b - 1
	Fn4466(m, aZ, 8687971, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8523783
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8687971, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	goto ak
Q:
	r = d
	goto b
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 0
	aa = 1
	u = bz
	goto T
R:
	z = aL
	goto S
U:
	aM = base.I32_div_u_s(u-1, int32(3))
	a6 = base.I64_extend_i32_u(u) + base.I64_extend_i32_u(aM)*base.I64_extend_i32_u(f)
	if 4294967296 <= uint64(a6) {
		goto an
	}
	ab = base.I32_wrap_i64(a6)
	goto V
X:
	F = af + 15
	G = C
	goto g
Y:
	aR = aQ
	goto Z
aa:
	aS = o
	goto ab
ad:
	bC = 48
	*(*uint8)(unsafe.Add(a, uint32(aT+15))) = uint8(bC)
	v = v - 1
	goto ac
ae:
	ag = aT + 15
	E = C
	goto ah
af:
	aV = 1
	base.MemoryCopy(m, aU+aV, A+aV, D)
	goto ag
aj:
	if ad != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bG&64 != 0 {
		r = i
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		r = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	r = i
	goto b
ao:
	bF = 45
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bF)
	goto ap
al:
	a0 = 6
	goto am
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aD, f, aE, aF, aG, aH, aI, U, V, aJ, aK, aL, l, c, d int32
	var H, I, w, J, W, X, aM, aN, Y, aO, aP, Z, aQ, aR, k, x int32
	var K, A, aS, B, L, aT, aa, aU, C, N, aV, ab, aW, D, E, ac int32
	var aX, aY, ad, aZ, ae, O, a0, af, h, n, i, j, ag, F, a1, a2 int32
	var y, a3, a4, a5, a6, ah, a7, a8, a9, ba, bb, o, G, bc, bd, P int32
	var be, bf, ai, bg, bh, aj, bi, bj, bk, ak, bl, al, am, an, bm, Q int32
	var R, e, g, bn, bo, ao, bp, bq, br, ap, bs, bt, bu, aq, bv, bw int32
	var bx, by, ar, bz, as, bA, bB, at, bC, bD, bE, bF, au, bG, bH, bI int32
	var bJ, av, p, q, r, s, t, aw, bK, bL, S, bM, bN, bO, ax, ay int32
	var bP, bQ, bR, z, bS, az, bT, T, bU, bV, bW, aA, bX, v, bY, bZ int32
	var aB, b0, b1, b2, b3, aC int32
	u = 0
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aE == u {
		goto t
	}
	if l1 != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch aw {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if l6 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	z = Fn4729(m, l4, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	az = 16
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	T = Fn1678(m, l4, z+az, l0, l2+az, bT, f+12)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bV&64 != 0 {
		v = T
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = bW - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		v = T
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	v = T
f:
	if v == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bZ&64 != 0 {
		goto z
	}
	aB = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aB
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = b3
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return aC
t:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF
	aC = u
	goto B
k:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aG&64 == 0 {
		goto C
	}
D:
	if l3 == 0 {
		goto E
	}
	U = u
	V = u
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 0
	c = l4
	d = u
	H = U
	I = V
	w = aK
	J = aL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN&64 != 0 {
		goto I
	}
	Y = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = Y
	if d == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	U = l2 + 16
	V = aI
	goto F
c:
	l = p
	c = q
	d = r
	H = s
	I = t
	w = w + (aJ<<1&8 ^ 24)
	J = J - 1
	goto G
l:
	if l3 == 0 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(K) < uint32(l) {
		goto L
	}
	A = K
M:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aS&4 != 0 {
		goto N
	}
	C = l
	N = l * 24
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == A {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ab = aV + N
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if aW != 0 {
		D = ab
		E = C
		goto n
	}
	C = C + 1
	N = N + 24
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	k = 0
	x = aR
	goto l
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if W == 6 {
		goto P
	}
	if W == 0 {
		p = l
		q = c
		r = d
		s = H
		t = I
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn4671(m, w)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		k = X
		x = X
		goto l
	}
a:
	m.StepsLeft = b
	return 0
I:
	Y = 6
	goto J
e:
	ag = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch ag {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if l6 != 0 {
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto T
	}
	o = d
U:
	m.StepsLeft = b - 1
	G = Fn1678(m, c, o+16, x, i, j, f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bd == a9 {
		Q = G
		R = o
		goto g
	}
	P = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if be&64 != 0 {
		e = P
		g = G
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai == 0 {
		al = P
		am = G
		an = o
		goto o
	}
	e = P
	g = G
d:
	if k == 0 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bn&64 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = bo - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	if h == 0 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bq&64 != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = br - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	if g == 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = bz & 64
	if c == g {
		goto W
	}
	if as != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bD != 0 {
		goto X
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bE&64 != 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	au = bF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH
	if e == 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bI&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		goto k
	}
	goto b
K:
	h = 0
	n = l
	i = H
	j = I
	goto e
L:
	A = l
	goto M
m:
	af = 0
	h = af
	n = A
	i = 8762000
	j = af
	goto e
n:
	if uint32(K) <= uint32(E) {
		goto Y
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aX == 6 {
		goto Z
	}
	m.StepsLeft = b - 1
	ad = Fn4671(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = ad
	O = ad
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h = ae
	n = E + 1
	i = O + 16
	j = a0
	goto e
N:
	B = l
	L = l << 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == A {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aa = aT + L
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if aU != 0 {
		D = aa
		E = B
		goto n
	}
	B = B + 1
	L = L + 16
	goto ab
Y:
	ac = 0
	h = ac
	n = E
	i = 8762000
	j = ac
	goto e
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = 0
	O = aY
	goto aa
g:
	e = R
	g = Q
	goto d
o:
	m.StepsLeft = b - 1
	Fn4930(m, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = al
	g = am
	goto d
Q:
	if k == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bg&64 != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	if h == 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bj&64 != 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = n
	q = c
	r = d
	s = i
	t = j
	goto c
R:
	F = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(x)+16)))
	m.StepsLeft = b - 1
	y = Fn1631(m, c, a2, i, j, l6, f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		e = F
		g = y
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 == a1 {
		Q = y
		R = d
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		e = F
		g = y
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		e = F
		g = y
		goto d
	}
	al = F
	am = y
	an = d
	goto o
S:
	m.StepsLeft = b - 1
	a7 = Fn1632(m, c, x+16, ag, i, j, f+12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = a7
	R = d
	goto g
T:
	m.StepsLeft = b - 1
	ba = Fn4729(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
	goto U
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bt&64 != 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bu - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bw
	if e == 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&64 != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = by - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto b
	}
	goto k
s:
	p = n
	q = c
	r = e
	s = i
	t = j
	goto c
W:
	if as != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA - 1
	goto s
X:
	p = n
	q = g
	r = e
	s = i
	t = j
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if b0&64 != 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	goto b
w:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	S = Fn1631(m, l4, bK, l2+16, bL, l6, f+12)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if S == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
	bO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bO&64 != 0 {
		goto ae
	}
	ax = 262
af:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ax
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bN
	goto b
ae:
	ax = 6
	goto af
x:
	ay = 16
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	bQ = Fn1632(m, l4, l0+ay, aw, l2+ay, bP, f+12)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = bQ
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bY
	goto b
z:
	aB = 6
	goto A
ac:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	goto b
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bH, bI, p, fg, am, fh, an, fi, e, ao, h, N, q, aF, fj, cV int32
	var aG, bJ, aH, fk, cW, aI, bK, aJ, fl, bL, aK, bM, aL, fm, cX, cY int32
	var w, x, ap, cZ, fn, aM, bN, fo, c0, c1, c2, c3, bO, c4, bP, O int32
	var P, aN, c5, fp, c6, c7, c8, c9, da, db, dc, dd, fq, j, Q, r int32
	var aO, fr, de, aP, bQ, aQ, fs, df, aR, bR, aS, ft, bS, aT, bT, aU int32
	var fu, dg, dh, y, z, aq, di, fv, aV, bU, fw, dj, dk, dl, dm, bV int32
	var dn, bW, R, S, aW, do, fx, dp, dq, T, fy, bX, bY, bZ, dr, ds int32
	var dt, b0, du, b1, fz, ar, aX, aY, b2, fA, dv, dw, A, as, fB, fC int32
	var fD, fE, dx, aZ, b3, at, au, fF, dy, fG, b4, fH, dz, fI, fJ, dA int32
	var fK, av, d, fL, dB, n, fM, f, g, U, V, s, a0, fN, dC, a1 int32
	var b5, a2, fO, dD, a3, b6, a4, fP, b7, a5, b8, a6, fQ, dE, dF, B int32
	var C, aw, dG, fR, a7, b9, fS, dH, dI, dJ, dK, ca, dL, cb, W, X int32
	var a8, dM, fT, dN, dO, dP, dQ, dR, dS, dT, dU, fU, k, Y, t, a9 int32
	var fV, dV, ba, cc, bb, fW, dW, bc, cd, bd, fX, ce, be, cf, bf, fY int32
	var dX, dY, D, E, ax, dZ, fZ, bg, cg, f0, d0, d1, d2, d3, ch, d4 int32
	var ci, Z, aa, bh, d5, f1, d6, d7, ab, f2, cj, ck, cl, d8, d9, ea int32
	var cm, eb, cn, f3, ay, bi, bj, co, f4, ec, ed, F, az, f5, f6, f7 int32
	var f8, ee, bk, f9, ef, cp, ga, gb, eg, eh, cq, ei, bl, gc, cr, gd int32
	var ge, ej, gf, ek, cs, gg, el, ac, em, en, gh, G, gi, c, i, ad int32
	var ae, u, bm, gj, eo, bn, ct, bo, gk, ep, bp, cu, bq, gl, cv, br int32
	var cw, bs, gm, eq, er, H, I, aA, es, gn, bt, cx, gp, et, eu, ev int32
	var ew, cy, ex, cz, af, ag, bu, ey, gq, ez, eA, eB, eC, eD, eE, eF int32
	var eG, gr, l, ah, v, bv, gs, eH, bw, cA, bx, gt, eI, by, cB, bz int32
	var gu, cC, bA, cD, bB, gv, eJ, eK, J, K, aB, eL, gw, bC, cE, gx int32
	var eM, eN, eO, eP, cF, eQ, cG, ai, aj, bD, eR, gy, eS, eT, ak, gz int32
	var cH, cI, cJ, eU, eV, eW, cK, eX, cL, gA, aC, bE, bF, cM, gB, eY int32
	var eZ, L, aD, gC, gD, gE, gF, e0, bG, cN, cO, e1, gG, e2, cP, e3 int32
	var gH, gI, gJ, e4, o, gK, gL, e5, e6, cQ, cR, cS, e7, e8, e9, cT int32
	var fa, cU, gM, fb, gN, fc, gO, aE, gP, fd, gQ, gR, al, fe, gS, ff int32
	var gT, gU, gV int32
	bH = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(bH) < uint32(bI) {
		goto S
	}
	if uint32(bI) < uint32(bH) {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn4729(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(b, uint32(o)+4))
	e5 = gL & 64
	e6 = *(*int32)(unsafe.Add(b, uint32(o)+12))
	cQ = 0
	if e6 == cQ {
		cU = cQ
		goto y
	}
	cR = l1
	cS = o + 16
	e7 = e6
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(cR))))
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	if e8 == e9 {
		goto U
	}
	cU = e8 - e9
y:
	if cU != 0 {
		goto V
	}
	if e5 != 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(b, uint32(o)))
	fc = gN - 1
	*(*int32)(unsafe.Add(b, uint32(o))) = fc
	if fc != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
z:
	m.StepsLeft = a - 1
	aE = Fn4978(m, l4&-8+24)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aE)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aE))) = 94489280513
	fd = aE + 16
	if l4 != 0 {
		goto W
	}
X:
	gQ = 0
	*(*uint8)(unsafe.Add(b, uint32(fd+l4))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gR + 1
	al = aE
c:
	m.StepsLeft = a
	return al
b:
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if gU&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = a
	return l0
A:
	m.StepsLeft = a - 1
	Fn4930(m, ff)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = a
	return fe
S:
	if l4 == bH {
		goto aa
	}
	av = l1 + bI
	m.StepsLeft = a - 1
	d = Fn4729(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dB = d + 17
	n = d + 16
	fM = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = l1
	g = fM
	U = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g {
	case 0:
		bk = f
		goto s
	case 1:
		goto ac
	default:
	}
	dQ = av - f
	if uint32(dQ) < uint32(g) {
		goto j
	}
	if base.B2i32(1023 < uint32(dQ))&base.B2i32(9 <= uint32(g)) == 0 {
		goto ad
	}
	f3 = m.G0
	ay = f3 - 1024
	m.G0 = ay
	if uint32(av-f) <= uint32(g-1) {
		goto t
	}
	bi = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == 1024 {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(bi+ay))) = g + 1
	bi = bi + 4
	goto ae
aa:
	m.StepsLeft = a - 1
	p = Fn4729(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	am = p + 16
	fh = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	an = l1 + fh
	fi = *(*int32)(unsafe.Add(b, uint32(p)+12))
	e = l1
	ao = 0
	h = fi
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h {
	case 0:
		aZ = e
		goto u
	case 1:
		goto ah
	default:
	}
	c9 = an - e
	if uint32(c9) < uint32(h) {
		goto k
	}
	if base.B2i32(8 < uint32(h))&base.B2i32(1024 <= uint32(c9)) == 0 {
		goto ai
	}
	fz = m.G0
	ar = fz - 1024
	m.G0 = ar
	if uint32(an-e) <= uint32(h-1) {
		goto v
	}
	aX = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aX == 1024 {
		goto ak
	}
	*(*int32)(unsafe.Add(b, uint32(aX+ar))) = h + 1
	aX = aX + 4
	goto aj
a:
	m.StepsLeft = a
	return 0
al:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	if fI&64 != 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(p)))
	dA = fJ - 1
	*(*int32)(unsafe.Add(b, uint32(p))) = dA
	if dA != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
C:
	if ao == 0 {
		goto b
	}
	al = ao
	goto c
k:
	goto al
D:
	if ao == 0 {
		goto am
	}
	b4 = ao
an:
	if l4 != 0 {
		goto ao
	}
ap:
	fH = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fH + 1
	dz = *(*int32)(unsafe.Add(b, uint32(p)+12))
	e = b3 + dz
	ao = b4
	h = dz
	goto ag
u:
	if aZ == 0 {
		goto k
	}
	b3 = aZ
	goto D
ah:
	N = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	q = an - e
	aF = 0
	if base.B2i32(e&3 == aF)|base.B2i32(q == aF) == aF {
		goto aq
	}
	w = e
	x = q
	ap = base.B2i32(q != aF)
l:
	if ap == 0 {
		goto E
	}
	cZ = N & 255
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(cZ == fn)|base.B2i32(uint32(x) < 4) == 0 {
		goto ar
	}
	c4 = w
	bP = x
as:
	if bP == 0 {
		goto E
	}
	O = c4
	P = bP
d:
	aN = O
	c5 = P
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if N&255 == fp {
		goto au
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aN = aN + c6
		c5 = c7
		goto at
	}
E:
	c8 = 0
av:
	aZ = c8
	goto u
aq:
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fj == N&255 {
		goto aw
	}
	cV = 1
	aG = q - cV
	bJ = 0
	aH = e + cV
	if base.B2i32(aH&3 == bJ)|base.B2i32(aG == bJ) != 0 {
		w = aH
		x = aG
		ap = base.B2i32(aG != bJ)
		goto l
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if fk == N&255 {
		O = aH
		P = aG
		goto d
	}
	cW = 2
	aI = q - cW
	bK = 0
	aJ = e + cW
	if base.B2i32(aJ&3 == bK)|base.B2i32(aI == bK) != 0 {
		w = aJ
		x = aI
		ap = base.B2i32(aI != bK)
		goto l
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if fl == N&255 {
		O = aJ
		P = aI
		goto d
	}
	bL = 3
	aK = q - bL
	bM = 0
	aL = e + bL
	if base.B2i32(aL&bL == bM)|base.B2i32(aK == bM) != 0 {
		w = aL
		x = aK
		ap = base.B2i32(aK != bM)
		goto l
	}
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if fm == N&255 {
		O = aL
		P = aK
		goto d
	}
	cX = 4
	cY = q - cX
	w = e + cX
	x = cY
	ap = base.B2i32(cY != 0)
	goto l
aw:
	O = e
	P = q
	goto d
ar:
	aM = w
	bN = x
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = *(*int32)(unsafe.Add(b, uint32(aM)))
	c0 = fo ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		O = aM
		P = bN
		goto d
	}
	c2 = 4
	c3 = aM + c2
	bO = bN - c2
	if 3 < uint32(bO) {
		aM = c3
		bN = bO
		goto ax
	}
	c4 = c3
	bP = bO
	goto as
au:
	c8 = aN
	goto av
ai:
	da = h - 2
	db = an - h
	dc = 1
	dd = h - dc
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(am+dd))))
	j = e
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(db) < uint32(j) {
		goto k
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	r = db + dc - j
	aO = 0
	if base.B2i32(j&3 == aO)|base.B2i32(r == aO) == aO {
		goto az
	}
	y = j
	z = r
	aq = base.B2i32(r != aO)
m:
	if aq == 0 {
		goto F
	}
	di = Q & 255
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(di == fv)|base.B2i32(uint32(z) < 4) == 0 {
		goto aA
	}
	dn = y
	bW = z
aB:
	if bW == 0 {
		goto F
	}
	R = dn
	S = bW
e:
	aW = R
	do = S
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if Q&255 == fx {
		goto aD
	}
	dp = 1
	dq = do - dp
	if dq != 0 {
		aW = aW + dp
		do = dq
		goto aC
	}
F:
	T = 0
aE:
	if T == 0 {
		goto k
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(T+dd))))
	if fy == fq {
		goto aF
	}
aG:
	j = T + 1
	goto ay
az:
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if fr == Q&255 {
		goto aH
	}
	de = 1
	aP = r - de
	bQ = 0
	aQ = j + de
	if base.B2i32(aQ&3 == bQ)|base.B2i32(aP == bQ) != 0 {
		y = aQ
		z = aP
		aq = base.B2i32(aP != bQ)
		goto m
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if fs == Q&255 {
		R = aQ
		S = aP
		goto e
	}
	df = 2
	aR = r - df
	bR = 0
	aS = j + df
	if base.B2i32(aS&3 == bR)|base.B2i32(aR == bR) != 0 {
		y = aS
		z = aR
		aq = base.B2i32(aR != bR)
		goto m
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if ft == Q&255 {
		R = aS
		S = aR
		goto e
	}
	bS = 3
	aT = r - bS
	bT = 0
	aU = j + bS
	if base.B2i32(aU&bS == bT)|base.B2i32(aT == bT) != 0 {
		y = aU
		z = aT
		aq = base.B2i32(aT != bT)
		goto m
	}
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if fu == Q&255 {
		R = aU
		S = aT
		goto e
	}
	dg = 4
	dh = r - dg
	y = j + dg
	z = dh
	aq = base.B2i32(dh != 0)
	goto m
aH:
	R = j
	S = r
	goto e
aA:
	aV = y
	bU = z
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fw = *(*int32)(unsafe.Add(b, uint32(aV)))
	dj = fw ^ di*16843009
	dk = -2139062144
	if (16843008-dj|dj)&dk != dk {
		R = aV
		S = bU
		goto e
	}
	dl = 4
	dm = aV + dl
	bV = bU - dl
	if 3 < uint32(bV) {
		aV = dm
		bU = bV
		goto aI
	}
	dn = dm
	bW = bV
	goto aB
aD:
	T = aW
	goto aE
aF:
	bX = 0
	if da == bX {
		b1 = bX
		goto G
	}
	bY = p + 17
	bZ = T + 1
	dr = da
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if ds == dt {
		goto aK
	}
	b1 = ds - dt
G:
	if b1 == 0 {
		b3 = T
		goto D
	}
	goto aG
aK:
	b0 = 1
	du = dr - b0
	if du != 0 {
		bY = bY + b0
		bZ = bZ + b0
		dr = du
		goto aJ
	}
	b1 = bX
	goto G
aL:
	aZ = dx
	goto u
H:
	m.G0 = ar + 1024
	goto aL
v:
	dx = 0
	goto H
ak:
	aY = h
	b2 = am
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY != 0 {
		goto aN
	}
	dw = an - h
	A = e
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dw) < uint32(A) {
		goto v
	}
	as = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == as {
		dx = A
		goto H
	}
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(am+as))))
	fC = int32(*(*uint8)(unsafe.Add(b, uint32(A+as))))
	if fB == fC {
		as = as + 1
		goto aP
	}
	if A == dw {
		goto v
	}
	fD = int32(*(*uint8)(unsafe.Add(b, uint32(A+h))))
	fE = *(*int32)(unsafe.Add(b, uint32(ar+fD<<2)))
	A = A + fE
	goto aO
aN:
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	*(*int32)(unsafe.Add(b, uint32(ar+fA<<2))) = aY
	dv = 1
	aY = aY - dv
	b2 = b2 + dv
	goto aM
am:
	at = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	au = Fn4978(m, at&-8+24)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(b, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(au))) = 94489280513
	dy = au + 16
	if at != 0 {
		goto aQ
	}
aR:
	fG = 0
	*(*uint8)(unsafe.Add(b, uint32(at+dy))) = uint8(fG)
	b4 = au
	goto an
aQ:
	base.MemoryCopy(m, dy, l0+16, at)
	goto aR
ao:
	base.MemoryCopy(m, b4+(b3-l1)+16, l3, l4)
	goto ap
aS:
	if U == 0 {
		goto aT
	}
	eh = *(*int32)(unsafe.Add(b, uint32(d)+12))
	cq = l4 - eh
	if uint32(eh) < uint32(l4) {
		goto aU
	}
	gf = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ek = gf + cq*U
	m.StepsLeft = a - 1
	cs = Fn4978(m, ek&-8+24)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(cs)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(cs))) = 94489280513
	el = ek
	ac = cs
aV:
	*(*int32)(unsafe.Add(b, uint32(ac)+12)) = el
	em = 16
	en = l0 + em
	gh = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	G = l1 + gh
	gi = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = l1
	i = gi
	ad = ac + em
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i {
	case 0:
		bG = c
		goto w
	case 1:
		goto aX
	default:
	}
	eC = G - c
	if uint32(eC) < uint32(i) {
		goto n
	}
	if base.B2i32(1023 < uint32(eC))&base.B2i32(9 <= uint32(i)) == 0 {
		goto aY
	}
	gA = m.G0
	aC = gA - 1024
	m.G0 = aC
	if uint32(G-c) <= uint32(i-1) {
		goto x
	}
	bE = 0
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bE == 1024 {
		goto a0
	}
	*(*int32)(unsafe.Add(b, uint32(bE+aC))) = i + 1
	bE = bE + 4
	goto aZ
j:
	goto aS
I:
	f = ef + cp
	g = cp
	U = U + 1
	goto ab
s:
	if bk == 0 {
		goto j
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ef = bk
	cp = f9
	goto I
ac:
	V = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	s = av - f
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(s == a0) == a0 {
		goto a1
	}
	B = f
	C = s
	aw = base.B2i32(s != a0)
o:
	if aw == 0 {
		goto J
	}
	dG = V & 255
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if base.B2i32(dG == fR)|base.B2i32(uint32(C) < 4) == 0 {
		goto a2
	}
	dL = B
	cb = C
a3:
	if cb == 0 {
		goto J
	}
	W = dL
	X = cb
f:
	a8 = W
	dM = X
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if V&255 == fT {
		goto a5
	}
	dN = 1
	dO = dM - dN
	if dO != 0 {
		a8 = a8 + dN
		dM = dO
		goto a4
	}
J:
	dP = 0
a6:
	bk = dP
	goto s
a1:
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if fN == V&255 {
		goto a7
	}
	dC = 1
	a1 = s - dC
	b5 = 0
	a2 = f + dC
	if base.B2i32(a2&3 == b5)|base.B2i32(a1 == b5) != 0 {
		B = a2
		C = a1
		aw = base.B2i32(a1 != b5)
		goto o
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if fO == V&255 {
		W = a2
		X = a1
		goto f
	}
	dD = 2
	a3 = s - dD
	b6 = 0
	a4 = f + dD
	if base.B2i32(a4&3 == b6)|base.B2i32(a3 == b6) != 0 {
		B = a4
		C = a3
		aw = base.B2i32(a3 != b6)
		goto o
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if fP == V&255 {
		W = a4
		X = a3
		goto f
	}
	b7 = 3
	a5 = s - b7
	b8 = 0
	a6 = f + b7
	if base.B2i32(a6&b7 == b8)|base.B2i32(a5 == b8) != 0 {
		B = a6
		C = a5
		aw = base.B2i32(a5 != b8)
		goto o
	}
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fQ == V&255 {
		W = a6
		X = a5
		goto f
	}
	dE = 4
	dF = s - dE
	B = f + dE
	C = dF
	aw = base.B2i32(dF != 0)
	goto o
a7:
	W = f
	X = s
	goto f
a2:
	a7 = B
	b9 = C
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fS = *(*int32)(unsafe.Add(b, uint32(a7)))
	dH = fS ^ dG*16843009
	dI = -2139062144
	if (16843008-dH|dH)&dI != dI {
		W = a7
		X = b9
		goto f
	}
	dJ = 4
	dK = a7 + dJ
	ca = b9 - dJ
	if 3 < uint32(ca) {
		a7 = dK
		b9 = ca
		goto a8
	}
	dL = dK
	cb = ca
	goto a3
a5:
	dP = a8
	goto a6
ad:
	dR = g - 2
	dS = av - g
	dT = 1
	dU = g - dT
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(n+dU))))
	k = f
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dS) < uint32(k) {
		goto j
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	t = dS + dT - k
	a9 = 0
	if base.B2i32(k&3 == a9)|base.B2i32(t == a9) == a9 {
		goto ba
	}
	D = k
	E = t
	ax = base.B2i32(t != a9)
p:
	if ax == 0 {
		goto K
	}
	dZ = Y & 255
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(dZ == fZ)|base.B2i32(uint32(E) < 4) == 0 {
		goto bb
	}
	d4 = D
	ci = E
bc:
	if ci == 0 {
		goto K
	}
	Z = d4
	aa = ci
g:
	bh = Z
	d5 = aa
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if Y&255 == f1 {
		goto be
	}
	d6 = 1
	d7 = d5 - d6
	if d7 != 0 {
		bh = bh + d6
		d5 = d7
		goto bd
	}
K:
	ab = 0
bf:
	if ab == 0 {
		goto j
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(ab+dU))))
	if f2 == fU {
		goto bg
	}
bh:
	k = ab + 1
	goto a9
ba:
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if fV == Y&255 {
		goto bi
	}
	dV = 1
	ba = t - dV
	cc = 0
	bb = k + dV
	if base.B2i32(bb&3 == cc)|base.B2i32(ba == cc) != 0 {
		D = bb
		E = ba
		ax = base.B2i32(ba != cc)
		goto p
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if fW == Y&255 {
		Z = bb
		aa = ba
		goto g
	}
	dW = 2
	bc = t - dW
	cd = 0
	bd = k + dW
	if base.B2i32(bd&3 == cd)|base.B2i32(bc == cd) != 0 {
		D = bd
		E = bc
		ax = base.B2i32(bc != cd)
		goto p
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if fX == Y&255 {
		Z = bd
		aa = bc
		goto g
	}
	ce = 3
	be = t - ce
	cf = 0
	bf = k + ce
	if base.B2i32(bf&ce == cf)|base.B2i32(be == cf) != 0 {
		D = bf
		E = be
		ax = base.B2i32(be != cf)
		goto p
	}
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if fY == Y&255 {
		Z = bf
		aa = be
		goto g
	}
	dX = 4
	dY = t - dX
	D = k + dX
	E = dY
	ax = base.B2i32(dY != 0)
	goto p
bi:
	Z = k
	aa = t
	goto g
bb:
	bg = D
	cg = E
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(bg)))
	d0 = f0 ^ dZ*16843009
	d1 = -2139062144
	if (16843008-d0|d0)&d1 != d1 {
		Z = bg
		aa = cg
		goto g
	}
	d2 = 4
	d3 = bg + d2
	ch = cg - d2
	if 3 < uint32(ch) {
		bg = d3
		cg = ch
		goto bj
	}
	d4 = d3
	ci = ch
	goto bc
be:
	ab = bh
	goto bf
bg:
	cj = 0
	if dR == cj {
		cn = cj
		goto L
	}
	ck = dB
	cl = ab + 1
	d8 = dR
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if d9 == ea {
		goto bl
	}
	cn = d9 - ea
L:
	if cn == 0 {
		ef = ab
		cp = g
		goto I
	}
	goto bh
bl:
	cm = 1
	eb = d8 - cm
	if eb != 0 {
		ck = ck + cm
		cl = cl + cm
		d8 = eb
		goto bk
	}
	cn = cj
	goto L
bm:
	bk = ee
	goto s
M:
	m.G0 = ay + 1024
	goto bm
t:
	ee = 0
	goto M
af:
	bj = g
	co = n
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bj != 0 {
		goto bo
	}
	ed = av - g
	F = f
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ed) < uint32(F) {
		goto t
	}
	az = 0
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == az {
		ee = F
		goto M
	}
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(n+az))))
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(F+az))))
	if f5 == f6 {
		az = az + 1
		goto bq
	}
	if F == ed {
		goto t
	}
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(F+g))))
	f8 = *(*int32)(unsafe.Add(b, uint32(ay+f7<<2)))
	F = F + f8
	goto bp
bo:
	f4 = int32(*(*uint8)(unsafe.Add(b, uint32(co))))
	*(*int32)(unsafe.Add(b, uint32(ay+f4<<2))) = bj
	ec = 1
	bj = bj - ec
	co = co + ec
	goto bn
aT:
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if ga&64 != 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(b, uint32(d)))
	eg = gb - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = eg
	if eg != 0 {
		goto b
	}
	ff = d
	goto A
aU:
	ei = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	bl = Fn4992(m, U, cq, ei&-8+24)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if bl != 0 {
		goto br
	}
	cr = 0
	gd = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if gd&64 != 0 {
		al = cr
		goto c
	}
	ge = *(*int32)(unsafe.Add(b, uint32(d)))
	ej = ge - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = ej
	if ej != 0 {
		al = cr
		goto c
	}
	fe = cr
	goto B
br:
	*(*int32)(unsafe.Add(b, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(bl))) = 94489280513
	el = ei + cq*U
	ac = bl
	goto aV
bs:
	if uint32(c) < uint32(G) {
		goto bt
	}
	e3 = ad
bu:
	gH = 0
	*(*uint8)(unsafe.Add(b, uint32(e3))) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if gI&64 != 0 {
		al = ac
		goto c
	}
	gJ = *(*int32)(unsafe.Add(b, uint32(d)))
	e4 = gJ - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e4
	if e4 == 0 {
		fe = ac
		goto B
	}
	al = ac
	goto c
n:
	goto bs
N:
	cO = cN - c
	if cO != 0 {
		goto bv
	}
bw:
	e1 = cO + ad
	if l4 != 0 {
		goto bx
	}
by:
	gG = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gG + 1
	e2 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = cN + e2
	i = e2
	ad = e1 + l4
	goto aW
w:
	if bG == 0 {
		goto n
	}
	cN = bG
	goto N
aX:
	ae = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	u = G - c
	bm = 0
	if base.B2i32(c&3 == bm)|base.B2i32(u == bm) == bm {
		goto bz
	}
	H = c
	I = u
	aA = base.B2i32(u != bm)
q:
	if aA == 0 {
		goto O
	}
	es = ae & 255
	gn = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if base.B2i32(es == gn)|base.B2i32(uint32(I) < 4) == 0 {
		goto bA
	}
	ex = H
	cz = I
bB:
	if cz == 0 {
		goto O
	}
	af = ex
	ag = cz
h:
	bu = af
	ey = ag
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if ae&255 == gq {
		goto bD
	}
	ez = 1
	eA = ey - ez
	if eA != 0 {
		bu = bu + ez
		ey = eA
		goto bC
	}
O:
	eB = 0
bE:
	bG = eB
	goto w
bz:
	gj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if gj == ae&255 {
		goto bF
	}
	eo = 1
	bn = u - eo
	ct = 0
	bo = c + eo
	if base.B2i32(bo&3 == ct)|base.B2i32(bn == ct) != 0 {
		H = bo
		I = bn
		aA = base.B2i32(bn != ct)
		goto q
	}
	gk = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if gk == ae&255 {
		af = bo
		ag = bn
		goto h
	}
	ep = 2
	bp = u - ep
	cu = 0
	bq = c + ep
	if base.B2i32(bq&3 == cu)|base.B2i32(bp == cu) != 0 {
		H = bq
		I = bp
		aA = base.B2i32(bp != cu)
		goto q
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if gl == ae&255 {
		af = bq
		ag = bp
		goto h
	}
	cv = 3
	br = u - cv
	cw = 0
	bs = c + cv
	if base.B2i32(bs&cv == cw)|base.B2i32(br == cw) != 0 {
		H = bs
		I = br
		aA = base.B2i32(br != cw)
		goto q
	}
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if gm == ae&255 {
		af = bs
		ag = br
		goto h
	}
	eq = 4
	er = u - eq
	H = c + eq
	I = er
	aA = base.B2i32(er != 0)
	goto q
bF:
	af = c
	ag = u
	goto h
bA:
	bt = H
	cx = I
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gp = *(*int32)(unsafe.Add(b, uint32(bt)))
	et = gp ^ es*16843009
	eu = -2139062144
	if (16843008-et|et)&eu != eu {
		af = bt
		ag = cx
		goto h
	}
	ev = 4
	ew = bt + ev
	cy = cx - ev
	if 3 < uint32(cy) {
		bt = ew
		cx = cy
		goto bG
	}
	ex = ew
	cz = cy
	goto bB
bD:
	eB = bu
	goto bE
aY:
	eD = i - 2
	eE = G - i
	eF = 1
	eG = i - eF
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(n+eG))))
	l = c
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eE) < uint32(l) {
		goto n
	}
	ah = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	v = eE + eF - l
	bv = 0
	if base.B2i32(l&3 == bv)|base.B2i32(v == bv) == bv {
		goto bI
	}
	J = l
	K = v
	aB = base.B2i32(v != bv)
r:
	if aB == 0 {
		goto P
	}
	eL = ah & 255
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if base.B2i32(eL == gw)|base.B2i32(uint32(K) < 4) == 0 {
		goto bJ
	}
	eQ = J
	cG = K
bK:
	if cG == 0 {
		goto P
	}
	ai = eQ
	aj = cG
i:
	bD = ai
	eR = aj
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gy = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if ah&255 == gy {
		goto bM
	}
	eS = 1
	eT = eR - eS
	if eT != 0 {
		bD = bD + eS
		eR = eT
		goto bL
	}
P:
	ak = 0
bN:
	if ak == 0 {
		goto n
	}
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(ak+eG))))
	if gz == gr {
		goto bO
	}
bP:
	l = ak + 1
	goto bH
bI:
	gs = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if gs == ah&255 {
		goto bQ
	}
	eH = 1
	bw = v - eH
	cA = 0
	bx = l + eH
	if base.B2i32(bx&3 == cA)|base.B2i32(bw == cA) != 0 {
		J = bx
		K = bw
		aB = base.B2i32(bw != cA)
		goto r
	}
	gt = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if gt == ah&255 {
		ai = bx
		aj = bw
		goto i
	}
	eI = 2
	by = v - eI
	cB = 0
	bz = l + eI
	if base.B2i32(bz&3 == cB)|base.B2i32(by == cB) != 0 {
		J = bz
		K = by
		aB = base.B2i32(by != cB)
		goto r
	}
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	if gu == ah&255 {
		ai = bz
		aj = by
		goto i
	}
	cC = 3
	bA = v - cC
	cD = 0
	bB = l + cC
	if base.B2i32(bB&cC == cD)|base.B2i32(bA == cD) != 0 {
		J = bB
		K = bA
		aB = base.B2i32(bA != cD)
		goto r
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if gv == ah&255 {
		ai = bB
		aj = bA
		goto i
	}
	eJ = 4
	eK = v - eJ
	J = l + eJ
	K = eK
	aB = base.B2i32(eK != 0)
	goto r
bQ:
	ai = l
	aj = v
	goto i
bJ:
	bC = J
	cE = K
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gx = *(*int32)(unsafe.Add(b, uint32(bC)))
	eM = gx ^ eL*16843009
	eN = -2139062144
	if (16843008-eM|eM)&eN != eN {
		ai = bC
		aj = cE
		goto i
	}
	eO = 4
	eP = bC + eO
	cF = cE - eO
	if 3 < uint32(cF) {
		bC = eP
		cE = cF
		goto bR
	}
	eQ = eP
	cG = cF
	goto bK
bM:
	ak = bD
	goto bN
bO:
	cH = 0
	if eD == cH {
		cL = cH
		goto Q
	}
	cI = dB
	cJ = ak + 1
	eU = eD
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eV == eW {
		goto bT
	}
	cL = eV - eW
Q:
	if cL == 0 {
		cN = ak
		goto N
	}
	goto bP
bT:
	cK = 1
	eX = eU - cK
	if eX != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eU = eX
		goto bS
	}
	cL = cH
	goto Q
bU:
	bG = e0
	goto w
R:
	m.G0 = aC + 1024
	goto bU
x:
	e0 = 0
	goto R
a0:
	bF = i
	cM = n
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bF != 0 {
		goto bW
	}
	eZ = G - i
	L = c
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eZ) < uint32(L) {
		goto x
	}
	aD = 0
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == aD {
		e0 = L
		goto R
	}
	gC = int32(*(*uint8)(unsafe.Add(b, uint32(n+aD))))
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(L+aD))))
	if gC == gD {
		aD = aD + 1
		goto bY
	}
	if L == eZ {
		goto x
	}
	gE = int32(*(*uint8)(unsafe.Add(b, uint32(L+i))))
	gF = *(*int32)(unsafe.Add(b, uint32(aC+gE<<2)))
	L = L + gF
	goto bX
bW:
	gB = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(aC+gB<<2))) = bF
	eY = 1
	bF = bF - eY
	cM = cM + eY
	goto bV
bv:
	base.MemoryCopy(m, ad, en+(c-l1), cO)
	goto bw
bx:
	base.MemoryCopy(m, e1, l3, l4)
	goto by
bt:
	cP = G - c
	if cP != 0 {
		goto bZ
	}
b0:
	e3 = cP + ad
	goto bu
bZ:
	base.MemoryCopy(m, ad, en+(c-l1), cP)
	goto b0
U:
	cT = 1
	fa = e7 - cT
	if fa != 0 {
		cR = cR + cT
		cS = cS + cT
		e7 = fa
		goto T
	}
	cU = cQ
	goto y
V:
	if e5 != 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(b, uint32(o)))
	fb = gM - 1
	*(*int32)(unsafe.Add(b, uint32(o))) = fb
	if fb == 0 {
		ff = o
		goto A
	}
	goto b
W:
	base.MemoryCopy(m, fd, l3, l4)
	goto X
Y:
	gV = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = gV + 1
	goto Z
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aZ, c, al, P, am, w, a0, an, Q, ao, x, a1, ap, aq, R int32
	var ar, i, a2, y, as, a3, a4, a5, a6, a7, z, a8, at, S, a9, ba int32
	var bb, T, au, j, bc, A, av, bd, be, bf, bg, bh, B, bi, aw, C int32
	var e, D, bj, bk, bl, k, bm, E, ax, bn, bo, bp, bq, br, F, bs int32
	var U, ay, bt, az, s, aA, bu, bv, bw, bx, aB, p, V, aC, by, aD int32
	var t, aE, bz, bA, bB, G, bC, W, bD, aF, bE, bF, X, Y, f, Z int32
	var bG, aa, g, l, bH, q, bI, ab, ac, aG, bJ, r, bK, H, ad, bL int32
	var aH, bM, bN, aI, bO, aJ, bP, bQ, aK, aL, bR, u, ae, aM, aN, bS int32
	var v, bT, bU, bV, bW, bX, bY, aO, bZ, af, aP, b0, b1, b2, b3, b4 int32
	var ag, aQ, n, b5, I, aR, b6, b7, b8, b9, ca, J, ah, aS, o, cb int32
	var K, aT, cc, cd, ce, cf, cg, L, ch, ai, ci, N, aj, cj, aU, ck int32
	var cl, aV, cm, O, ak, cn, aW, co, cp, aX, cq, aY, cr, cs, ct, cu int32
	var cv, cw, d int32
	var cx int64
	h = 0
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if l0 == h {
		goto O
	}
	if l2 == 0 {
		goto P
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(P == al)|base.B2i32(uint32(am) <= uint32(P)) != 0 {
		goto r
	}
	w = P
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(w) {
		goto r
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 25 < uint32((a0-65)&255) {
		w = w + 1
		goto Q
	}
	an = 1
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(Q == 0)|base.B2i32(uint32(ao) <= uint32(Q)) != 0 {
		goto s
	}
	x = Q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) <= uint32(x) {
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 25 < uint32((a1-65)&255) {
		x = x + 1
		goto S
	}
	ap = 1
T:
	if an != 0 {
		goto U
	}
	aq = 4
V:
	if ap != 0 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(R == 0)|base.B2i32(uint32(ar) <= uint32(R)) != 0 {
		goto t
	}
	i = R + 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ar) <= uint32(i) {
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i-2))))
	if a2 == 37 {
		goto Y
	}
Z:
	i = i + 1
	goto X
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
O:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		d = h
		goto b
	}
	d = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn2216(m, l0, p, l3)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = 3
	goto b
v:
	if l1&16 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if N == 0 {
		goto j
	}
	aj = l0 + 60
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cj != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	ck = Fn2223(m, l0+56, aj, l3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ck == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV | 16
j:
	if l1&32 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if O == 0 {
		goto k
	}
	ak = l0 + 68
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cn != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	co = Fn2223(m, l0 - -64, ak, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX | 32
k:
	aY = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cr != 0 {
		d = aY
		goto b
	}
	m.StepsLeft = b - 1
	cs = Fn2225(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	d = aY
	goto b
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(ag == 0)|base.B2i32(uint32(aQ) <= uint32(ag)) != 0 {
		goto x
	}
	n = ag + 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(n) {
		goto x
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(n-2))))
	if b5 == 37 {
		goto ag
	}
ah:
	n = n + 1
	goto af
y:
	if l2 == 0 {
		goto v
	}
	goto w
ai:
	if l1&1 == 0 {
		p = h
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		p = h
		goto l
	}
	ay = l0 + 4
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bt != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bv = Fn2221(m, l0, ay, l3)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto ak
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = aB
l:
	if l1&4 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if V != 0 {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bC != 0 {
		goto c
	}
	W = l0 + 20
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bD != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bE = Fn2223(m, l0+16, W, l3)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 4
an:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) <= uint32(X) {
		goto c
	}
	f = X
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(f) {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((Z-65)&255) <= 25 {
		goto ap
	}
	if Z != 37 {
		aa = f
		goto z
	}
	if uint32(Y) <= uint32(f+3) {
		goto c
	}
	aa = f + 2
z:
	f = aa + 1
	goto ao
P:
	if l1 != 0 {
		goto ai
	}
	d = h
	goto b
r:
	an = 0
	goto R
s:
	ap = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aq = 5
	goto V
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(a9-S) < 2 {
		goto m
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ba != 48 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb | 64
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(T == 0)|base.B2i32(uint32(au) <= uint32(T)) != 0 {
		goto B
	}
	j = T + 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(j) {
		goto B
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	if bc == 37 {
		goto ar
	}
as:
	j = j + 1
	goto aq
W:
	at = aq
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = at
	goto A
au:
	if z == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = a8 | 4
	goto at
e:
	goto au
t:
	z = 0
	goto e
Y:
	y = 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(i-y))))
	if uint32((as-97)&255) < 6 {
		z = y
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((a3-97)&255) < 6 {
		z = y
		goto e
	}
	m.StepsLeft = b - 1
	a4 = Fn2207(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	a6 = Fn2207(m, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2215(m, a4<<4+a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		z = y
		goto e
	}
	goto Z
av:
	if B != 0 {
		goto aw
	}
ax:
	aw = l0 + 48
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(aw)))
	if C == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) <= uint32(e) {
		goto n
	}
	switch e ^ -1 + D {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
o:
	if base.B2i32(e == 0)|base.B2i32(uint32(D) <= uint32(e)) != 0 {
		goto C
	}
	k = e + 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(k) {
		goto C
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k-2))))
	if bm == 37 {
		goto aC
	}
aD:
	k = k + 1
	goto aB
f:
	goto av
B:
	B = 0
	goto f
ar:
	A = 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(j-A))))
	if uint32((av-97)&255) < 6 {
		B = A
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((bd-97)&255) < 6 {
		B = A
		goto f
	}
	m.StepsLeft = b - 1
	be = Fn2207(m, av)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	bg = Fn2207(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn2215(m, be<<4+bg)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		B = A
		goto f
	}
	goto as
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi | 2
	goto ax
n:
	aw = C + 8
	goto ay
p:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs | 8
	goto w
aA:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bk != 46 {
		goto o
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bl == 46 {
		goto p
	}
	goto o
az:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bj != 46 {
		goto o
	}
	goto p
aE:
	if F == 0 {
		goto n
	}
	goto p
g:
	goto aE
C:
	F = 0
	goto g
aC:
	E = 1
	ax = int32(*(*int8)(unsafe.Add(a, uint32(k-E))))
	if uint32((ax-97)&255) < 6 {
		F = E
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((bn-97)&255) < 6 {
		F = E
		goto g
	}
	m.StepsLeft = b - 1
	bo = Fn2207(m, ax)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bq = Fn2207(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn2215(m, bo<<4+bq)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		F = E
		goto g
	}
	goto aD
aj:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(U) {
		goto D
	}
	s = U
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(s) {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32((aA-65)&255) <= 25 {
		goto aG
	}
aH:
	s = s + 1
	goto aF
aI:
	p = h
	goto l
D:
	goto aI
aG:
	bu = aA | 32
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bu)
	goto aH
a:
	m.StepsLeft = b
	return 0
ak:
	m.StepsLeft = b - 1
	Fn2216(m, l0, 0, l3)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 3
	goto b
c:
	if l1&64 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bH != 0 {
		goto aJ
	}
	if g == l {
		goto d
	}
	r = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(r) {
		goto E
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bK != 48 {
		goto E
	}
	r = r + 1
	goto aK
al:
	aC = l0 + 36
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if by != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	bA = Fn2221(m, l0+32, aC, l3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 4
aM:
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	goto c
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(aD) <= uint32(V) {
		goto F
	}
	t = V
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) <= uint32(t) {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((aE-65)&255) <= 25 {
		goto aO
	}
aP:
	t = t + 1
	goto aN
F:
	goto aM
aO:
	bz = aE | 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bz)
	goto aP
am:
	if G == 0 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2228(m, G, aF, G, W)
	a = m.M
	b = m.StepsLeft
G:
	goto an
ap:
	bG = Z | 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	aa = f
	goto z
d:
	if l1&2 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto q
	}
	ad = l0 + 12
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bL != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	bM = Fn2223(m, l0+8, ad, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI | 2
q:
	if l1&8 == 0 {
		goto v
	}
	aJ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP == aJ {
		goto aS
	}
	aK = aJ
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bR != 0 {
		goto aU
	}
	v = aL
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	bT = Fn2223(m, v, v+4, l3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto aX
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2216(m, l0, bW, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 3
	goto b
aJ:
	if g == l {
		goto d
	}
	q = g
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(q) {
		goto H
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bI != 48 {
		goto H
	}
	q = q + 1
	goto aY
aZ:
	if uint32(ab) <= uint32(g) {
		goto d
	}
	ac = l - ab
	if ac != 0 {
		goto a0
	}
a1:
	aG = g + ac
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aG
	goto d
a2:
	ab = q - base.B2i32(q == l)
	goto aZ
H:
	goto a2
a0:
	base.MemoryCopy(m, g, ab, ac)
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r - base.B2i32(r == l)
	goto d
E:
	goto a3
aQ:
	if H == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn2228(m, H, aH, H, ad)
	a = m.M
	b = m.StepsLeft
I:
	goto q
aR:
	m.StepsLeft = b - 1
	Fn2216(m, l0, aI, l3)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = 3
	goto b
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = base.B2i32(bQ == 0)
	goto aT
J:
	aP = 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	b1 = Fn2204(m, l0, aK, int32(uint32(af&8)>>(uint(aP)%32))|base.B2i32(b0 == 1), l3)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn2214(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto y
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = bZ
	goto J
aU:
	u = aL
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto a5
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = u + 4
	if ae == 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn2228(m, ae, aN, ae, aM)
	a = m.M
	b = m.StepsLeft
K:
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	u = bS
	goto a6
aW:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bY | 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	af = aO
	goto J
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	v = bV
	goto aV
a4:
	m.StepsLeft = b - 1
	Fn2216(m, l0, af, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = aP
	goto b
a7:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(ah == 0)|base.B2i32(uint32(aS) <= uint32(ah)) != 0 {
		goto L
	}
	o = ah + 2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(o) {
		goto L
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if cb == 37 {
		goto a9
	}
ba:
	o = o + 1
	goto a8
h:
	goto a7
x:
	J = 0
	goto h
ag:
	I = 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(n-I))))
	if uint32((aR-97)&255) < 6 {
		J = I
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((b6-97)&255) < 6 {
		J = I
		goto h
	}
	m.StepsLeft = b - 1
	b7 = Fn2207(m, aR)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	b9 = Fn2207(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn2215(m, b7<<4+b9)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		J = I
		goto h
	}
	goto ah
bb:
	if J != 0 {
		goto bc
	}
bd:
	ai = 0
	if L == ai {
		d = ai
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci | 32
	d = ai
	goto b
i:
	goto bb
L:
	L = 0
	goto i
a9:
	K = 1
	aT = int32(*(*int8)(unsafe.Add(a, uint32(o-K))))
	if uint32((aT-97)&255) < 6 {
		L = K
		goto i
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((cc-97)&255) < 6 {
		L = K
		goto i
	}
	m.StepsLeft = b - 1
	cd = Fn2207(m, aT)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	cf = Fn2207(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn2215(m, cd<<4+cf)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		L = K
		goto i
	}
	goto ba
bc:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch | 16
	goto bd
aa:
	if N == 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aU == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn2228(m, N, aU, N, aj)
	a = m.M
	b = m.StepsLeft
M:
	goto j
ab:
	m.StepsLeft = b - 1
	Fn2216(m, l0, aV, l3)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = 3
	goto b
ac:
	if O == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn2228(m, O, aW, O, ak)
	a = m.M
	b = m.StepsLeft
N:
	goto k
ad:
	m.StepsLeft = b - 1
	Fn2216(m, l0, aX, l3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = 3
	goto b
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2216(m, l0, cu, l3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d = 3
	goto b
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, c, aP, O, aQ, y, aR, P, aS, Q, R, aT, S, aU, T int32
	var U, aV, V, W, o, X, Y, aW, aX, Z, aY, aZ, a0, aa, a1, a2 int32
	var ab, a3, d, a4, a5, a6, a7, u, ac, a8, e, a9, ba, h, bb, ad int32
	var ae, bc, z, A, v, B, af, ag, ah, bd, ai, aj, ak, al, am, C int32
	var an, ao, ap, aq, be, ar, D, q, bf, as, bg, E, at, au, bh, bi int32
	var av, bj, bk, bl, F, bm, bn, G, bo, bp, H, bq, br, f, l, aw int32
	var bs, ax, ay, bt, bu, az, bv, bw, bx, r, by, aA, bz, I, bA, bB int32
	var bC, s, bD, bE, bF, bG, bH, bI, J, aB, aC, bJ, aD, bK, aE, aF int32
	var bL, bM, bN, K, n, bO, bP, bQ, bR, w, bS, bT, bU, bV, aG, aH int32
	var bW, aI, bX, bY, x, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var L, N, j, k, ca, aJ, cb, aK, cc, cd, ce, cf, cg, p, aL, ch int32
	var t, aM, ci, aN, cj, i int32
	_, _, _, _ = a6, bT, b6, cd
	g = 0
	aO = m.G0
	c = aO - 688
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	m.StepsLeft = b - 1
	aP = Fn10591(m, l2, 8686480)
	a = m.M
	b = m.StepsLeft
	O = aP + l2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aQ != 0 {
		goto o
	}
	y = g
p:
	m.StepsLeft = b - 1
	aR = Fn10591(m, l2, 8686483)
	a = m.M
	b = m.StepsLeft
	P = aR + l2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		goto q
	}
	Q = 0
r:
	if Q != 0 {
		goto s
	}
	if y != 0 {
		o = 1
		goto g
	}
	S = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 34, 8563271, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = S
b:
	m.G0 = c + 688
	m.StepsLeft = b
	return i
o:
	y = O
	goto p
g:
	if l5 == 0 {
		goto h
	}
	X = 8478607
	Y = 8389270
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	aX = Fn10596(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn4501(m, aW, X, aX)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	aZ = Fn10596(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn4501(m, aY, Y, aZ)
	a = m.M
	b = m.StepsLeft
	aa = a0
u:
	if aa == 0 {
		goto h
	}
	if o == 1 {
		goto v
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 36, 8563461, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	i = ab
	goto b
w:
	T = 97
	m.StepsLeft = b - 1
	U = Fn10588(m, l2, T)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aV == T {
		goto x
	}
	V = 0
y:
	if V != 0 {
		goto z
	}
	W = 2
A:
	o = W
	goto g
q:
	Q = P
	goto r
s:
	if y == 0 {
		goto w
	}
	R = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 36, 8442198, R)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		i = R
		goto b
	}
a:
	m.StepsLeft = b
	return 0
x:
	V = U
	goto y
z:
	W = 3
	goto A
h:
	m.StepsLeft = b - 1
	d = Fn2773(m, l0, l1, l3, l5, c+128, c+684, c+136, c+132)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn3130(m, d, 8761843, 8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = c + 160
	m.StepsLeft = b - 1
	ac = Fn2774(m, d, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if uint32(ac-300) < 4294967196 {
		L = e
		N = ac
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a9
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761770, c+112)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn2774(m, d, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if o == 1 {
		goto C
	}
	if o != 2 {
		f = h
		l = g
		goto d
	}
	E = 0
	if l5 == E {
		G = E
		goto j
	}
	at = 8478607
	au = 8539484
	bh = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bi = Fn10596(m, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	av = Fn4501(m, bh, at, bi)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	bk = Fn10596(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bl = Fn4501(m, bj, au, bk)
	a = m.M
	b = m.StepsLeft
	F = bl
E:
	if F == 0 {
		G = E
		goto j
	}
	m.StepsLeft = b - 1
	bm = Fn4685(m, F)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = bm
j:
	if 99 < uint32(h-200) {
		f = h
		l = g
		goto d
	}
	if G != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 18, 8594696, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 20
	j = e
	k = h
c:
	m.StepsLeft = b - 1
	Fn2672(m, j)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aJ = k
G:
	if d != 0 {
		goto H
	}
I:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if cf != 0 {
		goto J
	}
K:
	p = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aL == p {
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 54, 8625788, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aM&64 != 0 {
		i = p
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = ci - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		i = p
		goto b
	}
	if aM&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = p
	goto b
t:
	aa = 0
	goto u
v:
	m.StepsLeft = b - 1
	a1 = Fn2761(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = a1
	goto b
i:
	if L == 0 {
		aJ = N
		goto G
	}
	j = L
	k = N
	goto c
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+684))
	L = a5
	N = 0
	goto i
d:
	m.StepsLeft = b - 1
	aw = Fn2775(m, d, c+144, c+140)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aw == 0 {
		j = e
		k = f
		goto c
	}
	if o == 1 {
		goto M
	}
	if o == 2 {
		goto N
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bI
	J = f
k:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB != 0 {
		goto O
	}
	aC = 8683458
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 160
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761569, c+48)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aD == 0 {
		goto Q
	}
	aF = aD
R:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	m.StepsLeft = b - 1
	bL = Fn4445(m, c+120, 0, 8603124, c+32)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	K = 0
	m.StepsLeft = b - 1
	n = Fn814(m, bN, bL, 8, 2, K, K, l5, c+124, K)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4930(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if n == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	w = Fn2774(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if base.B2i32(w == 125)|base.B2i32(w == 150) == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn3161(m, n, l5)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if l5 == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aG == 0 {
		goto f
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = aH
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l5)))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bX | 1
	bY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bY == aH {
		goto f
	}
	x = 0
	m.StepsLeft = b - 1
	Fn3125(m, l5, 7, x, x, x, x, l)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	b1 = Fn815(m, n, 57, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if 0 <= b1 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 56, 8563501, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn3120(m, n, 3)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(b8)
	j = e
	k = w
	goto c
C:
	if !(4294967196 <= uint32(h-300)) {
		*(*int32)(unsafe.Add(a, _consts[13])) = 44
		j = e
		k = h
		goto c
	}
	ad = 32
	m.StepsLeft = b - 1
	ae = Fn10588(m, u, ad)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bc == ad {
		goto W
	}
	z = 0
X:
	if z == 0 {
		f = h
		l = g
		goto d
	}
	A = z + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = A + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = B & 255
	if base.B2i32(af == 32)|base.B2i32(4294967290 < uint32(B-14)) != 0 {
		A = v
		goto Y
	}
	ag = 1
	switch af - 43 {
	case 0:
		ah = ag
		goto m
	default:
	case 2:
		goto Z
	}
	ai = v - 1
	aj = B
	ak = ag
aa:
	al = 0
	am = aj - 48
	if uint32(am) <= 9 {
		goto ab
	}
	D = al
ac:
	if ak != 0 {
		goto ad
	}
	q = D
ae:
	if l5 == 0 {
		f = h
		l = q
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bf == 0 {
		f = h
		l = q
		goto d
	}
	as = 0
	m.StepsLeft = b - 1
	Fn3125(m, l5, 5, as, u, h, as, q)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = h
	l = q
	goto d
W:
	z = ae
	goto X
m:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	ai = v
	aj = bd
	ak = ah
	goto aa
Z:
	ah = 0
	goto m
ab:
	C = ai + 1
	an = am
	ao = al
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 10
	aq = ao*ap - an
	be = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ar = be - 48
	if uint32(ar) < uint32(ap) {
		C = C + 1
		an = ar
		ao = aq
		goto af
	}
	D = aq
	goto ac
ad:
	q = 0 - D
	goto ae
D:
	F = 0
	goto E
F:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bo
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761781, c+96)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn2774(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if uint32(H-300) < 4294967196 {
		j = e
		k = H
		goto c
	}
	f = H
	l = g
	goto d
M:
	if l5 == 0 {
		s = f
		goto e
	}
	ax = 8478607
	ay = 8441312
	bt = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bu = Fn10596(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn4501(m, bt, ax, bu)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	bw = Fn10596(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn4501(m, bv, ay, bw)
	a = m.M
	b = m.StepsLeft
	r = bx
ah:
	if r == 0 {
		s = f
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if by != 4 {
		s = f
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA <= 0 {
		s = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aA
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761695, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn2774(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 4294967195 < uint32(I-400) {
		s = I
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 57, 8603388, c - -64)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	j = e
	k = I
	goto c
e:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bE
	J = s
	goto k
ag:
	r = 0
	goto ah
N:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bG
	J = f
	goto k
O:
	aC = aB + 16
	goto P
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = bK + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aE
	aF = aE
	goto R
S:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bR)
	j = e
	k = J
	goto c
T:
	m.StepsLeft = b - 1
	bT = Fn3120(m, n, 3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = e
	k = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = d
	m.StepsLeft = b - 1
	Fn2672(m, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = n
	goto b
U:
	m.StepsLeft = b - 1
	b3 = Fn816(m, n, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if 0 <= b3 {
		goto l
	}
	goto V
H:
	if l5 == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cb == 0 {
		goto n
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn3125(m, l5, 9, 2, c+160, aJ, aK, aK)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	cd = Fn3120(m, d, 3)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 160
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 60, 8455820, c+16)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn10608(m, t)
	a = m.M
	b = m.StepsLeft
	i = p
	goto b
}
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, B, e, ar, C, i, as, D, at, au, E, f, F, av, G int32
	var H, I, J, l, s, aw, n, ax, ay, az, aA, K, t, aB, L, N int32
	var O, aC, aD, aE, u, aF, P, aG, o, aH, aI, v, w, Q, R, S int32
	var x, T, U, V, aJ, j, aK, p, aL, aM, aN, aO, aP, W, y, aQ int32
	var aR, aS, aT, aU, X, aV, aW, aX, aY, aZ, a0, Y, a1, a2, Z, aa int32
	var a3, ab, z, a4, ac, g, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var A, bf, bg, ad, bh, h, ae, q, k, af, ag, ah, r, ai, aj, ak int32
	var al, d, am, bi, bj, bk, bl, bm, bn, bo, bp, an, bq, ao, br int32
	var ap, bs, bt, bu int64
	_, _, _, _, _, _, _, _ = aC, aK, aR, aT, a9, bd, bk, bm
	aq = m.G0
	c = aq - 240
	m.G0 = c
	m.StepsLeft = b - 1
	B = Fn325(m, 8519024, 13)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto n
	}
	e = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	ar = m.G0
	C = 16
	i = ar - C
	m.G0 = i
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(as)
	m.StepsLeft = b - 1
	D = Fn323(m, 8522585, 8, i+15)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	m.G0 = i + C
	if D != 0 {
		goto p
	}
	E = at
q:
	if au != 0 {
		goto r
	}
	f = 0
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = F
	if f == F {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto t
	}
	H = 8614188
u:
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	if I == -1 {
		goto v
	}
	L = I
w:
	N = L
x:
	*(*int32)(unsafe.Add(a, uint32(c+208))) = l1
	if l3 != 0 {
		goto y
	}
	O = 8762000
z:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	m.StepsLeft = b - 1
	aC = Fn4445(m, c+228, 0, 8458033, c+192)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l3 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	u = aE
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn10591(m, u, 8761897)
	a = m.M
	b = m.StepsLeft
	P = aF + u
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG != 0 {
		goto B
	}
	o = 0
C:
	if o == 0 {
		goto i
	}
	aH = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aH)
	u = o
	goto A
n:
	e = B + 16
	goto o
p:
	E = D
	goto q
r:
	f = E
	goto s
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a0 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	if Y != 0 {
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if a2 != 0 {
		goto F
	}
	Z = 8761897
G:
	aa = Z
H:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if a3 != 1 {
		h = l3
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto I
	}
	z = 8614188
J:
	m.StepsLeft = b - 1
	a4 = Fn10596(m, z)
	a = m.M
	b = m.StepsLeft
	ac = 0
	m.StepsLeft = b - 1
	g = Fn1590(m, z, a4, ac, ac)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l3 == 0 {
		goto j
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a6 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn2789(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = g + 16
	m.StepsLeft = b - 1
	a9 = Fn4445(m, c+232, 0, 8454428, c+160)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
K:
	A = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		h = A
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		h = A
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	h = A
f:
	if h == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		goto g
	}
	q = base.I32_extend8_s(ae)
	if base.B2i32(q < 33)|base.B2i32(q == 58)|base.B2i32(q&255 == 127) != 0 {
		goto b
	}
	k = h
	af = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af & 255
	switch ah - 10 {
	case 0:
		goto M
	case 1, 2:
		d = ag
		goto c
	case 3:
		goto N
	default:
	}
	if ah == 0 {
		goto g
	}
	d = ag
c:
	am = k + d
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	k = am
	af = bi
	goto L
t:
	H = G + 16
	goto u
v:
	J = 12716208
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == 0 {
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if s != 0 {
		goto Q
	}
R:
	J = l + 32
	goto O
S:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if ay == 0 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if az != 149 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aA != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	if K != 0 {
		t = K
		goto k
	}
h:
	t = n
k:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	L = aB
	goto w
P:
	N = 0
	goto x
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 1 {
		goto S
	}
	goto R
T:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+68))
	t = ax
	goto k
y:
	O = l3
	goto z
a:
	m.StepsLeft = b
	return 0
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aI == 6 {
		goto U
	}
V:
	V = c + 216
	aJ = m.G0
	j = aJ - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ap = 1000000000
	m.StepsLeft = b - 1
	aK = Fn10427(m, 0, ap, j+8)
	a = m.M
	b = m.StepsLeft
	bs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bt = base.I64_div_u_s(bs, ap)
	if V != 0 {
		goto W
	}
X:
	m.G0 = j + 16
	bu = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	p = Fn1107(m, 8570040, 13, bu, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8761975
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = p + 16
	aM = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aM
	m.StepsLeft = b - 1
	aN = Fn4445(m, c+224, 0, 8454629, c+176)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	W = 0
	m.StepsLeft = b - 1
	y = Fn3160(m, f+16, 8613439, 1032, W, W)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y != 0 {
		goto Y
	}
Z:
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X&64 != 0 {
		goto l
	}
	if X&128 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	m.StepsLeft = b - 1
	Fn4930(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4930(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
B:
	o = P
	goto C
U:
	v = f + 16
	w = 8522339
	Q = 6
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R == S {
		goto ad
	}
	U = R - S
ae:
	if U == 0 {
		goto ab
	}
	goto V
ad:
	x = 1
	T = Q - x
	if T != 0 {
		v = v + x
		w = w + x
		Q = T
		goto ac
	}
	U = 0
	goto ae
W:
	*(*int64)(unsafe.Add(a, uint32(V))) = bt
	goto X
Y:
	m.StepsLeft = b - 1
	aR = Fn3130(m, y, aP, aN)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn3120(m, y, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto l
d:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if ao != 0 {
		goto af
	}
m:
	m.G0 = c + 240
	m.StepsLeft = b
	return 0
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if a1 != 4 {
		aa = 8761975
		goto H
	}
	goto E
F:
	Z = 8761975
	goto G
I:
	z = ab + 16
	goto J
j:
	m.StepsLeft = b - 1
	bb = Fn2789(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = g + 16
	m.StepsLeft = b - 1
	bd = Fn4445(m, c+232, 0, 8454836, c+144)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
b:
	an = 0
	m.StepsLeft = b - 1
	Fn10345(m, an, 2, 8473906, an)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
g:
	if e == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bj == 0 {
		goto d
	}
	if l4 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = e
ah:
	bm = 29503468
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = 52
	if l4 != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8704264, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
ak:
	if ai != 0 {
		d = r
		goto c
	}
	goto b
M:
	ak = 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch al - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		d = ak
		goto c
	default:
	}
	if al == 0 {
		goto b
	}
	d = ak
	goto c
N:
	r = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch ai - 10 {
	case 0:
	case 1, 2:
		d = r
		goto c
	case 3:
		goto b
	default:
		goto ak
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	switch aj - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		d = r
		goto c
	default:
	}
	if aj != 0 {
		d = r
		goto c
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l4 + 16
	m.StepsLeft = b - 1
	bk = Fn4445(m, c+236, 0, 8456235, c+128)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ah
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	Fn4930(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aj
af:
	m.StepsLeft = b - 1
	Fn4930(m, ao)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn2859(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, c, Y, aR, v, aS, aT, Z, aa, aU, w, p, ab, x, aV int32
	var ac, ad, aW, ae, q, aX, aY, af, y, aZ, a0, ag, a1, a2, z, A int32
	var B, C, D, E, F, a3, G, a4, a5, a6, H, ah, a7, a8, j, a9 int32
	var ai, ba, I, bb, J, K, aj, bc, L, ak, al, bd, be, r, am, bf int32
	var N, d, bg, an, ao, bh, ap, aq, ar, bi, bj, bk, as, at, k, bl int32
	var s, O, bm, au, e, f, av, bn, bo, bp, bq, br, bs, bt, aw, bu int32
	var bv, P, Q, R, S, bw, t, ax, bx, ay, az, by, g, bz, bA, bB int32
	var bC, bD, bE, aA, bF, bG, aB, aC, bH, bI, aD, bJ, l, aE, bK, u int32
	var bL, T, aF, bM, bN, bO, bP, bQ, bR, bS, aG, bT, bU, U, V, aH int32
	var bV, bW, bX, aI, bY, bZ, aJ, b0, b1, aK, b2, b3, b4, aL, b5, W int32
	var b6, b7, b8, b9, ca, aM, cb, cc, cd, ce, cf, cg, ch, aN, ci, aO int32
	var n, cj, ck, o, cl, cm, i, cn, aP, co, cp, X int32
	var cq, cr, cs, ct int64
	_, _, _, _, _, _, _, _, _ = a9, bf, bj, bp, bA, bC, b7, cc, cf
	h = 0
	aQ = m.G0
	c = aQ - 192
	m.G0 = c
	cq = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(c)+181)) = cq
	cr = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = h
	base.MemoryFill(m, c+8, h, int32(144))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y&-2 != 2 {
		goto p
	}
	v = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto q
	}
	Z = 1
	m.StepsLeft = b - 1
	aa = Fn689(m, v, Z)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aa != 0 {
		w = aa
		goto g
	}
	z = v
	A = 4
	B = Z
h:
	C = z
	D = A
	E = B
	F = 9
i:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, D, C)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
e:
	G = af + 16
	m.StepsLeft = b - 1
	a4 = Fn1424(m, G)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto r
	}
	if 4294966241 <= uint32(x) {
		goto s
	}
	H = 8608286
	ah = 0
	a7 = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	m.StepsLeft = b - 1
	a8 = Fn10582(m, 8608688, a7, 4)
	a = m.M
	b = m.StepsLeft
	if a8 == ah {
		goto t
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	a9 = base.B2i32(j == 114)
	if j == 114 {
		goto u
	}
	ai = 268435456
v:
	m.StepsLeft = b - 1
	ba = Fn10587(m, H, 43)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto w
	}
	I = ai
x:
	m.StepsLeft = b - 1
	bb = Fn10587(m, H, 120)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto y
	}
	J = I
z:
	if j == 114 {
		goto A
	}
	K = J | 4096
B:
	if j == 119 {
		goto C
	}
	aj = K
D:
	bc = m.G0
	L = bc - 16
	m.G0 = L
	m.StepsLeft = b - 1
	ak = Fn10440(m, G, L+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	al = -1
	if ak == al {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	be = Fn10436(m, ak, bd, aj|base.B2i32(j == 97))
	a = m.M
	b = m.StepsLeft
	r = be
F:
	m.G0 = L + 16
	if r < 0 {
		N = ah
		goto j
	}
	m.StepsLeft = b - 1
	am = Fn10536(m, r, H)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		N = am
		goto j
	}
	m.StepsLeft = b - 1
	bf = Fn10426(m, r)
	a = m.M
	b = m.StepsLeft
	N = 0
j:
	d = N
G:
	if d == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if 2 <= an {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aq < 0 {
		goto J
	}
	ar = aq
K:
	m.StepsLeft = b - 1
	bi = Fn10416(m, ar, c+8)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto L
	}
	as = x + 1054
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	k = Fn4981(m, 1, as, at&-8+24)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = as + at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	O = k + 16
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = O
	if s != 0 {
		goto M
	}
N:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+156))
	au = bm
	e = s + O
	f = k
	av = c + 152
O:
	m.StepsLeft = b - 1
	bn = Fn2860(m, d, au, av, e)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 255 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bt != 0 {
		goto Q
	}
	aw = 0
R:
	m.StepsLeft = b - 1
	bu = Fn2860(m, d, bs, aw, e)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 216 {
		goto c
	}
	P = 0
	Q = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R&1 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bw != 0 {
		goto S
	}
	t = 0
T:
	m.StepsLeft = b - 1
	ax = Fn2860(m, d, S, t, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ax == -1 {
		goto d
	}
	ay = ax
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != 255 {
		goto V
	}
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn10547(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 255 {
		goto X
	}
	if base.B2i32(g == -1)|base.B2i32(g == 217) != 0 {
		goto d
	}
	bC = base.B2i32(g == 237)
	if g == 237 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bE != 0 {
		goto Y
	}
	aA = 0
Z:
	m.StepsLeft = b - 1
	bF = Fn2861(m, bD, g&255, aA, e)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF < 0 {
		goto c
	}
	if g != 218 {
		goto aa
	}
	aJ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if b1 != 0 {
		goto ab
	}
	aK = aJ
ac:
	m.StepsLeft = b - 1
	Fn2863(m, d, b0, aK, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	R = aJ
	goto k
p:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		C = h
		D = h
		E = h
		F = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	p = l0 - -64
	ab = 16
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV != 6 {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if ae != 0 {
		q = ae
		goto m
	}
	af = 0
ae:
	if Y == 2 {
		goto e
	}
	y = l0 + 80
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aZ == 4 {
		goto af
	}
	ag = 3
	m.StepsLeft = b - 1
	a1 = Fn696(m, y, c+156, ag)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto e
	}
	z = y
	A = 0
	B = ag
	goto h
q:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aT
	goto g
m:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	aY = Fn10596(m, q+16)
	a = m.M
	b = m.StepsLeft
	if aX == aY {
		af = q
		goto ae
	}
	C = p
	D = ab
	E = 2
	F = 9
	goto i
ad:
	ac = 2
	m.StepsLeft = b - 1
	ad = Fn689(m, p, ac)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ad == 0 {
		z = p
		A = ab
		B = ac
		goto h
	}
	q = ad
	goto m
af:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a0
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8560143, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	d = 0
	goto G
u:
	ai = 67108864
	goto v
w:
	I = 335544320
	goto x
y:
	J = I | 16384
	goto z
A:
	K = J
	goto B
C:
	aj = K | 32768
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[13])) = 44
	r = al
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457295, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bh != 0 {
		goto ag
	}
	ap = ao
ah:
	au = an
	e = ao
	f = h
	av = ap
	goto O
ag:
	ap = c + 152
	goto ah
J:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8
	ar = -1
	goto K
L:
	m.StepsLeft = b - 1
	bj = Fn10545(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	base.MemoryFill(m, O, int32(0), s)
	goto N
P:
	m.StepsLeft = b - 1
	bp = Fn10545(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if f != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ai:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto aj
d:
	m.StepsLeft = b - 1
	cf = Fn10545(m, d)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if ch <= 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	m.StepsLeft = b - 1
	cc = Fn10545(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if f != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	aw = c + 152
	goto R
S:
	t = c + 152
	goto T
V:
	m.StepsLeft = b - 1
	az = Fn2860(m, d, S, t, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if az != -1 {
		ay = az
		goto U
	}
	goto d
X:
	m.StepsLeft = b - 1
	bA = Fn2861(m, S, 255, t, e)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto W
l:
	W = 0
	m.StepsLeft = b - 1
	Fn2862(m, d, W, W, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn10547(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ca != 0 {
		goto an
	}
	aM = 0
ao:
	m.StepsLeft = b - 1
	Fn2863(m, d, b9, aM, e)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	R = W
	goto k
Y:
	aA = c + 152
	goto Z
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if b4 != 0 {
		goto aq
	}
	aL = 0
ar:
	m.StepsLeft = b - 1
	Fn2862(m, d, b3, aL, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto f
aa:
	if g == 237 {
		goto l
	}
	if 2 <= uint32(g-224) {
		goto ap
	}
	aB = 1
	if P&aB != 0 {
		P = aB
		goto f
	}
	aC = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bI != 0 {
		goto as
	}
	aD = aC
at:
	m.StepsLeft = b - 1
	Fn2862(m, d, bH, aD, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	l = Q&1 + Q
	aE = l + 28
	*(*uint8)(unsafe.Add(a, uint32(c)+163)) = uint8(aE)
	bK = int32(uint32(aE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+162)) = uint8(bK)
	u = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bL != 0 {
		goto av
	}
	T = 0
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if u == 28 {
		goto ax
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+160+u))))
	m.StepsLeft = b - 1
	bN = Fn2861(m, aF, bM, T, e)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 0 <= bN {
		u = u + 1
		goto au
	}
	goto c
as:
	aD = c + 152
	goto at
ax:
	m.StepsLeft = b - 1
	bP = Fn2861(m, aF, int32(uint32(l)>>8)&255, T, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP < 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bS != 0 {
		goto ay
	}
	aG = 0
az:
	m.StepsLeft = b - 1
	bT = Fn2861(m, bR, l&255, aG, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT < 0 {
		goto c
	}
	U = l
	V = w + 16
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto aB
	}
	P = 1
	Q = l
	goto f
av:
	T = c + 152
	goto aw
ay:
	aG = c + 152
	goto az
aB:
	aH = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bX != 0 {
		goto aC
	}
	aI = 0
aD:
	m.StepsLeft = b - 1
	bY = Fn2861(m, bW, bV, aI, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if 0 <= bY {
		U = U - aH
		V = V + aH
		goto aA
	}
	goto c
aC:
	aI = c + 152
	goto aD
ab:
	aK = c + 152
	goto ac
aq:
	aL = c + 152
	goto ar
an:
	aM = c + 152
	goto ao
al:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto am
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ci)
	aO = f + 16
	n = aN - aO
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cj&64 != 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if ck != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	o = Fn4983(m, f, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	cm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cm & -513
	X = o
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto b
n:
	m.StepsLeft = b - 1
	i = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aP = n + 1
	if aP != 0 {
		goto aE
	}
aF:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if co&64 != 0 {
		X = i
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cp - 1
	X = i
	goto o
aE:
	base.MemoryCopy(m, i+16, aO, aP)
	goto aF
}
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, aY, I, aZ, c, ac, ad, t, ae, J, af, a0, K, a1, ag, L int32
	var a2, d, N, ah, ai, aj, ak, O, u, al, am, an, P, v, ao, ap int32
	var Q, R, w, aq, ar, f, g, n, h, a3, x, y, S, T, as, U int32
	var at, au, V, z, A, B, j, k, l, C, D, av, aw, W, ax, ay int32
	var az, E, F, a4, a5, a6, a7, X, a8, a9, ba, bb, bc, aA, o, p int32
	var bd, aB, be, bf, bg, bh, bi, Y, aC, aD, bj, bk, q, aE, aF, bl int32
	var bm, bn, bo, Z, bp, aa, bq, br, aG, aH, r, s, bs, aI, bt, aJ int32
	var bu, aK, e, aL, aM, aN, aO, bv, bw, aP, aQ, bx, aR, aS, by, G int32
	var bz, bA, aT, bB, bC, bD, bE, bF, bG, H, aU, bH, bI, ab, aV, bJ int32
	var i, aW int32
	_, _, _, _ = a5, a8, bD, bI
	if l3&1024 == 0 {
		goto n
	}
o:
	I = 0
	aZ = m.G0
	c = aZ - 4160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	ac = -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ad - 114 {
	case 0:
		ae = 1
		J = I
		goto h
	case 1, 2, 3, 4:
		L = ac
		goto i
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
	switch ad - 97 {
	case 0:
		goto r
	default:
		L = ac
	case 2:
		goto s
	}
i:
	if L == -1 {
		goto t
	}
	if l3&16384 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	a6 = Fn1421(m, l1, c - -64)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto j
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l3&2048 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c - -64
	m.StepsLeft = b - 1
	a8 = Fn4445(m, c+52, 0, 8454739, c+32)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bb = Fn3116(m, ba, c+56)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	switch bb {
	case 0:
		goto x
	case 1:
		goto f
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 438
	bi = m.G0
	Y = bi - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aC = Fn10440(m, c - -64, Y+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	aD = -1
	if aC == aD {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bk = Fn10436(m, aC, bj, X)
	a = m.M
	b = m.StepsLeft
	q = bk
z:
	m.G0 = Y + 16
	if q != -1 {
		goto A
	}
B:
	ab = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aV == ab {
		i = ab
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	i = ab
b:
	m.G0 = c + 4160
	aW = i
C:
	m.StepsLeft = b
	return aW
n:
	m.StepsLeft = b - 1
	aX = Fn1424(m, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		aW = 0
		goto C
	}
	goto o
a:
	m.StepsLeft = b
	return 0
h:
	if ae != 0 {
		goto D
	}
	af = J | 268435456
E:
	m.StepsLeft = b - 1
	a0 = Fn10587(m, l2, 43)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto F
	}
	K = af
G:
	m.StepsLeft = b - 1
	a1 = Fn10587(m, l2, 110)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto H
	}
	ag = K
I:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ag
	L = 0
	goto i
d:
	ae = 0
	J = t
	goto h
s:
	t = 4096
	goto d
q:
	t = 20480
	goto d
r:
	t = 4097
	goto d
p:
	t = 36864
	goto d
D:
	af = 67108864
	goto E
F:
	K = J | 335544320
	goto G
H:
	ag = K | 4
	goto I
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn3059(m, 12485824, 0, l3, 34, 8501719, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = I
	goto b
j:
	i = 0
	goto b
u:
	d = c - -64
	N = 4095
	if (d^l1)&3 != 0 {
		goto J
	}
	ah = 0
	if base.B2i32(l1&3 == ah)|0 == ah {
		goto K
	}
	f = l1
	g = N
	n = 1
	h = d
e:
	if n == 0 {
		E = f
		F = h
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(a3 == 0)|base.B2i32(uint32(g) < 4) != 0 {
		z = f
		A = h
		B = g
		goto k
	}
	x = f
	y = h
	S = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	as = -2139062144
	if (16843008-T|T)&as != as {
		j = x
		k = y
		l = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	U = 4
	at = y + U
	au = x + U
	V = S - U
	if 3 < uint32(V) {
		x = au
		y = at
		S = V
		goto L
	}
	z = au
	A = at
	B = V
k:
	if B == 0 {
		E = z
		F = A
		goto g
	}
	j = z
	k = A
	l = B
c:
	C = j
	D = k
	av = l
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aw)
	if aw == 0 {
		E = C
		F = D
		goto g
	}
	W = 1
	ax = D + W
	ay = C + W
	az = av - W
	if az != 0 {
		C = ay
		D = ax
		av = az
		goto M
	}
	E = ay
	F = ax
g:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a4)
	m.StepsLeft = b - 1
	a5 = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	goto v
J:
	z = l1
	A = d
	B = N
	goto k
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	if ai == 0 {
		goto N
	}
	aj = 4094
	ak = 1
	O = d + ak
	u = l1 + ak
	if base.B2i32(u&3 == 0)|0 != 0 {
		f = u
		g = aj
		n = 1
		h = O
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(al)
	if al == 0 {
		j = u
		k = O
		l = aj
		goto c
	}
	am = 4093
	an = 2
	P = d + an
	v = l1 + an
	if base.B2i32(v&3 == 0)|0 != 0 {
		f = v
		g = am
		n = 1
		h = P
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ao)
	if ao == 0 {
		j = v
		k = P
		l = am
		goto c
	}
	ap = 4092
	Q = 3
	R = d + Q
	w = l1 + Q
	if base.B2i32(w&Q == 0)|0 != 0 {
		f = w
		g = ap
		n = 1
		h = R
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aq)
	if aq == 0 {
		j = w
		k = R
		l = ap
		goto c
	}
	ar = 4
	f = l1 + ar
	g = 4091
	n = 1
	h = d + ar
	goto e
N:
	j = l1
	k = d
	l = N
	goto c
f:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn4930(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i = bh
	goto b
x:
	if l4 == 0 {
		goto f
	}
	aA = c - -64
	m.StepsLeft = b - 1
	o = Fn10596(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn4978(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	aB = p + 16
	if o != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aB))) = uint8(be)
	goto f
O:
	base.MemoryCopy(m, aB, aA, o)
	goto P
y:
	*(*int32)(unsafe.Add(a, _consts[13])) = 44
	q = aD
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = l3 & 128
	if aF != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bn = Fn3024(m, q, l2, aE, base.B2i32(X&1 == 0))
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Z = bn
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bp == 1 {
		goto S
	}
	aG = Z
T:
	if aG != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bI = Fn10426(m, q)
	a = m.M
	b = m.StepsLeft
	goto B
Q:
	m.StepsLeft = b - 1
	bl = Fn3023(m, q, l2, aE)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = bl
	goto R
S:
	aa = 0
	m.StepsLeft = b - 1
	Fn2994(m, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aG = br
	goto T
U:
	if l4 != 0 {
		goto V
	}
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aJ != 0 {
		goto X
	}
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aF != 0 {
		goto Z
	}
	H = aK
aa:
	if l3&32768 == 0 {
		i = H
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bH | 8
	i = H
	goto b
V:
	aH = c - -64
	m.StepsLeft = b - 1
	r = Fn10596(m, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aI = s + 16
	if r != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aI))) = uint8(bt)
	goto W
ab:
	base.MemoryCopy(m, aI, aH, r)
	goto ac
X:
	m.StepsLeft = b - 1
	Fn4930(m, aJ)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Y
Z:
	e = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1|aM&16 != 0 {
		goto ad
	}
	aN = aL
ae:
	if aN == 0 {
		goto af
	}
	aS = aL
ag:
	if aS != 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if by&61440 == 32768 {
		goto l
	}
	if l4 != 0 {
		goto ah
	}
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bD = Fn3120(m, bC, 3)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto j
l:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bF | 16
	bG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = bG
	goto aa
ad:
	aN = aM & 4
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO != 0 {
		goto aj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = bw
ak:
	m.StepsLeft = b - 1
	aQ = Fn10416(m, aP, e+32)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ != 0 {
		goto al
	}
	aR = 4
am:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bx&-5 | aR
	aS = aQ
	goto ag
aj:
	m.StepsLeft = b - 1
	bv = Fn10548(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = bv
	goto ak
al:
	aR = 0
	goto am
ah:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bz&64 != 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	aT = bA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, G)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ai
}
func Fn3068(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, cq, d, a1, a2, cr, aa, cs, a3, a4, ct, a5, ab, a6, cu, cv int32
	var a7, cw, a8, a9, ba, cx, ac, ad, ae, af, cy, ag, bb, bc, cz, cA int32
	var cB, cC, ah, E, bd, n, e, f, r, o, k, i, j, aG, cD, s int32
	var c, cE, be, bf, bg, cF, cG, cH, cI, bh, cJ, bi, cK, cL, cM, bj int32
	var cN, cO, h, bk, cP, cQ, cR, cS, t, cT, bl, bm, ai, aH, cU, cV int32
	var bn, cW, cX, bo, bp, cY, cZ, c0, c1, p, c2, bq, br, bs, c3, aj int32
	var aI, c4, bt, bu, bv, bw, aJ, bx, aK, by, bz, ak, bA, c5, bB, bC int32
	var bD, bE, bF, u, c6, bG, c7, c8, bH, g, bI, bJ, bK, aL, bL, aM int32
	var F, G, aN, c9, da, bM, bN, bO, al, am, db, dc, dd, bP, bQ, aO int32
	var bR, aP, H, I, aQ, de, df, bS, bT, bU, an, ao, dg, dh, di, bV int32
	var dj, J, ap, bW, aR, K, L, aS, dk, dl, bX, bY, bZ, aq, ar, dm int32
	var dn, do, b0, aT, b1, aU, N, O, aV, dp, dq, b2, b3, b4, as, at int32
	var dr, ds, dt, b5, b6, au, du, P, dv, dw, dx, b7, dy, dz, dA, q int32
	var dB, dC, aW, b8, av, b9, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, ca, dP, Q, cb, R, dQ, dR, dS, dT, cc, cd, ce, dU, aw int32
	var aX, dV, cf, cg, ch, ci, aY, cj, aZ, ax, ay, az, ck, dW, cl, cm int32
	var cn, dX, co, dY, dZ, d0, d1, d2, aA, aB, aC, aD, aE, aF, S, T int32
	var U, V, W, X, Y, Z, v, w, x, y, z, A, B, C, D, cp int32
	var d3 int32
	var a0 int64
	_, _ = dE, dJ
	l = 0
	cq = m.G0
	d = cq - 32
	m.G0 = d
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = a0
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = a0
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = a0
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(a1-3) <= 4294967293 {
		goto B
	}
	aa = l0 + 48
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cs != 6 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(aa)))
	if a5 != 0 {
		ab = a5
		goto o
	}
	a7 = 0
D:
	if a1 == 1 {
		ag = 8
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch cw - 2 {
	case 0:
		goto E
	case 1:
		ag = 9
		goto d
	default:
	}
	a8 = 2
	a9 = l0 - -64
	m.StepsLeft = a - 1
	ba = Fn693(m, a9, a8)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if ba != 2 {
		goto F
	}
	ac = 9
	ad = 2
	ae = a9
	af = a8
g:
	m.StepsLeft = a - 1
	Fn672(m, ac, af, 0, ad, ae)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
h:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	bb = 0
	m.StepsLeft = a - 1
	bc = Fn3160(m, a7+16, 8608286, ag, bb, bb)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bc
	if bc == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cB = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = cB
	ah = 0
	E = ah
	bd = ah
	n = ah
	e = ah
	f = l
	r = l
	o = l
	k = l
	i = l
	j = l
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bd != 0 {
		goto p
	}
	aG = 0
	cD = m.G0
	s = cD - 8208
	m.G0 = s
	base.MemoryFill(m, s, aG, int32(8193))
	c = d + 4
	cE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	be = base.B2i32(cE == aG)
	bf = aG
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be&1 != 0 {
		goto J
	}
	bi = bf
K:
	cK = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	cL = Fn3128(m, cK)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto L
	}
	bj = 1
	cN = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if cN != 0 {
		goto M
	}
	h = bi
N:
	if base.B2i32(h == 13)|base.B2i32(uint32(h-9) < 2) != 0 {
		be = bj
		bf = h
		goto I
	}
	switch h - 60 {
	case 0:
		g = bj
		goto b
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	switch h - 32 {
	case 0:
		goto Q
	case 1:
		goto q
	case 2:
		goto R
	default:
	}
	if h == 47 {
		goto S
	}
	if h != 39 {
		goto q
	}
R:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	bk = h
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cP = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	cQ = Fn3128(m, cP)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		ai = bk
		goto r
	}
	cS = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	t = Fn3132(m, cS)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if t == 0 {
		goto s
	}
	if base.B2i32(t == h)|base.B2i32(t&-3 == 60) != 0 {
		ai = t
		goto r
	}
	bl = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*uint8)(unsafe.Add(b, uint32(s+bl))) = uint8(t)
	bm = bl + 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bm
	if bm != 8192 {
		bk = t
		goto T
	}
	ai = t
r:
	if ai&-3 != 60 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
s:
	aH = 7
	cU = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if cU == 0 {
		g = aH
		goto b
	}
	cV = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	bn = Fn4978(m, cV+1)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bn
	cX = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bo = cX + 1
	if bo == 0 {
		g = aH
		goto b
	}
	base.MemoryCopy(m, bn, s, bo)
	g = aH
b:
	m.G0 = s + 8208
	if g != 6 {
		goto U
	}
	if E == 1 {
		goto V
	}
	bP = 0
	if base.B2i32(k == bP)|base.B2i32(E != 3) == bP {
		goto W
	}
	bV = 0
	if base.B2i32(n == bV)|base.B2i32(E != 4) == bV {
		goto t
	}
	dj = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if dj == 0 {
		S = n
		T = e
		U = f
		V = r
		W = o
		X = k
		Y = i
		Z = j
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bW = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if bW == J {
		aq = ap
		ar = J
		goto i
	}
	aR = 8553824
	K = ap
	L = bW
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aS == 0 {
		goto Y
	}
	if L == aS {
		goto u
	}
	m.StepsLeft = a - 1
	dk = Fn10497(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dl = Fn10497(m, aS)
	b = m.M
	a = m.StepsLeft
	if dk == dl {
		goto u
	}
	aq = K
	ar = L
i:
	m.StepsLeft = a - 1
	dm = Fn10497(m, ar)
	b = m.M
	a = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	m.StepsLeft = a - 1
	do = Fn10497(m, dn)
	b = m.M
	a = m.StepsLeft
	if dm-do == 0 {
		goto Z
	}
	aT = 0
	b1 = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	if b1 == aT {
		as = ap
		at = aT
		goto j
	}
	aU = 8412905
	N = ap
	O = b1
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aV == 0 {
		goto ab
	}
	if O == aV {
		goto v
	}
	m.StepsLeft = a - 1
	dp = Fn10497(m, O)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dq = Fn10497(m, aV)
	b = m.M
	a = m.StepsLeft
	if dp == dq {
		goto v
	}
	as = N
	at = O
j:
	m.StepsLeft = a - 1
	dr = Fn10497(m, at)
	b = m.M
	a = m.StepsLeft
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	m.StepsLeft = a - 1
	dt = Fn10497(m, ds)
	b = m.M
	a = m.StepsLeft
	if dr-dt != 0 {
		v = J
		w = n
		x = e
		y = f
		z = r
		A = o
		B = k
		C = i
		D = j
		goto c
	}
	b5 = 1
	S = b5
	T = e
	U = f
	V = 0
	W = b5
	X = k
	Y = i
	Z = j
e:
	v = 0
	w = S
	x = T
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
c:
	cp = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if cp != 0 {
		goto ac
	}
w:
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 0
	E = g
	bd = v
	n = w
	e = x
	f = y
	r = z
	o = A
	k = B
	i = C
	j = D
	goto H
F:
	ag = base.B2i32(ba != 0) | 8
	goto d
E:
	ag = 8
	goto d
B:
	a2 = 1
	m.StepsLeft = a - 1
	Fn671(m, a2, 2)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr == 0 {
		ac = a2
		ad = l
		ae = l
		af = l
		goto g
	}
a:
	m.StepsLeft = a
	return
o:
	a6 = 16
	cu = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	m.StepsLeft = a - 1
	cv = Fn10596(m, ab+a6)
	b = m.M
	a = m.StepsLeft
	if cu == cv {
		a7 = ab
		goto D
	}
	ac = 9
	ad = a6
	ae = aa
	af = 1
	goto g
C:
	a3 = 1
	m.StepsLeft = a - 1
	a4 = Fn689(m, aa, a3)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if a4 != 0 {
		ab = a4
		goto o
	}
	ac = 9
	ad = 16
	ae = aa
	af = a3
	goto g
G:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto h
x:
	S = cb
	T = ca
	U = f
	V = 1
	W = o
	X = k
	Y = i
	Z = 1
	goto e
f:
	S = 0
	T = e
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	Z = aF
	goto e
t:
	if r != 0 {
		goto ad
	}
	co = 0
	if o != 0 {
		goto ae
	}
	aA = f
	aB = co
	aC = 0
	aD = k
	aE = i
	aF = j
	goto f
p:
	if f != 0 {
		goto af
	}
ag:
	if e != 0 {
		goto ah
	}
ai:
	aW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(b, uint32(aW)+100))
	if b8 == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(b, uint32(b8)+16))
	if av == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(av)+24))
	dD = *(*int32)(unsafe.Add(b, uint32(b9)))
	*(*int32)(unsafe.Add(b, uint32(b9))) = dD + 1
	m.StepsLeft = a - 1
	dE = Fn3120(m, aW, 3)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3051(m, av)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(b, uint32(av)+24))
	m.StepsLeft = a - 1
	Fn78(m, dH)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto h
J:
	bg = 0
	cF = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	cG = Fn3128(m, cF)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		g = bg
		goto b
	}
	cI = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	bh = Fn3132(m, cI)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if bh == 0 {
		g = bg
		goto b
	}
	bi = bh
	goto K
L:
	g = 0
	goto b
M:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	cO = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = cO
	goto N
Q:
	g = 5
	goto b
S:
	g = 3
	goto b
O:
	g = 4
	goto b
P:
	g = 2
	goto b
q:
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(h)
	bp = h
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	cZ = Fn3128(m, cY)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		u = bp
		goto k
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	p = Fn3132(m, c1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if p == 0 {
		goto al
	}
	if base.B2i32(uint32(p-48) < 10)|base.B2i32(uint32(p|32-97) < 26) == 0 {
		goto am
	}
an:
	bE = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*uint8)(unsafe.Add(b, uint32(s+bE))) = uint8(p)
	bF = bE + 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bF
	if bF != 8192 {
		bp = p
		goto ak
	}
	u = p
k:
	if base.B2i32(u == 45)|base.B2i32(4294967269 < uint32(u|32-123)) == 0 {
		goto ao
	}
ap:
	c6 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	bG = Fn4978(m, c6+1)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bG
	c8 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bH = c8 + 1
	if bH != 0 {
		goto aq
	}
ar:
	g = 6
	goto b
aj:
	g = 8
	goto b
al:
	u = 0
	goto k
am:
	bq = 8665132
	br = 5
	bs = p & 255
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if base.B2i32(bs == c3)|0 == 0 {
		goto as
	}
	bx = bq
	aK = br
at:
	if aK == 0 {
		goto au
	}
	by = bx
	bz = aK
av:
	ak = by
	bA = bz
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if p&255 == c5 {
		goto ax
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		ak = ak + bB
		bA = bC
		goto aw
	}
au:
	bD = 0
ay:
	if bD == 0 {
		u = p
		goto k
	}
	goto an
as:
	aj = bq
	aI = br
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(aj)))
	bt = c4 ^ bs*16843009
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		by = aj
		bz = aI
		goto av
	}
	bv = 4
	bw = aj + bv
	aJ = aI - bv
	if 3 < uint32(aJ) {
		aj = bw
		aI = aJ
		goto az
	}
	bx = bw
	aK = aJ
	goto at
ax:
	bD = ak
	goto ay
ao:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	goto ap
aq:
	base.MemoryCopy(m, bG, s, bH)
	goto ar
aA:
	if j != 0 {
		goto aB
	}
	if e == 0 {
		goto aC
	}
aD:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
aC:
	if f != 0 {
		goto aE
	}
aF:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = q
	v = bJ
	w = q
	x = q
	y = q
	z = q
	A = q
	B = q
	C = q
	D = q
	goto c
aG:
	b6 = 1
	if n == 0 {
		aA = f
		aB = r
		aC = o
		aD = b6
		aE = i
		aF = j
		goto f
	}
	au = 0
	aA = f
	aB = au
	aC = au
	aD = b6
	aE = au
	aF = au
	goto f
U:
	if g == 0 {
		goto p
	}
	if n != 0 {
		goto aH
	}
	bI = 1
aI:
	if bI == 0 {
		goto t
	}
	bJ = 0
	switch g - 1 {
	case 0:
		goto aG
	case 1:
		goto aA
	default:
		v = bJ
		w = n
		x = e
		y = f
		z = r
		A = o
		B = k
		C = i
		D = j
		goto c
	}
aH:
	bI = base.B2i32(E != 4) | base.B2i32(g != 7)
	goto aI
V:
	bK = *(*int32)(unsafe.Add(b, uint32(d)+20))
	aL = 0
	bL = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if bL == aL {
		al = bK
		am = aL
		goto l
	}
	aM = 8609021
	F = bK
	G = bL
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aN == 0 {
		goto aK
	}
	if G == aN {
		goto z
	}
	m.StepsLeft = a - 1
	c9 = Fn10497(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	da = Fn10497(m, aN)
	b = m.M
	a = m.StepsLeft
	if c9 == da {
		goto z
	}
	al = F
	am = G
l:
	m.StepsLeft = a - 1
	db = Fn10497(m, am)
	b = m.M
	a = m.StepsLeft
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a - 1
	dd = Fn10497(m, dc)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = base.B2i32(db-dd == 0)
	S = n
	T = e
	U = f
	V = r
	W = o
	X = k
	Y = i
	Z = j
	goto e
aL:
	al = bN
	am = aL
	goto l
aK:
	al = F
	am = G
	goto l
z:
	bM = 1
	bN = F + bM
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bO != 0 {
		aM = aM + bM
		F = bN
		G = bO
		goto aJ
	}
	goto aL
W:
	bQ = *(*int32)(unsafe.Add(b, uint32(d)+20))
	aO = 0
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if bR == aO {
		an = bQ
		ao = aO
		goto m
	}
	aP = 8602614
	H = bQ
	I = bR
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aQ == 0 {
		goto aN
	}
	if I == aQ {
		goto A
	}
	m.StepsLeft = a - 1
	de = Fn10497(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	df = Fn10497(m, aQ)
	b = m.M
	a = m.StepsLeft
	if de == df {
		goto A
	}
	an = H
	ao = I
m:
	m.StepsLeft = a - 1
	dg = Fn10497(m, ao)
	b = m.M
	a = m.StepsLeft
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	m.StepsLeft = a - 1
	di = Fn10497(m, dh)
	b = m.M
	a = m.StepsLeft
	v = base.B2i32(dg-di == 0)
	w = n
	x = e
	y = f
	z = r
	A = o
	B = 1
	C = i
	D = j
	goto c
aO:
	an = bT
	ao = aO
	goto m
aN:
	an = H
	ao = I
	goto m
A:
	bS = 1
	bT = H + bS
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if bU != 0 {
		aP = aP + bS
		H = bT
		I = bU
		goto aM
	}
	goto aO
aP:
	aq = bY
	ar = J
	goto i
Y:
	aq = K
	ar = L
	goto i
u:
	bX = 1
	bY = K + bX
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if bZ != 0 {
		aR = aR + bX
		K = bY
		L = bZ
		goto X
	}
	goto aP
Z:
	b0 = 1
	v = J
	w = b0
	x = e
	y = f
	z = b0
	A = 0
	B = k
	C = i
	D = j
	goto c
aQ:
	as = b3
	at = aT
	goto j
ab:
	as = N
	at = O
	goto j
v:
	b2 = 1
	b3 = N + b2
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if b4 != 0 {
		aU = aU + b2
		N = b3
		O = b4
		goto aa
	}
	goto aQ
aB:
	m.StepsLeft = a - 1
	du = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	P = e
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(P) < uint32(e+du) {
		goto aS
	}
	m.StepsLeft = a - 1
	dx = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		goto aT
	}
	b7 = 8762000
aU:
	m.StepsLeft = a - 1
	Fn726(m, l1, e, dx, b7)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aD
aS:
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(dv)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(dw)
	P = P + 1
	goto aR
aT:
	b7 = f
	goto aU
aE:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aF
af:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ag
ah:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ai
y:
	m.StepsLeft = a - 1
	dJ = Fn3120(m, aW, 3)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3051(m, 0)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto h
ad:
	if e != 0 {
		goto aV
	}
aW:
	dN = *(*int32)(unsafe.Add(b, uint32(d)+20))
	dO = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	ca = Fn4988(m, dN, dO)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Q = ca
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = 0
	if Q == cb {
		goto x
	}
	R = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	if R == 0 {
		goto x
	}
	dQ = 8723990
	dR = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	if dR == R&255 {
		goto aY
	}
	dS = 8723991
	dT = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if dT == R&255 {
		ax = dS
		ay = 12
		goto n
	}
	cc = 11
	cd = 8723992
	ce = R & 255
	dU = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	if base.B2i32(ce == dU)|0 == 0 {
		goto aZ
	}
	cj = cd
	aZ = cc
a0:
	if aZ == 0 {
		goto a1
	}
	ax = cj
	ay = aZ
n:
	az = ax
	ck = ay
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if R&255 == dW {
		goto a3
	}
	cl = 1
	cm = ck - cl
	if cm != 0 {
		az = az + cl
		ck = cm
		goto a2
	}
a1:
	cn = 0
a4:
	if cn != 0 {
		goto a5
	}
a6:
	Q = Q + 1
	goto aX
aV:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aW
aY:
	ax = dQ
	ay = 13
	goto n
aZ:
	aw = cd
	aX = cc
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dV = *(*int32)(unsafe.Add(b, uint32(aw)))
	cf = dV ^ ce*16843009
	cg = -2139062144
	if (16843008-cf|cf)&cg != cg {
		ax = aw
		ay = aX
		goto n
	}
	ch = 4
	ci = aw + ch
	aY = aX - ch
	if 3 < uint32(aY) {
		aw = ci
		aX = aY
		goto a7
	}
	cj = ci
	aZ = aY
	goto a0
a3:
	cn = az
	goto a4
a5:
	dX = 95
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(dX)
	goto a6
ae:
	if f != 0 {
		goto a8
	}
a9:
	dZ = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d0 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	d1 = Fn4988(m, dZ, d0)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aA = d1
	aB = co
	aC = 1
	aD = k
	aE = 1
	aF = j
	goto f
a8:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto a9
ac:
	m.StepsLeft = a - 1
	Fn4930(m, cp)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn3070(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bn, c, bo, bp, V, bq, D, br, az, aA, bs, aB, bt, E, aC int32
	var aD, bu, W, X, Y, Z, bv, bw, aE, bx, by, aa, ab, ac, aF, aG int32
	var aH, aI, ad, ae, af, ag, bz, q, n, bA, bB, bC, aJ, bD, aK, bE int32
	var bF, bG, bH, bI, aL, aM, bJ, h, r, ah, F, aN, e, i, G, bK int32
	var aO, H, ai, I, bL, aP, J, aj, K, bM, ak, L, al, N, bN, aQ int32
	var aR, k, l, s, bO, O, am, bP, aS, aT, aU, aV, an, aW, ao, o int32
	var p, P, aX, bQ, aY, aZ, t, bR, bS, a0, a1, ap, u, aq, v, ar int32
	var a2, bT, bU, as, a3, a4, a5, at, au, bV, bW, bX, a6, bY, bZ, w int32
	var a7, g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, a8, ca, cb, cc int32
	var cd, j, ce, cf, cg, av, a9, ch, ci, ba, bb, Q, cj, ck, bc, cl int32
	var R, cm, cn, co, cp, x, y, aw, bd, be, cq, cr, f, S, ax, cs int32
	var ct, bf, z, cu, cv, bg, cw, A, cx, T, cy, cz, bh, cA, bi, cB int32
	var cC, cD, bj, cE, U, cF, cG, bk, cH, B, cI, bl, cJ, bm, cK, cL int32
	var d, cM, cN, cO, ay int32
	_, _ = b7, cc
	C = 0
	bn = m.G0
	c = bn - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(bp)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(V-5) <= 4294967292 {
		goto u
	}
	D = l0 + 48
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if br != 6 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if aB != 0 {
		E = aB
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, 12))
	W = bt
	X = 0
w:
	Y = 0
	if V == 2 {
		q = Y
		goto f
	}
	Z = l0 + 80
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bv == 4 {
		goto x
	}
	aE = 3
	m.StepsLeft = b - 1
	bx = Fn696(m, Z, c+76, aE)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto k
	}
	aa = Z
	ab = aE
	ac = Y
l:
	ad = 9
	ae = aa
	af = ab
	ag = ac
m:
	m.StepsLeft = b - 1
	Fn672(m, ad, af, 0, ag, ae)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	n = l0 - -64
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bA == 9 {
		goto y
	}
	aK = Y
z:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if q != 0 {
		goto A
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bI&16 != 0 {
		h = 0
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[43]))
	if aL != 0 {
		h = aL
		goto i
	}
	m.StepsLeft = b - 1
	aM = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = aM
	h = aM
i:
	r = X + 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ah&8 != 0 {
		w = 97
		goto d
	}
	if ah&2 == 0 {
		goto n
	}
	F = 99
	if uint32(W) < 3 {
		w = F
		goto d
	}
	aN = W + r
	e = r
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aN-3) < uint32(e) {
		w = F
		goto d
	}
	i = aN - 2 - e
	G = 0
	if base.B2i32(e&3 == G)|base.B2i32(i == G) == G {
		goto C
	}
	k = e
	l = i
	s = base.B2i32(i != G)
g:
	if s == 0 {
		goto o
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(58 == bO)|base.B2i32(uint32(l) < 4) == 0 {
		goto D
	}
	aW = k
	ao = l
E:
	if ao == 0 {
		goto o
	}
	o = aW
	p = ao
e:
	P = o
	aX = p
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 58 == bQ {
		goto G
	}
	aY = 1
	aZ = aX - aY
	if aZ != 0 {
		P = P + aY
		aX = aZ
		goto F
	}
o:
	t = 0
H:
	if t == 0 {
		w = F
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if bR == 47 {
		goto I
	}
J:
	e = t + 1
	goto B
K:
	q = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq == 0 {
		ad = 1
		ae = C
		af = C
		ag = C
		goto m
	}
a:
	m.StepsLeft = b
	return
k:
	aF = 4
	if V != aF {
		q = 0
		goto f
	}
	aG = 9
	aH = l0 + 96
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aI == aG {
		q = aH
		goto f
	}
	if aI == 1 {
		goto K
	}
	ad = aG
	ae = aH
	af = aF
	ag = 15
	goto m
j:
	aC = 16
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	bu = Fn10596(m, E+aC)
	a = m.M
	b = m.StepsLeft
	if aD == bu {
		W = aD
		X = E
		goto w
	}
	aa = D
	ab = 1
	ac = aC
	goto l
v:
	az = 1
	m.StepsLeft = b - 1
	aA = Fn689(m, D, az)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aA != 0 {
		E = aA
		goto j
	}
	aa = D
	ab = az
	ac = 16
	goto l
x:
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	goto k
y:
	bB = *(*int32)(unsafe.Add(a, _consts[44]))
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aJ = Fn86(m, n, 8508221, bB, bC)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aJ == 0 {
		goto c
	}
	aK = aJ
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	bG = Fn85(m, q, 8403716, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	h = bG
	goto i
n:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(a7)
	m.StepsLeft = b - 1
	g = Fn3160(m, r, c+72, ah&1|8, a7, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if g == 0 {
		goto L
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b2&2 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b3 = Fn3129(m, g, 6, 0, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	b7 = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, h)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn10345(m, a8, 2, 8507607, a8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(w)
	goto n
O:
	a0 = 8682370
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a1 != 0 {
		goto P
	}
	a5 = a0
Q:
	at = a5
	au = 0
q:
	m.StepsLeft = b - 1
	bV = Fn10497(m, au)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	m.StepsLeft = b - 1
	bX = Fn10497(m, bW)
	a = m.M
	b = m.StepsLeft
	if bV-bX == 0 {
		w = F
		goto d
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn10345(m, a6, 2, 8450147, a6)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, h)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
C:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bK == 58 {
		goto R
	}
	aO = 1
	H = i - aO
	ai = 0
	I = e + aO
	if base.B2i32(I&3 == ai)|base.B2i32(H == ai) != 0 {
		k = I
		l = H
		s = base.B2i32(H != ai)
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bL == 58 {
		o = I
		p = H
		goto e
	}
	aP = 2
	J = i - aP
	aj = 0
	K = e + aP
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		k = K
		l = J
		s = base.B2i32(J != aj)
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 58 {
		o = K
		p = J
		goto e
	}
	ak = 3
	L = i - ak
	al = 0
	N = e + ak
	if base.B2i32(N&ak == al)|base.B2i32(L == al) != 0 {
		k = N
		l = L
		s = base.B2i32(L != al)
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bN == 58 {
		o = N
		p = L
		goto e
	}
	aQ = 4
	aR = i - aQ
	k = e + aQ
	l = aR
	s = base.B2i32(aR != 0)
	goto g
R:
	o = e
	p = i
	goto e
D:
	O = k
	am = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	aS = bP ^ 976894522
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		o = O
		p = am
		goto e
	}
	aU = 4
	aV = O + aU
	an = am - aU
	if 3 < uint32(an) {
		O = aV
		am = an
		goto S
	}
	aW = aV
	ao = an
	goto E
G:
	t = P
	goto H
I:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bS == 47 {
		goto O
	}
	goto J
P:
	ap = X + 17
	u = a0
	aq = 6
	v = a1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a2 = 0
	if base.B2i32(ar == a2)|base.B2i32(aq == a2) != 0 {
		at = u
		au = v
		goto q
	}
	if v != ar {
		goto U
	}
V:
	as = 1
	a3 = u + as
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if a4 != 0 {
		ap = ap + as
		u = a3
		aq = aq - as
		v = a4
		goto T
	}
	a5 = a3
	goto Q
U:
	m.StepsLeft = b - 1
	bT = Fn10497(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bU = Fn10497(m, ar)
	a = m.M
	b = m.StepsLeft
	if bT != bU {
		at = u
		au = v
		goto q
	}
	goto V
L:
	m.StepsLeft = b - 1
	Fn3051(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cb == 99 {
		goto W
	}
X:
	j = -1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ce - 1 {
	case 0, 1, 2, 3, 4:
		goto Y
	case 5:
		goto r
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	default:
		d = j
	}
b:
	m.StepsLeft = b - 1
	cM = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, h)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ay = 0
	if base.B2i32(cM == ay)&base.B2i32(ay <= d) == ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
M:
	m.StepsLeft = b - 1
	b5 = Fn3129(m, g, 6, 2, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto p
	}
	goto N
W:
	m.StepsLeft = b - 1
	cc = Fn3143(m, g, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto X
s:
	d = 0
	goto b
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	cB = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if cB == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	cC = Fn4414(m, bi, c+56, 6)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		d = j
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cE = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.StepsLeft = b - 1
	U = Fn3130(m, g, bj+16, cE)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if U == -1 {
		B = j
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if bk == U {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8569156, c+48)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	B = j
t:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if cI == 0 {
		d = B
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		d = B
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4930(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d = B
	goto b
Z:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if cm == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	co = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+20))
	x = co
	y = 0
	aw = cp
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		d = y
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bd != 6 {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	f = 0
	S = cr
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if ax != 0 {
		goto ah
	}
	z = y
ai:
	if f == 0 {
		A = z
		goto h
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cu&64 != 0 {
		A = z
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = cv - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		A = z
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	A = z
h:
	x = x + (cn<<1&8 ^ 24)
	y = A
	aw = aw - 1
	goto ae
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if bb == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Q = Fn3130(m, g, ba+16, bb)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if Q == -1 {
		d = j
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if bc == Q {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8569156, c+16)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = j
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4664(m, n)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto r
ab:
	m.StepsLeft = b - 1
	cf = Fn3146(m, aK, g, -1, c+56)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		d = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 <= av {
		goto ak
	}
	a9 = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8447886, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = a9
	goto b
ak:
	d = av
	goto b
aj:
	d = Q
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8456618, c+32)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	T = -1
	if f == 0 {
		d = T
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cy&64 != 0 {
		d = T
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = cz - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = T
	goto b
af:
	if bd == 0 {
		A = y
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn4671(m, x)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = be
	S = be
	goto ag
ah:
	m.StepsLeft = b - 1
	cs = Fn3130(m, g, S+16, ax)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cs != bf {
		goto al
	}
	z = y + ax
	goto ai
ad:
	B = U
	goto t
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, i, c, d, aO, z, aP, A, aQ, aR, L, N, O, aS, aT, B int32
	var aU, P, q, aV, Q, aW, aX, aY, R, aZ, a0, S, a1, a2, a3, T int32
	var U, V, j, a4, C, r, k, a5, a6, W, a7, a8, X, D, Y, a9 int32
	var Z, l, aa, ab, ac, ad, ae, af, ag, ah, ai, ba, aj, E, ak, al int32
	var F, bb, bc, am, s, bd, G, be, t, bf, bg, an, bh, ao, bi, ap int32
	var bj, bk, H, bl, u, bm, bn, aq, bo, ar, bp, as, bq, br, bs, v int32
	var at, bt, bu, bv, bw, bx, n, I, by, w, bz, bA, au, bB, av, bC int32
	var aw, bD, bE, ax, bF, ay, bG, bH, bI, az, bJ, bK, bL, x, aA, o int32
	var aB, bM, aC, bN, aD, bO, bP, aE, bQ, bR, bS, bT, bU, g, bV, aF int32
	var bW, aG, bX, aH, bY, aI, aJ, bZ, e, h, b0, p, b1, aK, b2, b3 int32
	var b4, b5, b6, f, J, b7, b8, b9, aL, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, K, cn, aM, y int32
	var co int64
	_, _, _, _, _ = b6, cb, cd, ch, cj
	aN = m.G0
	i = aN - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP != 0 {
		goto p
	}
	A = 536870912
q:
	if z&(A|2048) == 0 {
		goto k
	}
	if z&2048 != 0 {
		goto r
	}
	L = z
s:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = 0
	if N|base.B2i32(L&A == O) == O {
		goto t
	}
	B = N
u:
	if B == 0 {
		goto k
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aU&64 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = P - 48
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q == 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P-44)))
	if aX&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto w
	}
	S = R
x:
	if S&255 != 0 {
		x = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = i
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA != 0 {
		goto y
	}
z:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if bQ&8 != 0 {
		goto A
	}
B:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bT != 0 {
		e = l0
		h = l1
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bU == 0 {
		e = l0
		h = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = bV - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == 0 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG == 26 {
		goto D
	}
	aI = g
	aJ = aG
E:
	if aJ&-1008 != 0 {
		e = l0
		h = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, aI)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = l0
	h = l1
b:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if b0&32 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b3&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if b5&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = c
e:
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm != 0 {
		goto H
	}
	y = h + 28
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw != 0 {
		goto J
	}
	n = i
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if by&260 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if w == 0 {
		goto g
	}
	if w&1 != 0 {
		goto L
	}
	au = w
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bB == 1 {
		goto N
	}
	av = 12620864
O:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = au + bC<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bD == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn142(m, c, aw)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	if ax != 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ay = bF
Q:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[50]))
	if bH == c {
		goto R
	}
S:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bK == 1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[48])) = l0
	x = n
	goto l
p:
	A = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
		L = aR
		goto s
	}
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3249(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aT
	goto u
v:
	m.StepsLeft = b - 1
	Fn4369(m, q)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	S = a0
	goto x
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 != 0 {
		goto V
	}
	T = 0
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	U = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(a4) < uint32(j) {
		goto X
	}
	if V&256 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + j*28
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(j) < uint32(aj) {
		goto Y
	}
Z:
	F = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if F&1 != 0 {
		goto aa
	}
	am = F
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	if s == 1720 {
		goto ac
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if bl&260 != 0 {
		v = s
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if u == 0 {
		v = s
		goto i
	}
	if u&1 != 0 {
		goto ad
	}
	aq = u
ae:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bo == 1 {
		goto af
	}
	ar = 12620864
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aq + bp<<2
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if bq == 3 {
		v = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn142(m, c, as)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[52]))
	v = bs
i:
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu | 131072
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = at
	h = bt
	goto b
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + a3
	goto W
X:
	if V&262144 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if a5&1 == 0 {
		goto ah
	}
ai:
	W = C << 4
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	X = a7 + a8
	if k == X {
		goto aj
	}
	l = c + W
	aa = 0
	ab = k - C
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l + (X-k)<<4
	ad = 40
	ae = l + ad
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ac+ad))) = af
	ag = 32
	co = *(*int64)(unsafe.Add(a, uint32(l+ag)))
	*(*int64)(unsafe.Add(a, uint32(ac+ag))) = co
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	ah = aa | af
	ai = ab + 1
	if ai != 0 {
		l = l - 16
		aa = ah
		ab = ai
		goto ak
	}
	if ah&65280 == 0 {
		goto m
	}
al:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba | 524288
m:
	goto h
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + k*28
	goto ai
aj:
	D = c + W + 41
	Y = k - C
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 != 0 {
		goto al
	}
	Z = Y + 1
	if Z != 0 {
		D = D - 16
		Y = Z
		goto am
	}
	goto m
Y:
	E = j<<4 + c + 56
	ak = j - aj
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	al = ak + 1
	if al != 0 {
		E = E + 16
		ak = al
		goto an
	}
	goto Z
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	am = bc
	goto ab
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if be&260 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if t == 0 {
		goto j
	}
	if t&1 != 0 {
		goto ao
	}
	an = t
ap:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bh == 1 {
		goto aq
	}
	ao = 12620864
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = an + bi<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bj == 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn142(m, c, ap)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	y = bd | 1
	goto f
ao:
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+t)))
	an = bg
	goto ap
aq:
	ao = 12620868
	goto ar
ad:
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+u)))
	aq = bn
	goto ae
af:
	ar = 12620868
	goto ag
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + bx
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, _consts[53]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+w)))
	au = bA
	goto M
N:
	av = 12620868
	goto O
P:
	ay = ax
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	if bI != 0 {
		goto as
	}
	az = n
at:
	m.StepsLeft = b - 1
	Fn146(m, c, az)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto S
as:
	az = 0
	goto at
T:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto U
y:
	o = c + 48
	aB = aA
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if bM == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
n:
	aE = aB - 1
	if aE != 0 {
		o = o + 16
		aB = aE
		goto au
	}
	goto z
A:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = l0
	h = l1
	goto b
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bX&2 == 0 {
		e = l0
		h = l1
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = aH
	aJ = bY
	goto E
F:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto d
G:
	b6 = 12716200
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[47])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = b8
	*(*int32)(unsafe.Add(a, _consts[54])) = J
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = b9 - f
	if aL == 16384 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(cf) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, _consts[57]))
	if aL == cg {
		ch = 12717308
		ci = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ci
		*(*int32)(unsafe.Add(a, _consts[58])) = f
		cj = 12717312
		ck = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, _consts[56])) = ck + 1
		goto e
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto e
av:
	ca = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(ca) {
		goto o
	}
	cb = 12717316
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	cd = 12717320
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = ce + 1
	goto e
H:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if cn == 149 {
		y = K
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = K
	aM = 12716576
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	y = aM
	goto f
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, x, Y, Z, f, aa, c, ab, ac, ad, ae, k, af, y, ag int32
	var z, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l, as, at, au int32
	var av, n, o, aw, ax, p, A, ay, az, aA, aB, aC, aD, B, aE, aF int32
	var aG, C, aH, D, aI, aJ, aK, E, q, aL, r, aM, aN, d, F, aO int32
	var aP, aQ, aR, G, aS, aT, aU, H, aV, I, aW, J, aX, h, aY, aZ int32
	var K, s, a0, i, a1, a2, L, a3, N, a4, O, a5, a6, P, a7, a8 int32
	var t, a9, Q, ba, R, bb, bc, bd, be, bf, bg, bh, bi, e, u, bj int32
	var bk, bl, S, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, T, bC, bD, bE, v, bF, U, bG, V, bH, bI, bJ, bK int32
	var bL, bM, w, bN, W, bO, X, bP, bQ, bR, bS, bT int32
	_, _, _, _, _ = bi, bn, bp, bt, bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j&6 != 0 {
		goto n
	}
	if j != 8 {
		goto o
	}
	x = l0 + g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		f = x
		goto c
	}
	m.StepsLeft = b - 1
	Fn3722(m, g, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = 12715888
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3720(m, f, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac != 0 {
		goto p
	}
	switch c + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ar != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+68))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if as != 62 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	if at != 1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[52]))
	if au != 1720 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ax
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if A&65280 == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
l:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bL&6 == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bN == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bO - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
f:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bR&1 != 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bS + 28
n:
	f = l0 + g
	goto c
o:
	if j != 1 {
		f = 0
		goto c
	}
	f = g
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bT
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ad&6 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if af == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	if uint32(c-1) <= 4294967293 {
		goto t
	}
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al&6 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+8)) = 0
	goto e
t:
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto u
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = 2
	goto b
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 3
	goto b
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC != 0 {
		goto v
	}
	B = 0
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = aG + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = aH & 776
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ != 1 {
		goto x
	}
	E = C
y:
	q = E << 4
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(aL-r) < uint32(q) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = r + q
	d = r
	F = D | 1114112
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aO&16 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aQ = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = aQ
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aT != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if H == 0 {
		goto F
	}
	h = H
G:
	if h&1 != 0 {
		goto H
	}
	K = h
I:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, _consts[48])) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if a0&260 != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if i == 0 {
		goto h
	}
	if i&1 != 0 {
		goto J
	}
	L = i
K:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 1 {
		goto L
	}
	N = 12620864
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = L + a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a5 == 3 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn142(m, d, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P == 1720 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf | 131072
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if bh&4 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = d
i:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	if bB == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if bC != 149 {
		goto P
	}
Q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bD&6 == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bF == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bG - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
j:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bJ&6 == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = 0
	goto e
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + aD
	goto w
x:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = aK + C
	goto y
z:
	m.StepsLeft = b - 1
	aM = Fn3225(m, q)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	F = D | 1376256
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = aP
	goto C
D:
	m.StepsLeft = b - 1
	Fn3222(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	I = Fn4978(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J != 0 {
		goto R
	}
S:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = aX
	goto G
R:
	base.MemoryFill(m, I, int32(0), J)
	goto S
H:
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+h)))
	K = aZ
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[53]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+i)))
	L = a2
	goto K
L:
	N = 12620868
	goto M
N:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if a7&6 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a9 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ba - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
k:
	bd = *(*int32)(unsafe.Add(a, _consts[48]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b
	return be | 1
O:
	bi = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[47])) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = bk
	*(*int32)(unsafe.Add(a, _consts[54])) = u
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = bl - e
	if S == 16384 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(br) {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, _consts[57]))
	if S == bs {
		bt = 12717308
		bu = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
		*(*int32)(unsafe.Add(a, _consts[58])) = e
		bv = 12717312
		bw = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, _consts[56])) = bw + 1
		goto i
	}
m:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto i
T:
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(bm) {
		goto m
	}
	bn = 12717316
	bo = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	bp = 12717320
	bq = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = bq + 1
	goto i
P:
	*(*int32)(unsafe.Add(a, _consts[24])) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12716576
	goto Q
s:
	m.StepsLeft = b
	return l1 + 28
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, a0, d, af, ag, ah, ai, v, I, c, g, a1, a2, J, a3 int32
	var a4, aj, a5, a6, a7, a8, a9, ba, bb, bc, bd, ak, be, bf, bg, bh int32
	var bi, K, bj, al, bk, bl, L, bm, bn, bo, bp, am, bq, br, bs, bt int32
	var bu, bv, q, h, an, ao, ap, bw, aq, bx, ar, by, bz, l, bA, bB int32
	var bC, z, bD, as, at, bE, bF, n, bG, au, av, aw, bH, N, ax, bI int32
	var A, bJ, bK, w, ay, bL, bM, O, P, bN, az, bO, bP, aA, bQ, bR int32
	var x, bS, bT, aB, aC, bU, aD, Q, bV, bW, bX, bY, aE, B, bZ, b0 int32
	var aF, i, r, b1, b2, j, R, S, b3, C, aG, y, b4, T, U, aH int32
	var aI, s, D, b5, b6, aJ, t, b7, b8, b9, ca, cb, f, aK, cc, cd int32
	var V, W, ce, aL, X, aM, E, F, cf, aN, cg, ch, aO, Y, aP, Z int32
	var aa, ci, u, cj, ck, cl, aQ, cm, aR, cn, aS, aT, G, co, cp, ab int32
	var cq, ac, cr, o, aU, aV, aW, cs, ad, aX, ct, H, cu int32
	var p, aY, ae, aZ float64
	var cv, cw, cx int64
	_ = cc
	k = m.G0
	e = k + -64
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + a0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch af - 7 {
	case 0:
		aF = l0
		goto m
	default:
		v = l0
		I = af
	case 3:
		goto A
	}
B:
	switch I - 6 {
	case 0:
		goto C
	case 1:
		x = v
		goto n
	case 2:
		goto D
	default:
	}
	if I != 0 {
		x = v
		goto n
	}
	m.StepsLeft = b - 1
	Fn3264(m, l4)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	x = 12715888
n:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bS == 0 {
		goto E
	}
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aB == 10 {
		goto G
	}
	aD = x
	Q = aB
H:
	switch Q {
	case 0:
		aE = 8510066
		goto o
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	bY = Fn667(m, Q)
	a = m.M
	b = m.StepsLeft
	B = bY
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456950, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = l1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch b1 - 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	m.StepsLeft = b - 1
	b8 = Fn3265(m, i, r, k+-16, l4)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	switch b8 - 4 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
p:
	o = 12715888
h:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aU&65280 == 0 {
		H = o
		goto q
	}
	if aU&255 == 10 {
		goto R
	}
	ad = o
S:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ct + 1
	H = ad
q:
	cx = *(*int64)(unsafe.Add(a, uint32(H)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(d))) = cx
	goto b
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = ag + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if ai == 7 {
		aF = ah
		goto m
	}
	v = ah
	I = ai
	goto B
T:
	m.StepsLeft = b - 1
	Fn3262(m, g, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
D:
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bA + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bB == 0 {
		goto U
	}
	z = l1
V:
	if l2 == 1 {
		goto W
	}
	at = z
X:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	m.StepsLeft = b - 1
	n = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, at, 0, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if n != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = bP - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
C:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	g = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch a1 {
	case 0:
		goto aa
	case 1, 2, 3, 5:
		goto ab
	case 4:
		goto ac
	case 6:
		goto ad
	default:
		goto T
	case 10:
		goto ae
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
s:
	m.StepsLeft = b - 1
	Fn3262(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = 0
	if h < ao {
		goto af
	}
	ap = h + 1
ag:
	if uint32(an) < uint32(ap) {
		goto ah
	}
	if h < 0 {
		goto ai
	}
	aq = h
aj:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+aq+16))))
	ar = bx<<2 + 12714112
ak:
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q
	h = q
	goto t
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	q = bv
	goto e
al:
	m.StepsLeft = b - 1
	bt = Fn4660(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = bt
	goto e
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	g = bs + 8
	goto Z
i:
	if L&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8588507, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bo&64 != 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bp - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
ab:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = bl
	goto i
aa:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bg&64 == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&64 != 0 {
		L = K
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		L = K
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
ad:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a2)
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(J)+16)))
	if 57 < a3 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aj = 0
	m.StepsLeft = b - 1
	a5 = Fn4653(m, J+16, a4, k+-16, aj, 1, aj, k+-4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 4 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if a7 != 1 {
		goto j
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 == 0 {
		goto aq
	}
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ba
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715382, k+-32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
j:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h = bf
	goto t
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	goto ar
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
	goto ap
am:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	goto an
u:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if br != 5 {
		goto al
	}
	p = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		q = 0
		goto e
	}
	if base.F64_lt(p, float64(-2.147483648e+09))|base.F64_gt(p, float64(2.147483647e+09)) == 0 {
		q = base.I32_trunc_sat_f64_s(p)
		goto e
	}
	aY = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aY)), p)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto as
	}
	aZ = ae
at:
	q = base.I32_trunc_sat_f64_u(aZ)
	goto e
as:
	aZ = base.F64_add(base.F64_ceil(ae), aY)
	goto at
af:
	ap = ao - h
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603445, k+-48)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = 12714048
	goto ak
ai:
	aq = h + an
	goto aj
U:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = 12715888
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bD == 1 {
		goto au
	}
	as = 0
av:
	at = z + as
	goto X
au:
	as = 16
	goto av
Y:
	if n != d {
		goto aw
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bK != 10 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay - 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	az = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if az&65280 == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	goto d
aw:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if au&65280 == 0 {
		A = n
		goto v
	}
	if au&255 == 10 {
		goto ay
	}
	N = n
az:
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
	A = N
v:
	cv = *(*int64)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = cv
	goto d
ay:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = av + 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bH == 0 {
		A = aw
		goto v
	}
	N = aw
	goto az
ax:
	cw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(d))) = cw
	m.StepsLeft = b - 1
	Fn4974(m, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	Q = bU
	goto H
o:
	B = aE
	goto g
J:
	aE = 8535465
	goto o
I:
	B = 8542427
	goto g
K:
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	B = bX + 16
	goto g
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cj&4 != 0 {
		goto aA
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = aR + (cn|u)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == -1 {
		goto aC
	}
	G = aT + aR
	co = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if u == co {
		goto aD
	}
aE:
	aS = G + 12
	goto aB
f:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aK == 0 {
		goto aF
	}
	V = aK
aG:
	W = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W+(ce|V)<<2)))
	if aL == -1 {
		goto w
	}
	X = aL + W
	aM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aM == f {
		Z = X
		goto x
	}
	E = X
	F = aM
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cf != V) != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN != cg {
		goto y
	}
	m.StepsLeft = b - 1
	ch = Fn10583(m, F+16, f+16, aN)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		Z = E
		goto x
	}
y:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aO == -1 {
		goto w
	}
	Y = aO + W
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aP != f {
		E = Y
		F = aP
		goto aH
	}
	Z = Y
x:
	aa = Z
aI:
	if aa != 0 {
		o = aa
		goto h
	}
	m.StepsLeft = b - 1
	Fn3256(m, f)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	r = b7 + 8
	goto L
N:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < R {
		f = j
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R <= 47 {
		goto aJ
	}
aK:
	C = j + 16
	aG = k + -4
	y = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = base.B2i32(b4 == 45)
	U = int32(*(*int8)(unsafe.Add(a, uint32(C+T))))
	if base.B2i32(U == 48)&base.B2i32(2 <= uint32(S)) != 0 {
		t = y
		goto c
	}
	aH = S - T
	aI = 10
	if base.B2i32(aI < aH)|base.B2i32(aH == aI)&base.B2i32(51 <= U) != 0 {
		t = y
		goto c
	}
	s = U - 48
	D = T + 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = s
	if S == D {
		goto aM
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aJ = (b6 - 48) & 255
	if 9 < uint32(aJ) {
		t = y
		goto c
	}
	s = s*10 + aJ
	D = D + 1
	goto aL
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = b2
	goto k
aJ:
	if R != 45 {
		f = j
		goto f
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((b3-58)&255) < 246 {
		f = j
		goto f
	}
	goto aK
aN:
	if t != 0 {
		goto k
	}
	f = j
	goto f
c:
	goto aN
aM:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b5 == 45 {
		goto aO
	}
	if s < 0 {
		t = y
		goto c
	}
aP:
	t = 1
	goto c
aO:
	if s-1 < 0 {
		t = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - s
	goto aP
P:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cb
	goto k
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+48))
	f = ca
	goto f
aF:
	m.StepsLeft = b - 1
	cc = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = cd
	goto aG
w:
	aa = 0
	goto aI
l:
	m.StepsLeft = b - 1
	Fn3254(m, ac)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto p
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(ck) <= uint32(u) {
		ac = u
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = cl + u<<4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if cm == 0 {
		ac = u
		goto l
	}
	o = aQ
	goto h
aQ:
	if ab != 0 {
		o = ab
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ac = cq
	goto l
z:
	goto aQ
aC:
	ab = 0
	goto z
aD:
	cp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cp == 0 {
		ab = G
		goto z
	}
	goto aE
R:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = aV + 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if cs == 0 {
		H = aW
		goto q
	}
	ad = aW
	goto S
}
func Fn4159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, f, a0, a1, R, S, a2, a3, p, a4, a5, T, a6, a7, q, a8 int32
	var U, a9, V, ba, bb, bc, bd, d, h, W, r, be, bf, s, X, bg int32
	var bh, g, Y, bi, bj, Z, bk, bl, t, bm, aa, bn, ab, bo, bp, e int32
	var bq, ac, ad, u, v, w, x, br, bs, ae, af, y, bt, ag, i, bu int32
	var bv, ah, bw, bx, z, by, ai, bz, aj, bA, bB, bC, ak, bD, al, am int32
	var bE, bF, j, an, bG, bH, A, B, bI, ao, C, ap, k, l, bJ, aq int32
	var bK, bL, ar, D, as, E, F, c, bM, at, au, bN, bO, bP, av, aw int32
	var ax, ay, az, bQ, bR, bS, aA, bT, bU, G, bV, aB, bW, aC, bX, bY int32
	var aD, bZ, b0, b1, aE, b2, b3, H, b4, aF, b5, aG, b6, b7, I, aH int32
	var b8, b9, ca, cb, cc, cd, ce, cf, J, cg, ch, ci, cj, ck, aI, cl int32
	var cm, K, cn, aJ, co, aK, cp, cq, cr, aL, cs, ct, L, cu, aM, cv int32
	var aN, cw, cx, cy, cz, cA, cB, cC, aO, cD, cE, N, cF, aP, cG, aQ int32
	var cH, cI, cJ, cK, cL, aR, cM, cN, O, cO, aS, cP, aT, cQ, cR, n int32
	var cS, cT, o, aU, aV, aW, cU, cV, cW, cX, P, cY, aX, cZ, aY, c0 int32
	var c1, c2, Q int32
	_ = bG
	aZ = m.G0
	f = aZ - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(a0+a1)))
	if R == 0 {
		goto q
	}
	d = R
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if W&6 != 0 {
		goto s
	}
	s = l0 + h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if X != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3722(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	g = 12715888
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y != 6 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bq != 5 {
		goto g
	}
	ac = e + 16
	ad = 8437280
	if ac == ad {
		goto v
	}
	u = ac
	v = ad
	w = 5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto x
	}
	x = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[37]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[37]))))
	if ae == af {
		u = u + x
		v = v + x
		w = w - x
		goto w
	}
	y = ae - af
h:
	if y != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + bt
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bu&64 != 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bv + 1
	ah = 262
z:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bw&6 == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if by == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bz - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4646(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
e:
	Q = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return Q
a:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = c2
	goto i
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	p = Fn3219(m, a2, a3, 512)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if p == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = p
	d = p
	goto r
b:
	m.StepsLeft = b
	return 0
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = T
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a6&6 == T {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if a8 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
s:
	if W == 2 {
		goto B
	}
	r = l0 + h
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if be != 10 {
		g = r
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	g = bf + 8
	goto c
B:
	g = l0 + h
	goto c
t:
	if X != 10 {
		g = s
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	g = bg + 8
	goto c
u:
	m.StepsLeft = b - 1
	Fn3235(m, Y)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = Z
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bk&6 == Z {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bm == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bn - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto a
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bC&1 == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ak == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[53]))
	al = *(*int32)(unsafe.Add(a, uint32(bD+ak)))
	if al != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bE = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	j = bE
k:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an == 0 {
		goto E
	}
	A = an
F:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(B+(bI|A)<<2)))
	if ao == -1 {
		goto l
	}
	C = ao + B
	ap = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ap == e {
		E = C
		goto m
	}
	k = C
	l = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bJ != A) != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq != bK {
		goto n
	}
	m.StepsLeft = b - 1
	bL = Fn10583(m, l+16, e+16, aq)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		E = k
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ar == -1 {
		goto l
	}
	D = ar + B
	as = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if as != e {
		k = D
		l = as
		goto G
	}
	E = D
m:
	F = E
H:
	if F != 0 {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619709, f)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cL)+8)) = aR
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cM&6 == aR {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cN
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cO == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cP - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4646(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	goto a
v:
	y = 0
	goto h
x:
	y = 0
	goto h
y:
	ah = 6
	goto z
j:
	j = d + 132
	goto k
C:
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am != 0 {
		j = am
		goto k
	}
	goto D
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aU&65280 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aV&15 != 8 {
		goto J
	}
	aW = 0
K:
	if aW == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
p:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cW&6 == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cY == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4646(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
f:
	Q = l1 + 28
	goto i
E:
	m.StepsLeft = b - 1
	bG = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = bH
	goto F
l:
	F = 0
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&1 != 0 {
		goto M
	}
	if au&4 != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bP = Fn4420(m, bO, at)
	a = m.M
	b = m.StepsLeft
	av = bP
O:
	aw = av
P:
	if aw == 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aD&2 != 0 {
		goto R
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = 0
	if base.B2i32(I&2048 == aH)|I&16 == aH {
		goto S
	}
	J = aD
T:
	if J&268435456 == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(cg == 0)|J&4096 != 0 {
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ch != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	ci = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci != -1 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ck)+8)) = aI
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cl&6 == aI {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cn == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = co - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4646(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	goto a
M:
	av = 1
	goto O
N:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = base.B2i32(bN == at)
	goto P
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax&4 != 0 {
		goto U
	}
	ay = 8581714
V:
	if ax&1 != 0 {
		goto W
	}
	az = ay
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = az
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619575, f+32)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bS)+8)) = aA
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bT&6 == aA {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bV == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4646(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto a
U:
	ay = 8540116
	goto V
W:
	az = 8606182
	goto X
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bZ
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, f+16)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b1)+8)) = aE
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b2&6 == aE {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if b4 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4646(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto a
d:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cy != 11 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cA = Fn713(m, c, e, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if cA == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cC)+8)) = aO
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cD&6 == aO {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cF == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cG = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4646(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	goto a
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = aL
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cs&6 == aL {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cu == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4646(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto a
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if b9 == 2 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn3250(m, c, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc == 2 {
		goto ab
	}
ac:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	if ce != 0 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = cf
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I | 16
	goto aa
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd & -17
	goto ac
J:
	aW = aV & 128
	goto K
L:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cU + 1
	goto p
}
func Fn4163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, f, aX, d, aY, aZ, Q, a0, a1, p, a2, R, a3, S, a4, a5 int32
	var h, T, q, a6, a7, r, U, a8, a9, g, V, ba, bb, W, bc, bd int32
	var s, be, X, bf, Y, bg, bh, e, bi, Z, aa, t, u, v, w, bj int32
	var bk, ab, ac, x, bl, ad, i, bm, bn, ae, bo, bp, y, bq, af, br int32
	var ag, bs, bt, bu, ah, bv, ai, aj, bw, bx, j, ak, by, bz, z, A int32
	var bA, al, B, am, k, l, bB, an, bC, bD, ao, C, ap, D, E, c int32
	var bE, aq, ar, bF, bG, bH, as, at, au, av, aw, bI, bJ, bK, ax, bL int32
	var bM, F, bN, ay, bO, az, bP, bQ, aA, bR, bS, bT, aB, bU, bV, G int32
	var bW, aC, bX, aD, bY, bZ, H, aE, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var I, b8, b9, ca, cb, cc, aF, cd, ce, J, cf, aG, cg, aH, ch, ci int32
	var cj, aI, ck, cl, K, cm, aJ, cn, aK, co, cp, cq, cr, cs, ct, cu int32
	var aL, cv, cw, L, cx, aM, cy, aN, cz, cA, cB, cC, cD, aO, cE, cF int32
	var N, cG, aP, cH, aQ, cI, cJ, n, cK, cL, o, aR, aS, aT, cM, cN int32
	var cO, cP, O, cQ, aU, cR, aV, cS, cT, cU, P int32
	_ = by
	aW = m.G0
	f = aW - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3216(m, 0, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 != 0 {
		goto r
	}
	r = l0 + h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if U != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3722(m, h, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	g = 12715888
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if V != 6 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi != 5 {
		goto g
	}
	Z = e + 16
	aa = 8437280
	if Z == aa {
		goto u
	}
	t = Z
	u = aa
	v = 5
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto w
	}
	w = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[37]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[37]))))
	if ab == ac {
		t = t + w
		u = u + w
		v = v - w
		goto v
	}
	x = ab - ac
h:
	if x != 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + bl
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bm&64 != 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ae
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bo&6 == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bq == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = br - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4646(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
e:
	P = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return P
a:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cU
	goto i
b:
	m.StepsLeft = b
	return 0
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = Q
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == Q {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a2 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
r:
	if T == 2 {
		goto z
	}
	q = l0 + h
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a6 != 10 {
		g = q
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	g = a7 + 8
	goto c
z:
	g = l0 + h
	goto c
s:
	if U != 10 {
		g = r
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	g = a8 + 8
	goto c
t:
	m.StepsLeft = b - 1
	Fn3235(m, V)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = W
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bc&6 == W {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if be == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto a
g:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bu&1 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ah == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, _consts[53]))
	ai = *(*int32)(unsafe.Add(a, uint32(bv+ah)))
	if ai != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	bw = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	j = bw
k:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == 0 {
		goto C
	}
	z = ak
D:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, uint32(A+(bA|z)<<2)))
	if al == -1 {
		goto l
	}
	B = al + A
	am = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if am == e {
		D = B
		goto m
	}
	k = B
	l = am
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bB != z) != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if an != bC {
		goto n
	}
	m.StepsLeft = b - 1
	bD = Fn10583(m, l+16, e+16, an)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		D = k
		goto m
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == -1 {
		goto l
	}
	C = ao + A
	ap = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ap != e {
		k = C
		l = ap
		goto E
	}
	D = C
m:
	E = D
F:
	if E != 0 {
		goto G
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619709, f)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cD)+8)) = aO
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cE&6 == aO {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cG == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cH - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4646(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	goto a
u:
	x = 0
	goto h
w:
	x = 0
	goto h
x:
	ae = 6
	goto y
j:
	j = d + 132
	goto k
A:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		j = aj
		goto k
	}
	goto B
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cL
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aR&65280 == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aS&15 != 8 {
		goto H
	}
	aT = 0
I:
	if aT == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
p:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cO&6 == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cQ == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cR - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4646(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
f:
	P = l1 + 28
	goto i
C:
	m.StepsLeft = b - 1
	by = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = bz
	goto D
l:
	E = 0
	goto F
G:
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&1 != 0 {
		goto K
	}
	if ar&4 != 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn4420(m, bG, aq)
	a = m.M
	b = m.StepsLeft
	as = bH
M:
	at = as
N:
	if at == 0 {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aA&2 != 0 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = 0
	if base.B2i32(H&2048 == aE)|H&16 == aE {
		goto Q
	}
	I = aA
R:
	if I&268435456 == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(b8 == 0)|I&4096 != 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b9 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	ca = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca != -1 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cc)+8)) = aF
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cd&6 == aF {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if cf == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4646(m, ch)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto a
K:
	as = 1
	goto M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = base.B2i32(bF == aq)
	goto N
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&4 != 0 {
		goto S
	}
	av = 8581714
T:
	if au&1 != 0 {
		goto U
	}
	aw = av
V:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aw
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619575, f+32)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = ax
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bL&6 == ax {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bN == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bO - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4646(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
S:
	av = 8540116
	goto T
U:
	aw = 8606182
	goto V
P:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bR
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, f+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bT)+8)) = aB
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bU&6 == aB {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bW == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bX - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4646(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto a
d:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cq != 11 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cs = Fn713(m, c, e, cr)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if cs == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cu)+8)) = aL
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cv&6 == aL {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cx == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	cy = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4646(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto a
W:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cj)+8)) = aI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ck&6 == aI {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cm == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4646(m, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto a
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 == 2 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn3250(m, c, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if b4 == 2 {
		goto Z
	}
aa:
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b6 != 0 {
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = b7
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H | 16
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5 & -17
	goto aa
H:
	aT = aS & 128
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cM + 1
	goto p
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ae, c, af, A, e, B, p, q, ag, ah, ai, aj, ak, d, f int32
	var al, C, D, am, E, l, F, j, G, H, I, an, ao, J, ap, K int32
	var L, aq, ar, N, as, O, r, g, at, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, Q, aL, aM, n, aN int32
	var aO, aP, h, R, aQ, s, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, o, S, a2, a3, a4, T, U, a5, a6, t, u, a7, a8, a9, v int32
	var ba, V, k, W, w, X, Y, x, i, bb, y, bc, Z, aa, bd, be int32
	var bf, bg, bh, ab, bi, ac, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK int32
	var ad int64
	z = 0
	ae = m.G0
	c = ae - 160
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&128 == z {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8394613, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8715932, c+16)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bH
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8536092, c+96)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bD
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8606274, c+112)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bz
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8566325, c+128)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8438427, c+144)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bu
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8407551, c+48)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8708237, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8396677, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8539935, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8396637, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8540027, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8389531, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8390040, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	B = A
	p = l3 + 12
	q = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(q) {
		goto v
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[62])) = al
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am&7 == D {
		goto w
	}
	E = 1
x:
	l = C | E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&16 != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = C & 32
	H = l & 4
	if H != 0 {
		goto y
	}
	I = 0
z:
	if I != 0 {
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if an&1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l | 64
	if j != 0 {
		goto q
	}
B:
	if H != 0 {
		goto p
	}
	if G == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8513078, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if ah == 0 {
		goto C
	}
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj == 0 {
		goto E
	}
F:
	m.G0 = c + 160
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 26
	goto D
E:
	m.StepsLeft = b - 1
	Fn344(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return
w:
	E = D
	goto x
y:
	I = G
	goto z
c:
	J = -1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ap != 3 {
		r = J
		goto d
	}
	K = f + 16
	L = 3
	m.StepsLeft = b - 1
	aq = Fn4695(m, K, L, 8423612, L)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != 3 {
		r = J
		goto d
	}
	N = 3
	m.StepsLeft = b - 1
	as = Fn4695(m, K, N, 8422890, N)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto H
	}
	O = 1
I:
	r = O
d:
	g = r
J:
	if g == -1 {
		goto n
	}
	if j == 0 {
		goto e
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if at != 287 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	m.StepsLeft = b - 1
	ay = Fn579(m, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn582(m, 256, ay)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aD = Fn4875(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn579(m, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn583(m, 513, aA, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn583(m, 518, aH, P)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = aJ
L:
	m.StepsLeft = b - 1
	aL = Fn591(m, 132, Q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto M
	}
	if n != 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	m.StepsLeft = b - 1
	aZ = Fn579(m, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	a1 = m.G0
	o = a1 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c - -64
	m.StepsLeft = b - 1
	S = Fn588(m, 0, o+12)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	a3 = Fn591(m, 136, S)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3
	T = S + 8
O:
	m.StepsLeft = b - 1
	U = Fn585(m, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 14
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	t = T
	u = 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	a7 = Fn4447(m, 0, 8619525, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	v = Fn4804(m, 0, d, 1, a9, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = l0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V != 0 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 8 <= uint32(W-w) {
		goto R
	}
	X = 24
	Y = W - k
	if uint32(Y) <= uint32(X) {
		goto S
	}
	x = Y
T:
	m.StepsLeft = b - 1
	i = Fn4978(m, x)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + x
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	y = i + 16
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = bc
V:
	aa = Z + g<<2
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bd != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = v
	if g != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	be = Fn347(m, l0, v)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab&64 != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bi - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	if u != 0 {
		goto Z
	}
aa:
	if t != 0 {
		goto ab
	}
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bk
	p = p + 4
	q = q + 1
	goto u
ad:
	if j == 0 {
		goto o
	}
	goto c
A:
	if base.B2i32(F&64 == 0)|j != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l | 64
	goto B
G:
	g = 0
	goto J
H:
	O = -1
	goto I
K:
	m.StepsLeft = b - 1
	au = Fn582(m, 278, P)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = au
	goto L
M:
	if n != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aN = Fn590(m, 136)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	t = 0
	u = d + 36
	goto P
N:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if R&8 != 0 {
		goto k
	}
	if R&16 != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aQ != 0 {
		goto i
	}
	s = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(aR == s)^base.B2i32(l2 != s) != 0 {
		T = s
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn345(m, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Z = V
	goto V
R:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 8
	y = w
	goto U
S:
	x = X
	goto T
W:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = bh + 1
	goto f
X:
	m.StepsLeft = b - 1
	Fn346(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto ac
}
func Fn4931(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aK, X, aL, aM, l, f, n, aN, g, r, Y, aO, E, F, G int32
	var Z, aP, aa, ab, ac, ad, ae, af, s, aQ, aR, ag, aS, ah, ai, aT int32
	var t, k, d, aj, aU, aV, ak, al, H, aW, am, h, aX, aY, an, aZ int32
	var ao, ap, a0, aq, a1, ar, u, as, a2, a3, at, a4, au, av, a5, c int32
	var aw, ax, a6, e, i, j, ay, I, az, v, w, aA, J, x, K, L int32
	var a7, o, a8, aB, N, O, P, Q, R, aC, a9, S, y, aD, ba, z int32
	var A, B, bb, bc, C, bd, aE, be, bf, bg, bh, p, aF, aG, bi, T int32
	var aH, bj, bk, q, bl, aI, bm, bn, bo, bp, U, aJ, V, bq, br, bs int32
	var bt, bu, bv, D, bw, bx int32
	var by float64
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == W {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if X == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aL = m.T0[X].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	m.StepsLeft = b
	return aL
m:
	l = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 30 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	c = a5
	aw = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = c + 368
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 1
	i = a6
	j = aw
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(i) {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bb != 511 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c == bc {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bd != c {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if be != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aE
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	p = bh - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	by = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(aF+p), base.F64_add(by, float64(0.1))) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aF + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	aH = 16711935
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(T, int32(24))&aH | base.I32_rotr(T&aH, int32(8)) ^ (bj ^ (c + 12))
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	D = C
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if D != bw {
		c = D
		aw = j
		goto q
	}
	m.StepsLeft = b
	return j << 12
n:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto w
g:
	l = l + 1
	goto o
p:
	f = l << 2
	n = f + (l0 + 20)
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aN
	r = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto x
	}
	Y = g & -2097152
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aO != l0 {
		goto a
	}
	E = Y + 432
	F = int32(uint32(g)>>12) & 511
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<2)))
	if G&1073741824 != 0 {
		goto y
	}
	aa = F
	ab = G
z:
	ac = int32(uint32(ab)>>16) & 1023
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if uint32(ad) <= uint32(ac) {
		goto a
	}
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(E+aa<<2))) = ae<<16 | (l | -2147483648)
	af = base.B2i32(ae == ad) | r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		g = s
		r = af
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	ag = g + aR - 4
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aQ ^ aS ^ ag
	ai = 16711935
	if s == base.I32_rotr(ah&ai, int32(8))|base.I32_rotr(ah, int32(24))&ai {
		g = s
		r = af
		goto h
	}
	goto a
x:
	if r&1 == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	t = aT
	k = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto g
	}
	aj = d & -2097152
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aU != l0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	ak = aj + 432
	al = int32(uint32(d)>>12) & 511
	H = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if H&1073741824 != 0 {
		goto A
	}
	am = H
B:
	if aV == int32(uint32(am)>>16)&1023 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == n {
		t = u
		k = d
		goto c
	}
	as = 0
	if u == as {
		t = as
		k = d
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	at = d + a3 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = a2 ^ a4 ^ at
	av = 16711935
	if u == base.I32_rotr(au&av, int32(8))|base.I32_rotr(au, int32(24))&av {
		t = u
		k = d
		goto c
	}
	goto a
y:
	Z = F - int32(uint32(G)>>16)&511
	aP = *(*int32)(unsafe.Add(a, uint32(E+Z<<2)))
	aa = Z
	ab = aP
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(ak+(al-int32(uint32(H)>>16)&511)<<2)))
	am = aW
	goto B
C:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if k == n {
		d = h
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	aq = k + a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = aq ^ (a1 ^ (base.I32_rotr(h, int32(24))&ar | base.I32_rotr(h&ar, int32(8))))
	d = h
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	an = d + aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aX ^ aZ ^ an
	ap = 16711935
	if h != base.I32_rotr(ao&ap, int32(8))|base.I32_rotr(ao, int32(24))&ap {
		goto a
	}
	goto E
s:
	ay = 1
	I = int32(uint32(e) >> 5)
	az = I << 2
	v = ax + az
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = ay << (uint(e) % 32)
	if w&aA == 0 {
		z = ay
		A = i
		B = j
		goto d
	}
	J = c + 432 + e<<2
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	if x < 0 {
		goto F
	}
	z = x & 1023
	A = i
	B = j
d:
	e = e + z
	i = A
	j = B
	goto r
F:
	K = x & 31
	L = K << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	if a7 != int32(uint32(x)>>16)&1023 {
		*(*int32)(unsafe.Add(a, uint32(J))) = K | -2147483648
		ba = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
		z = ba
		A = i
		B = j
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + a8
	if int32(1)<<(uint(K)%32)&851967 != 0 {
		goto G
	}
	aB = e & 31
	N = e + o - 1
	O = int32(uint32(N) >> 5)
	if O != I {
		goto H
	}
	y = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w & (y<<(uint(aB)%32)&int32(uint32(y)>>(uint(N^y)%32)) ^ y)
j:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	if e+o == i {
		goto I
	}
	aD = i
J:
	z = o
	A = aD
	B = o + j
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & int32(int64(aA)^int64(int32(-1)))
	goto j
H:
	P = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w & int32(int64(P<<(uint(aB)%32))^int64(P))
	Q = I ^ P + O
	R = az + (c + 372)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		aC = ax + O<<2
		a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
		S = -1
		*(*int32)(unsafe.Add(a, uint32(aC))) = a9 & (int32(uint32(S)>>(uint(N^S)%32)) ^ S)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	Q = Q - 1
	R = R + 4
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aD = e
	goto J
k:
	m.StepsLeft = b - 1
	Fn4932(m, l0, c, 2097152)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	D = C
	goto f
e:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = bu
	goto f
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bk - 2097152
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(bn) < uint32(bm) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = bo ^ (bp ^ (q + 12))
	aJ = 16711935
	V = base.I32_rotr(U&aJ, int32(8)) | base.I32_rotr(U, int32(24))&aJ
	if V&2097151 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bq != V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br ^ (c + 12) ^ U
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn4932(m, l0, bs, 2097152)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto v
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if p != aG {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bi < 4 {
		goto l
	}
	goto u
L:
	if aG != p {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aI = bl + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = aI
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = p
	aI = 0
	goto N
}
func Fn5094(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aC, y, T, I, U, J, aD, V, aE, aF, W, aG, aH, l, e int32
	var c, X, Y, Z, aa, h, aI, aJ, z, aK, o, ab, ac, aL, aM, aN int32
	var p, q, f, K, r, A, B, aO, aP, aQ, ad, aR, L, aS, ae, aT int32
	var aU, af, aV, ag, aW, N, s, ah, ai, aj, ak, i, aX, aY, C, aZ int32
	var al, am, an, j, a0, a1, D, a2, t, n, a3, ao, a4, a5, a6, a7 int32
	var a8, u, a9, d, ap, aq, ba, bb, bc, bd, be, bf, ar, as, at, bg int32
	var bh, v, au, av, k, bi, bj, E, bk, g, O, w, F, G, bl, bm int32
	var bn, aw, bo, P, bp, ax, bq, br, ay, bs, az, bt, Q, x, bu, R int32
	var bv, bw, bx, by, bz, bA, bB, aA, H, aB, bC int32
	_, _ = be, bA
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	y = S
	T = aC
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 92 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = y + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(I) <= uint32(U-J) {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch aD - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 90, 91, 92, 93:
		goto t
	default:
	case 84:
		goto u
	}
h:
	m.StepsLeft = b - 1
	Fn5093(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 0
	if base.B2i32(H == aB)|base.B2i32(H == 45)|base.B2i32(H == 93) == aB {
		goto v
	}
m:
	m.StepsLeft = b
	return
g:
	l = m.G0
	e = l + -64
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch X - 91 {
	case 0, 2:
		goto w
	case 1:
		goto x
	default:
	}
	if X != 0 {
		goto y
	}
	Y = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = 8707092
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aa
	h = 0
	m.StepsLeft = b - 1
	aI = Fn5494(m, h, h, h, h, h, 14, Y, 3, h, aa, Z, h, c-Z, 8735765, l+-32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn5484(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = e - -64
	goto l
u:
	W = y + 6
	if uint32(I) <= uint32(W-J) {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aG == 45 {
		goto g
	}
	goto h
t:
	V = y + 2
	if uint32(V-J) < uint32(I) {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn5093(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
z:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == 45 {
		goto g
	}
	goto A
a:
	m.StepsLeft = b
	return
n:
	if n != 45 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = t + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ao-a4) < uint32(a3) {
		goto B
	}
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	switch a6 - 91 {
	case 0, 3:
		goto i
	default:
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + a7
	goto b
w:
	al = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = 8560350
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = an
	j = 0
	m.StepsLeft = b - 1
	a0 = Fn5494(m, j, j, j, j, j, 14, al, 3, j, an, am, j, c-am, 8735765, l+-16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	D = 0
	m.StepsLeft = b - 1
	Fn5484(m, D, D, D, 14, D)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 4
	f = l + -4
	K = 0
	if base.B2i32(c == K)|base.B2i32(f == K) == K {
		goto D
	}
	if f == 0 {
		goto E
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
E:
	N = -1
o:
	s = N
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= s {
		t = ah
		n = s
		goto n
	}
	ai = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 8666653
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	i = 0
	m.StepsLeft = b - 1
	aX = Fn5494(m, i, i, i, i, i, 14, ai, 3, i, ak, aj, i, ah-aj, 8735765, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 <= aX {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	C = 0
	m.StepsLeft = b - 1
	Fn5484(m, C, C, C, 14, C)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
x:
	o = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ab - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 90, 91, 92, 93:
		goto F
	default:
	case 77:
		p = o
		q = 10
		goto e
	case 81:
		goto G
	case 83:
		goto H
	case 84:
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8537183)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 1
	t = p
	n = q
	goto n
G:
	p = o
	q = 13
	goto e
F:
	p = o
	q = ab
	goto e
I:
	m.StepsLeft = b - 1
	ac = Fn5097(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ac < 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = aM
	q = ac
	goto e
H:
	p = o
	q = 9
	goto e
D:
	r = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	A = r & 255
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= r {
		goto J
	}
	if B < 2 {
		goto c
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aO {
		goto c
	}
	if uint32(r) <= 4294967263 {
		goto K
	}
	if B == 2 {
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < aQ {
		goto c
	}
	if uint32(r) <= 4294967279 {
		goto L
	}
	if uint32(B) < 4 {
		goto c
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < aT {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = A<<18&1835008 | aU&63<<12
	if uint32(af-1114112) < 4293918720 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ag = 63
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = aV&ag | aW&ag<<6 | af
	goto j
J:
	if B <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	s = A
	goto j
K:
	if uint32(r) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	s = A<<6&1984 | aP&63
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	ad = A << 12 & 61440
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	L = ad | aR&63<<6
	if uint32(L) < 2048 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ae = L | aS&63
	if uint32(L) < 55296 {
		N = ae
		goto o
	}
	if uint32(ad) < 57344 {
		goto c
	}
	N = ae
	goto o
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	u = t + a8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a9 != 45 {
		goto p
	}
	d = u + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = d - ap
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ba) <= uint32(aq) {
		goto M
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch bb - 91 {
	case 0, 2:
		goto p
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ar - 91 {
	case 0, 2:
		goto N
	case 1:
		goto O
	default:
	}
	if ar != 0 {
		goto P
	}
N:
	au = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
	av = 8560373
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	k = 0
	m.StepsLeft = b - 1
	bi = Fn5494(m, k, k, k, k, k, 14, au, 3, k, av, ap, k, aq, 8735765, l+-48)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 <= bi {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	E = 0
	m.StepsLeft = b - 1
	Fn5484(m, E, E, E, 14, E)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
B:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if a5 == 93 {
		goto i
	}
	goto C
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	be = Fn5095(m, l0, bc, bd, 2, n, n, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
q:
	if uint32(R) < uint32(n) {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw + bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bA = Fn5095(m, l0, by, bz, 2, n, R, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 4
	g = l + -4
	O = 0
	if base.B2i32(d == O)|base.B2i32(g == O) == O {
		goto R
	}
	if g == 0 {
		goto S
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
S:
	Q = -1
r:
	x = Q
k:
	if 0 <= x {
		R = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8666653)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	switch as - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 90, 91, 92, 93:
		goto T
	default:
	case 77:
		v = 10
		goto f
	case 81:
		goto U
	case 83:
		goto V
	case 84:
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8537183)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 1
	R = v
	goto q
U:
	v = 13
	goto f
T:
	v = as
	goto f
W:
	m.StepsLeft = b - 1
	at = Fn5097(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 <= at {
		v = at
		goto f
	}
	goto b
V:
	v = 9
	goto f
R:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	F = w & 255
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= w {
		goto X
	}
	if G < 2 {
		goto d
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -65 < bl {
		goto d
	}
	if uint32(w) <= 4294967263 {
		goto Y
	}
	if G == 2 {
		goto d
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -65 < bn {
		goto d
	}
	if uint32(w) <= 4294967279 {
		goto Z
	}
	if uint32(G) < 4 {
		goto d
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < bq {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ay = F<<18&1835008 | br&63<<12
	if uint32(ay-1114112) < 4293918720 {
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	az = 63
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	x = bs&az | bt&az<<6 | ay
	goto k
X:
	if G <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	x = F
	goto k
Y:
	if uint32(w) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = F<<6&1984 | bm&63
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	aw = F << 12 & 61440
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	P = aw | bo&63<<6
	if uint32(P) < 2048 {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ax = P | bp&63
	if uint32(P) < 55296 {
		Q = ax
		goto r
	}
	if uint32(aw) < 57344 {
		goto d
	}
	Q = ax
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8560709)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bC == 0 {
		y = aA
		T = H
		goto s
	}
	goto m
	goto m
}
func Fn5096(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, J, k, b, K, L, N, O, P, Q, v, R, w, S, x, T int32
	var y, z, A, i, U, V, o, W, p, s, l, t, B, C, D, E int32
	var X, n, Y, F, G, H, j, Z, aa, q, ab, d, c, u, ac, g int32
	var ad, r, ae, af, ag, ah, ai, I, aj, ak, al, am int32
	var h int64
	e = 0
	J = m.G0
	k = J - 32
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch K - 67 {
	case 0:
		goto e
	default:
	case 6:
		goto f
	case 9:
		goto g
	case 10:
		goto h
	case 11:
		goto i
	case 13:
		goto j
	case 16:
		goto k
	case 23:
		goto l
	}
	F = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 8389467
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	j = 0
	m.StepsLeft = f - 1
	Z = Fn5494(m, j, j, j, j, j, 14, F, 3, j, H, G, j, b-G, 8735765, k)
	a = m.M
	f = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	q = 0
	m.StepsLeft = f - 1
	Fn5484(m, q, q, q, 14, q)
	a = m.M
	f = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	m.G0 = k + 32
	m.StepsLeft = f
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ah != 3 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	m.StepsLeft = f - 1
	aj = Fn5095(m, l0, u, ai, d, I, I, c)
	a = m.M
	f = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = f - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	a = m.M
	f = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 101
	c = e
	goto a
f:
	x = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if T != 115 {
		goto o
	}
	p = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if base.B2i32(uint32((s&223-65)&255) < 26)|base.B2i32(s == 45) == 0 {
		goto p
	}
q:
	l = b + 3
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = 255
	if base.B2i32(base.B2i32(uint32((t&223-65)&B) < 26)|base.B2i32(t == 45) == 0)&base.B2i32(9 < uint32((t-48)&B)) != 0 {
		C = l
		goto d
	}
	l = l + 1
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch S - 99 {
	case 0:
		goto s
	default:
		d = 131
		c = e
		goto a
	case 3:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	}
k:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + v
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	w = R - 99
	switch (w<<7 | int32(uint32(w&254)>>(uint(v)%32))) & 255 {
	case 0:
		goto w
	default:
		d = 126
		c = e
		goto a
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 108 {
	case 0:
		goto A
	default:
		d = 122
		c = e
		goto a
	case 4:
		goto B
	case 7:
		goto C
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch P - 99 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		d = 114
		c = e
		goto a
	case 6:
		goto H
	case 12:
		goto I
	case 16:
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch O - 100 {
	case 0:
		goto K
	default:
		d = 110
		c = e
		goto a
	case 8:
		goto L
	case 11:
		goto M
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 99 {
	case 0:
		goto N
	default:
		d = 106
		c = e
		goto a
	case 2:
		goto O
	case 11:
		goto P
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch L - 108 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		d = 100
		c = e
		goto a
	case 3:
	case 8:
		goto S
	case 9:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 105
	c = e
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 104
	c = e
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 103
	c = e
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 102
	c = e
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 109
	c = e
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 108
	c = e
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 107
	c = e
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 113
	c = e
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 112
	c = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 111
	c = e
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 121
	c = e
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 120
	c = e
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 119
	c = e
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 118
	c = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 117
	c = e
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 116
	c = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 115
	c = e
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 125
	c = e
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 124
	c = e
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 123
	c = e
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 130
	c = e
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 129
	c = e
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 128
	c = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 127
	c = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 135
	c = e
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 134
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 133
	c = e
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 132
	c = e
	goto a
o:
	y = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 8582179
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	i = 0
	m.StepsLeft = f - 1
	U = Fn5494(m, i, i, i, i, i, 14, y, 3, i, A, z, i, x-z, 8735765, k+16)
	a = m.M
	f = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 <= U {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	o = 0
	m.StepsLeft = f - 1
	Fn5484(m, o, o, o, 14, o)
	a = m.M
	f = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto c
	}
b:
	m.StepsLeft = f
	return
d:
	D = 136
	m.StepsLeft = f - 1
	E = Fn5021(m, p, C-p)
	a = m.M
	f = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if E != 0 {
		d = D
		c = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	m.StepsLeft = f - 1
	Fn5484(m, n, n, n, 14, n)
	a = m.M
	f = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = D
	c = n
	goto a
p:
	if 9 < uint32((s-48)&255) {
		C = p
		goto d
	}
	goto q
m:
	ac = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = f - 1
	g = m.T0[ac].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	f = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if g != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(g))) = h
		*(*int64)(unsafe.Add(a, uint32(g)+56)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+48)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	r = 0
	m.StepsLeft = f - 1
	Fn5484(m, r, r, r, 14, r)
	a = m.M
	f = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	af = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = f - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	f = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bv, c, t, bw, bx, u, j, A, ac, ad, ae, by, bz, af, bA int32
	var bB, ag, d, ah, bC, ai, bD, bE, bF, aj, bG, bH, ak, bI, bJ, al int32
	var B, e, am, an, l, D, ao, ap, aq, v, E, bK, F, ar, as, at int32
	var au, av, aw, n, G, bL, H, ax, ay, az, k, bM, aA, aB, w, I int32
	var bN, J, aC, aD, aE, aF, aG, aH, o, K, bO, L, aI, aJ, aK, aL int32
	var bP, bQ, aM, aN, bR, bS, bT, bU, bV, N, aO, bW, bX, f, aP, bY int32
	var bZ, aQ, b0, aR, O, b1, b2, b3, b4, aS, b5, p, b6, aT, b7, aU int32
	var aV, b8, aW, b9, aX, ca, aY, C, g, aZ, a0, q, P, a1, a2, a3 int32
	var x, Q, cb, R, a4, a5, a6, a7, a8, a9, r, S, cc, T, ba, bb int32
	var bc, y, cd, bd, be, z, U, ce, V, bf, bg, bh, bi, bj, bk, s int32
	var W, cf, X, bl, bm, bn, bo, cg, ch, bp, ci, cj, ck, cl, cm, Y int32
	var bq, cn, co, Z, br, cp, cq, bs, cr, bt, aa, cs, ct, cu, cv, bu int32
	var cw, h, cx, i int32
	ab = 0
	bv = m.G0
	c = bv - 16
	m.G0 = c
	t = -1
	if l1 == ab {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn5154(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((bx&223-65)&255) {
		goto h
	}
	u = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l1 + u
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ac = 255
	if base.B2i32(uint32((A-48)&ac) < 10)|base.B2i32(uint32((A&223-65)&ac) < 26) == 0 {
		goto S
	}
T:
	u = u + 1
	goto R
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn5154(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 47 {
		goto U
	}
	aY = 0
	if l0 == aY {
		q = aY
		goto e
	}
	C = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aZ = 255
	if base.B2i32(uint32((g-48)&aZ) < 10)|base.B2i32(uint32((g&223-65)&aZ) < 26)|(base.B2i32(g == 95)|base.B2i32(uint32(g-45) < 2))|base.B2i32(g == 126) != 0 {
		q = C
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a0&1 != 0 {
		goto V
	}
	if a0&4 == 0 {
		goto D
	}
	if base.I32_extend8_s(g) < 33 {
		q = C
		goto e
	}
	switch g - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		q = C
		goto e
	default:
	}
D:
	q = 0
e:
	if q != 0 {
		goto i
	}
	P = aT - 33
	if 31 < uint32(P) {
		goto B
	}
	if int32(1)<<(uint(P)%32)&-1778380823 != 0 {
		goto i
	}
	if P != 4 {
		goto B
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((a1-48)&255) < 10 {
		goto E
	}
	switch a1 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
	}
B:
	if l0 == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if br == 63 {
		goto Y
	}
	bt = Z
	aa = br
Z:
	if aa&255 == 35 {
		goto aa
	}
	bu = aa
ab:
	if bu&255 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5154(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ad:
	h = 1
c:
	m.StepsLeft = b - 1
	Fn5154(m, l0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = h
	goto b
ae:
	if l0 != 0 {
		goto af
	}
	ag = A
ag:
	if ag&255 != 58 {
		goto h
	}
	d = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah == 47 {
		goto ah
	}
	al = 0
	if l0 == al {
		l = al
		goto f
	}
	B = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = 255
	if base.B2i32(uint32((e-48)&am) < 10)|base.B2i32(uint32((e&223-65)&am) < 26)|(base.B2i32(e == 95)|base.B2i32(uint32(e-45) < 2))|base.B2i32(e == 126) != 0 {
		l = B
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if an&1 != 0 {
		goto ai
	}
	if an&4 == 0 {
		goto F
	}
	if base.I32_extend8_s(e) < 33 {
		l = B
		goto f
	}
	switch e - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		l = B
		goto f
	default:
	}
F:
	l = 0
f:
	if l != 0 {
		goto k
	}
	D = ah - 33
	if 31 < uint32(D) {
		goto C
	}
	if int32(1)<<(uint(D)%32)&-1778380823 != 0 {
		goto k
	}
	if D != 4 {
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if uint32((ao-48)&255) < 10 {
		goto G
	}
	switch ao - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
	}
C:
	if l0 != 0 {
		goto aj
	}
ak:
	f = d
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 63 {
		goto al
	}
	aR = f
	O = aP
am:
	if O&255 == 35 {
		goto an
	}
	aS = O
ao:
	if aS&255 != 0 {
		goto ap
	}
	i = 0
	goto b
S:
	ad = A - 43
	if base.B2i32(3 < uint32(ad))|base.B2i32(ad == 1) != 0 {
		goto ae
	}
	goto T
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	af = Fn5021(m, l1, u+1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af == 0 {
		i = t
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ag = bB
	goto ag
aq:
	by = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ar
d:
	if p < 0 {
		i = t
		goto b
	}
	goto h
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if bC == 47 {
		goto as
	}
	m.StepsLeft = b - 1
	ak = Fn5157(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = bJ
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 4
	m.StepsLeft = b - 1
	ai = Fn5155(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ai != 0 {
		p = ai
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bE != 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bF != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
H:
	m.StepsLeft = b - 1
	aj = Fn5156(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = bH
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aq = c + 12
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	bK = Fn5158(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto l
	}
	F = E - 33
	if 31 < uint32(F) {
		goto m
	}
	if int32(1)<<(uint(F)%32)&-1778380823 != 0 {
		goto l
	}
	if F != 4 {
		goto m
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((ar-48)&255) < 10 {
		goto I
	}
	switch ar - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto I
	default:
	}
m:
	az = 1
at:
	if az != 0 {
		goto au
	}
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bM == 47 {
		goto aw
	}
	if l0 == 0 {
		f = k
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL != 0 {
		goto ax
	}
ay:
	if k != d {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = k
	goto g
ai:
	switch e - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		l = B
		goto f
	default:
		goto F
	}
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if uint32((ap-48)&255) < 10 {
		goto k
	}
	switch ap - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		goto C
	}
l:
	at = 0
	if E == at {
		goto m
	}
	au = v
	av = E
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 37 {
		goto aB
	}
	aw = 1
aC:
	n = au + aw
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	bL = Fn5158(m, l0, n)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto n
	}
	H = G - 33
	if 31 < uint32(H) {
		goto o
	}
	if int32(1)<<(uint(H)%32)&-1778380823 != 0 {
		goto n
	}
	if H != 4 {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((ax-48)&255) < 10 {
		goto J
	}
	switch ax - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto J
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	az = 0
	goto at
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if uint32((as-48)&255) < 10 {
		goto l
	}
	switch as - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
		goto m
	}
aB:
	aw = 3
	goto aC
n:
	if at != G {
		au = n
		av = G
		goto aA
	}
	goto o
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if uint32((ay-48)&255) < 10 {
		goto n
	}
	switch ay - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
		goto o
	}
au:
	p = 1
	goto d
aw:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + aA
	aB = c + 12
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	bN = Fn5158(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto p
	}
	J = I - 33
	if 31 < uint32(J) {
		goto q
	}
	if int32(1)<<(uint(J)%32)&-1778380823 != 0 {
		goto p
	}
	if J != 4 {
		goto q
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if uint32((aC-48)&255) < 10 {
		goto K
	}
	switch aC - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto K
	default:
	}
q:
	aK = 0
aD:
	if aK == 0 {
		goto av
	}
	p = aA
	goto d
p:
	aE = 0
	if I == aE {
		goto q
	}
	aF = w
	aG = I
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 37 {
		goto aF
	}
	aH = 1
aG:
	o = aF + aH
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	bO = Fn5158(m, l0, o)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto r
	}
	L = K - 33
	if 31 < uint32(L) {
		goto s
	}
	if int32(1)<<(uint(L)%32)&-1778380823 != 0 {
		goto r
	}
	if L != 4 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32((aI-48)&255) < 10 {
		goto L
	}
	switch aI - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto L
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(aB))) = o
	aK = 0
	goto aD
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32((aD-48)&255) < 10 {
		goto p
	}
	switch aD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		goto q
	}
aF:
	aH = 3
	goto aG
r:
	if aE != K {
		aF = o
		aG = K
		goto aE
	}
	goto s
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if uint32((aJ-48)&255) < 10 {
		goto r
	}
	switch aJ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		goto s
	}
ax:
	bP = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, aL)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ay
az:
	aM = 2
	aN = k - l1 - u - aM
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bR&aM != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	bU = Fn5160(m, d, aN)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = bU
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	if N != 0 {
		f = k
		goto g
	}
	p = -1
	goto d
aH:
	m.StepsLeft = b - 1
	bS = Fn5021(m, d, aN)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	N = bS
	goto aI
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aO != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto ak
aJ:
	bW = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto aK
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	m.StepsLeft = b - 1
	bY = Fn5161(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		i = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	O = b0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR + 1
	m.StepsLeft = b - 1
	b1 = Fn5162(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		i = t
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	aS = b4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5154(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto h
U:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b7 == 47 {
		goto aL
	}
	m.StepsLeft = b - 1
	aX = Fn5157(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aX == 0 {
		goto j
	}
	h = aX
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 2
	aU = c + 8
	m.StepsLeft = b - 1
	aV = Fn5155(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aV != 0 {
		h = aV
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn5156(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aW == 0 {
		goto j
	}
	h = aW
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	a3 = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	cb = Fn5158(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto t
	}
	R = Q - 33
	if 31 < uint32(R) {
		goto u
	}
	if int32(1)<<(uint(R)%32)&-1778380823 != 0 {
		goto t
	}
	if R != 4 {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((a4-48)&255) < 10 {
		goto M
	}
	switch a4 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto M
	default:
	}
u:
	bc = 1
aM:
	if bc != 0 {
		goto ad
	}
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd == 47 {
		goto aO
	}
	if l0 == 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo != 0 {
		goto aP
	}
aQ:
	if l1 != y {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	goto j
V:
	switch g - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		q = C
		goto e
	default:
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((a2-48)&255) < 10 {
		goto i
	}
	switch a2 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		goto B
	}
t:
	a6 = 58
	if Q == a6 {
		goto u
	}
	a7 = x
	a8 = Q
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 37 {
		goto aT
	}
	a9 = 1
aU:
	r = a7 + a9
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	cc = Fn5158(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto v
	}
	T = S - 33
	if 31 < uint32(T) {
		goto w
	}
	if int32(1)<<(uint(T)%32)&-1778380823 != 0 {
		goto v
	}
	if T != 4 {
		goto w
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((ba-48)&255) < 10 {
		goto O
	}
	switch ba - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto O
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	bc = 0
	goto aM
M:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if uint32((a5-48)&255) < 10 {
		goto t
	}
	switch a5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		goto u
	}
aT:
	a9 = 3
	goto aU
v:
	if a6 != S {
		a7 = r
		a8 = S
		goto aS
	}
	goto w
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32((bb-48)&255) < 10 {
		goto v
	}
	switch bb - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto w
	}
aO:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + bd
	be = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	ce = Fn5158(m, l0, z)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto x
	}
	V = U - 33
	if 31 < uint32(V) {
		goto y
	}
	if int32(1)<<(uint(V)%32)&-1778380823 != 0 {
		goto x
	}
	if V != 4 {
		goto y
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if uint32((bf-48)&255) < 10 {
		goto P
	}
	switch bf - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto P
	default:
	}
y:
	bn = 0
aV:
	if bn == 0 {
		goto aN
	}
	h = bd
	goto c
x:
	bh = 0
	if U == bh {
		goto y
	}
	bi = z
	bj = U
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 37 {
		goto aX
	}
	bk = 1
aY:
	s = bi + bk
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	m.StepsLeft = b - 1
	cf = Fn5158(m, l0, s)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto z
	}
	X = W - 33
	if 31 < uint32(X) {
		goto A
	}
	if int32(1)<<(uint(X)%32)&-1778380823 != 0 {
		goto z
	}
	if X != 4 {
		goto A
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32((bl-48)&255) < 10 {
		goto Q
	}
	switch bl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto Q
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(be))) = s
	bn = 0
	goto aV
P:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if uint32((bg-48)&255) < 10 {
		goto x
	}
	switch bg - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto x
	default:
		goto y
	}
aX:
	bk = 3
	goto aY
z:
	if bh != W {
		bi = s
		bj = W
		goto aW
	}
	goto A
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if uint32((bm-48)&255) < 10 {
		goto z
	}
	switch bm - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto z
	default:
		goto A
	}
aP:
	cg = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aQ
aR:
	bp = y - l1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ci&2 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	cl = Fn5160(m, l1, bp)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Y = cl
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	if Y != 0 {
		goto N
	}
	h = -1
	goto c
aZ:
	m.StepsLeft = b - 1
	cj = Fn5021(m, l1, bp)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Y = cj
	goto a0
W:
	cn = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + 1
	m.StepsLeft = b - 1
	cp = Fn5161(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
		bt = bs
		aa = cr
		goto Z
	}
	h = -1
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt + 1
	m.StepsLeft = b - 1
	cs = Fn5162(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
		bu = cv
		goto ab
	}
	h = -1
	goto c
ac:
	i = 0
	goto b
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, y, bJ, ay, l, o, az, bK, aA, bL, aB, aa, aC, aD, aE int32
	var bM, aF, g, bN, aG, bO, z, ab, O, A, h, bP, bQ, B, p, aH int32
	var ac, bR, C, aI, bS, bT, bU, bV, bW, bX, D, ad, aJ, aK, q, E int32
	var aL, aM, P, bY, aN, aO, bZ, aP, b0, F, ae, aQ, aR, aS, G, af int32
	var aT, aU, r, H, aV, aW, Q, b1, aX, aY, b2, aZ, b3, I, ag, a0 int32
	var a1, a2, J, ah, ai, R, a3, j, n, aj, S, b4, a4, a5, b5, a6 int32
	var b6, a7, a8, ak, a9, ba, b7, s, bb, bc, t, al, d, b8, bd, b9 int32
	var ca, cb, be, bf, cc, cd, ce, bg, cf, cg, ch, bh, e, ci, cj, u int32
	var ck, cl, cm, cn, bi, T, bj, K, co, bk, U, L, v, cp, cq, N int32
	var bl, cr, bm, cs, ct, cu, bn, bo, cv, cw, cx, bp, cy, cz, cA, bq int32
	var c, cB, cC, cD, br, V, bs, i, am, bt, bu, w, cE, cF, bv, cG int32
	var cH, bw, bx, by, bz, cI, bA, an, ao, cJ, W, x, ap, aq, ar, bB int32
	var bC, bD, as, X, bE, cK, cL, at, cM, cN, cO, Y, au, Z, bF, bG int32
	var cP, bH, av, aw, ax, cQ, f int32
	k = 0
	bI = m.G0
	y = bI - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ == 1 {
		f = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if ay == 0 {
		i = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if l&256 != 0 {
		goto B
	}
	if l&64 != 0 {
		K = k
		goto m
	}
	i = k
h:
	am = l2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(am)+68))
	if bt == 0 {
		goto D
	}
	bu = 1
	w = bt
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if cE == 1007 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bw != 0 {
		w = bw
		goto q
	}
	if bu&1 == 0 {
		goto r
	}
D:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if ao == an {
		W = an
		x = i
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cJ != 1 {
		am = ao
		goto C
	}
	W = an
	x = i
n:
	ap = 0
	aq = W
	ar = l2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+96))
	if bB == 0 {
		av = ap
		aw = aq
		goto s
	}
	bC = aq
	bD = 0
	as = ap
	X = bB
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cK == 1006 {
		goto H
	}
	Y = bC
	au = bD
	Z = as
I:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if bF != 0 {
		bC = Y
		bD = au
		as = Z
		X = bF
		goto G
	}
	bG = 0
	if base.B2i32(au == bG)|base.B2i32(Y == 1) == bG {
		goto J
	}
	av = Z
	aw = Y
s:
	ax = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if ax != 0 {
		goto K
	}
t:
	f = x
b:
	m.G0 = y + 16
	m.StepsLeft = b
	return f
m:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if co&64 == 0 {
		i = K
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if bk == 0 {
		i = K
		goto h
	}
	U = bk
	L = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2 < uint32(cp-1009) {
		V = L
		goto u
	}
	cq = m.G0
	N = cq - 16
	m.G0 = N
	bl = -1
	if v == 0 {
		c = bl
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	switch cr - 1009 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		c = bl
	}
d:
	m.G0 = N + 16
	if c < 0 {
		goto P
	}
	if c == 0 {
		V = L
		goto u
	}
	if l7 == 0 {
		f = c
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	Fn5964(m, l0, c, l1, l4, l6, l2, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if L != 0 {
		goto Q
	}
	br = c
R:
	V = br
u:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs != 0 {
		U = bs
		L = V
		goto L
	}
	i = V
	goto h
f:
	if l5 != 0 {
		goto S
	}
	z = l3
	ab = ay
T:
	if ab == 0 {
		K = k
		goto m
	}
	O = ab
	A = k
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bP - 1006 {
	case 0, 1, 2:
		T = A
		goto v
	case 3, 4, 5:
		goto V
	default:
	}
	m.StepsLeft = b - 1
	ci = Fn6008(m, h, g, z, l4, l5, g)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	u = ci
W:
	if u < 0 {
		goto X
	}
	if u == 0 {
		T = A
		goto v
	}
	if l7 == 0 {
		f = u
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn5964(m, l0, u, l1, l4, cl, l2, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A != 0 {
		goto Y
	}
	bi = u
Z:
	T = bi
v:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if bj != 0 {
		O = bj
		A = T
		goto U
	}
	K = T
	goto m
w:
	if l&128 != 0 {
		goto aa
	}
	if l&16777216 != 0 {
		goto ab
	}
	if l&33554432 != 0 {
		goto ac
	}
	aF = 3
ad:
	g = aF
	goto f
B:
	o = l2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if az == 46 {
		goto af
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if bK&64 != 0 {
		aB = o
		aa = az
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if aA != 0 {
		o = aA
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, 88))
	aB = 0
	aa = bL
ag:
	if aa == 1 {
		goto ah
	}
	aC = aB
	aD = aa
ai:
	aE = 3
	if l&64|base.B2i32(aD != 46) != 0 {
		g = aE
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bM != 1 {
		g = aE
		goto f
	}
	goto w
ah:
	if l&64 == 0 {
		goto w
	}
	g = 3
	goto f
af:
	aC = o
	aD = 46
	goto ai
aa:
	g = 0
	goto f
ab:
	g = 1
	goto f
ac:
	aF = 2
	goto ad
S:
	if l5 == 0 {
		goto aj
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	aG = bN
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	z = aG
	ab = bO
	goto T
aj:
	aG = 0
	goto ak
V:
	bQ = m.G0
	B = bQ - 16
	m.G0 = B
	p = -1
	aH = 0
	ac = y + 12
	if base.B2i32(h == aH)|base.B2i32(ac == aH) != 0 {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 < uint32(bR-1009) {
		e = p
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if C == 0 {
		e = p
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(aI != 33)&base.B2i32(aI != 3) != 0 {
		e = p
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bS != 1 {
		e = p
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT+bU)+2)))
	if bV != 48 {
		e = p
		goto c
	}
	if l5 == 0 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch bW - 43 {
	case 0, 1:
		goto am
	default:
	}
al:
	D = 0
	if 29 < uint32(z) {
		d = D
		goto e
	}
	ad = int32(1) << (uint(z) % 32)
	if ad&567738368 == 0 {
		goto an
	}
	if l4 == 0 {
		d = D
		goto e
	}
x:
	ai = 0
	if l4 == ai {
		goto ao
	}
	R = l4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch a3 {
	case 0:
		t = ai
		goto g
	default:
	case 9, 10, 13, 32:
		goto aq
	}
	j = R
	n = a3
	aj = ai
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(n) < 0 {
		goto as
	}
	a7 = n - 9
	a8 = 0
	if base.B2i32(23 < uint32(a7))|base.B2i32(int32(1)<<(uint(a7)%32)&8388627 == a8) == a8 {
		goto at
	}
	s = j + 1
i:
	bb = aj + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bc != 0 {
		j = s
		n = bc
		aj = bb
		goto ar
	}
	t = bb
g:
	al = t
y:
	d = al
e:
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	switch b8 - 1009 {
	case 0:
		goto au
	default:
	case 2:
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bg != 0 {
		goto aw
	}
	bh = 0
ax:
	if uint32(d) <= uint32(bh) {
		goto j
	}
	e = 1832
c:
	m.G0 = B + 16
	u = e
	goto W
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	d = bX
	goto e
an:
	if ad&6 == 0 {
		goto ay
	}
	if g == 0 {
		goto az
	}
	if l4 == 0 {
		d = D
		goto e
	}
	if g == 3 {
		goto x
	}
	aT = 0
	if l4 == aT {
		goto aA
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aU == 0 {
		goto aB
	}
	r = l4
	H = aU
	aV = aT
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = r + 1
	if 0 <= base.I32_extend8_s(H) {
		I = aW
		goto o
	}
	Q = -1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if -65 < b1 {
		J = Q
		goto k
	}
	aX = r + 2
	aY = 224
	if H&aY != aY {
		I = aX
		goto o
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if -65 < b2 {
		J = Q
		goto k
	}
	aZ = 240
	if H&aZ == aZ {
		goto aD
	}
	I = r + 3
o:
	ag = aV + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a0 != 0 {
		r = I
		H = a0
		aV = ag
		goto aC
	}
	a1 = 0
	if a1 < ag {
		goto aE
	}
	a2 = a1
aF:
	J = a2
k:
	ah = J
z:
	d = ah
	goto e
ay:
	if ad&270532608 == 0 {
		d = D
		goto e
	}
	e = D
	goto c
az:
	if z != 1 {
		goto x
	}
	aJ = 0
	if l4 == aJ {
		goto aG
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aK == 0 {
		goto aH
	}
	q = l4
	E = aK
	aL = aJ
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = q + 1
	if 0 <= base.I32_extend8_s(E) {
		F = aM
		goto p
	}
	P = -1
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if -65 < bY {
		G = P
		goto l
	}
	aN = q + 2
	aO = 224
	if E&aO != aO {
		F = aN
		goto p
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if -65 < bZ {
		G = P
		goto l
	}
	aP = 240
	if E&aP == aP {
		goto aJ
	}
	F = q + 3
p:
	ae = aL + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		q = F
		E = aQ
		aL = ae
		goto aI
	}
	aR = 0
	if aR < ae {
		goto aK
	}
	aS = aR
aL:
	G = aS
l:
	af = G
A:
	d = af
	goto e
aG:
	af = -1
	goto A
aH:
	af = 0
	goto A
aJ:
	if E&248 != 240 {
		G = P
		goto l
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(q)+3)))
	if -65 < b0 {
		G = P
		goto l
	}
	F = q + 4
	goto p
aK:
	aS = ae
	goto aL
aA:
	ah = -1
	goto z
aB:
	ah = 0
	goto z
aD:
	if H&248 != 240 {
		J = Q
		goto k
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	if -65 < b3 {
		J = Q
		goto k
	}
	I = r + 4
	goto o
aE:
	a2 = ag
	goto aF
ao:
	al = -1
	goto y
aq:
	R = R + 1
	goto ap
aM:
	al = aj
	goto y
as:
	S = -1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if -65 < b4 {
		t = S
		goto g
	}
	a4 = j + 2
	a5 = 224
	if n&a5 != a5 {
		goto aN
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < b5 {
		t = S
		goto g
	}
	a6 = 240
	if n&a6 == a6 {
		goto aO
	}
	s = j + 3
	goto i
aN:
	s = a4
	goto i
aO:
	if n&248 != 240 {
		t = S
		goto g
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if -65 < b6 {
		t = S
		goto g
	}
	s = j + 4
	goto i
at:
	ak = j
	a9 = n
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch a9 {
	case 0:
		goto aM
	default:
		s = ak
		goto i
	case 9, 10, 13, 32:
	}
	ba = ak + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ak = ba
	a9 = b7
	goto aP
j:
	e = 0
	goto c
av:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bf == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	m.StepsLeft = b - 1
	cd = Fn10579(m, cc+1, B+8, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if uint32(cd) <= uint32(d) {
		goto j
	}
	e = 1831
	goto c
au:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bd != 0 {
		goto aQ
	}
	be = 0
aR:
	if be == d {
		goto j
	}
	e = 1830
	goto c
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	ca = Fn10579(m, b9+1, B+4, 10)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb == 0 {
		be = ca
		goto aR
	}
a:
	m.StepsLeft = b
	return 0
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = b - 1
	cg = Fn10579(m, cf+1, B+12, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bh = cg
	goto ax
X:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434488, 8423743)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	f = -1
	goto b
Y:
	bi = A
	goto Z
N:
	bp = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bp != 0 {
		goto aS
	}
	bq = 0
aT:
	if uint32(l6) <= uint32(bq) {
		c = 0
		goto d
	}
	c = 1832
	goto d
O:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bo == 0 {
		goto aU
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	cw = Fn10579(m, cv+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if uint32(cw) <= uint32(l6) {
		c = 0
		goto d
	}
	c = 1831
	goto d
M:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bm != 0 {
		goto aV
	}
	bn = 0
aW:
	if bn == l6 {
		c = 0
		goto d
	}
	c = 1830
	goto d
aV:
	cs = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	m.StepsLeft = b - 1
	ct = Fn10579(m, cs+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bn = ct
	goto aW
aU:
	c = 0
	goto d
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	m.StepsLeft = b - 1
	cz = Fn10579(m, cy+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bq = cz
	goto aT
P:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434488, 8423706)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = -1
	goto b
Q:
	br = L
	goto R
aX:
	if l7 == 0 {
		goto aY
	}
	by = 1840
	bz = 0
	m.StepsLeft = b - 1
	Fn5964(m, l0, by, l1, l4, bz, l2, bz)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if i != 0 {
		goto aZ
	}
	bA = 1840
a0:
	W = by
	x = bA
	goto n
r:
	goto aX
a1:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bx != 0 {
		bu = 0
		w = bx
		goto q
	}
	goto r
E:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+32))
	m.StepsLeft = b - 1
	bv = Fn5952(m, cF, l5)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bv == 1 {
		W = 1
		x = i
		goto n
	}
	if 0 <= bv {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434488, 8423666)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	f = -1
	goto b
aY:
	f = 1840
	goto b
aZ:
	bA = i
	goto a0
H:
	cL = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	m.StepsLeft = b - 1
	at = Fn5067(m, cL, l4)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if at == 1 {
		av = as
		aw = 1
		goto s
	}
	if !(at < 0) {
		cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
		Y = at
		au = 1
		Z = cO
		goto I
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8434488, 8423631)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f = -1
	goto b
J:
	if l7 == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn5964(m, l0, 1839, l1, l4, 0, l2, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if x != 0 {
		goto a3
	}
	bH = 1839
a4:
	f = bH
	goto b
a2:
	f = 1839
	goto b
a3:
	bH = x
	goto a4
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cQ != 1 {
		ap = av
		aq = aw
		ar = ax
		goto F
	}
	goto t
	goto t
}
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, c, ax, R, ay, S, az, k, aA, aB, T, aC, U, aD, e, aE int32
	var V, aF, f, aG, g, d, h, W, aH, i, aI, aJ, X, aK, aL, x int32
	var aM, y, Y, aN, aO, aP, z, Z, aa, aQ, aR, ab, aS, aT, aU, aV int32
	var A, aW, ac, aX, B, aY, C, aZ, ad, r, D, s, a0, E, ae, o int32
	var af, j, ag, l, t, ah, a1, a2, a3, a4, a5, a6, a7, u, a8, a9 int32
	var ba, bb, bc, ai, aj, F, bd, be, ak, bf, bg, bh, n, v, al, am int32
	var G, H, bi, p, I, bj, bk, bl, an, bm, J, bn, bo, ao, bp, K int32
	var bq, br, ap, bs, L, bt, bu, aq, bv, N, bw, bx, ar, by, O, bz int32
	var bA, as, bB, P, bC, bD, at, bE, Q, bF, bG, au, bH, w, bI, av int32
	var bJ, q, bK, bL, bM, bN int32
	_, _, _ = aJ, aQ, aS
	aw = m.G0
	c = aw - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = 0
	if l2 != 0 {
		goto i
	}
	R = -1
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ay != 2 {
		k = R
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if S == 0 {
		k = R
		goto e
	}
	az = *(*int32)(unsafe.Add(b, uint32(S)))
	k = az
e:
	m.StepsLeft = a - 1
	Fn5832(m, c+92, l0, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l1 == 1840 {
		goto j
	}
	e = *(*int32)(unsafe.Add(b, uint32(l6)))
	aE = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	V = Fn5036(m, aE, 8614381)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = V
	m.StepsLeft = a - 1
	f = Fn5036(m, V, 8707780)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = f
	switch e - 1000 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		g = 8484131
		d = e
		h = f
		goto c
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	default:
	}
	g = 8466954
	d = e
	h = f
c:
	m.StepsLeft = a - 1
	W = Fn5036(m, h, g)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = W
	m.StepsLeft = a - 1
	i = Fn5036(m, W, 8722203)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = i
	if uint32(d-1009) <= 2 {
		goto v
	}
	switch d - 1000 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
	if k == 2 {
		goto E
	}
	m.StepsLeft = a - 1
	av = Fn5036(m, i, 8755641)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = av
	q = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, q, av, q, q, q, q)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
b:
	bL = *(*int32)(unsafe.Add(b, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[bM].(func(*base.Module, int32))(m, bL)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return
i:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	k = ax
	goto e
a:
	m.StepsLeft = a
	return
j:
	aB = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	T = Fn5036(m, aB, 8614381)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = T
	m.StepsLeft = a - 1
	U = Fn5036(m, T, 8707780)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = U
	g = 8491209
	d = 1007
	h = U
	goto c
p:
	g = 8434166
	d = e
	h = f
	goto c
o:
	g = 8434181
	d = e
	h = f
	goto c
u:
	g = 8518780
	d = e
	h = f
	goto c
t:
	g = 8518742
	d = e
	h = f
	goto c
s:
	g = 8518735
	d = e
	h = f
	goto c
q:
	g = 8491209
	d = e
	h = f
	goto c
r:
	g = 8569360
	d = e
	h = f
	goto c
k:
	g = 8534456
	d = e
	h = f
	goto c
l:
	g = 8534430
	d = e
	h = f
	goto c
m:
	g = 8534443
	d = e
	h = f
	goto c
n:
	g = 8534417
	d = e
	h = f
	goto c
v:
	aJ = base.B2i32(k == 2)
	if k == 2 {
		goto F
	}
	X = 8723276
G:
	m.StepsLeft = a - 1
	aK = Fn5036(m, i, X)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = aK
	x = 0
	aM = m.G0
	y = aM - 16
	m.G0 = y
	if l6 == x {
		z = x
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l6)+32))
	if Y == 0 {
		z = x
		goto f
	}
	aN = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	m.StepsLeft = a - 1
	aO = Fn10579(m, aN+1, y+12, 10)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = aO
f:
	Z = 16
	m.G0 = y + Z
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = z
	aa = c - -64
	m.StepsLeft = a - 1
	aQ = Fn10564(m, aa, 24, 8401927, c+Z)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l4
	ab = c + 32
	m.StepsLeft = a - 1
	aS = Fn10564(m, ab, 24, 8401927, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)+92))
	aV = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[68])))
	m.StepsLeft = a - 1
	A = Fn5036(m, aU, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = A
	if k == 2 {
		goto H
	}
	B = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, B, A, c+32, c - -64, B, B)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
F:
	X = 8723309
	goto G
H:
	ac = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, ac, A, l3, ab, aa, ac)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = a - 1
	at = Fn5036(m, i, 8756237)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = at
	Q = 0
	bF = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, Q, at, l3, bF, Q, Q)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = a - 1
	as = Fn5036(m, i, 8756305)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = as
	P = 0
	bC = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, P, as, l3, bC, P, P)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = a - 1
	ar = Fn5036(m, i, 8756420)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ar
	O = 0
	bz = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, O, ar, l3, bz, O, O)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = a - 1
	aq = Fn5036(m, i, 8756460)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = aq
	N = 0
	bw = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, N, aq, l3, bw, N, N)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	ap = Fn5036(m, i, 8756108)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ap
	L = 0
	bt = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, L, ap, l3, bt, L, L)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = a - 1
	ao = Fn5036(m, i, 8756174)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ao
	K = 0
	bq = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, K, ao, l3, bq, K, K)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = a - 1
	an = Fn5036(m, i, 8756367)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = an
	J = 0
	bn = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, J, an, l3, bn, J, J)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = a - 1
	C = Fn5036(m, i, 8754320)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = C
	ad = 0
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = ad
	r = l5
	D = ad
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+64))
	a0 = *(*int32)(unsafe.Add(b, uint32(s)))
	if a0 == 1 {
		goto J
	}
	o = *(*int32)(unsafe.Add(b, uint32(s)+48))
	if o&64 != 0 {
		goto K
	}
	if o&128 != 0 {
		goto L
	}
	if o&256 == 0 {
		goto M
	}
	if o&16777216 != 0 {
		goto N
	}
	if o&33554432 != 0 {
		goto O
	}
	af = 3
P:
	j = af
d:
	ag = *(*int32)(unsafe.Add(b, uint32(r)+68))
	if ag == 0 {
		goto Q
	}
	l = D
	t = ag
	ah = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(t)))
	if a1 != 1007 {
		n = l
		v = ah
		goto g
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(t)+32))
	m.StepsLeft = a - 1
	a3 = Fn5965(m, a2, j, c - -64, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto S
	}
	if l == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	bb = Fn5036(m, l, 8707929)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = bb
U:
	aj = 1
	F = *(*int32)(unsafe.Add(b, uint32(c)+64))
	m.StepsLeft = a - 1
	bd = Fn5036(m, ai, F)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn5036(m, bd, 8707931)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if F == 0 {
		n = ak
		v = aj
		goto g
	}
	bg = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	n = ak
	v = aj
g:
	al = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if al != 0 {
		l = n
		t = al
		ah = v
		goto R
	}
	if v != 0 {
		p = n
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(r)+64))
	if am == 0 {
		p = n
		goto h
	}
	G = am
	H = n
V:
	bi = *(*int32)(unsafe.Add(b, uint32(G)))
	if bi != 1 {
		r = G
		D = H
		goto I
	}
	p = H
h:
	I = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, I, C, l3, p, I, I)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
J:
	E = 1
	ae = *(*int32)(unsafe.Add(b, uint32(s)+88))
	switch ae - E {
	case 0:
		j = E
		goto d
	case 1:
		goto W
	default:
	}
	if ae == 46 {
		j = E
		goto d
	}
	j = 3
	goto d
W:
	j = 2
	goto d
K:
	j = 3
	goto d
L:
	j = 0
	goto d
M:
	j = -1
	goto d
N:
	j = 1
	goto d
O:
	af = 2
	goto P
Q:
	G = s
	H = D
	goto V
S:
	m.StepsLeft = a - 1
	Fn5820(m, l0, 8423825, 8490546)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l != 0 {
		goto X
	}
Y:
	u = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, u, C, l3, u, u, u)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
X:
	a6 = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto Y
T:
	m.StepsLeft = a - 1
	a9 = Fn5022(m, 8707931)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ai = a9
	goto U
E:
	m.StepsLeft = a - 1
	au = Fn5036(m, i, 8755672)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = au
	w = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, w, au, l3, w, w, w)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6003(m *base.Module, l0 int32, l1 float64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, w, aO, aP, f, aQ, aR, e, aS, aT, aU, c, aV, aW, aX, b int32
	var aY, J, K, aZ, a0, a1, x, L, N, a2, O, k, a3, P, a4, y int32
	var a5, z, l, a6, a7, Q, a8, a9, ba, R, S, bb, T, U, V, bc int32
	var n, bd, W, be, X, Y, Z, aa, ab, q, bf, j, g, o, h, ac int32
	var ad, r, bg, ae, af, bh, ag, ah, ai, A, aj, bi, bj, ak, bk, al int32
	var am, an, ao, B, ap, C, bl, aq, D, E, ar, as, at, au, av, aw int32
	var F, ax, ay, az, bm, aA, bn, G int32
	var s, bo, bp, bq, br, t, u, v, bs, bt, bu, bv int64
	var bw, aB, aC, aD, bx, by, p, H, I, aE, aF, aG, aH, aI, aJ, aK float64
	var aL, aM, aN float64
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(11 < uint32(w))|base.B2i32(int32(1)<<(uint(w)%32)&3088 == i) == i {
		goto j
	}
k:
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = d - 1
	f = m.T0[aP].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if f == 0 {
		G = i
		goto d
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	m.StepsLeft = d
	return f
d:
	m.StepsLeft = d
	return G
l:
	aR = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = d - 1
	e = m.T0[aR].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if e == 0 {
		G = i
		goto d
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(float64(0), l1)
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = d - 1
	c = m.T0[aU].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	aA = i
n:
	m.StepsLeft = d - 1
	Fn5987(m, e)
	a = m.M
	d = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = aA
	goto d
j:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if aO&8190 != 0 {
		goto l
	}
	goto k
a:
	m.StepsLeft = d
	return 0
m:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = d - 1
	b = m.T0[aX].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K&15 == J {
		goto p
	}
q:
	bw = *(*float64)(unsafe.Add(a, uint32(e)+16))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(bw, base.F64_convert_i32_s(base.I32_extend16_s(aZ<<3)>>4*60))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a1 = a0 & 57345
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a1)
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x&496 == 0 {
		goto r
	}
	N = x
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = 15
	aB = base.F64_convert_i32_s(a2 + N&O - 1)
	aC = float64(12)
	aD = base.F64_floor(base.F64_div(aB, aC))
	k = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aB, base.F64_mul(aD, aC)), float64(1))) & O
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = k | a3&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = a4 + base.I32_trunc_sat_f64_s(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y == 0 {
		goto t
	}
	l = y
u:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	Q = a6&-8191 | a7&8190
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(Q)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a9 = Q&65534 | a8&1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(a9)
	bx = *(*float64)(unsafe.Add(a, uint32(b)+16))
	by = *(*float64)(unsafe.Add(a, uint32(e)+16))
	p = base.F64_add(bx, by)
	H = float64(60)
	if base.F64_ne(p, float64(0)) != 0 {
		goto v
	}
	I = p
w:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = I
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = 14
	aE = base.F64_convert_i32_s(int32(uint32(ba)>>(uint(R)%32))&63 + base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(p)), H))))
	aF = float64(60)
	aG = base.F64_floor(base.F64_div(aE, aF))
	S = base.I32_trunc_sat_f64_u(base.F64_sub(aE, base.F64_mul(aG, aF)))<<(uint(R)%32)&1032192 | P&-1032193
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 9
	U = 31
	aH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aG) + int32(uint32(bb)>>(uint(T)%32))&U)
	aI = float64(24)
	aJ = base.F64_floor(base.F64_div(aH, aI))
	V = base.I32_trunc_sat_f64_u(base.F64_sub(aH, base.F64_mul(aJ, aI)))<<(uint(T)%32)&15872 | S&-15873
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(uint32(bc)>>4) & U
	if 11 < uint32(k-1) {
		goto b
	}
	bd = base.I32_rem_s(l, int32(100))
	if bd != 0 {
		goto x
	}
	W = 1
y:
	if W != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[69])))
	if uint32(n) <= uint32(Y) {
		goto b
	}
	q = Y
e:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = l
	g = bf + (q + base.I32_trunc_sat_f64_s(aJ))
	o = V
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = o & 15
	if g <= 0 {
		goto B
	}
	if 11 < uint32(h-1) {
		goto f
	}
	bj = base.I32_rem_s(j, int32(100))
	if bj != 0 {
		goto C
	}
	ak = 1
D:
	if ak != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[69])))
	if an < g {
		E = an
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g<<4&496 | o&-497
	ao = 11
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == ao {
		goto c
	}
	if o&1048064|base.F64_ne(I, float64(0)) != 0 {
		D = ao
		goto h
	}
	ap = 10
	if B == ap {
		goto c
	}
	C = 1
	bl = base.B2i32(h == C)
	if base.B2i32(bl == 0)&base.B2i32(g&31 != C) != 0 {
		D = ap
		goto h
	}
	if h == C {
		goto c
	}
	aq = 9
	if B == aq {
		goto c
	}
	D = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
c:
	ay = b
	az = c
F:
	m.StepsLeft = d - 1
	Fn5987(m, ay)
	a = m.M
	d = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aA = az
	goto n
o:
	ay = c
	az = i
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K | 1
	goto q
r:
	L = x | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = L
	goto s
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 <= 0 {
		goto G
	}
	z = -1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	l = z
	goto u
G:
	z = 1
	goto H
v:
	I = base.F64_sub(p, base.F64_mul(base.F64_floor(base.F64_div(p, H)), H))
	goto w
b:
	aa = 1
	if uint32(n) <= uint32(aa) {
		goto I
	}
	ab = n
J:
	q = ab
	goto e
K:
	Z = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[70])))
	if uint32(Z) < uint32(n) {
		q = Z
		goto e
	}
	goto b
x:
	W = l & 3
	goto y
z:
	be = base.I32_rem_s(l, int32(400))
	if be != 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[69])))
	if uint32(n) <= uint32(X) {
		goto b
	}
	q = X
	goto e
I:
	ab = aa
	goto J
i:
	at = as + h
	au = 1
	aM = base.F64_convert_i32_s(at - au)
	aN = base.F64_floor(base.F64_div(aM, float64(12)))
	av = base.I32_trunc_sat_f64_s(aN) + j
	if at <= 0 {
		goto L
	}
	aw = au
M:
	if av != 0 {
		goto N
	}
	F = aw
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ax = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aM, base.F64_mul(aN, float64(12))), float64(1)))&15 | o&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	j = F
	g = ar
	o = ax
	goto A
B:
	ac = 10466368
	aK = base.F64_convert_i32_s(h - 2)
	aL = base.F64_floor(base.F64_div(aK, float64(12)))
	ad = j + base.I32_trunc_sat_f64_s(aL)
	if ad != 0 {
		goto P
	}
	r = -1
Q:
	bg = base.I32_rem_s(r, int32(100))
	if bg != 0 {
		goto R
	}
	ae = ac
S:
	if r&3 != 0 {
		goto T
	}
	af = ae
U:
	bh = base.I32_rem_s(r, int32(400))
	if bh != 0 {
		goto V
	}
	ag = 10466320
W:
	ah = 1
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_sub(aK, base.F64_mul(aL, float64(12))), float64(1)))
	if ai <= ah {
		goto X
	}
	A = ai
Y:
	if 12 <= A {
		goto Z
	}
	aj = A
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(ag+aj<<2-4)))
	ar = g + bi
	as = -1
	goto i
P:
	r = ad
	goto Q
R:
	ae = 10466320
	goto S
T:
	af = ac
	goto U
V:
	ag = af
	goto W
X:
	A = ah
	goto Y
Z:
	aj = 12
	goto aa
g:
	ar = g - E
	as = 1
	goto i
C:
	ak = j & 3
	goto D
E:
	bk = base.I32_rem_s(j, int32(400))
	if bk == 0 {
		goto ab
	}
	am = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[70])))
	if g <= am {
		goto f
	}
	E = am
	goto g
ab:
	al = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[69])))
	if al < g {
		E = al
		goto g
	}
	goto f
L:
	aw = -1
	goto M
N:
	F = av
	goto O
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, az, j, n, e, aA, aB, aC, aD, aE, aF, U, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, aO, aP, aQ, aR, V, aS, aT, aU, aV, aW, aX int32
	var z, aY, aZ, a0, a1, W, a2, u, a3, a4, A, a5, a6, a7, B, X int32
	var a8, a9, C, q, k, D, Y, ba, bb, E, Z, aa, ab, O, bc, ac int32
	var bd, be, bf, v, ad, bg, bh, bi, F, ae, bj, r, G, H, af, o int32
	var ag, bk, ah, bl, bm, ai, bn, bo, bp, s, bq, aj, br, I, bs, bt int32
	var bu, bv, ak, bw, J, bx, by, bz, al, bA, am, bB, an, bC, ao, bD int32
	var K, l, h, i, ap, bE, c, bF, aq, ar, as, P, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, au, L, g, w, bQ, Q, R, S, x int32
	var bR, bS, bT, bU, T, N, av, p, aw, bV, ax, bW, bX, bY, bZ, b0 int32
	var t, ay, b1, f int32
	_, _, _ = aI, aU, bQ
	d = 0
	az = m.G0
	j = az - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aA - 80 {
	case 0:
		goto s
	default:
		f = d
	case 3:
		goto t
	}
b:
	m.G0 = j + 48
	m.StepsLeft = b
	return f
c:
	ak = 0
	bw = m.G0
	J = bw - 16
	m.G0 = J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	switch al - 34 {
	case 0:
		am = al
		goto h
	default:
	case 5:
		goto u
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 43, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	t = ak
d:
	m.G0 = J + 16
	if t != 0 {
		f = t
		goto b
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn6018(m, l0, 70, ay)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = ay
	goto b
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aN != 85 {
		f = d
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aO != 66 {
		f = d
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aP != 76 {
		f = d
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aQ != 73 {
		f = d
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aR != 67 {
		f = d
		goto b
	}
	V = 6
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e + V
	aS = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aS + V
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aT == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	aW = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto x
	}
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch W - 34 {
	case 0:
		u = W
		goto i
	default:
	case 5:
		goto z
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 43, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	aj = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if l2 != 0 {
		goto C
	}
	if aj == 0 {
		f = d
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	switch bv - 34 {
	case 0, 5:
		goto c
	default:
		f = d
		goto b
	}
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aB != 89 {
		f = d
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aC != 83 {
		f = d
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aD != 84 {
		f = d
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aE != 69 {
		f = d
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aF != 77 {
		f = d
		goto b
	}
	U = 6
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e + U
	aG = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aG + U
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aH == 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	aK = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8758556
	y = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, y, y, y, y, 8461360, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = b - 1
	aI = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	aU = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 8758650
	z = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, z, z, z, z, 8461360, j+32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto y
i:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	A = m.T0[a4].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if A != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = 0
	goto e
z:
	u = 39
	goto i
j:
	bo = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	s = 0
	goto e
k:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 44, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	s = ai
	goto e
f:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(r+G))) = uint8(af)
	if H == af {
		ai = r
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bk == 10 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bm + 1
H:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag + 1
	s = r
	goto e
I:
	if aZ&8 != 0 {
		goto J
	}
	C = 50000
K:
	q = A
	k = 100
	D = d
	Y = B
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= ba {
		goto M
	}
	E = D + 1
	if E < k {
		goto N
	}
	if 0 < k {
		goto O
	}
	O = 1
P:
	bc = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	ac = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, q, O)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ac != 0 {
		v = ac
		ad = O
		goto l
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	X = base.B2i32(u == B)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))))
	if a8 == 0 {
		goto Q
	}
	if u != B {
		goto I
	}
	r = A
	G = d
	H = X
	goto f
Q:
	r = A
	G = d
	H = X
	goto f
J:
	C = 10000000
	goto K
R:
	r = v
	G = E
	H = ae
	goto f
M:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(q+D))) = uint8(bb)
	ai = q
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(v+D))) = uint8(Y)
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ae = base.B2i32(u == F)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[72]))))
	if bj == 0 {
		r = v
		G = E
		H = ae
		goto f
	}
	if u != F {
		q = v
		k = ad
		D = E
		Y = F
		goto L
	}
	goto R
N:
	v = q
	ad = k
	goto l
S:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 110, 8645600)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto j
O:
	if uint32(C) <= uint32(k) {
		goto S
	}
	Z = 1
	aa = int32(uint32(k+Z) >> (uint(Z) % 32))
	if C-aa < k {
		goto T
	}
	ab = aa + k
U:
	O = ab
	goto P
T:
	ab = C
	goto U
G:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ah
	bl = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bl + ah
	goto H
A:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 71, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto B
C:
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8736741
	I = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, I, I, I, I, 8461360, j+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = 100
	bC = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	ao = m.T0[bC].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ao == 0 {
		goto V
	}
	if bx&8 != 0 {
		goto W
	}
	K = 50000
X:
	l = an
	h = ao
	i = ak
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ap = Fn6024(m, l0, J+12)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ap == 2097152 {
		goto Z
	}
	c = ap
aa:
	if c <= 255 {
		goto ab
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(4294959105 < uint32(c-65534)) != 0 {
		goto m
	}
	if uint32(c-1114112) < 4293918720 {
		goto ac
	}
m:
	if i+5 < l {
		goto ad
	}
	if 0 < l {
		goto ae
	}
	P = 1
af:
	bG = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	at = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, h, P)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if at != 0 {
		au = P
		L = at
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
V:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	t = 0
	goto d
u:
	am = 39
	goto h
o:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = h
	goto d
W:
	K = 10000000
	goto X
n:
	if uint32(c) <= 127 {
		goto ag
	}
	g = L + i
	w = 0
	if base.B2i32(g == w)|base.B2i32(c < w) != 0 {
		T = w
		goto p
	}
	if 128 <= uint32(c) {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	T = 1
p:
	N = T
g:
	av = N + i
ai:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bV == 10 {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bX + 1
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aw + bY
	l = au
	h = L
	i = av
	goto Y
al:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 110, 8512761)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	t = 0
	goto d
q:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 44, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	t = h
	goto d
ac:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(bL)
	if base.B2i32(uint32(c-57344) < 8190)|base.B2i32(uint32(c-65536) < 1048576) != 0 {
		goto o
	}
	goto q
am:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(bK)
	goto q
Z:
	c = 65533
	goto aa
ab:
	if (base.B2i32(int32(1)<<(uint(c)%32)&9728 == 0)|base.B2i32(13 < uint32(c)))&base.B2i32(c <= 31) != 0 {
		goto am
	}
	if c != am {
		goto m
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(bF)
	goto o
ad:
	au = l
	L = h
	goto n
ae:
	if uint32(K) <= uint32(l) {
		goto al
	}
	aq = 1
	ar = int32(uint32(l+aq) >> (uint(aq) % 32))
	if K-ar < l {
		goto an
	}
	as = ar + l
ao:
	P = as
	goto af
an:
	as = K
	goto ao
ag:
	*(*uint8)(unsafe.Add(a, uint32(L+i))) = uint8(c)
	av = i + 1
	goto ai
ah:
	bQ = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto ap
	}
	if uint32(c) < 65536 {
		goto aq
	}
	if 1114111 < uint32(c) {
		T = 0
		goto p
	}
	Q = 240
	R = 18
	S = 1
	x = 12
r:
	bR = Q | int32(uint32(c)>>(uint(R)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bR)
	bS = int32(uint32(c)>>(uint(x)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bS)
	if uint32(c) < 2048 {
		goto ar
	}
	bT = int32(uint32(c)>>(uint(x-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bT)
	if S == 0 {
		goto as
	}
	bU = int32(uint32(c)>>(uint(x-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bU)
	N = g + 4 - g
	goto g
ap:
	Q = 192
	R = 6
	S = w
	x = 0
	goto r
aq:
	Q = 224
	R = 12
	S = w
	x = 6
	goto r
ar:
	N = g + 2 - g
	goto g
as:
	N = g + 3 - g
	goto g
aj:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ax
	bW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bW + ax
	goto ak
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, av, f, i, aw, L, ax, N, c, ay, O, az, P, aA, Q, aB int32
	var R, aC, r, aD, S, aE, T, aF, s, t, aG, k, aH, U, aI, l int32
	var aJ, V, aK, aL, W, aM, aN, aO, X, z, n, u, A, Y, aP, Z int32
	var aQ, aa, aR, ab, aS, ac, B, ad, aT, ae, af, C, aU, g, j, aV int32
	var ag, aW, aX, aY, ah, d, aZ, a0, ai, a1, aj, a2, a3, ak, a4, al int32
	var a5, a6, am, a7, an, a8, D, a9, ba, v, bb, bc, bd, be, bf, bg int32
	var bh, e, bi, bj, ao, bk, bl, w, bm, o, bn, bo, bp, x, bq, br int32
	var bs, h, bt, E, bu, bv, bw, ap, bx, by, bz, aq, bA, bB, bC, bD int32
	var bE, ar, bF, bG, F, G, bH, bI, bJ, bK, bL, bM, y, as, bN, bO int32
	var at, bP, bQ, bR, bS, bT, bU, bV, p int32
	var H, I, J, K, au, bW int64
	_, _, _, _ = aW, a9, bf, bP
	q = 0
	av = m.G0
	f = av - 16
	m.G0 = f
	base.MemoryFill(m, l0, q, int32(168))
	if l0 == q {
		A = 3
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn2322(m, 12288)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i + 12288
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(L)
	m.StepsLeft = b - 1
	c = Fn2324(m, N, 60)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		t = 3
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	m.StepsLeft = b - 1
	P = Fn2342(m, O, 128, 72)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if P != 0 {
		s = P
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	m.StepsLeft = b - 1
	R = Fn2355(m, Q, 4096)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if R != 0 {
		s = R
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn2322(m, 1024)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if r == 0 {
		t = 2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r + 1024
	m.StepsLeft = b - 1
	S = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	m.StepsLeft = b - 1
	T = Fn2362(m, S, 16, 8)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if T != 0 {
		s = T
		goto c
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+50)) = H
	s = 0
c:
	t = s
h:
	if t != 0 {
		u = t
		goto d
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(aG)
	m.StepsLeft = b - 1
	k = Fn2322(m, 6656)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k + 6656
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 17592186044416
	m.StepsLeft = b - 1
	U = Fn2322(m, 4096)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = U
	if U == 0 {
		u = 2
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn2324(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l
	if l != 0 {
		goto o
	}
	z = 3
p:
	if z != 0 {
		u = z
		goto d
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 28
	u = n
d:
	A = u
f:
	if A != 0 {
		p = q
		goto b
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	m.StepsLeft = b - 1
	Y = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	m.StepsLeft = b - 1
	Z = Fn2342(m, Y, 128, 36)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Z != 0 {
		B = Z
		goto i
	}
	m.StepsLeft = b - 1
	aa = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	m.StepsLeft = b - 1
	ab = Fn2342(m, aa, 64, 40)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ab != 0 {
		B = ab
		goto i
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ac
	B = ac
i:
	if B != 0 {
		p = q
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ad != 0 {
		goto q
	}
	af = 4
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = af
	C = l2 + 16
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto s
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		v = 5
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		goto u
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 0 {
		goto w
	}
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	if v == 0 {
		goto j
	}
	if g == 0 {
		goto A
	}
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bf = Fn6997(m, be, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	y = 0
l:
	if y != 0 {
		p = y
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bN != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn6547(m, 12, 8463338, 1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	p = 0
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
g:
	A = 2
	goto f
o:
	m.StepsLeft = b - 1
	V = Fn2362(m, l, 64, 12)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if V != 0 {
		goto D
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(aL)
	m.StepsLeft = b - 1
	W = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	m.StepsLeft = b - 1
	aN = Fn2355(m, W, 4096)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	X = aN
E:
	z = X
	goto p
D:
	X = V
	goto E
q:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+24)))
	if uint32(aT) < 256 {
		goto F
	}
	ae = 12
G:
	af = ae
	goto r
F:
	ae = 4
	goto G
s:
	m.StepsLeft = b - 1
	j = Fn2324(m, 1, 28)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	if j != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 3
	m.StepsLeft = b - 1
	aW = Fn7047(m, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = 0
	goto l
H:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = J
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+25)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ag
	goto t
j:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch bh {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn2356(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 0 {
		goto K
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2343(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	au = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bm
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if o == w {
		goto m
	}
	if o != 0 {
		goto M
	}
N:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if bn != 1 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn2356(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
m:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = x
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bs
I:
	h = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+56)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = C + aU
	m.StepsLeft = b - 1
	bu = Fn7056(m, l0, 10782984, h, h, h)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		F = h
		goto n
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(bw)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ap = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ap == 0 {
		goto P
	}
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, ap, bA)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto Q
	}
R:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if bE != 0 {
		goto O
	}
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ar
	if ar != 0 {
		F = h
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	F = bG
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 3
	G = F
T:
	if G|ah == 0 {
		goto U
	}
V:
	if g == 0 {
		goto W
	}
X:
	y = G
	goto l
e:
	m.StepsLeft = b - 1
	a9 = Fn6997(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = D
	goto k
u:
	m.StepsLeft = b - 1
	ai = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	m.StepsLeft = b - 1
	aj = Fn2342(m, ai, 256, 52)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aj != 0 {
		D = aj
		goto e
	}
	goto v
w:
	m.StepsLeft = b - 1
	ak = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	m.StepsLeft = b - 1
	al = Fn2355(m, ak, 24576)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if al != 0 {
		D = al
		goto e
	}
	goto x
y:
	m.StepsLeft = b - 1
	am = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	m.StepsLeft = b - 1
	an = Fn2355(m, am, 4096)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if an != 0 {
		D = an
		goto e
	}
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bc = Fn7047(m, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	goto B
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 9
	G = 0
	goto T
K:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 0
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	goto N
P:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+161)))
	if by != 1 {
		goto S
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(bz)
	goto R
U:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bI = Fn6997(m, bH, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
	goto V
W:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bL = Fn7047(m, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	goto X
C:
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	bW = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_rotl(bW, int64(32))
	at = 0
	m.StepsLeft = b - 1
	bP = Fn4445(m, f+12, at, 8689214, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn6547(m, 12, bR, 1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn4930(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	p = at
	goto b
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a6, c, ab, a7, a8, a9, ba, ac, ad, bb, bc, bd, h, i, ae int32
	var be, af, bf, E, ag, bg, ah, F, bh, ai, aj, w, bi, ak, G, bj int32
	var bk, al, bl, H, am, bm, I, bn, g, an, bo, bp, J, K, bq, ao int32
	var L, ap, x, y, br, aq, bs, bt, ar, N, as, O, o, at, au, bu int32
	var p, av, aw, ax, bv, ay, P, bw, bx, by, bz, az, z, bA, bB, j int32
	var bC, A, aA, aB, bD, aC, aD, Q, bE, bF, bG, k, R, S, aE, bH int32
	var aF, aG, aH, aI, bI, bJ, bK, aJ, q, bL, bM, bN, bO, aK, bP, bQ int32
	var B, C, T, U, aL, bR, aM, bS, bT, V, bU, bV, W, bW, bX, bY int32
	var r, l, X, Y, aN, bZ, aO, aP, b0, Z, aQ, b1, n, b2, aR, b3 int32
	var b4, b5, b6, e, aS, aT, b7, b8, b9, ca, D, cb, cc, cd, aa, s int32
	var aU, ce, aV, aW, cf, cg, f, t, aX, ch, aY, aZ, ci, cj, u, v int32
	var ck, a0, cl, cm, a1, a2, a3, cn, a4, co, a5, cp, cq int32
	_, _ = bo, bJ
	d = 0
	a6 = m.G0
	c = a6 - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+135)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+134)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == d {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 134
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 135
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 128
	m.StepsLeft = b - 1
	a9 = Fn709(m, ab, 8719238, c+48)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto c
	}
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac-16)))
	if ad == 0 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if af == 0 {
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(af)+24)))
	if bf != 2 {
		goto g
	}
	E = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ag != 0 {
		E = ag
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bg&-5 == 9 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8683679, 1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 134
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 135
	m.StepsLeft = b - 1
	a7 = Fn709(m, ab, 8719239, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != -1 {
		goto w
	}
	goto c
a:
	m.StepsLeft = b
	return
x:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if am == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(am)))
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(bn)+160))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == 0 {
		goto B
	}
	J = an
C:
	K = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(K+(bq|J)<<2)))
	if ao == -1 {
		goto m
	}
	L = ao + K
	ap = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ap == g {
		O = L
		goto n
	}
	x = L
	y = ap
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(br != J) != 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aq != bs {
		goto o
	}
	m.StepsLeft = b - 1
	bt = Fn10583(m, y+16, g+16, aq)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		O = x
		goto n
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ar == -1 {
		goto m
	}
	N = ar + K
	as = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if as != g {
		x = N
		y = as
		goto D
	}
	O = N
n:
	o = O
E:
	if o == 0 {
		goto F
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if at == 10 {
		goto G
	}
	p = o
	av = at
H:
	if av&255 != 6 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	j = Fn5544(m, i)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	m.StepsLeft = b - 1
	A = Fn4501(m, I, 8452189, 10)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aA == 10 {
		goto J
	}
	aC = A
	aD = aA
K:
	if aD&255 != 7 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if bE&4 != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	k = bG
	R = bF * 24
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if S == 0 {
		goto i
	}
	if S == 10 {
		goto M
	}
	aF = k
	aG = S
N:
	if aG&255 != 6 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if aH == 0 {
		goto i
	}
	aI = 16
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	bJ = Fn5541(m, j, aH+aI, bI+aI)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
i:
	aJ = 24
	k = k + aJ
	R = R - aJ
	goto L
g:
	if i != 0 {
		H = d
		goto h
	}
	al = 0
	m.StepsLeft = b - 1
	Fn4470(m, al, 8415787, al)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
z:
	ah = c + 80
	F = 0
	m.StepsLeft = b - 1
	Fn4504(m, ah, F, F, F)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = 1
	if i == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj == 0 {
		goto p
	}
	w = aj
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bi == 1 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if ak != 0 {
		w = ak
		goto O
	}
p:
	G = 0
Q:
	if G == 0 {
		H = ai
		goto h
	}
	m.StepsLeft = b - 1
	Fn6532(m, ah, G)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	H = ai
	goto h
P:
	G = w
	goto Q
b:
	if H == 0 {
		goto c
	}
	a5 = c + 80
	m.StepsLeft = b - 1
	Fn6536(m, a5)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4563(m, a5)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
F:
	m.StepsLeft = b - 1
	Fn679(m, l2+3, 8396290, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
j:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aL == 0 {
		n = d
		goto q
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+135)))
	if bR == 1 {
		goto R
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn10345(m, aQ, 8, 8685452, aQ)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	n = d
q:
	if l2 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	b5 = Fn5266(m, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = b5
T:
	if e == 0 {
		D = -1
		goto r
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+134)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+135)))
	if T != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	b9 = Fn7223(m, i, 3642, U, aT, n, aS, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	D = b9
r:
	if n != 0 {
		goto V
	}
W:
	if C != 0 {
		goto X
	}
Y:
	if B != 0 {
		goto Z
	}
aa:
	aa = 0
	if base.B2i32(e == aa)|base.B2i32(D < aa) == aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if e != 0 {
		goto k
	}
	goto b
A:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bm - 9 {
	case 0, 4:
		B = d
		C = d
		T = d
		U = d
		goto j
	default:
	}
	B = d
	C = d
	T = 1
	U = d
	goto j
B:
	m.StepsLeft = b - 1
	bo = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = bp
	goto C
m:
	o = 0
	goto E
G:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	p = au + 8
	av = bu
	goto H
I:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aw == 10 {
		goto ac
	}
	ay = p
	P = aw
ad:
	switch P {
	case 0:
		az = 8510066
		goto s
	default:
	case 2:
		goto ae
	case 3:
		goto af
	case 8:
		goto ag
	}
	m.StepsLeft = b - 1
	bz = Fn667(m, P)
	a = m.M
	b = m.StepsLeft
	z = bz
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn678(m, l2+3, 8499299, c+16)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	ay = ax + 8
	P = bv
	goto ad
s:
	z = az
	goto l
af:
	az = 8535465
	goto s
ae:
	z = 8542427
	goto l
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	z = by + 16
	goto l
d:
	m.StepsLeft = b - 1
	q = Fn5610(m, bB+16, j)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	if q != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn5545(m, j)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn4470(m, aK, 8422277, aK)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
J:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bD
	goto K
M:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	aF = aE + 8
	aG = bH
	goto N
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = j
	C = q
	T = d
	U = bQ
	goto j
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn5523(m, q)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ai
R:
	aM = 0
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+24))
	m.StepsLeft = b - 1
	V = Fn4981(m, bT+1, 4, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	W = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	r = bX
	l = aM
	X = bY
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(V+l<<2))) = 0
		n = V
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if Y == 0 {
		Z = l
		goto t
	}
	if Y == 10 {
		goto al
	}
	aO = r
	aP = Y
am:
	if aP&255 != 6 {
		Z = l
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(V+l<<2))) = b0 + 16
	Z = l + 1
t:
	r = r + (bW<<1&8 ^ 24)
	l = Z
	X = X - 1
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	aO = aN + 8
	aP = bZ
	goto am
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aR = 0
	m.StepsLeft = b - 1
	b3 = Fn5275(m, b2, aR, aR)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = b3
	goto T
U:
	m.StepsLeft = b - 1
	b7 = Fn7223(m, i, 3643, h, aT, n, aS, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	D = b7
	goto r
V:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5523(m, C)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5545(m, B)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aa
k:
	m.StepsLeft = b - 1
	a3 = Fn5267(m, e)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a4 = 0
	if base.B2i32(l2 == a4)|base.B2i32(D < a4) != 0 {
		goto b
	}
	if a3 < 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	goto k
ao:
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	a1 = cm
	a2 = 6
	goto u
ab:
	if l2 != 0 {
		goto k
	}
	s = 0
	if e == s {
		f = s
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aU == 0 {
		f = s
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ce != 0 {
		goto ap
	}
	aW = aU
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cf != 0 {
		f = s
		goto e
	}
	m.StepsLeft = b - 1
	cg = Fn5133(m, aW)
	a = m.M
	b = m.StepsLeft
	f = cg
e:
	if f == 0 {
		goto ao
	}
	t = 0
	if e == t {
		u = t
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aX == 0 {
		u = t
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ch != 0 {
		goto ar
	}
	aZ = aX
as:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ci != 0 {
		u = t
		goto f
	}
	m.StepsLeft = b - 1
	cj = Fn5130(m, aZ)
	a = m.M
	b = m.StepsLeft
	u = cj
f:
	m.StepsLeft = b - 1
	v = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	a0 = v + 16
	if f != 0 {
		goto at
	}
au:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(f+a0))) = uint8(cl)
	a1 = v
	a2 = 262
	goto u
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aV == 0 {
		f = s
		goto e
	}
	aW = aV
	goto aq
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		u = t
		goto f
	}
	aZ = aY
	goto as
at:
	base.MemoryCopy(m, a0, u, f)
	goto au
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aU, aV, aW, aX, b7, aY, b8, b9, aZ, a0, a1, a2, I, a3, a4 int32
	var ca, g, J, a5, cb, h, K, cc, a6, a7, L, ae, v, af, p, cd int32
	var ce, ag, cf, cg, a8, a9, ba, bb, bc, bd, ch, N, ah, w, be, bf int32
	var ci, bg, x, ai, q, aj, cj, ck, cl, bh, cm, bi, cn, co, O, bj int32
	var bk, cp, i, P, bl, cq, j, Q, cr, bm, bn, R, ak, y, al, r int32
	var cs, ct, am, cu, cv, bo, bp, bq, br, bs, bt, cw, S, an, z, bu int32
	var bv, cx, bw, A, ao, s, ap, cy, cz, cA, bx, e, cB, T, cC, U int32
	var V, cD, cE, cF, cG, cH, cI, by, cJ, cK, cL, cM, cN, B, k, bz int32
	var cO, cP, W, bA, cQ, cR, cS, cT, cU, aq, ar, as, at, au, bB, cV int32
	var C, bC, bD, bE, bF, l, n, t, D, E, cW, cX, cY, bG, cZ, bH int32
	var c0, bI, c1, bJ, av, aw, F, bK, X, Y, Z, ax, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, bL, da, o, db, G, H, bM, ay, aa, ab, az, u int32
	var ac, aA, aB, dc, dd, aC, de, df, aD, bN, bO, bP, aE, ad, aF, bQ int32
	var bR, dg, dh, bS, bT, aG, aH, di, bU, bV, aI, aJ, bW, bX, dj, dk int32
	var bY, bZ, aK, aL, b0, b1, dl, dm, b2, aM, f, b3, b4, b5, dn, d int32
	var aN, b6, aO, do, aP, aQ, dp, aR, dq, aS, dr, ds, dt, aT, du, dv int32
	var dw, dx, dy int32
	c = l3
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch c + 7 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	if l2 < c4 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	if c5 < l2 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if l1 < c6 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76])))
	if c7 < l1 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if c8 != 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+l2<<2)))
	*(*uint8)(unsafe.Add(a, uint32(dy+l1))) = uint8(c)
a:
	m.StepsLeft = b
	return
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	c = c3
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if e == 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = base.I32_rem_s(l1, cB)
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = base.I32_rem_s(l2, cC)
	V = 0
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if U < cD {
		B = V
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	if cE < U {
		B = V
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	if T < cF {
		B = V
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	if cG < T {
		B = V
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if cH != 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+U<<2)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+T))))
	B = cN
c:
	k = B
p:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if cO != 0 {
		goto q
	}
	if k == bz {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if cU != 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+5156+k<<2)))
	c = c2
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if O == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bk = -2
	cp = base.I32_div_s(bj, bk)
	i = l1 + cp
	P = i + bj
	bl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cq = base.I32_div_s(bl, bk)
	j = l2 + cq
	Q = j + bl
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if cr == 0 {
		goto s
	}
	if j < Q {
		goto t
	}
	bq = j
u:
	br = bq - j
	if i < P {
		goto v
	}
	bs = i
w:
	bt = bs - i
	cw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	if cw != 0 {
		goto x
	}
	A = 0
	ao = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == br {
		goto d
	}
	s = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != bt {
		goto A
	}
	bx = 1
	A = A + bx
	ao = ao + bx
	goto y
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	if aZ == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ+a0<<2)))
	if base.B2i32(a2 == -6)|base.B2i32(a2 == 0) != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if I == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = -2
	ca = base.I32_div_s(a3, a4)
	g = l1 + ca
	J = g + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cb = base.I32_div_s(a5, a4)
	h = l2 + cb
	K = h + a5
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if cc == 0 {
		goto C
	}
	if h < K {
		goto D
	}
	ba = h
E:
	bb = ba - h
	if g < J {
		goto F
	}
	bc = g
G:
	bd = bc - g
	ch = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	if ch != 0 {
		goto H
	}
	x = 0
	ai = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == bb {
		goto e
	}
	q = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != bd {
		goto K
	}
	bh = 1
	x = x + bh
	ai = ai + bh
	goto I
m:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2)))
	if aX != -6 {
		goto L
	}
	aY = aW
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	b9 = base.I32_rem_s(aY, b8)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = b9
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	Fn7725(m, l0, l1, l2, aX)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	aY = b7
	goto M
B:
	bi = a1
N:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	co = base.I32_rem_s(bi, cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = co
	m.StepsLeft = b
	return
O:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	bi = cm
	goto N
e:
	goto O
C:
	if h < K {
		goto P
	}
	a6 = h
Q:
	if g < J {
		goto R
	}
	a7 = g
S:
	L = 0
	ae = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == a6-h {
		goto e
	}
	v = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != a7-g {
		goto V
	}
	a9 = 1
	L = L + a9
	ae = ae + a9
	goto T
P:
	a6 = K
	goto Q
R:
	a7 = J
	goto S
V:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	p = Fn7727(m, af, v, L)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	if p != cd {
		goto W
	}
X:
	v = v + 1
	goto U
W:
	ce = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
	if ce != 0 {
		goto Y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+4132+p<<2)))
	a8 = cg
Z:
	m.StepsLeft = b - 1
	Fn7725(m, l0, v+g, ae, a8)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	ag = 255
	m.StepsLeft = b - 1
	cf = Fn7722(m, l0, int32(uint32(p)>>16)&ag, int32(uint32(p)>>8)&ag, p&ag, int32(uint32(p)>>24)&127)
	a = m.M
	b = m.StepsLeft
	a8 = cf
	goto Z
D:
	ba = K
	goto E
F:
	bc = J
	goto G
H:
	N = 0
	ah = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bb {
		goto e
	}
	w = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == bd {
		bg = 1
		N = N + bg
		ah = ah + bg
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	bf = Fn7728(m, be, w, N)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	if bf != ci {
		goto ac
	}
ad:
	w = w + 1
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn7725(m, l0, w+g, ah, bf)
	a = m.M
	b = m.StepsLeft
	goto ad
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	cj = Fn7727(m, aj, q, x)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	if cj != ck {
		goto ae
	}
af:
	q = q + 1
	goto J
ae:
	m.StepsLeft = b - 1
	cl = Fn7728(m, aj, q, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, l0, q+g, ai, cl)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b
	return
d:
	goto ag
s:
	if j < Q {
		goto ah
	}
	bm = j
ai:
	if i < P {
		goto aj
	}
	bn = i
ak:
	R = 0
	ak = j
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == bm-j {
		goto d
	}
	y = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != bn-i {
		goto an
	}
	bp = 1
	R = R + bp
	ak = ak + bp
	goto al
ah:
	bm = Q
	goto ai
aj:
	bn = P
	goto ak
an:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	r = Fn7727(m, al, y, R)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
	if r != cs {
		goto ao
	}
ap:
	y = y + 1
	goto am
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	if ct != 0 {
		goto aq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4132+r<<2)))
	bo = cv
ar:
	m.StepsLeft = b - 1
	Fn7725(m, l0, y+i, ak, bo)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	am = 255
	m.StepsLeft = b - 1
	cu = Fn7722(m, l0, int32(uint32(r)>>16)&am, int32(uint32(r)>>8)&am, r&am, int32(uint32(r)>>24)&127)
	a = m.M
	b = m.StepsLeft
	bo = cu
	goto ar
t:
	bq = Q
	goto u
v:
	bs = P
	goto w
x:
	S = 0
	an = j
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == br {
		goto d
	}
	z = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == bt {
		bw = 1
		S = S + bw
		an = an + bw
		goto as
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	bv = Fn7728(m, bu, z, S)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	if bv != cx {
		goto au
	}
av:
	z = z + 1
	goto at
au:
	m.StepsLeft = b - 1
	Fn7725(m, l0, z+i, an, bv)
	a = m.M
	b = m.StepsLeft
	goto av
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	cy = Fn7727(m, ap, s, A)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80])))
	if cy != cz {
		goto aw
	}
ax:
	s = s + 1
	goto z
aw:
	m.StepsLeft = b - 1
	cA = Fn7728(m, ap, s, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, l0, s+i, ao, cA)
	a = m.M
	b = m.StepsLeft
	goto ax
o:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	by = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+U<<(uint(by)%32))))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+T<<(uint(by)%32))))
	k = cK
	goto p
q:
	if k == bz {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if cP != 0 {
		c = k
		goto b
	}
	W = e + k<<2
	bA = 16
	cQ = *(*int32)(unsafe.Add(a, uint32(W+bA)))
	cR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	cS = *(*int32)(unsafe.Add(a, uint32(W+1040)))
	cT = *(*int32)(unsafe.Add(a, uint32(W+2064)))
	c = cQ<<(uint(bA)%32) + cR<<24 + cS<<8 + cT
	goto b
r:
	aq = 255
	ar = int32(uint32(k)>>16) & aq
	as = int32(uint32(k)>>8) & aq
	at = k & aq
	au = int32(uint32(k)>>24) & 127
	bB = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if cV == bB {
		goto ay
	}
	ax = as<<8 + ar<<16 + at + au<<24
g:
	c = ax
	goto b
ay:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bC = 0
	if bC < C {
		goto az
	}
	bD = bC
aA:
	bE = -1
	bF = l0 + 6200
	l = bF
	n = bB
	t = bE
	D = bE
	E = 260100
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != bD {
		goto aC
	}
	if t == -1 {
		goto aD
	}
	aw = t
aE:
	F = aw << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+F))) = as
	*(*int32)(unsafe.Add(a, uint32(F+(l0+16)))) = ar
	*(*int32)(unsafe.Add(a, uint32(F+(l0+2064)))) = at
	*(*int32)(unsafe.Add(a, uint32(F+bF))) = au
	*(*int32)(unsafe.Add(a, uint32(F+(l0+3088)))) = 0
	bK = aw
aF:
	ax = bK
	goto g
az:
	bD = C
	goto aA
f:
	l = l + 4
	n = n + 1
	t = X
	D = Y
	E = Z
	goto aB
aC:
	cW = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cW != 0 {
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if n == cX {
		X = t
		Y = D
		Z = E
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bG = cY - as
	cZ = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	bH = cZ - ar
	c0 = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bI = c0 - at
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = c1 - au
	av = bG*bG + bH*bH + bI*bI + bJ*bJ
	if E <= av {
		X = t
		Y = D
		Z = E
		goto f
	}
	if av != 0 {
		X = t
		Y = n
		Z = av
		goto f
	}
	ax = n
	goto g
aG:
	X = n
	Y = D
	Z = E
	goto f
aD:
	if C == 256 {
		bK = D
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	aw = C
	goto aE
n:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	bL = 2
	da = *(*int32)(unsafe.Add(a, uint32(c9+l2<<(uint(bL)%32))))
	o = da + l1<<(uint(bL)%32)
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	switch db - 1 {
	case 0, 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	m.StepsLeft = b
	return
aJ:
	aM = 24
	f = 127
	b3 = int32(uint32(c)>>(uint(aM)%32)) & f
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	b5 = int32(uint32(b4)>>(uint(aM)%32)) & f
	dn = base.I32_div_u_s(b3*b5, f)
	d = 255
	aN = b3 ^ f
	b6 = -1
	aO = c ^ b6
	do = base.I32_div_u_s(aN*(aO&d), f)
	aP = b5 ^ f
	aQ = b4 ^ b6
	dp = base.I32_div_u_s(aP*(aQ&d), f)
	aR = 65535
	dq = base.I32_div_u_s((d-do)*(d-dp)&aR, d)
	aS = 16
	dr = base.I32_div_u_s(aN*(int32(uint32(aO)>>(uint(aS)%32))&d), f)
	ds = base.I32_div_u_s(aP*(int32(uint32(aQ)>>(uint(aS)%32))&d), f)
	dt = base.I32_div_u_s((d-dr)*(d-ds)&aR, d)
	aT = 8
	du = base.I32_div_u_s(aN*(int32(uint32(aO)>>(uint(aT)%32))&d), f)
	dv = base.I32_div_u_s(aP*(int32(uint32(aQ)>>(uint(aT)%32))&d), f)
	dw = base.I32_div_u_s((d-du)*(d-dv)&aR, d)
	*(*int32)(unsafe.Add(a, uint32(o))) = dn<<(uint(aM)%32) | dq + dt<<(uint(aS)%32) + dw<<(uint(aT)%32)
	m.StepsLeft = b
	return
aI:
	bO = 16
	bP = 255
	aE = int32(uint32(c)>>(uint(bO)%32)) & bP
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = int32(uint32(ad)>>(uint(bO)%32)) & bP
	bQ = aF << 1
	if 128 <= uint32(aF) {
		goto aK
	}
	dh = base.I32_div_u_s(aE*bQ, int32(255))
	bS = dh
aL:
	bT = -1
	aG = 24
	aH = 127
	di = base.I32_div_u_s(int32(uint32(c^bT)>>(uint(aG)%32))&aH*(int32(uint32(ad^bT)>>(uint(aG)%32))&aH), aH)
	bU = 8
	bV = 255
	aI = int32(uint32(c)>>(uint(bU)%32)) & bV
	aJ = int32(uint32(ad)>>(uint(bU)%32)) & bV
	bW = aJ << 1
	if 128 <= uint32(aJ) {
		goto aM
	}
	dk = base.I32_div_u_s(aI*bW, int32(255))
	bY = dk
aN:
	bZ = 255
	aK = c & bZ
	aL = ad & bZ
	b0 = aL << 1
	if 128 <= uint32(aL) {
		goto aO
	}
	dm = base.I32_div_u_s(aK*b0, int32(255))
	b2 = dm
aP:
	*(*int32)(unsafe.Add(a, uint32(o))) = bS<<16 - di<<(uint(aG)%32) + bY<<8 + b2 + 2130706432
	m.StepsLeft = b
	return
aH:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(uint32(c)>>24) & 127
	if H == 0 {
		aD = c
		goto h
	}
	if H == 127 {
		bN = G
		goto aQ
	}
	bM = 127
	ay = int32(uint32(G)>>24) & bM
	if ay == bM {
		aD = c
		goto h
	}
	aa = 127
	ab = base.I32_div_u_s((ay^aa)*H, aa)
	az = 16
	u = 255
	ac = H ^ aa
	aA = 65535
	aB = ab + ac
	dc = base.I32_div_u_s((ab*(int32(uint32(G)>>(uint(az)%32))&u)+ac*(int32(uint32(c)>>(uint(az)%32))&u))&aA, aB)
	dd = base.I32_div_u_s(H*ay, aa)
	aC = 8
	de = base.I32_div_u_s((int32(uint32(G)>>(uint(aC)%32))&u*ab+ac*(int32(uint32(c)>>(uint(aC)%32))&u))&aA, aB)
	df = base.I32_div_u_s((G&u*ab+ac*(c&u))&aA, aB)
	aD = dc<<(uint(az)%32) + dd<<24 + de<<(uint(aC)%32) + df
h:
	bN = aD
aQ:
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	m.StepsLeft = b
	return
aK:
	bR = 255
	dg = base.I32_div_u_s(aE*bQ, bR)
	bS = (aE+aF)<<1 - dg - bR
	goto aL
aM:
	bX = 255
	dj = base.I32_div_u_s(aI*bW, bX)
	bY = (aI+aJ)<<1 - dj - bX
	goto aN
aO:
	b1 = 255
	dl = base.I32_div_u_s(aK*b0, b1)
	b2 = (aK+aL)<<1 - dl - b1
	goto aP
}
func Fn7726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, X, Y, aC, d, y, Z, aD, e, z, aE, aa, ab, j, I, h int32
	var f, A, aF, aG, aH, aI, aJ, aK, ac, aL, aM, aN, aO, aP, q, k int32
	var aQ, aR, J, K, L, N, O, ad, aS, r, ae, af, ag, ah, l, n int32
	var o, s, t, aT, aU, aV, ai, aW, aj, aX, ak, aY, al, P, Q, u int32
	var am, B, C, D, R, aZ, an, ao, ap, aq, ar, as, a0, E, S, v int32
	var p, F, a1, a2, a3, at, T, au, a4, a5, a6, U, a7, av, i, V int32
	var g, c, G, a8, a9, ba, bb, bc, bd, aw, be, bf, bg, bh, bi, w int32
	var ax, bj, H, bk, bl, bm, ay, W, az, bn, bo, bp, aA, aB int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if x == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = -2
	aC = base.I32_div_s(X, Y)
	d = l1 + aC
	y = d + X
	Z = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aD = base.I32_div_s(Z, Y)
	e = l2 + aD
	z = e + Z
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if aE == 0 {
		goto f
	}
	if e < z {
		goto g
	}
	ap = e
h:
	aq = ap - e
	if d < y {
		goto i
	}
	ar = d
j:
	as = ar - d
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	if a0 != 0 {
		goto k
	}
	i = 0
	V = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aq {
		goto a
	}
	g = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != as {
		goto n
	}
	aB = 1
	i = i + aB
	V = V + aB
	goto l
a:
	m.StepsLeft = b
	return
f:
	if e < z {
		goto o
	}
	aa = e
p:
	if d < y {
		goto q
	}
	ab = d
r:
	j = 0
	I = e
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aa-e {
		goto a
	}
	h = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != ab-d {
		goto u
	}
	ao = 1
	j = j + ao
	I = I + ao
	goto s
o:
	aa = z
	goto p
q:
	ab = y
	goto r
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	A = 0
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	if j < aF {
		q = A
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if aG < j {
		q = A
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	if h < aH {
		q = A
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	if aI < h {
		q = A
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if aJ != 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+h))))
	q = aP
b:
	k = q
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if k != aQ {
		goto x
	}
y:
	h = h + 1
	goto t
v:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	ac = 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK+j<<(uint(ac)%32))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+h<<(uint(ac)%32))))
	k = aM
	goto w
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if aR != 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4132+k<<2)))
	an = aZ
A:
	m.StepsLeft = b - 1
	Fn7725(m, l0, h+d, I, an)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	J = 255
	K = int32(uint32(k)>>16) & J
	L = int32(uint32(k)>>8) & J
	N = k & J
	O = int32(uint32(k)>>24) & 127
	ad = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if aS == ad {
		goto B
	}
	R = L<<8 + K<<16 + N + O<<24
e:
	an = R
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	if ae < r {
		goto C
	}
	af = ae
D:
	ag = -1
	ah = l0 + 6200
	l = ah
	n = ad
	o = ag
	s = ag
	t = 260100
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != af {
		goto F
	}
	if o == -1 {
		goto G
	}
	Q = o
H:
	u = Q << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+u))) = L
	*(*int32)(unsafe.Add(a, uint32(u+(l0+16)))) = K
	*(*int32)(unsafe.Add(a, uint32(u+(l0+2064)))) = N
	*(*int32)(unsafe.Add(a, uint32(u+ah))) = O
	*(*int32)(unsafe.Add(a, uint32(u+(l0+3088)))) = 0
	am = Q
I:
	R = am
	goto e
C:
	af = r
	goto D
c:
	l = l + 4
	n = n + 1
	o = B
	s = C
	t = D
	goto E
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if aT != 0 {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if n == aU {
		B = o
		C = s
		D = t
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	ai = aV - L
	aW = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	aj = aW - K
	aX = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	ak = aX - N
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	al = aY - O
	P = ai*ai + aj*aj + ak*ak + al*al
	if t <= P {
		B = o
		C = s
		D = t
		goto c
	}
	if P != 0 {
		B = o
		C = n
		D = P
		goto c
	}
	R = n
	goto e
J:
	B = n
	C = s
	D = t
	goto c
G:
	if r == 256 {
		am = s
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 1
	Q = r
	goto H
g:
	ap = z
	goto h
i:
	ar = y
	goto j
k:
	E = 0
	S = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == aq {
		goto a
	}
	v = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == as {
		av = 1
		E = E + av
		S = S + av
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	m.StepsLeft = b - 1
	F = Fn7727(m, p, v, E)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	if a1 != 0 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	if F != a2 {
		goto N
	}
	at = 2130706432
O:
	T = p + F<<2
	au = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(T+au)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T+1040)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T+2064)))
	U = at + a4<<(uint(au)%32) + a5<<8 + a6
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	if U != a7 {
		goto Q
	}
R:
	v = v + 1
	goto L
M:
	U = F
	goto P
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(p+F<<2)+uint32(_consts[86])))
	at = a3 << 24
	goto O
Q:
	m.StepsLeft = b - 1
	Fn7725(m, l0, v+d, S, U)
	a = m.M
	b = m.StepsLeft
	goto R
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	G = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if i < a8 {
		w = G
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if a9 < i {
		w = G
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if g < ba {
		w = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if bb < g {
		w = G
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if bc != 0 {
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+i<<2)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+g))))
	w = bi
d:
	ax = w
T:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	if ax != bj {
		goto U
	}
V:
	g = g + 1
	goto m
S:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	aw = 2
	be = *(*int32)(unsafe.Add(a, uint32(bd+i<<(uint(aw)%32))))
	bf = *(*int32)(unsafe.Add(a, uint32(be+g<<(uint(aw)%32))))
	ax = bf
	goto T
U:
	m.StepsLeft = b - 1
	H = Fn7727(m, c, g, i)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if bk != 0 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	if H != bl {
		goto X
	}
	ay = 2130706432
Y:
	W = c + H<<2
	az = 16
	bn = *(*int32)(unsafe.Add(a, uint32(W+az)))
	bo = *(*int32)(unsafe.Add(a, uint32(W+1040)))
	bp = *(*int32)(unsafe.Add(a, uint32(W+2064)))
	aA = ay + bn<<(uint(az)%32) + bo<<8 + bp
Z:
	m.StepsLeft = b - 1
	Fn7725(m, l0, g+d, V, aA)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	aA = H
	goto Z
X:
	bm = *(*int32)(unsafe.Add(a, uint32(c+H<<2)+uint32(_consts[86])))
	ay = bm << 24
	goto Y
}
func Fn8139(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, by, c, bz, at, bA, E, o, bB, bC, F, bD, au, av, T, U int32
	var aw, ax, bE, bF, ay, G, az, H, aA, aB, V, aC, p, w, bG, bH int32
	var I, bI, aD, aE, W, X, aF, aG, bJ, bK, aH, J, aI, K, aJ, bL int32
	var Y, aK, aL, bM, aM, aN, aO, bN, L, Z, bO, bP, aP, bQ, bR, bS int32
	var aa, aQ, bT, bU, bV, bW, ab, bX, bY, aR, bZ, b0, ac, b1, b2, aS int32
	var b3, b4, ad, b5, b6, aT, b7, b8, ae, b9, ca, aU, cb, cc, af, cd int32
	var aV, aW, ce, cf, h, i, j, k, l, cg, ch, N, ci, aX, d, cj int32
	var f, ck, cl, cm, cn, co, cp, cq, e, ag, ah, aY, aZ, x, A, y int32
	var ai, aj, r, q, a0, cr, a1, cs, ct, cu, a2, a3, cv, cw, cx, ak int32
	var a4, a5, a6, a7, a8, a9, ba, bb, cy, bc, bd, z, O, cz, be, bf int32
	var P, cA, bg, bh, bi, bj, bk, bl, cB, cC, s, t, u, v, cD, Q int32
	var cE, cF, cG, cH, cI, cJ, bm, cK, cL, cM, cN, cO, B, n, R, cP int32
	var cQ, cR, cS, cT, cU, bn, cV, cW, cX, cY, cZ, C, D, c0, al, am int32
	var c1, c2, c3, bo, an, c4, bp, ao, c5, bq, ap, c6, br, aq, bs, bt int32
	var c7, S, bu, bv int32
	var bw, ar, bx, as float64
	g = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bz != 9 {
		goto t
	}
	E = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bB == 8 {
		goto u
	}
	V = o
v:
	aC = 1
	if V != 0 {
		goto w
	}
	h = 18
	i = aC
	j = E
	k = g
	l = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, l, i, k, h, j)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = 40
	d = *(*int32)(unsafe.Add(a, uint32(ci-aX)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	f = *(*int32)(unsafe.Add(a, uint32(cj-aX)))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = m.G0
	e = cq - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cp
	ag = e + 28
	ah = e + 24
	aY = e + 20
	aZ = e + 16
	x = e + 12
	A = e + 8
	y = 0
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai <= y {
		z = y
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj <= 0 {
		z = y
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < q {
		goto y
	}
z:
	a0 = base.B2i32(q+ai <= 0)
A:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cr <= q {
		z = y
		goto c
	}
	if 0 < r {
		goto B
	}
C:
	a1 = base.B2i32(r+aj <= 0)
D:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1|(base.B2i32(cs <= r)|a0) != 0 {
		z = y
		goto c
	}
	if q < 0 {
		goto E
	}
	a3 = q
F:
	if r < 0 {
		goto G
	}
	ak = a3
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a4 < a5+ak {
		goto I
	}
	a7 = a5
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a8 < a9+ba {
		goto K
	}
	bc = a9
	bd = a7
L:
	if bd <= 0 {
		z = y
		goto c
	}
	z = base.B2i32(0 < bc)
c:
	if z == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = O + cz
	if be < O {
		goto M
	}
	bf = be
N:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = P + cA
	if bg < P {
		goto O
	}
	bh = bg
P:
	bi = 100
	bj = 2064
	bk = 1040
	bl = 16
	bw = float64(100)
	ar = base.F64_div(base.F64_convert_i32_s(N), bw)
	cB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	s = O
	t = cC
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == bf {
		goto k
	}
	u = cB
	v = P
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != bh {
		goto S
	}
	bv = 1
	s = s + bv
	t = t + bv
	goto Q
T:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = ch
	goto j
t:
	at = 9
	m.StepsLeft = b - 1
	Fn671(m, at, at)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA == 0 {
		h = 0
		i = g
		j = g
		k = g
		l = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	aa = l0 + 96
	aQ = 4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bT == aQ {
		goto U
	}
	m.StepsLeft = b - 1
	bV = Fn696(m, aa, c+8, 4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto m
	}
	h = 0
	i = aQ
	j = aa
	k = g
	l = 9
	goto a
w:
	bS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = 0
	i = aC
	j = E
	k = bS + 16
	l = 3
	goto a
d:
	Z = l0 + 80
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bO == 4 {
		goto V
	}
	aP = 3
	m.StepsLeft = b - 1
	bQ = Fn696(m, Z, c+12, aP)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if bQ != 0 {
		goto l
	}
	h = 0
	i = aP
	j = Z
	k = g
	l = 9
	goto a
W:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = 0
	i = aK
	j = w
	k = bN + 16
	l = 3
	goto a
n:
	h = aO
	i = aM
	j = aN
	k = g
	l = 9
	goto a
X:
	aL = l0 - -64
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bM == 8 {
		L = aL
		goto d
	}
	aM = 2
	aN = aL
	aO = 18
	goto n
o:
	w = l0 - -64
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 8 {
		goto Y
	}
	Y = p
Z:
	aK = 2
	if Y != 0 {
		goto W
	}
	aM = aK
	aN = w
	aO = 18
	goto n
u:
	if o == 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if F == o {
		p = o
		goto o
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bD&1 != 0 {
		goto aa
	}
	ay = F
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = base.B2i32(G == o)
	if G == o {
		H = az
		goto g
	}
	if G != 0 {
		ay = G
		goto ab
	}
	H = az
g:
	aA = H
ac:
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	if aA != 0 {
		p = aB
		goto o
	}
	V = aB
	goto v
aa:
	au = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if au == 0 {
		goto ad
	}
	av = au + 1
	T = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = av - 1
	aw = 0
	ax = base.B2i32(U != aw)
	if U == aw {
		H = ax
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+288))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+T)))
	if bF != o {
		av = U
		T = T + 4
		goto ae
	}
	H = ax
	goto g
ad:
	aA = 0
	goto ac
Y:
	if p == 0 {
		L = w
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	I = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if I == p {
		L = w
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bI&1 != 0 {
		goto af
	}
	aH = I
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(J == p)
	if J == p {
		K = aI
		goto h
	}
	if J != 0 {
		aH = J
		goto ag
	}
	K = aI
h:
	aJ = K
ah:
	if aJ != 0 {
		L = w
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, _consts[88]))
	Y = bL
	goto Z
af:
	aD = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if aD == 0 {
		goto ai
	}
	aE = aD + 1
	W = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aE - 1
	aF = 0
	aG = base.B2i32(X != aF)
	if X == aF {
		K = aG
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+288))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+W)))
	if bK != p {
		aE = X
		W = W + 4
		goto aj
	}
	K = aG
	goto h
ai:
	aJ = 0
	goto ah
V:
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	goto l
m:
	ab = l0 + 112
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bX == 4 {
		goto ak
	}
	aR = 5
	m.StepsLeft = b - 1
	bZ = Fn696(m, ab, c+28, aR)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ != 0 {
		goto p
	}
	h = 0
	i = aR
	j = ab
	k = g
	l = 9
	goto a
U:
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	goto m
p:
	ac = l0 + 128
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b1 == 4 {
		goto al
	}
	aS = 6
	m.StepsLeft = b - 1
	b3 = Fn696(m, ac, c+24, aS)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if b3 != 0 {
		goto q
	}
	h = 0
	i = aS
	j = ac
	k = g
	l = 9
	goto a
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bY
	goto p
q:
	ad = l0 + 144
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if b5 == 4 {
		goto am
	}
	aT = 7
	m.StepsLeft = b - 1
	b7 = Fn696(m, ad, c+20, aT)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if b7 != 0 {
		goto r
	}
	h = 0
	i = aT
	j = ad
	k = g
	l = 9
	goto a
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
	goto q
r:
	ae = l0 + 160
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if b9 == 4 {
		goto an
	}
	aU = 8
	m.StepsLeft = b - 1
	cb = Fn696(m, ae, c+16, aU)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if cb != 0 {
		goto s
	}
	h = 0
	i = aU
	j = ae
	k = g
	l = 9
	goto a
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6
	goto r
s:
	af = l0 + 176
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cd == 4 {
		goto ao
	}
	aW = 9
	m.StepsLeft = b - 1
	ce = Fn696(m, af, c+4, aW)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if ce != 0 {
		goto T
	}
	h = 0
	i = aW
	j = af
	k = g
	l = 9
	goto a
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	goto s
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	N = aV
	goto j
k:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto x
y:
	if uint32(q^2147483647) < uint32(ai) {
		a0 = 0
		goto A
	}
	goto z
B:
	if uint32(r^2147483647) < uint32(aj) {
		a1 = 0
		goto D
	}
	goto C
E:
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct - q
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cu + q
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2
	a3 = a2
	goto F
G:
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cv - r
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cw + r
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	ak = cx
	goto H
I:
	a6 = a4 - ak
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	a7 = a6
	goto J
K:
	bb = a8 - ba
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	bc = bb
	bd = cy
	goto L
M:
	bf = O
	goto N
O:
	bh = P
	goto P
S:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	Q = 0
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	if s < cE {
		B = Q
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if cF < s {
		B = Q
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	if v < cG {
		B = Q
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	if cH < v {
		B = Q
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if cI != 0 {
		goto ap
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+s<<2)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+v))))
	B = cO
e:
	n = B
aq:
	if cD != n {
		goto ar
	}
as:
	bu = 1
	u = u + bu
	v = v + bu
	goto R
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	bm = 2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+s<<(uint(bm)%32))))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+v<<(uint(bm)%32))))
	n = cL
	goto aq
ar:
	if base.B2i32(d == f)&base.B2i32(N == bi) != 0 {
		S = n
		goto i
	}
	R = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if t < cP {
		C = R
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if cQ < t {
		C = R
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if u < cR {
		C = R
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if cS < u {
		C = R
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if cT != 0 {
		goto at
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+t<<2)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+u))))
	C = cZ
f:
	D = C
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if c0 != 0 {
		goto av
	}
	am = D << 2
	c1 = *(*int32)(unsafe.Add(a, uint32(d+bl+am)))
	c2 = *(*int32)(unsafe.Add(a, uint32(am+(d+bk))))
	c3 = *(*int32)(unsafe.Add(a, uint32(am+(d+bj))))
	bx = base.F64_add(base.F64_mul(base.F64_convert_i32_s(c1), float64(0.299)), base.F64_mul(base.F64_convert_i32_s(c2), float64(0.587)))
	bo = c3
aw:
	as = base.F64_mul(base.F64_div(base.F64_convert_i32_s(bi-N), bw), base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bx, base.F64_mul(base.F64_convert_i32_s(bo), float64(0.114))))))
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if an != 0 {
		goto ax
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f+bl+n<<2)))
	bp = c4
ay:
	ao = base.I32_trunc_sat_f64_s(base.F64_add(as, base.F64_mul(ar, base.F64_convert_i32_s(bp))))
	if an != 0 {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+bk+n<<2)))
	bq = c5
aA:
	ap = base.I32_trunc_sat_f64_s(base.F64_add(as, base.F64_mul(ar, base.F64_convert_i32_s(bq))))
	if an != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f+bj+n<<2)))
	br = c6
aC:
	aq = base.I32_trunc_sat_f64_s(base.F64_add(as, base.F64_mul(ar, base.F64_convert_i32_s(br))))
	m.StepsLeft = b - 1
	bs = Fn7718(m, d, ao, ap, aq, 0)
	a = m.M
	b = m.StepsLeft
	if bs != -1 {
		S = bs
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn7720(m, d, ao, ap, aq, 0)
	a = m.M
	b = m.StepsLeft
	if bt != -1 {
		S = bt
		goto i
	}
	m.StepsLeft = b - 1
	c7 = Fn7715(m, d, ao, ap, aq, 0)
	a = m.M
	b = m.StepsLeft
	S = c7
i:
	m.StepsLeft = b - 1
	Fn7725(m, d, u, t, S)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	bn = 2
	cV = *(*int32)(unsafe.Add(a, uint32(cU+t<<(uint(bn)%32))))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+u<<(uint(bn)%32))))
	D = cW
	goto au
av:
	al = 255
	bx = base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(D)>>16)&al), float64(0.299)), base.F64_mul(base.F64_convert_i32_u(int32(uint32(D)>>8)&al), float64(0.587)))
	bo = D & al
	goto aw
ax:
	bp = int32(uint32(n)>>16) & 255
	goto ay
az:
	bq = int32(uint32(n)>>8) & 255
	goto aA
aB:
	br = n & 255
	goto aC
}
func Fn8154(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bE, g, bF, bG, bH, bI, bJ, c, bK, d, bL, bM, e, bN, v int32
	var bO, bP, bQ, w, S, T, U, k, aN, bR, aO, l, V, W, bS, x int32
	var bT, X, Y, n, y, Z, aa, h, ab, f, ac, ad, ae, i, bU, af int32
	var aP, bV, bW, bX, aQ, ag, bY, bZ, aR, b0, b1, aS, ah, ai, aj, ak int32
	var al, am, o, aT, aU, aV, an, z, ao, ap, A, aq, ar, as, p, b2 int32
	var at, b3, aW, b4, aX, aY, b5, aZ, B, C, D, a0, b6, q, a1, a2 int32
	var a3, E, au, b7, av, a4, F, a5, aw, ax, b8, a6, a7, a8, j, G int32
	var ay, H, I, b9, ca, a9, cb, ba, cc, bb, cd, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, az, aA, ce, aB, bn int32
	var aC, J, K, L, aD, aE, aF, cf, cg, ch, bo, N, bp, O, bq, P float32
	var br, Q, bs, R, bt, bu, aG, aH, aI, aJ, ci, cj, ck, r, s, t float32
	var aK, aL, aM, cl, cm, cn, bv, bw, bx, by, bz, bA, bB, bC, bD float32
	u = 0
	bE = m.G0
	g = bE - 16
	m.G0 = g
	bF = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	m.StepsLeft = b - 1
	bG = Fn709(m, 1, 8633190, g)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != -1 {
		goto d
	}
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c = *(*int32)(unsafe.Add(a, uint32(bJ-40)))
	bK = m.G0
	d = bK - 144
	m.G0 = d
	if c == 0 {
		aB = u
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	e = Fn7712(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if e == 0 {
		aB = u
		goto b
	}
	v = 0
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7746(m, e, c, v, v, v, v, bO, bP)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if bQ != 0 {
		goto f
	}
	w = 4102
g:
	S = e + 2064
	T = e + 1040
	U = e + 16
	k = u
	aN = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k < bR {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7713(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aB = 1
b:
	m.G0 = d + 144
	if aB == 1 {
		goto j
	}
	bn = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bn
	goto e
f:
	w = 4101
	goto g
l:
	k = k + 1
	aN = V
	goto h
i:
	aO = k - 1
	l = 0
	V = aN
	W = -1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bS <= l {
		goto l
	}
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, l, k)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	X = x << 2
	Y = 255
	aC = float32(0)
	n = 0
	y = d
	Z = d + 96
	aa = d + 48
	h = V
	J = aC
	K = aC
	L = aC
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 3 {
		goto o
	}
	ab = n * 12
	f = -12
	ac = W
	ad = h
	aD = J
	aE = K
	aF = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto q
	}
	ai = 12
	n = n + 1
	y = y + ai
	Z = Z + ai
	aa = aa + ai
	h = ad
	J = aD
	K = aE
	L = aF
	goto n
o:
	aj = 0
	ak = d
	al = d + 48
	am = d + 96
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 3 {
		goto s
	}
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 12 {
		goto u
	}
	if base.F32_ne(J, float32(0)) != 0 {
		goto v
	}
w:
	if base.F32_ne(K, float32(0)) != 0 {
		goto x
	}
y:
	if base.F32_ne(L, float32(0)) != 0 {
		goto z
	}
A:
	o = o + 4
	goto t
q:
	if base.B2i32(n != 1)|base.B2i32(f != -8) == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	i = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, n+aO)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if af != 0 {
		goto C
	}
	aP = i << 2
	bV = *(*int32)(unsafe.Add(a, uint32(U+aP)))
	bW = *(*int32)(unsafe.Add(a, uint32(aP+(e+6200))))
	bX = *(*int32)(unsafe.Add(a, uint32(X+U)))
	aQ = bV
	ag = bW
	bo = base.F32_convert_i32_s(bX)
D:
	N = base.F32_sub(bo, base.F32_convert_i32_s(aQ))
	if base.F32_eq(N, float32(0)) != 0 {
		goto E
	}
	if base.F32_lt(N, float32(0)) != 0 {
		goto F
	}
	bp = N
G:
	O = base.F32_div(float32(1), bp)
H:
	*(*float32)(unsafe.Add(a, uint32(f+Z+12))) = O
	if af != 0 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T+i<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(X+T)))
	aR = bY
	bq = base.F32_convert_i32_s(bZ)
J:
	P = base.F32_sub(bq, base.F32_convert_i32_s(aR))
	if base.F32_eq(P, float32(0)) != 0 {
		goto K
	}
	if base.F32_lt(P, float32(0)) != 0 {
		goto L
	}
	br = P
M:
	Q = base.F32_div(float32(1), br)
N:
	*(*float32)(unsafe.Add(a, uint32(f+aa+12))) = Q
	if af != 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S+X)))
	b1 = *(*int32)(unsafe.Add(a, uint32(S+i<<2)))
	bs = base.F32_convert_i32_s(b0)
	aS = b1
P:
	R = base.F32_sub(bs, base.F32_convert_i32_s(aS))
	if base.F32_ne(R, float32(0)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f+y+12))) = 1065353216
	ah = ag
	aG = float32(1)
	aH = Q
	aI = O
c:
	f = f + 4
	ac = ac + 1
	ad = ah
	aD = base.F32_add(aD, aI)
	aE = base.F32_add(aE, aH)
	aF = base.F32_add(aF, aG)
	goto p
B:
	ae = 1056964608
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ae
	cf = *(*float32)(unsafe.Add(a, uint32(d+ab)+4))
	cg = *(*float32)(unsafe.Add(a, uint32(d+48+ab)+4))
	ch = *(*float32)(unsafe.Add(a, uint32(d+96+ab)+4))
	ah = ad
	aG = cf
	aH = cg
	aI = ch
	goto c
C:
	aQ = int32(uint32(i)>>16) & 255
	ag = int32(uint32(i)>>24) & 127
	bo = base.F32_convert_i32_u(int32(uint32(x)>>16) & Y)
	goto D
E:
	O = float32(1)
	goto H
F:
	bp = base.F32_neg(N)
	goto G
I:
	aR = int32(uint32(i)>>8) & 255
	bq = base.F32_convert_i32_u(int32(uint32(x)>>8) & Y)
	goto J
K:
	Q = float32(1)
	goto N
L:
	br = base.F32_neg(P)
	goto M
O:
	bs = base.F32_convert_i32_u(x & Y)
	aS = i & 255
	goto P
Q:
	if base.F32_lt(R, float32(0)) != 0 {
		goto R
	}
	bt = R
S:
	bu = base.F32_div(float32(1), bt)
	*(*float32)(unsafe.Add(a, uint32(f+y+12))) = bu
	ah = ag
	aG = bu
	aH = Q
	aI = O
	goto c
R:
	bt = base.F32_neg(R)
	goto S
u:
	aA = 12
	aj = aj + 1
	ak = ak + aA
	al = al + aA
	am = am + aA
	goto r
T:
	an = d
	z = 0
	ao = d + 96
	ap = d + 48
	r = aJ
	s = aJ
	t = aJ
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 3 {
		goto V
	}
	bv = float32(0)
	if base.F32_lt(r, bv) != 0 {
		goto W
	}
	bw = r
X:
	if base.F32_gt(r, float32(255)) != 0 {
		goto Y
	}
	bx = bw
Z:
	B = base.I32_trunc_sat_f32_s(bx)
	by = float32(0)
	if base.F32_lt(s, by) != 0 {
		goto aa
	}
	bz = s
ab:
	if base.F32_gt(s, float32(255)) != 0 {
		goto ac
	}
	bA = bz
ad:
	C = base.I32_trunc_sat_f32_s(bA)
	bB = float32(0)
	if base.F32_lt(t, bB) != 0 {
		goto ae
	}
	bC = t
af:
	if base.F32_gt(t, float32(255)) != 0 {
		goto ag
	}
	bD = bC
ah:
	D = base.I32_trunc_sat_f32_s(bD)
	a0 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if b6 == a0 {
		goto ai
	}
	aw = C<<8 + B<<16 + D + h<<24
aj:
	if aw == -1 {
		goto ak
	}
	bl = aw
al:
	m.StepsLeft = b - 1
	Fn7725(m, c, l, k, bl)
	a = m.M
	b = m.StepsLeft
	bm = 1
	l = l + bm
	V = h
	W = W + bm
	goto m
s:
	aJ = float32(0)
	goto T
v:
	aT = o + am
	ci = *(*float32)(unsafe.Add(a, uint32(aT)))
	*(*float32)(unsafe.Add(a, uint32(aT))) = base.F32_div(ci, J)
	goto w
x:
	aU = o + al
	cj = *(*float32)(unsafe.Add(a, uint32(aU)))
	*(*float32)(unsafe.Add(a, uint32(aU))) = base.F32_div(cj, K)
	goto y
z:
	aV = o + ak
	ck = *(*float32)(unsafe.Add(a, uint32(aV)))
	*(*float32)(unsafe.Add(a, uint32(aV))) = base.F32_div(ck, L)
	goto A
am:
	az = 12
	an = an + az
	z = z + 1
	ao = ao + az
	ap = ap + az
	r = aK
	s = aL
	t = aM
	goto U
V:
	A = -1
	aq = ao
	ar = ap
	as = an
	aK = r
	aL = s
	aM = t
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 2 {
		goto am
	}
	m.StepsLeft = b - 1
	p = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, A+l, z+aO)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cl = *(*float32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	if at != 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U+p<<2)))
	aW = b3
ap:
	cm = *(*float32)(unsafe.Add(a, uint32(ar)))
	if at != 0 {
		goto aq
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T+p<<2)))
	aX = b4
ar:
	aY = 4
	cn = *(*float32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S+p<<2)))
	aZ = b5
at:
	A = A + 1
	aq = aq + aY
	ar = ar + aY
	as = as + 4
	aK = base.F32_add(aK, base.F32_mul(cl, base.F32_convert_i32_s(aW)))
	aL = base.F32_add(aL, base.F32_mul(cm, base.F32_convert_i32_s(aX)))
	aM = base.F32_add(aM, base.F32_mul(cn, base.F32_convert_i32_s(aZ)))
	goto an
ao:
	aW = int32(uint32(p)>>16) & 255
	goto ap
aq:
	aX = int32(uint32(p)>>8) & 255
	goto ar
as:
	aZ = p & 255
	goto at
W:
	bw = bv
	goto X
Y:
	bx = float32(255)
	goto Z
aa:
	bz = by
	goto ab
ac:
	bA = float32(255)
	goto ad
ae:
	bC = bB
	goto af
ag:
	bD = float32(255)
	goto ah
ai:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = 0
	if a1 < q {
		goto au
	}
	a2 = a1
av:
	a3 = c + 3088
	E = a0
	au = a3
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != a2 {
		goto ax
	}
	if q == 256 {
		a5 = -1
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 1
	av = q
az:
	a4 = av << 2
	*(*int32)(unsafe.Add(a, uint32(a3+a4))) = 0
	F = c + a4
	*(*int32)(unsafe.Add(a, uint32(F+1040))) = C
	*(*int32)(unsafe.Add(a, uint32(F+16))) = B
	*(*int32)(unsafe.Add(a, uint32(F+2064))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))) = h
	a5 = av
ay:
	aw = a5
	goto aj
au:
	a2 = q
	goto av
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b7 != 0 {
		av = E
		goto az
	}
	E = E + 1
	au = au + 4
	goto aw
ak:
	ax = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if b8 == ax {
		goto aA
	}
	bk = C<<8 + B<<16 + D + h<<24
aB:
	bl = bk
	goto al
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = 0
	if a7 < a6 {
		goto aC
	}
	a8 = a7
aD:
	j = c + 6200
	G = -1
	ay = 1
	H = ax
	I = ax
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == a8 {
		bk = G
		goto aB
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j-3112)))
	if b9 == 0 {
		goto aF
	}
	bh = G
	bi = ay
	bj = I
aG:
	j = j + 4
	G = bh
	ay = bi
	H = H + 1
	I = bj
	goto aE
aC:
	a8 = a6
	goto aD
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(j-5160)))
	a9 = ca - C
	cb = *(*int32)(unsafe.Add(a, uint32(j-6184)))
	ba = cb - B
	cc = *(*int32)(unsafe.Add(a, uint32(j-4136)))
	bb = cc - D
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = cd - h
	bd = a9*a9 + ba*ba + bb*bb + bc*bc
	be = ay | base.B2i32(bd < I)
	if be != 0 {
		goto aH
	}
	bf = I
aI:
	if be != 0 {
		goto aJ
	}
	bg = G
aK:
	bh = bg
	bi = 0
	bj = bf
	goto aG
aH:
	bf = bd
	goto aI
aJ:
	bg = H
	goto aK
j:
	bn = 3
	goto k
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var aa, bp, v, ab, w, O, c, o, ac, ad, x, ae, af, g, P, p int32
	var y, h, ag, i, j, ah, k, z, Q, d, q, ai, aj, A, ak, al int32
	var R, am, an, ao, e, l, B, S, bq, br, ap, aq, ar, as, at, bs int64
	var au, av, aw, ax, ay, r, s, t, u, az, aA, C, T, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, U, aM, D, V, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, E, aX, F, W, aY, aZ, a0, a1, a2, a3 int64
	var a4, bt, a5, a6, G, X, H, Y, a7, a8, a9, ba, bb, bc, bd, be int64
	var I, J, K, L, f, n, N, Z, bu, bv, bf, bg, bh, bi, bj, bw int64
	var bk, bl, bm, bn, bo int64
	aa = 0
	bp = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = bp + l2
	v = l0 + 16
	R = *(*int64)(unsafe.Add(b, uint32(v)+8))
	ab = base.I32_wrap_i64(R) & 15
	am = *(*int64)(unsafe.Add(b, uint32(v)))
	an = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ao = *(*int64)(unsafe.Add(b, uint32(l0)))
	w = (aa - l1) & 7
	if base.B2i32(w == aa)|base.B2i32(l2 < w) != 0 {
		g = l1
		P = l2
		r = am
		s = R
		t = an
		u = ao
		p = ab
		goto b
	}
	O = w
	c = l1
	e = am
	l = R
	B = an
	S = ao
	o = ab
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 0 - O
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 1
	x = ac + ad
	if x == ad {
		goto i
	}
	switch o {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto j
	case 8, 9, 10, 11, 12, 13, 14:
		goto k
	case 15:
		goto l
	default:
		ac = x
		goto h
	}
b:
	y = g + P&-16
	switch p {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	case 8:
		goto o
	default:
	}
	ah = p << 3
	a5 = base.I64_extend_i32_u(ah + -64)
	a6 = base.I64_extend_i32_u(128 - ah)
	k = g
	G = r
	X = s
	H = t
	Y = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(k) {
		z = k
		I = G
		J = X
		K = H
		L = Y
		goto a
	}
	a7 = -8663945395140668459
	a8 = 5545529020109919103
	a9 = 5
	ba = (base.I64_rotl((G*-8601547726154366976|int64(uint64(G*a7)>>33))*a8^Y, int64(27))+H)*a9 + 1390208809
	bb = *(*int64)(unsafe.Add(b, uint32(k)))
	bc = bb<<(uint(a5)%64) | int64(uint64(X)>>(uint(a6)%64))
	bd = 31
	be = *(*int64)(unsafe.Add(b, uint32(k+8)))
	k = k + 16
	G = be<<(uint(a5)%64) | int64(uint64(bb)>>(uint(a6)%64))
	X = be
	H = (ba+base.I64_rotl(H^(int64(uint64(bc*a8)>>(uint(bd)%64))|bc*5659660229084708864)*a7, bd))*a9 + 944331445
	Y = ba
	goto p
d:
	af = 1
	O = 0 - x
	c = c + af
	e = ax
	l = ay
	o = o + af
	goto c
i:
	g = c
	P = l2 - w
	r = e
	s = l
	t = B
	u = S
	p = o
	goto b
l:
	ap = -8663945395140668459
	aq = 5545529020109919103
	ar = (e*-8601547726154366976 | int64(uint64(e*ap)>>33)) * aq
	as = 5
	at = (base.I64_rotl(ar^S, int64(27))+B)*as + 1390208809
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	au = bs<<56 | int64(uint64(l)>>8)
	av = 31
	aw = (int64(uint64(au*aq)>>(uint(av)%64)) | au*5659660229084708864) * ap
	ae = 0
	O = ae - x
	c = c + 1
	e = ar
	l = aw
	B = (at+base.I64_rotl(B^aw, av))*as + 944331445
	S = at
	o = ae
	goto c
k:
	br = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = e
	ay = br<<56 | int64(uint64(l)>>8)
	goto d
j:
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = bq<<56 | int64(uint64(e)>>8)
	ay = l
	goto d
a:
	Q = P & 15
	d = z
	f = I
	n = J
	N = K
	Z = L
	q = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 0 - Q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	A = ai + aj
	if A == aj {
		goto r
	}
	switch q {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14:
		goto s
	case 15:
		goto t
	default:
		ai = A
		goto q
	}
o:
	j = g
	E = r
	aX = s
	F = t
	W = u
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(j) {
		z = j
		I = E
		J = aX
		K = F
		L = W
		goto a
	}
	aY = -8663945395140668459
	aZ = 5545529020109919103
	a0 = 5
	a1 = (base.I64_rotl((E*-8601547726154366976|int64(uint64(E*aY)>>33))*aZ^W, int64(27))+F)*a0 + 1390208809
	a2 = *(*int64)(unsafe.Add(b, uint32(j)))
	a3 = 31
	a4 = (int64(uint64(a2*aZ)>>(uint(a3)%64)) | a2*5659660229084708864) * aY
	bt = *(*int64)(unsafe.Add(b, uint32(j+8)))
	j = j + 16
	E = bt
	aX = a4
	F = (a1+base.I64_rotl(a4^F, a3))*a0 + 944331445
	W = a1
	goto u
n:
	ag = p << 3
	aK = base.I64_extend_i32_u(ag)
	aL = base.I64_extend_i32_u(64 - ag)
	i = g
	U = r
	aM = s
	D = t
	V = u
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(i) {
		z = i
		I = U
		J = aM
		K = D
		L = V
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(i)))
	aO = aN<<(uint(aK)%64) | int64(uint64(U)>>(uint(aL)%64))
	aP = -8663945395140668459
	aQ = 5545529020109919103
	aR = 5
	aS = (base.I64_rotl((int64(uint64(aO*aP)>>33)|aO*-8601547726154366976)*aQ^V, int64(27))+D)*aR + 1390208809
	aT = *(*int64)(unsafe.Add(b, uint32(i+8)))
	aU = aT<<(uint(aK)%64) | int64(uint64(aN)>>(uint(aL)%64))
	aV = 31
	aW = (int64(uint64(aU*aQ)>>(uint(aV)%64)) | aU*5659660229084708864) * aP
	i = i + 16
	U = aT
	aM = aW
	D = (aS+base.I64_rotl(D^aW, aV))*aR + 944331445
	V = aS
	goto v
m:
	h = g
	az = r
	aA = s
	C = t
	T = u
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(h) {
		z = h
		I = az
		J = aA
		K = C
		L = T
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(h)))
	aC = -8663945395140668459
	aD = 5545529020109919103
	aE = (int64(uint64(aB*aC)>>33) | aB*-8601547726154366976) * aD
	aF = 5
	aG = (base.I64_rotl(aE^T, int64(27))+C)*aF + 1390208809
	aH = *(*int64)(unsafe.Add(b, uint32(h+8)))
	aI = 31
	aJ = (int64(uint64(aH*aD)>>(uint(aI)%64)) | aH*5659660229084708864) * aC
	h = h + 16
	az = aE
	aA = aJ
	C = (aG+base.I64_rotl(C^aJ, aI))*aF + 944331445
	T = aG
	goto w
x:
	m.StepsLeft = a
	return
g:
	al = 1
	Q = 0 - A
	d = d + al
	f = bn
	n = bo
	q = q + al
	goto e
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(b, uint32(l0))) = Z
	*(*int64)(unsafe.Add(b, uint32(v))) = f
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = base.I64_extend_i32_s(q) | n&-256
	goto x
t:
	bf = -8663945395140668459
	bg = 5545529020109919103
	bh = (f*-8601547726154366976 | int64(uint64(f*bf)>>33)) * bg
	bi = 5
	bj = (base.I64_rotl(bh^Z, int64(27))+N)*bi + 1390208809
	bw = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bk = bw<<56 | int64(uint64(n)>>8)
	bl = 31
	bm = (int64(uint64(bk*bg)>>(uint(bl)%64)) | bk*5659660229084708864) * bf
	ak = 0
	Q = ak - A
	d = d + 1
	f = bh
	n = bm
	N = (bj+base.I64_rotl(N^bm, bl))*bi + 944331445
	Z = bj
	q = ak
	goto e
s:
	bv = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bn = f
	bo = bv<<56 | int64(uint64(n)>>8)
	goto g
f:
	bu = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bn = bu<<56 | int64(uint64(f)>>8)
	bo = n
	goto g
	goto f
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bF, b, K, L, N, O, bG, bH, P, bI, bJ, bK, x, bL, bM, Q int32
	var R, S, T, y, f, o, U, g, z, V, W, p, X, Y, h, q int32
	var Z, A, aa, i, ab, j, ac, B, ad, C, ae, af, k, ag, D, E int32
	var ah, bN, bO, bP, r, ai, l, aj, ak, F, al, am, an, ao, ap, bQ int64
	var bR, bS, aq, s, d, ar, as, at, au, av, aw, ax, t, ay, n, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bT, aM, aN, bU int64
	var bV, e, bW, bX, u, aO, v, aP, aQ, w, aR, aS, aT, aU, aV, bY int64
	var aW, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, bZ, b0, b1, b2, a6 int64
	var a7, a8, a9, ba, bb, H, bc, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, bd, ce, cf, be, bf, bg, bh, bi, bj, bk, bl, bm, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, bn, cr, cs, bo, bp, bq, br int64
	var bs, bt, bu, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bv, cE int64
	var cF, cG, cH, bw, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, bx, I, J int64
	var by, bz, bA, bB, bC, bD, bE int64
	bF = m.G0
	b = bF - 144
	m.G0 = b
	if uint32(l2) <= 16 {
		if 9 <= uint32(l2) {
			K = b + 16
			ah = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
			bN = *(*int64)(unsafe.Add(a, uint32(l1)))
			bO = *(*int64)(unsafe.Add(a, uint32(l4)+40))
			bP = *(*int64)(unsafe.Add(a, uint32(l4)+32))
			r = ah ^ (bN ^ (bO ^ bP - l3))
			ai = 0
			l = 32
			aj = 2654435761
			ak = int64(uint64(r) >> (uint(l) % 64))
			F = 4294967295
			al = 2246822535
			am = r & F
			an = al * am
			ao = int64(uint64(an)>>(uint(l)%64)) + al*ak
			ap = am*aj + ao&F
			*(*int64)(unsafe.Add(a, uint32(K)+8)) = r*ai + ai + aj*ak + int64(uint64(ao)>>(uint(l)%64)) + int64(uint64(ap)>>(uint(l)%64))
			*(*int64)(unsafe.Add(a, uint32(K))) = an&F | ap<<(uint(l)%64)
			bQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
			bR = *(*int64)(unsafe.Add(a, uint32(l4)+56))
			bS = *(*int64)(unsafe.Add(a, uint32(l4)+48))
			aq = ah ^ (bR ^ bS + l3)
			s = 4294967295
			d = bQ + (aq&s*2246822519 + aq&-4294967296)
			ar = 56
			as = 65280
			at = 40
			au = 16711680
			av = 24
			aw = 4278190080
			ax = 8
			t = r*-7046029288634856825 + base.I64_extend_i32_u(l2-1)<<54 ^ (d<<(uint(ar)%64) | d&as<<(uint(at)%64) | (d&au<<(uint(av)%64) | d&aw<<(uint(ax)%64)) | (int64(uint64(d)>>(uint(ax)%64))&aw | int64(uint64(d)>>(uint(av)%64))&au | (int64(uint64(d)>>(uint(at)%64))&as | int64(uint64(d)>>(uint(ar)%64)))))
			ay = 0
			n = 32
			az = 3266489917
			aA = int64(uint64(t) >> (uint(n) % 64))
			aB = 668265295
			aC = t & s
			aD = aB * aC
			aE = int64(uint64(aD)>>(uint(n)%64)) + aB*aA
			aF = aC*az + aE&s
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = t*ay + ay + az*aA + int64(uint64(aE)>>(uint(n)%64)) + int64(uint64(aF)>>(uint(n)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = aD&s | aF<<(uint(n)%64)
			aG = -4417276706812531889
			aH = t * aG
			aI = 37
			aJ = 1609587791953885689
			aK = (int64(uint64(aH)>>(uint(aI)%64)) ^ aH) * aJ
			aL = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aK)>>(uint(aL)%64)) ^ aK
			bT = *(*int64)(unsafe.Add(a, uint32(b)+8))
			aM = bT + d*aG
			aN = (int64(uint64(aM)>>(uint(aI)%64)) ^ aM) * aJ
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aN)>>(uint(aL)%64)) ^ aN
		} else {
			if 4 <= uint32(l2) {
				L = b + 32
				bU = *(*int64)(unsafe.Add(a, uint32(l4)+24))
				bV = *(*int64)(unsafe.Add(a, uint32(l4)+16))
				N = base.I32_wrap_i64(l3)
				O = 16711935
				e = 32
				bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				bX = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l2-4))))
				u = bU ^ bV + (base.I64_extend_i32_u(base.I32_rotr(N&O, int32(8))|base.I32_rotr(N, int32(24))&O)<<(uint(e)%64) ^ l3) ^ (bW | bX<<(uint(e)%64))
				aO = 0
				v = base.I64_extend_i32_u(l2<<2) - 7046029288634856825
				aP = int64(uint64(v) >> (uint(e) % 64))
				aQ = int64(uint64(u) >> (uint(e) % 64))
				w = 4294967295
				aR = v & w
				aS = u & w
				aT = aR * aS
				aU = int64(uint64(aT)>>(uint(e)%64)) + aR*aQ
				aV = aS*aP + aU&w
				*(*int64)(unsafe.Add(a, uint32(L)+8)) = u*aO + aO*v + aP*aQ + int64(uint64(aU)>>(uint(e)%64)) + int64(uint64(aV)>>(uint(e)%64))
				*(*int64)(unsafe.Add(a, uint32(L))) = aT&w | aV<<(uint(e)%64)
				bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
				aW = u * v
				G = bY + aW<<1
				aX = (int64(uint64(G)>>37) ^ G) * 1609587791953885689
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aX)>>32) ^ aX
				aY = int64(uint64(G)>>3) ^ aW
				aZ = (int64(uint64(aY)>>35) ^ aY) * -6939452855193903323
				*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aZ)>>28) ^ aZ
			} else {
				if l2 != 0 {
					bG = *(*int32)(unsafe.Add(a, uint32(l4)+12))
					bH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
					P = 1
					bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-P))))
					bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l2)>>(uint(P)%32))))))
					bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
					x = bI | (bJ<<24 | bK<<16) | l2<<8
					bL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					bM = *(*int32)(unsafe.Add(a, uint32(l4)))
					a0 = base.I64_extend_i32_u(x) ^ (l3 + base.I64_extend_i32_u(bL^bM))
					a1 = (int64(uint64(a0)>>33) ^ a0) * -4417276706812531889
					a2 = (int64(uint64(a1)>>29) ^ a1) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a2)>>32) ^ a2
					Q = 16711935
					a3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_rotr(x, int32(24))&Q|base.I32_rotr(x&Q, int32(8)), int32(13))) ^ (base.I64_extend_i32_u(bG^bH) - l3)
					a4 = (int64(uint64(a3)>>33) ^ a3) * -4417276706812531889
					a5 = (int64(uint64(a4)>>29) ^ a4) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(a5)>>32) ^ a5
				} else {
					bZ = *(*int64)(unsafe.Add(a, uint32(l4)+88))
					b0 = *(*int64)(unsafe.Add(a, uint32(l4)+80))
					b1 = *(*int64)(unsafe.Add(a, uint32(l4)+64))
					b2 = *(*int64)(unsafe.Add(a, uint32(l4)+72))
					a6 = b1 ^ b2 ^ l3
					a7 = (int64(uint64(a6)>>33) ^ a6) * -4417276706812531889
					a8 = (int64(uint64(a7)>>29) ^ a7) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a8)>>32) ^ a8
					a9 = b0 ^ bZ ^ l3
					ba = (int64(uint64(a9)>>33) ^ a9) * -4417276706812531889
					bb = (int64(uint64(ba)>>29) ^ ba) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(bb)>>32) ^ bb
				}
			}
		}
	} else {
		H = base.I64_extend_i32_u(l2)
		bc = H * -7046029288634856825
		if uint32(l2) <= 128 {
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
			R = 1
			S = l2 - R
			T = int32(uint32(S)>>(uint(R)%32)) & 2147483632
			y = T ^ -16
			f = l1 + T
			o = l4 + S&-32
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				b3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
				b4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
				U = b + 112
				g = b + 48
				z = y + (l1 + l2)
				b5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
				b6 = *(*int64)(unsafe.Add(a, uint32(z)))
				b7 = *(*int64)(unsafe.Add(a, uint32(g)))
				m.StepsLeft = c - 1
				b8 = Fn8323(m, f, o, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(g))) = b5 + b6 ^ (b7 + b8)
				m.StepsLeft = c - 1
				b9 = Fn8323(m, z, o+16, l3)
				a = m.M
				c = m.StepsLeft
				ca = *(*int64)(unsafe.Add(a, uint32(g)))
				*(*int64)(unsafe.Add(a, uint32(U))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(f)+8))
				cc = *(*int64)(unsafe.Add(a, uint32(f)))
				cd = *(*int64)(unsafe.Add(a, uint32(g)+8))
				bd = cb + cc ^ (b9 + cd)
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = bd
				*(*int64)(unsafe.Add(a, uint32(U)+8)) = bd
				ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
				cf = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
				V = 16
				W = y + V
				if W != 0 {
					y = W
					f = f - V
					o = o - 32
					continue
				}
				break
				break
			}
			be = *(*int64)(unsafe.Add(a, uint32(b)+136))
			bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
			bg = be + bf
			bh = 37
			bi = 1609587791953885689
			bj = (int64(uint64(bg)>>(uint(bh)%64)) ^ bg) * bi
			bk = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bj)>>(uint(bk)%64)) ^ bj
			bl = bf*-7046029288634856825 + (H-l3)*-4417276706812531889 + be*-8796714831421723037
			bm = (int64(uint64(bl)>>(uint(bh)%64)) ^ bl) * bi
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bm)>>(uint(bk)%64)) ^ bm)
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
			p = 0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				X = p + 32
				if uint32(X) <= 159 {
					cg = *(*int64)(unsafe.Add(a, uint32(b)+128))
					*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
					ch = *(*int64)(unsafe.Add(a, uint32(b)+136))
					*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
					Y = b + 112
					h = b - -64
					q = l1 + p
					Z = 16
					A = q + Z
					aa = l4 + p
					ci = *(*int64)(unsafe.Add(a, uint32(A)+8))
					cj = *(*int64)(unsafe.Add(a, uint32(A)))
					ck = *(*int64)(unsafe.Add(a, uint32(h)))
					m.StepsLeft = c - 1
					cl = Fn8323(m, q, aa, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(h))) = ci + cj ^ (ck + cl)
					m.StepsLeft = c - 1
					cm = Fn8323(m, A, aa+Z, l3)
					a = m.M
					c = m.StepsLeft
					cn = *(*int64)(unsafe.Add(a, uint32(h)))
					*(*int64)(unsafe.Add(a, uint32(Y))) = cn
					co = *(*int64)(unsafe.Add(a, uint32(q)+8))
					cp = *(*int64)(unsafe.Add(a, uint32(q)))
					cq = *(*int64)(unsafe.Add(a, uint32(h)+8))
					bn = co + cp ^ (cm + cq)
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = bn
					*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bn
					cr = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
					cs = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
					p = X
					continue
				}
				break
				break
			}
			bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
			bp = 37
			bq = 1609587791953885689
			br = (int64(uint64(bo)>>(uint(bp)%64)) ^ bo) * bq
			bs = 32
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = int64(uint64(br)>>(uint(bs)%64)) ^ br
			bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
			bu = (int64(uint64(bt)>>(uint(bp)%64)) ^ bt) * bq
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(bu)>>(uint(bs)%64)) ^ bu
			i = 160
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if uint32(i) <= uint32(l2) {
					ct = *(*int64)(unsafe.Add(a, uint32(b)+128))
					*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
					cu = *(*int64)(unsafe.Add(a, uint32(b)+136))
					*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
					ab = b + 112
					j = b + 96
					ac = l1 + i
					B = ac - 32
					ad = 16
					C = ac - ad
					ae = l4 + i - 157
					cv = *(*int64)(unsafe.Add(a, uint32(C)+8))
					cw = *(*int64)(unsafe.Add(a, uint32(C)))
					cx = *(*int64)(unsafe.Add(a, uint32(j)))
					m.StepsLeft = c - 1
					cy = Fn8323(m, B, ae, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(j))) = cv + cw ^ (cx + cy)
					m.StepsLeft = c - 1
					cz = Fn8323(m, C, ae+ad, l3)
					a = m.M
					c = m.StepsLeft
					cA = *(*int64)(unsafe.Add(a, uint32(j)))
					*(*int64)(unsafe.Add(a, uint32(ab))) = cA
					cB = *(*int64)(unsafe.Add(a, uint32(B)+8))
					cC = *(*int64)(unsafe.Add(a, uint32(B)))
					cD = *(*int64)(unsafe.Add(a, uint32(j)+8))
					bv = cB + cC ^ (cz + cD)
					*(*int64)(unsafe.Add(a, uint32(j)+8)) = bv
					*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bv
					cE = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
					cF = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
					i = i + 32
					continue
				}
				break
				break
			}
			cG = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
			cH = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
			af = b + 112
			k = b + 80
			ag = l1 + l2
			D = ag - 16
			E = ag - 32
			bw = 0 - l3
			cI = *(*int64)(unsafe.Add(a, uint32(E)+8))
			cJ = *(*int64)(unsafe.Add(a, uint32(E)))
			cK = *(*int64)(unsafe.Add(a, uint32(k)))
			m.StepsLeft = c - 1
			cL = Fn8323(m, D, l4+103, bw)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(k))) = cI + cJ ^ (cK + cL)
			m.StepsLeft = c - 1
			cM = Fn8323(m, E, l4+119, bw)
			a = m.M
			c = m.StepsLeft
			cN = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(af))) = cN
			cO = *(*int64)(unsafe.Add(a, uint32(D)+8))
			cP = *(*int64)(unsafe.Add(a, uint32(D)))
			cQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
			bx = cO + cP ^ (cM + cQ)
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = bx
			*(*int64)(unsafe.Add(a, uint32(af)+8)) = bx
			I = *(*int64)(unsafe.Add(a, uint32(b)+120))
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
			J = *(*int64)(unsafe.Add(a, uint32(b)+112))
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
			by = I + J
			bz = 37
			bA = 1609587791953885689
			bB = (int64(uint64(by)>>(uint(bz)%64)) ^ by) * bA
			bC = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bB)>>(uint(bC)%64)) ^ bB
			bD = J*-7046029288634856825 + (H-l3)*-4417276706812531889 + I*-8796714831421723037
			bE = (int64(uint64(bD)>>(uint(bz)%64)) ^ bD) * bA
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bE)>>(uint(bC)%64)) ^ bE)
		}
	}
	m.G0 = b + 144
	m.StepsLeft = c
	return
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, p, aT, c, A, B, aU, q, S, j, aV, C, D, T, U, f int32
	var r, aW, aX, V, g, d, W, X, aY, Y, aZ, a0, a1, h, a2, a3 int32
	var a4, a5, a6, s, a7, a8, a9, ba, bb, bc, bd, t, be, bf, Z, bg int32
	var bh, aa, bi, ab, ac, u, bj, bk, bl, bm, bn, bo, ad, ae, af, i int32
	var bp, ag, bq, br, bs, ah, ai, bt, bu, k, aj, ak, E, al, am, F int32
	var G, an, ao, ap, bv, bw, l, aq, bx, by, n, bz, bA, bB, ar, bC int32
	var bD, H, as, bE, at, I, au, v, w, bF, J, bG, K, L, N, av int32
	var aw, ax, O, ay, P, az, Q, aA, x, aB, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, aC, aD, bR, aE, aF, y, aG, bS, aH, bT, o, bU int32
	var bV, bW, z, aI, aJ, bX, bY, bZ, b0, aK, b1, b2, aL, b3, aM, b4 int32
	var b5, b6, aN, aO, b7, aP, b8, b9, ca, cb, cc, cd, aQ, ce, cf, R int32
	var cg, ch, aR, ci, e int32
	var cj, ck, cl int64
	_ = cb
	aS = m.G0
	p = aS - 16
	m.G0 = p
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT == 7 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bX == 0 {
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if bY != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 9
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bZ&64 != 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	if aK != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, l2)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if b2 == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4646(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if b6 == 0 {
		goto o
	}
	aN = -1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		e = aN
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4646(m, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = aN
b:
	m.G0 = p + 16
	m.StepsLeft = b
	return e
o:
	e = -1
	goto b
p:
	R = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cg&64 != 0 {
		e = R
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = ch - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR
	if aR != 0 {
		e = R
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, l2)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e = R
	goto b
y:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A <= 47 {
		goto z
	}
A:
	q = l2 + 16
	S = p + 12
	j = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = base.B2i32(aV == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(q+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		g = j
		goto c
	}
	T = B - C
	U = 10
	if base.B2i32(U < T)|base.B2i32(T == U)&base.B2i32(51 <= D) != 0 {
		g = j
		goto c
	}
	f = D - 48
	r = C + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	if B == r {
		goto C
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q+r))))
	V = (aX - 48) & 255
	if 9 < uint32(V) {
		g = j
		goto c
	}
	f = f*10 + V
	r = r + 1
	goto B
q:
	aJ = -1
	if aI != aJ {
		goto p
	}
	e = aJ
	goto b
d:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&12 != 0 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H+(as|bE)<<2)))
	if at == -1 {
		goto h
	}
	I = at + H
	au = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if au == l2 {
		x = I
		goto r
	}
	v = I
	w = au
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bF != as) != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if J != bG {
		goto s
	}
	K = 0
	if J == K {
		P = K
		goto t
	}
	L = w + 16
	N = l2 + 16
	av = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw == ax {
		goto I
	}
	P = aw - ax
t:
	if P == 0 {
		x = v
		goto r
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az == -1 {
		goto h
	}
	Q = az + H
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aA != l2 {
		v = Q
		w = aA
		goto G
	}
	x = Q
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aB != 0 {
		goto J
	}
K:
	o = x
L:
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bU
	z = o
i:
	aI = z
	goto q
z:
	if A != 45 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((aU-58)&255) < 246 {
		goto d
	}
	goto A
M:
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W&4 != 0 {
		goto N
	}
	if W&8 != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = aa + (bi|d)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != -1 {
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bl) < uint32(bm) {
		goto e
	}
	m.StepsLeft = b - 1
	bn = Fn4540(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == -1 {
		k = -1
		goto f
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ad * 24
	i = ae + af
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = (bp | d) << 2
	bq = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(br+ag))) = af
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bs <= d {
		goto R
	}
S:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(i))) = cj
	k = i
f:
	n = k
g:
	aI = n
	goto q
c:
	goto M
C:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 45 {
		goto T
	}
	if f < 0 {
		g = j
		goto c
	}
U:
	g = 1
	goto c
T:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0 - f
	goto U
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aq != 0 {
		goto V
	}
W:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l))) = cl
	n = l
	goto g
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = d << 4
	E = aj + ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) <= uint32(al) {
		goto v
	}
	am = al << 4
	F = ak - am
	G = aj + am
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	an = 16
	F = F - an
	G = G + an
	goto X
N:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(X) {
		goto Y
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(h) {
		goto j
	}
	if uint32(h) <= uint32(int32(uint32(d)>>1)) {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(a2) <= uint32(int32(uint32(h)>>1)) {
		goto w
	}
	m.StepsLeft = b - 1
	a3 = Fn4511(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != -1 {
		goto j
	}
	k = -1
	goto f
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = aY + d<<4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aZ != 0 {
		l = Y
		goto u
	}
	m.StepsLeft = b - 1
	a0 = Fn4518(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto e
	}
	k = -1
	goto f
a:
	m.StepsLeft = b
	return 0
w:
	if uint32(h) <= uint32(X) {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	a5 = Fn4518(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	n = -1
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h << 1
	goto aa
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(s) {
		goto ab
	}
	m.StepsLeft = b - 1
	bg = Fn4517(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != -1 {
		goto e
	}
	k = -1
	goto f
ab:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7&128 != 0 {
		goto ac
	}
	if s == 8 {
		goto ad
	}
	m.StepsLeft = b - 1
	bc = Fn4990(m, s<<4|8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = bc
x:
	if t == 0 {
		n = -1
		goto g
	}
	be = 20
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = t - bf<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(Z-8))) = -1
	goto j
ac:
	m.StepsLeft = b - 1
	a8 = Fn4928(m, s<<4|8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = a8
	goto x
ad:
	m.StepsLeft = b - 1
	ba = Fn4990(m, 136)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = ba
	goto x
Q:
	u = ac + aa
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if d == bj {
		goto ae
	}
af:
	ab = u + 12
	goto P
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bk == 0 {
		l = u
		goto u
	}
	goto af
R:
	ah = d + 1
	if ah < d {
		goto ag
	}
	ai = ah
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	goto S
ag:
	ai = 2147483647
	goto ah
v:
	ao = 1
	ap = d + ao
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv + ao
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(E))) = ck
	n = E
	goto g
V:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto W
D:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	bB = Fn4486(m, l2+16, bA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bB
	goto E
k:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bO&64 == 0 {
		goto ai
	}
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC + aD
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR + aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = aC * 24
	y = aE + aF
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l2
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aG
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = aE + (aG|bS)<<2
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF
	o = y
	goto L
h:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bK) < uint32(bL) {
		goto k
	}
	m.StepsLeft = b - 1
	bM = Fn4540(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == -1 {
		z = -1
		goto i
	}
	goto k
ak:
	m.StepsLeft = b - 1
	bI = Fn4518(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == -1 {
		z = -1
		goto i
	}
	goto h
F:
	if ar&8 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bC = Fn4517(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto k
	}
	z = -1
	goto i
I:
	O = 1
	ay = av - O
	if ay != 0 {
		L = L + O
		N = N + O
		av = ay
		goto H
	}
	P = K
	goto t
J:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto K
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ & -17
	goto aj
l:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cb = Fn4408(m, ca, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cd != 0 {
		goto al
	}
am:
	cf = *(*int32)(unsafe.Add(a, _consts[89]))
	if cf != 0 {
		goto o
	}
	goto p
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ce - 1
	goto am
}
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var ah, e, ai, aj, ak, al, j, g, q, F, a, G, am, an, ao, H int32
	var ap, aq, ar, as, I, at, k, r, s, t, u, J, au, av, K, aw int32
	var f, L, v, N, l, O, w, P, x, ax, ay, az, aA, Q, R, S int32
	var T, U, V, W, X, d, y, Y, n, z, Z, A, aB, aC, B, aD int32
	var o, aE, C, aa, aF, aG, aH, h, aI, D, ab, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, ac, i, aT, aU, ad, ae, aV, E, aW, aX, af int32
	var ag, p int32
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = ai
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = aj
	m.StepsLeft = c - 1
	ak = Fn8421(m, l2, e+12, e+8, l1)
	b = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto d
	}
	j = l0
	g = l1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aA
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = p
	j = F
	g = q
	goto h
a:
	if base.B2i32(65407 < uint32(a-128))|d == 0 {
		goto o
	}
	h = a - 65536
	if uint32(h) <= 1048575 {
		goto p
	}
	if d != 0 {
		goto q
	}
r:
	aM = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aM
	aN = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aN
	m.StepsLeft = c - 1
	Fn8668(m, a, 4552, l2)
	b = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = aP
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = aQ
	m.StepsLeft = c - 1
	aR = Fn8421(m, l2, e+12, e+8, q)
	b = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if aR == 0 {
		j = F
		g = q
		goto h
	}
	goto d
f:
	d = 0
	goto a
s:
	if uint32(a) <= 58565 {
		goto t
	}
	S = a + 6970
	T = 65535
	U = 96
	V = base.I32_div_u_s(S&T, U)
	W = (S - V*U) & T
	if 62 < uint32(W) {
		goto u
	}
	X = 64
v:
	d = V<<8 + (X + W) + 41216
	goto a
n:
	q = g - 1
	F = j + 4
	a = *(*int32)(unsafe.Add(b, uint32(j)))
	if a == 0 {
		goto w
	}
	if uint32(a) <= 1105 {
		goto x
	}
	if uint32(a+-8192) <= 1602 {
		goto y
	}
	if uint32(a-12288) <= 981 {
		goto z
	}
	if uint32(a-40884) <= 7 {
		goto A
	}
	if uint32(a-19968) <= 20991 {
		goto B
	}
	if uint32(a-63744) <= 302 {
		goto C
	}
	if uint32(a-65072) <= 31 {
		goto D
	}
	if uint32(a-65104) <= 31 {
		goto E
	}
	if uint32(a-65280) <= 254 {
		goto F
	}
	k = a - 57344
	if uint32(k) <= 2148 {
		goto G
	}
	if uint32(a-65040) <= 9 {
		goto H
	}
	if a != 7743 {
		goto g
	}
	d = 43196
	goto a
w:
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(am)
	p = G + 1
	goto e
I:
	ay = *(*int32)(unsafe.Add(b, uint32(H<<2)+uint32(_consts[90])))
	d = ay
	goto a
g:
	if 7981 < uint32(a-11905) {
		goto f
	}
	L = 0
	v = 79
	N = L
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = N
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= l {
		goto L
	}
	O = l + (v - 1)
	w = int32(uint32(O) >> 1)
	P = int32(*(*uint16)(unsafe.Add(b, uint32(O&-2)+uint32(_consts[91]))))
	if a < P {
		goto M
	}
	if uint32(a) <= uint32(P) {
		x = w
		goto i
	}
	l = w + 1
	goto K
b:
	if f != 0 {
		d = f
		goto a
	}
	goto g
N:
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[92]))))
	f = aw
	goto b
x:
	if a != 505 {
		goto N
	}
	d = 43199
	goto a
y:
	if a != 8364 {
		an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[93]))))
		f = an
		goto b
	}
	d = 41699
	goto a
z:
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[94]))))
	f = ao
	goto b
A:
	H = (a + 24652) & 65535
	if uint32(H) < 7 {
		goto I
	}
	d = 65184
	goto a
B:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[95]))))
	f = ap
	goto b
C:
	if a == 63788 {
		goto O
	}
	if a != 63985 {
		goto P
	}
	d = 64928
	goto a
O:
	d = 64924
	goto a
Q:
	if 29 < uint32(a-64012) {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[96]))))
	f = aq
	goto b
P:
	if a != 63893 {
		goto R
	}
	d = 64926
	goto a
S:
	d = 64927
	goto a
R:
	if a == 63975 {
		goto S
	}
	if a != 63865 {
		goto Q
	}
	d = 64925
	goto a
D:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[97]))))
	f = ar
	goto b
E:
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[97]))))
	f = as
	goto b
F:
	I = a & 255
	if I == 4 {
		goto T
	}
	if I == 94 {
		goto U
	}
	if uint32(a-65281) <= 92 {
		goto V
	}
	if 5 < uint32(a-65504) {
		goto f
	}
	at = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[98]))))
	f = at
	goto b
T:
	d = 41447
	goto a
U:
	d = 41387
	goto a
V:
	d = a - 23392
	goto a
G:
	if uint32(a) < 59238 {
		goto s
	}
	r = 23
	s = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(r) <= uint32(s) {
		goto g
	}
	t = int32(uint32(r+s) >> 1)
	u = t * 6
	J = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[99]))))
	if uint32(a) < uint32(J) {
		goto W
	}
	au = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[100]))))
	if uint32(au) < uint32(a&65535) {
		goto X
	}
	av = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[101]))))
	f = av + (a - J)
	goto b
W:
	r = t
	goto j
X:
	s = t + 1
	goto j
H:
	switch a - 65041 {
	case 0:
		d = 42715
		goto a
	case 1:
		goto Y
	default:
	}
	if uint32(a) <= 65046 {
		goto Z
	}
	if 65049 <= uint32(a) {
		goto aa
	}
	K = a - 22315
ab:
	d = K
	goto a
Y:
	d = 42714
	goto a
Z:
	d = a - 22327
	goto a
aa:
	K = 42739
	goto ab
ac:
	if x < 0 {
		d = L
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[102]))))
	d = ax
	goto a
i:
	goto ac
L:
	x = -1
	goto i
M:
	v = w
	N = l
	goto J
t:
	Q = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto ad
	}
	R = 242
ae:
	d = (Q+R)<<8 | (k-Q*94+161)&65535
	goto a
ad:
	R = 170
	goto ae
u:
	X = 65
	goto v
k:
	m.StepsLeft = c - 1
	aW = Fn8421(m, l2, e+12, e+8, g+3)
	b = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ag = 16711935
	*(*int32)(unsafe.Add(b, uint32(af))) = base.I32_rotr(E, int32(24))&ag | base.I32_rotr(E&ag, int32(8))
	p = af + 4
	goto e
l:
	if 16777216 <= uint32(i) {
		E = i
		goto k
	}
	m.StepsLeft = c - 1
	aT = Fn8421(m, l2, e+12, e+8, g+1)
	b = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = 8
	aV = i<<(uint(ae)%32) | int32(uint32(i&65280)>>(uint(ae)%32))
	*(*uint16)(unsafe.Add(b, uint32(ad))) = uint16(aV)
	p = ad + 2
	goto e
q:
	if 127 < uint32(d) {
		i = d
		goto l
	}
	ac = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*uint8)(unsafe.Add(b, uint32(ac))) = uint8(d)
	p = ac + 1
	goto e
o:
	y = 218
	Y = 0
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = Y
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y <= n {
		goto ah
	}
	z = n + (y - 1)
	Z = 1
	A = z >> (uint(Z) % 32)
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(z&2147483646<<(uint(Z)%32))+uint32(_consts[103]))))
	if uint32(a) < uint32(aB) {
		goto ai
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1|2)+uint32(_consts[103]))))
	if uint32(a&65535) <= uint32(aC) {
		B = A
		goto m
	}
	n = A + 1
	goto ag
aj:
	if B < 0 {
		goto r
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[104]))))
	o = a - aD
	aE = base.I32_div_u_s(o, int32(12600))
	C = 10
	aa = base.I32_div_u_s(o, C)
	aF = base.I32_rem_u_s(aa, int32(126))
	aG = base.I32_div_u_s(o, int32(1260))
	aH = base.I32_rem_u_s(aG, C)
	i = aE<<24 + (aF<<8 + (o - aa*C) + 33024 | aH<<16) - 2127560656
	goto l
m:
	goto aj
ah:
	B = -1
	goto m
ai:
	y = A
	Y = n
	goto af
p:
	aI = base.I32_div_u_s(h, int32(12600))
	D = 10
	ab = base.I32_div_u_s(h, D)
	aJ = base.I32_rem_u_s(ab, int32(126))
	aK = base.I32_div_u_s(h, int32(1260))
	aL = base.I32_rem_u_s(aK&65535, D)
	E = aI<<24 - 1879048192 | (aJ<<8 + (h - ab*D) + 33024 | aL<<16) | 3145776
	goto k
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, b7, c, b8, b9, ca, cb, cc, cd, ce, cf, cg, aH, ch, ci, cj int32
	var ck, cl, cm, V, W, cn, co, cp, f, cq, cr, cs, ct, cu, aI, cv int32
	var aJ, cw, cx, C, cy, cz, cA, aK, r, cB, aL, cC, cD, aM, aN, aO int32
	var D, cE, cF, aP, cG, aQ, cH, cI, cJ, aR, cK, aS, cL, cM, cN, cO int32
	var cP, cQ, cR, aT, cS, cT, cU, aU, cV, cW, cX, aV, aW, aX, E, F int32
	var o, cY, i, X, G, aY, s, Y, aZ, a0, Z, a1, aa, ab, ac, a2 int32
	var a3, a4, ad, a5, a6, cZ, c0, t, a7, a8, a9, H, I, j, c1, k int32
	var ae, ba, bb, c2, af, J, bc, u, ag, bd, be, ah, bf, bg, bh, ai int32
	var aj, bi, bj, bk, ak, bl, bm, bn, c3, c4, K, bo, bp, bq, L, N int32
	var l, c5, n, al, br, bs, c6, am, O, bt, v, an, bu, bv, ao, bw int32
	var ap, p, c7, w, aq, P, bx, by, bz, bA, bB, bC, bD, x, Q, R int32
	var c8, c9, da, db, dc, ar, as, bE, bF, bG, at, bH, bI, dd, de, au int32
	var bJ, bK, bL, S, y, g, df, q, av, bM, dg, aw, bN, bO, z, dh int32
	var ax, A, di, bP, ay, az, bQ, e, d, B, bR, bS, aA, dj, bT, T int32
	var bU, dk, dl, bV, bW, bX, bY, bZ, dm, dn, do, dp, U, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, aB int32
	var aC, b0, b1, b2, aD, b3, b4, dI, dJ, b5, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, aE, dU, dV, h int32
	var aF, b6, dW int64
	_, _, _, _, _, _, _, _, _ = b8, ca, ch, ck, cr, cw, dh, dk, dn
	aG = 0
	b7 = m.G0
	c = b7 - 1328
	m.G0 = c
	m.StepsLeft = b - 1
	b8 = Fn3139(m, l0, aG, aG)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if 4294967292 < uint32(l2-19) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	m.StepsLeft = b - 1
	ca = Fn4445(m, c+32, 0, 8396160, c+16)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cd = Fn3157(m, cc, 2, c+304, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cd != 0 {
		goto g
	}
	if l8 == 0 {
		goto b
	}
	aH = 0
	m.StepsLeft = b - 1
	ch = Fn4445(m, l8, aH, 8508587, aH)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
b:
	h = -1
c:
	m.G0 = c + 1328
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
g:
	switch l2 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	if 3 <= uint32(l2-16) {
		goto w
	}
	m.StepsLeft = b - 1
	cj = Fn4501(m, 12622680, 8508644, 7)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	m.StepsLeft = b - 1
	ck = Fn4445(m, c+240, 0, 8396160, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	V = 0
	m.StepsLeft = b - 1
	W = Fn3160(m, cm, 8608286, V, V, V)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+240))
	m.StepsLeft = b - 1
	Fn4930(m, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn3145(m, W, -1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn3120(m, W, 3)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	aI = Fn4501(m, cu, 8395794, 14)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 0
	m.StepsLeft = b - 1
	cw = Fn3139(m, l0, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn3145(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if l1 != cz {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = C
	cA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cA&64 != 0 {
		goto y
	}
	aK = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = aK
	m.StepsLeft = b - 1
	r = Fn4978(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aL = r + 16
	if l4 != 0 {
		goto A
	}
B:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+l4))) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4
	if l2 == 17 {
		goto C
	}
	aM = 1
D:
	if l2 == 18 {
		goto E
	}
	aN = aM
F:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aN
	if cD&64 != 0 {
		goto G
	}
	aO = 262
H:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = aO
	D = 0
	m.StepsLeft = b - 1
	Fn3205(m, cv, D, D, c+32, 4, c+304, D, D)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	if cF == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+304))
	cG = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+304))
	m.StepsLeft = b - 1
	Fn4930(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
h:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+329)))
	if cJ == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+320))
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cL)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
i:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if cN == 4 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
e:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cQ&64 != 0 {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = cR - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
j:
	if l8 == 0 {
		goto b
	}
	aE = 8594601
k:
	m.StepsLeft = b - 1
	dU = Fn4987(m, aE)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dU
	goto b
d:
	if l8 == 0 {
		goto b
	}
	aE = 8602476
	goto k
l:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dS = Fn4987(m, 8543612)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dS
	goto b
m:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dQ = Fn4987(m, 8543595)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dQ
	goto b
n:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dO = Fn4987(m, 8543595)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dO
	goto b
K:
	m.StepsLeft = b - 1
	dM = Fn9392(m, c+240, 32, l6)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dM
	h = 0
	goto c
w:
	b5 = -1
	if l8 == 0 {
		h = b5
		goto c
	}
	m.StepsLeft = b - 1
	dK = Fn4987(m, 8543730)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dK
	h = b5
	goto c
s:
	if uint32(l4) <= 15 {
		goto n
	}
	au = c + 32
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(au))) = 0
	bJ = 1024
	if uint32(bJ) <= uint32(l1) {
		goto L
	}
	bK = l1
M:
	bL = l1
	S = bK
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = c + 304
	m.StepsLeft = b - 1
	g = Fn3126(m, l0, y, S)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if g != 0 {
		goto O
	}
	e = c + 240
	d = c + 32
	B = c + 56
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = 63
	aA = bR & bS
	dj = 128
	*(*uint8)(unsafe.Add(a, uint32(B+aA))) = uint8(dj)
	bT = aA + 1
	T = aA ^ bS
	if 7 < uint32(T) {
		goto P
	}
	if T != 0 {
		goto Q
	}
R:
	bU = 64
	m.StepsLeft = b - 1
	dk = Fn3175(m, d, B, bU)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = 0
	bW = bU
	bX = dl
S:
	bY = bW - 8
	if bY != 0 {
		goto T
	}
U:
	bZ = bX << 3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dm
	m.StepsLeft = b - 1
	dn = Fn3175(m, d, B, 64)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = 8
	dq = int32(uint32(dp) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dq)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dv = int32(uint32(du) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dv)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = int32(uint32(dz) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dA)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(dB)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dF = int32(uint32(dE) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dF)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(dG)
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dH)
	m.StepsLeft = b - 1
	Fn10581(m, d, 152)
	a = m.M
	b = m.StepsLeft
	aB = e
	aC = l3
	b0 = 16
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if b1 == b2 {
		goto W
	}
	b4 = b1 - b2
X:
	if b4 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dI = Fn9392(m, e, 16, l6)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dI
	h = 0
	goto c
t:
	if uint32(l4) <= 19 {
		goto m
	}
	K = c + 32
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(K))) = -1167088121787636991
	bo = 1024
	if uint32(bo) <= uint32(l1) {
		goto Y
	}
	bp = l1
Z:
	bq = l1
	L = bp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 304
	m.StepsLeft = b - 1
	l = Fn3126(m, l0, N, L)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if l != 0 {
		goto ab
	}
	ap = c + 240
	p = c + 32
	c7 = m.G0
	w = c7 - 16
	m.G0 = w
	aq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	P = 16711935
	bx = 8
	by = 24
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = base.I32_rotr(aq&P, bx) | base.I32_rotr(aq, by)&P
	bz = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = base.I32_rotr(bz&P, bx) | base.I32_rotr(bz, by)&P
	bA = 56
	bB = int32(uint32(aq)>>3) & 63
	if uint32(bB) < uint32(bA) {
		goto ac
	}
	bC = 120
ad:
	m.StepsLeft = b - 1
	Fn1528(m, p, 9385152, bC-bB)
	a = m.M
	b = m.StepsLeft
	bD = 8
	m.StepsLeft = b - 1
	Fn1528(m, p, w+bD, bD)
	a = m.M
	b = m.StepsLeft
	x = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 20 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn10581(m, p, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 16
	ar = ap
	as = l3
	bE = 20
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bF == bG {
		goto ah
	}
	bI = bF - bG
ai:
	if bI != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	dd = Fn9392(m, ap, 20, l6)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dd
	h = 0
	goto c
u:
	if uint32(l4) <= 31 {
		goto aj
	}
	t = c + 32
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(t))) = -4942790177982912921
	a7 = 1024
	if uint32(a7) <= uint32(l1) {
		goto ak
	}
	a8 = l1
al:
	a9 = l1
	H = a8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = c + 304
	m.StepsLeft = b - 1
	j = Fn3126(m, l0, I, H)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if j != 0 {
		goto an
	}
	bg = c + 240
	bh = 32
	m.StepsLeft = b - 1
	Fn10627(m, bg, c+bh, bh)
	a = m.M
	b = m.StepsLeft
	ai = bg
	aj = l3
	bi = 32
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bj == bk {
		goto ap
	}
	bm = bj - bk
aq:
	if bm == 0 {
		goto K
	}
	if l8 == 0 {
		goto b
	}
	bn = 8543595
ar:
	m.StepsLeft = b - 1
	c3 = Fn4987(m, bn)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = c3
	goto b
v:
	if uint32(l4) <= 63 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10628(m, c+32, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	a = m.M
	b = m.StepsLeft
	aV = 1024
	if uint32(aV) <= uint32(l1) {
		goto as
	}
	aW = l1
at:
	aX = l1
	E = aW
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 304
	m.StepsLeft = b - 1
	o = Fn3126(m, l0, F, E)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if o != 0 {
		goto av
	}
	aa = c + 240
	m.StepsLeft = b - 1
	Fn10629(m, aa, c+32, 64)
	a = m.M
	b = m.StepsLeft
	ab = aa
	ac = l3
	a2 = 64
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a3 == a4 {
		goto ax
	}
	a6 = a3 - a4
ay:
	if a6 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cZ = Fn9392(m, aa, 64, l6)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = cZ
	h = 0
	goto c
x:
	if l8 == 0 {
		goto b
	}
	aE = 8596946
	goto k
az:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cT&64 != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = cU - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	cW = Fn9392(m, l3, l4, l6)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = cW
	h = 0
	goto c
y:
	aK = 6
	goto z
A:
	base.MemoryCopy(m, aL, l3, l4)
	goto B
C:
	aM = 7
	goto D
E:
	aN = 9
	goto F
G:
	aO = 6
	goto H
I:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cO == 1 {
		goto az
	}
	goto J
as:
	aW = aV
	goto at
av:
	i = c + 32
	aF = *(*int64)(unsafe.Add(a, uint32(i)+64))
	b6 = aF + base.I64_extend_i32_u(o)<<3
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = b6
	X = int32(uint32(base.I32_wrap_i64(aF))>>3) & 127
	if uint64(b6) < uint64(aF) {
		goto aA
	}
aB:
	G = 128 - X
	if uint32(o) < uint32(G) {
		goto aC
	}
	aY = c + 112
	if G != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn8191(m, i, aY)
	a = m.M
	b = m.StepsLeft
	s = G
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(s+127) {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn8191(m, i, F+s)
	a = m.M
	b = m.StepsLeft
	s = s + 128
	goto aF
aH:
	Z = aX - o
	if uint32(Z) < uint32(E) {
		goto aI
	}
	a1 = E
aJ:
	aX = Z
	E = a1
	goto au
aA:
	dW = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = dW + 1
	goto aB
p:
	a0 = o - Y
	if a0 != 0 {
		goto aK
	}
aL:
	goto aH
aC:
	Y = 0
	aZ = X
	goto p
aD:
	base.MemoryCopy(m, X+aY, F, G)
	goto aE
aG:
	Y = s
	aZ = 0
	goto p
aK:
	base.MemoryCopy(m, i+aZ+80, F+Y, a0)
	goto aL
aI:
	a1 = Z
	goto aJ
ax:
	ad = 1
	a5 = a2 - ad
	if a5 != 0 {
		ab = ab + ad
		ac = ac + ad
		a2 = a5
		goto aw
	}
	a6 = 0
	goto ay
aj:
	if l8 == 0 {
		goto b
	}
	bn = 8543612
	goto ar
ak:
	a8 = a7
	goto al
an:
	k = c + 32
	ae = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ba = 3
	bb = ae + j<<(uint(ba)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bb
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = c2 + base.B2i32(uint32(bb) < uint32(ae)) + int32(uint32(j)>>29)
	af = int32(uint32(ae)>>(uint(ba)%32)) & 63
	J = 64 - af
	if uint32(j) < uint32(J) {
		goto aM
	}
	bc = c + 72
	if J != 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	Fn8185(m, k, bc)
	a = m.M
	b = m.StepsLeft
	u = J
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(u+63) {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn8185(m, k, I+u)
	a = m.M
	b = m.StepsLeft
	u = u - -64
	goto aP
aR:
	ah = a9 - j
	if uint32(ah) < uint32(H) {
		goto aS
	}
	bf = H
aT:
	a9 = ah
	H = bf
	goto am
q:
	be = j - ag
	if be != 0 {
		goto aU
	}
aV:
	goto aR
aM:
	ag = 0
	bd = af
	goto q
aN:
	base.MemoryCopy(m, af+bc, I, J)
	goto aO
aQ:
	ag = u
	bd = 0
	goto q
aU:
	base.MemoryCopy(m, k+bd+40, I+ag, be)
	goto aV
aS:
	bf = ah
	goto aT
ap:
	ak = 1
	bl = bi - ak
	if bl != 0 {
		ai = ai + ak
		aj = aj + ak
		bi = bl
		goto ao
	}
	bm = 0
	goto aq
Y:
	bp = bo
	goto Z
ab:
	n = c + 32
	al = *(*int32)(unsafe.Add(a, uint32(n)+20))
	br = 3
	bs = al + l<<(uint(br)%32)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bs
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = c6 + base.B2i32(uint32(bs) < uint32(al)) + int32(uint32(l)>>29)
	am = int32(uint32(al)>>(uint(br)%32)) & 63
	O = 64 - am
	if uint32(l) < uint32(O) {
		goto aW
	}
	bt = c + 60
	if O != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1531(m, n, bt)
	a = m.M
	b = m.StepsLeft
	v = O
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(v+63) {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1531(m, n, N+v)
	a = m.M
	b = m.StepsLeft
	v = v - -64
	goto aZ
a1:
	ao = bq - l
	if uint32(ao) < uint32(L) {
		goto a2
	}
	bw = L
a3:
	bq = ao
	L = bw
	goto aa
r:
	bv = l - an
	if bv != 0 {
		goto a4
	}
a5:
	goto a1
aW:
	an = 0
	bu = am
	goto r
aX:
	base.MemoryCopy(m, am+bt, N, O)
	goto aY
a0:
	an = v
	bu = 0
	goto r
a4:
	base.MemoryCopy(m, n+bu+28, N+an, bv)
	goto a5
a2:
	bw = ao
	goto a3
ac:
	bC = bA
	goto ad
af:
	Q = ap + x
	R = p + x
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(c8)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2)))
	*(*uint8)(unsafe.Add(a, uint32(Q+1))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	db = int32(uint32(da) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Q+2))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*uint8)(unsafe.Add(a, uint32(Q+3))) = uint8(dc)
	x = x + 4
	goto ae
ah:
	at = 1
	bH = bE - at
	if bH != 0 {
		ar = ar + at
		as = as + at
		bE = bH
		goto ag
	}
	bI = 0
	goto ai
L:
	bK = bJ
	goto M
O:
	q = c + 32
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = (av + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	dg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dg + base.B2i32(uint32(bM) < uint32(av)) + int32(uint32(g)>>29)
	aw = av & 63
	if aw != 0 {
		goto a6
	}
	ax = y
	A = g
a7:
	if uint32(A) < 64 {
		goto a8
	}
	m.StepsLeft = b - 1
	di = Fn3175(m, q, ax, A&-64)
	a = m.M
	b = m.StepsLeft
	bP = di
	ay = A & 63
a9:
	if ay == 0 {
		goto f
	}
	base.MemoryCopy(m, c+56, bP, ay)
f:
	az = bL - g
	if uint32(az) < uint32(S) {
		goto ba
	}
	bQ = S
bb:
	bL = az
	S = bQ
	goto N
a6:
	bN = c + 56
	bO = bN + aw
	z = 64 - aw
	if uint32(g) < uint32(z) {
		goto bc
	}
	if z != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	dh = Fn3175(m, q, bN, 64)
	a = m.M
	b = m.StepsLeft
	ax = y + z
	A = g - z
	goto a7
bc:
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, bO, y, g)
	goto f
bd:
	base.MemoryCopy(m, bO, y, z)
	goto be
a8:
	bP = ax
	ay = A
	goto a9
ba:
	bQ = az
	goto bb
P:
	bV = bT
	bW = T
	bX = bR
	goto S
Q:
	base.MemoryFill(m, bT+B, int32(0), T)
	goto R
T:
	base.MemoryFill(m, bV+B, int32(0), bY)
	goto U
W:
	aD = 1
	b3 = b0 - aD
	if b3 != 0 {
		aB = aB + aD
		aC = aC + aD
		b0 = b3
		goto V
	}
	b4 = 0
	goto X
}
func Fn9576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, c, Z, aa, d, ab, ac, e, ad, ae, f, af, ag, g int32
	var ah, ai, h, aj, ak, i, al, am, j, an, ao, k, ap, aq, l, ar int32
	var as, n, at, au, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM, x int32
	var aN, aO, y, aP, aQ, z, aR, aS, A, aT, aU, B, aV, aW, C, aX int32
	var aY, D, aZ, a0, E, a1, a2, F, a3, a4, G, a5, a6, H, a7, a8 int32
	var I, a9, ba, J, bb, bc, K, bd, be, L, bf, bg, N, bh, bi, O int32
	var bj, bk, P, bl, bm, Q, bn, bo, R, bp, bq, S, br, bs, T, bt int32
	var bu, U, bv, bw, V, bx, by, bz, bA, bB, bC int32
	m.StepsLeft = b - 1
	Fn3151(m, 8476768)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	if X == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	c = Fn4501(m, Y, 8501748, 5)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = aa
b:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = d
	ab = *(*int32)(unsafe.Add(a, _consts[107]))
	if ab == d {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	e = Fn4501(m, ac, 8431602, 17)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = ae
c:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = f
	af = *(*int32)(unsafe.Add(a, _consts[108]))
	if af == f {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	g = Fn4501(m, ag, 8554995, 7)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = ai
d:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = h
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	if aj == h {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	i = Fn4501(m, ak, 8514497, 7)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = am
e:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = j
	an = *(*int32)(unsafe.Add(a, _consts[110]))
	if an == j {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	k = Fn4501(m, ao, 8467813, 6)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aq
f:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = l
	ar = *(*int32)(unsafe.Add(a, _consts[111]))
	if ar == l {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	n = Fn4501(m, as, 8467727, 7)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(at)+56)) = au
g:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = o
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	if av == o {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	p = Fn4501(m, aw, 8430052, 11)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = ay
h:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = q
	az = *(*int32)(unsafe.Add(a, _consts[113]))
	if az == q {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	r = Fn4501(m, aA, 8443449, 9)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = aC
i:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = s
	aD = *(*int32)(unsafe.Add(a, _consts[114]))
	if aD == s {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	t = Fn4501(m, aE, 8562123, 9)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = aG
j:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = u
	aH = *(*int32)(unsafe.Add(a, _consts[115]))
	if aH == u {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	v = Fn4501(m, aI, 8532227, 8)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = aK
k:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = w
	aL = *(*int32)(unsafe.Add(a, _consts[116]))
	if aL == w {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	x = Fn4501(m, aM, 8470736, 9)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = aO
l:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = y
	aP = *(*int32)(unsafe.Add(a, _consts[117]))
	if aP == y {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	z = Fn4501(m, aQ, 8478233, 9)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = aS
m:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = A
	aT = *(*int32)(unsafe.Add(a, _consts[118]))
	if aT == A {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	B = Fn4501(m, aU, 8551363, 9)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = aW
n:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = C
	aX = *(*int32)(unsafe.Add(a, _consts[119]))
	if aX == C {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	D = Fn4501(m, aY, 8551199, 9)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = a0
o:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = E
	a1 = *(*int32)(unsafe.Add(a, _consts[120]))
	if a1 == E {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	F = Fn4501(m, a2, 8551353, 9)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = a4
p:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = G
	a5 = *(*int32)(unsafe.Add(a, _consts[121]))
	if a5 == G {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	H = Fn4501(m, a6, 8544960, 8)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(a7)+56)) = a8
q:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = I
	a9 = *(*int32)(unsafe.Add(a, _consts[122]))
	if a9 == I {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	J = Fn4501(m, ba, 8557278, 11)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = bc
r:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = K
	bd = *(*int32)(unsafe.Add(a, _consts[123]))
	if bd == K {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	L = Fn4501(m, be, 8559332, 11)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	bg = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(bf)+56)) = bg
s:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = N
	bh = *(*int32)(unsafe.Add(a, _consts[124]))
	if bh == N {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	O = Fn4501(m, bi, 8557173, 13)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	bk = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(bj)+56)) = bk
t:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = P
	bl = *(*int32)(unsafe.Add(a, _consts[125]))
	if bl == P {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Q = Fn4501(m, bm, 8427056, 5)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = bo
u:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = R
	bp = *(*int32)(unsafe.Add(a, _consts[126]))
	if bp == R {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	S = Fn4501(m, bq, 8427087, 4)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(br)+56)) = bs
v:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = T
	bt = *(*int32)(unsafe.Add(a, _consts[127]))
	if bt == T {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	U = Fn4501(m, bu, 8554971, 8)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	bw = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(bv)+56)) = bw
w:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[127])) = V
	bx = *(*int32)(unsafe.Add(a, _consts[129]))
	if bx == 5379 {
		goto y
	}
z:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if bz == 1 {
		goto A
	}
x:
	m.StepsLeft = b - 1
	Fn316(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
y:
	by = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[129])) = by
	goto z
A:
	m.StepsLeft = b - 1
	Fn4563(m, 12724424)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4563(m, 12724380)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, aU, aV, Z, I, aa, aW, J, aX, ab, aY, K, aZ, ac, a0 int32
	var a1, ad, a2, p, L, a3, N, O, P, ae, a4, af, q, Q, a5, z int32
	var ag, a6, ah, a7, ai, a8, A, a9, aj, ak, R, ba, al, am, j, bb int32
	var an, bc, r, bd, s, S, be, bf, bg, bh, bi, bj, bk, ao, bl, ap int32
	var bm, bn, bo, bp, bq, aq, ar, as, at, B, br, au, av, bs, aw, ax int32
	var C, ay, az, bt, bu, bv, bw, D, bx, by, t, f, aA, u, k, bz int32
	var bA, aB, aC, bB, aD, aE, E, g, h, F, bC, e, bD, v, aF, bE int32
	var bF, T, U, bG, aG, bH, i, bI, bJ, aH, aI, bK, bL, bM, aJ, bN int32
	var bO, bP, bQ, aK, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, aL, aM, V, b5, b6, b7, w, x, l, W, b8, b9, n, o int32
	var c, ca, cb, cc, aN, aO, cd, ce, aP, X, cf, G, aQ, cg, aR, ch int32
	var aS, ci, H, cj, aT, ck, cl, y int32
	var cm int64
	Y = 0
	d = l0 - 72
	if l2 == 18 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if bk != 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		goto y
	}
	ax = aq
z:
	C = *(*int32)(unsafe.Add(a, uint32(ax)))
	if C == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ay != 0 {
		goto A
	}
	D = 1
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) < uint32(bx-7) {
		E = D
		g = D
		h = Y
		F = D
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+40))
	t = 0
	f = by
p:
	if f == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	u = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4992(m, u, 1, 24)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if k == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aC = k + 16
	if u != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aC))) = uint8(bB)
	E = aB
	g = t
	h = f
	F = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	switch l2 - 4 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	if l2 != 19 {
		w = -1
		x = g
		l = h
		goto e
	}
	bC = m.G0
	e = bC - 32
	m.G0 = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bD - 1 {
	case 0, 1:
		goto I
	case 2:
		goto J
	default:
	case 5:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	}
b:
	m.G0 = e + 32
q:
	w = 0
	x = g
	l = h
e:
	W = 0
	if base.B2i32(x == W)|base.B2i32(l == W) == W {
		goto O
	}
P:
	m.StepsLeft = b
	return w
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return 0
j:
	y = 3
	goto d
r:
	y = 2
	goto d
c:
	c = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cb != 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cc == 0 {
		goto Q
	}
t:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN == 3 {
		goto k
	}
	aP = aN
R:
	if aP == 1 {
		goto S
	}
T:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != 0 {
		goto j
	}
k:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o == 0 {
		c = aT
		goto s
	}
	m.StepsLeft = b - 1
	ck = Fn10035(m, d, aT, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = ck
	goto s
l:
	n = s
	o = r
	goto c
w:
	m.StepsLeft = b - 1
	aU = Fn10029(m, d, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto U
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 0 {
		goto V
	}
W:
	aa = 0
	m.StepsLeft = b - 1
	Fn4470(m, aa, 8576524, aa)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return 0
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return 0
X:
	J = l0 - 44
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX == 1 {
		goto Y
	}
	K = I
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aZ == 17 {
		goto m
	}
	ac = l0 - 56
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a0 != 0 {
		goto aa
	}
	ad = 0
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+44))
	p = a2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto m
	}
	if ad != 0 {
		goto ad
	}
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if Q == 0 {
		goto af
	}
	if z == 0 {
		goto ag
	}
ah:
	if a5 != 0 {
		goto ai
	}
	ah = 8
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	if Q != 0 {
		goto ak
	}
	ai = 0
al:
	m.StepsLeft = b - 1
	a8 = Fn5025(m, a7, ai)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		A = 1
		goto n
	}
ag:
	A = 0
n:
	if A != 0 {
		goto j
	}
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	p = a9
	goto ac
V:
	I = *(*int32)(unsafe.Add(a, uint32(Z)))
	if I != 0 {
		goto X
	}
	goto W
m:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto an
	}
ao:
	R = 0
	m.StepsLeft = b - 1
	Fn4470(m, R, 8576524, R)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = R
ap:
	am = 2
	m.StepsLeft = b - 1
	j = Fn10029(m, d, al)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if j == 0 {
		y = am
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an == 3 {
		y = am
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bc == 2 {
		y = 3
		goto d
	}
	r = 0
	switch an {
	case 0:
		goto aq
	default:
	case 2:
		n = j
		o = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == 0 {
		goto ar
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if be != 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bf != 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if bg == bh {
		n = s
		o = r
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn10033(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = bi
	o = 1
	goto c
Y:
	m.StepsLeft = b - 1
	ab = Fn10029(m, d, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ab == 0 {
		goto m
	}
	K = ab
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = base.B2i32(a1 == 3)
	goto ab
ad:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	N = a3 + 16
	if L == N {
		goto as
	}
	if L == 0 {
		goto at
	}
	if N == 0 {
		goto au
	}
	O = L
	P = N
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ae != a4 {
		goto aw
	}
	af = 1
	if ae != 0 {
		O = O + af
		P = P + af
		goto av
	}
	q = 1
f:
	if q == 0 {
		goto am
	}
	goto ae
as:
	q = 1
	goto f
at:
	q = 0
	goto f
au:
	q = 0
	goto f
aw:
	q = 0
	goto f
af:
	ag = 1
	if z == 0 {
		A = ag
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a6 != 0 {
		goto ah
	}
	A = ag
	goto n
ai:
	ah = 12
	goto aj
ak:
	ai = Q + 16
	goto al
an:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		al = ak
		goto ap
	}
	goto ao
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = bd
	o = r
	goto c
ar:
	n = 0
	o = r
	goto c
u:
	aE = 1
	E = aD
	g = aE
	h = Y
	F = aE
	goto h
g:
	aD = 1
	goto u
x:
	m.StepsLeft = b - 1
	ao = Fn10029(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	ap = 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m.StepsLeft = b - 1
	bp = Fn5407(m, bn, bo, ap)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	t = ap
	f = bp
	goto p
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if ar == 0 {
		aD = 1
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if at == 0 {
		goto v
	}
	B = at
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if br == 1 {
		goto ay
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if au != 0 {
		B = au
		goto ax
	}
v:
	av = 0
az:
	m.StepsLeft = b - 1
	Fn6183(m, d, av, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		goto g
	}
	ax = aw
	goto z
ay:
	av = B
	goto az
A:
	az = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.StepsLeft = b - 1
	bv = Fn5407(m, bu, ay, az)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	t = az
	f = bv
	goto p
B:
	aA = 1
	E = aA
	g = t
	h = 0
	F = aA
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	w = -1
	x = t
	l = f
	goto e
D:
	base.MemoryCopy(m, aC, f, u)
	goto E
G:
	m.StepsLeft = b - 1
	Fn4661(m, l1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto q
F:
	m.StepsLeft = b - 1
	Fn4659(m, l1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto q
H:
	V = 0
	if E == V {
		w = V
		x = g
		l = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn4664(m, l1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	w = V
	x = g
	l = h
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, aK, e+16, 19)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == -1 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if b1&254 == 4 {
		goto aC
	}
	aL = 1
	aM = 4
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	goto b
M:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bP
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
K:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if bI <= 57 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
aG:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bL&64 != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = bM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
N:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if aF == 1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF - 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if aG&65280 == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bH + 1
	goto i
aH:
	cm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l1))) = cm
	m.StepsLeft = b - 1
	Fn4974(m, v)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto i
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = 0
	m.StepsLeft = b - 1
	aI = Fn4653(m, i+16, bJ, l1, l1, 1, aH, aH)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	if aI != 0 {
		goto aG
	}
	goto aF
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bY = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456687, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aB
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aL = b3
	aM = b4
	goto aD
O:
	b8 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto P
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 3 {
		aP = aO
		goto R
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce != 0 {
		goto j
	}
	goto k
S:
	X = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X == 0 {
		goto aI
	}
	if G == 0 {
		goto aJ
	}
aK:
	if cf != 0 {
		goto aL
	}
	aR = 8
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(G+aR)))
	if X != 0 {
		goto aN
	}
	aS = 0
aO:
	m.StepsLeft = b - 1
	ci = Fn5025(m, ch, aS)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		H = 1
		goto o
	}
aJ:
	H = 0
o:
	if H == 0 {
		goto k
	}
	goto T
aI:
	aQ = 1
	if G == 0 {
		H = aQ
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cg != 0 {
		goto aK
	}
	H = aQ
	goto o
aL:
	aR = 12
	goto aM
aN:
	aS = X + 16
	goto aO
}
func Fn10155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, cW, d, cX, cY, cZ, c0, c1, bp, c2, N, c3, c4, aw, c5, c6 int32
	var ax, c7, c8, ay, c9, da, bq, db, br, dc, dd, de, bs, df, dg, c int32
	var dh, di, dj, az, O, bt, bu, dk, bv, bw, P, dl, aA, dm, dn, do int32
	var bx, by, dp, s, bz, dq, dr, aB, aC, ds, bA, aD, bB, Q, R, dt int32
	var bC, du, dv, bD, aE, bE, aF, F, dw, S, g, T, dx, dy, G, dz int32
	var dA, w, dB, aG, bF, bG, bH, bI, dC, dD, H, dE, bJ, I, bK, x int32
	var y, e, bL, bM, bN, aH, U, V, aI, bO, aJ, W, X, aK, bP, bQ int32
	var aL, Y, Z, aM, bR, bS, h, n, i, z, dF, aN, aa, ab, aO, bT int32
	var aP, bU, bV, aQ, ac, aR, ad, bW, bX, bY, aS, aT, ae, bZ, aU, b0 int32
	var b1, aV, o, t, dG, dH, b2, dI, dJ, dK, dL, b3, aW, dM, dN, dO int32
	var b4, aX, dP, dQ, b5, b6, b7, p, aY, b8, dR, aZ, dS, b9, dT, a0 int32
	var a1, ca, cb, cc, a2, cd, ce, A, dU, cf, dV, dW, dX, dY, af, dZ int32
	var u, cg, d0, d1, a3, a4, d2, ch, a5, ci, ag, ah, d3, cj, d4, d5 int32
	var ck, a6, cl, a7, ai, aj, j, ak, d6, d7, J, d8, d9, B, ea, a8 int32
	var cm, cn, co, cp, eb, ec, K, ed, cq, L, cr, C, D, f, cs, ct int32
	var cu, a9, al, am, ba, cv, bb, an, ao, bc, cw, cx, bd, ap, aq, be int32
	var cy, cz, k, q, l, E, ee, bf, ar, as, bg, cA, bh, cB, cC, bi int32
	var at, bj, au, cD, cE, cF, bk, bl, av, cG, bm, cH, cI, bn, r, v int32
	var ef, eg, cJ, cK, eh, ei, ej, ek, el, em, en, cL, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, cM, ey, ez, eA, cN, eB, cO, cP, cQ, cR int32
	var cS, cT, cU, cV int32
	_, _, _ = dq, d0, ew
	bo = 0
	cW = m.G0
	d = cW - 32
	m.G0 = d
	if l0 == bo {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, _consts[89]))
	if cY != 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cZ != 0 {
		goto D
	}
	bs = 0
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if bs|base.B2i32(df == 0) != 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn10149(m, l1, l2, dg)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if di != 1 {
		P = bo
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = c + 16
	O = dj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 0
	bu = base.B2i32(O != bt)
	if O == bt {
		P = bu
		goto i
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bv = dk - 9
	if base.B2i32(23 < uint32(bv))|base.B2i32(int32(1)<<(uint(bv)%32)&8388611 == 0) != 0 {
		P = bu
		goto i
	}
	bw = 1
	az = az + bw
	O = O - bw
	goto F
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 280
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l1, l2, c0, d+16)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+6)))
	if c2&4 == 0 {
		ax = bp
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, N, c4, int32(156))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if c5&64 != 0 {
		ax = N
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c6 + 1
	ax = N
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = 0
	m.StepsLeft = b - 1
	Fn3205(m, ax, c7, c8, ay, 2, d, ay, ay)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if da == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	db = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = db - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn4930(m, dc)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
k:
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = de
	goto E
a:
	m.StepsLeft = b
	return
i:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if dl == 1 {
		goto G
	}
	m.StepsLeft = b - 1
	aW = Fn10151(m, l0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if aW == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	dP = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	b5 = 1
	b6 = dQ<<(uint(b5)%32)&8 ^ 24
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	p = dP + b6*(b7-b5)
	aY = b7
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if b8 != 7 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	aZ = Fn4501(m, dR, 8548588, 4)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto c
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if dS != 6 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dT = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if dT != 5 {
		goto c
	}
	a0 = b9 + 16
	a1 = 8609171
	ca = 5
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cb == cc {
		goto L
	}
	ce = cb - cc
M:
	if ce != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(dU) < 2 {
		goto N
	}
	m.StepsLeft = b - 1
	cf = Fn4533(m, A)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 775
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if dW&64 != 0 {
		af = cf
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dX - 1
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	af = dY
l:
	dZ = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(dZ)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cg == 0 {
		goto O
	}
	a3 = cg
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(a4+(d2|a3)<<2)))
	if ch == -1 {
		goto m
	}
	a5 = ch + a4
	ci = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if ci == u {
		a7 = a5
		goto n
	}
	ag = a5
	ah = ci
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.B2i32(ah == 0)|base.B2i32(d3 != a3) != 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cj != d4 {
		goto o
	}
	m.StepsLeft = b - 1
	d5 = Fn10583(m, ah+16, u+16, cj)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		a7 = ag
		goto n
	}
o:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ck == -1 {
		goto m
	}
	a6 = ck + a4
	cl = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if cl != u {
		ag = a6
		ah = cl
		goto Q
	}
	a7 = a6
n:
	ai = a7
R:
	if ai == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if d6&64 != 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	J = Fn4983(m, j, 1, ak, aj&-8+24)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aj + ak
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d9 & -513
	K = J
q:
	*(*int32)(unsafe.Add(a, uint32(ai))) = K
	ed = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = K + ed - cq
	cr = 16
	C = L + cr
	D = c + cr
	f = cq + 1
	if (C^D)&3 != 0 {
		goto S
	}
	cs = 0
	ct = base.B2i32(f != cs)
	if D&3 == cs {
		goto T
	}
	if f == 0 {
		goto U
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cu)
	if cu == 0 {
		goto V
	}
	cS = 17
	a9 = L + cS
	al = f - 1
	am = 0
	ba = c + cS
	if base.B2i32(ba&3 == am)|base.B2i32(al == am) == am {
		goto W
	}
	k = al
	q = ba
	l = a9
	E = base.B2i32(al != am)
f:
	if E == 0 {
		bn = l
		goto r
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ee == 0 {
		goto X
	}
	if uint32(k) < 4 {
		at = k
		bj = q
		au = l
		goto s
	}
	bf = k
	ar = q
	as = l
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	cA = -2139062144
	if (16843008-bg|bg)&cA != cA {
		cD = bf
		cE = ar
		cF = as
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg
	bh = 4
	cB = as + bh
	cC = ar + bh
	bi = bf - bh
	if 3 < uint32(bi) {
		bf = bi
		ar = cC
		as = cB
		goto Y
	}
	at = bi
	bj = cC
	au = cB
s:
	if at == 0 {
		bn = au
		goto r
	}
	cD = at
	cE = bj
	cF = au
Z:
	bk = cD
	bl = cE
	av = cF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cG)
	if cG == 0 {
		goto ab
	}
	bm = 1
	cH = av + bm
	cI = bk - bm
	if cI != 0 {
		bk = cI
		bl = bl + bm
		av = cH
		goto aa
	}
	bn = cH
r:
	r = 0
	v = bn
d:
	if r != 0 {
		goto ac
	}
ad:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ef&64 != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = eg - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		goto b
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	aA = Fn10154(m, l0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if aA == 0 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(dp)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bz == 0 {
		goto af
	}
	aB = bz
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(by)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aC+(ds|aB)<<2)))
	if bA == -1 {
		goto t
	}
	aD = bA + aC
	bB = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bB == s {
		aF = aD
		goto u
	}
	Q = aD
	R = bB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if base.B2i32(R == 0)|base.B2i32(dt != aB) != 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	du = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bC != du {
		goto v
	}
	m.StepsLeft = b - 1
	dv = Fn10583(m, R+16, s+16, bC)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		aF = Q
		goto u
	}
v:
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bD == -1 {
		goto t
	}
	aE = bD + aC
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bE != s {
		Q = aE
		R = bE
		goto ah
	}
	aF = aE
u:
	F = aF
ai:
	if F == 0 {
		goto w
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if dw != 6 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dx&64 != 0 {
		goto x
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if dy != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	G = Fn4983(m, g, 1, T, S&-8+24)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = S + T
	dA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dA & -513
	H = G
y:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	dE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = H + dE - bJ
	bK = 16
	x = I + bK
	y = c + bK
	e = bJ + 1
	if (x^y)&3 != 0 {
		goto aj
	}
	bL = 0
	bM = base.B2i32(e != bL)
	if y&3 == bL {
		goto ak
	}
	if e == 0 {
		goto al
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bN)
	if bN == 0 {
		goto am
	}
	cO = 17
	aH = I + cO
	U = e - 1
	V = 0
	aI = c + cO
	if base.B2i32(aI&3 == V)|base.B2i32(U == V) == V {
		goto an
	}
	h = U
	n = aI
	i = aH
	z = base.B2i32(U != V)
h:
	if z == 0 {
		aV = i
		goto z
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dF == 0 {
		goto ao
	}
	if uint32(h) < 4 {
		ac = h
		aR = n
		ad = i
		goto A
	}
	aN = h
	aa = n
	ab = i
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	bT = -2139062144
	if (16843008-aO|aO)&bT != bT {
		bW = aN
		bX = aa
		bY = ab
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO
	aP = 4
	bU = ab + aP
	bV = aa + aP
	aQ = aN - aP
	if 3 < uint32(aQ) {
		aN = aQ
		aa = bV
		ab = bU
		goto ap
	}
	ac = aQ
	aR = bV
	ad = bU
A:
	if ac == 0 {
		aV = ad
		goto z
	}
	bW = ac
	bX = aR
	bY = ad
aq:
	aS = bW
	aT = bX
	ae = bY
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bZ)
	if bZ == 0 {
		goto as
	}
	aU = 1
	b0 = ae + aU
	b1 = aS - aU
	if b1 != 0 {
		aS = b1
		aT = aT + aU
		ae = b0
		goto ar
	}
	aV = b0
z:
	o = 0
	t = aV
e:
	if o != 0 {
		goto at
	}
au:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dG&64 != 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = dH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 == 0 {
		goto g
	}
	goto b
ae:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dn&64 != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = do - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx == 0 {
		goto g
	}
	goto b
w:
	if P == 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn725(m, aA, 8537581, 5, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	dq = Fn4485(m, s)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = dr
	goto ag
t:
	F = 0
	goto ai
x:
	m.StepsLeft = b - 1
	w = Fn4981(m, 1, T, S&-8+24)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aG = S + T
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aG) < uint32(bF) {
		goto ax
	}
	bG = bF
ay:
	bH = bG + 1
	if bH != 0 {
		goto az
	}
aA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dC&64 != 0 {
		H = w
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dD - 1
	H = w
	goto y
ax:
	bG = aG
	goto ay
az:
	bI = 16
	base.MemoryCopy(m, w+bI, g+bI, bH)
	goto aA
aj:
	ac = e
	aR = y
	ad = x
	goto A
ak:
	h = e
	n = y
	i = x
	z = bM
	goto h
al:
	h = e
	n = y
	i = x
	z = bM
	goto h
am:
	o = e
	t = x
	goto e
an:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bO)
	if bO == 0 {
		o = U
		t = aH
		goto e
	}
	cP = 18
	aJ = I + cP
	W = e - 2
	X = 0
	aK = c + cP
	if base.B2i32(aK&3 == X)|base.B2i32(W == X) != X {
		h = W
		n = aK
		i = aJ
		z = base.B2i32(W != X)
		goto h
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bP)
	if bP == 0 {
		o = W
		t = aJ
		goto e
	}
	bQ = 3
	cQ = 19
	aL = I + cQ
	Y = e - bQ
	Z = 0
	aM = c + cQ
	if base.B2i32(aM&bQ == Z)|base.B2i32(Y == Z) != Z {
		h = Y
		n = aM
		i = aL
		z = base.B2i32(Y != Z)
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bR)
	if bR == 0 {
		o = Y
		t = aL
		goto e
	}
	cR = 20
	bS = e - 4
	h = bS
	n = c + cR
	i = I + cR
	z = base.B2i32(bS != 0)
	goto h
ao:
	o = h
	t = i
	goto e
as:
	o = aS
	t = ae
	goto e
at:
	base.MemoryFill(m, t, int32(0), o)
	goto au
aB:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dK&64 != 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = dL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 == 0 {
		goto g
	}
	goto b
av:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if dI != 0 {
		goto aB
	}
	goto aw
H:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dN&64 != 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = dO - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 == 0 {
		goto g
	}
	goto b
c:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if uint32(cK-1) <= 254 {
		goto aC
	}
	if cK != 256 {
		goto B
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn10345(m, cM, 2, 8583189, cM)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
J:
	if b8 != 0 {
		goto c
	}
	p = 0 - b6 + p
	aY = aY - 1
	goto I
L:
	a2 = 1
	cd = ca - a2
	if cd != 0 {
		a0 = a0 + a2
		a1 = a1 + a2
		ca = cd
		goto K
	}
	ce = 0
	goto M
N:
	af = A
	goto l
O:
	m.StepsLeft = b - 1
	d0 = Fn4485(m, u)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = d1
	goto P
m:
	ai = 0
	goto R
p:
	m.StepsLeft = b - 1
	B = Fn4981(m, 1, ak, aj&-8+24)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a8 = aj + ak
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	cm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(a8) < uint32(cm) {
		goto aD
	}
	cn = cm
aE:
	co = cn + 1
	if co != 0 {
		goto aF
	}
aG:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eb&64 != 0 {
		K = B
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ec - 1
	K = B
	goto q
aD:
	cn = a8
	goto aE
aF:
	cp = 16
	base.MemoryCopy(m, B+cp, j+cp, co)
	goto aG
S:
	at = f
	bj = D
	au = C
	goto s
T:
	k = f
	q = D
	l = C
	E = ct
	goto f
U:
	k = f
	q = D
	l = C
	E = ct
	goto f
V:
	r = f
	v = C
	goto d
W:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cv)
	if cv == 0 {
		r = al
		v = a9
		goto d
	}
	cT = 18
	bb = L + cT
	an = f - 2
	ao = 0
	bc = c + cT
	if base.B2i32(bc&3 == ao)|base.B2i32(an == ao) != ao {
		k = an
		q = bc
		l = bb
		E = base.B2i32(an != ao)
		goto f
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cw)
	if cw == 0 {
		r = an
		v = bb
		goto d
	}
	cx = 3
	cU = 19
	bd = L + cU
	ap = f - cx
	aq = 0
	be = c + cU
	if base.B2i32(be&cx == aq)|base.B2i32(ap == aq) != aq {
		k = ap
		q = be
		l = bd
		E = base.B2i32(ap != aq)
		goto f
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cy)
	if cy == 0 {
		r = ap
		v = bd
		goto d
	}
	cV = 20
	cz = f - 4
	k = cz
	q = c + cV
	l = L + cV
	E = base.B2i32(cz != 0)
	goto f
X:
	r = k
	v = l
	goto d
ab:
	r = bk
	v = av
	goto d
ac:
	base.MemoryFill(m, v, int32(0), r)
	goto ad
B:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ez&64 != 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = eA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto b
	}
	goto g
aC:
	if P == 0 {
		goto aH
	}
C:
	m.StepsLeft = b - 1
	ei = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	em = *(*int32)(unsafe.Add(a, uint32(ek+el<<2-4)))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	cL = Fn10148(m, em, en)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10150(m, l0, cL)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, d, 8530062, 3, cL)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, d, 8537581, 5, c)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, d, 8548588, 4, 8609171)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn721(m, d, 8511524, 5, et)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = b - 1
	ew = Fn4551(m, ev, d)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
aH:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if eh != 0 {
		goto B
	}
	goto C
	goto C
}
func Fn10608(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var z, C, D, d, A, c, aJ, i, aK, k, E, aL, aM, s, R, S int32
	var T, U, V, l, t, F, u, W, X, Y, Z, g, aa, ab, aN, aO int32
	var aP, aQ, G, H, f, b, q, aR, aS, aT, ac, aU, ad, ae, aV, aW int32
	var B, v, n, I, aX, aY, w, af, ag, ah, ai, aj, o, x, J, y int32
	var ak, al, h, am, an, aZ, a0, a1, a2, K, L, j, N, ao, ap, aq int32
	var a3, O, ar, as, r, P, at, au, av, a4, Q, p, a5, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, a6, a7, aH, aI int32
	_, _, _, _, _, _, _ = aL, aO, aS, aV, aX, a0, a6
	if l0 == 0 {
		goto b
	}
	z = l0 - 8
	C = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	D = C & -8
	d = z + D
	if C&1 != 0 {
		f = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aJ = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[134]))
	if aK != c {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[135])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
b:
	m.StepsLeft = e
	return
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto b
	}
	if q&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(f+b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	r = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	at = *(*int32)(unsafe.Add(a, _consts[136]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto n
	}
	if r != 31 {
		goto o
	}
	av = 0
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	Q = j << (uint(av) % 32)
	p = a4
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a5&-8 == j {
		goto r
	}
	aw = p + int32(uint32(Q)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		Q = Q << 1
		p = ax
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 24
	az = p
	aA = 8
s:
	aC = aA
	aD = b
	aE = ay
	aF = az
	aG = b
t:
	*(*int32)(unsafe.Add(a, uint32(aE+b))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aG
	a6 = 29506236
	a7 = *(*int32)(unsafe.Add(a, _consts[138]))
	aH = a7 - 1
	if aH != 0 {
		goto u
	}
	aI = -1
v:
	*(*int32)(unsafe.Add(a, _consts[138])) = aI
	goto b
d:
	if s == 0 {
		f = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
	if aN == c {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c == aQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
y:
	if g == 0 {
		f = i
		b = c
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto A
	}
B:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	f = i
	b = c
	goto a
C:
	g = 0
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	f = i
	b = c
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= 255 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S != 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto C
	}
	U = T
	V = c + 16
H:
	t = U
	u = V
	l = t
	F = u
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if W != 0 {
		t = W
		u = l + 20
		l = t
		F = u
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		t = X
		u = l + 16
		l = t
		F = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto d
E:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto D
	}
	aL = 29506204
	aM = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	f = i
	b = c
	goto a
F:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	g = k
	goto d
G:
	U = S
	V = c + 20
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137]))) = g
	if g != 0 {
		goto z
	}
	aO = 29506208
	aP = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aP & base.I32_rotl(int32(-2), aa)
	f = i
	b = c
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(v+b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ae {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	if aZ == d {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
K:
	if h == 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto c
O:
	h = 0
	goto e
i:
	aR = *(*int32)(unsafe.Add(a, _consts[140]))
	if aR == d {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, _consts[134]))
	if ae == d {
		goto Q
	}
	v = q&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= 255 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto O
	}
	ai = ah
	aj = d + 16
U:
	x = ai
	y = aj
	o = x
	J = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != 0 {
		x = ak
		y = o + 20
		o = x
		J = y
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 0 {
		x = al
		y = o + 16
		o = x
		J = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	aS = 29506216
	aT = *(*int32)(unsafe.Add(a, _consts[141]))
	ac = aT + f
	*(*int32)(unsafe.Add(a, _consts[141])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[134]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = ad
	*(*int32)(unsafe.Add(a, _consts[134])) = ad
	m.StepsLeft = e
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	aV = 29506212
	aW = *(*int32)(unsafe.Add(a, _consts[135]))
	B = aW + f
	*(*int32)(unsafe.Add(a, _consts[135])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
	*(*int32)(unsafe.Add(a, uint32(B+b))) = B
	m.StepsLeft = e
	return
R:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
		goto c
	}
	aX = 29506204
	aY = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
S:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	h = n
	goto e
T:
	ai = ag
	aj = d + 20
	goto U
I:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137]))) = h
	if h != 0 {
		goto L
	}
	a0 = 29506208
	a1 = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = a1 & base.I32_rotl(int32(-2), am)
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
	goto N
k:
	N = j & 248
	ao = N + 29506244
	ap = *(*int32)(unsafe.Add(a, _consts[139]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	O = a3
W:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	m.StepsLeft = e
	return
V:
	*(*int32)(unsafe.Add(a, _consts[139])) = int32(int64(aq) | int64(ap))
	O = ao
	goto W
l:
	ar = base.I32_clz(int32(uint32(j) >> 8))
	as = 1
	r = int32(uint32(j)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
	goto m
r:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aC = 24
	aD = p
	aE = 8
	aF = aB
	aG = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137]))) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 29506508
	aA = 8
	goto s
o:
	av = 25 - int32(uint32(r)>>1)
	goto p
u:
	aI = aH
	goto v
}
func Fn10611(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var d, O, z, i, c, ax, k, B, ay, az, r, P, Q, R, S, T int32
	var C, s, l, t, U, V, W, X, g, Y, Z, aA, aB, aC, aD, D int32
	var E, b, f, u, aE, aF, aG, aa, aH, ab, ac, aI, aJ, A, v, n int32
	var F, aK, aL, w, ad, ae, af, ag, ah, G, x, o, y, ai, aj, h int32
	var ak, al, aM, aN, aO, aP, H, I, j, J, am, an, ao, aQ, K, ap int32
	var aq, q, L, ar, as, at, aR, p, N, aS, au, av, aw int32
	_, _, _, _, _, _ = ay, aB, aF, aI, aK, aN
	d = l0 + l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&1 != 0 {
		b = l0
		f = l1
		goto a
	}
	if O&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + l1
	c = l0 - z
	ax = *(*int32)(unsafe.Add(a, _consts[134]))
	if c != ax {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 3
	if W&X != X {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W & -2
	*(*int32)(unsafe.Add(a, _consts[135])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
c:
	m.StepsLeft = e
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = q << 2
	ar = *(*int32)(unsafe.Add(a, _consts[136]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	p = aR
	N = j << (uint(at) % 32)
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&-8 == j {
		goto r
	}
	au = p + int32(uint32(N)>>29)&4
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		p = av
		N = N << 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(au+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	m.StepsLeft = e
	return
d:
	if r == 0 {
		b = c
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Y << 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	if aA == c {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
u:
	if g == 0 {
		b = c
		f = i
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = g
	b = c
	f = i
	goto a
y:
	g = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	b = c
	f = i
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c != k {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto y
	}
	S = R
	T = c + 16
D:
	s = T
	t = S
	C = s
	l = t
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U != 0 {
		s = l + 20
		t = U
		C = s
		l = t
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V != 0 {
		s = l + 16
		t = V
		C = s
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = l
	goto d
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != B {
		goto z
	}
	ay = 29506204
	az = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	b = c
	f = i
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	g = k
	goto d
C:
	S = Q
	T = c + 20
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137]))) = g
	if g != 0 {
		goto v
	}
	aB = 29506208
	aC = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aC & base.I32_rotl(int32(-2), Y)
	b = c
	f = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = g
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ac {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	if aM == d {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
G:
	if h == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = h
	goto b
K:
	h = 0
	goto e
i:
	aE = *(*int32)(unsafe.Add(a, _consts[140]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	if ac == d {
		goto M
	}
	v = u&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= 255 {
		goto N
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ae != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af == 0 {
		goto K
	}
	ag = af
	ah = d + 16
Q:
	x = ah
	y = ag
	G = x
	o = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ai != 0 {
		x = o + 20
		y = ai
		G = x
		o = y
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aj != 0 {
		x = o + 16
		y = aj
		G = x
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h = o
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	aF = 29506216
	aG = *(*int32)(unsafe.Add(a, _consts[141]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[141])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[134]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = ab
	*(*int32)(unsafe.Add(a, _consts[134])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	aI = 29506212
	aJ = *(*int32)(unsafe.Add(a, _consts[135]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[135])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(b+A))) = A
	m.StepsLeft = e
	return
N:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
		goto b
	}
	aK = 29506204
	aL = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	h = n
	goto e
P:
	ag = ae
	ah = d + 20
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137]))) = h
	if h != 0 {
		goto H
	}
	aN = 29506208
	aO = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aO & base.I32_rotl(int32(-2), ak)
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = h
	goto J
k:
	J = j & 248
	am = J + 29506244
	an = *(*int32)(unsafe.Add(a, _consts[139]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[139])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137]))) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = int32(int64(ar) | int64(as))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 29506508
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	m.StepsLeft = e
	return
o:
	at = 25 - int32(uint32(q)>>1)
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto c
}
