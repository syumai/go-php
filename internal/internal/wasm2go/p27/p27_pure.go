package p27

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p21"
	"math"
	"unsafe"
)

func Fn524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, a3, a4, a5, s, a6, Z, D, a7, aa, a8, t, ab, a9, ac int32
	var u, ba, d, E, e, ad, v, o, bb, ae, af, F, G, ag, ah, bc int32
	var bd, ai, w, aj, x, ak, be, al, am, H, bf, an, bg, ao, bh, bi int32
	var bj, I, bk, bl, p, bm, bn, bo, bp, f, bq, ap, J, br, aq, bs int32
	var ar, bt, bu, bv, K, bw, bx, q, by, bz, bA, bB, h, bC, as, L int32
	var bD, at, bE, au, bF, bG, bH, N, bI, bJ, bK, bL, bM, O, bN, bO int32
	var bP, bQ, bR, bS, av, bT, bU, bV, P, bW, bX, bY, aw, bZ, g, b0 int32
	var l, b1, b2, b3, n, b4, b5, b6, i, b7, Q, b8, b9, ax, ca, cb int32
	var cc, cd, ce, y, cf, cg, ay, ch, ci, cj, az, ck, cl, cm, aA, cn int32
	var co, cp, aB, cq, cr, aC, cs, ct, aD, R, cu, aE, cv, aF, cw, cx int32
	var cy, S, cz, aG, aH, cA, z, aI, aJ, aK, aL, cB, cC, r, j, cD int32
	var cE, aM, T, cF, aN, cG, k, aO, A, cH, aP, aQ, U, V, aR, aS int32
	var cI, cJ, aT, B, aU, C, aV, cK, W, aW, cL, aX, X, cM, aY, cN int32
	var aZ, cO, cP, cQ, Y, cR, cS, cT, cU, a0, cV, cW, cX, cY, cZ, a1 int32
	var c0 int64
	_ = bO
	a2 = m.G0
	c = a2 - 192
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a3 != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = l0 + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z != D {
		goto t
	}
	t = D
u:
	m.StepsLeft = b - 1
	ab = Fn4501(m, t+44, 8524819, 16)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto v
	}
	ac = 0
w:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = s
	E = base.B2i32(ba == 8)
	e = a5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&1 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != o {
		goto x
	}
	al = ad
y:
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != H {
		goto z
	}
	ao = H
A:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	m.StepsLeft = b - 1
	I = Fn793(m, ao, bh, bj, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bl == 6 {
		goto B
	}
	m.StepsLeft = b - 1
	bo = Fn4671(m, I)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = bo
h:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if ap != J {
		goto C
	}
	ar = J
D:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.StepsLeft = b - 1
	K = Fn793(m, ar, bt, bv, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bx == 6 {
		goto E
	}
	m.StepsLeft = b - 1
	bA = Fn4671(m, K)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = bA
i:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if as != L {
		goto F
	}
	au = L
G:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	N = Fn793(m, au, bF, bH, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bJ == 4 {
		goto H
	}
	m.StepsLeft = b - 1
	bL = Fn4660(m, N, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	O = bL
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bN
	m.StepsLeft = b - 1
	bO = Fn3203(m, c+96, c+76)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if bQ != 6 {
		goto J
	}
K:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	if av != bT {
		goto L
	}
M:
	m.StepsLeft = b - 1
	bV = Fn10604(m, f+16, 8721012)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b - 1
	P = Fn4447(m, 0, 8590700, c - -64)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bX&64 != 0 {
		g = P
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = bY - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		g = P
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	g = P
c:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if b0 != 6 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+176))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b1 == 0 {
		goto k
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b2&64 != 0 {
		i = l
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
	i = l
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b7 != 0 {
		goto N
	}
	Q = 8762000
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ca != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	m.StepsLeft = b - 1
	cd = Fn4447(m, 0, 8619187, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	y = cd
Q:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cf&64 != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = cg - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
m:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci&64 != 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	az = cj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cl&64 != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
o:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if co&64 != 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = cp - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Fn4647(m, c+176)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cs | 32
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if aD != R {
		goto R
	}
	aF = R
S:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+104))
	m.StepsLeft = b - 1
	S = Fn793(m, aF, cw, cy, 0, c+160)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aG == 10 {
		goto T
	}
	z = S
	aI = aG
U:
	aJ = aI & 255
	aK = 8
	aL = base.B2i32(aJ == aK)
	if aJ != aK {
		d = z
		E = aL
		e = y
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+4)))
	if cC&32 == 0 {
		d = z
		E = aL
		e = y
		goto f
	}
	r = y
V:
	j = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cD != 8 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM != T {
		goto W
	}
	k = T
X:
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if k != A {
		goto Y
	}
	W = aO
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aW&32 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aW & -33
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if aX != X {
		goto aa
	}
	aZ = X
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+104))
	m.StepsLeft = b - 1
	Y = Fn793(m, aZ, cO, cQ, 0, c+160)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if cS != 10 {
		j = Y
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = cT + 8
	goto q
r:
	m.G0 = c + 192
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	a7 = Fn4717(m, Z, D)
	a = m.M
	b = m.StepsLeft
	if a7&1 != 0 {
		goto ac
	}
	aa = 12621812
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = a8
	goto u
ac:
	aa = 12621688
	goto ad
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a9
	goto w
ae:
	r = e
	goto V
g:
	goto ae
x:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bb&1 != 0 {
		goto af
	}
	ai = v
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(w == o)
	if w == o {
		x = aj
		goto d
	}
	if w != 0 {
		ai = w
		goto ag
	}
	x = aj
d:
	ak = x
ah:
	if ak == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	al = be
	goto y
af:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ae == 0 {
		goto ai
	}
	af = ae + 1
	F = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = af - 1
	ag = 0
	ah = base.B2i32(G != ag)
	if G == ag {
		x = ah
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+F)))
	if bd != o {
		af = G
		F = F + 4
		goto aj
	}
	x = ah
	goto d
ai:
	ak = 0
	goto ah
z:
	m.StepsLeft = b - 1
	bf = Fn4717(m, am, H)
	a = m.M
	b = m.StepsLeft
	if bf&1 != 0 {
		goto ak
	}
	an = 12621812
al:
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bg
	goto A
ak:
	an = 12621688
	goto al
B:
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bm&64 != 0 {
		f = p
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
	f = p
	goto h
C:
	m.StepsLeft = b - 1
	br = Fn4717(m, ap, J)
	a = m.M
	b = m.StepsLeft
	if br&1 != 0 {
		goto am
	}
	aq = 12621812
an:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bs
	goto D
am:
	aq = 12621688
	goto an
E:
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if by&64 != 0 {
		h = q
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bz + 1
	h = q
	goto i
F:
	m.StepsLeft = b - 1
	bD = Fn4717(m, as, L)
	a = m.M
	b = m.StepsLeft
	if bD&1 != 0 {
		goto ao
	}
	at = 12621812
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bE
	goto G
ao:
	at = 12621688
	goto ap
H:
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bK
	goto I
J:
	m.StepsLeft = b - 1
	Fn4647(m, c+176)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	goto K
j:
	g = f
	goto c
L:
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	if av != bU {
		goto j
	}
	goto M
k:
	m.StepsLeft = b - 1
	n = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+26)) = uint8(b5)
	c0 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c0
	b6 = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(b6)
	i = n
	goto l
N:
	Q = 8719905
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = e
	*(*int32)(unsafe.Add(a, uint32(c+52))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+48))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	m.StepsLeft = b - 1
	cb = Fn4447(m, 0, 8619182, c+32)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	y = cb
	goto Q
R:
	m.StepsLeft = b - 1
	cu = Fn4717(m, aD, R)
	a = m.M
	b = m.StepsLeft
	if cu&1 != 0 {
		goto aq
	}
	aE = 12621812
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cv
	goto S
aq:
	aE = 12621688
	goto ar
T:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	z = aH + 8
	aI = cA
	goto U
as:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = r
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cU&64 != 0 {
		goto at
	}
	a0 = 262
au:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = a0
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+120))
	m.StepsLeft = b - 1
	Fn784(m, t, cV, cX, c+144)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cZ&64 != 0 {
		goto av
	}
	a1 = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	goto r
b:
	goto as
W:
	m.StepsLeft = b - 1
	cF = Fn4717(m, aM, T)
	a = m.M
	b = m.StepsLeft
	if cF&1 != 0 {
		goto ax
	}
	aN = 12621812
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	k = cG
	goto X
ax:
	aN = 12621688
	goto ay
Y:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cH&1 != 0 {
		goto az
	}
	aT = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(B == k)
	if B == k {
		C = aU
		goto e
	}
	if B != 0 {
		aT = B
		goto aA
	}
	C = aU
e:
	aV = C
aB:
	if aV == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	W = cK
	goto Z
az:
	aP = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aP == 0 {
		goto aC
	}
	aQ = aP + 1
	U = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = aQ - 1
	aR = 0
	aS = base.B2i32(V != aR)
	if V == aR {
		C = aS
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(A)+288))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+U)))
	if cJ != k {
		aQ = V
		U = U + 4
		goto aD
	}
	C = aS
	goto e
aC:
	aV = 0
	goto aB
aa:
	m.StepsLeft = b - 1
	cM = Fn4717(m, aX, X)
	a = m.M
	b = m.StepsLeft
	if cM&1 != 0 {
		goto aE
	}
	aY = 12621812
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cN
	goto ab
aE:
	aY = 12621688
	goto aF
at:
	a0 = 6
	goto au
av:
	a1 = 6
	goto aw
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ag, b, E, F, s, t, ah, ai, aj, u, ak, G, H, d, e int32
	var I, al, am, an, ao, ap, aq, ar, as, k, at, au, av, aw, ax, l int32
	var J, ay, K, az, aA, aB, aC, aD, f, aE, aF, h, v, aG, aH, L int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, N, O, P, aR, o, aS, aT int32
	var p, n, Q, w, R, S, x, i, aU, g, y, T, aV, aW, z, aX int32
	var U, q, aY, aZ, a0, a1, a2, j, a3, V, a4, W, A, a5, a6, a7 int32
	var a8, X, a9, Y, ba, bb, Z, bc, aa, bd, be, bf, bg, ab, ac, ad int32
	var B, ae, C, af, bh, D, bi, bj, bk int32
	var bl int64
	_, _, _, _, _, _ = ai, al, an, a1, a6, ba
	r = 0
	ag = m.G0
	b = ag - 224
	m.G0 = b
	E = r
	F = -1
	s = r
	t = r
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 1 {
		goto j
	}
	d = s
	e = t
	I = E
k:
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn4468(m)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4469(m)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4455(m)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 224
	m.StepsLeft = c
	return h
a:
	bg = int32(m.ExcTag)
	bl = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bg == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = c
	return 0
e:
	if l3 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if aR == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l3
	o = P
p:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	aS = Fn4981(m, o, 4, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = aS
	p = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == o {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 160 <= uint32(Q-w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	R = 176
	S = Q - n
	if uint32(S) <= uint32(R) {
		goto t
	}
	x = S
u:
	m.StepsLeft = c - 1
	i = Fn4978(m, x)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[10])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + x
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 176
	g = i + 16
v:
	y = 2
	T = p << (uint(y) % 32)
	aV = *(*int32)(unsafe.Add(a, uint32(T+(b+24))))
	base.MemoryCopy(m, g, aV, int32(156))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aW == y {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 0 {
		goto g
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aY&64 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(a0+T))) = g
	p = p + 1
	goto q
c:
	N = 1
	O = b + 24
	P = 1
	goto e
y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aP != 2 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if aQ == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	N = 0
	O = b + 28
	P = 2
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	ah = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(ah)
	ai = 12716144
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	u = b + 32
	*(*int32)(unsafe.Add(a, _consts[9])) = u
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	G = b + 4
	H = 0
	if 0|base.B2i32(G == H) == H {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d = ak
	e = aj
	I = 0
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	goto A
l:
	al = 12715544
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = am | 270436
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, _consts[13])) = l0
	an = 12715493
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ap = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ar&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[15])) = l1
	m.StepsLeft = c - 1
	k = Fn648(m, 2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(ao)
	m.StepsLeft = c - 1
	Fn4749(m, aq)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn602(m, l0)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+128))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	K = ay - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	if J&128 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4930(m, l)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if aA&64 == 0 {
		goto E
	}
F:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+128))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	f = Fn571(m, l2, l4)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+128))
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aG&64 == 0 {
		goto G
	}
H:
	L = *(*int32)(unsafe.Add(a, uint32(h)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	Fn154(m, k)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4930(m, k)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	if aL&64 != 0 {
		goto y
	}
	goto c
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as + 1
	goto C
D:
	m.StepsLeft = c - 1
	Fn10608(m, l)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aB + 1
	goto F
G:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	goto H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	m.StepsLeft = c - 1
	a1 = Fn4539(m, 12717248, f, b+200)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = bc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	if Z&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4930(m, f)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4468(m)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	Fn4469(m)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto m
f:
	if N != 0 {
		goto h
	}
	o = 1
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = o
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 160
	g = w
	goto v
t:
	x = R
	goto u
w:
	z = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if z != 0 {
		goto K
	}
L:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = U
	goto x
K:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	j = Fn4555(m, 12717248, l2)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V != 6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	A = Fn4505(m)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	m.StepsLeft = c - 1
	a6 = Fn4551(m, A, j)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	X = A
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a9&64 != 0 {
		goto O
	}
	Y = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	m.StepsLeft = c - 1
	ba = Fn4551(m, X, b+8)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = a8
	goto N
M:
	if V != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4&64 != 0 {
		goto R
	}
	W = 262
S:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	goto b
R:
	W = 6
	goto S
O:
	Y = 6
	goto P
J:
	m.StepsLeft = c - 1
	Fn10608(m, f)
	a = m.M
	c = m.StepsLeft
	goto b
n:
	ab = int32(bl)
	m.G0 = b
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = b + ac
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if base.B2i32(af == C)|base.B2i32(ae == C) == C {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if D != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn10404(m, B, ad)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if bh == ae {
		goto W
	}
	D = 0
X:
	goto U
W:
	D = af
	goto X
V:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = ad
	F = D
	s = bi
	t = bj
	goto i
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, al, p, a1, q, a2, a3, am, a4, an, ao, ap, a5, a6, r, a7 int32
	var s, a8, t, a9, ba, bb, u, aq, bc, bd, d, be, i, v, bf, w int32
	var bg, x, bh, y, bi, bj, bk, z, ar, bl, bm, bn, A, bo, B, bp int32
	var C, bq, br, bs, D, as, bt, bu, c, at, bv, au, E, av, F, bw int32
	var G, bx, by, aw, bz, ax, ay, az, aA, bA, bB, bC, bD, aB, H, bE int32
	var I, bF, J, bG, bH, bI, K, aC, bJ, bK, aD, j, L, aE, N, bL int32
	var O, bM, bN, aF, bO, aG, aH, aI, aJ, bP, bQ, P, bR, Q, bS, R int32
	var bT, bU, bV, S, aK, bW, bX, bY, bZ, T, b0, U, b1, V, b2, b3 int32
	var b4, W, aL, b5, b6, k, X, aM, b7, Y, b8, e, b9, aN, Z, ca int32
	var aa, cb, cc, aO, cd, aP, aQ, aR, ce, cf, cg, ab, aS, ch, ac, ci int32
	var aT, ad, cj, ae, ck, cl, aU, cm, aV, aW, aX, aY, cn, co, cp, cq int32
	var cr, af, aZ, cs, ag, ct, f, g, cu, cv, cw, h, l, n, cx, cy int32
	var ah, cz, ai, cA, aj, cB, cC, cD, ak, a0, cE, cF, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a9, bi, bq, bx, bG, bM, bT, b2, cb, ck, cu, cB
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = al + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(a1) {
		an = o
		ao = al
		ap = p
		goto f
	}
	q = p
g:
	m.StepsLeft = b - 1
	a2 = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = am
	ao = a4
	ap = q
f:
	a5 = 31520
	*(*uint16)(unsafe.Add(a, uint32(an+ao)+16)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(a8) {
		u = s
		aq = r
		goto i
	}
	t = s
j:
	m.StepsLeft = b - 1
	a9 = Fn5011(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t
	aq = bb
i:
	bc = 10
	*(*uint8)(unsafe.Add(a, uint32(u+aq+15))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = u
	d = l2 + 1
	m.StepsLeft = b - 1
	Fn611(m, l0, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = 0
	v = l1 + 12
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bf) <= uint32(i) {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if at != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&32 != 0 {
		goto o
	}
	aB = au
p:
	if aB&4096 != 0 {
		goto q
	}
r:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto s
	}
	O = j
t:
	m.StepsLeft = b - 1
	bM = Fn5011(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = aF
	aH = O
	aI = bO
u:
	if j != 0 {
		goto v
	}
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aH
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bQ != 0 {
		goto x
	}
y:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b9 == 287 {
		goto A
	}
	if e == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = aT + 3
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cj) {
		aV = aT
		aW = e
		aX = ad
		goto C
	}
	ae = ad
D:
	m.StepsLeft = b - 1
	ck = Fn5011(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cm
	aW = aU
	aX = ae
C:
	aY = aV + aW
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(aY)+18)) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = aX
	m.StepsLeft = b - 1
	Fn610(m, l0, k, l2+2)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn611(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto E
	}
	aZ = 125
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = cs + 1
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(ct) {
		h = ag
		l = af
		n = aZ
		goto c
	}
	f = ag
	g = aZ
b:
	m.StepsLeft = b - 1
	cu = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = f
	l = cw
	n = g
c:
	*(*uint8)(unsafe.Add(a, uint32(h+l+15))) = uint8(n)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = h
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(cy-1) {
		goto F
	}
G:
	i = i + 1
	v = v + 4
	goto k
e:
	q = 2
	goto g
a:
	m.StepsLeft = b
	return
h:
	t = 1
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bh) {
		z = x
		ar = w
		goto I
	}
	y = x
J:
	m.StepsLeft = b - 1
	bi = Fn5011(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	ar = bk
I:
	bl = 10
	*(*uint8)(unsafe.Add(a, uint32(z+ar+15))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = z
	m.StepsLeft = b - 1
	Fn611(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bp) {
		D = B
		as = A
		goto L
	}
	C = B
M:
	m.StepsLeft = b - 1
	bq = Fn5011(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = C
	as = bs
L:
	bt = 125
	*(*uint8)(unsafe.Add(a, uint32(D+as+15))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = D
	m.StepsLeft = b
	return
H:
	y = 1
	goto J
K:
	C = 1
	goto M
m:
	m.StepsLeft = b - 1
	Fn607(m, l0, at, d, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = av + 6
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bw) {
		ax = av
		ay = E
		az = F
		goto O
	}
	G = F
P:
	m.StepsLeft = b - 1
	bx = Fn5011(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = bz
	ay = aw
	az = G
O:
	aA = ax + ay
	bA = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(aA)+20)) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bD
	goto p
N:
	G = 6
	goto P
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bF) {
		K = I
		aC = H
		goto R
	}
	J = I
S:
	m.StepsLeft = b - 1
	bG = Fn5011(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	aC = bI
R:
	bJ = 38
	*(*uint8)(unsafe.Add(a, uint32(K+aC+15))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = K
	goto r
Q:
	J = 1
	goto S
s:
	aE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aE + j
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bL) {
		aG = L
		aH = N
		aI = aE
		goto u
	}
	O = N
	goto t
v:
	aJ = 16
	base.MemoryCopy(m, aG+aI+aJ, aD+aJ, j)
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bR + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(bS) {
		S = Q
		aK = P
		goto U
	}
	R = Q
V:
	m.StepsLeft = b - 1
	bT = Fn5011(m, l0, R, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = R
	aK = bV
U:
	bW = 40
	*(*uint8)(unsafe.Add(a, uint32(S+aK+15))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = S
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn606(m, l0, bY, 0, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(b1) {
		W = U
		aL = T
		goto X
	}
	V = U
Y:
	m.StepsLeft = b - 1
	b2 = Fn5011(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	aL = b4
X:
	b5 = 41
	*(*uint8)(unsafe.Add(a, uint32(W+aL+15))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = W
	goto y
T:
	R = 1
	goto V
W:
	V = 1
	goto Y
d:
	f = 1
	g = 59
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto d
	}
	aM = 59
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b8) <= uint32(Y) {
		f = Y
		g = aM
		goto b
	}
	h = Y
	l = X
	n = aM
	goto c
A:
	if e == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = aN + 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ca) {
		aP = aN
		aQ = e
		aR = Z
		goto aa
	}
	aa = Z
ab:
	m.StepsLeft = b - 1
	cb = Fn5011(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cd
	aQ = aO
	aR = aa
aa:
	*(*int32)(unsafe.Add(a, uint32(aP+aQ)+16)) = 540949792
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn606(m, l0, cf, 0, d)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto d
	}
	aS = 59
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ch + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ci) <= uint32(ac) {
		f = ac
		g = aS
		goto b
	}
	h = ac
	l = ab
	n = aS
	goto c
Z:
	aa = 4
	goto ab
B:
	ae = 3
	goto D
E:
	f = 1
	g = 125
	goto b
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 0 {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = cz + 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(cA) {
		ak = ai
		a0 = ah
		goto ad
	}
	aj = ai
ae:
	m.StepsLeft = b - 1
	cB = Fn5011(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = aj
	a0 = cD
ad:
	cE = 10
	*(*uint8)(unsafe.Add(a, uint32(ak+a0+15))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = ak
	m.StepsLeft = b - 1
	Fn611(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto G
ac:
	aj = 1
	goto ae
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, af, ag, be, e, ah, p, ai, q, bf, r, bg, bh, aj, bi int32
	var ak, al, am, bj, s, an, t, bk, u, bl, bm, ao, bn, ap, aq, ar int32
	var as, bo, bp, bq, v, at, w, br, x, bs, bt, au, bu, av, aw, ax int32
	var bv, ay, y, az, f, z, aA, aB, bw, A, bx, by, g, aC, B, aD int32
	var aE, bz, C, h, D, aF, E, bA, F, bB, bC, aG, bD, aH, aI, aJ int32
	var bE, bF, bG, G, bH, H, bI, I, bJ, bK, bL, aK, J, bM, bN, aL int32
	var K, bO, bP, L, i, d, N, aM, bQ, bR, bS, j, aN, k, aO, bT int32
	var O, aP, P, bU, Q, bV, bW, aQ, bX, aR, aS, aT, bY, bZ, b0, aU int32
	var R, l, aV, aW, b1, S, b2, b3, aX, n, T, aY, aZ, b4, U, o int32
	var V, a0, W, b5, X, b6, b7, a1, b8, a2, a3, a4, b9, Y, a5, Z int32
	var ca, aa, cb, cc, a6, cd, a7, a8, a9, ce, ba, cf, bb, ab, cg, ac int32
	var ch, ad, ci, cj, ck, ae, bc, cl, cm, cn, co, cp int32
	var cq float64
	_, _, _, _, _, _, _, _, _ = bg, bl, bs, bB, bJ, bV, b6, cb, ci
	bd = m.G0
	c = bd - 32
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af == 10 {
		goto c
	}
	e = l1
	ah = af
d:
	switch ah&255 - 2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6, 7, 8:
		goto k
	case 9:
		goto l
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ai + 4
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bf) {
		ak = p
		al = ai
		am = q
		goto n
	}
	r = q
o:
	m.StepsLeft = b - 1
	bg = Fn5011(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = bi
	am = r
n:
	*(*int32)(unsafe.Add(a, uint32(ak+al)+16)) = 1819047278
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = am
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	cq = *(*float64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5013(m, l0, cq, -1, 1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn606(m, l0, cn+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bI) {
		aK = G
		J = H
		goto q
	}
	I = H
r:
	m.StepsLeft = b - 1
	bJ = Fn5011(m, l0, I, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = bL
	J = I
q:
	bM = 91
	*(*uint8)(unsafe.Add(a, uint32(aK+J+15))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = J
	aL = c + 31
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = 1
	i = 0
	d = bP
	N = bO
	aM = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cg + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(ch) {
		ae = ac
		bc = ab
		goto v
	}
	ad = ac
w:
	m.StepsLeft = b - 1
	ci = Fn5011(m, l0, ad, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = ad
	bc = ck
v:
	cl = 93
	*(*uint8)(unsafe.Add(a, uint32(ae+bc+15))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ae
	goto b
i:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn627(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
g:
	ay = c + 31
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y < 0 {
		goto x
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(by)
	g = y
	aC = ay
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aC - 1
	aD = 10
	aE = base.I32_div_u_s(g, aD)
	bz = g - aE*aD | 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bz)
	if 9 < uint32(g) {
		g = aE
		aC = B
		goto y
	}
	C = B
z:
	h = ay - C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto A
	}
	F = h
B:
	m.StepsLeft = b - 1
	bB = Fn5011(m, l0, F, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = F
	aI = aG
	aJ = bD
C:
	if h != 0 {
		goto D
	}
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = aH
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = at + 4
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(br) {
		av = v
		aw = at
		ax = w
		goto G
	}
	x = w
H:
	m.StepsLeft = b - 1
	bs = Fn5011(m, l0, x, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = bu
	ax = x
G:
	*(*int32)(unsafe.Add(a, uint32(av+aw)+16)) = 1702195828
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ax
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = an + 5
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(bk) {
		ap = s
		aq = an
		ar = t
		goto J
	}
	u = t
K:
	m.StepsLeft = b - 1
	bl = Fn5011(m, l0, u, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ao
	aq = bn
	ar = u
J:
	as = ap + aq
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ar
	goto b
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	e = ag + 8
	ah = be
	goto d
m:
	r = 4
	goto o
a:
	m.StepsLeft = b
	return
I:
	u = 5
	goto K
F:
	x = 4
	goto H
x:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(az)
	f = az - y
	z = c + 30
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 10
	aB = base.I32_div_u_s(f, aA)
	bw = f - aB*aA | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bw)
	A = z - 1
	if 9 < uint32(f) {
		f = aB
		z = A
		goto L
	}
	bx = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bx)
	C = A
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aF + h
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(bA) {
		aH = E
		aI = D
		aJ = aF
		goto C
	}
	F = E
	goto B
D:
	base.MemoryCopy(m, aI+aJ+16, C, h)
	goto E
p:
	I = 1
	goto r
t:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bQ&4 != 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bS
	aN = i
	k = bR
	aO = d + 24
N:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bT != 0 {
		goto O
	}
	bb = L
P:
	L = bb
	i = aN
	d = aO
	N = N - 1
	aM = k
	goto s
M:
	j = i
	aN = i + 1
	k = aM
	aO = d + 16
	goto N
O:
	if L&1 == 0 {
		goto Q
	}
R:
	if k != 0 {
		goto S
	}
	if j < 0 {
		goto T
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(b3)
	aX = aL
	n = j
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aX - 1
	aY = 10
	aZ = base.I32_div_u_s(n, aY)
	b4 = n - aZ*aY | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b4)
	if 9 < uint32(n) {
		aX = T
		n = aZ
		goto U
	}
	U = T
V:
	o = aL - U
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto W
	}
	X = o
X:
	m.StepsLeft = b - 1
	b6 = Fn5011(m, l0, X, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = X
	a3 = b8
	a4 = a1
Y:
	if o != 0 {
		goto Z
	}
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = a2
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = a5 + 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ca) {
		a7 = Y
		a8 = a5
		a9 = Z
		goto ad
	}
	aa = Z
ae:
	m.StepsLeft = b - 1
	cb = Fn5011(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = cd
	a9 = aa
ad:
	*(*int32)(unsafe.Add(a, uint32(a7+a8)+16)) = 540949792
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a9
	ba = 0
	m.StepsLeft = b - 1
	Fn625(m, l0, d, ba, l3)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bb = ba
	goto P
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aP + 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(bU) {
		aR = O
		aS = P
		aT = aP
		goto ag
	}
	Q = P
ah:
	m.StepsLeft = b - 1
	bV = Fn5011(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = aQ
	aS = Q
	aT = bX
ag:
	bY = 8236
	*(*uint16)(unsafe.Add(a, uint32(aR+aT)+16)) = uint16(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aS
	goto R
af:
	Q = 2
	goto ah
S:
	m.StepsLeft = b - 1
	Fn627(m, l0, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ab
T:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aU)
	R = c + 30
	l = aU - j
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 10
	aW = base.I32_div_u_s(l, aV)
	b1 = l - aW*aV | 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(b1)
	S = R - 1
	if 9 < uint32(l) {
		R = S
		l = aW
		goto ai
	}
	b2 = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b2)
	U = S
	goto V
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = a0 + o
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(b5) {
		a2 = W
		a3 = a0
		a4 = V
		goto Y
	}
	X = W
	goto X
Z:
	base.MemoryCopy(m, a3+a4+16, U, o)
	goto aa
ac:
	aa = 4
	goto ae
u:
	ad = 1
	goto w
}
func Fn841(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, c, y, z, V, t, W, X, A, B, Y, u, Z, v, aa int32
	var ab, C, ac, ad, D, E, F, G, H, I, J, ae, d, af, w, e int32
	var ag, ah, f, ai, aj, ak, al, g, am, an, h, ao, ap, i, aq, ar int32
	var j, as, at, k, au, av, aw, K, ax, l, ay, az, aA, L, N, aB int32
	var aC, aD, aE, n, aF, aG, O, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, P, aV, aW, aX, aY, aZ, p, a0, a1, Q int32
	var a2, a3, a4, a5, a6, q, a7, a8, R, a9, ba, bb, bc, bd, r, be int32
	var bf, S, bg, bh, bi, bj, bk, s, bl, bm, T, bn, bo, bp, bq, br int32
	var bs int32
	_, _, _, _, _, _, _, _ = aD, aK, aR, aY, a5, bc, bj, bq
	x = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto g
	}
	t = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto h
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn689(m, t, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if B != 0 {
		u = B
		goto d
	}
	G = 9
	H = t
	I = A
	J = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, G, I, 0, J, H)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	d = Fn838(m, u+16, Z, c+7)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if d == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= w {
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aM == 1 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 0 {
		goto r
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q != 0 {
		goto v
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		goto x
	}
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bl&64 != 0 {
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bm + 1
	T = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+164))
	m.StepsLeft = b - 1
	bq = Fn4539(m, bn, bp, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto e
f:
	G = D
	H = E
	I = F
	J = 0
	goto i
g:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, 2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		D = z
		E = x
		F = x
		goto f
	}
b:
	m.StepsLeft = b
	return
d:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if y == 1 {
		goto c
	}
	v = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto B
	}
	C = 2
	m.StepsLeft = b - 1
	ac = Fn696(m, v, c+28, C)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto c
	}
	D = 9
	E = v
	F = C
	goto f
h:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X
	goto d
B:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
k:
	switch w {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn679(m, 2, 8500241, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
J:
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if au&64 != 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&64 != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
G:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
F:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if am&64 != 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ak != 1 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto a
D:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ay&64 == 0 {
		goto Q
	}
	L = K
	N = 6
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	m.StepsLeft = b - 1
	aD = Fn4539(m, L, aC, c+8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto m
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = aA
	N = 262
	goto R
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aF&64 != 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
	O = 262
T:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+132))
	m.StepsLeft = b - 1
	aK = Fn4539(m, aH, aJ, c+8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto o
S:
	O = 6
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+136))
	m.StepsLeft = b - 1
	aR = Fn4539(m, aO, aQ, c+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	P = 262
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	m.StepsLeft = b - 1
	aY = Fn4539(m, aV, aX, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto s
U:
	P = 6
	goto V
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a0&64 != 0 {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1 + 1
	Q = 262
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+148))
	m.StepsLeft = b - 1
	a5 = Fn4539(m, a2, a4, c+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto u
W:
	Q = 6
	goto X
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a7&64 != 0 {
		goto Y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a8 + 1
	R = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+156))
	m.StepsLeft = b - 1
	bc = Fn4539(m, a9, bb, c+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto w
Y:
	R = 6
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if be&64 != 0 {
		goto aa
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
	S = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.StepsLeft = b - 1
	bj = Fn4539(m, bg, bi, c+8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto y
aa:
	S = 6
	goto ab
z:
	T = 6
	goto A
}
func Fn1456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, X, n, l, z, Y, u, Z, A, B, aa, ab, ac, C, g, ad int32
	var ae, o, af, ag, D, ah, h, c, ai, aj, ak, al, am, an, E, ao int32
	var ap, aq, F, ar, as, at, p, au, av, G, aw, i, d, ax, ay, az int32
	var aA, aB, aC, aD, H, aE, aF, aG, I, aH, aI, aJ, q, aK, aL, J int32
	var aM, j, e, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, L, aW, aX int32
	var N, aY, v, aZ, w, r, s, a0, O, a1, a2, a3, P, a4, x, a5 int32
	var a6, a7, t, a8, a9, Q, ba, k, f, bb, bc, bd, be, bf, bg, R int32
	var bh, bi, bj, S, bk, bl, T, U, V, W, bm int32
	var bn, bo, bp, bq, br, bs, bt int64
	_, _, _, _ = ak, aA, aP, bd
	y = 0
	X = m.G0
	n = X - 16
	m.G0 = n
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto q
	}
	u = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 4 {
		goto r
	}
	B = 1
	m.StepsLeft = b - 1
	aa = Fn696(m, u, n+12, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		T = u
		U = 9
		V = B
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	C = ac
s:
	g = l0 - -64
	switch C - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8418895, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return
h:
	W = 0
	m.StepsLeft = b - 1
	Fn672(m, U, V, W, W, T)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
q:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, 2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		T = y
		U = z
		V = y
		goto h
	}
a:
	m.StepsLeft = b
	return
r:
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	C = A
	goto s
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if l != 2 {
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a7 == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	Q = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	k = Q
i:
	m.StepsLeft = b - 1
	f = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bc)
	bs = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	m.StepsLeft = b - 1
	bd = Fn319(m, f, k, 64)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bf&64 != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	R = bg - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bi&64 != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	goto b
u:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aX != 0 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if w != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
d:
	if l != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, 12628616)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 == 1 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, _consts[25])) = P
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, _consts[27])) = a4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	if P&65280 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	goto b
w:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if l != 2 {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ == 6 {
		goto C
	}
	m.StepsLeft = b - 1
	J = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	j = J
k:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aO)
	bq = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(e)+22)) = br
	m.StepsLeft = b - 1
	aP = Fn319(m, e, j, 64)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aR&64 != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aU&64 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	L = aV - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	goto b
v:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if l != 2 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 6 {
		goto D
	}
	m.StepsLeft = b - 1
	G = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	i = G
m:
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ay)
	bp = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = az
	m.StepsLeft = b - 1
	aA = Fn319(m, d, i, 64)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aF&64 != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	I = aG - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto b
t:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if l != 2 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 6 {
		goto E
	}
	m.StepsLeft = b - 1
	D = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	h = D
o:
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aj)
	bn = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = bo
	m.StepsLeft = b - 1
	ak = Fn319(m, c, h, 64)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	F = aq - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	goto b
E:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if af&64 != 0 {
		h = o
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	h = o
	goto o
D:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if au&64 != 0 {
		i = p
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	i = p
	goto m
C:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aK&64 != 0 {
		j = q
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
	j = q
	goto k
z:
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	aY = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aY
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if N&65280 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	goto d
A:
	m.StepsLeft = b - 1
	r = Fn10596(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	O = s + 16
	if r != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r+O))) = uint8(a1)
	goto d
F:
	base.MemoryCopy(m, O, w, r)
	goto G
B:
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	goto b
y:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a8&64 != 0 {
		k = t
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	k = t
	goto i
}
func Fn1651(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, aQ, h, Y, Z, aR, I, aS, aT, aa, ab, aU, D, f, J, aV int32
	var aW, ac, aX, aY, ad, ae, af, ag, ah, ai, aj, aZ, a0, K, d, a1 int32
	var ak, a2, a3, al, am, E, L, an, N, O, i, P, Q, ao, ap, aq int32
	var ar, R, as, t, F, u, a4, at, j, au, v, av, a5, aw, k, S int32
	var ax, l, ay, a6, az, aA, G, w, n, c, aB, T, aC, aD, aE, aF int32
	var x, a7, aG, aH, o, y, z, p, aI, aJ, U, a8, V, A, a9, aK int32
	var H, g, B, ba, aL, aM, e, W, aN, bb, q, bc, C, X, bd, r int32
	var aO, aP, be, bf int32
	s = 0
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = s
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(Y-3) <= 4294967293 {
		goto m
	}
	I = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aS == 6 {
		goto n
	}
	aa = 1
	m.StepsLeft = a - 1
	ab = Fn689(m, I, aa)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ab != 0 {
		D = ab
		goto h
	}
	ad = I
	ae = aa
	af = 4
o:
	ag = 9
	ah = ad
	ai = af
	aj = ae
p:
	m.StepsLeft = a - 1
	Fn672(m, ag, aj, 0, ai, ah)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
i:
	m.G0 = h + 16
	m.StepsLeft = a
	return
c:
	if f == 0 {
		goto q
	}
	K = D + 16
	m.StepsLeft = a - 1
	d = Fn4978(m, f+1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	ak = d + f
	a2 = 0
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if uint32((a3+32)&255) < 27 {
		goto r
	}
	al = 1
s:
	am = 1
	E = f - am
	L = 0
	an = al
	N = K
	O = ak - am
	i = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if an != 2 {
		goto u
	}
	k = L
	S = N
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = S + 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	ay = 32
	if base.B2i32(uint32((l+ay)&255) < 27)|base.B2i32(l == 9)|base.B2i32(l == ay) == 0 {
		goto w
	}
	if uint32(E) <= uint32(k) {
		goto d
	}
x:
	k = k + 1
	S = ax
	goto v
m:
	Z = 1
	m.StepsLeft = a - 1
	Fn671(m, Z, 2)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		ag = Z
		ah = s
		ai = s
		aj = s
		goto p
	}
b:
	m.StepsLeft = a
	return
h:
	f = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if Y == 1 {
		goto c
	}
	J = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aV == 4 {
		goto y
	}
	ac = 2
	m.StepsLeft = a - 1
	aX = Fn696(m, J, h+12, ac)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		goto c
	}
	ad = J
	ae = ac
	af = 0
	goto o
n:
	aT = *(*int32)(unsafe.Add(b, uint32(I)))
	D = aT
	goto h
y:
	aW = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aW
	goto c
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	a0 = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = a0
	goto i
r:
	al = 2
	goto s
z:
	m.StepsLeft = a - 1
	x = Fn4978(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(x))) = 94489280513
	aG = x + 16
	aH = f
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	y = aH - 1
	z = 0
	p = y
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto C
	}
	if p != 0 {
		goto j
	}
	H = z
	g = 0
e:
	if base.B2i32(H != o)|base.B2i32(o < 0) != 0 {
		e = g
		goto f
	}
	B = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == o {
		e = g
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(B+(g+d)))))
	aL = ba - 9
	if int32(1)<<(uint(aL)%32)&8388627 != 0 {
		goto E
	}
	aM = 0
F:
	if aM == 0 {
		goto G
	}
	e = B + g
f:
	W = e + d
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if base.B2i32(aN != 32)&base.B2i32(aN != 9) == 0 {
		goto H
	}
I:
	q = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) < uint32(q) {
		goto K
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(q+d))))
	switch bc - 10 {
	case 0, 3:
		goto L
	default:
	}
K:
	C = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = C + aG
	if uint32(C+q) <= uint32(y) {
		goto N
	}
	r = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = r + X
	if uint32(y) < uint32(r+e) {
		goto P
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(r+W))))
	switch aP - 10 {
	case 0, 3:
		goto Q
	default:
	}
P:
	if e != 0 {
		aG = aO
		aH = e
		goto A
	}
	be = 0
	*(*uint8)(unsafe.Add(b, uint32(r+X))) = uint8(be)
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	goto i
k:
	if uint32(T) < uint32(E) {
		L = T
		an = aF
		N = aC
		O = aD
		i = aE
		goto t
	}
	goto z
u:
	P = L
	Q = N + 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 1
	ap = Q + ao
	aq = P + ao
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if base.B2i32(ar == 10)|base.B2i32(228 < uint32((ar+5)&255)) != 0 {
		goto S
	}
	if uint32(P) < uint32(E) {
		P = aq
		Q = ap
		goto R
	}
S:
	R = aq - 1
	if uint32(i) < uint32(R) {
		goto T
	}
	as = R
U:
	t = R
	F = ap - 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if base.B2i32(u == 9)|base.B2i32(u == 32) != 0 {
		goto W
	}
	if uint32(u-33) <= 93 {
		goto X
	}
	at = 1
Y:
	if base.B2i32(at == 0) == 0 {
		j = t
		goto l
	}
	switch u - 45 {
	case 0, 2:
		j = t
		goto l
	default:
	}
W:
	if uint32(i) < uint32(t) {
		goto Z
	}
	j = as
l:
	au = 1
	v = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = v + O
	if uint32(i+au) <= uint32(j+v+1) {
		goto ab
	}
	T = j
	aC = F
	aD = av
	aE = j + au
	aF = 2
	goto k
T:
	as = i
	goto U
Z:
	aw = 1
	t = t - aw
	F = F - aw
	goto V
X:
	m.StepsLeft = a - 1
	a4 = Fn10485(m, u)
	b = m.M
	a = m.StepsLeft
	at = a4
	goto Y
ab:
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(v+(j+K)))))
	*(*uint8)(unsafe.Add(b, uint32(av))) = uint8(a5)
	v = v - 1
	goto aa
ac:
	aA = k + 1
	G = i + 16
	w = O
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) < uint32(G-15) {
		goto ae
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(G+D))))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(n)
	switch n - 91 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	switch n - 40 {
	case 0:
		c = 41
		goto a
	case 1:
		goto ai
	default:
	}
	switch n - 60 {
	case 0:
		goto aj
	case 1:
		goto g
	case 2:
		goto ak
	default:
	}
	switch n - 123 {
	case 0:
		goto al
	case 1:
		goto g
	case 2:
		goto am
	default:
	}
	if n != 47 {
		goto g
	}
	c = 92
a:
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(c)
g:
	aB = 1
	G = G + aB
	w = w - aB
	goto ad
d:
	goto ac
w:
	if uint32(l-33) <= 93 {
		goto an
	}
	az = 1
ao:
	if base.B2i32(base.B2i32(az == 0) == 0)&base.B2i32(l != 10) != 0 {
		goto d
	}
	if uint32(k) < uint32(E) {
		goto x
	}
	goto d
an:
	m.StepsLeft = a - 1
	a6 = Fn10485(m, l)
	b = m.M
	a = m.StepsLeft
	az = a6
	goto ao
ae:
	T = k
	aC = S
	aD = w
	aE = aA
	aF = 1
	goto k
ag:
	c = 47
	goto a
ak:
	c = 60
	goto a
aj:
	c = 62
	goto a
am:
	c = 123
	goto a
al:
	c = 125
	goto a
ah:
	c = 91
	goto a
af:
	c = 93
	goto a
ai:
	c = 40
	goto a
ap:
	V = aJ
	A = U
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto ar
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(A+d-1))))
	switch a9 - 10 {
	case 0, 3:
		goto as
	default:
		H = V
		g = A
		goto e
	}
j:
	aI = 1
	aJ = z + aI
	U = p - aI
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(U+d))))
	switch a8 - 10 {
	case 0, 3:
		goto ap
	default:
		z = aJ
		p = U
		goto B
	}
C:
	if o <= 0 {
		e = p
		goto f
	}
	if base.B2i32(p == 0)|base.B2i32(o <= z) != 0 {
		H = z
		g = p
		goto e
	}
	goto j
ar:
	H = y
	g = 0
	goto e
as:
	aK = 1
	V = V + aK
	A = A - aK
	goto aq
E:
	aM = base.B2i32(uint32(aL) <= 23)
	goto F
G:
	B = B + 1
	goto D
H:
	bb = 10
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(bb)
	goto I
L:
	q = q + 1
	goto J
N:
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(C+(q+d)))))
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(bd)
	C = C + 1
	goto M
Q:
	*(*uint8)(unsafe.Add(b, uint32(aO))) = uint8(aP)
	r = r + 1
	goto O
}
func Fn1682(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, e, ac, aL, aM, K, aN, ad, aO, L, aP, ae, aQ, p, i int32
	var aR, N, q, aS, af, ag, O, P, ah, ai, aT, aU, aj, r, ak, s int32
	var al, aV, Q, aW, am, aX, aY, R, aZ, an, a0, t, a1, a2, u, a3 int32
	var a4, a5, v, a6, a7, ao, a8, w, a9, ba, bb, x, bc, bd, ap, aq int32
	var y, z, A, B, C, be int32
	var bf, S, c, bg, T, d, bh, bi, f, U, ar, D, as, at, E, bj float64
	var bk, g, V, au, F, av, aw, n, bl, bm, h, W, ax, G, ay, az float64
	var H, bn, bo, j, X, aA, I, aB, aC, aD, aE, o float64
	var bp, Y, bq, Z, aa, br, bs, ab, k, bt, aF, bu, aG, J, aH, bv int64
	var aI, bw, bx, aJ int64
	l = 0
	aK = m.G0
	e = aK - 32
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac&-2 != 2 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 5 {
		goto m
	}
	ad = 1
	m.StepsLeft = b - 1
	S = Fn699(m, K, ad)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if base.F64_ne(S, S) != 0 {
		ap = K
		aq = ad
		goto h
	}
	c = S
n:
	L = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 5 {
		goto o
	}
	ae = 2
	m.StepsLeft = b - 1
	T = Fn699(m, L, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if base.F64_ne(T, T) != 0 {
		ap = L
		aq = ae
		goto h
	}
	d = T
p:
	if ac == 2 {
		goto q
	}
	p = l0 + 80
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR != 8 {
		R = i
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		Q = N
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if q == i {
		Q = N
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aS&1 != 0 {
		goto r
	}
	aj = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(r == i)
	if r == i {
		s = ak
		goto e
	}
	if r != 0 {
		aj = r
		goto s
	}
	s = ak
e:
	al = s
t:
	if al == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = aV
j:
	aW = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	am = aW
v:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807) < 9218868437227405312 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn672(m, C, A, B, y, z)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		y = 0
		z = l
		A = l
		B = l
		C = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	y = 20
	z = ap
	A = aq
	B = l
	C = 9
	goto c
m:
	bf = *(*float64)(unsafe.Add(a, uint32(K)))
	c = bf
	goto n
o:
	bg = *(*float64)(unsafe.Add(a, uint32(L)))
	d = bg
	goto p
w:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto x
	}
	t = aM - 16
	switch am - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		goto b
	}
i:
	if R == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	an = 3
	y = 0
	z = p
	A = an
	B = aZ + 16
	C = an
	goto c
u:
	aY = *(*int32)(unsafe.Add(a, _consts[38]))
	R = aY
	goto i
q:
	am = 1
	goto v
r:
	af = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if af == 0 {
		goto D
	}
	ag = af + 1
	O = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ag - 1
	ah = 0
	ai = base.B2i32(P != ah)
	if P == ah {
		s = ai
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+O)))
	if aU != i {
		ag = P
		O = O + 4
		goto E
	}
	s = ai
	goto e
D:
	al = 0
	goto t
C:
	y = 18
	z = p
	A = 3
	B = l
	C = 9
	goto c
x:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
B:
	if base.F64_ge(c, d) != 0 {
		goto F
	}
	bv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bv
	bb = m.G0
	x = bb - 16
	m.G0 = x
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bo = Fn10525(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(d, bo)
H:
	X = base.F64_div(d, j)
	aA = base.F64_div(c, j)
	I = base.F64_sub(X, aA)
	aB = base.F64_ceil(I)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto I
	}
	aC = base.F64_sub(X, base.F64_add(aA, I))
J:
	aI = base.I64_trunc_sat_f64_u(aB) + base.I64_extend_i32_u(base.F64_eq(I, aB)&base.F64_gt(aC, float64(0)))
	if base.B2i32(uint64(aI) < 2)|base.F64_ge(c, d) != 0 {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto k
	}
	bw = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	m.StepsLeft = b - 1
	bx = Fn1692(m, x+8, aI-2)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aJ = bx + 1
	aD = base.F64_mul(j, base.F64_convert_i64_u(aJ&3))
	aE = base.F64_mul(j, base.F64_convert_i64_u(int64(uint64(aJ)>>2)))
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto K
	}
	o = base.F64_add(aD, base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), aE), float64(4)))
k:
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	if base.F64_eq(o, o) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8687713, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
A:
	if base.F64_ge(c, d) != 0 {
		goto L
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	ao = 16
	a8 = m.G0
	w = a8 - ao
	m.G0 = w
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bm = Fn10525(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(d, bm)
N:
	W = base.F64_div(d, h)
	ax = base.F64_div(c, h)
	G = base.F64_sub(W, ax)
	ay = base.F64_ceil(G)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto O
	}
	az = base.F64_sub(W, base.F64_add(ax, G))
P:
	aF = base.I64_trunc_sat_f64_u(ay) + base.I64_extend_i32_u(base.F64_eq(G, ay)&base.F64_gt(az, float64(0)))
	if base.B2i32(aF == 0)|base.F64_ge(c, d) != 0 {
		H = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e+ao)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bu
	aG = aF - 1
	m.StepsLeft = b - 1
	J = Fn1692(m, w+8, aG)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Q
	}
	if J == aG {
		H = d
		goto f
	}
	aH = J + 1
	H = base.F64_add(base.F64_mul(h, base.F64_convert_i64_u(aH&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(aH)>>2)))), float64(4)))
f:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = H
	goto b
z:
	if base.F64_gt(c, d) != 0 {
		goto R
	}
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	a5 = m.G0
	v = a5 - 16
	m.G0 = v
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bk = Fn10525(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(d, bk)
T:
	if base.F64_gt(c, d) != 0 {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bs
	V = base.F64_div(d, g)
	au = base.F64_div(c, g)
	F = base.F64_sub(V, au)
	av = base.F64_ceil(F)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto U
	}
	aw = base.F64_sub(V, base.F64_add(au, F))
V:
	ab = base.I64_trunc_sat_f64_u(av) + base.I64_extend_i32_u(base.F64_eq(F, av)&base.F64_gt(aw, float64(0)))
	m.StepsLeft = b - 1
	k = Fn1692(m, v+8, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto W
	}
	if k == ab {
		n = d
		goto d
	}
	n = base.F64_add(base.F64_mul(g, base.F64_convert_i64_u(k&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)))
d:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	goto b
y:
	if base.F64_ge(c, d) != 0 {
		goto X
	}
	bp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bp
	a2 = m.G0
	u = a2 - 16
	m.G0 = u
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bi = Fn10525(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(d, bi)
Z:
	U = base.F64_div(d, f)
	ar = base.F64_div(c, f)
	D = base.F64_sub(U, ar)
	as = base.F64_ceil(D)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto aa
	}
	at = base.F64_sub(U, base.F64_add(ar, D))
ab:
	Y = base.I64_trunc_sat_f64_u(as) + base.I64_extend_i32_u(base.F64_eq(D, as)&base.F64_gt(at, float64(0)))
	if base.B2i32(Y == 0)|base.F64_ge(c, d) != 0 {
		E = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bq
	m.StepsLeft = b - 1
	Z = Fn1692(m, u+8, Y-1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto ac
	}
	E = base.F64_add(base.F64_mul(f, base.F64_convert_i64_u(Z&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(Z)>>2)))), float64(4)))
g:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = E
	goto b
X:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8690944, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	bh = Fn10525(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(bh, c)
	goto Z
aa:
	at = base.F64_sub(base.F64_div(base.F64_neg(c), f), base.F64_sub(D, U))
	goto ab
ac:
	aa = Z + 1
	if aa == Y {
		E = c
		goto g
	}
	E = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(aa)>>2)))), float64(4)), base.F64_mul(f, base.F64_convert_i64_u(aa&3)))
	goto g
R:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8690892, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	bj = Fn10525(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(bj, c)
	goto T
U:
	aw = base.F64_sub(base.F64_div(base.F64_neg(c), g), base.F64_sub(F, V))
	goto V
W:
	if k == ab {
		n = c
		goto d
	}
	n = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)), base.F64_mul(g, base.F64_convert_i64_u(k&3)))
	goto d
L:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8690944, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	bl = Fn10525(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(bl, c)
	goto N
O:
	az = base.F64_sub(base.F64_div(base.F64_neg(c), h), base.F64_sub(G, W))
	goto P
Q:
	H = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(J)>>2)))), float64(4)), base.F64_mul(h, base.F64_convert_i64_u(J&3)))
	goto f
F:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8690944, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	bn = Fn10525(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(bn, c)
	goto H
I:
	aC = base.F64_sub(base.F64_div(base.F64_neg(c), j), base.F64_sub(I, X))
	goto J
K:
	o = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), aE), float64(4)), aD)
	goto k
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, aZ, af, a0, c, a1, ag, ah, ai, a2, u, aj, ak, a3 int32
	var e, v, C, al, a4, a5, a6, am, l, an, ao, D, ap, a7, aq, ar int32
	var as, a8, a9, ba, bb, p, E, F, bc, at, w, f, au, G, bd, be int32
	var bf, av, j, aw, ax, bg, bh, bi, bj, bk, g, H, ay, x, bl, bm int32
	var bn, az, n, aA, aB, aC, bo, bp, q, r, bq, br, I, bs, aD, J int32
	var K, L, aE, aF, aG, N, aH, O, bt, bu, bv, d, P, aI, y, bw int32
	var bx, by, aJ, o, aK, aL, z, bz, bA, s, t, bB, bC, Q, bD, aM int32
	var R, S, T, aN, aO, aP, U, aQ, V, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aR, aS, h, A, W, bO, bP, bQ, k, aT, aU, aV, X int32
	var aW, bR, aX, aY, bS, bT, bU, bV, Y, Z, aa, ab, bW, B, bX, ac int32
	var bY, bZ, b0, b1 float64
	i = 0
	ad = 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae&-2 != ad {
		goto u
	}
	af = 9
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 != 7 {
		goto v
	}
	c = l0 + 48
	if ae == 2 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - 2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
	ag = 3
	ah = l0 + 80
	m.StepsLeft = b - 1
	ai = Fn693(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	switch ai {
	case 0:
		goto i
	default:
	case 2:
		Y = af
		Z = ah
		aa = ai
		ab = ag
		goto j
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 4 {
		goto x
	}
	e = ak
	v = 0
	C = aj
	al = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if a4&4 != 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = a6
	l = a5
	an = v
	ao = e + 24
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 0 {
		goto k
	}
	if D == 10 {
		goto B
	}
	aq = e
	ar = D
C:
	as = ar & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != a8 {
		goto k
	}
	if 4 <= uint32(as) {
		goto D
	}
E:
	if l2 == 0 {
		goto e
	}
	if l != 0 {
		goto F
	}
	ac = am
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
m:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bX + 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn672(m, Y, ab, 0, aa, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		Y = 1
		Z = i
		aa = i
		ab = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
v:
	Y = af
	Z = l0 - -64
	aa = 6
	ab = ad
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
x:
	aR = 0
	aS = aR
	h = ak
	A = aR
	W = aj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bO&4 != 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = bP
	aT = bQ
	aU = A
	aV = h + 24
I:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X == 0 {
		goto n
	}
	if X == 10 {
		goto J
	}
	aX = h
	aY = X
K:
	if aY&255 != 4 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != bT {
		goto n
	}
	if l2 == 0 {
		goto e
	}
	if k != 0 {
		goto L
	}
	ac = aT
	goto q
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	d = F
	P = E
	aI = i
	y = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bw&4 != 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = by
	o = bx
	aK = y
	aL = d + 24
Q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bz - 4 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
o:
	m.StepsLeft = b - 1
	bG = Fn4702(m, c, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto c
	}
b:
	d = aL
	P = P - 1
	aI = o
	y = aK
	goto O
z:
	am = v
	l = al
	an = v + 1
	ao = e + 16
	goto A
k:
	e = ao
	v = an
	C = C - 1
	al = l
	goto y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = a7
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn4708(m, c, aq)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto k
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bb&64 != 0 {
		goto f
	}
	B = l
	goto m
r:
	if l2 == 0 {
		goto e
	}
	if j != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	m.StepsLeft = b
	return
N:
	g = F
	H = E
	ay = i
	x = i
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bl&4 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = bn
	n = bm
	aA = x
	aB = g + 24
X:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC != 6 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == r {
		goto g
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if bq <= 57 {
		goto Z
	}
aa:
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if I != bs {
		goto h
	}
	aD = 16
	J = 0
	if I == J {
		O = J
		goto s
	}
	K = q + aD
	L = r + aD
	aE = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == aG {
		goto ac
	}
	O = aF - aG
s:
	if O == 0 {
		goto g
	}
h:
	g = aB
	H = H - 1
	ay = n
	x = aA
	goto V
M:
	at = 0
	w = at
	f = F
	au = at
	G = E
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bd&4 != 0 {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = bf
	j = be
	aw = w
	ax = f + 24
af:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bg {
	case 0:
		goto p
	default:
	case 4:
		goto ag
	}
	m.StepsLeft = b - 1
	bh = Fn4702(m, c, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto p
	}
	goto r
ae:
	av = w
	j = au
	aw = w + 1
	ax = f + 16
	goto af
p:
	w = aw
	f = ax
	au = j
	G = G - 1
	goto ad
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == bk {
		goto r
	}
	goto p
W:
	az = x
	n = ay
	aA = x + 1
	aB = g + 16
	goto X
g:
	if l2 == 0 {
		goto e
	}
	if n != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	m.StepsLeft = b
	return
Y:
	if aC == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn4702(m, c, g)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto h
	}
	goto g
ai:
	m.StepsLeft = b - 1
	bt = Fn4733(m, q, r)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto h
	}
	goto g
Z:
	br = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if br < 58 {
		goto ai
	}
	goto aa
ac:
	N = 1
	aH = aE - N
	if aH != 0 {
		K = K + N
		L = L + N
		aE = aH
		goto ab
	}
	O = J
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&64 != 0 {
		goto f
	}
	B = n
	goto m
aj:
	if l2 == 0 {
		goto e
	}
	if o != 0 {
		goto ak
	}
	ac = aJ
	goto q
P:
	aJ = y
	o = aI
	aK = y + 1
	aL = d + 16
	goto Q
c:
	goto aj
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ == bK {
		goto c
	}
	goto b
am:
	b1 = *(*float64)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(b1, base.F64_convert_i32_s(bI)) != 0 {
		goto b
	}
	goto c
T:
	if z != 6 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == t {
		goto c
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bB <= 57 {
		goto an
	}
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q != bD {
		goto b
	}
	aM = 16
	R = 0
	if Q == R {
		V = R
		goto t
	}
	S = s + aM
	T = t + aM
	aN = Q
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == aP {
		goto aq
	}
	V = aO - aP
t:
	if V == 0 {
		goto c
	}
	goto b
S:
	switch z - 4 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto o
	}
R:
	switch z - 4 {
	case 0:
		goto al
	case 1:
		goto am
	default:
		goto o
	}
ar:
	b0 = *(*float64)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(b0, base.F64_convert_i32_s(bA)) != 0 {
		goto c
	}
	goto b
as:
	bY = *(*float64)(unsafe.Add(a, uint32(c)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bY, bZ) != 0 {
		goto c
	}
	goto b
at:
	m.StepsLeft = b - 1
	bE = Fn4733(m, s, t)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
	goto b
an:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bC < 58 {
		goto at
	}
	goto ao
aq:
	U = 1
	aQ = aN - U
	if aQ != 0 {
		S = S + U
		T = T + U
		aN = aQ
		goto ap
	}
	V = R
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bL&64 != 0 {
		goto f
	}
	B = o
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bM&64 != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bN + 1
	goto l
H:
	k = aS
	aT = A
	aU = A + 1
	aV = h + 16
	goto I
n:
	aS = k
	h = aV
	A = aU
	W = W - 1
	goto G
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	aX = aW + 8
	aY = bR
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bU&64 != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bV + 1
	goto l
}
func Fn1822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, c, al, aR, am, aS, H, d, aT, an, aU, ao, aV, aW, aX int32
	var I, ap, J, aY, aq, aZ, a0, a1, ar, a2, r, K, as, a3, a4, a5 int32
	var e, a6, at, a7, a8, j, s, Q, t, au, a9, u, ba, av, bb, bc int32
	var aw, ax, bd, be, v, w, R, S, T, bf, L, ay, x, bg, U, V int32
	var az, aA, k, N, bh, bi, aB, l, bj, y, n, aC, bk, bl, bm, f int32
	var bn, aD, bo, bp, z, W, o, g, aE, bq, aF, br, bs, X, bt, bu int32
	var Y, Z, bv, bw, A, B, aa, ab, ac, bx, O, aG, C, by, ad, ae int32
	var aH, aI, p, P, bz, bA, aJ, q, bB, D, E, bC, bD, bE, bF, bG int32
	var F, af, aK, bH, h, bI, aL, bJ, bK, bL, aM, bM, G, bN, bO, ag int32
	var bP, aN, bQ, bR, bS, bT, bU, bV, aO, aP, ah, ai, aj, ak, bW int32
	var bX, bY int64
	_, _ = bQ, bU
	i = 0
	aQ = m.G0
	c = aQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al&-2 != 2 {
		goto n
	}
	am = 9
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS != 7 {
		goto o
	}
	H = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aT - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	ao = 2
	m.StepsLeft = b - 1
	aV = Fn703(m, H, c+60, c+56, ao)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto j
	}
	aO = H
	aP = ao
s:
	ah = aO
	ai = aP
	aj = am
	ak = 29
k:
	m.StepsLeft = b - 1
	Fn672(m, aj, ai, 0, ak, ah)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		ah = i
		ai = i
		aj = 1
		ak = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
o:
	ah = l0 + 48
	ai = 1
	aj = am
	ak = 6
	goto k
h:
	ap = 1
	if al == 2 {
		r = ap
		goto i
	}
	J = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aY - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	aq = 3
	m.StepsLeft = b - 1
	aZ = Fn703(m, J, c+52, c+48, aq)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aO = J
		aP = aq
		goto s
	}
w:
	r = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K == 0 {
		goto x
	}
	if r&I == 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w == 0 {
		goto z
	}
	R = 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < S {
		y = v
		n = R
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if S <= 47 {
		goto A
	}
B:
	L = w + 16
	ay = c + 44
	x = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	U = base.B2i32(bg == 45)
	V = int32(*(*int8)(unsafe.Add(a, uint32(L+U))))
	if base.B2i32(V == 48)&base.B2i32(2 <= uint32(T)) != 0 {
		l = x
		goto b
	}
	az = T - U
	aA = 10
	if base.B2i32(aA < az)|base.B2i32(az == aA)&base.B2i32(51 <= V) != 0 {
		l = x
		goto b
	}
	k = V - 48
	N = U + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	if T == N {
		goto D
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	aB = (bi - 48) & 255
	if 9 < uint32(aB) {
		l = x
		goto b
	}
	k = k*10 + aB
	N = N + 1
	goto C
j:
	I = 0
	goto h
r:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	I = 1
	goto h
q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = an
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aU
	I = an
	goto h
u:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	r = ar
	goto i
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	r = ap
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto f
y:
	m.StepsLeft = b - 1
	as = Fn4508(m, K)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	m.StepsLeft = b - 1
	Fn4514(m, as)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = at
	s = a7
	Q = a8
	t = a6 + at<<4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
		bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
		be = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = be + (j - bd)
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if au != 0 {
		goto F
	}
	aw = j
	ax = t
G:
	j = aw
	s = s + (a5<<1&8 ^ 24)
	Q = Q - 1
	t = ax
	goto E
F:
	if au == 10 {
		goto H
	}
	u = s
I:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ba != 0 {
		goto J
	}
K:
	bX = *(*int64)(unsafe.Add(a, uint32(u)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(t))) = bX
	aw = j + 1
	ax = t + 16
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	u = a9 + 8
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if r != 0 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if B == 0 {
		goto M
	}
	aa = 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(B)+16)))
	if 57 < ab {
		D = A
		E = aa
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ab <= 47 {
		goto N
	}
O:
	O = B + 16
	aG = c + 28
	C = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ad = base.B2i32(by == 45)
	ae = int32(*(*int8)(unsafe.Add(a, uint32(O+ad))))
	if base.B2i32(ae == 48)&base.B2i32(2 <= uint32(ac)) != 0 {
		q = C
		goto c
	}
	aH = ac - ad
	aI = 10
	if base.B2i32(aI < aH)|base.B2i32(aH == aI)&base.B2i32(51 <= ae) != 0 {
		q = C
		goto c
	}
	p = ae - 48
	P = ad + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = p
	if ac == P {
		goto Q
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	aJ = (bA - 48) & 255
	if 9 < uint32(aJ) {
		q = C
		goto c
	}
	p = p*10 + aJ
	P = P + 1
	goto P
z:
	y = v
	n = 0
	goto d
A:
	if S != 45 {
		y = v
		n = R
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bf-58)&255) < 246 {
		y = v
		n = R
		goto d
	}
	goto B
R:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = bj
	n = l ^ 1
	goto d
b:
	goto R
D:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bh == 45 {
		goto S
	}
	if k < 0 {
		l = x
		goto b
	}
T:
	l = 1
	goto b
S:
	if k-1 < 0 {
		l = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - k
	goto T
L:
	m.StepsLeft = b - 1
	aC = Fn4508(m, K)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	m.StepsLeft = b - 1
	Fn4514(m, aC)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = bo
	W = bp
	o = bn + aD<<4
	g = aD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
		bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
		bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = bw + (g - bv)
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if aE == 0 {
		Y = o
		Z = g
		goto l
	}
	if aE == 10 {
		goto V
	}
	aF = z
W:
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	X = Fn1823(m, aF, br, bs, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if X == 0 {
		Y = o
		Z = g
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(X)))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(o))) = bY
	Y = o + 16
	Z = g + 1
l:
	z = z + (bm<<1&8 ^ 24)
	W = W - 1
	o = Y
	g = Z
	goto U
V:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = bq + 8
	goto W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	bC = Fn4508(m, K)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = bF
	af = bG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if aK == 0 {
		goto g
	}
	if aK == 10 {
		goto Y
	}
	h = F
Z:
	if I != 0 {
		goto aa
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	aM = Fn1823(m, h, bK, bL, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	G = aM
m:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	ag = Fn1823(m, h, bN, bO, E, c+16, c)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn4551(m, aN, G)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	F = F + (bE<<1&8 ^ 24)
	af = af - 1
	goto X
M:
	D = A
	E = 0
	goto e
N:
	if ab != 45 {
		D = A
		E = aa
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if uint32((bx-58)&255) < 246 {
		D = A
		E = aa
		goto e
	}
	goto O
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = bB
	E = q ^ 1
	goto e
c:
	goto ac
Q:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bz == 45 {
		goto ad
	}
	if p < 0 {
		q = C
		goto c
	}
ae:
	q = 1
	goto c
ad:
	if p-1 < 0 {
		q = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - p
	goto ae
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	h = bH + 8
	goto Z
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bI == 0 {
		G = h
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
	G = h
	goto m
ab:
	m.StepsLeft = b - 1
	bQ = Fn737(m, aN, ag, G)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, G)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, ag)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a8, d, a9, ba, x, y, ap, T, aq, bb, z, A, ar, U, bc int32
	var V, as, W, X, bd, at, be, au, o, Y, av, bf, aw, p, Z, aa int32
	var ax, bg, q, ay, az, aA, aB, bh, B, r, aC, c, h, s, aD, i int32
	var bi, t, aE, aF, C, aG, aH, bj, bk, bl, aI, bm, u, ab, D, bn int32
	var l, j, ac, E, aJ, F, bo, aK, aL, G, ad, ae, af, ag, aM, bp int32
	var aN, bq, br, bs, H, aO, v, aP, bt, bu, I, J, e, K, f, bv int32
	var aQ, aR, bw, bx, by, aS, ah, ai, aT, aU, aV, aj, bz, bA, bB, bC int32
	var aW, aX, bD, L, ak, bE, al, bF, n, aY, aZ, a0, a1, w, g, bG int32
	var a2, a3, N, am, O, bH, bI, a4, bJ, bK, bL, P, Q, an, bM, bN int32
	var bO, a5, bP, bQ, bR, a6, bS, bT, bU, bV, bW, bX, bY, R, S, k int32
	var a7 int64
	ao = 0
	a8 = m.G0
	d = a8 - 16416
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = ao
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if a9 != 126 {
		B = l0
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ba&8 == 0 {
		B = l0
		goto b
	}
	x = ao
	y = l0 + 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = x + d
	if x == 8190 {
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if base.B2i32(T == 0)|base.B2i32(T == 47) != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(T)
	x = x + 1
	y = y + 2
	goto q
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = B
	c = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aC + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if s != 42 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bU | 256
	if c != d {
		goto u
	}
i:
	bW = 32810
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bW)
j:
	R = h - 2
	S = c
f:
	aC = R
	c = S + 2
	goto r
v:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb == aq {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if av == 0 {
		B = l0
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bf
y:
	p = 0
	Z = aw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = p + d
	if 8190 <= uint32(p) {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ax == 0 {
		goto k
	}
	bg = base.I32_extend8_s(ax)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bg)
	p = p + 2
	Z = Z + 1
	goto z
h:
	goto v
w:
	z = 8642445
	A = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn10588(m, z, 61)
	a = m.M
	b = m.StepsLeft
	if z == ar {
		goto A
	}
	U = ar - z
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[40]))))
	if bc != 0 {
		o = A
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[41]))
	if V == 0 {
		o = A
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as == 0 {
		o = A
		goto c
	}
	W = as
	X = V + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bd = Fn10598(m, z, W, U)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto C
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if au != 0 {
		W = au
		X = X + 4
		goto B
	}
	o = A
c:
	Y = o
E:
	if Y != 0 {
		aw = Y
		goto y
	}
	goto x
A:
	Y = 0
	goto E
F:
	o = at + 1
	goto c
C:
	at = W + U
	be = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if be == 61 {
		goto F
	}
	goto D
G:
	q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aa + q
	if 8189 < uint32(p+q) {
		aB = ay
		goto I
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q+y))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(az)
	aA = q + 2
	if az != 0 {
		q = aA
		goto H
	}
	aB = aa + aA
I:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bh)
	B = d
	goto b
k:
	goto G
a:
	m.G0 = d + 16416
	m.StepsLeft = b
	return k
J:
	k = -3
	goto a
l:
	goto J
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bX | 256
	bY = 32831
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	goto j
t:
	if s != 0 {
		goto L
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bC != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == ak {
		goto O
	}
	al = 0
	if L&32 != 0 {
		k = al
		goto a
	}
	if L&16384 != 0 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = 2
	m.StepsLeft = b - 1
	Fn10576(m, bQ+bR<<(uint(a6)%32)+r<<(uint(a6)%32), ak-r, 4, 733)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto g
	}
	k = al
	goto a
Q:
	bT = s & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bT)
	goto j
L:
	if s == 63 {
		goto K
	}
	if s != 91 {
		goto Q
	}
	aD = h - 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if i != 33 {
		goto R
	}
S:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	t = h
	aE = bi
T:
	if aE&65535 != 0 {
		goto U
	}
V:
	bj = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	if base.B2i32(i == 94)|base.B2i32(i == 33) == 0 {
		goto W
	}
	R = t - 2
	S = c
	goto f
X:
	bk = 32859
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	if base.B2i32(i == 94)|base.B2i32(i == 33) != 0 {
		goto Y
	}
	aI = c + 2
Z:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u = aF
	ab = bm
	D = aI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab&65535 != 91 {
		e = u
		K = ab
		f = D
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bn != 58 {
		I = u
		J = D
		goto e
	}
	l = u
	j = D
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l + 2
	E = ac
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 58 == aJ {
		F = E
		goto ad
	}
	if aJ != 0 {
		E = E + 2
		goto ac
	}
	F = 0
ad:
	if F == 0 {
		I = l
		J = j
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if bo != 93 {
		I = l
		J = j
		goto e
	}
	aK = F - ac
	aL = aK >> 1
	G = 9405744
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 0 {
		goto af
	}
	ae = ac
	af = aL
	ag = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ah
	}
ai:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ad))))
	if bq == 0 {
		goto aj
	}
ak:
	G = G + 8
	goto ae
R:
	if i != 94 {
		t = aD
		aE = i
		goto T
	}
	goto S
U:
	aF = t + 2
	C = aF
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 93 == aG {
		aH = C
		goto am
	}
	if aG != 0 {
		C = C + 2
		goto al
	}
	aH = 0
am:
	if aH != 0 {
		goto X
	}
	goto V
W:
	R = t
	S = c
	goto f
Y:
	bl = 32801
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bl)
	aI = c + 4
	goto Z
an:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bz | 256
	bA = 32861
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bA)
	R = aV
	S = aj
	goto f
m:
	goto an
d:
	bv = K & 255
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bv)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aQ != 45 {
		aS = aQ
		goto n
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if aR == 93 {
		aS = 45
		goto n
	}
	bw = 32813
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bw)
	bx = aR & 255
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ah = by
	ai = f + 6
	aT = e + 4
ao:
	aU = aT + 2
	if ah&65535 != 93 {
		u = aU
		ab = ah
		D = ai
		goto aa
	}
	aV = aU
	aj = ai
	goto m
e:
	e = I
	K = 91
	f = J
	goto d
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bu&16 != 0 {
		e = l
		K = 91
		f = j
		goto d
	}
	goto l
ap:
	br = 32826
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(br)
	bs = int32(uint32(G-9405744) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bs)
	H = j + 4
	aO = l + aK
	v = aO + 8
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+6))))
	switch aP - 91 {
	case 0:
		goto aq
	default:
		e = v
		K = aP
		f = H
		goto d
	case 2:
		aV = v
		aj = H
		goto m
	}
aj:
	goto ap
ah:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aM != bp {
		goto ak
	}
	aN = 1
	if aM != 0 {
		ae = ae + 2
		af = af - aN
		ag = ag + aN
		goto ag
	}
	goto ai
aq:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bt != 58 {
		I = v
		J = H
		goto e
	}
	l = v
	j = H
	goto ab
n:
	ah = aS
	ai = f + 2
	aT = e
	goto ao
M:
	aW = d + 8224
	m.StepsLeft = b - 1
	aX = Fn2121(m, aW, aW, d+16414, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	if aX != 0 {
		k = aX
		goto a
	}
	goto N
g:
	m.StepsLeft = b
	return 0
O:
	if base.B2i32(L&16 == 0)&base.B2i32(L&768 != 512) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bE = Fn2122(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	k = bE
	goto a
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ak - r
	aY = 8
	aZ = 0
	if n == aZ {
		w = aZ
		goto o
	}
	a7 = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(aY)
	a0 = base.I32_wrap_i64(a7)
	if uint32(n|aY) < 65536 {
		w = a0
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(a7)>>32)) != 0 {
		goto ar
	}
	a1 = a0
as:
	w = a1
o:
	m.StepsLeft = b - 1
	g = Fn10607(m, w)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto p
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	a2 = 0
	if base.B2i32(bG&3 == a2)|base.B2i32(w == a2) != 0 {
		goto p
	}
	base.MemoryFill(m, g, int32(0), w)
p:
	if g == 0 {
		goto at
	}
	a3 = bF + r
	N = g
	am = n
	O = a3 << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn10576(m, g, n, 8, 732)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto g
	}
	P = g
	Q = a3 << 2
	an = n
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	k = al
	goto a
ar:
	a1 = -1
	goto as
at:
	k = -1
	goto a
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	a4 = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+O)))
	*(*int32)(unsafe.Add(a, uint32(N+a4))) = bK
	N = N + 8
	am = am - 1
	O = O + a4
	goto au
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(bM+Q))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = 4
	bP = *(*int32)(unsafe.Add(a, uint32(P+a5)))
	*(*int32)(unsafe.Add(a, uint32(bO+Q))) = bP
	P = P + 8
	Q = Q + a5
	an = an - 1
	goto aw
u:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if bV == 32810 {
		h = h + 2
		goto s
	}
	goto i
	goto i
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a1, c, a2, d, j, H, ag, p, k, I, J, ah, ai, aj, a3, ak int32
	var a4, al, am, K, L, N, an, ao, ap, a5, a6, a7, a8, a9, aq, ar int32
	var ba, bb, as, at, O, P, Q, au, av, aw, bc, bd, be, bf, ax, bg int32
	var bh, bi, R, S, y, ay, bj, az, bk, z, bl, l, bm, bn, T, U int32
	var V, aA, aB, aC, bo, bp, bq, br, bs, W, aD, bt, X, aE, bu, Y int32
	var aF, g, aG, Z, aH, aa, ab, ac, aI, aJ, aK, bv, bw, bx, by, bz int32
	var bA, aL, A, ad, bB, bC, aM, bD, bE, ae, q, aN, aO, B, aP, bF int32
	var e, r, s, t, n, h, o, C, D, u, aQ, bG, aR, i, bH, bI int32
	var bJ, v, E, af, F, aS, bK, bL, bM, aT, aU, G, w, bN, aV, bO int32
	var aW, aX, aY, aZ, bP, bQ, bR, a0, bS, x, bT, bU, bV, bW, bX, bY int32
	var bZ, f int32
	_, _ = bu, bZ
	a1 = m.G0
	c = a1 - 4240
	m.G0 = c
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	d = l1
	j = l3
	H = a2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H&65535 != 0 {
		goto r
	}
	ak = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(ak)
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if a4&32 == ak {
		goto j
	}
	al = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	*(*int32)(unsafe.Add(b, uint32(l5)+4)) = al + 1
	if uint32(al) < 2048 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[42])) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
	f = -1
a:
	m.G0 = c + 4240
	m.StepsLeft = a
	return f
e:
	f = 0
	goto a
g:
	f = 1
	goto a
s:
	if uint32(l2) < uint32(d) {
		f = 1
		goto a
	}
	z = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(z)
	*(*int32)(unsafe.Add(b, _consts[42])) = z
	bl = m.G0
	l = bl - 4096
	m.G0 = l
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if bm == z {
		goto t
	}
	T = l0
	U = l
	V = 4096
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		aC = 1
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(aA)
	aB = 1
	if aA != 0 {
		T = T + 2
		U = U + aB
		V = V - aB
		goto u
	}
	aC = 0
v:
	if aC != 0 {
		g = z
		goto k
	}
w:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bo&64 != 0 {
		goto x
	}
	bs = m.G0
	W = bs - 16
	m.G0 = W
	m.StepsLeft = a - 1
	aD = Fn10440(m, l, W+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	if aD == -1 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	X = Fn10436(m, aD, bt, 67117060)
	b = m.M
	a = m.StepsLeft
	if X == -1 {
		Y = 0
		goto l
	}
	m.StepsLeft = a - 1
	aE = Fn10437(m, X)
	b = m.M
	a = m.StepsLeft
	if aE != 0 {
		Y = aE
		goto l
	}
	m.StepsLeft = a - 1
	bu = Fn10426(m, X)
	b = m.M
	a = m.StepsLeft
	Y = 0
l:
	aF = Y
z:
	m.G0 = W + 16
	g = aF
k:
	m.G0 = l + 4096
	if g == 0 {
		goto A
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bz&64 != 0 {
		goto B
	}
	aL = 734
C:
	A = j + k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if ad == 0 {
		goto D
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if bC&32 == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	*(*int32)(unsafe.Add(b, uint32(l5)+8)) = aM + 1
	if uint32(aM) < 16384 {
		goto m
	}
	*(*int32)(unsafe.Add(b, _consts[42])) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
	x = -1
i:
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bT&64 != 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(b, uint32(g)))
	bX = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	Fn10608(m, bX)
	b = m.M
	a = m.StepsLeft
	bY = *(*int32)(unsafe.Add(b, uint32(g)+32))
	m.StepsLeft = a - 1
	Fn10608(m, bY)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bZ = Fn10426(m, bW)
	b = m.M
	a = m.StepsLeft
	f = x
	goto a
F:
	if I == 0 {
		goto G
	}
	goto s
r:
	ag = 0
	p = H
	k = ag
	I = ag
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = d + k
	ah = p & 65535
	if base.B2i32(ah == 0)|base.B2i32(ah == 47) != 0 {
		goto F
	}
	if uint32(l2) < uint32(J+2) {
		goto g
	}
	*(*uint16)(unsafe.Add(b, uint32(J))) = uint16(p)
	if base.I32_extend16_s(p) < 0 {
		goto I
	}
	ai = I
J:
	aj = 2
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(j+k+aj))))
	p = a3
	k = k + aj
	I = ai
	goto H
I:
	ai = 1
	goto J
j:
	am = c + 144
	K = l0
	L = am
	N = 4096
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		ap = 1
		goto L
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(an)
	ao = 1
	if an != 0 {
		K = K + 2
		L = L + ao
		N = N - ao
		goto K
	}
	ap = 0
L:
	if ap != 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if a5&64 != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	a9 = Fn10672(m, c+144, c, 1)
	b = m.M
	a = m.StepsLeft
	aq = a9
N:
	if aq != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if ar&8 == 0 {
		goto c
	}
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(d-2))))
	if ba == 47 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(b, uint32(c)+24))
	as = bb & 61440
	if as != 16384 {
		goto O
	}
P:
	if uint32(l2) < uint32(d+2) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
c:
	bh = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	*(*int32)(unsafe.Add(b, uint32(l4)+4)) = bh + 1
	m.StepsLeft = a - 1
	bi = Fn2122(m, l0, l4, l5, c)
	b = m.M
	a = m.StepsLeft
	f = bi
	goto a
M:
	a6 = *(*int32)(unsafe.Add(b, uint32(l4)+40))
	m.StepsLeft = a - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, am, c)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		aq = a7
		goto N
	}
b:
	m.StepsLeft = a
	return 0
O:
	if as != 40960 {
		goto c
	}
	at = c + 144
	O = l0
	P = at
	Q = 4096
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		aw = 1
		goto R
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(au)
	av = 1
	if au != 0 {
		O = O + 2
		P = P + av
		Q = Q - av
		goto Q
	}
	aw = 0
R:
	if aw != 0 {
		goto c
	}
	if ar&64 != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	bf = Fn10672(m, c+144, c, 0)
	b = m.M
	a = m.StepsLeft
	ax = bf
T:
	if ax != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bg&61440 != 16384 {
		goto c
	}
	goto P
S:
	bc = *(*int32)(unsafe.Add(b, uint32(l4)+44))
	m.StepsLeft = a - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, at, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	ax = bd
	goto T
G:
	R = j + k
	S = p
	y = J
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S&65535 != 47 {
		goto V
	}
	ay = y + 2
	if uint32(l2) < uint32(ay) {
		goto g
	}
	bj = 47
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(bj)
	az = R + 2
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(az))))
	R = az
	S = bk
	y = ay
	goto U
V:
	d = y
	j = R
	H = S
	goto q
t:
	bn = 46
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bn)
	goto w
x:
	bp = *(*int32)(unsafe.Add(b, uint32(l4)+36))
	m.StepsLeft = a - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	g = bq
	goto k
y:
	*(*int32)(unsafe.Add(b, _consts[42])) = 44
	aF = 0
	goto z
A:
	aG = *(*int32)(unsafe.Add(b, uint32(l4)+24))
	if aG == 0 {
		goto e
	}
	Z = -2
	aH = c + 144
	aa = l0
	ab = aH
	ac = 4096
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		aK = 1
		goto X
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	*(*uint8)(unsafe.Add(b, uint32(ab))) = uint8(aI)
	aJ = 1
	if aI != 0 {
		aa = aa + 2
		ab = ab + aJ
		ac = ac - aJ
		goto W
	}
	aK = 0
X:
	if aK != 0 {
		f = Z
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	bw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aH, bv)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw != 0 {
		f = Z
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if by&4 == 0 {
		goto e
	}
	f = Z
	goto a
B:
	bA = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	aL = bA
	goto C
D:
	x = 0
	goto i
m:
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+9)))
	if bD == 46 {
		goto Y
	}
Z:
	ae = ad + 9
	q = d
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) < uint32(l2) {
		goto ab
	}
	B = q
ac:
	if uint32(B) < uint32(l2) {
		goto ad
	}
	bF = 0
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(bF)
	x = 1
	goto i
Y:
	bE = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if bE != 46 {
		goto h
	}
	goto Z
ab:
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(aN)
	aO = q + 2
	if aN != 0 {
		ae = ae + 1
		q = aO
		goto aa
	}
	B = aO
	goto ac
ae:
	e = d
	r = j
	s = aP
	t = aP
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = r
	h = s
	o = t
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(A) <= uint32(n) {
		goto ag
	}
	C = n + 2
	D = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if D != 32810 {
		goto ah
	}
	i = C
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(A) <= uint32(i) {
		goto n
	}
	bH = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if bH != 32810 {
		goto n
	}
	i = i + 2
	goto ai
ad:
	aP = 0
	goto ae
o:
	m.StepsLeft = a - 1
	a0 = Fn2121(m, l0, B-2, l2, A, l4, l5)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if a0 == 0 {
		goto h
	}
	x = a0
	goto i
aj:
	bR = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bR)
	goto h
p:
	goto aj
d:
	if h != 0 {
		e = h
		r = o
		s = h
		t = o
		goto f
	}
	goto p
ag:
	bQ = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bQ == 0 {
		goto o
	}
	goto d
ak:
	bP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bP == D {
		e = e + 2
		r = C
		s = h
		t = o
		goto f
	}
	goto d
al:
	v = 0
	E = aR
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = E + 2
	F = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if F != 32826 {
		goto an
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(af))))
	if uint32(aS) <= 11 {
		goto ao
	}
	aU = v
ap:
	G = aU
	w = E + 4
aq:
	bN = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if bN != 32813 {
		goto ar
	}
	if uint32(F) <= uint32(u) {
		goto as
	}
	aX = G
at:
	aY = aX
	aZ = w + 4
au:
	v = aY
	E = aZ
	goto am
av:
	bJ = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bJ != 0 {
		e = e + 2
		r = C
		s = h
		t = o
		goto f
	}
	goto d
ah:
	if D == 32831 {
		goto av
	}
	if D != 32859 {
		goto ak
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if u == 0 {
		goto d
	}
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
	bG = base.B2i32(aQ == 32801)
	if aQ == 32801 {
		goto aw
	}
	aR = C
ax:
	goto al
aw:
	aR = n + 4
	goto ax
ay:
	if i == A {
		goto o
	}
	bI = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bI == 0 {
		goto p
	}
	n = i
	h = e + 2
	o = i - 2
	goto af
n:
	goto ay
az:
	if v == bG {
		goto d
	}
	e = e + 2
	r = af
	s = h
	t = o
	goto f
an:
	if F == 32861 {
		goto az
	}
	G = v
	w = af
	goto aq
ao:
	bK = *(*int32)(unsafe.Add(b, uint32(aS<<3)+uint32(_consts[44])))
	m.StepsLeft = a - 1
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, u)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		goto aA
	}
	aT = v
aB:
	aU = aT
	goto ap
aA:
	aT = 1
	goto aB
ar:
	if u == F {
		goto aC
	}
	aV = G
aD:
	aY = aV
	aZ = w
	goto au
aC:
	aV = 1
	goto aD
as:
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(w)+2)))
	if uint32(u) <= uint32(bO) {
		goto aE
	}
	aW = G
aF:
	aX = aW
	goto at
aE:
	aW = 1
	goto aF
E:
	bU = *(*int32)(unsafe.Add(b, uint32(l4)+28))
	m.StepsLeft = a - 1
	m.T0[bU].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	f = x
	goto a
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bA, dx, d, bB, bC, ah, l, ai, n, aj, bD, dy, dz, ak, bE, bF int32
	var bG, al, am, dA, dB, dC, bH, c, bI, bJ, an, o, ao, p, ap, bK int32
	var dD, dE, aq, bL, bM, bN, ar, as, dF, dG, dH, bO, bP, at, q, au int32
	var r, av, bQ, dI, dJ, aw, bR, bS, bT, ax, ay, dK, dL, dM, bU, bV int32
	var dN, dO, bW, dP, dQ, bX, dR, dS, bY, az, bZ, aA, s, t, aB, dT int32
	var dU, b0, b1, b2, Q, R, dV, dW, dX, dY, dZ, b3, d0, d1, b4, aC int32
	var b5, aD, u, v, aE, d2, d3, b6, b7, b8, S, T, d4, d5, d6, b9 int32
	var d7, d8, ca, aF, cb, aG, w, x, aH, d9, ea, cc, cd, ce, U, V int32
	var eb, ec, ed, ee, cf, ef, aI, eg, aJ, cg, eh, ei, ej, ch, ek, el int32
	var em, ci, aK, cj, aL, y, z, aM, en, eo, ck, cl, cm, W, X, ep int32
	var eq, er, aN, es, cn, et, co, aO, cp, aP, A, B, aQ, eu, ev, cq int32
	var cr, cs, Y, Z, ew, ex, ey, ct, aR, cu, aS, C, D, aT, ez, eA int32
	var cv, cw, cx, aa, ab, eB, eC, eD, cy, cz, aU, E, aV, F, aW, cA int32
	var eE, eF, aX, cB, cC, cD, aY, aZ, eG, eH, eI, cE, a0, cF, a1, a2 int32
	var a3, ac, cG, a4, a5, eJ, eK, eL, cH, a6, eM, cI, eN, eO, cJ, eP int32
	var a7, cK, cL, cM, cN, eQ, eR, eS, eT, cO, cP, a8, G, a9, H, ba int32
	var cQ, eU, eV, bb, cR, cS, cT, bc, bd, eW, eX, eY, cU, cV, eZ, cW int32
	var cX, cY, e0, cZ, be, c0, c1, e1, c2, c3, c4, e2, c5, c6, c7, e3 int32
	var c8, bf, c9, e4, I, e5, bg, bh, e6, e7, i, e8, e9, fa, da, db int32
	var dc, ad, dd, bi, fb, J, fc, de, fd, bj, fe, ff, ae, f, df, dg int32
	var bk, K, bl, L, bm, dh, fg, fh, bn, di, dj, dk, bo, bp, fi, fj int32
	var fk, fl, fm, dl, dm, bq, N, br, O, bs, dn, fn, fo, bt, do, dp int32
	var dq, bu, bv, fp, fq, fr, fs, ft, fu, fv, bw, dr, af, bx, fw, P int32
	var fx, ds, fy, by, fz, fA, ag, fB, fC, fD, fE, dt, fF, fG, fH, du int32
	var fI, g, dv, fJ, fK, h, fL, fM, j, fN, fO, fP, dw, k, fQ, fR int32
	var fS, e int32
	var bz, fT int64
	_, _, _, _ = eh, fD, fG, fS
	bA = 0
	dx = m.G0
	d = dx - 176
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+172)) = bA
	bB = 8682363
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bC != 0 {
		goto J
	}
	bG = bB
K:
	al = bG
	am = 0
n:
	m.StepsLeft = a - 1
	dA = Fn10497(m, am)
	b = m.M
	a = m.StepsLeft
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a - 1
	dC = Fn10497(m, dB)
	b = m.M
	a = m.StepsLeft
	if dA-dC != 0 {
		goto L
	}
	bH = 6
M:
	c = l1 + bH
	bI = 8478958
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bJ != 0 {
		goto N
	}
	bN = bI
O:
	ar = bN
	as = 0
o:
	m.StepsLeft = a - 1
	dF = Fn10497(m, as)
	b = m.M
	a = m.StepsLeft
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	m.StepsLeft = a - 1
	dH = Fn10497(m, dG)
	b = m.M
	a = m.StepsLeft
	if dF-dH == 0 {
		goto P
	}
	bY = 8393370
	az = 0
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bZ == az {
		Q = bY
		R = az
		goto f
	}
	aA = c + 1
	s = bY
	t = bZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aB == 0 {
		goto R
	}
	if t == aB {
		goto p
	}
	m.StepsLeft = a - 1
	dT = Fn10497(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dU = Fn10497(m, aB)
	b = m.M
	a = m.StepsLeft
	if dT == dU {
		goto p
	}
	Q = s
	R = t
f:
	m.StepsLeft = a - 1
	dV = Fn10497(m, R)
	b = m.M
	a = m.StepsLeft
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	dX = Fn10497(m, dW)
	b = m.M
	a = m.StepsLeft
	if dV-dX == 0 {
		goto S
	}
	b4 = 8404197
	aC = 0
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b5 == aC {
		S = b4
		T = aC
		goto g
	}
	aD = c + 1
	u = b4
	v = b5
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aE == 0 {
		goto U
	}
	if v == aE {
		goto q
	}
	m.StepsLeft = a - 1
	d2 = Fn10497(m, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d3 = Fn10497(m, aE)
	b = m.M
	a = m.StepsLeft
	if d2 == d3 {
		goto q
	}
	S = u
	T = v
g:
	m.StepsLeft = a - 1
	d4 = Fn10497(m, T)
	b = m.M
	a = m.StepsLeft
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	d6 = Fn10497(m, d5)
	b = m.M
	a = m.StepsLeft
	if d4-d6 == 0 {
		goto V
	}
	ca = 8404315
	aF = 0
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cb == aF {
		U = ca
		V = aF
		goto h
	}
	aG = c + 1
	w = ca
	x = cb
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aH == 0 {
		goto X
	}
	if x == aH {
		goto r
	}
	m.StepsLeft = a - 1
	d9 = Fn10497(m, x)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ea = Fn10497(m, aH)
	b = m.M
	a = m.StepsLeft
	if d9 == ea {
		goto r
	}
	U = w
	V = x
h:
	m.StepsLeft = a - 1
	eb = Fn10497(m, V)
	b = m.M
	a = m.StepsLeft
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	ed = Fn10497(m, ec)
	b = m.M
	a = m.StepsLeft
	if eb-ed == 0 {
		goto Y
	}
	ci = 8496273
	aK = 0
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cj == aK {
		W = ci
		X = aK
		goto i
	}
	aL = c + 1
	y = ci
	z = cj
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aM == 0 {
		goto aa
	}
	if z == aM {
		goto s
	}
	m.StepsLeft = a - 1
	en = Fn10497(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eo = Fn10497(m, aM)
	b = m.M
	a = m.StepsLeft
	if en == eo {
		goto s
	}
	W = y
	X = z
i:
	m.StepsLeft = a - 1
	ep = Fn10497(m, X)
	b = m.M
	a = m.StepsLeft
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	m.StepsLeft = a - 1
	er = Fn10497(m, eq)
	b = m.M
	a = m.StepsLeft
	if ep-er == 0 {
		goto ab
	}
	co = 8404401
	aO = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cp == aO {
		Y = co
		Z = aO
		goto j
	}
	aP = c + 1
	A = co
	B = cp
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aQ == 0 {
		goto ad
	}
	if B == aQ {
		goto t
	}
	m.StepsLeft = a - 1
	eu = Fn10497(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ev = Fn10497(m, aQ)
	b = m.M
	a = m.StepsLeft
	if eu == ev {
		goto t
	}
	Y = A
	Z = B
j:
	m.StepsLeft = a - 1
	ew = Fn10497(m, Z)
	b = m.M
	a = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	ey = Fn10497(m, ex)
	b = m.M
	a = m.StepsLeft
	if ew-ey == 0 {
		goto ae
	}
	ct = 8461749
	aR = 0
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cu == aR {
		aa = ct
		ab = aR
		goto k
	}
	aS = c + 1
	C = ct
	D = cu
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aT == 0 {
		goto ag
	}
	if D == aT {
		goto u
	}
	m.StepsLeft = a - 1
	ez = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eA = Fn10497(m, aT)
	b = m.M
	a = m.StepsLeft
	if ez == eA {
		goto u
	}
	aa = C
	ab = D
k:
	m.StepsLeft = a - 1
	eB = Fn10497(m, ab)
	b = m.M
	a = m.StepsLeft
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	m.StepsLeft = a - 1
	eD = Fn10497(m, eC)
	b = m.M
	a = m.StepsLeft
	if eB-eD == 0 {
		goto ah
	}
	cy = 8680895
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cz != 0 {
		goto ai
	}
	cD = cy
aj:
	aY = cD
	aZ = 0
v:
	m.StepsLeft = a - 1
	eG = Fn10497(m, aZ)
	b = m.M
	a = m.StepsLeft
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	m.StepsLeft = a - 1
	eI = Fn10497(m, eH)
	b = m.M
	a = m.StepsLeft
	if eG-eI == 0 {
		goto ak
	}
	cO = 8680871
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cP != 0 {
		goto al
	}
	cT = cO
am:
	bc = cT
	bd = 0
w:
	m.StepsLeft = a - 1
	eW = Fn10497(m, bd)
	b = m.M
	a = m.StepsLeft
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	m.StepsLeft = a - 1
	eY = Fn10497(m, eX)
	b = m.M
	a = m.StepsLeft
	if eW-eY == 0 {
		goto an
	}
	du = 0
	m.StepsLeft = a - 1
	Fn3057(m, l0, l5, l3, 2, 1, 61, 8595440, du)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	e = du
b:
	m.G0 = d + 176
	m.StepsLeft = a
	return e
J:
	ah = l1 + 1
	l = bB
	ai = 5
	n = bC
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	bD = 0
	if base.B2i32(aj == bD)|base.B2i32(ai == bD) != 0 {
		al = l
		am = n
		goto n
	}
	if n != aj {
		goto ap
	}
aq:
	ak = 1
	bE = l + ak
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bF != 0 {
		ah = ah + ak
		l = bE
		ai = ai - ak
		n = bF
		goto ao
	}
	bG = bE
	goto K
ap:
	m.StepsLeft = a - 1
	dy = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dz = Fn10497(m, aj)
	b = m.M
	a = m.StepsLeft
	if dy != dz {
		al = l
		am = n
		goto n
	}
	goto aq
L:
	bH = bA
	goto M
N:
	an = c + 1
	o = bI
	ao = 3
	p = bJ
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	bK = 0
	if base.B2i32(ap == bK)|base.B2i32(ao == bK) != 0 {
		ar = o
		as = p
		goto o
	}
	if p != ap {
		goto as
	}
at:
	aq = 1
	bL = o + aq
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bM != 0 {
		an = an + aq
		o = bL
		ao = ao - aq
		p = bM
		goto ar
	}
	bN = bL
	goto O
as:
	m.StepsLeft = a - 1
	dD = Fn10497(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dE = Fn10497(m, ap)
	b = m.M
	a = m.StepsLeft
	if dD != dE {
		ar = o
		as = p
		goto o
	}
	goto at
P:
	bO = 8664706
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if bP != 0 {
		goto au
	}
	bT = bO
av:
	ax = bT
	ay = 0
x:
	m.StepsLeft = a - 1
	dK = Fn10497(m, ay)
	b = m.M
	a = m.StepsLeft
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	dM = Fn10497(m, dL)
	b = m.M
	a = m.StepsLeft
	if dK-dM != 0 {
		bW = 2097152
		goto y
	}
	bU = 0
	m.StepsLeft = a - 1
	bV = Fn10580(m, c+15, bU, 10)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if 0 <= bV {
		bW = bV
		goto y
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	e = bU
	goto b
y:
	m.StepsLeft = a - 1
	dP = Fn10587(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if dP != 0 {
		goto aw
	}
	m.StepsLeft = a - 1
	dQ = Fn10601(m, l2, 8686477)
	b = m.M
	a = m.StepsLeft
	bX = base.B2i32(dQ == 0)
ax:
	m.StepsLeft = a - 1
	dR = Fn931(m, bX, bW)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = dR
	goto b
au:
	at = c + 5
	q = bO
	au = 10
	r = bP
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	bQ = 0
	if base.B2i32(av == bQ)|base.B2i32(au == bQ) != 0 {
		ax = q
		ay = r
		goto x
	}
	if r != av {
		goto az
	}
aA:
	aw = 1
	bR = q + aw
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bS != 0 {
		at = at + aw
		q = bR
		au = au - aw
		r = bS
		goto ay
	}
	bT = bR
	goto av
az:
	m.StepsLeft = a - 1
	dI = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dJ = Fn10497(m, av)
	b = m.M
	a = m.StepsLeft
	if dI != dJ {
		ax = q
		ay = r
		goto x
	}
	goto aA
a:
	m.StepsLeft = a
	return 0
aw:
	bX = 4
	goto ax
aB:
	Q = b1
	R = az
	goto f
R:
	Q = s
	R = t
	goto f
p:
	b0 = 1
	b1 = s + b0
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if b2 != 0 {
		aA = aA + b0
		s = b1
		t = b2
		goto Q
	}
	goto aB
S:
	m.StepsLeft = a - 1
	dY = Fn10587(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if dY != 0 {
		goto aC
	}
	m.StepsLeft = a - 1
	dZ = Fn10601(m, l2, 8686477)
	b = m.M
	a = m.StepsLeft
	b3 = base.B2i32(dZ == 0)
aD:
	m.StepsLeft = a - 1
	d0 = Fn920(m, b3)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = d0
	goto b
aC:
	b3 = 4
	goto aD
aE:
	S = b7
	T = aC
	goto g
U:
	S = u
	T = v
	goto g
q:
	b6 = 1
	b7 = u + b6
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if b8 != 0 {
		aD = aD + b6
		u = b7
		v = b8
		goto T
	}
	goto aE
V:
	b9 = 0
	m.StepsLeft = a - 1
	d7 = Fn3118(m, 9406200, b9, b9, 8607238)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	e = d7
	goto b
aF:
	U = cd
	V = aF
	goto h
X:
	U = w
	V = x
	goto h
r:
	cc = 1
	cd = w + cc
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if ce != 0 {
		aG = aG + cc
		w = cd
		x = ce
		goto W
	}
	goto aF
Y:
	if l3&128 == 0 {
		goto z
	}
	ee = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if ee&1 != 0 {
		goto z
	}
	cf = 0
	m.StepsLeft = a - 1
	Fn3057(m, l0, l5, l3, 2, 1, 15, 8490756, cf)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = cf
	goto b
z:
	m.StepsLeft = a - 1
	aI = Fn4986(m, 1, 8)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[46]))
	*(*int32)(unsafe.Add(b, uint32(aI))) = aJ
	if aJ != 0 {
		goto aG
	}
	ej = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	ch = Fn930(m, 0, 16384, ej)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[46])) = ch
	*(*int32)(unsafe.Add(b, uint32(aI))) = ch
aH:
	m.StepsLeft = a - 1
	el = Fn3118(m, 9406236, aI, 0, 8608286)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = el
	goto b
aG:
	cg = 0
	m.StepsLeft = a - 1
	eh = Fn3139(m, aJ, cg, cg)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aH
c:
	e = 0
	goto b
d:
	dv = d + 24
	base.MemoryFill(m, dv, int32(0), int32(144))
	if g < 3 {
		goto e
	}
	m.StepsLeft = a - 1
	fJ = Fn10416(m, g, dv)
	b = m.M
	a = m.StepsLeft
	if fJ != 0 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if fK&61440 != 49152 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn4954(m)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = bz
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = bz
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = bz
	fM = 1
	*(*uint8)(unsafe.Add(b, uint32(h)+4)) = uint8(fM)
	fT = int64(*(*int32)(unsafe.Add(b, _consts[48])))
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = fT
	*(*int32)(unsafe.Add(b, uint32(h))) = g
	m.StepsLeft = a - 1
	j = Fn3118(m, 8829644, h, 0, 8686480)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if j == 0 {
		goto aI
	}
	fP = *(*int32)(unsafe.Add(b, uint32(j)+84))
	*(*int32)(unsafe.Add(b, uint32(j)+84)) = fP | 16
aJ:
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 8829680
	e = j
	goto b
aK:
	W = cl
	X = aK
	goto i
aa:
	W = y
	X = z
	goto i
s:
	ck = 1
	cl = y + ck
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if cm != 0 {
		aL = aL + ck
		y = cl
		z = cm
		goto Z
	}
	goto aK
ab:
	aN = 0
	if l3&128 == aN {
		g = aN
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if es&1 != 0 {
		g = aN
		goto d
	}
	cn = 0
	m.StepsLeft = a - 1
	Fn3057(m, l0, l5, l3, 2, 1, 15, 8490756, cn)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	e = cn
	goto b
aL:
	Y = cr
	Z = aO
	goto j
ad:
	Y = A
	Z = B
	goto j
t:
	cq = 1
	cr = A + cq
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if cs != 0 {
		aP = aP + cq
		A = cr
		B = cs
		goto ac
	}
	goto aL
ae:
	g = 1
	goto d
aM:
	aa = cw
	ab = aR
	goto k
ag:
	aa = C
	ab = D
	goto k
u:
	cv = 1
	cw = C + cv
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cx != 0 {
		aS = aS + cv
		C = cw
		D = cx
		goto af
	}
	goto aM
ah:
	g = 2
	goto d
ai:
	aU = c + 1
	E = cy
	aV = 2
	F = cz
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	cA = 0
	if base.B2i32(aW == cA)|base.B2i32(aV == cA) != 0 {
		aY = E
		aZ = F
		goto v
	}
	if F != aW {
		goto aO
	}
aP:
	aX = 1
	cB = E + aX
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if cC != 0 {
		aU = aU + aX
		E = cB
		aV = aV - aX
		F = cC
		goto aN
	}
	cD = cB
	goto aj
aO:
	m.StepsLeft = a - 1
	eE = Fn10497(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eF = Fn10497(m, aW)
	b = m.M
	a = m.StepsLeft
	if eE != eF {
		aY = E
		aZ = F
		goto v
	}
	goto aP
ak:
	cE = *(*int32)(unsafe.Add(b, _consts[49]))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	cF = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if base.B2i32(a0 == 0)|base.B2i32(a0 != cF) != 0 {
		a4 = a0
		a5 = cF
		goto A
	}
	a1 = cE + 1
	a2 = 8516899
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if ac == 0 {
		a4 = ac
		a5 = a3
		goto A
	}
	cG = 1
	if ac == a3 {
		a1 = a1 + cG
		a2 = a2 + cG
		goto aQ
	}
	a4 = ac
	a5 = a3
A:
	if a4-a5 != 0 {
		goto aR
	}
	if l3&128 == 0 {
		goto B
	}
	eK = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if eK&1 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	Fn3057(m, l0, l5, l3, 2, 1, 15, 8490756, 0)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto c
aR:
	m.StepsLeft = a - 1
	Fn3057(m, l0, l5, l3, 2, 1, 15, 8632490, 0)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto c
B:
	cH = c + 3
	m.StepsLeft = a - 1
	a6 = Fn10580(m, cH, d+24, 10)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if cH != cI {
		goto aS
	}
aT:
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8649410, 0)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto c
aU:
	cJ = 0
	if base.B2i32(a6 < 3)&base.B2i32(cJ <= a6) == cJ {
		goto aV
	}
	*(*int32)(unsafe.Add(b, _consts[42])) = 52
	a7 = *(*int32)(unsafe.Add(b, _consts[42]))
	cK = *(*int32)(unsafe.Add(b, _consts[51]))
	if cK == 0 {
		goto aW
	}
	cM = cK
aX:
	if uint32(a7) <= 76 {
		goto aY
	}
	cN = 0
aZ:
	eQ = int32(*(*uint16)(unsafe.Add(b, uint32(cN<<1)+uint32(_consts[52]))))
	eR = *(*int32)(unsafe.Add(b, uint32(cM)+20))
	m.StepsLeft = a - 1
	eS = Fn10499(m, eQ+11740984, eR)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = eS
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(b, uint32(d))) = a6
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 23, 8459848, d)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto c
aS:
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	if eN == 0 {
		goto aU
	}
	goto aT
aV:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 3
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 64, 8603898, d+16)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto c
aW:
	cL = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = cL
	cM = cL
	goto aX
aY:
	cN = a7
	goto aZ
al:
	a8 = c + 1
	G = cO
	a9 = 6
	H = cP
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	cQ = 0
	if base.B2i32(ba == cQ)|base.B2i32(a9 == cQ) != 0 {
		bc = G
		bd = H
		goto w
	}
	if H != ba {
		goto a1
	}
a2:
	bb = 1
	cR = G + bb
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if cS != 0 {
		a8 = a8 + bb
		G = cR
		a9 = a9 - bb
		H = cS
		goto a0
	}
	cT = cR
	goto am
a1:
	m.StepsLeft = a - 1
	eU = Fn10497(m, H)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eV = Fn10497(m, ba)
	b = m.M
	a = m.StepsLeft
	if eU != eV {
		bc = G
		bd = H
		goto w
	}
	goto a2
an:
	cU = 114
	m.StepsLeft = a - 1
	cV = Fn10588(m, l2, cU)
	b = m.M
	a = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(cV))))
	if eZ == cU {
		goto a3
	}
	cW = 0
a4:
	if cW != 0 {
		goto C
	}
	cX = 43
	m.StepsLeft = a - 1
	cY = Fn10588(m, l2, cX)
	b = m.M
	a = m.StepsLeft
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(cY))))
	if e0 == cX {
		goto a5
	}
	cZ = 0
a6:
	if cZ != 0 {
		goto C
	}
	be = 0
a7:
	c0 = 119
	m.StepsLeft = a - 1
	c1 = Fn10588(m, l2, c0)
	b = m.M
	a = m.StepsLeft
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if e1 == c0 {
		goto a8
	}
	c2 = 0
a9:
	if c2 != 0 {
		goto D
	}
	c3 = 43
	m.StepsLeft = a - 1
	c4 = Fn10588(m, l2, c3)
	b = m.M
	a = m.StepsLeft
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if e2 == c3 {
		goto ba
	}
	c5 = 0
bb:
	if c5 != 0 {
		goto D
	}
	c6 = 97
	m.StepsLeft = a - 1
	c7 = Fn10588(m, l2, c6)
	b = m.M
	a = m.StepsLeft
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	if e3 == c6 {
		goto bc
	}
	c8 = 0
bd:
	if c8 == 0 {
		bf = be
		goto be
	}
D:
	bf = be | 2
be:
	c9 = c + 6
	m.StepsLeft = a - 1
	e4 = Fn10596(m, c9)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn4988(m, c9, e4)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bg = Fn10604(m, I, 8664508)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	i = Fn3160(m, bg+10, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if i == 0 {
		goto bg
	}
	fa = 0
	*(*uint8)(unsafe.Add(b, uint32(bg))) = uint8(fa)
	da = 1
	db = I + da
	dc = 8683458
	ad = d + 172
	if db != 0 {
		bi = db
		goto E
	}
	dd = *(*int32)(unsafe.Add(b, uint32(ad)))
	if dd != 0 {
		bi = dd
		goto E
	}
	ae = 0
l:
	f = ae
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto F
	}
	df = 8664519
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dg != 0 {
		goto bi
	}
	dk = df
bj:
	bo = dk
	bp = 0
G:
	m.StepsLeft = a - 1
	fi = Fn10497(m, bp)
	b = m.M
	a = m.StepsLeft
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	m.StepsLeft = a - 1
	fk = Fn10497(m, fj)
	b = m.M
	a = m.StepsLeft
	if fi-fk == 0 {
		goto bk
	}
	dl = 8664465
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dm != 0 {
		goto bl
	}
	dq = dl
bm:
	bu = dq
	bv = 0
H:
	m.StepsLeft = a - 1
	fp = Fn10497(m, bv)
	b = m.M
	a = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	m.StepsLeft = a - 1
	fr = Fn10497(m, fq)
	b = m.M
	a = m.StepsLeft
	if fp-fr == 0 {
		goto bn
	}
	m.StepsLeft = a - 1
	fu = Fn2184(m, i, f, bf&da, bf&2, l5)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bw = fu
I:
	if bw == -1 {
		goto F
	}
	dr = 8683458
	af = d + 172
	bx = *(*int32)(unsafe.Add(b, uint32(af)))
	if bx != 0 {
		goto bo
	}
	ag = 0
m:
	f = ag
	goto bh
C:
	be = 1
	goto a7
a3:
	cW = cV
	goto a4
a5:
	cZ = cY
	goto a6
a8:
	c2 = c1
	goto a9
ba:
	c5 = c4
	goto bb
bc:
	c8 = c7
	goto bd
bf:
	bh = 0
	m.StepsLeft = a - 1
	Fn4470(m, bh, 8595334, bh)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, I)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e = bh
	goto b
bg:
	m.StepsLeft = a - 1
	Fn4930(m, I)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto c
E:
	m.StepsLeft = a - 1
	fb = Fn10603(m, bi, dc)
	b = m.M
	a = m.StepsLeft
	J = fb + bi
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if fc == 0 {
		goto bp
	}
	m.StepsLeft = a - 1
	fd = Fn10591(m, J, dc)
	b = m.M
	a = m.StepsLeft
	bj = fd + J
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if fe != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(b, uint32(ad))) = 0
	ae = J
	goto l
bp:
	de = 0
	*(*int32)(unsafe.Add(b, uint32(ad))) = de
	ae = de
	goto l
bq:
	ff = 0
	*(*uint8)(unsafe.Add(b, uint32(bj))) = uint8(ff)
	*(*int32)(unsafe.Add(b, uint32(ad))) = bj + 1
	ae = J
	goto l
br:
	m.StepsLeft = a - 1
	Fn4930(m, I)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[53]))
	if fC != 0 {
		goto bs
	}
	if f == 0 {
		goto bt
	}
	dt = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 20, 8438323, dt)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fG = Fn3120(m, i, 3)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	e = dt
	goto b
F:
	goto br
bi:
	bk = f + 1
	K = df
	bl = 4
	L = dg
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	dh = 0
	if base.B2i32(bm == dh)|base.B2i32(bl == dh) != 0 {
		bo = K
		bp = L
		goto G
	}
	if L != bm {
		goto bv
	}
bw:
	bn = 1
	di = K + bn
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if dj != 0 {
		bk = bk + bn
		K = di
		bl = bl - bn
		L = dj
		goto bu
	}
	dk = di
	goto bj
bv:
	m.StepsLeft = a - 1
	fg = Fn10497(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fh = Fn10497(m, bm)
	b = m.M
	a = m.StepsLeft
	if fg != fh {
		bo = K
		bp = L
		goto G
	}
	goto bw
bk:
	m.StepsLeft = a - 1
	fl = Fn2184(m, i, f+5, 1, 0, l5)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bw = fl
	goto I
bl:
	bq = f + 1
	N = dl
	br = 5
	O = dm
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	dn = 0
	if base.B2i32(bs == dn)|base.B2i32(br == dn) != 0 {
		bu = N
		bv = O
		goto H
	}
	if O != bs {
		goto by
	}
bz:
	bt = 1
	do = N + bt
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if dp != 0 {
		bq = bq + bt
		N = do
		br = br - bt
		O = dp
		goto bx
	}
	dq = do
	goto bm
by:
	m.StepsLeft = a - 1
	fn = Fn10497(m, O)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fo = Fn10497(m, bs)
	b = m.M
	a = m.StepsLeft
	if fn != fo {
		bu = N
		bv = O
		goto H
	}
	goto bz
bn:
	m.StepsLeft = a - 1
	fs = Fn2184(m, i, f+6, 0, 1, l5)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bw = fs
	goto I
bo:
	m.StepsLeft = a - 1
	fw = Fn10603(m, bx, dr)
	b = m.M
	a = m.StepsLeft
	P = fw + bx
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if fx == 0 {
		goto bA
	}
	m.StepsLeft = a - 1
	fy = Fn10591(m, P, dr)
	b = m.M
	a = m.StepsLeft
	by = fy + P
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if fz != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(b, uint32(af))) = 0
	ag = P
	goto m
bA:
	ds = 0
	*(*int32)(unsafe.Add(b, uint32(af))) = ds
	ag = ds
	goto m
bB:
	fA = 0
	*(*uint8)(unsafe.Add(b, uint32(by))) = uint8(fA)
	*(*int32)(unsafe.Add(b, uint32(af))) = by + 1
	ag = P
	goto m
bs:
	m.StepsLeft = a - 1
	fD = Fn3120(m, i, 3)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto c
bt:
	e = i
	goto b
e:
	dw = 0
	m.StepsLeft = a - 1
	k = Fn3024(m, g, l2, dw, dw)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if uint32(g) <= 2 {
		goto bC
	}
	if k != 0 {
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	fS = Fn10426(m, g)
	b = m.M
	a = m.StepsLeft
	goto c
aI:
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto aJ
bC:
	if k == 0 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(b, uint32(k)+84))
	*(*int32)(unsafe.Add(b, uint32(k)+84)) = fR | 32
	e = k
	goto b
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, v, as, j, w, at, x, y, z, A, au, av, aw, ax, ay int32
	var k, az, B, aA, aB, C, aC, D, aD, E, F, aE, aF, G, H, I int32
	var l, J, e, f, K, c, aG, L, N, g, d, aH, aI, n, o, O int32
	var aJ, P, aK, Q, R, S, aL, aM, aN, T, U, aO, p, V, aP, W int32
	var X, aQ, aR, q, Y, aS, Z, aa, aT, aU, r, ab, aV, ac, ad, aW int32
	var aX, s, ae, aY, af, ag, aZ, ah, a0, ai, aj, ak, al, a1, a2, a3 int32
	var t, a4, am, a5, an, ao, ap, aq, a6, a7, a8, ar, a9, u int32
	_ = aG
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == h {
		goto c
	}
	v = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if as == v {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(az) {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = aC
	I = C
m:
	l = I
	J = i
	e = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aI) <= uint32(aH) {
		u = 15
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		goto p
	}
	if uint32((o+1)&255) <= 129 {
		goto q
	}
	T = d + 1
	if uint32(T) < uint32(l2) {
		goto r
	}
	U = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	m.StepsLeft = b
	return U
a:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return u
c:
	H = h
	I = 1
	goto m
j:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == j {
		u = v
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(at) < uint32(x+y) {
		goto s
	}
	A = x << 2
	if A != 0 {
		goto t
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + aw
	goto c
s:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, au+y<<2, w, A)
	goto u
v:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + D
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 2
	*(*int32)(unsafe.Add(a, uint32(aD+k<<(uint(E)%32)))) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + D
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aE+F<<(uint(E)%32)))) = aF
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	goto c
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(k+2) <= uint32(ay) {
		goto v
	}
	goto a
l:
	B = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	u = B
	goto d
w:
	m.StepsLeft = b
	return 1
e:
	goto w
b:
	l = 1
	goto g
r:
	l = 0
	J = o
	e = T
	goto g
f:
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9+ar<<2))) = t
	goto b
i:
	if 0 <= c {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a0) < uint32(ai+aj) {
		goto A
	}
	al = ai << 2
	if al != 0 {
		goto B
	}
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + a3
	goto b
D:
	if g != 0 {
		goto f
	}
	goto i
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aX) < uint32(s+2) {
		goto F
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + ae
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 2
	*(*int32)(unsafe.Add(a, uint32(aY+s<<(uint(af)%32)))) = 234
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+ag<<(uint(af)%32)))) = 780
	goto b
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) < uint32(r+2) {
		goto H
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + ab
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(aV+r<<(uint(ac)%32)))) = 234
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ab
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+ad<<(uint(ac)%32)))) = 772
	goto b
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) < uint32(q+2) {
		goto J
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + Y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(aS+q<<(uint(Z)%32)))) = 202
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+aa<<(uint(Z)%32)))) = 780
	goto b
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aO) < uint32(p+2) {
		goto L
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + V
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 2
	*(*int32)(unsafe.Add(a, uint32(aP+p<<(uint(W)%32)))) = 202
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + V
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ+X<<(uint(W)%32)))) = 772
	goto b
M:
	switch g - 1164 {
	case 0:
		goto G
	case 1:
		goto f
	case 2:
		goto E
	default:
		goto D
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	K = f + -64
	c = base.I32_extend8_s(f)
	if base.B2i32(62 < uint32(K))&base.B2i32(94 <= uint32((f+95)&255)) != 0 {
		goto i
	}
	aG = base.B2i32(uint32(c) < 127)
	if uint32(c) < 127 {
		goto N
	}
	L = -20351
O:
	if uint32(c) < 127 {
		goto P
	}
	N = f
Q:
	g = J&255*157 + L + N
	switch g - 1133 {
	case 0:
		goto K
	case 1:
		goto f
	case 2:
		goto I
	default:
		goto M
	}
N:
	L = -20253
	goto O
P:
	N = K
	goto Q
o:
	m.StepsLeft = b
	return 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+O<<2))) = n
	goto h
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aK) < uint32(Q+R) {
		goto R
	}
	S = Q << 2
	if S != 0 {
		goto S
	}
T:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM + aN
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aL+R<<2, P, S)
	goto T
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto z
A:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
	goto a
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a1+aj<<2, ah, al)
	goto C
x:
	if 0 <= c {
		goto U
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a5) < uint32(an+ao) {
		goto W
	}
	aq = an << 2
	if aq != 0 {
		goto X
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	goto b
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4 - 1
	goto V
W:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	goto a
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+ao<<2, am, aq)
	goto Y
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, bd, J, be, ah, bf, ai, aj, bg, bh, r, ak, al, bi, am int32
	var bj, an, bk, bl, s, v, A, bm, ao, t, B, C, K, ap, aq, L int32
	var ar, bn, as, bo, at, au, av, aw, bp, bq, D, ax, ay, az, aA, br int32
	var bs, bt, bu, bv, bw, aB, aC, aD, bx, aE, by, bz, aF, bA, bB, bC int32
	var c, aG, bD, N, O, aH, aI, bE, bF, P, aJ, bG, bH, w, aK, aL int32
	var Q, k, R, u, aM, aN, bI, aO, bJ, aP, S, l, T, E, F, G int32
	var bK, aQ, U, V, n, o, g, bL, W, bM, bN, X, aR, aS, aT, Y int32
	var aU, H, bO, x, h, e, p, bP, aV, aW, bQ, aX, aY, aZ, bR, bS int32
	var bT, bU, bV, a0, Z, y, aa, a1, a2, a3, a4, ab, ac, I, a5, a6 int32
	var bW, a7, i, q, bX, d int32
	var ad, a8, a9, ae, ba, af, z, bb, bY, ag, bc, bZ int64
	_ = bG
	f = m.G0
	j = f + -64
	m.G0 = j
	if uint32(l1) <= uint32(l0) {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd != 91 {
		goto h
	}
	J = l1 - 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if be != 93 {
		goto o
	}
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	m.StepsLeft = b - 1
	bg = Fn2614(m, l0+1, J, l2+aj)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
b:
	m.G0 = j - -64
	m.StepsLeft = b
	return d
h:
	if l4&1 != 0 {
		goto p
	}
	s = l2 + 4
	v = l1 - l0
	m.StepsLeft = b - 1
	A = Fn2597(m, s, l3, v+1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto q
	}
	if A != 0 {
		d = A
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l0
	B = l4
	C = ao
	K = ao
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(l1) {
		goto s
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K - bq
	aB = B
t:
	if aB&4 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[55]))
	if aC == 0 {
		goto u
	}
	aF = aC
v:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bC = m.G0
	c = bC - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = c + 4096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = c
	m.StepsLeft = b - 1
	aG = Fn2559(m, aF, bA, bB, 824, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aG == 0 {
		goto w
	}
	P = aG
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if c != aJ {
		goto y
	}
z:
	m.G0 = c + 4112
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aL
	if P != 0 {
		d = P
		goto b
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	R = k + Q
	u = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(u) {
		goto B
	}
	aM = u + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aN < 0 {
		u = aM
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[60]))))
	if bI == 255 {
		u = aM
		goto j
	}
	m.StepsLeft = b - 1
	aO = Fn2596(m, u, 2)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aO != 0 {
		goto C
	}
	aP = 12
D:
	d = aP
	goto b
o:
	m.StepsLeft = b - 1
	ah = Fn2596(m, J, 9)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ah != 0 {
		goto E
	}
	ai = 12
F:
	d = ai
	goto b
a:
	m.StepsLeft = b
	return 0
E:
	ai = ah
	goto F
g:
	d = 0
	goto b
q:
	if A != 0 {
		d = A
		goto b
	}
	if l4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2574(m, s, l3, l0, v)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto i
H:
	m.StepsLeft = b - 1
	Fn2590(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
p:
	if l0 == l1 {
		goto H
	}
	r = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		goto I
	}
	ak = r + 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if al < 0 {
		r = ak
		goto k
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[61]))))
	if bi == 255 {
		r = ak
		goto k
	}
	m.StepsLeft = b - 1
	am = Fn2596(m, r, 3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am != 0 {
		goto J
	}
	an = 12
K:
	d = an
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	bk = Fn2599(m, l0, l1, l2+4, l3, 10332832, 1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = bk
	goto b
J:
	an = am
	goto K
l:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ay)
	aA = 1
	t = az
	B = ax
	C = C + aA
	K = K + aA
	goto r
d:
	ax = B
	ay = D
	az = ap
	goto l
s:
	ap = t + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq != 37 {
		D = aq
		goto d
	}
	L = 37
	ar = t + 3
	if uint32(l1) < uint32(ar) {
		D = L
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[62]))))
	if as == 255 {
		D = L
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[62]))))
	if at == 255 {
		D = L
		goto d
	}
	au = 4
	av = base.I32_extend8_s(at | as<<(uint(au)%32))
	if av < 0 {
		goto L
	}
	aw = B
M:
	ax = aw
	ay = av
	az = ar
	goto l
L:
	aw = au
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	if v != 0 {
		goto N
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+bu))) = uint8(bv)
	aB = l4
	goto t
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, bs, l0, v)
	goto O
u:
	m.StepsLeft = b - 1
	aD = Fn2322(m, 40)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = aD
	m.StepsLeft = b - 1
	aE = Fn2555(m, aD)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aE != 0 {
		d = aE
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[55]))
	aF = bz
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if uint32(O) < uint32(N) {
		goto P
	}
	aI = N
Q:
	m.StepsLeft = b - 1
	bE = Fn2621(m, O, aI-O, f+-56)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = bE
	goto x
P:
	aH = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = aH
	aI = aH
	goto Q
y:
	m.StepsLeft = b - 1
	bG = Fn2325(m, aJ)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto z
A:
	d = 12
	goto b
B:
	S = 1
	l = k + Q - S
	T = S
	E = S
	F = R
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[62]))))
	if bK == 255 {
		goto S
	}
T:
	aQ = T
	U = base.B2i32(uint32((G-48)&255) < 10) & E
	V = F
U:
	if uint32(k) < uint32(l) {
		l = l - 1
		T = aQ
		E = U
		F = V
		goto R
	}
	n = U
	o = V
	g = k
V:
	bL = base.B2i32(g == o)
	if bL|n&1 == 0 {
		goto W
	}
	if g == o {
		goto e
	}
X:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	h = 0
	e = k
	p = k
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(R) {
		goto Z
	}
	if uint32(p) < uint32(e) {
		goto aa
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if bT != 46 {
		y = h
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn2596(m, p, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = h
	Z = bU
ac:
	if Z != 0 {
		i = Z
		q = n
		goto c
	}
	y = a0
ab:
	aa = 13
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if base.B2i32(a1 != -1)&base.B2i32(y != a1) != 0 {
		i = aa
		q = n
		goto c
	}
	a2 = f + -48
	a3 = 3
	bb = *(*int64)(unsafe.Add(a, uint32(a2+y<<(uint(a3)%32))))
	bY = *(*int64)(unsafe.Add(a, uint32((5-y)<<(uint(a3)%32))+uint32(_consts[63])))
	if uint64(bY) <= uint64(bb) {
		i = aa
		q = n
		goto c
	}
	a4 = 1
	ab = a4
	ac = a2 | 8
	I = 10333912
	ag = bb
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(y-a4) {
		goto ae
	}
	i = 0
	q = base.I32_wrap_i64(ag)
c:
	m.StepsLeft = b - 1
	Fn2570(m, s, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	goto g
C:
	aP = aO
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
af:
	n = E
	o = F
	g = l + 1
	goto V
S:
	if G == 46 {
		goto ag
	}
	if G&223 != 88 {
		goto e
	}
	goto T
ag:
	if l+1 != F {
		goto af
	}
	if T&1 != 0 {
		aQ = 0
		U = E
		V = l
		goto U
	}
	goto e
W:
	ad = 0
	if uint32(o) <= uint32(g) {
		goto ah
	}
	W = g + 1
	if uint32(o) <= uint32(W) {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bM != 48 {
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bN|32 != 120 {
		goto ai
	}
	X = g + 2
	a8 = 16
	aR = 10324816
aj:
	aS = 20
	if uint32(o) <= uint32(X) {
		x = aS
		z = ad
		goto f
	}
	aT = X
	Y = aS
	aU = aR
	a9 = a8
ak:
	H = aT
	ae = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(H) {
		x = Y
		z = ae
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aU+bO))))
	if ba == 255 {
		goto am
	}
	af = a9*ae + ba
	if uint64(af) < 4294967296 {
		H = H + 1
		ae = af
		goto al
	}
	x = Y
	z = af
f:
	*(*int64)(unsafe.Add(a, uint32(f+-48))) = z
	if x != 1 {
		goto X
	}
	goto e
ah:
	x = 1
	z = ad
	goto f
m:
	aT = g
	Y = 0
	aU = 10324560
	a9 = 10
	goto ak
ai:
	X = W
	a8 = 8
	aR = 10333632
	goto aj
am:
	x = 1
	z = 0
	goto f
n:
	m.StepsLeft = b - 1
	a6 = Fn2596(m, p, 5)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if a6 != 0 {
		goto an
	}
	a7 = 12
ao:
	i = a7
	q = n
	goto c
Z:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bP == 46 {
		goto ap
	}
	aX = h
	aY = p
aq:
	h = aX
	e = e + 1
	p = aY
	goto Y
ap:
	if h == 4 {
		goto n
	}
	aV = h + 1
	m.StepsLeft = b - 1
	aW = Fn2623(m, p, e, f+-48, f+-4, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aW != 0 {
		i = aW
		q = n
		goto c
	}
	aX = aV
	aY = e + 1
	goto aq
aa:
	if h == 4 {
		goto n
	}
	aZ = h + 1
	m.StepsLeft = b - 1
	bR = Fn2623(m, p, e, f+-48, f+-4, aZ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a0 = aZ
	Z = bR
	goto ac
ae:
	bc = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 255 < uint64(bc) {
		i = aa
		q = I
		goto c
	}
	a5 = 8
	bZ = *(*int64)(unsafe.Add(a, uint32(I)))
	ab = ab + 1
	ac = ac + a5
	I = I - a5
	ag = bZ*bc + ag
	goto ad
an:
	a7 = a6
	goto ao
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, ch, g, ci, cj, i, n, r, a2, G, ck, cl, W, cm, X, H int32
	var a3, a4, a5, a6, cn, Y, co, Z, cp, aa, cq, cr, cs, a7, ab, ct int32
	var cu, ac, ad, a8, ae, cv, af, cw, cx, a9, cy, ba, bb, bc, cz, ag int32
	var cA, bd, e, j, cB, cC, cD, s, cE, cF, o, cG, be, bf, bg, bh int32
	var cH, cI, t, cJ, ah, cK, c, h, d, I, cL, J, ai, K, cM, L int32
	var aj, N, cN, bi, O, ak, P, cO, bj, k, l, u, cP, Q, al, cQ int32
	var bk, bl, bm, bn, am, bo, an, p, q, R, bp, cR, bq, br, S, T int32
	var bs, cS, bt, cT, bu, f, bv, bw, bx, ao, v, ap, w, aq, by, cU int32
	var cV, ar, bz, bA, bB, as, at, cW, cX, cY, bC, bD, cZ, c0, bE, c1 int32
	var c2, c3, au, c4, c5, c6, x, av, bF, c7, c8, aw, c9, da, db, bG int32
	var ax, ay, bH, dc, dd, de, bI, bJ, az, y, aA, z, aB, bK, df, dg int32
	var aC, bL, bM, bN, aD, aE, dh, di, dj, dk, U, dl, bO, bP, aF, A int32
	var aG, B, aH, bQ, dm, dn, aI, bR, bS, bT, aJ, aK, do, dp, dq, dr int32
	var bU, ds, bV, dt, bW, aL, du, aM, dv, bX, bY, aN, C, aO, D, aP int32
	var bZ, dw, dx, aQ, b0, b1, b2, aR, aS, dy, dz, dA, b3, b4, aT, E int32
	var aU, F, aV, b5, dB, dC, aW, b6, b7, b8, aX, aY, dD, dE, dF, b9 int32
	var ca, dG, dH, cb, dI, dJ, dK, aZ, dL, dM, cc, dN, cd, dO, ce, dP int32
	var dQ, dR, dS, dT, cf, dU, a0, dV, V, cg int32
	_, _, _ = cq, cw, dR
	a1 = 0
	ch = m.G0
	g = ch - 32
	m.G0 = g
	if l5 == a1 {
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch ci - 10 {
	case 0, 3:
		goto e
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = cj + l5 - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(i) < uint32(l5) {
		goto z
	}
	switch n - 9 {
	case 0:
		goto f
	case 1, 4:
		goto A
	case 2, 3:
		goto B
	default:
	}
	if n == 32 {
		goto f
	}
B:
	G = i + 1
h:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l6))) = G - l5
	if base.B2i32(n == 32)|base.B2i32(n == 9) != 0 {
		goto C
	}
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	X = l5
	H = 0 - cm
	a3 = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 & 255
	if base.B2i32(a4 != 32)&base.B2i32(a4 != 9) == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = co + 1
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(Z) < uint32(cp) {
		a7 = Y
		ab = Z
		goto H
	}
	aa = Z
I:
	m.StepsLeft = b - 1
	cq = Fn5011(m, l4, aa, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	a7 = cs
	ab = aa
H:
	ct = 32
	*(*uint8)(unsafe.Add(a, uint32(a7+ab+15))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ab
	ac = 0 - H
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto J
	}
	af = ac
K:
	m.StepsLeft = b - 1
	cw = Fn5011(m, l4, af, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cy
	bb = a9
	bc = af
L:
	if ac != 0 {
		goto M
	}
N:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = bc
O:
	V = 1
g:
	m.G0 = g + 32
	m.StepsLeft = b
	return V
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	c = cK
Q:
	h = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	if base.B2i32(h&3 == I)|base.B2i32(d == I) == I {
		goto R
	}
	k = h
	l = d
	u = base.B2i32(d != I)
d:
	if u == 0 {
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(58 == cP)|base.B2i32(uint32(l) < 4) == 0 {
		goto S
	}
	bo = k
	an = l
T:
	if an == 0 {
		goto i
	}
	p = bo
	q = an
c:
	R = p
	bp = q
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 58 == cR {
		goto V
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		R = R + bq
		bp = br
		goto U
	}
i:
	S = 0
W:
	if S != 0 {
		goto X
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dT)
	cf = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l2, l3, 62, 8719468, cf)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a0 = cf
j:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	V = a0
	goto g
f:
	r = i - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(l5) {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(a2 != 32)&base.B2i32(a2 != 9) != 0 {
		goto k
	}
	r = r - 1
	goto Y
z:
	if base.B2i32(n == 9)|base.B2i32(n == 32) != 0 {
		goto f
	}
	G = i + 1
	goto h
A:
	i = i - 1
	goto y
Z:
	G = r + 1
	goto h
k:
	goto Z
C:
	cl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cl == 0 {
		goto O
	}
	goto D
F:
	a5 = 1
	a6 = X + a5
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	X = a6
	H = H + a5
	a3 = cn
	goto E
G:
	aa = 1
	goto I
a:
	m.StepsLeft = b
	return 0
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = a8 - H
	cv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ae) < uint32(cv) {
		ba = a8
		bb = ad
		bc = ae
		goto L
	}
	af = ae
	goto K
M:
	base.MemoryCopy(m, ba+bb+16, X, ac)
	goto N
P:
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+cA)+16)) = uint8(bd)
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e == bd {
		ah = a1
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cB) <= uint32(j) {
		goto aa
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cC&64 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn4983(m, e, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cF & -513
	t = s
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cJ
	ah = t
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = ah
	goto Q
aa:
	ah = e
	goto l
m:
	m.StepsLeft = b - 1
	o = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) < uint32(be) {
		goto ab
	}
	bf = be
ac:
	bg = bf + 1
	if bg != 0 {
		goto ad
	}
ae:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cH&64 != 0 {
		t = o
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cI - 1
	t = o
	goto n
ab:
	bf = j
	goto ac
ad:
	bh = 16
	base.MemoryCopy(m, o+bh, e+bh, bg)
	goto ae
R:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cL == 58 {
		goto af
	}
	J = d - 1
	ai = 0
	K = c + 17
	if base.B2i32(K&3 == ai)|base.B2i32(J == ai) != 0 {
		k = K
		l = J
		u = base.B2i32(J != ai)
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cM == 58 {
		p = K
		q = J
		goto c
	}
	L = d - 2
	aj = 0
	N = c + 18
	if base.B2i32(N&3 == aj)|base.B2i32(L == aj) != 0 {
		k = N
		l = L
		u = base.B2i32(L != aj)
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cN == 58 {
		p = N
		q = L
		goto c
	}
	bi = 3
	O = d - bi
	ak = 0
	P = c + 19
	if base.B2i32(P&bi == ak)|base.B2i32(O == ak) != 0 {
		k = P
		l = O
		u = base.B2i32(O != ak)
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO == 58 {
		p = P
		q = O
		goto c
	}
	bj = d - 4
	k = c + 20
	l = bj
	u = base.B2i32(bj != 0)
	goto d
af:
	p = h
	q = d
	goto c
S:
	Q = k
	al = l
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = cQ ^ 976894522
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		p = Q
		q = al
		goto c
	}
	bm = 4
	bn = Q + bm
	am = al - bm
	if 3 < uint32(am) {
		Q = bn
		al = am
		goto ag
	}
	bo = bn
	an = am
	goto T
V:
	S = R
	goto W
X:
	T = c + 17
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) < uint32(S) {
		goto ai
	}
	bu = 1
	f = S + bu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h+d-bu) <= uint32(f) {
		goto o
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bv != 32)&base.B2i32(bv != 9) != 0 {
		goto o
	}
	f = f + 1
	goto aj
ai:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bs != 32)&base.B2i32(bs != 9) != 0 {
		goto ak
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cS)
	bt = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l2, l3, 62, 8719524, bt)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = bt
	goto j
ak:
	T = T + 1
	goto ah
al:
	if uint32(d) < 9 {
		goto b
	}
	bw = 8664895
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bx != 0 {
		goto am
	}
	bB = bw
an:
	as = bB
	at = 0
p:
	m.StepsLeft = b - 1
	cW = Fn10497(m, at)
	a = m.M
	b = m.StepsLeft
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	cY = Fn10497(m, cX)
	a = m.M
	b = m.StepsLeft
	if cW-cY == 0 {
		goto ao
	}
	if uint32(d) < 13 {
		goto b
	}
	bI = 8665010
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bJ != 0 {
		goto ap
	}
	bN = bI
aq:
	aD = bN
	aE = 0
q:
	m.StepsLeft = b - 1
	dh = Fn10497(m, aE)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	m.StepsLeft = b - 1
	dj = Fn10497(m, di)
	a = m.M
	b = m.StepsLeft
	if dh-dj == 0 {
		goto ar
	}
	if uint32(d) < 15 {
		goto b
	}
	bO = 8664961
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bP != 0 {
		goto as
	}
	bT = bO
at:
	aJ = bT
	aK = 0
r:
	m.StepsLeft = b - 1
	do = Fn10497(m, aK)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	m.StepsLeft = b - 1
	dq = Fn10497(m, dp)
	a = m.M
	b = m.StepsLeft
	if do-dq == 0 {
		goto au
	}
	if uint32(d) < 18 {
		goto b
	}
	bX = 8664977
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bY != 0 {
		goto av
	}
	b2 = bX
aw:
	aR = b2
	aS = 0
s:
	m.StepsLeft = b - 1
	dy = Fn10497(m, aS)
	a = m.M
	b = m.StepsLeft
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	dA = Fn10497(m, dz)
	a = m.M
	b = m.StepsLeft
	if dy-dA != 0 {
		goto b
	}
	b3 = 8594296
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b4 != 0 {
		goto ax
	}
	b8 = b3
ay:
	aX = b8
	aY = 0
t:
	m.StepsLeft = b - 1
	dD = Fn10497(m, aY)
	a = m.M
	b = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	m.StepsLeft = b - 1
	dF = Fn10497(m, dE)
	a = m.M
	b = m.StepsLeft
	if dD-dF|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto u
	}
	b9 = 8478602
	ca = 8563973
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	dH = Fn10596(m, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn4501(m, dG, b9, dH)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto az
	}
	dI = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	dJ = Fn10596(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn4501(m, dI, ca, dJ)
	a = m.M
	b = m.StepsLeft
	aZ = dK
aA:
	if aZ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	dL = Fn4685(m, aZ)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
u:
	cc = *(*int32)(unsafe.Add(a, uint32(l9)))
	if cc != 0 {
		goto aB
	}
v:
	cd = 0
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	m.StepsLeft = b - 1
	ce = Fn1381(m, 8513969, cd, dO&1)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = ce
	if ce != 0 {
		a0 = cd
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	dQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	dR = Fn4551(m, dQ, g+16)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	V = 0
	goto g
o:
	goto al
am:
	ao = c + 17
	v = bw
	ap = 8
	w = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	by = 0
	if base.B2i32(aq == by)|base.B2i32(ap == by) != 0 {
		as = v
		at = w
		goto p
	}
	if w != aq {
		goto aD
	}
aE:
	ar = 1
	bz = v + ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bA != 0 {
		ao = ao + ar
		v = bz
		ap = ap - ar
		w = bA
		goto aC
	}
	bB = bz
	goto an
aD:
	m.StepsLeft = b - 1
	cU = Fn10497(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn10497(m, aq)
	a = m.M
	b = m.StepsLeft
	if cU != cV {
		as = v
		at = w
		goto p
	}
	goto aE
ao:
	if l2 == 0 {
		goto w
	}
	bC = 8478602
	bD = 8492110
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	c0 = Fn10596(m, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bE = Fn4501(m, cZ, bC, c0)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	c2 = Fn10596(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn4501(m, c1, bD, c2)
	a = m.M
	b = m.StepsLeft
	au = c3
aG:
	if au == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	c4 = Fn4685(m, au)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c4)
x:
	m.StepsLeft = b - 1
	x = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	if uint32(x) <= 8182 {
		goto aH
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(g))) = 8182
	m.StepsLeft = b - 1
	Fn3059(m, l0, l2, l3, 62, 8448030, g)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	V = 0
	goto g
w:
	if base.B2i32(l7&-4 == 300)|base.B2i32(uint32(l7-307) < 2) != 0 {
		goto x
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c6)
	goto x
aF:
	au = 0
	goto aG
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if av == 0 {
		goto aI
	}
	aw = x + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(x) < uint32(c9) {
		ay = aw
		bH = av
		goto aJ
	}
	m.StepsLeft = b - 1
	da = Fn4979(m, av, aw)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bG = aw
	ax = da
aK:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = ax
	ay = bG
	bH = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = x
	if ay == 0 {
		goto b
	}
	base.MemoryCopy(m, bH, f, ay)
	goto b
aI:
	bF = x + 1
	m.StepsLeft = b - 1
	c7 = Fn4978(m, bF)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bG = bF
	ax = c7
	goto aK
ap:
	az = c + 17
	y = bI
	aA = 12
	z = bJ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bK = 0
	if base.B2i32(aB == bK)|base.B2i32(aA == bK) != 0 {
		aD = y
		aE = z
		goto q
	}
	if z != aB {
		goto aM
	}
aN:
	aC = 1
	bL = y + aC
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bM != 0 {
		az = az + aC
		y = bL
		aA = aA - aC
		z = bM
		goto aL
	}
	bN = bL
	goto aq
aM:
	m.StepsLeft = b - 1
	df = Fn10497(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn10497(m, aB)
	a = m.M
	b = m.StepsLeft
	if df != dg {
		aD = y
		aE = z
		goto q
	}
	goto aN
ar:
	if l2 == 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dk == 0 {
		goto b
	}
	U = 0
	m.StepsLeft = b - 1
	Fn3125(m, l2, 4, U, f, U, U, U)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
as:
	aF = c + 17
	A = bO
	aG = 14
	B = bP
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bQ = 0
	if base.B2i32(aH == bQ)|base.B2i32(aG == bQ) != 0 {
		aJ = A
		aK = B
		goto r
	}
	if B != aH {
		goto aP
	}
aQ:
	aI = 1
	bR = A + aI
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bS != 0 {
		aF = aF + aI
		A = bR
		aG = aG - aI
		B = bS
		goto aO
	}
	bT = bR
	goto at
aP:
	m.StepsLeft = b - 1
	dm = Fn10497(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dn = Fn10497(m, aH)
	a = m.M
	b = m.StepsLeft
	if dm != dn {
		aJ = A
		aK = B
		goto r
	}
	goto aQ
au:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((dr-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	bU = Fn10579(m, f, g+16, 10)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bV == 0 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dt != 0 {
		goto b
	}
	bW = 2147483647
	if uint32(bW) <= uint32(bU) {
		goto aR
	}
	aL = bU
aS:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aL
	if l2 == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if du == 0 {
		goto b
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn3125(m, l2, 5, aM, h, aM, aM, aL)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aR:
	aL = bW
	goto aS
av:
	cg = 17
	aN = c + cg
	C = bX
	aO = cg
	D = bY
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bZ = 0
	if base.B2i32(aP == bZ)|base.B2i32(aO == bZ) != 0 {
		aR = C
		aS = D
		goto s
	}
	if D != aP {
		goto aU
	}
aV:
	aQ = 1
	b0 = C + aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b1 != 0 {
		aN = aN + aQ
		C = b0
		aO = aO - aQ
		D = b1
		goto aT
	}
	b2 = b0
	goto aw
aU:
	m.StepsLeft = b - 1
	dw = Fn10497(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn10497(m, aP)
	a = m.M
	b = m.StepsLeft
	if dw != dx {
		aR = C
		aS = D
		goto s
	}
	goto aV
ax:
	aT = f + 1
	E = b3
	aU = 6
	F = b4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	b5 = 0
	if base.B2i32(aV == b5)|base.B2i32(aU == b5) != 0 {
		aX = E
		aY = F
		goto t
	}
	if F != aV {
		goto aX
	}
aY:
	aW = 1
	b6 = E + aW
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b7 != 0 {
		aT = aT + aW
		E = b6
		aU = aU - aW
		F = b7
		goto aW
	}
	b8 = b6
	goto ay
aX:
	m.StepsLeft = b - 1
	dB = Fn10497(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dC = Fn10497(m, aV)
	a = m.M
	b = m.StepsLeft
	if dB != dC {
		aX = E
		aY = F
		goto t
	}
	goto aY
az:
	aZ = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1384(m, cc)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ai, c, k, L, aj, E, ak, al, N, O, am, F, e, G, an int32
	var ao, P, ap, aq, l, w, H, ar, Q, as, x, y, z, A, at, n int32
	var o, au, g, h, I, B, p, av, aw, ax, ay, az, aA, R, aB, S int32
	var i, aC, C, aD, aE, D, T, aF, aG, U, aH, aI, aJ, q, aK, aL int32
	var aM, aN, V, W, aO, X, aP, r, aQ, aR, aS, aT, aU, f, s, aV int32
	var aW, aX, Y, aY, Z, aa, aZ, ab, a0, t, a1, a2, a3, u, a4, a5 int32
	var a6, a7, v, a8, a9, ac, ba, bb, bc, bd, ad, be, ae, bf int32
	var bg, J, j float64
	var K, af, ag, ah int64
	_ = ax
	d = 0
	ai = m.G0
	c = ai - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-6) <= 4294967290 {
		goto n
	}
	E = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto o
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn689(m, E, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if O != 0 {
		F = O
		goto j
	}
	x = 9
	y = E
	z = N
	A = 4
d:
	m.StepsLeft = b - 1
	Fn672(m, x, z, 0, A, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
p:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967295
	m.StepsLeft = b - 1
	Fn4466(m, ae, 8688021, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4466(m, ad, 8688021, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = F + 16
	if l2 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3117(m, B, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aw
	m.StepsLeft = b - 1
	ax = Fn4445(m, c+104, 0, 8603144, c+80)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	R = aA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if S <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	m.StepsLeft = b - 1
	i = Fn880(m, c+112, 32, 8603184, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = base.I64_extend_i32_u(i) + base.I64_extend_i32_u(e)
	if 4294967296 <= uint64(K) {
		goto q
	}
	if K == 4294967295 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn4978(m, base.I32_wrap_i64(K)+1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e+i))) = uint8(aE)
	D = C
	T = i + e
w:
	if base.F64_le(j, float64(1.844674407370955e+13))&base.F64_ge(j, float64(0))|base.F64_eq(j, float64(-1)) == 0 {
		goto x
	}
	af = base.I64_trunc_sat_f64_s(base.F64_mul(j, float64(1e+06)))
	ag = 1000000
	ah = base.I64_div_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = af - ah*ag
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	q = Fn814(m, D, T, 8, 2, aJ, c+112, 0, c+96, c+100)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aL {
		goto y
	}
z:
	if q == 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if X != 0 {
		goto C
	}
D:
	if q == 0 {
		goto E
	}
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4648(m, t+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
k:
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if a4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4648(m, u+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 6
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a7
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if v == 0 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a8&64 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(q)+64)))
	bd = bc | 16
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(bd)
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[48]))
	g = n
	h = o
	j = base.F64_convert_i32_s(au)
	I = l1 + 8
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = J
	I = l1 + 8
	goto f
n:
	L = 1
	m.StepsLeft = b - 1
	Fn671(m, L, 5)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		x = L
		y = d
		z = d
		A = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k == 1 {
		n = d
		o = d
		goto c
	}
	G = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 4 {
		goto I
	}
	P = 2
	m.StepsLeft = b - 1
	ap = Fn696(m, G, c+108, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto l
	}
	x = 9
	y = G
	z = P
	A = 0
	goto d
o:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	F = al
	goto j
l:
	if uint32(k) < 3 {
		n = d
		o = d
		goto c
	}
	l = l0 + 80
	if k == 3 {
		n = l
		o = d
		goto c
	}
	w = l0 + 96
	if k != 5 {
		n = l
		o = w
		goto c
	}
	H = l0 + 112
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ar - 1 {
	case 0:
		n = l
		o = w
		goto c
	default:
	case 4:
		goto J
	}
	Q = 5
	m.StepsLeft = b - 1
	J = Fn699(m, H, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		goto H
	}
	x = 9
	y = H
	z = Q
	A = 21
	goto d
I:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ao
	goto l
J:
	bg = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = bg
	I = l1 + 8
	goto f
r:
	D = B
	T = e
	goto w
s:
	base.MemoryCopy(m, C, B, e)
	goto t
u:
	base.MemoryCopy(m, C+e, c+112, i)
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aF {
		goto K
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U != 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 18446744073709
	m.StepsLeft = b - 1
	Fn679(m, 5, 8401867, c+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
K:
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
y:
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aN
	V = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if V != 0 {
		goto O
	}
	W = 8465799
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8689768, c+32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto B
O:
	W = V + 16
	goto P
C:
	m.StepsLeft = b - 1
	Fn4930(m, X)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
E:
	if g == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aQ != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4648(m, r+8)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f == 0 {
		goto b
	}
	if h != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	goto e
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	Fn774(m, r, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto m
R:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aV != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4648(m, s+8)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aY&64 != 0 {
		goto U
	}
	Z = 262
V:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Z
	goto b
T:
	m.StepsLeft = b - 1
	Fn777(m, s, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
U:
	Z = 6
	goto V
S:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn774(m, t, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn776(m, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, d, aS, c, X, Y, Z, aa, E, ab, e, h, ac, aT, F, aU int32
	var ad, aV, ae, aW, aX, aY, aZ, a0, a1, a2, a3, a4, af, a5, a6, a7 int32
	var a8, a9, ba, bb, ag, bc, bd, ah, be, bf, bg, bh, f, ai, u, bi int32
	var aj, ak, bj, bk, al, k, bl, bm, bn, v, bo, am, an, bp, bq, l int32
	var br, ao, ap, aq, bs, G, ar, bt, w, bu, bv, s, as, bw, bx, H int32
	var I, by, at, bz, bA, au, bB, bC, bD, bE, av, i, p, bF, bG, j int32
	var J, K, bH, x, aw, t, bI, L, N, ax, ay, q, y, bJ, bK, az int32
	var r, bL, bM, bN, bO, bP, g, aA, bQ, bR, O, P, bS, aB, Q, aC int32
	var z, A, bT, aD, bU, bV, aE, R, aF, S, T, aG, B, bW, bX, bY int32
	var aH, bZ, aI, b0, aJ, aK, C, b1, b2, U, n, aL, aM, aN, b3, V int32
	var aO, b4, D, b5 int32
	var o, aP, W, aQ float64
	var b6, b7, b8 int64
	_, _ = bi, bQ
	aR = m.G0
	d = aR - 32
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aS
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch X - 7 {
	case 0:
		av = l0
		goto k
	default:
		E = l0
		ab = X
	case 3:
		goto u
	}
v:
	switch ab - 6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bC == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
k:
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	p = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bF - 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	bM = Fn3265(m, i, p, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	switch bM - 4 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
g:
	n = 12715888
h:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aL&65280 == 0 {
		D = n
		goto l
	}
	if aL&255 == 10 {
		goto G
	}
	V = n
H:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b4 + 1
	D = V
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(D)))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto b
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Y + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if aa == 7 {
		av = Z
		goto k
	}
	E = Z
	ab = aa
	goto v
I:
	m.StepsLeft = b - 1
	Fn3262(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
x:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bl + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bm == 0 {
		goto J
	}
	v = l1
K:
	if l2 == 1 {
		goto L
	}
	an = v
M:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	l = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, an, 3, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if l != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	au = bA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, k)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	h = l1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ac {
	case 0:
		goto P
	case 1, 2, 3, 5:
		ah = ac
		goto m
	case 4:
		goto Q
	case 6:
		goto R
	default:
		goto I
	case 10:
		goto S
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = 0
	bi = base.B2i32(f < u)
	if f < u {
		goto T
	}
	aj = f + 1
U:
	if uint32(aj) <= uint32(ai) {
		goto V
	}
	al = 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	goto b
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	f = bh
	goto c
X:
	m.StepsLeft = b - 1
	bf = Fn4660(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = bf
	goto c
S:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	h = be + 8
	goto O
m:
	if ah&255 != 5 {
		goto X
	}
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		f = 0
		goto c
	}
	if base.F64_lt(o, float64(-2.147483648e+09))|base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		goto Y
	}
	f = base.I32_trunc_sat_f64_s(o)
	goto c
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a7&64 == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
R:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aT)
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(F)+16)))
	if 57 < aU {
		goto o
	}
	ad = 16
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ae = 0
	m.StepsLeft = b - 1
	aW = Fn4653(m, F+ad, aV, d+ad, ae, 1, ae, d+28)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 4 {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aY != 1 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 == 0 {
		goto ab
	}
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715382, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = a6
	goto c
a:
	m.StepsLeft = b
	return
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
	goto ac
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + 1
	goto aa
n:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	ah = bd
	goto m
Y:
	aP = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aP)), o)
	if base.F64_lt(W, float64(0)) != 0 {
		goto ad
	}
	aQ = W
ae:
	f = base.I32_trunc_sat_f64_u(aQ)
	goto c
ad:
	aQ = base.F64_add(base.F64_ceil(W), aP)
	goto ae
T:
	aj = u - f
	goto U
V:
	if f < u {
		goto af
	}
	ak = f
ag:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+ak+16))))
	bk = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = 6
	goto W
af:
	ak = f + ai
	goto ag
J:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = 12715888
	goto K
L:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bo == 1 {
		goto ah
	}
	am = 0
ai:
	an = v + am
	goto M
ah:
	am = 16
	goto ai
N:
	if l != c {
		goto aj
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bv != 10 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as - 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	by = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if at&65280 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	goto e
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao&65280 == 0 {
		w = l
		goto p
	}
	if ao&255 == 10 {
		goto al
	}
	G = l
am:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	w = G
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(w)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	goto e
al:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = ap + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bs == 0 {
		w = aq
		goto p
	}
	G = aq
	goto am
ak:
	b7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(c))) = b7
	m.StepsLeft = b - 1
	Fn4974(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
y:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bW&4 != 0 {
		goto an
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = aI + (b0|B)<<2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == -1 {
		goto ap
	}
	C = aK + aI
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == b1 {
		goto aq
	}
ar:
	aJ = C + 12
	goto ao
f:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA == 0 {
		goto as
	}
	O = aA
at:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(P+(bS|O)<<2)))
	if aB == -1 {
		goto q
	}
	Q = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aC == g {
		S = Q
		goto r
	}
	z = Q
	A = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(bT != O) != 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD != bU {
		goto s
	}
	m.StepsLeft = b - 1
	bV = Fn10583(m, A+16, g+16, aD)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		S = z
		goto r
	}
s:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aE == -1 {
		goto q
	}
	R = aE + P
	aF = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aF != g {
		z = R
		A = aF
		goto au
	}
	S = R
r:
	T = S
av:
	if T != 0 {
		goto aw
	}
	aG = 12715888
ax:
	n = aG
	goto h
D:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bL + 8
	goto A
C:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < J {
		g = j
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J <= 47 {
		goto ay
	}
az:
	x = j + 16
	aw = d + 28
	t = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	L = base.B2i32(bI == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(x+L))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		r = t
		goto d
	}
	ax = K - L
	ay = 10
	if base.B2i32(ay < ax)|base.B2i32(ax == ay)&base.B2i32(51 <= N) != 0 {
		r = t
		goto d
	}
	q = N - 48
	y = L + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if K == y {
		goto aB
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	az = (bK - 48) & 255
	if 9 < uint32(az) {
		r = t
		goto d
	}
	q = q*10 + az
	y = y + 1
	goto aA
B:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bG
	goto j
ay:
	if J != 45 {
		g = j
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bH-58)&255) < 246 {
		g = j
		goto f
	}
	goto az
aC:
	if r != 0 {
		goto j
	}
	g = j
	goto f
d:
	goto aC
aB:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 45 {
		goto aD
	}
	if q < 0 {
		r = t
		goto d
	}
aE:
	r = 1
	goto d
aD:
	if q-1 < 0 {
		r = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0 - q
	goto aE
E:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bP
	goto j
F:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = bO
	goto f
as:
	m.StepsLeft = b - 1
	bQ = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = bR
	goto at
q:
	T = 0
	goto av
aw:
	aG = T
	goto ax
an:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bX) <= uint32(B) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = bY + B<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bZ == 0 {
		goto g
	}
	n = aH
	goto h
aF:
	if U != 0 {
		n = U
		goto h
	}
	goto g
t:
	goto aF
ap:
	U = 0
	goto t
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if b2 == 0 {
		U = C
		goto t
	}
	goto ar
G:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = aM + 8
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if b3 == 0 {
		D = aN
		goto l
	}
	V = aN
	goto H
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, j, d, w, E, T, aQ, aR, s, aS, c, e, aT, k, aU, aV int32
	var aW, U, V, aX, aY, W, aZ, X, a0, t, n, o, F, Y, Z, a1 int32
	var p, G, a2, a3, a4, aa, ab, ac, ad, a5, a6, a7, a8, g, ae, H int32
	var a9, ba, x, af, ag, ah, bb, f, bc, ai, bd, be, bf, bg, bh, bi int32
	var bj, aj, bk, ak, bl, bm, al, am, bn, an, I, bo, bp, bq, br, ao int32
	var y, bs, bt, bu, z, ap, aq, ar, bv, as, J, bw, bx, by, bz, at int32
	var A, bA, h, bB, bC, bD, K, bE, au, bF, av, bG, bH, bI, bJ, aw int32
	var bK, bL, bM, u, ax, bN, bO, bP, bQ, bR, bS, L, bT, bU, ay, bV int32
	var bW, az, aA, aB, bX, bY, i, bZ, aC, b0, b1, aD, l, N, O, b2 int32
	var B, aE, v, b3, P, Q, aF, aG, q, C, b4, b5, aH, r, b6, D int32
	var b7, b8, b9, aI, ca, aJ, cb, cc, cd, ce, cf, cg, ch, aK, ci, aL int32
	var cj, ck, aM, cl, cm, cn, co, cp, cq, cr, cs, R, ct, aN, cu, aO int32
	var cv, cw, cx, aP int32
	var cy int64
	_, _, _ = be, bK, b7
	S = 0
	j = m.G0
	d = j + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E&6 != 0 {
		goto t
	}
	if E != 8 {
		goto u
	}
	T = l0 + w
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aQ != 0 {
		s = T
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, w, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 12715888
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	e = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aT - 7 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al == 10 {
		goto z
	}
	an = e
	I = al
A:
	switch I {
	case 0:
		ao = 8510066
		goto m
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	br = Fn667(m, I)
	a = m.M
	b = m.StepsLeft
	y = br
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8499392, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cr&6 == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ct == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	cu = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cu - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4646(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
i:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = cx + 28
E:
	m.G0 = d - -64
	m.StepsLeft = b
	return aP
t:
	s = l0 + w
	goto e
u:
	if E != 1 {
		s = S
		goto e
	}
	s = w
	goto e
a:
	m.StepsLeft = b
	return 0
x:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if z != 0 {
		goto F
	}
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aq == 10 {
		goto H
	}
	as = e
	J = aq
I:
	switch J {
	case 0:
		at = 8510066
		goto n
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	bz = Fn667(m, J)
	a = m.M
	b = m.StepsLeft
	A = bz
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	m.StepsLeft = b - 1
	Fn4472(m, 8499392, j+-48)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
y:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bt + 8
	goto v
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU&4 == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV != 0 {
		goto M
	}
N:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if U == 0-V {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4524(m, c, U+V, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = aZ + X<<(uint(W)%32)
	n = a0
	o = X
	F = aY << (uint(W) % 32)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6 + (o - a5)
	goto c
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = a8
	ae = S
	H = a7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a9&4 != 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = ba
	af = g + 24
S:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag == 0 {
		goto k
	}
	if ag != 10 {
		f = g
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bb != 1 {
		f = g
		goto p
	}
	f = ah + 8
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bc != 0 {
		goto T
	}
U:
	if x != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bg = Fn4551(m, c, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bj == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 == 0 {
		goto o
	}
	goto N
P:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if Y != 0 {
		goto W
	}
	ab = t
	ac = o
X:
	ad = 16
	t = ab
	n = n + ad
	o = ac
	F = F - ad
	goto O
W:
	if Y != 10 {
		p = n
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a1 != 1 {
		p = n
		goto q
	}
	p = Z + 8
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a2 != 0 {
		goto Y
	}
	aa = G
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ab = t + 16
	ac = o + 1
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = a4
	goto Z
R:
	x = ae
	af = g + 16
	goto S
k:
	g = af
	ae = x
	H = H - 1
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
	goto U
V:
	m.StepsLeft = b - 1
	be = Fn4537(m, c, x, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto k
z:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	an = am + 8
	I = bn
	goto A
m:
	y = ao
	goto h
C:
	ao = 8535465
	goto m
B:
	y = 8542427
	goto h
D:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = bq + 16
	goto h
aa:
	m.StepsLeft = b - 1
	h = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, z, e, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if h == 0 {
		goto ab
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ax != 0 {
		goto ac
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[53]))
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	L = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	if bU != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ay != 0 {
		goto ad
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aA
	aB = aA
ae:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bX == 10 {
		goto af
	}
	i = L
ag:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bZ != 0 {
		goto ah
	}
	aD = aB
ai:
	if aD&255 != 6 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < N {
		D = l
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N <= 47 {
		goto aj
	}
ak:
	B = l + 16
	aE = j + -20
	v = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	P = base.B2i32(b3 == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(B+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	aF = O - P
	aG = 10
	if base.B2i32(aG < aF)|base.B2i32(aF == aG)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	C = P + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	if O == C {
		goto am
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	aH = (b5 - 48) & 255
	if 9 < uint32(aH) {
		r = v
		goto d
	}
	q = q*10 + aH
	C = C + 1
	goto al
F:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+256))
	if ap != 0 {
		goto aa
	}
	goto G
H:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	J = bv
	goto I
n:
	A = at
	goto j
K:
	at = 8535465
	goto n
J:
	A = 8542427
	goto j
L:
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	A = by + 16
	goto j
ab:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bC&6 == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bE == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bF - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4646(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
l:
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	if bI == 0 {
		goto an
	}
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bM
	goto E
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bJ
	aw = 0
	m.StepsLeft = b - 1
	bK = Fn527(m, aw, aw, 8464685, j+-32)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ao
ac:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto r
ap:
	m.StepsLeft = b - 1
	Fn99(m, h)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
b:
	goto ap
g:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	if cp == 0 {
		goto r
	}
	goto b
aq:
	aM = 0
	m.StepsLeft = b - 1
	Fn4470(m, aM, 8527802, aM)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, h, j+-16)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[53]))
	if bW != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	switch az - 4 {
	case 0, 2:
		aB = az
		goto ae
	default:
		goto aq
	}
af:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	i = bY + 8
	goto ag
s:
	m.StepsLeft = b - 1
	Fn4647(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn4551(m, c, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ch == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = ci - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	aD = b1
	goto ai
f:
	m.StepsLeft = b - 1
	b7 = Fn4537(m, c, D, i)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if b9 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn4930(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto g
aj:
	if N != 45 {
		D = l
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((b2-58)&255) < 246 {
		D = l
		goto f
	}
	goto ak
ar:
	if r != 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = b6
	goto f
d:
	goto ar
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b4 == 45 {
		goto as
	}
	if q < 0 {
		r = v
		goto d
	}
at:
	r = 1
	goto d
as:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0 - q
	goto at
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, f, aT, e, h, P, p, aU, aV, q, Q, aW, aX, g, R, aY int32
	var aZ, S, a0, a1, r, a2, T, a3, U, a4, a5, d, a6, V, W, s int32
	var t, u, v, a7, a8, X, Y, w, a9, Z, i, ba, bb, aa, bc, bd int32
	var x, be, ab, bf, ac, bg, bh, bi, ad, bj, ae, af, bk, bl, j, ag int32
	var bm, bn, y, z, bo, ah, A, ai, k, l, bp, aj, bq, br, ak, B int32
	var al, C, D, c, bs, am, an, bt, bu, bv, ao, ap, aq, ar, as, bw int32
	var bx, by, at, bz, bA, E, bB, au, bC, av, bD, bE, aw, bF, bG, bH int32
	var ax, bI, bJ, F, bK, ay, bL, az, bM, bN, G, aA, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, H, bW, bX, bY, bZ, b0, aB, b1, b2, I, b3, aC int32
	var b4, aD, b5, b6, b7, aE, b8, b9, J, ca, aF, cb, aG, cc, cd, ce int32
	var cf, cg, ch, ci, aH, cj, ck, K, cl, aI, cm, aJ, cn, co, cp, cq int32
	var cr, aK, cs, ct, L, cu, aL, cv, aM, cw, cx, n, cy, cz, o, aN int32
	var aO, aP, cA, cB, cC, cD, N, cE, aQ, cF, aR, cG, cH, cI, O int32
	_ = bm
	aS = m.G0
	f = aS - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if P&6 != 0 {
		goto q
	}
	q = l0 + h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Q != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3722(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	g = 12715888
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 6 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 5 {
		goto g
	}
	V = d + 16
	W = 8437280
	if V == W {
		goto t
	}
	s = V
	t = W
	u = 5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto v
	}
	v = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[65]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[65]))))
	if X == Y {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
	w = X - Y
h:
	if w != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + a9
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ba&64 != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
	aa = 262
x:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bc&6 == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if be == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
e:
	O = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return O
q:
	if P == 2 {
		goto y
	}
	p = l0 + h
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aU != 10 {
		g = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aV + 8
	goto c
y:
	g = l0 + h
	goto c
r:
	if Q != 10 {
		g = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	g = aW + 8
	goto c
b:
	m.StepsLeft = b
	return 0
a:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = cI
	goto i
s:
	m.StepsLeft = b - 1
	Fn3235(m, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = S
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == S {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if bi&1 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if ad == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	ae = *(*int32)(unsafe.Add(a, uint32(bj+ad)))
	if ae != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bk = Fn711(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	j = bk
k:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto B
	}
	y = ag
C:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(z+(bo|y)<<2)))
	if ah == -1 {
		goto l
	}
	A = ah + z
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ai == d {
		C = A
		goto m
	}
	k = A
	l = ai
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bp != y) != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != bq {
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn10583(m, l+16, d+16, aj)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		C = k
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak == -1 {
		goto l
	}
	B = ak + z
	al = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if al != d {
		k = B
		l = al
		goto D
	}
	C = B
m:
	D = C
E:
	if D != 0 {
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619709, f)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = aK
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cs&6 == aK {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cu == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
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
t:
	w = 0
	goto h
v:
	w = 0
	goto h
w:
	aa = 6
	goto x
j:
	j = e + 132
	goto k
z:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		j = af
		goto k
	}
	goto A
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cz
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aN&65280 == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aO&15 != 8 {
		goto G
	}
	aP = 0
H:
	if aP == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
p:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cC&6 == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cE == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cF - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4646(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
f:
	O = l1 + 28
	goto i
B:
	m.StepsLeft = b - 1
	bm = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bn
	goto C
l:
	D = 0
	goto E
F:
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an&1 != 0 {
		goto J
	}
	if an&4 != 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bv = Fn4420(m, bu, am)
	a = m.M
	b = m.StepsLeft
	ao = bv
L:
	ap = ao
M:
	if ap == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw&2 != 0 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = 0
	if base.B2i32(G&2048 == aA)|G&16 == aA {
		goto P
	}
	H = aw
Q:
	if H&268435456 == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+308))
	if base.B2i32(bW == 0)|H&4096 != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bX != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	bY = Fn714(m, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if bY != -1 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b0)+8)) = aB
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b1&6 == aB {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b3 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4646(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	goto a
J:
	ao = 1
	goto L
K:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(bt == am)
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq&4 != 0 {
		goto R
	}
	ar = 8581714
S:
	if aq&1 != 0 {
		goto T
	}
	as = ar
U:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619575, f+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0+by)+8)) = at
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bz&6 == at {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bB == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bC - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4646(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
R:
	ar = 8540116
	goto S
T:
	as = 8606182
	goto U
O:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bF
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, f+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bH)+8)) = ax
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bI&6 == ax {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bK == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bL - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4646(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto a
d:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ce != 11 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn713(m, c, d, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ci)+8)) = aH
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cj&6 == aH {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + ck
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cl == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4646(m, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto a
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aE
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b8&6 == aE {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ca == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cb - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4646(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	goto a
P:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bP == 2 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn3250(m, c, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS == 2 {
		goto Y
	}
Z:
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	if bU != 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = bV
	goto Q
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G | 16
	goto X
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT & -17
	goto Z
G:
	aP = aO & 128
	goto H
I:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + 1
	goto p
}
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, d, c, e, I, aW, aX, aY, aZ, ad, ae, a0, a1, J, K, a2 int32
	var af, L, ag, z, A, a3, ah, a4, a5, ai, N, aj, O, P, a6, a7 int32
	var ak, a8, l, n, al, am, Q, R, an, a9, ao, g, ba, S, ap, B int32
	var aq, ar, T, bb, bc, o, as, at, bd, be, U, au, av, C, aw, ax int32
	var D, ay, V, az, p, aA, aB, bf, bg, bh, bi, E, W, i, f, h int32
	var q, F, bj, bk, bl, bm, X, bn, bo, bp, t, u, bq, br, bs, bt int32
	var v, bu, bv, aC, bw, Y, bx, by, bz, bA, bB, Z, bC, w, aD, aE int32
	var bD, aF, bE, bF, bG, aa, bH, aG, aH, bI, aI, bJ, aJ, bK, bL, bM int32
	var aK, bN, aL, x, r, aM, bO, bP, aN, aO, bQ, aP, bR, bS, s, bT int32
	var y, ab, bU, bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var j, b7, b8, b9, ca, aQ, aR, cb, ac, cc, cd, ce, aS, cf, cg, ch int32
	var ci, cj, aT, ck, k, cl, cm, cn, H, co, aU, cp, cq int32
	var cr int64
	_ = a0
	aV = m.G0
	d = aV - 48
	m.G0 = d
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if l2 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = aX
	f = aY
n:
	if 16 <= i {
		goto B
	}
	if i < 0 {
		goto C
	}
	aJ = 0
	if i == aJ {
		s = aJ
		goto c
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620846, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
D:
	*(*int32)(unsafe.Add(a, uint32(H))) = aU | 4
	m.StepsLeft = b - 1
	Fn4418(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cq & -5
	goto b
g:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bU&-1073741824 != 1073741824 {
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bV&64 != 0 {
		goto E
	}
	G = c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+19)))
	if bZ&64 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn4396(m, G, l1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b2&4 != 0 {
		c = G
		goto d
	}
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+208))
	if b4 == 0 {
		aT = y
		goto q
	}
	if y == 0 {
		goto G
	}
	j = y
H:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b7&4 == 0 {
		goto I
	}
	if ab != 0 {
		aT = j
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4404(m, ci, l1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
c:
	bT = *(*int32)(unsafe.Add(a, _consts[53]))
	if bT != 0 {
		goto b
	}
	y = 0
	ab = s
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		s = x
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(aM) {
		goto J
	}
	aP = r
K:
	m.StepsLeft = b - 1
	bR = Fn4559(m, aP, l1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != -1 {
		goto b
	}
	y = 0
	ab = 1
	goto g
h:
	aL = -1
	if l2 == 0 {
		x = aL
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	x = aL
	goto e
r:
	aK = 0
	if I != 0 {
		s = aK
		goto c
	}
	m.StepsLeft = b - 1
	Fn4393(m, l, e, l1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	s = aK
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto b
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aZ != 0 {
		goto L
	}
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a6 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 == 0 {
		goto h
	}
	ak = 0
	if I != 0 {
		s = ak
		goto c
	}
	m.StepsLeft = b - 1
	Fn4390(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = ak
	goto c
N:
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&14 == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[67]))
	if al == 0 {
		goto O
	}
	g = al
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ba == g {
		goto i
	}
	if n&8 != 0 {
		goto Q
	}
R:
	if n&4 != 0 {
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if g == 0 {
		goto T
	}
	au = 1
	if U == g {
		V = au
		goto t
	}
	av = U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if g != C {
		goto V
	}
	aw = 0
W:
	if aw != 0 {
		av = C
		goto U
	}
	if C != 0 {
		V = au
		goto t
	}
	ax = g
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if D != 0 {
		goto Y
	}
	ay = 0
Z:
	if ay != 0 {
		ax = D
		goto X
	}
	V = base.B2i32(D != 0)
t:
	az = V
aa:
	if az == 0 {
		goto r
	}
i:
	p = l
	aA = n
ab:
	if aA&16 != 0 {
		goto ac
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if bh != 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bi&33554431 != 0 {
		goto ae
	}
	E = 0
af:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if l2 == 0 {
		i = W
		f = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	i = W
	f = E
	goto n
L:
	ad = e + 88
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto ag
	}
	J = ae
ah:
	K = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K+(a2|J)<<2)))
	if af == -1 {
		goto u
	}
	L = af + K
	ag = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ag == l1 {
		O = L
		goto v
	}
	z = L
	A = ag
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(a3 != J) != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != a4 {
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn10583(m, A+16, l1+16, ah)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		O = z
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ai == -1 {
		goto u
	}
	N = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj != l1 {
		z = N
		A = aj
		goto ai
	}
	O = N
v:
	P = O
aj:
	if P != 0 {
		goto N
	}
	goto M
ag:
	m.StepsLeft = b - 1
	a0 = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = a1
	goto ah
u:
	P = 0
	goto aj
a:
	m.StepsLeft = b
	return
O:
	am = 12716208
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(am)))
	if Q == 0 {
		goto al
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto am
	}
an:
	am = Q + 32
	goto ak
ao:
	g = ao
	goto P
x:
	goto ao
al:
	ao = 0
	goto x
am:
	an = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if an|base.B2i32(a9 != 1) != 0 {
		ao = an
		goto x
	}
	goto an
Q:
	S = 0
	if base.B2i32(g == S)|base.B2i32(g == e) != 0 {
		o = S
		goto j
	}
	ap = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if g != B {
		goto aq
	}
	aq = 0
ar:
	if aq != 0 {
		ap = B
		goto ap
	}
	if B == 0 {
		o = S
		goto j
	}
	m.StepsLeft = b - 1
	ar = Fn4503(m, g+88, l1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if bb&4 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bc == g {
		o = T
		goto j
	}
y:
	o = 0
j:
	if o != 0 {
		goto as
	}
at:
	if n&1 != 0 {
		goto i
	}
	goto R
aq:
	aq = B
	goto ar
as:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = 16
	if base.B2i32(as&at == 0)|n&at != 0 {
		p = o
		aA = as
		goto ab
	}
	goto at
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bd != e {
		goto h
	}
	goto r
T:
	az = 0
	goto aa
V:
	aw = C
	goto W
Y:
	ay = base.B2i32(U != D)
	goto Z
ac:
	aB = -1
	if I != 0 {
		x = aB
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8605631, d+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = aB
	goto e
ad:
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto o
ae:
	E = p
	goto af
B:
	h = c + i
	q = 0
	if f == q {
		w = q
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F&7296 == 0 {
		w = q
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj != 0 {
		t = F
		u = q
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bk&1 != 0 {
		t = F
		u = q
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+208))
	if bm == 0 {
		t = F
		u = q
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn4396(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bo&4 == 0 {
		w = X
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = bp
	u = X
k:
	if t&128 == 0 {
		goto l
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bq == 0 {
		goto l
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if br&2 != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = m.G0
	v = bt - 16
	m.G0 = v
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620316, v)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.G0 = v + 16
	goto b
f:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 0 {
		goto au
	}
	aG = 1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aH&aG == 0 {
		y = w
		ab = aG
		goto g
	}
	if aH&4 == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bI) < 1073741824 {
		goto s
	}
	m.StepsLeft = b - 1
	aI = Fn4378(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aI != 0 {
		c = aI
		goto d
	}
	goto b
l:
	if t&7168 == 0 {
		w = u
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[67]))
	if aC == 0 {
		goto av
	}
	Y = aC
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Y == bx {
		goto ax
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if by&8 == 0 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	m.StepsLeft = b - 1
	bB = Fn4392(m, bA, Y)
	a = m.M
	b = m.StepsLeft
	Z = bB
z:
	if Z != 0 {
		w = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn3236(m, f, 8421981)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = b - 1
	bw = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	Y = bw
	goto aw
ax:
	Z = 1
	goto z
ay:
	Z = 0
	goto z
au:
	if aD != 10 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	aF = 0
	if base.B2i32(bD == aF)|base.B2i32(f == aF) != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3277(m, aE+24, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
A:
	cr = *(*int64)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn4647(m, d+32)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bH | 32
	goto b
C:
	x = i
	goto e
J:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bO&64 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = bP
aA:
	m.StepsLeft = b - 1
	aO = Fn4533(m, aN)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	aP = aO
	goto K
az:
	aN = r
	goto aA
E:
	m.StepsLeft = b - 1
	bW = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto F
q:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ck) < 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4378(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if aT == 0 {
		c = k
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+19)))
	if cn&64 == 0 {
		c = k
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn4396(m, k, l1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU&4 != 0 {
		c = k
		goto d
	}
	goto D
G:
	m.StepsLeft = b - 1
	b5 = Fn4396(m, c, l1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = b5
	goto H
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b9 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ca&64 != 0 {
		goto aB
	}
	aQ = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+208))
	ac = 0
	m.StepsLeft = b - 1
	Fn3205(m, cb, c, aR, ac, 1, d+32, ac, ac)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cd & -5
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		goto aD
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cg&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
aB:
	aQ = 6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5591(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, bX, c, bY, S, bZ, aA, b0, aB, b1, b2, p, aC, aD, aE, T int32
	var aF, aG, b3, aH, aI, U, aJ, b4, V, e, aK, b5, b6, b7, h, aL int32
	var W, aM, b8, aN, aO, b9, X, f, aP, ca, cb, cc, i, aQ, aR, aS int32
	var cd, aT, aU, ce, g, cf, cg, ch, aV, aW, aX, aY, Y, aZ, a0, a1 int32
	var a2, a3, Z, a4, a5, ci, a6, a7, a8, cj, a9, ck, cl, u, cm, cn int32
	var aa, ba, bb, j, q, bc, bd, v, co, be, bf, cp, bg, cq, r, ab int32
	var bh, bi, bj, s, ac, bk, bl, d, ad, ae, af, w, bm, bn, x, ag int32
	var cr, bo, bp, y, bq, ah, br, bs, z, A, B, ai, aj, ak, bt, cs int32
	var al, bu, bv, bw, bx, C, am, by, ct, an, bz, k, D, ao, ap, bA int32
	var bB, E, bC, bD, F, aq, bE, cu, ar, bF, bG, l, t, as, G, H int32
	var bH, bI, at, I, cv, bJ, bK, J, bL, bM, bN, bO, bP, bQ, cw, cx int32
	var bR, bS, bT, K, au, bU, cy, cz, av, bV, n, aw, ax, ay, az, bW int32
	var cA, cB, cC, cD, cE, cF, o, L, N, O, P, cG, cH, cI, cJ, cK int32
	var cL, Q int32
	_ = cw
	R = 0
	bX = m.G0
	c = bX - 48
	m.G0 = c
	if l0 == R {
		Q = c
		goto e
	}
	if l1 != 3 {
		goto u
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if S <= 2 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aA != 0 {
		goto w
	}
x:
	aB = S - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aB
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	T = b1
	aF = S
	aG = aB
y:
	b3 = *(*int32)(unsafe.Add(b, uint32(T+aF<<2-8)))
	aH = T
	aI = b3
	U = aG
z:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aI
	aJ = aH + U<<2
	b4 = *(*int32)(unsafe.Add(b, uint32(aJ)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = 0
	V = U
	e = b4
A:
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aK == 0 {
		h = V
		goto i
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(aK)))
	if b5 == 4 {
		h = V
		goto i
	}
	m.StepsLeft = a - 1
	Fn5580(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = b7
i:
	if h <= 0 {
		goto B
	}
	aL = 1
	W = h - aL
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = W
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != aL {
		goto C
	}
	aN = 0
D:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aN
	aO = aM + W<<2
	b9 = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aO))) = 0
	X = W
	f = b9
E:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aP == 0 {
		i = X
		goto j
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aP)))
	if ca == 4 {
		i = X
		goto j
	}
	m.StepsLeft = a - 1
	Fn5580(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = cc
j:
	if i <= 0 {
		goto F
	}
	aQ = 1
	aR = i - aQ
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aR
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != aQ {
		goto G
	}
	aT = 0
H:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aT
	aU = aS + aR<<2
	ce = *(*int32)(unsafe.Add(b, uint32(aU)))
	*(*int32)(unsafe.Add(b, uint32(aU))) = 0
	g = ce
I:
	cf = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cf != 0 {
		o = l0
		L = c
		N = g
		O = f
		P = e
		goto f
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ch = *(*int32)(unsafe.Add(b, uint32(cg)+204))
	if ch == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if aV == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	aW = Fn10596(m, aV)
	b = m.M
	a = m.StepsLeft
	aX = 0
	if aX < aW {
		goto K
	}
	aY = aX
L:
	Y = aY
M:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if a0 == aZ {
		goto N
	}
	m.StepsLeft = a - 1
	a1 = Fn10596(m, a0)
	b = m.M
	a = m.StepsLeft
	a2 = 0
	if a2 < a1 {
		goto O
	}
	a3 = a2
P:
	Z = a3
Q:
	if base.B2i32(Y == aZ)|base.B2i32(Z == 0) != 0 {
		goto k
	}
	a4 = -1
	a5 = 10
	ci = base.I32_div_u_s(Z, a5)
	a6 = 1
	a7 = ci + a6
	a8 = base.I32_div_u_s(Y, a5)
	cj = base.I32_div_u_s(a4, a7)
	if uint32(cj) <= uint32(a8) {
		goto R
	}
	a9 = a7 * (a8 + a6)
S:
	m.StepsLeft = a - 1
	ck = Fn5592(m, l0, a9)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck < 0 {
		o = l0
		L = c
		N = g
		O = f
		P = e
		goto f
	}
k:
	m.StepsLeft = a - 1
	u = Fn5123(m, 50)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if u == 0 {
		goto T
	}
	aa = *(*int32)(unsafe.Add(b, uint32(e)+24))
	ba = 0
	if aa == ba {
		goto U
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bb == 0 {
		goto V
	}
	j = aa
	q = bb
	bc = ba
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = j + 1
	if 0 <= base.I32_extend8_s(q) {
		r = bd
		goto g
	}
	v = -1
	co = int32(*(*int8)(unsafe.Add(b, uint32(bd))))
	if -65 < co {
		s = v
		goto c
	}
	be = j + 2
	bf = 224
	if q&bf != bf {
		r = be
		goto g
	}
	cp = int32(*(*int8)(unsafe.Add(b, uint32(be))))
	if -65 < cp {
		s = v
		goto c
	}
	bg = 240
	if q&bg == bg {
		goto X
	}
	r = j + 3
g:
	ab = bc + 1
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bh != 0 {
		j = r
		q = bh
		bc = ab
		goto W
	}
	bi = 0
	if bi < ab {
		goto Y
	}
	bj = bi
Z:
	s = bj
c:
	ac = s
l:
	bk = *(*int32)(unsafe.Add(b, uint32(g)+24))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if bl == 0 {
		n = l0
		aw = c
		ax = g
		ay = f
		az = e
		goto m
	}
	d = bk
	ad = bl
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	af = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if base.B2i32(af == ae)|base.B2i32(d == ae) != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if w == 0 {
		y = d
		goto h
	}
	bm = d + 1
	bn = 0
	if base.B2i32(w&64 == bn)|base.B2i32(bn <= base.I32_extend8_s(w)) != 0 {
		y = bm
		goto h
	}
	x = bm
	ag = w
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cr == 0 {
		y = x
		goto h
	}
	bo = 1
	bp = x + bo
	if ag&32 != 0 {
		x = bp
		ag = ag << (uint(bo) % 32)
		goto ab
	}
	y = bp
h:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if bq == 0 {
		goto b
	}
	ah = y - d
	br = 0
	if br < ah {
		goto ac
	}
	bs = br
ad:
	z = af
	A = bq
	B = ae
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(ah <= 0)|base.B2i32(d == z) != 0 {
		goto n
	}
	ai = z
	aj = d
	ak = bs - 1
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bt != cs {
		goto ag
	}
	if ak == 0 {
		goto n
	}
	al = 1
	if bt != 0 {
		ai = ai + al
		aj = aj + al
		ak = ak - al
		goto af
	}
n:
	bu = 0
	if bu < B {
		goto ah
	}
	bv = bu
ai:
	k = bv
aj:
	if 0 <= k {
		goto ak
	}
	t = d
al:
	if t != 0 {
		goto am
	}
	bQ = 0
an:
	m.StepsLeft = a - 1
	cw = Fn5136(m, u, t, bQ)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
o:
	bR = d + 1
	if 0 <= base.I32_extend8_s(ad) {
		av = bR
		goto p
	}
	bS = ad & 255
	bT = 192
	if bS&bT == bT {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8560824
	m.StepsLeft = a - 1
	Fn5521(m, l0, 21, 8736387, c+16)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	n = l0
	aw = c
	ax = g
	ay = f
	az = e
m:
	m.StepsLeft = a - 1
	bW = Fn5125(m, u)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if bW == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	cC = Fn5581(m, n, bW)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, n, cC)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn5126(m, u)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	o = n
	L = aw
	N = ax
	O = ay
	P = az
f:
	cG = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5526(m, cG, N)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5526(m, cI, O)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5526(m, cK, P)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Q = L
e:
	m.G0 = Q + 48
	m.StepsLeft = a
	return
u:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8432232
	m.StepsLeft = a - 1
	Fn5521(m, l0, 12, 8736387, c+32)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY == 0 {
		Q = c
		goto e
	}
a:
	m.StepsLeft = a
	return
v:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8466237
	m.StepsLeft = a - 1
	Fn5521(m, l0, 23, 8736387, c)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Q = c
	goto e
ar:
	m.StepsLeft = a - 1
	Fn5580(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p <= 0 {
		goto as
	}
	aC = 1
	aD = p - aC
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aD
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == aC {
		aH = aE
		aI = R
		U = 0
		goto z
	}
	T = aE
	aF = p
	aG = aD
	goto y
w:
	b0 = *(*int32)(unsafe.Add(b, uint32(aA)))
	if b0 != 4 {
		goto ar
	}
	goto x
as:
	V = p
	e = R
	goto A
B:
	X = h
	f = 0
	goto E
C:
	b8 = *(*int32)(unsafe.Add(b, uint32(aM+h<<2-8)))
	aN = b8
	goto D
F:
	g = 0
	goto I
G:
	cd = *(*int32)(unsafe.Add(b, uint32(aS+i<<2-8)))
	aT = cd
	goto H
J:
	Y = 0
	goto M
K:
	aY = aW
	goto L
N:
	Z = 0
	goto Q
O:
	a3 = a1
	goto P
R:
	a9 = a4
	goto S
T:
	m.StepsLeft = a - 1
	Fn5519(m, l0)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	o = l0
	L = c
	N = g
	O = f
	P = e
	goto f
U:
	ac = -1
	goto l
V:
	ac = 0
	goto l
X:
	if q&248 != 240 {
		s = v
		goto c
	}
	cq = int32(*(*int8)(unsafe.Add(b, uint32(j)+3)))
	if -65 < cq {
		s = v
		goto c
	}
	r = j + 4
	goto g
Y:
	bj = ab
	goto Z
at:
	n = l0
	aw = c
	ax = g
	ay = f
	az = e
	goto m
b:
	k = -1
	goto aj
ac:
	bs = ah
	goto ad
ag:
	bw = z + 1
	if 0 <= base.I32_extend8_s(A) {
		an = bw
		goto r
	}
	bx = 192
	if A&bx != bx {
		goto b
	}
	C = bw
	am = A
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am&64 == 0 {
		an = C
		goto r
	}
	by = 1
	ct = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if ct < -64 {
		C = C + by
		am = am << (uint(by) % 32)
		goto au
	}
	goto b
ah:
	bv = B
	goto ai
r:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bz != 0 {
		z = an
		A = bz
		B = B + 1
		goto ae
	}
	goto b
ak:
	if ac <= k {
		goto o
	}
	D = 0
	ao = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if base.B2i32(ao == D)|base.B2i32(k < D) == D {
		goto av
	}
	bG = D
aw:
	l = bG
d:
	if l == 0 {
		goto o
	}
	t = l
	goto al
av:
	if k == 0 {
		l = ao
		goto d
	}
	ap = ao
	bA = k
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if E == bB {
		l = bB
		goto d
	}
	bC = ap + 1
	if 0 <= base.I32_extend8_s(E) {
		ar = bC
		goto s
	}
	bD = 192
	if E&bD != bD {
		l = 0
		goto d
	}
	F = bC
	aq = E
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq&64 == 0 {
		ar = F
		goto s
	}
	bE = 1
	cu = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	if cu < -64 {
		F = F + bE
		aq = aq << (uint(bE) % 32)
		goto ay
	}
	l = 0
	goto d
az:
	bG = ar
	goto aw
s:
	bF = bA - 1
	if bF != 0 {
		ap = ar
		bA = bF
		goto ax
	}
	goto az
am:
	as = 1
	G = t
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if H == 0 {
		bM = G
		goto aB
	}
	bH = G + 1
	bI = 0
	if base.B2i32(H&64 == bI)|base.B2i32(bI <= base.I32_extend8_s(H)) != 0 {
		J = bH
		goto t
	}
	at = H
	I = bH
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cv == 0 {
		J = I
		goto t
	}
	bJ = 1
	bK = I + bJ
	if at&32 != 0 {
		at = at << (uint(bJ) % 32)
		I = bK
		goto aC
	}
	J = bK
t:
	bL = 1
	if bL < as {
		as = as - bL
		G = J
		goto aA
	}
	bM = J
aB:
	bN = bM - t
	bO = 0
	if bO < bN {
		goto aD
	}
	bP = bO
aE:
	bQ = bP
	goto an
aD:
	bP = bN
	goto aE
p:
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bV != 0 {
		d = av
		ad = bV
		goto aa
	}
	goto at
ao:
	K = bR
	au = bS
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au&64 == 0 {
		av = K
		goto p
	}
	bU = 1
	cy = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	if cy < -64 {
		K = K + bU
		au = au << (uint(bU) % 32)
		goto aF
	}
	goto ap
aq:
	m.StepsLeft = a - 1
	Fn5519(m, n)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn5735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cb, cc, I, aO, J, K, aP, cd, aQ, k, aR, L, aS, N, O, aT int32
	var ce, aU, l, cf, aV, cg, P, aW, Q, R, aX, ch, aY, n, aZ, S int32
	var a0, T, U, a1, ci, a2, o, cj, a3, ck, V, a4, W, X, a5, cl int32
	var a6, p, cm, Y, a7, Z, aa, a8, cn, a9, q, co, r, cp, cq, ba int32
	var c, cr, cs, ab, bb, ac, ad, bc, ct, bd, s, be, ae, bf, af, ag int32
	var bg, cu, bh, t, cv, bi, cw, ah, bj, ai, aj, bk, cx, bl, u, bm int32
	var ak, bn, al, am, bo, cy, bp, v, cz, bq, cA, an, br, ao, ap, bs int32
	var cB, bt, w, bu, aq, bv, ar, as, bw, cC, bx, x, cD, by, cE, at int32
	var bz, au, av, bA, cF, bB, y, cG, aw, bC, ax, ay, bD, cH, bE, z int32
	var cI, A, cJ, f, cK, bF, B, bG, cL, bH, bI, g, bJ, bK, az, bL int32
	var cM, h, C, aA, aB, aC, bM, cN, bN, bO, bP, aD, cO, cP, bQ, cQ int32
	var cR, cS, e, cT, cU, bR, bS, aE, aF, bT, cV, bU, D, cW, cX, bV int32
	var cY, aG, bW, aH, aI, bX, cZ, bY, E, c0, bZ, c1, c2, c3, b0, c4 int32
	var b1, c5, c6, F, b2, aJ, aK, b3, c7, b4, G, c8, c9, b5, da, db int32
	var dc, i, b6, j, aL, H, dd, aM, b7, de, df, b8, dg, d, b9, aN int32
	var ca int32
	cb = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cb == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cc != 1 {
		c = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aO = 8553823
	if I == aO {
		goto E
	}
	if I == 0 {
		goto F
	}
	J = I
	K = aO
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aP != cd {
		goto H
	}
	aQ = 1
	if aP != 0 {
		J = J + aQ
		K = K + aQ
		goto G
	}
	k = 1
e:
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if k != 0 {
		goto I
	}
	aV = aR
J:
	if aV == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cg != 1 {
		c = l2
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aW = 8553828
	if P == aW {
		goto K
	}
	if P == 0 {
		goto L
	}
	Q = P
	R = aW
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aX != ch {
		goto N
	}
	aY = 1
	if aX != 0 {
		Q = Q + aY
		R = R + aY
		goto M
	}
	n = 1
f:
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if n != 0 {
		goto O
	}
	a3 = aZ
P:
	if a3 == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if ck != 1 {
		c = l2
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	a4 = 8553918
	if V == a4 {
		goto Q
	}
	if V == 0 {
		goto R
	}
	W = V
	X = a4
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if a5 != cl {
		goto T
	}
	a6 = 1
	if a5 != 0 {
		W = W + a6
		X = X + a6
		goto S
	}
	p = 1
g:
	if p == 0 {
		c = l2
		goto d
	}
	cm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(b, uint32(cm)+8))
	a7 = 8679737
	if Y == a7 {
		goto U
	}
	if Y == 0 {
		goto V
	}
	Z = Y
	aa = a7
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if a8 != cn {
		goto X
	}
	a9 = 1
	if a8 != 0 {
		Z = Z + a9
		aa = aa + a9
		goto W
	}
	q = 1
h:
	if q == 0 {
		c = l2
		goto d
	}
y:
	co = *(*int32)(unsafe.Add(b, uint32(l2)))
	switch co - 4 {
	case 0, 5:
		c = l2
		goto d
	default:
	}
	m.StepsLeft = a - 1
	r = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if r == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(r)+28)) = l2
	cq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if cq&1 != 0 {
		goto Z
	}
	ba = 4
aa:
	*(*int32)(unsafe.Add(b, uint32(r))) = ba
	c = r
d:
	cr = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cr == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cs != 1 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bb = 8553823
	if ab == bb {
		goto ab
	}
	if ab == 0 {
		goto ac
	}
	ac = ab
	ad = bb
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bc != ct {
		goto ae
	}
	bd = 1
	if bc != 0 {
		ac = ac + bd
		ad = ad + bd
		goto ad
	}
	s = 1
i:
	be = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if s != 0 {
		goto af
	}
	bi = be
ag:
	if bi == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cw != 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bj = 8553828
	if ah == bj {
		goto ah
	}
	if ah == 0 {
		goto ai
	}
	ai = ah
	aj = bj
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bk != cx {
		goto ak
	}
	bl = 1
	if bk != 0 {
		ai = ai + bl
		aj = aj + bl
		goto aj
	}
	u = 1
j:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u != 0 {
		goto al
	}
	bq = bm
am:
	if bq == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cA != 1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	br = 8553918
	if an == br {
		goto an
	}
	if an == 0 {
		goto ao
	}
	ao = an
	ap = br
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bs != cB {
		goto aq
	}
	bt = 1
	if bs != 0 {
		ao = ao + bt
		ap = ap + bt
		goto ap
	}
	w = 1
k:
	bu = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if w != 0 {
		goto ar
	}
	by = bu
as:
	if by == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cE != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bz = 8568250
	if at == bz {
		goto at
	}
	if at == 0 {
		goto au
	}
	au = at
	av = bz
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bA != cF {
		goto aw
	}
	bB = 1
	if bA != 0 {
		au = au + bB
		av = av + bB
		goto av
	}
	y = 1
l:
	if y == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aw = *(*int32)(unsafe.Add(b, uint32(cG)+8))
	bC = 8679737
	if aw == bC {
		goto ax
	}
	if aw == 0 {
		goto ay
	}
	ax = aw
	ay = bC
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bD != cH {
		goto aA
	}
	bE = 1
	if bD != 0 {
		ax = ax + bE
		ay = ay + bE
		goto az
	}
	z = 1
m:
	if z == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(b, uint32(l2)))
	if cI == 17 {
		i = l2
		goto z
	}
	m.StepsLeft = a - 1
	A = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if A != 0 {
		goto aB
	}
	m.StepsLeft = a
	return 0
c:
	if l2 != d {
		goto aC
	}
aD:
	m.StepsLeft = a
	return d
aE:
	b8 = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1007, 8726515, b8, b8)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = i
	goto c
b:
	de = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1006, 8732711, de, 0)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
E:
	k = 1
	goto e
F:
	k = 0
	goto e
H:
	k = 0
	goto e
I:
	L = *(*int32)(unsafe.Add(b, uint32(aR)+8))
	aS = 8679737
	if L == aS {
		goto aF
	}
	if L == 0 {
		goto aG
	}
	N = L
	O = aS
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aT != ce {
		goto aI
	}
	aU = 1
	if aT != 0 {
		N = N + aU
		O = O + aU
		goto aH
	}
	l = 1
n:
	if l != 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aV = cf
	goto J
aF:
	l = 1
	goto n
aG:
	l = 0
	goto n
aI:
	l = 0
	goto n
K:
	n = 1
	goto f
L:
	n = 0
	goto f
N:
	n = 0
	goto f
O:
	S = *(*int32)(unsafe.Add(b, uint32(aZ)+8))
	a0 = 8679737
	if S == a0 {
		goto aJ
	}
	if S == 0 {
		goto aK
	}
	T = S
	U = a0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if a1 != ci {
		goto aM
	}
	a2 = 1
	if a1 != 0 {
		T = T + a2
		U = U + a2
		goto aL
	}
	o = 1
o:
	if o != 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	a3 = cj
	goto P
aJ:
	o = 1
	goto o
aK:
	o = 0
	goto o
aM:
	o = 0
	goto o
Q:
	p = 1
	goto g
R:
	p = 0
	goto g
T:
	p = 0
	goto g
U:
	q = 1
	goto h
V:
	q = 0
	goto h
X:
	q = 0
	goto h
a:
	m.StepsLeft = a
	return 0
Y:
	m.StepsLeft = a
	return 0
Z:
	ba = 9
	goto aa
ab:
	s = 1
	goto i
ac:
	s = 0
	goto i
ae:
	s = 0
	goto i
z:
	b6 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b6 == 0 {
		goto aE
	}
	j = 0
	aL = b6
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn5735(m, l0, aL, i)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if H == 0 {
		aM = j
		goto A
	}
	if j != 0 {
		goto aO
	}
aP:
	aM = H
A:
	b7 = *(*int32)(unsafe.Add(b, uint32(aL)+24))
	if b7 != 0 {
		j = aM
		aL = b7
		goto aN
	}
	d = i
	goto c
aB:
	*(*int32)(unsafe.Add(b, uint32(A))) = 17
	*(*int32)(unsafe.Add(b, uint32(A)+28)) = l2
	i = A
	goto z
aQ:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	b0 = Fn5470(m, l1, 8443297)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = b0
	if b0 == 0 {
		goto aR
	}
aS:
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if c6&1 == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if F == 0 {
		goto p
	}
	b2 = 8442984
	if F == b2 {
		goto aT
	}
	if F == 0 {
		goto aU
	}
	aJ = F
	aK = b2
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b3 != c7 {
		goto aW
	}
	b4 = 1
	if b3 != 0 {
		aJ = aJ + b4
		aK = aK + b4
		goto aV
	}
	G = 1
q:
	if G == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1122, 8743464, c8, 0)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
p:
	b5 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b5 == 0 {
		d = c
		goto c
	}
	da = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	db = Fn5738(m, l0, b5, base.B2i32(da == 9))
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = db
	d = c
	goto c
aX:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if bZ == 0 {
		d = c
		goto c
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c2 = Fn5738(m, l0, bZ, base.B2i32(c1 == 9))
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c2
	d = c
	goto c
aY:
	m.StepsLeft = a - 1
	f = Fn5441(m, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bF = 0
	if f == bF {
		goto r
	}
	B = bF
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = f + B
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	bH = cL - 9
	bI = 0
	if base.B2i32(23 < uint32(bH))|base.B2i32(int32(1)<<(uint(bH)%32)&8388627 == bI) == bI {
		goto a0
	}
	if B == 0 {
		goto a1
	}
	h = f
	C = bG
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	switch aA {
	case 0:
		aD = h
		goto s
	default:
		bN = aA
		bO = C
	case 9, 10, 13, 32:
		goto a3
	}
a4:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(bN)
	bP = 1
	h = h + bP
	C = bO + bP
	goto a2
af:
	ae = *(*int32)(unsafe.Add(b, uint32(be)+8))
	bf = 8679737
	if ae == bf {
		goto a5
	}
	if ae == 0 {
		goto a6
	}
	af = ae
	ag = bf
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bg != cu {
		goto a8
	}
	bh = 1
	if bg != 0 {
		af = af + bh
		ag = ag + bh
		goto a7
	}
	t = 1
t:
	if t != 0 {
		goto aY
	}
	cv = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bi = cv
	goto ag
a5:
	t = 1
	goto t
a6:
	t = 0
	goto t
a8:
	t = 0
	goto t
ah:
	u = 1
	goto j
ai:
	u = 0
	goto j
ak:
	u = 0
	goto j
al:
	ak = *(*int32)(unsafe.Add(b, uint32(bm)+8))
	bn = 8679737
	if ak == bn {
		goto a9
	}
	if ak == 0 {
		goto ba
	}
	al = ak
	am = bn
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bo != cy {
		goto bc
	}
	bp = 1
	if bo != 0 {
		al = al + bp
		am = am + bp
		goto bb
	}
	v = 1
u:
	if v != 0 {
		goto aX
	}
	cz = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bq = cz
	goto am
a9:
	v = 1
	goto u
ba:
	v = 0
	goto u
bc:
	v = 0
	goto u
an:
	w = 1
	goto k
ao:
	w = 0
	goto k
aq:
	w = 0
	goto k
ar:
	aq = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	bv = 8679737
	if aq == bv {
		goto bd
	}
	if aq == 0 {
		goto be
	}
	ar = aq
	as = bv
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bw != cC {
		goto bg
	}
	bx = 1
	if bw != 0 {
		ar = ar + bx
		as = as + bx
		goto bf
	}
	x = 1
v:
	if x != 0 {
		goto aQ
	}
	cD = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	by = cD
	goto as
bd:
	x = 1
	goto v
be:
	x = 0
	goto v
bg:
	x = 0
	goto v
at:
	y = 1
	goto l
au:
	y = 0
	goto l
aw:
	y = 0
	goto l
ax:
	z = 1
	goto m
ay:
	z = 0
	goto m
aA:
	z = 0
	goto m
bh:
	m.StepsLeft = a - 1
	cP = Fn10729(m, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	if cP == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if bQ != 0 {
		goto bi
	}
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1019, 8742159, f, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	e = Fn5470(m, l1, 8443297)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bR = 0
	if base.B2i32(cU&1 == bR)|base.B2i32(e == bR) != 0 {
		goto C
	}
	bS = 8442984
	if e == bS {
		goto bj
	}
	if e == 0 {
		goto bk
	}
	aE = e
	aF = bS
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bT != cV {
		goto bm
	}
	bU = 1
	if bT != 0 {
		aE = aE + bU
		aF = aF + bU
		goto bl
	}
	D = 1
w:
	if D == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1122, 8743464, e, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
C:
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bV = 0
	if base.B2i32(cX&1 == bV)|base.B2i32(e == bV) != 0 {
		d = c
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cY != 0 {
		d = c
		goto c
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+8))
	bW = 8443007
	if aG == bW {
		goto bn
	}
	if aG == 0 {
		goto bo
	}
	aH = aG
	aI = bW
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bX != cZ {
		goto bq
	}
	bY = 1
	if bX != 0 {
		aH = aH + bY
		aI = aI + bY
		goto bp
	}
	E = 1
x:
	if E == 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1121, 8743419, e, 0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = c
	goto c
r:
	goto bh
a0:
	B = B + 1
	goto aZ
s:
	cO = 0
	*(*uint8)(unsafe.Add(b, uint32(aD))) = uint8(cO)
	goto r
a1:
	g = f
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch bJ {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		goto br
	}
	g = g + 1
	goto D
br:
	bK = bJ
	az = g
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch bK & 255 {
	case 0:
		aD = g
		goto s
	default:
	case 9, 10, 13, 32:
		goto bt
	}
	g = az
	goto D
bt:
	bL = az + 1
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	bK = cM
	az = bL
	goto bs
a3:
	aB = aA
	aC = C
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aB & 255 {
	case 0:
		aD = h
		goto s
	default:
		bN = aB
		bO = aC
		goto a4
	case 9, 10, 13, 32:
	}
	bM = aC + 1
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	aB = cN
	aC = bM
	goto bu
bi:
	cQ = *(*int32)(unsafe.Add(b, uint32(bQ)+8))
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1019, 8742043, cQ, f)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto B
bj:
	D = 1
	goto w
bk:
	D = 0
	goto w
bm:
	D = 0
	goto w
bn:
	E = 1
	goto x
bo:
	E = 0
	goto x
bq:
	E = 0
	goto x
aR:
	b1 = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1057, 8740501, b1, b1)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aS
aT:
	G = 1
	goto q
aU:
	G = 0
	goto q
aW:
	G = 0
	goto q
aO:
	if i == H {
		aM = j
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(j)+32)) = H
	goto aP
aC:
	b9 = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if b9 == 0 {
		goto bv
	}
	aN = b9
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aN)+32))
	if ca != 0 {
		aN = ca
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(aN)+32)) = d
	goto aD
bv:
	*(*int32)(unsafe.Add(b, uint32(l2)+40)) = d
	m.StepsLeft = a
	return d
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, i, p, j, k, q, E, r, d, F, l, s, n, o, t int32
	var G, u, e, v, H, I, w, J, K, x, L, f, N, y, z, g int32
	var h, c, O, P, Q, A, B int32
	C = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if D != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = 8410568
	if i == p {
		goto f
	}
	if i == 0 {
		goto g
	}
	j = i
	k = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != E {
		goto i
	}
	r = 1
	if q != 0 {
		j = j + r
		k = k + r
		goto h
	}
	d = 1
c:
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(b, uint32(F)+8))
	s = 8679737
	if l == s {
		goto j
	}
	if l == 0 {
		goto k
	}
	n = l
	o = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if t != G {
		goto m
	}
	u = 1
	if t != 0 {
		n = n + u
		o = o + u
		goto l
	}
	e = 1
d:
	if e != 0 {
		goto n
	}
b:
	v = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1028, 8742472, v, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
n:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if I != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if K == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	f = Fn5692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 2
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y == 0 {
		goto e
	}
	if l2 != 0 {
		goto s
	}
	z = 4
t:
	g = 0
	h = y
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn5692(m, l0, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	m.StepsLeft = a - 1
	P = Fn5735(m, l0, h, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto v
	}
	A = g
w:
	B = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if B != 0 {
		g = A
		h = B
		goto u
	}
e:
	m.StepsLeft = a
	return f
f:
	d = 1
	goto c
g:
	d = 0
	goto c
i:
	d = 0
	goto c
j:
	e = 1
	goto d
k:
	e = 0
	goto d
m:
	e = 0
	goto d
a:
	m.StepsLeft = a
	return 0
o:
	w = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1029, 8742498, w, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	x = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, l1, 1027, 8728663, x, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return 0
s:
	z = 9
	goto t
v:
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = c
y:
	A = c
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = c
	goto y
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, aL, aM, S, aN, n, T, aO, d, aP, aQ, U, V, W, aR int32
	var aS, aT, aU, X, aV, Y, Z, aW, o, aa, ab, ac, ad, aX, aY, aZ int32
	var a0, a1, ae, a2, a3, a4, a5, a6, a7, a8, a9, A, ba, bb, af, k int32
	var bc, ag, bd, be, ah, l, bf, p, bg, c, bh, q, bi, bj, bk, bl int32
	var r, bm, ai, bn, B, s, bo, C, bp, bq, D, aj, br, ak, al, am int32
	var an, ao, ap, h, bs, bt, t, bu, aq, bv, bw, ar, bx, by, bz, bA int32
	var u, bB, i, as, bC, bD, E, bE, at, bF, bG, bH, F, au, bI, bJ int32
	var bK, bL, av, aw, bM, ax, ay, bN, G, az, H, I, aA, bO, aB, v int32
	var J, aC, K, L, aD, bP, aE, w, N, aF, O, P, aG, bQ, aH, x int32
	var bR, bS, Q, bT, bU, R, aI, bV, bW, y, aJ, aK, bX, bY, bZ, j int32
	var e, f, b0 int32
	g = 0
	z = -1
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		j = z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aL - 1000 {
	case 0, 1, 2, 3, 7:
		goto r
	case 4:
		at = 34
		goto k
	case 5, 9, 10, 11:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	default:
		e = g
		f = l2
	}
c:
	if l2 != 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5814(m, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 1717
b:
	m.StepsLeft = b
	return j
l:
	aJ = 1717
	aK = 0
	m.StepsLeft = b - 1
	Fn5822(m, d, aJ, ab, l0, 8704617, aa, y, aK, aK)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if y == 0 {
		j = aJ
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	bV = Fn5036(m, aI, 8695286)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = bV
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	e = g
	f = l2
	goto c
n:
	j = -1
	goto b
x:
	m.StepsLeft = b - 1
	Fn5814(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = 8532755
	if G == az {
		goto y
	}
	if G == 0 {
		goto z
	}
	H = G
	I = az
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aA != bO {
		goto B
	}
	aB = 1
	if aA != 0 {
		H = H + aB
		I = I + aB
		goto A
	}
	v = 1
f:
	if v != 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = 8569452
	if J == aC {
		goto D
	}
	if J == 0 {
		goto E
	}
	K = J
	L = aC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aD != bP {
		goto G
	}
	aE = 1
	if aD != 0 {
		K = K + aE
		L = L + aE
		goto F
	}
	w = 1
g:
	if w != 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = 8541898
	if N == aF {
		goto I
	}
	if N == 0 {
		goto J
	}
	O = N
	P = aF
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG != bQ {
		goto L
	}
	aH = 1
	if aG != 0 {
		O = O + aH
		P = P + aH
		goto K
	}
	x = 1
h:
	if x != 0 {
		goto M
	}
	if l2 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = 0
	m.StepsLeft = b - 1
	Fn5822(m, l2, 1717, bR, l1, 8576074, bS, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	bF = Fn5983(m, at)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = 0
	m.StepsLeft = b - 1
	au = Fn5992(m, bF, bH, l0+32, F, F, 1, F)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if au == 0 {
		e = g
		f = l2
		goto c
	}
	if au < 0 {
		goto N
	}
	if l2 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = av - 1000
	if uint32(aw) <= 11 {
		goto O
	}
	ax = 8466954
P:
	if av == 1004 {
		goto Q
	}
	ay = 8473021
R:
	m.StepsLeft = b - 1
	Fn5822(m, l2, 1717, bK, l1, 8704865, bL, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
s:
	at = 33
	goto k
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	bf = m.G0
	p = bf - 16
	m.G0 = p
	if ah == l {
		i = l
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		i = l
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	m.StepsLeft = b - 1
	q = Fn5022(m, ah)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bl = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	r = Fn5056(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	if r == 0 {
		u = l
		goto j
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	m.StepsLeft = b - 1
	Fn5057(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bo == 124 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ak = s
	al = br
U:
	if al == 0 {
		goto o
	}
	am = ak
V:
	an = 1450
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = 8438959
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	h = 0
	m.StepsLeft = b - 1
	bs = Fn5494(m, h, h, h, h, h, 14, an, 3, h, ap, ao, h, am-ao, 8735765, p)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 <= bs {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	t = 0
	m.StepsLeft = b - 1
	Fn5484(m, t, t, t, 14, t)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
o:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != 0 {
		u = aq
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = 2
	m.StepsLeft = b - 1
	Fn5058(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != 0 {
		u = aq
		goto j
	}
	m.StepsLeft = b - 1
	bz = Fn5059(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	u = bz
j:
	m.StepsLeft = b - 1
	Fn5060(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = u
i:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	if i != 0 {
		goto W
	}
	as = 1756
X:
	if base.B2i32(l2 == 0)|i != 0 {
		e = as
		f = l2
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = 0
	m.StepsLeft = b - 1
	Fn5822(m, l2, 1756, bC, l1, 8493330, bD, E, E, E)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1756
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM == 1 {
		n = l1
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if S != 0 {
		n = S
		goto p
	}
	m.StepsLeft = b - 1
	Fn5820(m, l2, 8423782, 8547188)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
p:
	if l2 == 0 {
		goto Y
	}
	d = l2
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = l0 + 32
	V = 1
	m.StepsLeft = b - 1
	W = Fn5821(m, d, aP, n, aQ, U, V, V, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if W != 0 {
		goto aa
	}
	if l2 == 0 {
		e = g
		f = d
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a5 != 0 {
		e = g
		f = d
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn5036(m, a6, 8578897)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn5036(m, a8, 8756649)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bb - 1 {
	case 0:
		goto ab
	case 1:
		af = 1818
		goto q
	default:
	}
ac:
	ag = 0
	if A == ag {
		j = ag
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
Y:
	m.StepsLeft = b - 1
	T = Fn5813(m, 8686645)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if T == 0 {
		j = z
		goto b
	}
	d = T
	goto Z
aa:
	if W < 0 {
		goto ad
	}
	if l2 == 0 {
		goto ae
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if ac == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aY = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn5036(m, aY, ac)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn5036(m, a0, 8388869)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if o == 0 {
		aI = ae
		goto m
	}
	m.StepsLeft = b - 1
	a3 = Fn5036(m, ae, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = a3
	goto l
ad:
	if l2 == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aU - 1000
	if uint32(X) <= 11 {
		goto ag
	}
	Y = 8466954
ah:
	Z = 0
	m.StepsLeft = b - 1
	Fn5822(m, d, 3069, aS, 0, 8547276, aT, Y, Z, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[70])))
	Y = aV
	goto ah
ae:
	e = 1717
	f = d
	goto c
af:
	if o == 0 {
		goto ai
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5822(m, d, 1717, ab, l0, 8704617, aa, o, ad, ad)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
ai:
	aI = 0
	goto m
q:
	k = 0
	m.StepsLeft = b - 1
	Fn5823(m, d, 2, af, k, k, A, 8423782, k, k, k)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto ac
ab:
	af = 3069
	goto q
S:
	bj = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = l
	goto i
T:
	C = s
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp != 0 {
		am = C
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 1
	m.StepsLeft = b - 1
	Fn5057(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 124 {
		C = D
		goto aj
	}
	ak = D
	al = aj
	goto U
W:
	as = 0
	goto X
N:
	if l2 == 0 {
		j = z
		goto b
	}
	m.StepsLeft = b - 1
	Fn5820(m, l2, 8423782, 8536159)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
O:
	bM = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[70])))
	ax = bM
	goto P
Q:
	ay = 8472967
	goto R
y:
	v = 1
	goto f
z:
	v = 0
	goto f
B:
	v = 0
	goto f
C:
	R = 1
	goto e
D:
	w = 1
	goto g
E:
	w = 0
	goto g
G:
	w = 0
	goto g
H:
	R = 2
	goto e
I:
	x = 1
	goto h
J:
	x = 0
	goto h
L:
	x = 0
	goto h
M:
	R = 3
	goto e
v:
	m.StepsLeft = b
	return e
w:
	m.StepsLeft = b
	return e
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bD, e, ae, af, F, x, bE, ag, bF, G, H, ah, ai, aj, I int32
	var ak, al, am, an, bG, ao, J, K, ap, aq, ar, L, as, at, au, av int32
	var bH, aw, N, O, ax, ay, az, P, aA, aB, aC, aD, bI, aE, Q, R int32
	var aF, aG, aH, S, aI, aJ, aK, aL, bJ, aM, y, T, U, aN, bK, aO int32
	var n, o, aP, bL, bM, bN, bO, bP, bQ, z, aQ, aR, aS, h, p, aT int32
	var aU, A, bR, aV, aW, bS, aX, bT, q, V, aY, aZ, a0, r, W, a1 int32
	var a2, i, s, a3, a4, B, bU, a5, a6, bV, a7, bW, t, X, a8, a9 int32
	var ba, u, Y, Z, C, bb, f, g, aa, D, bX, bc, bd, bY, be, bZ int32
	var bf, bg, ab, bh, bi, b0, j, bj, bk, k, ac, d, b1, bl, b2, b3 int32
	var b4, bm, bn, b5, b6, b7, bo, b8, b9, ca, bp, v, cb, cc, E, cd int32
	var ce, bq, w, br, cf, bs, cg, ch, ad, bt, bu, ci, cj, bv, bw, bx int32
	var ck, cl, by, cm, cn, co, cp, cq, cr, cs, bz, ct, cu, bA, cv, bB int32
	var bC, c int32
	_ = cp
	l = 0
	bD = m.G0
	e = bD - 16
	m.G0 = e
	if l0 == l {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ae - 1000 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4, 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		c = l
		goto a
	case 9:
		goto C
	case 10, 11:
		goto D
	default:
	}
c:
	c = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
u:
	c = -1
	goto a
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(bz)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bA = Fn6002(m, ct, bz, cu, l1, l2, l4, l3, l5)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if bA != 0 {
		goto F
	}
	bB = 0
G:
	if bA == -2 {
		goto H
	}
	bC = bB
I:
	c = bC
	goto a
z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 < uint32(cb-33) {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cc != 1 {
		goto L
	}
	if l4 == 0 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(E+cd)+2)))
	if ce != 48 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 13 <= uint32(bq-30) {
		goto O
	}
P:
	if ae == 1004 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if by != 1 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+cn)+2)))
	if co != 48 {
		goto o
	}
	m.StepsLeft = b - 1
	cp = Fn10579(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	goto c
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(aP == 33)|base.B2i32(aP == 3) == 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bL != 1 {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+bN)+2)))
	if bO != 48 {
		c = -1
		goto a
	}
	if l4 == 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bP - 43 {
	case 0, 1:
		goto V
	default:
	}
U:
	z = 0
	if 29 < uint32(l2) {
		d = z
		goto d
	}
	aQ = int32(1) << (uint(l2) % 32)
	if aQ&567738368 == 0 {
		goto W
	}
	if l3 == 0 {
		d = z
		goto d
	}
q:
	Z = 0
	if l3 == Z {
		goto X
	}
	C = l3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch bb {
	case 0:
		k = Z
		goto e
	default:
	case 9, 10, 13, 32:
		goto Z
	}
	f = C
	g = bb
	aa = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(g) < 0 {
		goto ab
	}
	bf = g - 9
	bg = 0
	if base.B2i32(23 < uint32(bf))|base.B2i32(int32(1)<<(uint(bf)%32)&8388627 == bg) == bg {
		goto ac
	}
	j = f + 1
f:
	bj = aa + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bk != 0 {
		f = j
		g = bk
		aa = bj
		goto aa
	}
	k = bj
e:
	ac = k
r:
	d = ac
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b1 - 1009 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bo != 0 {
		goto af
	}
	bp = 0
ag:
	if uint32(d) <= uint32(bp) {
		goto c
	}
	c = 1832
	goto a
D:
	switch l2 - 21 {
	case 0, 7:
		c = l
		goto a
	default:
		goto p
	}
C:
	switch l2 - 21 {
	case 0, 7:
		c = l
		goto a
	default:
		goto p
	}
B:
	if l5 != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto ah
	}
ai:
	c = 1840
	goto a
v:
	if l4 == 0 {
		goto aj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		goto ak
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = 2
	if R == aF {
		goto al
	}
	aG = 3
am:
	if R == 1 {
		goto an
	}
	aH = aG
ao:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = 2
	if S == aI {
		goto ap
	}
	aJ = 3
aq:
	if S == 1 {
		goto ar
	}
	aK = aJ
as:
	m.StepsLeft = b - 1
	aL = Fn6002(m, R, l4, 0, aH, S, Q, 0, aK)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if aL == -2 {
		c = -1
		goto a
	}
	if 2 <= uint32(aL) {
		goto at
	}
	aM = 0
au:
	c = aM
	goto a
w:
	if l4 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = 2
	if O == ax {
		goto av
	}
	ay = 3
aw:
	if O == 1 {
		goto ax
	}
	az = ay
ay:
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = 2
	if P == aA {
		goto az
	}
	aB = 3
aA:
	if P == 1 {
		goto aB
	}
	aC = aB
aC:
	m.StepsLeft = b - 1
	aD = Fn6002(m, O, l4, 0, az, P, N, 0, aC)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if aD == -2 {
		goto j
	}
	if aD != 1 {
		goto aD
	}
	aE = 0
aE:
	c = aE
	goto a
x:
	if l4 == 0 {
		goto aF
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J == 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = 2
	if K == ap {
		goto aH
	}
	aq = 3
aI:
	if K == 1 {
		goto aJ
	}
	ar = aq
aK:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	as = 2
	if L == as {
		goto aL
	}
	at = 3
aM:
	if L == 1 {
		goto aN
	}
	au = at
aO:
	m.StepsLeft = b - 1
	av = Fn6002(m, K, l4, 0, ar, L, J, 0, au)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if av == -2 {
		c = -1
		goto a
	}
	if 2 <= uint32(av+1) {
		goto aP
	}
	aw = 0
aQ:
	c = aw
	goto a
y:
	if l4 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = 2
	if H == ah {
		goto aR
	}
	ai = 3
aS:
	if H == 1 {
		goto aT
	}
	aj = ai
aU:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = 2
	if I == ak {
		goto aV
	}
	al = 3
aW:
	if I == 1 {
		goto aX
	}
	am = al
aY:
	m.StepsLeft = b - 1
	an = Fn6002(m, H, l4, 0, aj, I, G, 0, am)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if an == -2 {
		goto k
	}
	if an != -1 {
		goto aZ
	}
	ao = 0
a0:
	c = ao
	goto a
A:
	if l3 == 0 {
		c = -1
		goto a
	}
	if l4 == 0 {
		x = l3
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af == 0 {
		x = l3
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(2 <= uint32(F-1))&(base.B2i32(F == 21)|base.B2i32(uint32(F-28) < 4294967284)) != 0 {
		x = l3
		goto l
	}
	x = af
l:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	ag = Fn5067(m, bE, x)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	switch ag {
	case 0:
		goto a1
	case 1:
		c = 0
		goto a
	default:
	}
	c = ag
	goto a
a1:
	c = 1839
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	c = -1
	goto a
aR:
	ai = ah
	goto aS
aT:
	aj = 1
	goto aU
aV:
	al = ak
	goto aW
aX:
	am = 1
	goto aY
aZ:
	ao = 1836
	goto a0
aF:
	c = -1
	goto a
aG:
	c = -1
	goto a
aH:
	aq = ap
	goto aI
aJ:
	ar = 1
	goto aK
aL:
	at = as
	goto aM
aN:
	au = 1
	goto aO
aP:
	aw = 1834
	goto aQ
j:
	c = -1
	goto a
av:
	ay = ax
	goto aw
ax:
	az = 1
	goto ay
az:
	aB = aA
	goto aA
aB:
	aC = 1
	goto aC
aD:
	aE = 1835
	goto aE
aj:
	c = -1
	goto a
ak:
	c = -1
	goto a
al:
	aG = aF
	goto am
an:
	aH = 1
	goto ao
ap:
	aJ = aI
	goto aq
ar:
	aK = 1
	goto as
at:
	aM = 1833
	goto au
ah:
	if y == l3 {
		goto a2
	}
	if y == 0 {
		goto a3
	}
	if l3 == 0 {
		goto a4
	}
	T = y
	U = l3
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aN != bK {
		goto a6
	}
	aO = 1
	if aN != 0 {
		T = T + aO
		U = U + aO
		goto a5
	}
	n = 1
g:
	if n != 0 {
		c = l
		goto a
	}
	goto ai
a2:
	n = 1
	goto g
a3:
	n = 0
	goto g
a4:
	n = 0
	goto g
a6:
	n = 0
	goto g
R:
	c = -1
	goto a
S:
	c = -1
	goto a
T:
	c = -1
	goto a
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = bQ
	goto d
W:
	if aQ&6 == 0 {
		d = z
		goto d
	}
	if l5 == 0 {
		goto a7
	}
	if l3 == 0 {
		d = z
		goto d
	}
	if l5 == 3 {
		goto q
	}
	a1 = 0
	if l3 == a1 {
		goto a8
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto a9
	}
	i = l3
	s = a2
	a3 = a1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = i + 1
	if 0 <= base.I32_extend8_s(s) {
		t = a4
		goto m
	}
	B = -1
	bU = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < bU {
		u = B
		goto h
	}
	a5 = i + 2
	a6 = 224
	if s&a6 != a6 {
		t = a5
		goto m
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -65 < bV {
		u = B
		goto h
	}
	a7 = 240
	if s&a7 == a7 {
		goto bb
	}
	t = i + 3
m:
	X = a3 + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a8 != 0 {
		i = t
		s = a8
		a3 = X
		goto ba
	}
	a9 = 0
	if a9 < X {
		goto bc
	}
	ba = a9
bd:
	u = ba
h:
	Y = u
s:
	d = Y
	goto d
a7:
	if l2 != 1 {
		goto q
	}
	aR = 0
	if l3 == aR {
		goto be
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aS == 0 {
		goto bf
	}
	h = l3
	p = aS
	aT = aR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = h + 1
	if 0 <= base.I32_extend8_s(p) {
		q = aU
		goto n
	}
	A = -1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -65 < bR {
		r = A
		goto i
	}
	aV = h + 2
	aW = 224
	if p&aW != aW {
		q = aV
		goto n
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if -65 < bS {
		r = A
		goto i
	}
	aX = 240
	if p&aX == aX {
		goto bh
	}
	q = h + 3
n:
	V = aT + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY != 0 {
		h = q
		p = aY
		aT = V
		goto bg
	}
	aZ = 0
	if aZ < V {
		goto bi
	}
	a0 = aZ
bj:
	r = a0
i:
	W = r
t:
	d = W
	goto d
be:
	W = -1
	goto t
bf:
	W = 0
	goto t
bh:
	if p&248 != 240 {
		r = A
		goto i
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < bT {
		r = A
		goto i
	}
	q = h + 4
	goto n
bi:
	a0 = V
	goto bj
a8:
	Y = -1
	goto s
a9:
	Y = 0
	goto s
bb:
	if s&248 != 240 {
		u = B
		goto h
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < bW {
		u = B
		goto h
	}
	t = i + 4
	goto m
bc:
	ba = X
	goto bd
X:
	ac = -1
	goto r
Z:
	C = C + 1
	goto Y
bk:
	ac = aa
	goto r
ab:
	D = -1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < bX {
		k = D
		goto e
	}
	bc = f + 2
	bd = 224
	if g&bd != bd {
		goto bl
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if -65 < bY {
		k = D
		goto e
	}
	be = 240
	if g&be == be {
		goto bm
	}
	j = f + 3
	goto f
bl:
	j = bc
	goto f
bm:
	if g&248 != 240 {
		k = D
		goto e
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < bZ {
		k = D
		goto e
	}
	j = f + 4
	goto f
ac:
	ab = f
	bh = g
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bh {
	case 0:
		goto bk
	default:
		j = ab
		goto f
	case 9, 10, 13, 32:
	}
	bi = ab + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ab = bi
	bh = b0
	goto bn
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bn == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	m.StepsLeft = b - 1
	b6 = Fn10579(m, b5+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if uint32(b6) <= uint32(d) {
		goto c
	}
	c = 1831
	goto a
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bl != 0 {
		goto bo
	}
	bm = 0
bp:
	if bm == d {
		goto c
	}
	c = 1830
	goto a
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	b3 = Fn10579(m, b2+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	bm = b3
	goto bp
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	b9 = Fn10579(m, b8+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	bp = b9
	goto ag
J:
	c = -1
	goto a
K:
	c = -1
	goto a
L:
	c = -1
	goto a
M:
	c = -1
	goto a
N:
	c = -1
	goto a
O:
	if bq != 3 {
		c = -1
		goto a
	}
	goto P
Q:
	w = l4 + 8
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if br != 1 {
		goto bq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bs+cg)+2)))
	ad = bs
	bt = base.B2i32(ch != 48)
br:
	bu = 1
	if ad == bu {
		goto bs
	}
	bv = ad
bt:
	bw = bv + bt
	if uint32(bw) <= 1 {
		goto bu
	}
	bx = bw
bv:
	m.StepsLeft = b - 1
	ck = Fn10579(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if uint32(bx) <= uint32(ck) {
		goto c
	}
	c = 1837
	goto a
bq:
	cf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ad = cf
	bt = br
	goto br
bs:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	bv = base.B2i32(cj != 48)
	goto bt
bu:
	bx = bu
	goto bv
o:
	m.StepsLeft = b - 1
	cr = Fn10579(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if uint32(by) <= uint32(cr) {
		goto c
	}
	c = 1838
	goto a
F:
	bB = 1840
	goto G
H:
	bC = -1
	goto I
}
func Fn6109(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, d, j, aW, aX, aY, aZ, a0, a1, g, q, a2, a3, a4, W, a5 int32
	var a6, a7, a8, k, D, a9, ba, l, bb, bc, bd, be, bf, bg, h, E int32
	var X, F, e, G, Y, Z, aa, ab, H, n, ac, ad, I, ae, af, ag int32
	var bh, ah, J, ai, aj, ak, al, bi, r, bj, bk, am, an, i, s, bl int32
	var bm, bn, ao, c, K, ap, bo, bp, bq, aq, t, u, L, v, ar, br int32
	var bs, bt, bu, bv, bw, f, N, bx, by, as, bz, bA, bB, bC, at, au int32
	var O, bD, av, aw, bE, bF, bG, bH, bI, bJ, w, ax, ay, P, az, aA int32
	var Q, aB, aC, aD, x, bK, aE, y, R, aF, bL, aG, aH, z, aI, S int32
	var aJ, aK, o, aL, p, aM, aN, bM, A, B, bN, aO, C, aP, aQ, T int32
	var aR, aS, bO, bP, aT, U, aU, V, bQ int32
	_, _, _, _, _, _, _ = aZ, a7, be, bo, bu, bB, bN
	aV = m.G0
	d = aV - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if aW&64 != 0 {
		g = j
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < aX-aY {
		g = j
		goto g
	}
	m.StepsLeft = b - 1
	aZ = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = a1
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a2 == 60 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 74, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	W = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + W
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a5 + W
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if a6 == 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if bb&64 != 0 {
		h = l
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < bc-bd {
		h = l
		goto i
	}
	m.StepsLeft = b - 1
	be = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = bg
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == 0 {
		goto b
	}
	F = D
	e = E + 1
	G = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y == G&255 {
		goto u
	}
	if base.B2i32(G&255 != 58)|Y != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ab != 0 {
		goto v
	}
	af = e
	ag = k
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = 0
	J = af
	ai = bh
x:
	if ai&255 != 0 {
		goto b
	}
	aj = ah & 255
	ak = aj - 9
	if int32(1)<<(uint(ak)%32)&8388627 != 0 {
		goto y
	}
	al = 0
z:
	if al|base.B2i32(aj == 62) != 0 {
		goto A
	}
b:
	m.StepsLeft = b - 1
	Fn6131(m, d+16, l0, d+24)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		goto B
	}
	i = 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+52)))
	if bl&64 != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if 249 < bm-bn {
		goto j
	}
	ao = 0
C:
	c = s
	K = ao
	ap = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = aq
	u = ap
	L = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if v == 32 {
		goto d
	}
	if 2 <= uint32((v-9)&255) {
		goto F
	}
	if v != 10 {
		goto d
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = br + ar
G:
	aT = u + 1
	if aT < u {
		goto H
	}
	U = aT
I:
	aU = 1
	V = t + aU
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bQ != 0 {
		t = V
		u = U
		L = L + aU
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	K = 0
	ap = U
	goto k
n:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if a3 == 47 {
		goto p
	}
	goto o
q:
	m.StepsLeft = b - 1
	a7 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	a9 = Fn6102(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = a9
	goto c
B:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if D == bk {
		goto J
	}
	am = r
K:
	if r == k {
		goto L
	}
	an = r
M:
	i = an
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	bj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bj + (J - E)
	i = 1
	goto c
u:
	Z = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		F = F + Z
		e = e + Z
		G = aa
		goto t
	}
	goto b
N:
	ah = H
	J = e + n
	ai = ac
	goto x
v:
	H = ab
	n = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	if ac != H&255 {
		goto N
	}
	ad = 1
	I = n + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+n+ad))))
	if ae != 0 {
		H = ae
		n = I
		goto O
	}
	af = e + I
	ag = I + k
	goto w
y:
	al = base.B2i32(uint32(ak) <= 23)
	goto z
J:
	am = 1
	goto K
L:
	an = am
	goto M
j:
	ao = 1
	goto C
D:
	m.StepsLeft = b - 1
	bo = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = bq
	K = 1
	goto k
d:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP + 1
	goto G
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if u < 5 {
		f = c
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if bs&64 != 0 {
		f = c
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < bt-L {
		f = c
		goto e
	}
	m.StepsLeft = b - 1
	bu = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = bw
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bx != 62 {
		goto Q
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N + as
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bz + as
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bA != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bB = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	if i != 1 {
		goto R
	}
S:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+120))
	if aw == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bE != 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32, int32))(m, bF, bG, bH, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < w {
		goto T
	}
U:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Q == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aC = aB - Q
	if 0 < Q {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aC
	goto h
F:
	if v != 13 {
		goto P
	}
	goto d
Q:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 73, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
R:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto X
	}
	O = 8557571
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 76, 3, at, O, 0, au, 8735080, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto S
X:
	O = i
	goto Y
T:
	ax = 1
	ay = w - ax
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ay
	P = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	az = 2
	*(*int32)(unsafe.Add(a, uint32(P+ay<<(uint(az)%32)))) = -1
	if w == ax {
		goto Z
	}
	aA = P + w<<(uint(az)%32) - 8
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aA
	goto U
Z:
	aA = P
	goto aa
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	aE = aB
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aE - 1
	R = bK + y*20
	aF = *(*int32)(unsafe.Add(a, uint32(aD+y<<3)))
	if aF == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = aH & (z - 1)
	S = aG + aI<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ == 0 {
		goto ad
	}
	aK = aJ
	o = S
	aL = aI
	p = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aM == 2147483647 {
		goto af
	}
	if aK != aH {
		A = p
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aD+aM<<3)))
	if bM == aF {
		aS = o
		goto ag
	}
	A = p
m:
	B = aL + 1
	bN = base.B2i32(B == z)
	if B == z {
		goto ah
	}
	aO = B
ai:
	if B == z {
		goto aj
	}
	C = o + 8
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP != 0 {
		aK = aP
		o = C
		aL = aO
		p = A
		goto ae
	}
	aQ = C
	T = A
al:
	if T != 0 {
		goto am
	}
	aR = aQ
an:
	aS = aR
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bO
ao:
	if aC < y {
		aE = y
		goto ab
	}
	goto W
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bL
	goto ao
ad:
	aQ = S
	T = 0
	goto al
af:
	if p != 0 {
		goto ap
	}
	aN = o
aq:
	A = aN
	goto m
ap:
	aN = p
	goto aq
ah:
	aO = 0
	goto ai
aj:
	C = aG
	goto ak
am:
	aR = T
	goto an
H:
	U = 2147483647
	goto I
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var g, z, A, B, C, j, D, E, l, F, G, H, I, J, q, b int32
	var t, c, K, h, ai, aj, u, ak, al, L, am, an, w, N, ao, O int32
	var ap, P, aq, Q, R, ar, S, T, as, r, at, au, U, V, av, aw int32
	var k, ax, W, X, ay, az, Y, Z, s, e, n, aa, aA, aB, aC, aD int32
	var x, d, ab, ac, i, aE, aF, v, aG, aH, ad, aI, aJ, y, ae, aK int32
	var af, aL, ag, aM, ah, o, p int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	z = l0 + 1
	if 64 < uint32((g-33)&255) {
		q = g
		b = z
		goto e
	}
	if uint32(g) <= 97 {
		goto j
	}
	C = g
k:
	j = C
f:
	D = g - j + 33
	E = D&255 - 39
	if base.B2i32(6 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&71 == 0) != 0 {
		goto l
	}
	l = l0 + 3
m:
	F = D & 255
	G = F - 35
	if uint32(G) <= 6 {
		goto n
	}
o:
	H = base.B2i32(F != 43)
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	if j != 33 {
		goto q
	}
	I = 29
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	d = l
s:
	ab = d + 1
	ac = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l1 == ac)|base.B2i32(uint32(i) < 192) == ac {
		goto t
	}
	o = i
	p = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = o
	m.StepsLeft = f
	return p
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if l1|l2|base.B2i32(255 < uint32(e)) != 0 {
		goto u
	}
	aa = 0
v:
	if aa == 0 {
		goto w
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[71]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8+10513408+e&127<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[72])))
	x = aD + e
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = x
	if x == e {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	m.StepsLeft = f
	return n
z:
	e = h
	n = K
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = s - b
	m.StepsLeft = f
	return s
A:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
	s = k + Z
	goto c
g:
	m.StepsLeft = f
	return Y
h:
	Y = 0
	goto g
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = ax - 98
	if 11 < uint32(W) {
		s = k
		goto c
	}
	X = int32(1) << (uint(W) % 32)
	if X&1331 != 0 {
		goto A
	}
	if X&524 != 0 {
		goto B
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(ay|az == 0)
	s = k + 5
	goto c
C:
	k = b + 32
	goto i
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = av + (b + aw<<8) - 1
	goto i
E:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 10 {
		goto F
	}
	S = 2
	T = b + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = 8
G:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32 <= uint32(r) {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+(as<<(uint(S)%32)+10475984)-8)))
	*(*int32)(unsafe.Add(a, uint32(r+l4))) = U
	if U != -1 {
		r = r + 4
		goto G
	}
	if q == 16 {
		goto I
	}
	V = 31
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = V
	m.StepsLeft = f
	return T
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	K = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(l1 == 0)|base.B2i32(uint32(h) < 192) != 0 {
		goto z
	}
	if h&32 == 0 {
		goto K
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	u = aj & 63
	if h&16 == 0 {
		goto L
	}
	if h&8 == 0 {
		goto M
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = 63
	N = an & w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	O = ao & w
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	P = ap & w
	if h&4 == 0 {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Q = 6
	e = aq&63 | (h<<30&1073741824 | u<<24 | P<<18 | O<<12 | N<<(uint(Q)%32))
	n = c + Q
	goto a
e:
	switch q - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		Y = b
		goto g
	case 8, 21, 22:
		goto h
	case 9, 10:
		goto E
	case 23, 25:
		d = b
		goto s
	case 24:
		goto O
	case 26:
		t = 31
		c = b
		goto d
	default:
	}
	switch q - 110 {
	case 0, 1:
		goto C
	case 2:
		goto D
	default:
		goto h
	}
j:
	if 84 < uint32(g) {
		goto P
	}
	if 71 < uint32(g) {
		goto Q
	}
	if 58 < uint32(g) {
		goto R
	}
	A = 46
	if uint32(g) < uint32(A) {
		goto S
	}
	B = A
T:
	C = B
	goto k
P:
	j = 85
	goto f
Q:
	j = 72
	goto f
R:
	j = 59
	goto f
S:
	B = 33
	goto T
l:
	l = z
	goto m
n:
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto p
	}
	goto o
U:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	b = l + 1
	goto e
V:
	t = 31
	c = l
	goto d
q:
	if j == 46 {
		t = 29
		c = l
		goto d
	}
	if j == 85 {
		goto U
	}
	if j == 72 {
		goto V
	}
	if j != 59 {
		q = g
		b = l
		goto e
	}
	I = 31
	goto r
O:
	t = 29
	c = b
	goto d
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = h<<6&1984 | ai&63
	n = c + 2
	goto a
L:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = ak&63 | (h<<12&61440 | u<<6)
	n = c + 3
	goto a
M:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	L = 63
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = al&L | (h<<18&1835008 | u<<12 | am&L<<6)
	n = c + 4
	goto a
N:
	e = h<<24&50331648 | u<<18 | P<<12 | O<<6 | N
	n = c + 5
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = R
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ar
	m.StepsLeft = f
	return b + 2
H:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = au
	m.StepsLeft = f
	return T
I:
	V = 29
	goto J
B:
	s = k + 1
	goto c
u:
	aa = base.B2i32(128 <= uint32(e))
	goto v
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	x = aA
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	m.StepsLeft = f
	return n
t:
	if i&32 == 0 {
		goto W
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	v = aF & 63
	if i&16 == 0 {
		goto X
	}
	if i&8 == 0 {
		goto Y
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = 63
	ae = aJ & y
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	af = aK & y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = aL & y
	if i&4 == 0 {
		goto Z
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ah = 6
	o = aM&63 | (i<<30&1073741824 | v<<24 | ag<<18 | af<<12 | ae<<(uint(ah)%32))
	p = d + ah
	goto b
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = i<<6&1984 | aE&63
	p = d + 2
	goto b
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aG&63 | (i<<12&61440 | v<<6)
	p = d + 3
	goto b
Y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ad = 63
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aH&ad | (i<<18&1835008 | v<<12 | aI&ad<<6)
	p = d + 4
	goto b
Z:
	o = i<<24&50331648 | v<<18 | ag<<12 | af<<6 | ae
	p = d + 5
	goto b
}
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, c, g, at, au, F, O, G, e, P, Q, R, av, aw, ax int32
	var ay, S, az, aA, f, aB, x, aC, aD, aE, aF, aG, l, r, T, aH int32
	var U, aI, V, H, h, y, s, aJ, W, aK, X, n, t, aL, Y, aM int32
	var aN, aO, aP, z, aQ, Z, aR, aS, aa, ab, i, ac, ad, I, o, aT int32
	var aU, J, A, ae, aV, af, p, u, aW, ag, aX, aY, aZ, a0, B, a1 int32
	var ah, a2, a3, d, a4, a5, a6, a7, C, a8, a9, ba, K, ai, bb, aj int32
	var ak, bc, bd, be, bf, bg, v, al, am, D, j, bh, bi, bj, bk, k int32
	var bl, bm, an, bn, bo, bp, ao, ap, q, w, bq, aq, br, bs, bt, bu int32
	var E, bv, ar, L, bw, bx int32
	_, _, _ = aR, a2, bw
	N = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	F = l4 & 4
	O = 1
	G = l4 & O
	e = l1 + 16
	if uint32(l3-O) <= 4294967293 {
		goto n
	}
	P = -1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	R = au + 1
	if Q|base.B2i32(32 < uint32(R)) == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	S = Fn6249(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if S != 0 {
		f = S
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	m.StepsLeft = b - 1
	Fn4647(m, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	if G != 0 {
		goto q
	}
r:
	if F != 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	ao = k + e
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ap - k
	if 2 <= uint32(q) {
		goto u
	}
	if ap == k {
		goto v
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[64])))
	E = bu
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bv&64 != 0 {
		goto w
	}
	ar = 262
x:
	L = ar
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	m.StepsLeft = b - 1
	bw = Fn4552(m, g, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
n:
	if l3 < 2 {
		k = N
		goto f
	}
	P = l3
	goto o
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = f + 56
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aF = Fn6253(m, aC, e, aD, 0, (aB^-1)<<11&1073741824, f, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = aF
	r = N
	T = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, _consts[77]))
	if aH != 0 {
		goto z
	}
	if 0 <= l {
		goto A
	}
	if l == -1 {
		j = r
		goto b
	}
	v = l
	al = r
B:
	if v != -36 {
		goto C
	}
	D = 5
d:
	*(*int32)(unsafe.Add(a, _consts[73])) = D
	j = al
b:
	bh = *(*int32)(unsafe.Add(a, _consts[78]))
	if bh != f {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(Q)
	bj = *(*int32)(unsafe.Add(a, _consts[73]))
	if bj == 0 {
		k = j
		goto f
	}
	m.StepsLeft = b - 1
	Fn4647(m, l2)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
p:
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[78]))
	f = aw
	goto e
z:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	j = r
	goto b
A:
	if l == 0 {
		goto F
	}
	V = l
G:
	H = V
	h = r
	y = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(aJ) < uint32(s) {
		goto I
	}
	if base.B2i32(s == h)&G == 0 {
		goto J
	}
	i = y
K:
	if l4&2 == 0 {
		goto i
	}
	ac = 1
	if uint32(H) <= uint32(ac) {
		goto L
	}
	ad = H
M:
	I = ad - 1
	o = f + 64
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto i
	}
	if G != 0 {
		goto O
	}
P:
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if F != 0 {
		goto Q
	}
	af = A + e
	p = J - A
	if 2 <= uint32(p) {
		goto R
	}
	if J == A {
		goto S
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[64])))
	B = a0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a1&64 != 0 {
		goto T
	}
	ah = 262
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = b - 1
	a2 = Fn4552(m, g, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	I = I - 1
	o = o + 8
	goto N
F:
	U = 0
	m.StepsLeft = b - 1
	Fn10345(m, U, 8, 8445609, U)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = R
	goto G
l:
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bf = Fn6253(m, bc, e, bd, ak, 1073741824, f, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = bf
	r = d
	T = i
	goto y
V:
	if C != -1 {
		v = C
		al = d
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(a9) <= uint32(d) {
		j = d
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ba&8 != 0 {
		goto W
	}
	aj = 1
X:
	ak = aj + d
	goto l
I:
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	j = h
	goto b
J:
	if F != 0 {
		goto Y
	}
	X = h + e
	n = s - h
	if 2 <= uint32(n) {
		goto Z
	}
	if s == h {
		goto aa
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[64])))
	z = aP
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&64 != 0 {
		goto ab
	}
	Z = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	aR = Fn4552(m, g, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
ad:
	aa = -1
	if y == aa {
		goto ae
	}
	ab = y - 1
af:
	i = ab
	goto K
Y:
	W = 0
	m.StepsLeft = b - 1
	Fn6265(m, g, e, h, s, W, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ad
Z:
	m.StepsLeft = b - 1
	t = Fn4981(m, n, 1, 24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	Y = t + 16
	if n != 0 {
		goto ag
	}
ah:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+n))) = uint8(aM)
	z = t
	goto m
ag:
	base.MemoryCopy(m, Y, X, n)
	goto ah
aa:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aN
	goto m
ab:
	Z = 6
	goto ac
ae:
	ab = aa
	goto af
i:
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d != a4 {
		goto ai
	}
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	C = Fn6253(m, a5, e, a6, d, -1073741816, f, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= C {
		H = C
		h = d
		y = i
		goto H
	}
	goto V
L:
	ad = ac
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aT == aU {
		goto k
	}
	goto P
Q:
	ae = 0
	m.StepsLeft = b - 1
	Fn6265(m, g, e, A, J, ae, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
R:
	m.StepsLeft = b - 1
	u = Fn4981(m, p, 1, 24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ag = u + 16
	if p != 0 {
		goto aj
	}
ak:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+p))) = uint8(aX)
	B = u
	goto j
aj:
	base.MemoryCopy(m, ag, af, p)
	goto ak
S:
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aY
	goto j
T:
	ah = 6
	goto U
ai:
	ak = d
	goto l
W:
	K = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = K + 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(K+(d+(l1+17))))))
	if bb < -64 {
		K = ai
		goto al
	}
	aj = ai
	goto X
am:
	if uint32(v+23) < 21 {
		goto an
	}
	am = 1
ao:
	D = am
	goto d
C:
	if v == -47 {
		D = 2
		goto d
	}
	if v != -53 {
		goto am
	}
	D = 3
	goto d
an:
	am = 4
	goto ao
D:
	m.StepsLeft = b - 1
	Fn6250(m, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto E
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bl) <= uint32(k) {
		goto c
	}
	goto r
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = 0
	m.StepsLeft = b - 1
	Fn6265(m, g, e, k, bm, an, an)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bo&64 != 0 {
		L = 6
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp + 1
	L = 262
	goto h
u:
	m.StepsLeft = b - 1
	w = Fn4981(m, q, 1, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aq = w + 16
	if q != 0 {
		goto ap
	}
aq:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+q))) = uint8(br)
	E = w
	goto g
ap:
	base.MemoryCopy(m, aq, ao, q)
	goto aq
v:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bs
	goto g
w:
	ar = 6
	goto x
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var o, p, K, L, N, q, e, r, s, b, t, O, P, f, k, Q int32
	var a0, R, l, a1, S, T, u, U, V, a2, W, a3, a4, X, Y, a5 int32
	var v, Z, c, a6, aa, ab, ac, w, ad, ae, a7, af, a8, a9, ag, ah int32
	var ba, x, ai, n, bb, aj, y, z, ak, al, bc, am, bd, be, an, ao int32
	var g, A, B, ap, aq, ar, bf, as, bg, bh, at, bi, bj, au, av, C int32
	var D, aw, ax, bk, ay, bl, bm, az, aA, h, E, F, aB, aC, aD, bn int32
	var aE, bo, bp, aF, bq, br, aG, G, H, aH, aI, bs, aJ, bt, bu, aK int32
	var aL, i, I, J, aM, aN, aO, bv, aP, bw, bx, aQ, by, bz, j, aR int32
	var bA, aS, aT, aU, aV, aW, aX, aY, aZ int32
	_ = bA
	o = 0
	if o <= l2 {
		p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
		if p != 0 {
			K = 4
		} else {
			K = 3
		}
		if p != 0 {
			L = 7
		} else {
			L = 138
		}
		N = l0 + 2684
		q = K
		e = o
		r = L
		s = -1
		b = p
		t = o
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			O = 1
			P = t + O
			f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+P<<2)+2)))
			k = e + O
			if base.B2i32(b != f)|base.B2i32(r <= k) == 0 {
				aW = q
				aX = k
				aY = r
				aZ = s
			} else {
				if k < q {
					Q = N + b<<2
					a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
					R = k
					l = a0
					for {
						d--
						if d < 0 {
							d = base.StepsOut(m, d)
						}
						a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
						S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
						T = int32(int64(a1) | int64(S<<(uint(l)%32)))
						*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(T)
						u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
						if 16-u < l {
							U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							V = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
							a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(U+a2))) = uint8(T)
							W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
							a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
							*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
							X = 16
							Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
							a5 = int32(uint32(S) >> (uint(X-Y) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(a5)
							v = u + Y - X
						} else {
							v = u + l
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = v
						Z = R - 1
						if Z != 0 {
							R = Z
							l = v
							continue
						}
						break
						break
					}
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
					if b != 0 {
						if s == b {
							ai = k
							n = c
						} else {
							a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
							aa = N + b<<2
							ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
							ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(ac)
							w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
							if 16-w < c {
								ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								ae = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ae
								a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(ac)
								af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + ae
								a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
								*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
								ag = 16
								ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
								ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(ba)
								x = w + ah - ag
							} else {
								x = w + c
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = x
							ai = e
							n = x
						}
						bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
						aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
						y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
						z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
						if 16-z < n {
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(y)
							ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							al = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
							bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
							am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
							bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
							*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
							an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
							ao = 16
							g = z + an - ao
							A = int32(uint32(aj) >> (uint(ao-an) % 32))
						} else {
							g = z + n
							A = y
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = g
						B = ai + 65533
						if 15 <= g {
							ap = int32(int64(A) | int64(B<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(ap)
							aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							ar = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
							bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
							as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
							bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
							*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
							at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
							bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(bi)
							j = at - 14
						} else {
							bj = int32(int64(A) | int64(B<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(bj)
							j = g + 2
						}
					} else {
						au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
						if e <= 9 {
							av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
							C = int32(int64(au) | int64(av<<(uint(c)%32)))
							D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
							if 16-D < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(C)
								aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								ax = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
								bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
								ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
								bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
								*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
								az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
								aA = 16
								h = D + az - aA
								E = int32(uint32(av) >> (uint(aA-az) % 32))
							} else {
								h = D + c
								E = C
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = h
							F = e + 65534
							if 14 <= h {
								aB = int32(int64(E) | int64(F<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(aB)
								aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aD = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
								bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
								aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
								bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
								*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
								aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
								bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(bq)
								j = aF - 13
							} else {
								br = int32(int64(E) | int64(F<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(br)
								j = h + 3
							}
						} else {
							aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
							G = int32(int64(au) | int64(aG<<(uint(c)%32)))
							H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
							if 16-H < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(G)
								aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aI = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
								bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
								aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
								bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
								*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
								aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
								aL = 16
								i = H + aK - aL
								I = int32(uint32(aG) >> (uint(aL-aK) % 32))
							} else {
								i = H + c
								I = G
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = i
							J = e + 65526
							if 10 <= i {
								aM = int32(int64(I) | int64(J<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(aM)
								aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aO = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
								bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
								aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
								bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
								*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
								aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
								by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(by)
								j = aQ - 9
							} else {
								bz = int32(int64(I) | int64(J<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = uint16(bz)
								j = i + 7
							}
						}
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = j
				}
				aR = 0
				if f == aR {
					aU = 138
					aV = 3
				} else {
					bA = base.B2i32(b == f)
					if b == f {
						aS = 6
					} else {
						aS = 7
					}
					if b == f {
						aT = 3
					} else {
						aT = 4
					}
					aU = aS
					aV = aT
				}
				aW = aV
				aX = aR
				aY = aU
				aZ = b
			}
			if l2 != t {
				q = aW
				e = aX
				r = aY
				s = aZ
				b = f
				t = P
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = d
	return
}
func Fn6379(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cH, d, cI, cJ, cK, D, aE, aF, cL, cM, aG, cN, E, aH, cO int32
	var aI, cP, cQ, cR, cS, j, cT, cU, aJ, cV, cW, cX, aK, cY, cZ, c0 int32
	var F, c1, c2, c3, aL, c4, G, c5, c6, c7, c8, c9, da, H, I, aM int32
	var J, h, db, dc, i, dd, de, aN, df, g, dg, dh, c, di, x, K int32
	var dj, aO, k, l, dk, L, N, aP, aQ, aR, O, aS, aT, aU, aV, aW int32
	var P, f, dl, aX, dm, aY, dn, aZ, do, a0, dp, a1, dq, a2, dr, a3 int32
	var ds, a4, dt, a5, du, a6, dv, a7, dw, a8, dx, a9, dy, ba, dz, bb int32
	var dA, Q, bc, bd, be, y, z, bf, R, n, bg, bh, bi, bj, e, bk int32
	var bl, bm, dB, bn, dC, bo, dD, bp, dE, bq, dF, br, dG, bs, dH, bt int32
	var dI, bu, dJ, bv, dK, bw, dL, bx, dM, by, dN, bz, dO, bA, dP, bB int32
	var bC, dQ, A, S, bD, bE, B, T, r, U, V, bF, bG, bH, W, bI int32
	var bJ, bK, X, bL, bM, dR, Y, bN, bO, bP, bQ, Z, aa, bR, o, bS int32
	var bT, dS, bU, dT, bV, dU, bW, dV, ab, bX, bY, bZ, s, ac, b0, dW int32
	var b1, b2, ad, b3, b4, b5, ae, b6, b7, dX, af, b8, b9, ca, cb, ag int32
	var ah, cc, p, cd, ce, dY, cf, dZ, cg, d0, ch, d1, ai, ci, cj, ck int32
	var aj, ak, cl, d2, d3, cm, cn, co, al, d4, d5, d6, d7, d8, am, cp int32
	var d9, C, ea, cq, an, ao, ap, eb, ec, aq, t, cr, ar, as, at, au int32
	var cs, av, u, aw, ed, ax, ct, ee, ay, cu, cv, q, cw, cx, v, cy int32
	var az, ef, aA, cz, eg, cA, eh, aB, cB, ei, cC, cD, cE, cF, aC, aD int32
	var ej, cG, ek int32
	_ = c9
	w = 0
	cH = m.G0
	d = cH - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = b - 1
	cJ = Fn709(m, cI, 8647839, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D == 0 {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aE == 8 {
		goto n
	}
	E = D
	aH = aE
o:
	switch aH - 7 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		j = 0
	}
d:
	m.StepsLeft = b - 1
	cT = Fn6372(m, j, 8511524, 5, d+40)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(aJ-10) <= 4294967284 {
		goto r
	}
	m.StepsLeft = b - 1
	cW = Fn6372(m, j, 8393370, 6, d+36)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(aK-10) <= 4294967286 {
		goto s
	}
	m.StepsLeft = b - 1
	cZ = Fn6372(m, j, 8400776, 6, d+32)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(F-16) <= 4294967287 {
		goto t
	}
	m.StepsLeft = b - 1
	c2 = Fn6372(m, j, 8395771, 8, d+28)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 5 <= uint32(aL) {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(G == -15)|base.B2i32(G == 15)|base.B2i32(G == 31) == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	c6 = Fn6373(m, j, d+24, d+20)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	c9 = Fn718(m, l1, c8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H-52))) = 3104
	*(*int32)(unsafe.Add(a, uint32(H-56))) = 3105
	I = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aM = 15
	if I < 0 {
		goto w
	}
	J = F + I - aM
x:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	h = H - 88
	m.StepsLeft = b - 1
	db = Fn6316(m, h, aJ, 8, J, aK, aL)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if db != 0 {
		goto y
	}
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if dg == 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if dh == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if c == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di != h {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch x - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto c
	default:
	}
	if x == 666 {
		goto f
	}
	if x != 42 {
		goto c
	}
f:
	if i == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch K - 1 {
	case 0:
		goto z
	case 1:
		goto c
	default:
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if d4 != 0 {
		goto c
	}
	if K != 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d5 != d6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(g) < uint32(d7) {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	am = d8<<1 - 2
	cp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d9 = 0
	*(*uint16)(unsafe.Add(a, uint32(am+cp))) = uint16(d9)
	if am != 0 {
		goto B
	}
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = C
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = ea
D:
	ao = an
	ap = i + (g - an)
h:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	m.StepsLeft = b - 1
	Fn6319(m, c)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 3 <= uint32(aq) {
		goto E
	}
	aD = aq
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ej = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cG = ej + aD
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cG
c:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	j = 10397548
	goto d
n:
	aF = 0
	m.StepsLeft = b - 1
	Fn10345(m, aF, 8192, 8598230, aF)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[53]))
	if cM != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	E = aG
	aH = cN
	goto o
q:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	cP = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	j = cR
	goto d
p:
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	j = cO
	goto d
r:
	m.StepsLeft = b - 1
	Fn4474(m, 8665453, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4474(m, 8665509, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4474(m, 8669249, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn4474(m, 8615049, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8641526, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
w:
	J = I - F + aM
	goto x
y:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn10345(m, aN, 2, 8403478, aN)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(cq) <= uint32(g) {
		an = cq
		goto D
	}
	ao = g
	ap = i
	goto h
z:
	if x != 42 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if dj != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+48))
	k = aO & 65535
	l = int32(uint32(aO) >> 16)
	if g == 1 {
		goto G
	}
	if i != 0 {
		goto H
	}
	co = 1
I:
	al = co
i:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = al
	goto g
G:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	L = k + dk
	if 65520 < uint32(L) {
		goto J
	}
	N = L
K:
	aP = N + l
	aQ = aP << 16
	if 65520 < uint32(aP) {
		goto L
	}
	aR = aQ
M:
	al = aR | N
	goto i
J:
	N = L - 65521
	goto K
L:
	aR = aQ + 983040
	goto M
H:
	if 16 <= uint32(g) {
		goto N
	}
	if g == 0 {
		s = k
		ac = l
		goto j
	}
	bG = g & 3
	if bG == 0 {
		goto O
	}
	bH = g
	W = i
	bI = k
	bJ = l
	bK = bG
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	bL = W + X
	bM = bH - X
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = bI + dR
	bN = Y + bJ
	bO = bK - X
	if bO != 0 {
		bH = bM
		W = bL
		bI = Y
		bJ = bN
		bK = bO
		goto P
	}
	bP = bM
	bQ = bL
	Z = Y
	aa = bN
Q:
	if uint32(g) < 4 {
		s = Z
		ac = aa
		goto j
	}
	bR = bP
	o = bQ
	bS = Z
	bT = aa
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bU = bS + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bV = bU + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	bW = bV + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	ab = bW + dV
	bX = ab + (bW + (bV + (bU + bT)))
	bY = 4
	bZ = bR - bY
	if bZ != 0 {
		bR = bZ
		o = o + bY
		bS = ab
		bT = bX
		goto R
	}
	s = ab
	ac = bX
j:
	b0 = 65521
	dW = base.I32_rem_u_s(ac, b0)
	if 65520 < uint32(s) {
		goto S
	}
	b1 = s
T:
	al = dW<<16 | b1
	goto i
k:
	co = cn<<16 | cm
	goto I
e:
	cl = 65521
	d2 = base.I32_rem_u_s(ak, cl)
	d3 = base.I32_rem_u_s(aj, cl)
	cm = d3
	cn = d2
	goto k
l:
	if uint32(r) < 4 {
		aj = ag
		ak = ah
		goto e
	}
	cc = ca
	p = cb
	cd = ag
	ce = ah
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cf = cd + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	cg = cf + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	ch = cg + d0
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	ai = ch + d1
	ci = ai + (ch + (cg + (cf + ce)))
	cj = 4
	ck = cc - cj
	if ck != 0 {
		cc = ck
		p = p + cj
		cd = ai
		ce = ci
		goto U
	}
	aj = ai
	ak = ci
	goto e
V:
	b2 = r
	ad = T
	b3 = U
	b4 = V
	b5 = bF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	b6 = ad + ae
	b7 = b2 - ae
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = b3 + dX
	b8 = af + b4
	b9 = b5 - ae
	if b9 != 0 {
		b2 = b7
		ad = b6
		b3 = af
		b4 = b8
		b5 = b9
		goto W
	}
	ca = b7
	cb = b6
	ag = af
	ah = b8
	goto l
N:
	if 5552 <= uint32(g) {
		goto X
	}
	bg = i
	bh = g
	bi = k
	bj = l
Y:
	e = bg
	bk = bh
	bl = bi
	bm = bj
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bn = bl + dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bo = bn + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bp = bo + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bq = bp + dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	br = bq + dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bs = br + dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bt = bs + dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bu = bt + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bv = bu + dJ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bw = bv + dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bx = bw + dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	by = bx + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bz = by + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bA = bz + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bB = bA + dP
	bC = 15
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+bC))))
	A = bB + dQ
	S = bn + bm + bo + bp + bq + br + bs + bt + bu + bv + bw + bx + by + bz + bA + bB + A
	bD = 16
	bE = e + bD
	B = bk - bD
	if uint32(bC) < uint32(B) {
		e = bE
		bk = B
		bl = A
		bm = S
		goto Z
	}
	if B == 0 {
		aj = A
		ak = S
		goto e
	}
	T = bE
	r = B
	U = A
	V = S
aa:
	bF = r & 3
	if bF != 0 {
		goto V
	}
	ca = r
	cb = T
	ag = U
	ah = V
	goto l
X:
	O = i
	aS = g
	aT = k
	aU = l
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = aT
	aW = aU
	P = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = O + P
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = aV + dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aY = aX + dm
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aZ = aY + dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	a0 = aZ + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	a1 = a0 + dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	a2 = a1 + dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	a3 = a2 + dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	a4 = a3 + ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	a5 = a4 + dt
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	a6 = a5 + du
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	a7 = a6 + dv
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	a8 = a7 + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	a9 = a8 + dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	ba = a9 + dy
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	bb = ba + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	Q = bb + dA
	bc = aX + aW + aY + aZ + a0 + a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + ba + bb + Q
	bd = P + 16
	if bd != 5552 {
		aV = Q
		aW = bc
		P = bd
		goto ac
	}
	be = 65521
	y = base.I32_rem_u_s(bc, be)
	z = base.I32_rem_u_s(Q, be)
	bf = 5552
	R = O + bf
	n = aS - bf
	if 5551 < uint32(n) {
		O = R
		aS = n
		aT = z
		aU = y
		goto ab
	}
	if n == 0 {
		cm = z
		cn = y
		goto k
	}
	if uint32(n) < 16 {
		T = R
		r = n
		U = z
		V = y
		goto aa
	}
	bg = R
	bh = n
	bi = z
	bj = y
	goto Y
O:
	bP = g
	bQ = i
	Z = k
	aa = l
	goto Q
S:
	b1 = s - b0
	goto T
A:
	ao = g
	ap = i
	goto h
B:
	base.MemoryFill(m, cp, int32(0), am)
	goto C
E:
	t = aq
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	as = *(*int32)(unsafe.Add(a, uint32(c)+64))
	at = *(*int32)(unsafe.Add(a, uint32(c)+68))
	au = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = *(*int32)(unsafe.Add(a, uint32(c)+88))
	u = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if t&1 != 0 {
		goto ae
	}
	ay = u
	cu = cr
	cv = t - 2
af:
	if t != 3 {
		goto ag
	}
	cE = ay
ah:
	cF = 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cE
	m.StepsLeft = b - 1
	Fn6319(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(cF) < uint32(aC) {
		t = aC
		goto ad
	}
	aD = aC
	goto F
ae:
	aw = 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(u+cs+2))))
	ax = int32(int64(ed)^int64(cr<<(uint(av)%32))) & au
	ct = at + ax<<(uint(aw)%32)
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	*(*uint16)(unsafe.Add(a, uint32(as+u&ar<<(uint(aw)%32)))) = uint16(ee)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ax
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(u)
	ay = u + aw
	cu = ax
	cv = t - 3
	goto af
ag:
	q = ay
	cw = cu
	cx = cv
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 1
	cy = q + cs
	az = 2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cy+az))))
	aA = int32(int64(ef)^int64(cw<<(uint(av)%32))) & au
	cz = at + aA<<(uint(v)%32)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	*(*uint16)(unsafe.Add(a, uint32(as+q&ar<<(uint(v)%32)))) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aA
	*(*uint16)(unsafe.Add(a, uint32(cz))) = uint16(q)
	cA = q + v
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cy+3))))
	aB = int32(int64(eh)^int64(aA<<(uint(av)%32))) & au
	cB = at + aB<<(uint(v)%32)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	*(*uint16)(unsafe.Add(a, uint32(as+ar&cA<<(uint(v)%32)))) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(cA)
	cC = q + az
	cD = cx - az
	if cD != 0 {
		q = cC
		cw = aB
		cx = cD
		goto ai
	}
	cE = cC
	goto ah
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var k, bk, bl, V, bm, W, g, bn, bo, r, s, X, Y, Z, t, aa int32
	var ab, u, v, ac, ad, ae, w, af, ag, x, y, ah, ai, aj, z, ak int32
	var al, A, B, am, an, ao, C, ap, aq, D, E, ar, as, at, F, au int32
	var av, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ax, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ay, az, aA int32
	var f, b5, b6, b7, b8, b9, ca, cb, cc, cd, aB, ce, aC, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, aD, cp, aE, aF, aG, aH, G, aI, H int32
	var I, J, l, aJ, K, L, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aK, cA, aL, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aM, aN, cK, aO int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, aP, h, c3, aQ, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, aR, dn, aS, do, aT, N, aU int32
	var O, P, aV, dp, aW, n, dq, Q, aX, aY, dr, R, o, ds, dt, d int32
	var S, p, du, dv, dw, dx, aZ, dy, dz, T, dA, dB, dC, i, dD, dE int32
	var U, dF, dG, dH, dI, dJ, a0, dK, e, a1, a2, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a3 int32
	var q, a4, j, d5, d6, d7 int32
	var d8, d9 int64
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch a5 - 1 {
	case 0:
		goto s
	default:
	case 2, 3:
		goto t
	case 4:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 10:
		goto x
	case 13:
		goto y
	}
d:
	q = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if a4 != 0 {
		c = a4
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if j == l2 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d5 != 1 {
		q = j
		goto n
	}
	m.StepsLeft = b - 1
	d6 = Fn6636(m, l0, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		q = j
		goto n
	}
z:
	m.StepsLeft = b
	return -1
m:
	m.StepsLeft = b
	return 0
o:
	if a3 != 0 {
		goto z
	}
	goto d
g:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, d0, d1)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	a3 = d3
	goto o
b:
	m.StepsLeft = b
	return -1
A:
	m.StepsLeft = b - 1
	dY = Fn6636(m, l0, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto d
	}
	goto b
u:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, dL, 8707933, 1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, dP, dQ)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, dU, 8664704, 1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto b
	}
	goto d
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 != 0 {
		c = a2
		goto i
	}
	goto d
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, bZ, 8664608, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b3 = Fn6635(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto b
	}
	ay = c + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	if f == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b5 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, az, 8724185, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b7 == 0 {
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, _consts[85]))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aB == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ce = Fn6525(m, aB, cd)
	a = m.M
	b = m.StepsLeft
	aC = ce
F:
	if aC != 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, _consts[86]))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aD == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cp = Fn6525(m, aD, co)
	a = m.M
	b = m.StepsLeft
	aE = cp
I:
	if aE != 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aK == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cA = Fn6525(m, aK, cz)
	a = m.M
	b = m.StepsLeft
	aL = cA
L:
	if aL != 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if aO == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, aO)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, cQ, 8665135, 1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, cU, cV)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto b
	}
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, cZ, 8716243, 2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto b
	}
	aP = f + 12
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h != 0 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, dh, 8718297, 1)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		ay = f + 24
		goto B
	}
	goto b
w:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, bN, 8686453, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto Q
	}
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, bV, 8664082, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto d
	}
	goto b
v:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, bs, 8648525, 2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bB, 8724185, 1)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw != 0 {
		goto S
	}
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, bJ, 8664280, 1)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto d
	}
	goto b
t:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bj == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bk != 1 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, _consts[88]))
	V = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if V == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bm = Fn6525(m, V, bl)
	a = m.M
	b = m.StepsLeft
	W = bm
V:
	if W == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	bn = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	switch bn - 3 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	bq = Fn6634(m, l0, bp, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	a3 = bq
	goto o
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a6, 8722844, 10)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, bf, 8664280, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = b
	return 0
U:
	W = 0
	goto V
X:
	D = g
	E = 8554440
	ar = 6
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if as == at {
		goto ad
	}
	av = as - at
ae:
	if av == 0 {
		goto g
	}
	goto e
ab:
	A = g
	B = 8403822
	am = 10
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == ao {
		goto ag
	}
	aq = an - ao
ah:
	if aq != 0 {
		goto e
	}
	goto g
aa:
	x = g
	y = 8449865
	ah = 9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ai == aj {
		goto aj
	}
	al = ai - aj
ak:
	if al == 0 {
		goto g
	}
	goto e
Z:
	d8 = *(*int64)(unsafe.Add(a, uint32(g)))
	if d8 == 28258971087630190 {
		goto g
	}
	goto e
Y:
	r = g
	s = 8410533
	X = 7
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Y == Z {
		goto am
	}
	ab = Y - Z
an:
	if ab == 0 {
		goto g
	}
	u = g
	v = 8551910
	ac = 7
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ad == ae {
		goto ap
	}
	ag = ad - ae
aq:
	if ag == 0 {
		goto g
	}
	goto e
W:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo == 7368056 {
		goto g
	}
	goto e
am:
	t = 1
	aa = X - t
	if aa != 0 {
		r = r + t
		s = s + t
		X = aa
		goto al
	}
	ab = 0
	goto an
ap:
	w = 1
	af = ac - w
	if af != 0 {
		u = u + w
		v = v + w
		ac = af
		goto ao
	}
	ag = 0
	goto aq
aj:
	z = 1
	ak = ah - z
	if ak != 0 {
		x = x + z
		y = y + z
		ah = ak
		goto ai
	}
	al = 0
	goto ak
ag:
	C = 1
	ap = am - C
	if ap != 0 {
		A = A + C
		B = B + C
		am = ap
		goto af
	}
	aq = 0
	goto ah
ad:
	F = 1
	au = ar - F
	if au != 0 {
		D = D + F
		E = E + F
		ar = au
		goto ac
	}
	av = 0
	goto ae
S:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, bF, aw)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto b
	}
	goto T
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, bR, ax)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto b
	}
	goto R
C:
	m.StepsLeft = b - 1
	dl = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, az, 8664280, 1)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = *(*int32)(unsafe.Add(a, _consts[88]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aS == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	do = Fn6525(m, aS, dn)
	a = m.M
	b = m.StepsLeft
	aT = do
as:
	if aT == 0 {
		o = aR
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = 8540506
	if N == aU {
		goto at
	}
	if N == 0 {
		goto au
	}
	O = N
	P = aU
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aV != dp {
		goto aw
	}
	aW = 1
	if aV != 0 {
		O = O + aW
		P = P + aW
		goto av
	}
	n = 1
j:
	if n == 0 {
		o = aR
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
	aX = *(*int32)(unsafe.Add(a, uint32(dq)+60))
	if aX == Q {
		R = Q
		goto q
	}
	m.StepsLeft = b - 1
	aY = Fn4575(m, aX, base.I32_rotl(c, int32(29)))
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		R = Q
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = dr
q:
	o = R
p:
	if o == 0 {
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	dt = Fn6526(m, c, ds)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	S = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	switch S - 2 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	default:
	}
f:
	e = 0
c:
	a1 = e
aE:
	if a1 == 0 {
		c = o
		goto i
	}
	goto d
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, b8, b9)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto h
	}
	goto b
E:
	aC = 0
	goto F
G:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, cf, 8664911, 4)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, cj, ck)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto h
	}
	goto b
H:
	aE = 0
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if base.B2i32(G == 0)|base.B2i32(G != aI) != 0 {
		K = G
		L = aI
		goto r
	}
	H = aH + 1
	I = 8443008
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l == 0 {
		K = l
		L = J
		goto r
	}
	aJ = 1
	if l == J {
		H = H + aJ
		I = I + aJ
		goto aF
	}
	K = l
	L = J
r:
	if K-L == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cs = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aF, 8664812, 6)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, cu, cv)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto h
	}
	goto b
aG:
	m.StepsLeft = b - 1
	cq = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aF, 8443007, 5)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto h
	}
	goto b
K:
	aL = 0
	goto L
M:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, cB, 8664938, 6)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, cF, cG)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		goto h
	}
	goto b
N:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	cM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto h
	}
	goto b
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch c3 - 3 {
	case 0:
		goto aH
	default:
	case 2:
		goto aI
	}
k:
	aP = h + 24
	goto O
aI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c6, 8707933, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	db = Fn6634(m, l0, da, 1)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, dd, 8664704, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df != 0 {
		goto b
	}
	goto k
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aQ == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	c4 = Fn6634(m, l0, aQ, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto k
	}
	goto b
ar:
	aT = 0
	goto as
at:
	n = 1
	goto j
au:
	n = 0
	goto j
aw:
	n = 0
	goto j
l:
	a1 = 1
	goto aE
aJ:
	a0 = 1
	m.StepsLeft = b - 1
	dK = Fn10583(m, d, 8502467, S+a0)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		e = a0
		goto c
	}
	goto f
aC:
	d9 = *(*int64)(unsafe.Add(a, uint32(d)))
	if d9 == 28268948331128674 {
		goto l
	}
	goto f
aD:
	m.StepsLeft = b - 1
	dJ = Fn10583(m, d, 8411516, 9)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto l
	}
	goto f
aB:
	m.StepsLeft = b - 1
	dI = Fn10583(m, d, 8565864, 7)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto aJ
	}
	goto l
aA:
	i = 1
	m.StepsLeft = b - 1
	dD = Fn10583(m, d, 8597037, 6)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dE = Fn10583(m, d, 8404315, 6)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		e = i
		goto c
	}
	U = S + 1
	m.StepsLeft = b - 1
	dF = Fn10583(m, d, 8515311, U)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dG = Fn10583(m, d, 8551950, U)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dH = Fn10583(m, d, 8507108, U)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto f
	}
	e = i
	goto c
ay:
	T = 1
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if dA == 7106403 {
		e = T
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if dB == 6778217 {
		e = T
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC != 7496311 {
		goto f
	}
	e = T
	goto c
ax:
	aZ = 1
	m.StepsLeft = b - 1
	dy = Fn10583(m, d, 8475739, 3)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		e = aZ
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn10583(m, d, 8468117, 3)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto f
	}
	e = aZ
	goto c
az:
	p = 1
	m.StepsLeft = b - 1
	du = Fn10583(m, d, 8612940, 5)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn10583(m, d, 8543029, 5)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dw = Fn10583(m, d, 8514534, 5)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dx = Fn10583(m, d, 8609020, 5)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		goto f
	}
	e = p
	goto c
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bh, d, j, h, e, bi, C, Z, D, bj, E, aa, F, bk, aA int32
	var G, ab, H, bl, aB, n, o, y, bm, I, ac, bn, aC, aD, aE, aF int32
	var ad, aG, ae, s, t, J, aH, bo, aI, aJ, z, K, bp, L, af, N int32
	var bq, O, ag, P, br, aK, Q, ah, R, bs, aL, p, q, A, bt, S int32
	var ai, bu, aM, aN, aO, aP, aj, aQ, ak, u, v, T, aR, bv, aS, aT int32
	var aU, al, bw, bx, by, aV, aW, aX, am, an, bz, bA, bB, ao, bC, bD int32
	var bE, w, r, ap, aq, U, V, ar, aY, W, bF, aZ, a0, a1, as, a2 int32
	var a3, bG, at, au, bH, bI, bJ, X, k, l, a4, bK, a5, bL, bM, Y int32
	var av, bN, a6, bO, bP, bQ, bR, bS, aw, bT, bU, bV, i, x, a7, bW int32
	var bX, bY, bZ, b0, a8, a9, ba, b1, bb, b2, b3, b4, bc, b5, bd, b6 int32
	var be, f, g, ax, b7, b8, b9, bf, ay, ca, cb, cc, az, bg, cd, ce int32
	var cf, c int32
	B = 0
	bh = m.G0
	d = bh - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = j + 16
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.B2i32(h&3 == B)|base.B2i32(e == B) == B {
		goto t
	}
	n = h
	o = e
	y = base.B2i32(e != B)
g:
	if y == 0 {
		goto k
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(58 == bm)|base.B2i32(uint32(o) < 4) == 0 {
		goto u
	}
	aG = n
	ae = o
v:
	if ae == 0 {
		goto k
	}
	s = aG
	t = ae
e:
	J = s
	aH = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 58 == bo {
		goto x
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		J = J + aI
		aH = aJ
		goto w
	}
k:
	z = 0
y:
	if z != 0 {
		goto l
	}
	K = 0
	if base.B2i32(h&3 == K)|base.B2i32(e == K) == K {
		goto z
	}
	p = h
	q = e
	A = base.B2i32(e != K)
h:
	if A == 0 {
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(46 == bt)|base.B2i32(uint32(q) < 4) == 0 {
		goto A
	}
	aQ = p
	ak = q
B:
	if ak == 0 {
		goto m
	}
	u = aQ
	v = ak
f:
	T = u
	aR = v
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 46 == bv {
		goto D
	}
	aS = 1
	aT = aR - aS
	if aT != 0 {
		T = T + aS
		aR = aT
		goto C
	}
m:
	aU = 0
E:
	if aU != 0 {
		goto l
	}
	al = 0
	bw = *(*int32)(unsafe.Add(a, _consts[53]))
	if bw != 0 {
		c = al
		goto a
	}
	if l1&268435456 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = al
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
l:
	aV = l1 & 2097152
	aW = l1 & 1048576
	if aW != 0 {
		goto H
	}
	aX = 0
I:
	if aX != 0 {
		goto n
	}
	am = 0
	if base.B2i32(aW == am)|base.B2i32(z == am) == am {
		goto J
	}
	if base.B2i32(aV == 0)|z != 0 {
		goto n
	}
	ao = 0
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	if bC != 0 {
		c = ao
		goto a
	}
	if l1&268435456 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ao
	goto a
t:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bi == 58 {
		goto M
	}
	C = e - 1
	Z = 0
	D = j + 17
	if base.B2i32(D&3 == Z)|base.B2i32(C == Z) != 0 {
		n = D
		o = C
		y = base.B2i32(C != Z)
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bj == 58 {
		s = D
		t = C
		goto e
	}
	E = e - 2
	aa = 0
	F = j + 18
	if base.B2i32(F&3 == aa)|base.B2i32(E == aa) != 0 {
		n = F
		o = E
		y = base.B2i32(E != aa)
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bk == 58 {
		s = F
		t = E
		goto e
	}
	aA = 3
	G = e - aA
	ab = 0
	H = j + 19
	if base.B2i32(H&aA == ab)|base.B2i32(G == ab) != 0 {
		n = H
		o = G
		y = base.B2i32(G != ab)
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bl == 58 {
		s = H
		t = G
		goto e
	}
	aB = e - 4
	n = j + 20
	o = aB
	y = base.B2i32(aB != 0)
	goto g
M:
	s = h
	t = e
	goto e
u:
	I = n
	ac = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = bn ^ 976894522
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		s = I
		t = ac
		goto e
	}
	aE = 4
	aF = I + aE
	ad = ac - aE
	if 3 < uint32(ad) {
		I = aF
		ac = ad
		goto N
	}
	aG = aF
	ae = ad
	goto v
x:
	z = J
	goto y
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bp == 46 {
		goto O
	}
	L = e - 1
	af = 0
	N = j + 17
	if base.B2i32(N&3 == af)|base.B2i32(L == af) != 0 {
		p = N
		q = L
		A = base.B2i32(L != af)
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bq == 46 {
		u = N
		v = L
		goto f
	}
	O = e - 2
	ag = 0
	P = j + 18
	if base.B2i32(P&3 == ag)|base.B2i32(O == ag) != 0 {
		p = P
		q = O
		A = base.B2i32(O != ag)
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if br == 46 {
		u = P
		v = O
		goto f
	}
	aK = 3
	Q = e - aK
	ah = 0
	R = j + 19
	if base.B2i32(R&aK == ah)|base.B2i32(Q == ah) != 0 {
		p = R
		q = Q
		A = base.B2i32(Q != ah)
		goto h
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bs == 46 {
		u = R
		v = Q
		goto f
	}
	aL = e - 4
	p = j + 20
	q = aL
	A = base.B2i32(aL != 0)
	goto h
O:
	u = h
	v = e
	goto f
A:
	S = p
	ai = q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = bu ^ 774778414
	aN = -2139062144
	if (16843008-aM|aM)&aN != aN {
		u = S
		v = ai
		goto f
	}
	aO = 4
	aP = S + aO
	aj = ai - aO
	if 3 < uint32(aj) {
		S = aP
		ai = aj
		goto P
	}
	aQ = aP
	ak = aj
	goto B
D:
	aU = T
	goto E
F:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		c = -1
		goto a
	}
c:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = al
	goto a
n:
	if z == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bS = Fn7677(m, h, e, d)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto R
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	switch x - 8193 {
	case 0:
		goto S
	case 1:
		f = i
		g = i
		goto b
	default:
	}
	if x != 256 {
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b3 != 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 0 {
		goto d
	}
	bc = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5 == bc {
		f = i
		g = i
		goto b
	}
	c = bc
	goto a
H:
	aX = aV
	goto I
J:
	an = 0
	bz = *(*int32)(unsafe.Add(a, _consts[53]))
	if bz != 0 {
		c = an
		goto a
	}
	if l1&268435456 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = an
	goto a
U:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = an
	goto a
K:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ao
	goto a
d:
	c = 0
	goto a
j:
	bg = 0
	if base.B2i32(l1&4194304 == bg)|base.B2i32(az == bg) != 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, _consts[53]))
	if cd != 0 {
		goto d
	}
	if l1&268435456 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
b:
	if l1&536870912 != 0 {
		goto Y
	}
	bf = 0
	if base.B2i32(l1&8388608 == bf)|base.B2i32(g == bf) != 0 {
		az = f
		goto j
	}
	ay = 0
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	if ca != 0 {
		c = ay
		goto a
	}
	if l1&268435456 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ay
	goto a
o:
	f = 0
	g = 1
	goto b
p:
	f = be
	g = 1
	goto b
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 != 99 {
		c = Y
		goto a
	}
	az = Y
	goto j
Q:
	w = h + e
	r = h
	ap = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(r) {
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((aq-58)&255) < 246 {
		goto q
	}
	U = 0
	V = (aq - 48) & 255
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = r + U
	if U == w-1-r {
		goto ae
	}
	aY = 1
	W = U + aY
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aY))))
	aZ = (bF - 48) & 255
	if uint32(aZ) <= 9 {
		goto af
	}
	a1 = W
	as = r + W
ag:
	if V|base.B2i32(1 < uint32(a1)) != 0 {
		goto ah
	}
	a2 = 0
ai:
	if a2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+ap<<2))) = V
	a3 = ap + 1
	if a3 == 4 {
		goto aj
	}
	if uint32(w) <= uint32(ar+1) {
		goto i
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bG == 46 {
		r = ar + 2
		ap = a3
		goto ac
	}
i:
	at = 0
r:
	if at == 0 {
		goto ak
	}
	X = 1
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k - 169 {
	case 0:
		goto al
	case 1, 2:
		goto s
	case 3:
		goto am
	default:
	}
	l = 0
	if k == l {
		f = X
		g = l
		goto b
	}
	if k == 203 {
		goto an
	}
	if k != 100 {
		goto ao
	}
	a4 = 0
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bK&-64 == 64 {
		f = a4
		g = l
		goto b
	}
	c = a4
	goto a
q:
	at = 0
	goto r
ae:
	a1 = w - r
	as = w
	goto ag
af:
	a0 = V*10 + aZ
	if 255 < uint32(a0) {
		goto i
	}
	if uint32(W) <= 2 {
		U = W
		V = a0
		goto ad
	}
	goto i
ah:
	a2 = base.B2i32(aq == 48)
	goto ai
aj:
	at = base.B2i32(w == as)
	goto r
ak:
	au = 0
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	if bH != 0 {
		c = au
		goto a
	}
	if l1&268435456 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = au
	goto a
ap:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = au
	goto a
s:
	if k < 240 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bR < 256 {
		f = X
		g = 0
		goto b
	}
	c = 0
	goto a
an:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bP != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 113 {
		f = 0
		g = l
		goto b
	}
	c = 0
	goto a
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6&-2 == 18 {
		goto as
	}
	if a6 != 51 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO == 100 {
		f = 0
		g = l
		goto b
	}
	c = 0
	goto a
at:
	Y = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av == 168 {
		goto o
	}
	if av == 88 {
		goto ab
	}
	if av != 0 {
		c = Y
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch bN {
	case 0, 2:
		f = 0
		g = l
		goto b
	default:
		c = Y
		goto a
	}
am:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bM&-16 != 16 {
		goto d
	}
	be = 0
	goto p
al:
	a5 = 0
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bL == 254 {
		f = X
		g = a5
		goto b
	}
	c = a5
	goto a
ao:
	if k == 127 {
		f = X
		g = l
		goto b
	}
	if k == 192 {
		goto at
	}
	if k == 198 {
		goto ar
	}
	if k != 10 {
		goto s
	}
	goto o
as:
	f = 0
	g = l
	goto b
R:
	aw = 0
	bT = *(*int32)(unsafe.Add(a, _consts[53]))
	if bT != 0 {
		c = aw
		goto a
	}
	if l1&268435456 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = aw
	goto a
au:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = aw
	goto a
aw:
	if x&-512 == 64512 {
		be = i
		goto p
	}
	if x&-64 != 65152 {
		goto d
	}
	f = 1
	g = i
	goto b
S:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd < 512 {
		f = i
		g = i
		goto b
	}
	if bd == 3512 {
		f = i
		g = i
		goto b
	}
	c = 0
	goto a
T:
	if x != 100 {
		goto ax
	}
	bb = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b2 == 65435 {
		az = bb
		goto j
	}
	c = bb
	goto a
ax:
	if x != 0 {
		goto aw
	}
	a7 = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bW|bX != 0 {
		c = a7
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = bZ | b0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if base.B2i32(bY|(a8|a9) == ba)&base.B2i32(uint32(b1) < 2)|base.B2i32(a8 == ba)&base.B2i32(a9 == 65535) != 0 {
		f = 1
		g = i
		goto b
	}
	c = a7
	goto a
Y:
	ax = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b7 != 0 {
		c = ax
		goto a
	}
	if l1&268435456 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ax
	goto a
ay:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ax
	goto a
Z:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ay
	goto a
W:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
}
func Fn7946(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aw, Z, ax, aa, ay, O, P, Q, R, az, bE, bF, n, o, p float64
	var q, aA, ab, ac, ad, ae, bG, S, af, ag, ah, ai, bH, T, aB, aC float64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ float64
	var bI, j, aR, U, bJ, r, c, d, aj, bK, aS, aT, aU, k, ak, bL int32
	var aV, aW, aX, l, bM, aY, aZ, bN, bO, bP, v, a0, a1, bQ, bR, bS int32
	var w, al, f, g, bT, a2, a3, bU, bV, bW, x, a4, a5, bX, bY, bZ int32
	var y, a6, a7, b0, b1, b2, z, a8, a9, b3, b4, b5, A, ba, bb, b6 int32
	var b7, b8, B, bc, bd, b9, ca, cb, C, be, bf, cc, cd, ce, s, D int32
	var E, F, G, H, V, bg, bh, am, bi, I, W, bj, bk, an, bl, J int32
	var X, bm, bn, ao, bo, K, bp, bq, ap, br, bs, bt, bu, L, aq, ar int32
	var bv, bw, bx, cf, e, t, as, by, bz, cg, ch, ci, h, at, bA, u int32
	var au, bB, bC, cj, ck, cl, i, av, bD, N int32
	Y = float64(0)
	bI = m.G0
	j = bI - 128
	m.G0 = j
	aR = 4103
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	switch U {
	case 0, 3:
		r = aR
		goto m
	case 1, 2:
		goto o
	case 4, 5:
		goto p
	default:
	}
	if U == 22 {
		r = aR
		goto m
	}
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	r = bJ
m:
	c = base.I32_trunc_sat_f64_s(l2)
	d = base.I32_trunc_sat_f64_s(l1)
	if U != 21 {
		goto q
	}
	al = 1
	f = c - al
	g = d - al
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if bT == al {
		goto r
	}
	if l4 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	b8 = Fn7941(m, l0, d, c, l3)
	a = m.M
	b = m.StepsLeft
	B = b8
a:
	if l4 != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	cb = Fn7941(m, l0, g, c, l3)
	a = m.M
	b = m.StepsLeft
	C = cb
b:
	if l4 != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	ce = Fn7941(m, l0, d, f, l3)
	a = m.M
	b = m.StepsLeft
	s = ce
c:
	D = B
	E = s
	F = C
	G = s
y:
	H = 127
	aw = float64(1)
	Z = base.F64_sub(l1, base.F64_convert_i32_s(d))
	ax = base.F64_sub(aw, Z)
	aa = base.F64_sub(l2, base.F64_convert_i32_s(c))
	ay = base.F64_sub(aw, aa)
	O = base.F64_mul(ax, ay)
	V = 24
	P = base.F64_mul(Z, ay)
	Q = base.F64_mul(Z, aa)
	R = base.F64_mul(ax, aa)
	bg = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(V)%32))&H)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(V)%32))&H)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(V)%32))&H)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(V)%32))&H))))))
	bh = 0
	if bh < bg {
		goto z
	}
	am = bh
A:
	if 127 <= am {
		goto B
	}
	bi = am
C:
	I = 255
	W = 16
	bj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(W)%32))&I)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(W)%32))&I)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(W)%32))&I)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(W)%32))&I))))))
	bk = 0
	if bk < bj {
		goto D
	}
	an = bk
E:
	if 255 <= an {
		goto F
	}
	bl = an
G:
	J = 255
	X = 8
	bm = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(X)%32))&J)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(X)%32))&J)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(X)%32))&J)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(X)%32))&J))))))
	bn = 0
	if bn < bm {
		goto H
	}
	ao = bn
I:
	if 255 <= ao {
		goto J
	}
	bo = ao
K:
	K = 255
	bp = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(G&K)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(E&K)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(D&K)), base.F64_mul(R, base.F64_convert_i32_u(F&K))))))
	bq = 0
	if bq < bp {
		goto L
	}
	ap = bq
M:
	if 255 <= ap {
		goto N
	}
	br = ap
O:
	N = bi<<24 | bl<<16 | bo<<8 | br
d:
	m.G0 = j + 128
	m.StepsLeft = b
	return N
p:
	r = 4104
	goto m
P:
	if r == 0 {
		N = -1
		goto d
	}
	bs = 1
	bt = c - bs
	bu = d - bs
	L = -1
	aq = j
	ar = j + 32
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 3 {
		goto R
	}
	bw = 3
	bx = d + bw
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	n = float64(0)
	e = bt
	o = Y
	p = Y
	q = Y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < c+bw {
		goto T
	}
	aF = float64(0)
	if base.F64_lt(p, aF) != 0 {
		goto U
	}
	aG = p
V:
	if base.F64_gt(p, float64(255)) != 0 {
		goto W
	}
	aH = base.F64_add(aG, float64(0.5))
X:
	aI = float64(0)
	if base.F64_lt(n, aI) != 0 {
		goto Y
	}
	aJ = n
Z:
	if base.F64_gt(n, float64(255)) != 0 {
		goto aa
	}
	aK = base.F64_add(aJ, float64(0.5))
ab:
	aL = float64(0)
	if base.F64_lt(q, aL) != 0 {
		goto ac
	}
	aM = q
ad:
	if base.F64_gt(q, float64(127)) != 0 {
		goto ae
	}
	aN = base.F64_add(aM, float64(0.5))
af:
	aO = float64(0)
	if base.F64_lt(o, aO) != 0 {
		goto ag
	}
	aP = o
ah:
	if base.F64_gt(o, float64(255)) != 0 {
		goto ai
	}
	aQ = base.F64_add(aP, float64(0.5))
aj:
	N = base.I32_trunc_sat_f64_s(aH) + base.I32_trunc_sat_f64_s(aK)<<8 + base.I32_trunc_sat_f64_s(aN)<<24 + base.I32_trunc_sat_f64_s(aQ)<<16
	goto d
q:
	if U != 16 {
		goto P
	}
	aj = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l2, float64(0.5))))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = bK - 1
	if aj < aS {
		goto ak
	}
	aT = aS
al:
	aU = 0
	if aU <= aj {
		goto am
	}
	k = aU
an:
	ak = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l1, float64(0.5))))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = bL - 1
	if ak < aV {
		goto ao
	}
	aW = aV
ap:
	aX = 0
	if aX <= ak {
		goto aq
	}
	l = aX
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if bM == 1 {
		goto as
	}
	if l4 != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	bS = Fn7941(m, l0, l, k, l3)
	a = m.M
	b = m.StepsLeft
	w = bS
e:
	N = w
	goto d
ak:
	aT = aj
	goto al
am:
	k = aT
	goto an
ao:
	aW = ak
	goto ap
aq:
	l = aW
	goto ar
as:
	if l4 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bP = Fn7939(m, l0, l, k, l3)
	a = m.M
	b = m.StepsLeft
	v = bP
f:
	N = v
	goto d
av:
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < aY {
		v = l3
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if k < aZ {
		v = l3
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bN+aY <= l {
		v = l3
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bO+aZ <= k {
		v = l3
		goto f
	}
	goto aw
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < a0 {
		w = l3
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if k < a1 {
		w = l3
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bQ+a0 <= l {
		w = l3
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bR+a1 <= k {
		w = l3
		goto e
	}
	goto au
r:
	if l4 != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	bW = Fn7939(m, l0, d, c, l3)
	a = m.M
	b = m.StepsLeft
	x = bW
g:
	if l4 != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	bZ = Fn7939(m, l0, g, c, l3)
	a = m.M
	b = m.StepsLeft
	y = bZ
h:
	if l4 != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	b2 = Fn7939(m, l0, d, f, l3)
	a = m.M
	b = m.StepsLeft
	z = b2
i:
	if l4 != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	b5 = Fn7939(m, l0, g, f, l3)
	a = m.M
	b = m.StepsLeft
	A = b5
j:
	D = x
	E = z
	F = y
	G = A
	goto y
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < a2 {
		x = l3
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < a3 {
		x = l3
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bU+a2 <= d {
		x = l3
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bV+a3 <= c {
		x = l3
		goto g
	}
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < a4 {
		y = l3
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < a5 {
		y = l3
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bX+a4 <= g {
		y = l3
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bY+a5 <= c {
		y = l3
		goto h
	}
	goto aA
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < a6 {
		z = l3
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < a7 {
		z = l3
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b0+a6 <= d {
		z = l3
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b1+a7 <= f {
		z = l3
		goto i
	}
	goto aC
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < a8 {
		A = l3
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < a9 {
		A = l3
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b3+a8 <= g {
		A = l3
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b4+a9 <= f {
		A = l3
		goto j
	}
	goto aE
s:
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < ba {
		B = l3
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < bb {
		B = l3
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b6+ba <= d {
		B = l3
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b7+bb <= c {
		B = l3
		goto a
	}
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < bc {
		C = l3
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < bd {
		C = l3
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b9+bc <= g {
		C = l3
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ca+bd <= c {
		C = l3
		goto b
	}
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < be {
		s = l3
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < bf {
		s = l3
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cc+be <= d {
		s = l3
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if cd+bf <= f {
		s = l3
		goto c
	}
	goto x
z:
	am = bg
	goto A
B:
	bi = H
	goto C
D:
	an = bj
	goto E
F:
	bl = I
	goto G
H:
	ao = bm
	goto I
J:
	bo = J
	goto K
L:
	ap = bp
	goto M
N:
	br = K
	goto O
R:
	az = float64(1)
	m.StepsLeft = b - 1
	bE = m.T0[r].(func(*base.Module, float64, float64) float64)(m, base.F64_sub(base.F64_convert_i32_s(L+d), l1), az)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(ar))) = bE
	m.StepsLeft = b - 1
	bF = m.T0[r].(func(*base.Module, float64, float64) float64)(m, base.F64_sub(base.F64_convert_i32_s(L+c), l2), az)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aq))) = bF
	bv = 8
	L = L + 1
	aq = aq + bv
	ar = ar + bv
	goto Q
T:
	aA = *(*float64)(unsafe.Add(a, uint32(j+(e-bt)<<3)))
	if cf != 0 {
		goto aF
	}
	af = n
	u = bu
	au = j + 32
	ag = o
	ah = p
	ai = q
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx <= u {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		goto n
	}
	bH = *(*float64)(unsafe.Add(a, uint32(au)))
	T = base.F64_mul(aA, bH)
	if l4 != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	cl = Fn7941(m, l0, u, e, l3)
	a = m.M
	b = m.StepsLeft
	i = cl
k:
	av = 255
	bD = 8
	af = base.F64_add(af, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>(uint(bD)%32))&av)))
	u = u + 1
	au = au + bD
	ag = base.F64_add(ag, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>16)&av)))
	ah = base.F64_add(ah, base.F64_mul(T, base.F64_convert_i32_u(i&av)))
	ai = base.F64_add(ai, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>24)&127)))
	goto aG
n:
	n = aB
	e = e + 1
	o = aC
	p = aD
	q = aE
	goto S
aF:
	ab = n
	t = bu
	as = j + 32
	ac = o
	ad = p
	ae = q
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx <= t {
		aB = ab
		aC = ac
		aD = ad
		aE = ae
		goto n
	}
	bG = *(*float64)(unsafe.Add(a, uint32(as)))
	S = base.F64_mul(aA, bG)
	if l4 != 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	ci = Fn7939(m, l0, t, e, l3)
	a = m.M
	b = m.StepsLeft
	h = ci
l:
	at = 255
	bA = 8
	ab = base.F64_add(ab, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>(uint(bA)%32))&at)))
	t = t + 1
	as = as + bA
	ac = base.F64_add(ac, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>16)&at)))
	ad = base.F64_add(ad, base.F64_mul(S, base.F64_convert_i32_u(h&at)))
	ae = base.F64_add(ae, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>24)&127)))
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < by {
		h = l3
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if e < bz {
		h = l3
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cg+by <= t {
		h = l3
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ch+bz <= e {
		h = l3
		goto l
	}
	goto aL
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u < bB {
		i = l3
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if e < bC {
		i = l3
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cj+bB <= u {
		i = l3
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ck+bC <= e {
		i = l3
		goto k
	}
	goto aI
U:
	aG = aF
	goto V
W:
	aH = float64(255.5)
	goto X
Y:
	aJ = aI
	goto Z
aa:
	aK = float64(255.5)
	goto ab
ac:
	aM = aL
	goto ad
ae:
	aN = float64(127.5)
	goto af
ag:
	aP = aO
	goto ah
ai:
	aQ = float64(255.5)
	goto aj
}
func Fn8138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bs, c, bt, ao, bu, E, o, bv, bw, F, bx, ap, aq, R, S int32
	var ar, as, by, bz, at, G, au, H, av, aw, T, ax, p, x, bA, bB int32
	var I, bC, ay, az, U, V, aA, aB, bD, bE, aC, J, aD, K, aE, bF int32
	var W, aF, aG, bG, aH, aI, aJ, bH, L, X, bI, bJ, aK, bK, bL, bM int32
	var Y, aL, bN, bO, bP, bQ, Z, bR, bS, aM, bT, bU, aa, bV, bW, aN int32
	var bX, bY, ab, bZ, b0, aO, b1, b2, ac, b3, b4, aP, b5, b6, ad, b7 int32
	var aQ, aR, b8, b9, h, i, j, k, l, ca, cb, ae, cc, aS, e, cd int32
	var f, ce, cf, cg, ch, ci, cj, ck, d, af, ag, aT, aU, y, B, z int32
	var ah, ai, r, q, aV, cl, aW, cm, cn, co, aX, aY, cp, cq, cr, aj int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, cs, a7, a8, A, N, ct, a9, ba int32
	var O, cu, bb, bc, bd, be, bf, cv, cw, s, t, u, v, cx, P, cy int32
	var cz, cA, cB, cC, cD, bg, cE, cF, cG, cH, cI, C, n, Q, cJ, cK int32
	var cL, cM, cN, cO, bh, cP, cQ, cR, cS, cT, D, w, ak, cU, bi, al int32
	var cV, bj, cW, bk, cX, bl, cY, bm, cZ, bn, c0, bo, bp, bq int32
	var br, am, an float64
	g = 0
	bs = m.G0
	c = bs - 32
	m.G0 = c
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bt != 9 {
		goto s
	}
	E = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bv == 8 {
		goto t
	}
	T = o
u:
	ax = 1
	if T != 0 {
		goto v
	}
	h = 18
	i = ax
	j = E
	k = g
	l = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, l, i, k, h, j)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	aS = 40
	e = *(*int32)(unsafe.Add(a, uint32(cc-aS)))
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	f = *(*int32)(unsafe.Add(a, uint32(cd-aS)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = m.G0
	d = ck - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	af = d + 28
	ag = d + 24
	aT = d + 20
	aU = d + 16
	y = d + 12
	B = d + 8
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if ah <= z {
		A = z
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai <= 0 {
		A = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	if 0 < q {
		goto x
	}
y:
	aV = base.B2i32(q+ah <= 0)
z:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cl <= q {
		A = z
		goto c
	}
	if 0 < r {
		goto A
	}
B:
	aW = base.B2i32(r+ai <= 0)
C:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW|(base.B2i32(cm <= r)|aV) != 0 {
		A = z
		goto c
	}
	if q < 0 {
		goto D
	}
	aY = q
E:
	if r < 0 {
		goto F
	}
	aj = aY
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if aZ < a0+aj {
		goto H
	}
	a2 = a0
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a3 < a4+a5 {
		goto J
	}
	a7 = a4
	a8 = a2
K:
	if a8 <= 0 {
		A = z
		goto c
	}
	A = base.B2i32(0 < a7)
c:
	if A == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = N + ct
	if a9 < N {
		goto L
	}
	ba = a9
M:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = O + cu
	if bb < O {
		goto N
	}
	bc = bb
O:
	bd = 2064
	be = 1040
	bf = 16
	br = float64(100)
	am = base.F64_div(base.F64_convert_i32_s(ae), br)
	an = base.F64_div(base.F64_convert_i32_s(100-ae), br)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = N
	t = cw
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ba {
		goto j
	}
	u = cv
	v = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != bc {
		goto R
	}
	bq = 1
	s = s + bq
	t = t + bq
	goto P
S:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = cb
	goto i
s:
	ao = 9
	m.StepsLeft = b - 1
	Fn671(m, ao, ao)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu == 0 {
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
k:
	Y = l0 + 96
	aL = 4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bN == aL {
		goto T
	}
	m.StepsLeft = b - 1
	bP = Fn696(m, Y, c+8, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		goto l
	}
	h = 0
	i = aL
	j = Y
	k = g
	l = 9
	goto a
v:
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h = 0
	i = ax
	j = E
	k = bM + 16
	l = 3
	goto a
d:
	X = l0 + 80
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bI == 4 {
		goto U
	}
	aK = 3
	m.StepsLeft = b - 1
	bK = Fn696(m, X, c+12, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if bK != 0 {
		goto k
	}
	h = 0
	i = aK
	j = X
	k = g
	l = 9
	goto a
V:
	bH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = 0
	i = aF
	j = x
	k = bH + 16
	l = 3
	goto a
m:
	h = aJ
	i = aH
	j = aI
	k = g
	l = 9
	goto a
W:
	aG = l0 - -64
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 8 {
		L = aG
		goto d
	}
	aH = 2
	aI = aG
	aJ = 18
	goto m
n:
	x = l0 - -64
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bA == 8 {
		goto X
	}
	W = p
Y:
	aF = 2
	if W != 0 {
		goto V
	}
	aH = aF
	aI = x
	aJ = 18
	goto m
t:
	if o == 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if F == o {
		p = o
		goto n
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bx&1 != 0 {
		goto Z
	}
	at = F
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(G == o)
	if G == o {
		H = au
		goto g
	}
	if G != 0 {
		at = G
		goto aa
	}
	H = au
g:
	av = H
ab:
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	if av != 0 {
		p = aw
		goto n
	}
	T = aw
	goto u
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if ap == 0 {
		goto ac
	}
	aq = ap + 1
	R = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aq - 1
	ar = 0
	as = base.B2i32(S != ar)
	if S == ar {
		H = as
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+288))
	bz = *(*int32)(unsafe.Add(a, uint32(by+R)))
	if bz != o {
		aq = S
		R = R + 4
		goto ad
	}
	H = as
	goto g
ac:
	av = 0
	goto ab
X:
	if p == 0 {
		L = x
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if I == p {
		L = x
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bC&1 != 0 {
		goto ae
	}
	aC = I
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(J == p)
	if J == p {
		K = aD
		goto h
	}
	if J != 0 {
		aC = J
		goto af
	}
	K = aD
h:
	aE = K
ag:
	if aE != 0 {
		L = x
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, _consts[93]))
	W = bF
	goto Y
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if ay == 0 {
		goto ah
	}
	az = ay + 1
	U = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = az - 1
	aA = 0
	aB = base.B2i32(V != aA)
	if V == aA {
		K = aB
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+288))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+U)))
	if bE != p {
		az = V
		U = U + 4
		goto ai
	}
	K = aB
	goto h
ah:
	aE = 0
	goto ag
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	goto k
l:
	Z = l0 + 112
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bR == 4 {
		goto aj
	}
	aM = 5
	m.StepsLeft = b - 1
	bT = Fn696(m, Z, c+28, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT != 0 {
		goto o
	}
	h = 0
	i = aM
	j = Z
	k = g
	l = 9
	goto a
T:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	goto l
o:
	aa = l0 + 128
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bV == 4 {
		goto ak
	}
	aN = 6
	m.StepsLeft = b - 1
	bX = Fn696(m, aa, c+24, aN)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 0 {
		goto p
	}
	h = 0
	i = aN
	j = aa
	k = g
	l = 9
	goto a
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bS
	goto o
p:
	ab = l0 + 144
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if bZ == 4 {
		goto al
	}
	aO = 7
	m.StepsLeft = b - 1
	b1 = Fn696(m, ab, c+20, aO)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 != 0 {
		goto q
	}
	h = 0
	i = aO
	j = ab
	k = g
	l = 9
	goto a
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	goto p
q:
	ac = l0 + 160
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if b3 == 4 {
		goto am
	}
	aP = 8
	m.StepsLeft = b - 1
	b5 = Fn696(m, ac, c+16, aP)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 != 0 {
		goto r
	}
	h = 0
	i = aP
	j = ac
	k = g
	l = 9
	goto a
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b0
	goto q
r:
	ad = l0 + 176
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if b7 == 4 {
		goto an
	}
	aR = 9
	m.StepsLeft = b - 1
	b8 = Fn696(m, ad, c+4, aR)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if b8 != 0 {
		goto S
	}
	h = 0
	i = aR
	j = ad
	k = g
	l = 9
	goto a
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	goto r
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ
	ae = aQ
	goto i
j:
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto w
x:
	if uint32(q^2147483647) < uint32(ah) {
		aV = 0
		goto z
	}
	goto y
A:
	if uint32(r^2147483647) < uint32(ai) {
		aW = 0
		goto C
	}
	goto B
D:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn - q
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = co + q
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	aY = aX
	goto E
F:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cp - r
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cq + r
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = cr
	goto G
H:
	a1 = aZ - aj
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	a2 = a1
	goto I
J:
	a6 = a3 - a5
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = a6
	a8 = cs
	goto K
L:
	ba = N
	goto M
N:
	bc = O
	goto O
R:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	P = 0
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	if s < cy {
		C = P
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	if cz < s {
		C = P
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	if v < cA {
		C = P
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	if cB < v {
		C = P
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	if cC != 0 {
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+s<<2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+v))))
	C = cI
e:
	n = C
ap:
	if cx != n {
		goto aq
	}
ar:
	bp = 1
	u = u + bp
	v = v + bp
	goto Q
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	bg = 2
	cE = *(*int32)(unsafe.Add(a, uint32(cD+s<<(uint(bg)%32))))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+v<<(uint(bg)%32))))
	n = cF
	goto ap
aq:
	if e != f {
		goto as
	}
	bo = n
at:
	m.StepsLeft = b - 1
	Fn7725(m, e, u, t, bo)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	Q = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	if t < cJ {
		D = Q
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	if cK < t {
		D = Q
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	if u < cL {
		D = Q
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	if cM < u {
		D = Q
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if cN != 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+t<<2)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+u))))
	D = cT
f:
	w = D
av:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	if ak != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+bf+n<<2)))
	bi = cU
ax:
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if al != 0 {
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+bf+w<<2)))
	bj = cV
az:
	if ak != 0 {
		goto aA
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f+be+n<<2)))
	bk = cW
aB:
	if al != 0 {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e+be+w<<2)))
	bl = cX
aD:
	if ak != 0 {
		goto aE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f+bd+n<<2)))
	bm = cY
aF:
	if al != 0 {
		goto aG
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e+bd+w<<2)))
	bn = cZ
aH:
	m.StepsLeft = b - 1
	c0 = Fn7722(m, e, base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bi)), base.F64_mul(an, base.F64_convert_i32_s(bj)))), base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bk)), base.F64_mul(an, base.F64_convert_i32_s(bl)))), base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bm)), base.F64_mul(an, base.F64_convert_i32_s(bn)))), 0)
	a = m.M
	b = m.StepsLeft
	bo = c0
	goto at
au:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	bh = 2
	cP = *(*int32)(unsafe.Add(a, uint32(cO+t<<(uint(bh)%32))))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+u<<(uint(bh)%32))))
	w = cQ
	goto av
aw:
	bi = int32(uint32(n)>>16) & 255
	goto ax
ay:
	bj = int32(uint32(w)>>16) & 255
	goto az
aA:
	bk = int32(uint32(n)>>8) & 255
	goto aB
aC:
	bl = int32(uint32(w)>>8) & 255
	goto aD
aE:
	bm = n & 255
	goto aF
aG:
	bn = w & 255
	goto aH
}
func Fn8175(m *base.Module, l0 int32, l1 int32) {
	Q := m.StepsLeft
	a := m.M
	var aG, b, R, y, h, aD, z, aH, ak, al, am, an, ao, e, A, S int32
	var B, f, C, T, D, E, ap, aq, ar, as, F, G, H, I, at, au int32
	var av, aw, J, K, L, N, ax, ay, az, O, i, j, c, k, U, l int32
	var g, n, V, o, p, q, r, s, t, u, v, w, x, P, aA, aB int32
	var aE, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var aC, aF int32
	aG = m.G0
	b = aG + -64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	for {
		Q--
		if Q < 0 {
			Q = base.StepsOut(m, Q)
		}
		if z != 64 {
			aH = *(*int32)(unsafe.Add(a, uint32(l1+z)))
			*(*int32)(unsafe.Add(a, uint32(z+b))) = aH
			z = z + 4
			continue
		}
		break
		break
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = 3
	A = base.I32_rotl(an+((y^R)&h^R+aD), e)
	S = 7
	B = base.I32_rotl(R+al+(A&(h^y)^y), S)
	f = 11
	C = base.I32_rotl(y+am+(B&(A^h)^h), f)
	T = 19
	D = base.I32_rotl(h+ak+(C&(A^B)^A), T)
	E = base.I32_rotl(ao+A+(D&(B^C)^B), e)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = base.I32_rotl(B+as+(E&(D^C)^C), S)
	G = base.I32_rotl(C+ar+(F&(D^E)^D), f)
	H = base.I32_rotl(D+aq+(G&(F^E)^E), T)
	I = base.I32_rotl(E+ap+(H&(G^F)^F), e)
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = base.I32_rotl(F+aw+(I&(G^H)^G), S)
	K = base.I32_rotl(G+av+(J&(H^I)^H), f)
	L = base.I32_rotl(H+au+(K&(J^I)^I), T)
	N = base.I32_rotl(I+at+(L&(J^K)^J), e)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = base.I32_rotl(J+az+(N&(K^L)^K), S)
	i = base.I32_rotl(K+ay+(O&(L^N)^L), f)
	j = base.I32_rotl(L+ax+(i&(N^O)^N), T)
	c = 1518500249
	k = base.I32_rotl(an+N+(j&(i|O)|i&O)+c, e)
	U = 5
	l = base.I32_rotl(O+ao+(k&(i|j)|i&j)+c, U)
	g = 9
	n = base.I32_rotl(i+ap+(l&(k|j)|k&j)+c, g)
	V = 13
	o = base.I32_rotl(j+at+(n&(l|k)|l&k)+c, V)
	p = base.I32_rotl(al+k+(o&(l|n)|l&n)+c, e)
	q = base.I32_rotl(l+as+(p&(o|n)|o&n)+c, U)
	r = base.I32_rotl(n+aw+(q&(o|p)|o&p)+c, g)
	s = base.I32_rotl(o+az+(r&(q|p)|q&p)+c, V)
	t = base.I32_rotl(am+p+(s&(q|r)|q&r)+c, e)
	u = base.I32_rotl(q+ar+(t&(s|r)|s&r)+c, U)
	v = base.I32_rotl(r+av+(u&(s|t)|s&t)+c, g)
	w = base.I32_rotl(s+ay+(v&(u|t)|u&t)+c, V)
	x = base.I32_rotl(ak+t+(w&(u|v)|u&v)+c, e)
	P = base.I32_rotl(u+aq+(x&(w|v)|w&v)+c, U)
	aA = base.I32_rotl(v+au+(P&(w|x)|w&x)+c, g)
	aB = base.I32_rotl(w+ax+(aA&(P|x)|P&x)+c, V)
	aE = aB ^ aA
	d = 1859775393
	W = base.I32_rotl(an+x+(aE^P)+d, e)
	X = base.I32_rotl(P+ap+(W^aE)+d, g)
	Y = base.I32_rotl(aA+ao+(X^(W^aB))+d, f)
	Z = 15
	aa = base.I32_rotl(aB+at+(X^W^Y)+d, Z)
	ab = base.I32_rotl(am+W+(Y^X^aa)+d, e)
	ac = base.I32_rotl(X+av+(Y^aa^ab)+d, g)
	ad = base.I32_rotl(Y+ar+(ac^(aa^ab))+d, f)
	ae = base.I32_rotl(aa+ay+(ac^ab^ad)+d, Z)
	af = base.I32_rotl(al+ab+(ad^ac^ae)+d, e)
	ag = base.I32_rotl(ac+aw+(ad^ae^af)+d, g)
	ah = base.I32_rotl(ad+as+(ag^(ae^af))+d, f)
	ai = base.I32_rotl(ae+az+(ag^af^ah)+d, Z)
	aj = base.I32_rotl(ak+af+(ah^ag^ai)+d, e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + aj
	aC = base.I32_rotl(ag+au+(ah^ai^aj)+d, g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + R
	aF = base.I32_rotl(ah+aq+(ai^aj^aC)+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(ai+ax+(aC^aj^aF)+d, Z) + h
	m.StepsLeft = Q
	return
}
func Fn8229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, c, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, n, Y, h, Z int32
	var o, aa, p, ab, ac, ad, q, ae, af, ag, r, ah, s, ai, t, aj int32
	var u, ak, b0, bp, b1, bq, br, bs, b2, b3, bt, bu, bv, v, al, d int32
	var am, an, ao, ap, aq, i, ar, j, as, w, at, x, au, y, av, z int32
	var aw, A, ax, B, ay, e, az, C, aA, D, aB, aC, aD, E, aE, aF int32
	var aG, F, aH, G, aI, H, aJ, I, aK, k, aL, f, aM, aN, aO, aP int32
	var aQ, J, aR, K, aS, L, aT, N, aU, O, aV, l, aW, P, aX, Q int32
	var aY, g, aZ, R, a0, S, a1, a2, a3, T, a4, a5, a6, U, a7, V int32
	var a8, W, a9, X, ba, bb, bw, b4, b5, b6, bx, by, bz, b7, b8, b9 int32
	var bA, bB, bC, bc, bD, ca, cb, cc, bE, bF, bG, cd, ce, cf, bH, bI int32
	var bJ, bd, bK, cg, ch, ci, bL, bM, bN, bO, cj, ck, cl, bP, bQ, bR int32
	var be, bS, cm, cn, co, bT, bU, bV, cp, cq, cr, bW, bX, bY int32
	bZ = m.G0
	c = bZ + -64
	m.G0 = c
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn10630(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	Y = bm
	Z = -16
	aa = bg
	ab = bi
	ad = bo
	ae = bl
	ag = bj
	ah = bh
	ai = bn
	aj = bk
	ak = bf
	n = Y
	h = Z
	o = aa
	p = ab
	ac = ad
	q = ae
	af = ag
	r = ah
	s = ai
	t = aj
	u = ak
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))))
			bp = 2
			b1 = *(*int32)(unsafe.Add(a, uint32(c+b0<<(uint(bp)%32))))
			bq = b1 + (n ^ s ^ q + ac)
			br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[101]))))
			bs = 32
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))))
			b3 = *(*int32)(unsafe.Add(a, uint32(c+b2<<(uint(bp)%32))))
			bt = b3 + (af + (r | (o ^ -1) ^ p)) + 1352829926
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))))
			bv = 10
			Y = s
			Z = h + 1
			aa = base.I32_rotl(r, bv)
			ab = int32(int64(bt<<(uint(bu)%32))+int64(u)) + int32(uint32(bt)>>(uint(bs-bu)%32))
			ad = t
			ae = base.I32_rotl(n, bv)
			ag = u
			ah = p
			ai = int32(int64(bq<<(uint(br)%32))+int64(t)) + int32(uint32(bq)>>(uint(bs-br)%32))
			aj = q
			ak = o
			n = Y
			h = Z
			o = aa
			p = ab
			ac = ad
			q = ae
			af = ag
			r = ah
			s = ai
			t = aj
			u = ak
			continue
		}
		break
		break
	}
	al = n
	am = 16
	ao = ac
	aq = af
	ar = r
	as = q
	at = s
	au = t
	av = u
	aw = o
	ax = p
	v = al
	d = am
	an = ao
	ap = aq
	i = ar
	j = as
	w = at
	x = au
	y = av
	z = aw
	A = ax
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		be = 2
		bS = int32(uint32(d)>>(uint(be)%32)) & 1073741820
		cm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[104])))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
		co = *(*int32)(unsafe.Add(a, uint32(c+cn<<(uint(be)%32))))
		bT = cm + (co + ((w^i)&z ^ i + ap))
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
		bV = 32
		cp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
		cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))))
		cr = *(*int32)(unsafe.Add(a, uint32(c+cq<<(uint(be)%32))))
		bW = cp + (cr + ((v^j)&A ^ j + an))
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))))
		bY = 10
		al = A
		am = d + 1
		ao = x
		aq = y
		ar = w
		as = base.I32_rotl(v, bY)
		at = int32(int64(bT<<(uint(bU)%32))+int64(y)) + int32(uint32(bT)>>(uint(bV-bU)%32))
		au = j
		av = z
		aw = base.I32_rotl(i, bY)
		ax = int32(int64(bW<<(uint(bX)%32))+int64(x)) + int32(uint32(bW)>>(uint(bV-bX)%32))
		v = al
		d = am
		an = ao
		ap = aq
		i = ar
		j = as
		w = at
		x = au
		y = av
		z = aw
		A = ax
		continue
		break
	}
	ay = v
	az = 32
	aA = A
	aB = w
	aD = an
	aE = z
	aG = ap
	aH = i
	aI = j
	aJ = x
	aK = y
	B = ay
	e = az
	C = aA
	D = aB
	aC = aD
	E = aE
	aF = aG
	F = aH
	G = aI
	H = aJ
	I = aK
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		bd = 2
		bK = int32(uint32(e)>>(uint(bd)%32)) & 1073741820
		cg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104])))
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
		ci = *(*int32)(unsafe.Add(a, uint32(c+ch<<(uint(bd)%32))))
		bL = -1
		bM = cg + (ci + (D | (F ^ bL) ^ G + aF))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))))
		bO = 32
		cj = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))))
		cl = *(*int32)(unsafe.Add(a, uint32(c+ck<<(uint(bd)%32))))
		bP = cj + (cl + (C | (B ^ bL) ^ E + aC))
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))))
		bR = 10
		ay = C
		az = e + 1
		aA = int32(int64(bP<<(uint(bQ)%32))+int64(H)) + int32(uint32(bP)>>(uint(bO-bQ)%32))
		aB = int32(int64(bM<<(uint(bN)%32))+int64(I)) + int32(uint32(bM)>>(uint(bO-bN)%32))
		aD = H
		aE = base.I32_rotl(B, bR)
		aG = I
		aH = D
		aI = base.I32_rotl(F, bR)
		aJ = E
		aK = G
		B = ay
		e = az
		C = aA
		D = aB
		aC = aD
		E = aE
		aF = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		continue
		break
	}
	aL = B
	aM = 48
	aO = aC
	aQ = aF
	aR = F
	aS = E
	aT = C
	aU = H
	aV = I
	aW = G
	aX = D
	k = aL
	f = aM
	aN = aO
	aP = aQ
	J = aR
	K = aS
	L = aT
	N = aU
	O = aV
	l = aW
	P = aX
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		bc = 2
		bD = int32(uint32(f)>>(uint(bc)%32)) & 1073741820
		ca = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[104])))
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
		cc = *(*int32)(unsafe.Add(a, uint32(c+cb<<(uint(bc)%32))))
		bE = ca + (cc + ((J^l)&P ^ l + aN))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
		bG = 32
		cd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[107])))
		ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))))
		cf = *(*int32)(unsafe.Add(a, uint32(c+ce<<(uint(bc)%32))))
		bH = cd + (cf + ((k^L)&K ^ k + aP))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))))
		bJ = 10
		aL = L
		aM = f + 1
		aO = O
		aQ = N
		aR = P
		aS = base.I32_rotl(k, bJ)
		aT = int32(int64(bH<<(uint(bI)%32))+int64(N)) + int32(uint32(bH)>>(uint(bG-bI)%32))
		aU = K
		aV = l
		aW = base.I32_rotl(J, bJ)
		aX = int32(int64(bE<<(uint(bF)%32))+int64(O)) + int32(uint32(bE)>>(uint(bG-bF)%32))
		k = aL
		f = aM
		aN = aO
		aP = aQ
		J = aR
		K = aS
		L = aT
		N = aU
		O = aV
		l = aW
		P = aX
		continue
		break
	}
	aY = k
	aZ = 64
	a0 = L
	a1 = K
	a3 = aN
	a4 = P
	a6 = aP
	a7 = J
	a8 = l
	a9 = N
	ba = O
	Q = aY
	g = aZ
	R = a0
	S = a1
	a2 = a3
	T = a4
	a5 = a6
	U = a7
	V = a8
	W = a9
	X = ba
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 80 {
			bb = 2
			bw = int32(uint32(g)>>(uint(bb)%32)) & 1073741820
			b4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104])))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))))
			b6 = *(*int32)(unsafe.Add(a, uint32(c+b5<<(uint(bb)%32))))
			bx = b4 + (b6 + (Q ^ T ^ V + a2))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))))
			bz = 32
			b7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107])))
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))))
			b9 = *(*int32)(unsafe.Add(a, uint32(c+b8<<(uint(bb)%32))))
			bA = b7 + (b9 + (U | (S ^ -1) ^ R + a5))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))))
			bC = 10
			aY = T
			aZ = g + 1
			a0 = int32(int64(bA<<(uint(bB)%32))+int64(W)) + int32(uint32(bA)>>(uint(bz-bB)%32))
			a1 = base.I32_rotl(U, bC)
			a3 = X
			a4 = int32(int64(bx<<(uint(by)%32))+int64(X)) + int32(uint32(bx)>>(uint(bz-by)%32))
			a6 = W
			a7 = R
			a8 = base.I32_rotl(Q, bC)
			a9 = S
			ba = V
			Q = aY
			g = aZ
			R = a0
			S = a1
			a2 = a3
			T = a4
			a5 = a6
			U = a7
			V = a8
			W = a9
			X = ba
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W + bf
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q + bh
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T + bi
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a2 + bj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + bl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 + bo
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, aw, ax, ay, az, v, aA, U, V, g, h, w, d, W, aB int32
	var i, x, y, aC, X, Y, Z, z, aD, aa, ab, A, B, ac, ad, aE int32
	var aF, aG, aH, C, aI, aJ, aK, aL, j, k, l, n, ae, aM, aN, aO int32
	var D, f, E, af, ag, F, ah, o, G, ai, H, aP, aQ, p, aR, aS int32
	var q, aj, I, ak, r, al, J, am, K, aT, L, an, N, ao, s, ap int32
	var O, aq, P, aU, e, ar, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, Q, a6, a7, R, a8, a9, ba, bb, bc, bd, be, t, bf, bg, bh int32
	var as, bi, bj, bk, S, at, bl, bm, bn, bo, au, bp, bq, br, u, bs int32
	var bt, T int32
	av = m.G0
	c = av - 16
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	m.StepsLeft = b - 1
	ay = Fn8421(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v&65280 != 0 {
		goto p
	}
	U = 0
	V = 0
q:
	g = l0
	h = l1
	w = V
	d = U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	if base.B2i32(base.B2i32(d == 230)|base.B2i32(uint32(d-12363) < 9)|(base.B2i32(d == 12791)|base.B2i32(uint32(d-596) < 150)) == 0)&base.B2i32(29 < uint32(d-12459)) != 0 {
		j = g
		k = h
		goto e
	}
	i = 0
	x = 11243392
	y = 256
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -25 {
		j = g
		k = h
		goto e
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aC == d {
		goto t
	}
	i = i - 1
	x = x + 4
	y = y + 256
	goto s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	U = aA
	V = 1
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v & 255
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(v)>>6)&67108860)+uint32(_consts[110]))))
	goto u
f:
	af = E & 65535
	if af|base.B2i32(12287 < uint32(d-7680)) != 0 {
		q = af
		goto g
	}
	ag = 0
	F = 409
	ah = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ah
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= o {
		goto x
	}
	G = o + (F - 1)
	ai = 1
	H = G >> (uint(ai) % 32)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(G&2147483646<<(uint(ai)%32))+uint32(_consts[111]))))
	if uint32(d) < uint32(aP) {
		goto y
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1|2)+uint32(_consts[111]))))
	if uint32(d&65535) <= uint32(aQ) {
		p = H
		goto l
	}
	o = H + 1
	goto w
e:
	l = 11267408
	n = -20
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(ae) {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(aM) < uint32(d) {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+(d-ae)<<1))))
	D = j
	f = k
	E = aO
	goto f
c:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aL
	goto b
B:
	if l3 == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aG = Fn8421(m, l2, c+12, c+8, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = 66
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(aI)
	aJ = 10267
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 3
	goto c
r:
	if h == 0 {
		goto B
	}
	W = 1
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	h = h - W
	w = W
	d = aB
	goto k
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE | y
	goto c
t:
	if h == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = 2
	z = (base.B2i32(d == 596)|base.B2i32(d == 652)|base.B2i32(uint32(d-601) < uint32(Z)))&base.B2i32(Y == 769) - i
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(Z)%32))+uint32(_consts[113]))))
	if Y == aD {
		goto E
	}
	aa = z
F:
	A = g
	B = h
	ac = aa<<1 + 11267344
G:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ad != 0 {
		D = A
		f = B
		E = ad
		goto f
	}
	j = A
	k = B
	goto e
E:
	ab = 1
	A = g + 4
	B = h - ab
	ac = z<<(uint(ab)%32) + 11243328
	goto G
D:
	X = 0
	if l3 == X {
		goto C
	}
	aa = X - i
	goto F
A:
	D = j
	f = k
	E = 0
	goto f
m:
	l = l + 8
	n = n + 4
	goto z
g:
	if base.B2i32(42663 < uint32(d-131083))|q == 0 {
		goto H
	}
	L = q
I:
	if L != 0 {
		e = L
		goto d
	}
J:
	switch d - 65093 {
	case 0:
		t = 9022
		goto h
	case 1:
		goto K
	default:
	}
	an = 0
	if 191 < uint32(d-63773) {
		e = an
		goto d
	}
	N = 7
	ao = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ao
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N <= s {
		goto N
	}
	ap = s + (N - 1)
	O = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[114]))))
	if d < aq {
		goto O
	}
	if uint32(d) <= uint32(aq) {
		P = O
		goto n
	}
	s = O + 1
	goto M
P:
	if p < 0 {
		q = ag
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[115]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[111]))))
	q = d + aR - aS
	goto g
l:
	goto P
x:
	p = -1
	goto l
y:
	F = H
	ah = o
	goto v
i:
	g = D
	h = f
	w = 0
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	goto i
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 3 {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn8421(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = br
S:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(e)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>7)&510)+uint32(_consts[116]))))
	bt = bs + 33
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bt)
	T = u + 2
	goto j
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf != 2 {
		goto T
	}
	m.StepsLeft = b - 1
	bi = Fn8421(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = bk
U:
	at = 8
	bl = t<<(uint(at)%32) | int32(uint32(t&65280)>>(uint(at)%32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bl)
	T = S + 2
	goto j
d:
	ar = 0
	if base.B2i32(d == ar)|e == ar {
		goto V
	}
	if uint32(e) <= 127 {
		goto W
	}
	if uint32(e) <= 255 {
		goto X
	}
	if 32511 < uint32(e) {
		goto Q
	}
	t = e
	goto h
H:
	aj = d - 131072
	I = 303
	ak = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ak
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= r {
		goto aa
	}
	al = r + (I - 1)
	J = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[117]))))
	if aj < am {
		goto ab
	}
	if uint32(aj) <= uint32(am) {
		K = J
		goto o
	}
	r = J + 1
	goto Z
ac:
	if K < 0 {
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[118]))))
	L = aT
	goto I
o:
	goto ac
aa:
	K = -1
	goto o
ab:
	I = J
	ak = r
	goto Y
K:
	t = 9021
	goto h
ad:
	if P < 0 {
		e = an
		goto d
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[119]))))
	e = aU
	goto d
n:
	goto ad
N:
	P = -1
	goto n
O:
	N = O
	ao = s
	goto L
V:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aW
	m.StepsLeft = b - 1
	Fn8668(m, d, 4532, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn8421(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto i
	}
	goto b
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	a4 = Fn8421(m, l2, c+12, c+8, f+4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = 66
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(a6)
	a7 = 10267
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	R = Q + 3
af:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(e)
	T = R + 1
	goto j
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = a3
	goto af
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a9
	m.StepsLeft = b - 1
	Fn8668(m, d, 4532, l2)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	m.StepsLeft = b - 1
	bd = Fn8421(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto i
	}
	goto b
T:
	m.StepsLeft = b - 1
	bg = Fn8421(m, l2, c+12, c+8, f+6)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(as))) = 1361585179
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	S = as + 4
	goto U
R:
	m.StepsLeft = b - 1
	bn = Fn8421(m, l2, c+12, c+8, f+6)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = 1344807963
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	u = au + 4
	goto S
}
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, d, ag, ah, ai, aj, j, g, q, F, b, G, ak, al, am, an int32
	var ao, ap, aq, ar, H, as, k, r, s, t, u, I, at, au, f, J int32
	var v, K, l, L, w, N, x, av, aw, ax, O, P, Q, R, S, T int32
	var U, V, e, y, W, n, z, X, A, ay, az, B, aA, o, aB, C int32
	var Y, aC, aD, aE, h, aF, D, Z, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aa, i, aQ, aR, ab, ac, aS, E, aT, aU, ad, ae, p int32
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	m.StepsLeft = c - 1
	ai = Fn8421(m, l2, d+12, d+8, l1)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		goto d
	}
	j = l0
	g = l1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ax
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	j = F
	g = q
	goto g
a:
	if base.B2i32(65407 < uint32(b-128))|e == 0 {
		goto o
	}
	h = b - 65536
	if uint32(h) <= 1048575 {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	m.StepsLeft = c - 1
	Fn8668(m, b, 4552, l2)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = c - 1
	aO = Fn8421(m, l2, d+12, d+8, q)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 0 {
		j = F
		g = q
		goto g
	}
	goto d
f:
	e = 0
	goto a
s:
	if uint32(b) <= 58565 {
		goto t
	}
	Q = b + 6970
	R = 65535
	S = 96
	T = base.I32_div_u_s(Q&R, S)
	U = (Q - T*S) & R
	if 62 < uint32(U) {
		goto u
	}
	V = 64
v:
	e = T<<8 + (V + U) + 41216
	goto a
n:
	q = g - 1
	F = j + 4
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		goto w
	}
	if uint32(b) <= 1105 {
		goto x
	}
	if uint32(b+-8192) <= 1602 {
		goto y
	}
	if uint32(b-12288) <= 981 {
		goto z
	}
	if uint32(b-19968) <= 20991 {
		goto A
	}
	if uint32(b-63744) <= 302 {
		goto B
	}
	if uint32(b-65072) <= 31 {
		goto C
	}
	if uint32(b-65104) <= 31 {
		goto D
	}
	if uint32(b-65280) <= 254 {
		goto E
	}
	k = b - 57344
	if 2148 < uint32(k) {
		goto h
	}
	if uint32(b) < 59238 {
		goto s
	}
	r = 32
	s = 0
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(r) <= uint32(s) {
		goto h
	}
	t = int32(uint32(r+s) >> 1)
	u = t * 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))))
	if uint32(b) < uint32(I) {
		goto F
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))))
	if uint32(at) < uint32(b&65535) {
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))))
	f = au + (b - I)
b:
	if f != 0 {
		e = f
		goto a
	}
h:
	if 7981 < uint32(b-11905) {
		goto f
	}
	J = 0
	v = 79
	K = J
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = K
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= l {
		goto J
	}
	L = l + (v - 1)
	w = int32(uint32(L) >> 1)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L&-2)+uint32(_consts[123]))))
	if b < N {
		goto K
	}
	if uint32(b) <= uint32(N) {
		x = w
		goto j
	}
	l = w + 1
	goto I
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ak)
	p = G + 1
	goto e
x:
	if b != 505 {
		al = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[124]))))
		f = al
		goto b
	}
	e = 43199
	goto a
y:
	if b != 8364 {
		am = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[125]))))
		f = am
		goto b
	}
	e = 41699
	goto a
z:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[126]))))
	f = an
	goto b
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[127]))))
	f = ao
	goto b
B:
	if b == 63788 {
		goto L
	}
	if b != 63985 {
		goto M
	}
	e = 64928
	goto a
L:
	e = 64924
	goto a
N:
	if 29 < uint32(b-64012) {
		goto f
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[128]))))
	f = ap
	goto b
M:
	if b != 63893 {
		goto O
	}
	e = 64926
	goto a
P:
	e = 64927
	goto a
O:
	if b == 63975 {
		goto P
	}
	if b != 63865 {
		goto N
	}
	e = 64925
	goto a
C:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[129]))))
	f = aq
	goto b
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[129]))))
	f = ar
	goto b
E:
	H = b & 255
	if H == 4 {
		goto Q
	}
	if H == 94 {
		goto R
	}
	if uint32(b-65281) <= 92 {
		goto S
	}
	if 5 < uint32(b-65504) {
		goto f
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[130]))))
	f = as
	goto b
Q:
	e = 41447
	goto a
R:
	e = 41387
	goto a
S:
	e = b - 23392
	goto a
F:
	r = t
	goto i
G:
	s = t + 1
	goto i
T:
	if x < 0 {
		e = J
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[131]))))
	e = av
	goto a
j:
	goto T
J:
	x = -1
	goto j
K:
	v = w
	K = l
	goto H
t:
	O = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto U
	}
	P = 242
V:
	e = (O+P)<<8 | (k-O*94+161)&65535
	goto a
U:
	P = 170
	goto V
u:
	V = 65
	goto v
k:
	m.StepsLeft = c - 1
	aT = Fn8421(m, l2, d+12, d+8, g+3)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 16711935
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.I32_rotr(E, int32(24))&ae | base.I32_rotr(E&ae, int32(8))
	p = ad + 4
	goto e
l:
	if 16777216 <= uint32(i) {
		E = i
		goto k
	}
	m.StepsLeft = c - 1
	aQ = Fn8421(m, l2, d+12, d+8, g+1)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = 8
	aS = i<<(uint(ac)%32) | int32(uint32(i&65280)>>(uint(ac)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aS)
	p = ab + 2
	goto e
q:
	if 127 < uint32(e) {
		i = e
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e)
	p = aa + 1
	goto e
o:
	y = 206
	W = 0
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = W
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y <= n {
		goto Y
	}
	z = n + (y - 1)
	X = 1
	A = z >> (uint(X) % 32)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(z&2147483646<<(uint(X)%32))+uint32(_consts[132]))))
	if uint32(b) < uint32(ay) {
		goto Z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1|2)+uint32(_consts[132]))))
	if uint32(b&65535) <= uint32(az) {
		B = A
		goto m
	}
	n = A + 1
	goto X
aa:
	if B < 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[133]))))
	o = b - aA
	aB = base.I32_div_u_s(o, int32(12600))
	C = 10
	Y = base.I32_div_u_s(o, C)
	aC = base.I32_rem_u_s(Y, int32(126))
	aD = base.I32_div_u_s(o, int32(1260))
	aE = base.I32_rem_u_s(aD, C)
	i = aB<<24 + (aC<<8 + (o - Y*C) + 33024 | aE<<16) - 2127560656
	goto l
m:
	goto aa
Y:
	B = -1
	goto m
Z:
	y = A
	W = n
	goto W
p:
	aF = base.I32_div_u_s(h, int32(12600))
	D = 10
	Z = base.I32_div_u_s(h, D)
	aG = base.I32_rem_u_s(Z, int32(126))
	aH = base.I32_div_u_s(h, int32(1260))
	aI = base.I32_rem_u_s(aH&65535, D)
	E = aF<<24 - 1879048192 | (aG<<8 + (h - Z*D) + 33024 | aI<<16) | 3145776
	goto k
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, e, bu, aB, aC, aD, bv, aE, i, d, c, f, aF, am, W, J int32
	var j, aG, aH, bw, bx, aI, s, X, by, bz, an, aJ, K, k, aK, aL int32
	var bA, bB, aM, t, Y, aN, bC, aO, D, l, aP, aQ, bD, bE, aR, u int32
	var E, bF, aS, Z, aa, aT, ao, A, aU, bG, aV, bH, g, ap, aq, bI int32
	var L, n, aW, aX, bJ, bK, aY, v, ab, bL, bM, ac, aZ, a0, N, o int32
	var a1, a2, bN, bO, a3, w, ad, F, p, a4, a5, bP, bQ, a6, x, G int32
	var bR, bS, a7, a8, a9, ae, af, ba, ar, B, bb, bT, bc, bU, h, as int32
	var at, bV, O, q, bd, be, bW, bX, bf, y, ag, bY, bZ, au, bg, av int32
	var r, bh, bi, b0, b1, bj, z, ah, b2, bk, ai, aj, bl, aw, C, bm int32
	var b3, bn, b4, ak, P, ax, b5, H, Q, R, S, T, I, U, V, ay int32
	var bo, al, az, bp, aA, bq, br, bs int32
	bt = m.G0
	e = bt - 16
	m.G0 = e
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	aD = 1
	bv = int32(uint32(aC) >> (uint(aD) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bv)
	aE = l2 + l3<<2
	i = aB + bu
	d = l2
	c = aB
	f = aC & aD
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(i) <= uint32(c))|base.B2i32(uint32(aE) <= uint32(d)) != 0 {
		goto t
	}
	if f&1 == 0 {
		goto u
	}
	if 17 <= aE-d {
		goto v
	}
	aF = 1
w:
	am = aF & 255
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if c == i {
		goto x
	}
	T = d
	I = c
	U = W
	V = am
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = U<<1 + V
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - I
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = e + 16
	m.StepsLeft = b
	return (T - l2) >> 2
p:
	d = br + 4
	c = bs
	f = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(aA))) = -1
	br = aA
	bs = bq
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(al))) = -1
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bp)
	d = al + 4
	c = az
	f = bp
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = -1
	d = ay + 8
	c = bo
	f = 0
	goto a
s:
	d = d + 4
	c = P
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	T = H + 4
	I = Q
	U = R
	V = S
	goto k
x:
	if W == 0 {
		T = d
		I = c
		U = W
		V = am
		goto k
	}
	H = d
	Q = c
	R = W
	S = am
	goto j
u:
	P = c + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 43 {
		goto y
	}
	if 0 <= base.I32_extend8_s(ax) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	goto s
v:
	J = c + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aG = j - 65
	if uint32(aG&255) < 26 {
		s = aG
		goto b
	}
	if uint32((j-97)&255) <= 25 {
		goto A
	}
	if uint32((j-48)&255) <= 9 {
		goto B
	}
	switch j - 43 {
	case 0:
		s = 62
		goto b
	default:
	case 2:
		goto C
	case 4:
		goto D
	}
	aH = 253
	m.StepsLeft = b - 1
	bw = Fn8593(m, j)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		s = aH
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn8595(m, j)
	a = m.M
	b = m.StepsLeft
	if bx|base.B2i32(j == 0) != 0 {
		s = aH
		goto b
	}
	if 0 <= base.I32_extend8_s(j) {
		goto E
	}
	aI = -1
F:
	s = aI
b:
	X = s & 255
	if 252 <= uint32(X) {
		goto G
	}
	if J == i {
		al = d
		az = J
		goto l
	}
	K = c + 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = k - 65
	if uint32(aK&255) < 26 {
		t = aK
		goto c
	}
	if uint32((k-97)&255) <= 25 {
		goto H
	}
	if uint32((k-48)&255) <= 9 {
		goto I
	}
	switch k - 43 {
	case 0:
		t = 62
		goto c
	default:
	case 2:
		goto J
	case 4:
		goto K
	}
	aL = 253
	m.StepsLeft = b - 1
	bA = Fn8593(m, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		t = aL
		goto c
	}
	m.StepsLeft = b - 1
	bB = Fn8595(m, k)
	a = m.M
	b = m.StepsLeft
	if bB|base.B2i32(k == 0) != 0 {
		t = aL
		goto c
	}
	if 0 <= base.I32_extend8_s(k) {
		goto L
	}
	aM = -1
M:
	t = aM
c:
	Y = t & 255
	if uint32(Y) <= 251 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bC)
	if Y == 255 {
		goto O
	}
	if Y == 252 {
		goto P
	}
	aO = J
Q:
	d = d + 4
	c = aO
	f = 0
	goto a
t:
	aF = f
	goto w
A:
	s = j - 71
	goto b
B:
	s = j + 4
	goto b
C:
	s = 252
	goto b
D:
	s = 63
	goto b
E:
	aI = -2
	goto F
G:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if by != 0 {
		goto R
	}
	an = d
S:
	if X == 255 {
		aA = an
		bq = J
		goto q
	}
	if X == 252 {
		goto T
	}
	aJ = c
U:
	d = an
	c = aJ
	f = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bz)
	an = d + 4
	goto S
T:
	aJ = J
	goto U
V:
	D = c + 3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aP = l - 65
	if uint32(aP&255) < 26 {
		u = aP
		goto d
	}
	if uint32((l-97)&255) <= 25 {
		goto W
	}
	if uint32((l-48)&255) <= 9 {
		goto X
	}
	switch l - 43 {
	case 0:
		u = 62
		goto d
	default:
	case 2:
		goto Y
	case 4:
		goto Z
	}
	aQ = 253
	m.StepsLeft = b - 1
	bD = Fn8593(m, l)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		u = aQ
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn8595(m, l)
	a = m.M
	b = m.StepsLeft
	if bE|base.B2i32(l == 0) != 0 {
		u = aQ
		goto d
	}
	if 0 <= base.I32_extend8_s(l) {
		goto aa
	}
	aR = -1
ab:
	u = aR
d:
	E = u & 255
	if 252 <= uint32(E) {
		goto ac
	}
	Z = Y<<4 | X<<10 | int32(uint32(E)>>2)
	aa = e + 14
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ao = Z & 64512
	A = d
	aU = base.B2i32(aT == 0)
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto ae
	}
	if ao != 56320 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	g = A + 4
m:
	if D == i {
		goto ag
	}
	L = c + 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aW = n - 65
	if uint32(aW&255) < 26 {
		v = aW
		goto e
	}
	if uint32((n-97)&255) <= 25 {
		goto ah
	}
	if uint32((n-48)&255) <= 9 {
		goto ai
	}
	switch n - 43 {
	case 0:
		v = 62
		goto e
	default:
	case 2:
		goto aj
	case 4:
		goto ak
	}
	aX = 253
	m.StepsLeft = b - 1
	bJ = Fn8593(m, n)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		v = aX
		goto e
	}
	m.StepsLeft = b - 1
	bK = Fn8595(m, n)
	a = m.M
	b = m.StepsLeft
	if bK|base.B2i32(n == 0) != 0 {
		v = aX
		goto e
	}
	if 0 <= base.I32_extend8_s(n) {
		goto al
	}
	aY = -1
am:
	v = aY
e:
	ab = v & 255
	if 252 <= uint32(ab) {
		goto an
	}
	if L == i {
		goto ao
	}
	N = c + 5
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a1 = o - 65
	if uint32(a1&255) < 26 {
		w = a1
		goto f
	}
	if uint32((o-97)&255) <= 25 {
		goto ap
	}
	if uint32((o-48)&255) <= 9 {
		goto aq
	}
	switch o - 43 {
	case 0:
		w = 62
		goto f
	default:
	case 2:
		goto ar
	case 4:
		goto as
	}
	a2 = 253
	m.StepsLeft = b - 1
	bN = Fn8593(m, o)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		w = a2
		goto f
	}
	m.StepsLeft = b - 1
	bO = Fn8595(m, o)
	a = m.M
	b = m.StepsLeft
	if bO|base.B2i32(o == 0) != 0 {
		w = a2
		goto f
	}
	if 0 <= base.I32_extend8_s(o) {
		goto at
	}
	a3 = -1
au:
	w = a3
f:
	ad = w & 255
	if uint32(ad) <= 251 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bS)
	if ad == 255 {
		ay = g
		bo = N
		goto r
	}
	if ad == 252 {
		goto aw
	}
	a7 = L
ax:
	d = g + 4
	c = a7
	f = 0
	goto a
H:
	t = k - 71
	goto c
I:
	t = k + 4
	goto c
J:
	t = 252
	goto c
K:
	t = 63
	goto c
L:
	aM = -2
	goto M
N:
	if K != i {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(aN)
	d = d + 4
	c = K
	f = aN
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	d = d + 8
	c = K
	f = 0
	goto a
P:
	aO = K
	goto Q
W:
	u = l - 71
	goto d
X:
	u = l + 4
	goto d
Y:
	u = 252
	goto d
Z:
	u = 63
	goto d
aa:
	aR = -2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bF)
	if E == 255 {
		ay = d
		bo = D
		goto r
	}
	if E == 252 {
		goto ay
	}
	aS = K
az:
	d = d + 4
	c = aS
	f = 0
	goto a
ay:
	aS = D
	goto az
ae:
	if ao == 56320 {
		aV = 1023
		*(*int32)(unsafe.Add(a, uint32(d))) = Z&aV | aT&aV<<10 + 65536
		bH = 0
		*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bH)
		g = d + 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bG)
	A = A + 4
	aU = 1
	goto ad
aA:
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	g = A + 4
	goto m
af:
	if ao != 55296 {
		goto aA
	}
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(Z)
	g = A
	goto m
ag:
	ap = 0
	aq = 1
	if E&3 != 0 {
		H = g
		Q = D
		R = ap
		S = aq
		goto j
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bI != 0 {
		H = g
		Q = D
		R = ap
		S = aq
		goto j
	}
	T = g
	I = D
	U = ap
	V = aq
	goto k
ah:
	v = n - 71
	goto e
ai:
	v = n + 4
	goto e
aj:
	v = 252
	goto e
ak:
	v = 63
	goto e
al:
	aY = -2
	goto am
an:
	if E&3 == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bM)
	ac = g + 4
aD:
	if ab == 255 {
		goto aE
	}
	if ab == 252 {
		goto aF
	}
	aZ = D
aG:
	d = ac
	c = aZ
	f = 0
	goto a
aB:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bL == 0 {
		ac = g
		goto aD
	}
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	d = ac + 4
	c = L
	f = 0
	goto a
aF:
	aZ = L
	goto aG
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(a0)
	d = g + 4
	c = L
	f = a0
	goto a
aH:
	a9 = 14
	ae = (ab<<8 | E<<(uint(a9)%32) | ad<<2 | int32(uint32(G)>>4)) & 65535
	af = e + a9
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ar = ae & 64512
	B = g
	bb = base.B2i32(ba == 0)
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto aJ
	}
	if ar != 56320 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	h = B + 4
n:
	if F == i {
		goto aL
	}
	O = c + 7
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bd = q - 65
	if uint32(bd&255) < 26 {
		y = bd
		goto g
	}
	if uint32((q-97)&255) <= 25 {
		goto aM
	}
	if uint32((q-48)&255) <= 9 {
		goto aN
	}
	switch q - 43 {
	case 0:
		y = 62
		goto g
	default:
	case 2:
		goto aO
	case 4:
		goto aP
	}
	be = 253
	m.StepsLeft = b - 1
	bW = Fn8593(m, q)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		y = be
		goto g
	}
	m.StepsLeft = b - 1
	bX = Fn8595(m, q)
	a = m.M
	b = m.StepsLeft
	if bX|base.B2i32(q == 0) != 0 {
		y = be
		goto g
	}
	if 0 <= base.I32_extend8_s(q) {
		goto aQ
	}
	bf = -1
aR:
	y = bf
g:
	ag = y & 255
	if 252 <= uint32(ag) {
		goto aS
	}
	if O == i {
		al = h
		az = O
		goto l
	}
	av = c + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bh = r - 65
	if uint32(bh&255) < 26 {
		z = bh
		goto h
	}
	if uint32((r-97)&255) <= 25 {
		goto aT
	}
	if uint32((r-48)&255) <= 9 {
		goto aU
	}
	switch r - 43 {
	case 0:
		z = 62
		goto h
	default:
	case 2:
		goto aV
	case 4:
		goto aW
	}
	bi = 253
	m.StepsLeft = b - 1
	b0 = Fn8593(m, r)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		z = bi
		goto h
	}
	m.StepsLeft = b - 1
	b1 = Fn8595(m, r)
	a = m.M
	b = m.StepsLeft
	if b1|base.B2i32(r == 0) != 0 {
		z = bi
		goto h
	}
	if 0 <= base.I32_extend8_s(r) {
		goto aX
	}
	bj = -1
aY:
	z = bj
h:
	ah = z & 255
	if 252 <= uint32(ah) {
		goto aZ
	}
	ai = (ag<<6 | G<<12 | ah) & 65535
	aj = e + 14
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aw = ai & 64512
	C = h
	bm = base.B2i32(bl == 0)
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 0 {
		goto a1
	}
	if aw != 56320 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	ak = C + 4
o:
	d = ak
	c = av
	f = 1
	goto a
a3:
	if G == 252 {
		goto a4
	}
	a8 = N
a5:
	d = g + 4
	c = a8
	f = 0
	goto a
ap:
	w = o - 71
	goto f
aq:
	w = o + 4
	goto f
ar:
	w = 252
	goto f
as:
	w = 63
	goto f
at:
	a3 = -2
	goto au
av:
	if N == i {
		al = g
		az = N
		goto l
	}
	F = c + 6
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	a4 = p - 65
	if uint32(a4&255) < 26 {
		x = a4
		goto i
	}
	if uint32((p-97)&255) <= 25 {
		goto a6
	}
	if uint32((p-48)&255) <= 9 {
		goto a7
	}
	switch p - 43 {
	case 0:
		x = 62
		goto i
	default:
	case 2:
		goto a8
	case 4:
		goto a9
	}
	a5 = 253
	m.StepsLeft = b - 1
	bP = Fn8593(m, p)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		x = a5
		goto i
	}
	m.StepsLeft = b - 1
	bQ = Fn8595(m, p)
	a = m.M
	b = m.StepsLeft
	if bQ|base.B2i32(p == 0) != 0 {
		x = a5
		goto i
	}
	if 0 <= base.I32_extend8_s(p) {
		goto ba
	}
	a6 = -1
bb:
	x = a6
i:
	G = x & 255
	if uint32(G) < 252 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bR)
	if G != 255 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	d = g + 8
	c = F
	f = 0
	goto a
a6:
	x = p - 71
	goto i
a7:
	x = p + 4
	goto i
a8:
	x = 252
	goto i
a9:
	x = 63
	goto i
ba:
	a6 = -2
	goto bb
aw:
	a7 = N
	goto ax
a4:
	a8 = F
	goto a5
aJ:
	if ar == 56320 {
		bc = 1023
		*(*int32)(unsafe.Add(a, uint32(g))) = ae&bc | ba&bc<<10 + 65536
		bU = 0
		*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bU)
		h = g + 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bT)
	B = B + 4
	bb = 1
	goto aI
bc:
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	h = B + 4
	goto n
aK:
	if ar != 55296 {
		goto bc
	}
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ae)
	h = B
	goto n
aL:
	as = 0
	at = 1
	if G&15 != 0 {
		goto bd
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bV != 0 {
		H = h
		Q = F
		R = as
		S = at
		goto j
	}
	T = h
	I = F
	U = as
	V = at
	goto k
bd:
	H = h
	Q = F
	R = as
	S = at
	goto j
aM:
	y = q - 71
	goto g
aN:
	y = q + 4
	goto g
aO:
	y = 252
	goto g
aP:
	y = 63
	goto g
aQ:
	bf = -2
	goto aR
aS:
	if G&15 == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bZ)
	au = h + 4
bg:
	if ag == 255 {
		aA = au
		bq = O
		goto q
	}
	if ag == 252 {
		goto bh
	}
	bg = F
bi:
	d = au
	c = bg
	f = 0
	goto a
be:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bY == 0 {
		au = h
		goto bg
	}
	goto bf
bh:
	bg = O
	goto bi
aT:
	z = r - 71
	goto h
aU:
	z = r + 4
	goto h
aV:
	z = 252
	goto h
aW:
	z = 63
	goto h
aX:
	bj = -2
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(b2)
	if ah == 255 {
		goto bj
	}
	if ah == 252 {
		goto bk
	}
	bk = O
bl:
	d = h + 4
	c = bk
	f = 0
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1
	d = h + 8
	c = av
	f = 0
	goto a
bk:
	bk = av
	goto bl
a1:
	if aw == 56320 {
		bn = 1023
		*(*int32)(unsafe.Add(a, uint32(h))) = ai&bn | bl&bn<<10 + 65536
		b4 = 0
		*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(b4)
		ak = h + 4
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(b3)
	C = C + 4
	bm = 1
	goto a0
bm:
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	ak = C + 4
	goto o
a2:
	if aw != 55296 {
		goto bm
	}
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(ai)
	ak = C
	goto o
y:
	if uint32(i) <= uint32(P) {
		c = P
		f = 0
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b5 != 45 {
		c = P
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 43
	br = d
	bs = c + 2
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	goto s
}
func Fn8748(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, c, G, a3, a4, H, a5, a6, ai, aj, a7, d, I, a8, a9 int32
	var ak, ba, bb, J, bc, bd, al, be, bf, K, bg, bh, am, an, bi, n int32
	var L, ao, ap, aq, bj, bk, e, o, f, bl, bm, ar, bn, N, as, r int32
	var bo, at, au, av, bp, bq, br, bs, aw, ax, s, bt, bu, bv, bw, ay int32
	var bx, by, O, bz, j, t, P, az, aA, p, aB, Q, u, aC, aD, bA int32
	var v, bB, R, S, w, T, x, U, V, W, aE, bC, bD, X, aF, bE int32
	var bF, bG, Y, aG, bH, aH, aI, bI, aJ, aK, aL, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, aM, Z, g, aa, y, bS, bT, bU, aN, z, ab, A int32
	var ac, ad, ae, af, aO, bV, bW, ag, aP, bX, bY, h, bZ, b0, aQ, b1 int32
	var b2, aR, i, b3, b4, b5, b6, aS, ah, q, aT, aU, aV, aW, B, k int32
	var b7, aX, aY, aZ, a0, a1, C, D, E, F, b8 int32
	var b9 int64
	l = 0
	a2 = m.G0
	c = a2 - 560
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-6) <= 4294967292 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto v
	}
	ai = 1
	m.StepsLeft = b - 1
	aj = Fn689(m, H, ai)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if aj == 0 {
		a0 = ai
		a1 = H
		goto f
	}
	d = aj
w:
	I = l0 - -64
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 == 4 {
		goto x
	}
	ak = 2
	m.StepsLeft = b - 1
	ba = Fn696(m, I, c+4, ak)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		aY = ak
		aZ = I
		goto g
	}
y:
	J = l0 + 80
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bc == 4 {
		goto z
	}
	al = 3
	m.StepsLeft = b - 1
	be = Fn696(m, J, c, al)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		aY = al
		aZ = J
		goto g
	}
A:
	if G == 3 {
		e = a4
		o = l
		goto c
	}
	K = l0 + 96
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bg == 6 {
		goto B
	}
	am = 4
	m.StepsLeft = b - 1
	an = Fn689(m, K, am)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if an == 0 {
		a0 = am
		a1 = K
		goto f
	}
	n = an
C:
	if G != 5 {
		e = n
		o = l
		goto c
	}
	L = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao != 6 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	e = n
	o = bk
c:
	m.StepsLeft = b - 1
	f = Fn8721(m, o, 5)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bm == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn8724(m, d, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < 0 {
		goto F
	}
	r = N
G:
	if base.B2i32(0 <= r)&base.B2i32(uint32(r) <= uint32(ar)) != 0 {
		at = r
		goto h
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8560551, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = c + 560
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, F, C, 0, E, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn671(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		C = l
		D = l
		E = 0
		F = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	C = a0
	D = a1
	E = 4
	F = 9
	goto d
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	d = a6
	goto w
g:
	C = aY
	D = aZ
	E = 0
	F = 9
	goto d
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	goto y
z:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	goto A
B:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	n = bh
	goto C
D:
	if ao == 1 {
		e = n
		o = l
		goto c
	}
	ap = 5
	m.StepsLeft = b - 1
	aq = Fn689(m, L, ap)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aq != 0 {
		e = n
		o = aq
		goto c
	}
	C = ap
	D = L
	E = 5
	F = 9
	goto d
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au < 0 {
		goto H
	}
	j = at
	t = au
I:
	P = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	p = j
	aB = az
	Q = t
	u = aA
	aC = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto K
	}
	if u&1 == 0 {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bN = Fn8743(m, P, bM, j, -1, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	B = bN
i:
	if B == 0 {
		goto b
	}
	k = B
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b7&64 != 0 {
		goto M
	}
	aX = 262
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto b
E:
	at = 0
	goto h
F:
	as = ar + N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	r = as
	goto G
j:
	k = d
	goto e
k:
	Z = aM
	g = j
	aa = Y
	y = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto O
	}
	if uint32(g) < uint32(y) {
		goto P
	}
	aV = g - y
	aW = aa
Q:
	Z = 0
	g = aV
	aa = aW
	goto l
R:
	aM = 1
	goto k
S:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8560551, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
H:
	av = 0
	m.StepsLeft = b - 1
	Fn10345(m, av, 8192, 8586714, av)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn8746(m, d, f)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bq + bs
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < ax {
		goto T
	}
	O = aw
U:
	if O < 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bz
	t = O
	goto I
T:
	m.StepsLeft = b - 1
	s = Fn8737(m, d, 0, ax, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn8746(m, s, f)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw - bu
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay&64 != 0 {
		goto m
	}
	if ay&128 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	O = by
	goto U
V:
	m.StepsLeft = b - 1
	Fn10608(m, s)
	a = m.M
	b = m.StepsLeft
	goto m
K:
	aD = c + 48
	bA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	v = m.T0[bA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, aD, 128, c+36)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if uint32(p) < uint32(v) {
		goto W
	}
	aJ = Q
	aK = u
	aL = p - v
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = aL
	aB = bJ
	Q = aJ
	u = aK
	aC = 0
	goto J
W:
	R = p
	S = p<<2 + aD
	w = Q
	T = u
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == v {
		aJ = w
		aK = T
		aL = 0
		goto X
	}
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(x) < 4352 {
		goto n
	}
	U = 126
	V = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(V) {
		goto n
	}
	W = int32(uint32(U+V) >> 1)
	aE = W << 3
	bC = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[134])))
	if uint32(x) < uint32(bC) {
		U = W
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[135])))
	if uint32(x) <= uint32(bD) {
		goto Z
	}
	V = W + 1
	goto o
p:
	if uint32(w) < uint32(X) {
		goto aa
	}
	R = R + 1
	S = S + 4
	w = w - X
	T = T | base.B2i32(x == -1)
	goto Y
n:
	X = 1
	goto p
Z:
	X = 2
	goto p
aa:
	m.StepsLeft = b - 1
	aF = Fn8746(m, e, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if uint32(t) <= uint32(aF) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[136]))
	Y = t - aF
	m.StepsLeft = b - 1
	aG = Fn4978(m, Y+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(b9, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	aH = aG + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH + Y
	if aC != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bI
	aM = aI
	goto k
ab:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bF&64 != 0 {
		k = e
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
	k = e
	goto e
ac:
	m.StepsLeft = b - 1
	bP = Fn8737(m, d, j, -1, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = bP
	goto i
L:
	if j != 0 {
		goto ac
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bK&64 != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	goto j
O:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+48, 128, c+36)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Z = 1
	y = bT
	goto l
P:
	aN = y - g
	z = 0
	ab = c + 48 + g<<2
	A = aa
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != aN {
		goto ae
	}
	aP = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32, int32, int32, int32))(m, g<<2+(c+48), aN, c+8, aP)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aV = aP
	aW = A
	goto Q
af:
	h = c + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, int32, int32, int32))(m, c+48+g<<2, z, h, 1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aQ != 0 {
		goto ag
	}
ah:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aU - q - 16
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aT)
	k = q
	goto e
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < 4352 {
		goto q
	}
	ad = 126
	ae = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(ae) {
		goto q
	}
	af = int32(uint32(ad+ae) >> 1)
	aO = af << 3
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[134])))
	if uint32(ac) < uint32(bV) {
		ad = af
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[135])))
	if uint32(ac) <= uint32(bW) {
		goto ai
	}
	ae = af + 1
	goto r
s:
	if uint32(A) < uint32(ag) {
		goto af
	}
	z = z + 1
	ab = ab + 4
	A = A - ag
	goto ad
q:
	ag = 1
	goto s
ai:
	ag = 2
	goto s
ag:
	m.StepsLeft = b - 1
	b1 = Fn8421(m, h, h, c+12, aQ)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + ah
	goto ah
aj:
	aR = 0
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b3 - i - 16
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(aR)
	if f != 11556944 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b5 == 4 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b6 | 512
t:
	B = i
	goto i
ak:
	base.MemoryCopy(m, aS, e+16, ah)
	goto al
M:
	aX = 6
	goto N
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, d, g, ah, i, n, j, ai, t, aj, u, ak, al, am, an, ao int32
	var D, f, E, ap, F, G, aq, H, ar, as, I, at, J, K, au, L int32
	var av, aw, c, ax, ay, az, aA, aB, o, N, aC, aD, aE, aF, aG, O int32
	var P, p, aH, Q, aI, R, aJ, S, aK, aL, aM, aN, aO, aP, k, T int32
	var aQ, U, aR, aS, aT, aU, aV, v, aW, aX, aY, w, aZ, a0, a1, a2 int32
	var a3, V, a4, x, a5, a6, a7, a8, a9, ba, bb, bc, W, bd, be, l int32
	var bf, X, bg, Y, bh, Z, bi, aa, ab, bj, bk, bl, q, r, bm, bn int32
	var bo, bp, bq, ac, br, bs, bt, h, bu, bv, bw, bx, y, z, A, by int32
	var bz, bA, bB, bC, bD, bE, bF, B, C, ad, bG, bH, bI, bJ, ae, af int32
	var bK, bL, s, bM, bN, bO, bP, bQ, e int32
	_, _, _, _, _, _, _, _ = am, aA, aC, aF, aO, a2, bd, bP
	ag = m.G0
	d = ag - 96
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if g == 114 {
		goto n
	}
	i = 1
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
	j = l1 + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	t = Fn9375(m, j, ai, n, n, l6)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = t
	u = -1
	if t == 0 {
		e = u
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if i&ak == 0 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+236)))
	if al&128 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	am = Fn4445(m, l6, 4096, 8523445, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = u
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return e
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = base.B2i32(ah == 43)
	goto o
a:
	m.StepsLeft = b
	return 0
g:
	if l3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	bP = Fn4445(m, l6, 4096, 8390213, d+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = u
	goto b
c:
	e = -1
	goto b
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	D = base.B2i32(g == 114) | ao
	f = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if l5 != 0 {
		goto p
	}
	if D&1 == 0 {
		goto q
	}
r:
	J = l6
s:
	m.StepsLeft = b - 1
	K = Fn9379(m, f, l2, l3, J, l7)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K != 0 {
		c = K
		goto i
	}
	if g == 114 {
		goto c
	}
	L = 0
	av = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if av != 1 {
		e = L
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if aw&128 == 0 {
		goto c
	}
	e = L
	goto b
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	N = 0
	if i|base.B2i32(o&2 == N) == N {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if i&base.B2i32(aE != 0) != 0 {
		goto u
	}
	if o&4 != 0 {
		goto v
	}
	P = o
w:
	if P&8 != 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aL == 2 {
		goto y
	}
	if i != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bk = Fn9382(m, c, l6, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		e = -1
		goto b
	}
d:
	q = 0
	m.StepsLeft = b - 1
	r = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	m.StepsLeft = b - 1
	bn = Fn9365(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	bq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bq == 0 {
		h = c
		goto k
	}
	m.StepsLeft = b - 1
	ac = Fn9363(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ac != 0 {
		h = ac
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l2
	m.StepsLeft = b - 1
	aA = Fn4445(m, l6, 4096, 8559018, d+80)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
i:
	if i == 0 {
		goto j
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+237)))
	if ax&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ay = Fn9380(m, d+92)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto h
	}
	goto A
p:
	if D&1 == 0 {
		goto B
	}
C:
	F = l6
D:
	m.StepsLeft = b - 1
	G = Fn9378(m, f, l2, l3, l5, F, l7)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if G != 0 {
		c = G
		goto i
	}
	if g == 114 {
		goto c
	}
	H = 0
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if ar != 1 {
		e = H
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if as&128 != 0 {
		e = H
		goto b
	}
	goto c
B:
	E = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if ap&128 == E {
		F = E
		goto D
	}
	goto C
q:
	I = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if at&128 == I {
		J = I
		goto s
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l2
	m.StepsLeft = b - 1
	aC = Fn4445(m, l6, 4096, 8501927, d - -64)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	m.StepsLeft = b - 1
	aF = Fn4445(m, l6, 4096, 8502024, d+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
v:
	if g == 114 {
		e = -1
		goto b
	}
	O = o & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(O)
	P = O
	goto w
x:
	m.StepsLeft = b - 1
	p = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	Q = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+237)))
	if aI&1 != 0 {
		e = Q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+176))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(R)+176)) = aJ + S
	aK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aK + S
	e = Q
	goto b
y:
	if g == 119 {
		goto E
	}
	if g != 97 {
		goto d
	}
	m.StepsLeft = b - 1
	aO = Fn9370(m, c, 2, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	aM = Fn9381(m, f, c, l6)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto d
	}
	e = -1
	goto b
z:
	k = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if k != 0 {
		goto F
	}
G:
	if g == 119 {
		goto H
	}
	v = -1
	m.StepsLeft = b - 1
	aW = Fn9382(m, c, l6, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		e = v
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aY == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if w == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	a2 = Fn9370(m, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn9363(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if V != 0 {
		goto J
	}
	x = c
K:
	m.StepsLeft = b - 1
	a5 = Fn9365(m, x, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	a8 = Fn3146(m, a5, w, a7, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if l == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if X&64 != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = bg - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	if X&128 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	bi = Z << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bi)
	aa = Z
O:
	ab = 2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bj = aa | ab
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(bj)
	goto d
F:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if T&64 != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	U = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto f
	}
	if T&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	aT = aS << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aT)
	goto G
P:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
H:
	m.StepsLeft = b - 1
	aU = Fn9381(m, f, c, l6)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		goto d
	}
	e = -1
	goto b
I:
	m.StepsLeft = b - 1
	a0 = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = a0
	e = v
	goto b
J:
	x = V
	goto K
L:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = 16
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc + W
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bb + W
	m.StepsLeft = b - 1
	bd = Fn4445(m, l6, 4096, 8435892, d+48)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = v
	goto b
M:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	aa = bf
	goto O
N:
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	goto e
k:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+107)))
	if bu&1 != 0 {
		goto Q
	}
	ad = h + 56
R:
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bG
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+237)))
	if bI&1 != 0 {
		e = q
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bJ + ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(af)+176))
	*(*int32)(unsafe.Add(a, uint32(af)+176)) = bK + ae
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if s == 0 {
		e = q
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if bM != s {
		goto S
	}
l:
	m.StepsLeft = b - 1
	Fn9543(m, f, s)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	e = q
	goto b
Q:
	bv = *(*int32)(unsafe.Add(a, _consts[138]))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+232))
	y = *(*int32)(unsafe.Add(a, uint32(bv+bx*12)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+100))
	A = y + z<<3
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by != 0 {
		B = y
		C = z
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bz != 0 {
		B = y
		C = z
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[138]))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+232))
	bE = *(*int32)(unsafe.Add(a, uint32(bB+bD*12)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+100))
	B = bE
	C = bF
m:
	ad = B + C<<3 + 4
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if s != bN {
		e = q
		goto b
	}
	goto l
	goto l
}
func Fn9477(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a5, c, a6, a7, a8, ae, a9, ba, h, r, bb, af, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, br, I, bs int32
	var bt, bu, bv, bw, bx, ag, ah, by, bz, J, K, bA, ai, L, aj, u int32
	var v, bB, ak, bC, bD, al, N, am, O, P, an, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ao, k, ap, bN, bO, Q, R, bP, aq, S, ar, w int32
	var x, bQ, as, bR, bS, at, T, au, U, V, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, av, b2, y, z, j, aw, b3, b4, b5, d, e, b6, ax int32
	var ay, az, b7, aA, aB, b8, b9, aC, ca, aD, cb, A, B, C, cc, aE int32
	var aF, s, W, cd, ce, cf, cg, ch, aG, aH, D, aI, aJ, aK, ci, aL int32
	var aM, cj, n, f, g, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, aN, l, aO, cC, cD, X, Y, cE, aP int32
	var Z, aQ, E, F, cF, aR, cG, cH, aS, aa, aT, ab, ac, cI, o, cJ int32
	var G, cK, cL, t, cM, cN, aU, cO, cP, cQ, cR, cS, cT, p, aV, cU int32
	var aW, cV, q, aX, cW, aY, cX, aZ, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, a1, a2, c8, c9, da, db, dc, dd, ad, a3, de, df, dg int32
	var dh, di, a4, dj, dk, dl, dm, dn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bj, bq, bw, by, bK, bN, b0, cc, cq, cz, cC, c0, c4, dh, dk
	H = 0
	a5 = m.G0
	c = a5 - 304
	m.G0 = c
	base.MemoryFill(m, c+168, H, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c + 164
	m.StepsLeft = b - 1
	a7 = Fn709(m, a6, 8631519, c+144)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ae - ba
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto A
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if be != 1 {
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+236)))
	if bf&128 != 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	bj = Fn527(m, bi, 0, 8395076, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
d:
	m.G0 = c + 304
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	bb = *(*int32)(unsafe.Add(a, _consts[140]))
	af = 0
	m.StepsLeft = b - 1
	bc = Fn527(m, bb, af, 8424986, af)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	bm = Fn9373(m, i+16, bl)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	bt = Fn9373(m, I+16, bs)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto C
	}
	ag = r + 36
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ah == 0 {
		goto D
	}
	J = ah
E:
	K = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(K+(bA|J)<<2)))
	if ai == -1 {
		goto l
	}
	L = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aj == i {
		O = L
		goto m
	}
	u = L
	v = aj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(bB != J) != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ak != bC {
		goto n
	}
	m.StepsLeft = b - 1
	bD = Fn10583(m, v+16, i+16, ak)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		O = u
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if al == -1 {
		goto l
	}
	N = al + K
	am = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if am != i {
		u = N
		v = am
		goto F
	}
	O = N
m:
	P = O
G:
	if P != 0 {
		goto H
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bG
	bJ = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	bK = Fn527(m, bJ, 0, 8623222, c+48)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
B:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	bo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bp = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	bq = Fn527(m, bp, 0, 8623292, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
C:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	bw = Fn527(m, bv, 0, 8623369, c+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
J:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bM + 36
	k = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap == 0 {
		goto K
	}
	Q = ap
L:
	R = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R+(bP|Q)<<2)))
	if aq == -1 {
		goto o
	}
	S = aq + R
	ar = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ar == k {
		U = S
		goto p
	}
	w = S
	x = ar
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bQ != Q) != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as != bR {
		goto q
	}
	m.StepsLeft = b - 1
	bS = Fn10583(m, x+16, k+16, as)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		U = w
		goto p
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if at == -1 {
		goto o
	}
	T = at + R
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if au != k {
		w = T
		x = au
		goto M
	}
	U = T
p:
	V = U
N:
	if V == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+106)))
	if bU&4 != 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bW
	bZ = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	b0 = Fn527(m, bZ, 0, 8622871, c+128)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = b - 1
	by = Fn4485(m, i)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = bz
	goto E
l:
	P = 0
	goto G
H:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(an)+106)))
	if bE&4 == 0 {
		goto J
	}
	goto I
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+164))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = av + 16
	y = c + 152
	z = c + 156
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	switch aw - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e) <= 91 {
		goto Q
	}
	if uint32(e) <= 236 {
		goto R
	}
	if uint32(e) <= 240 {
		goto S
	}
	if uint32(e) < 244 {
		goto T
	}
	aA = 7
	aB = 8470250
	if e != 244 {
		f = aA
		g = aB
		goto b
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= b8 {
		f = aA
		g = aB
		goto b
	}
s:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= ci {
		goto c
	}
	aL = 2
U:
	aM = aL + d
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aM)+1)))
	if -64 <= cj {
		goto c
	}
	n = aM + 1
f:
	d = n + 1
	goto e
K:
	m.StepsLeft = b - 1
	bN = Fn4485(m, k)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = bO
	goto L
o:
	V = 0
	goto N
V:
	if 2 <= uint32(f) {
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+237)))
	if ct&1 == 0 {
		o = an
		goto t
	}
	m.StepsLeft = b - 1
	cu = Fn9380(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = cB + 36
	l = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO == 0 {
		goto Y
	}
	X = aO
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y+(cE|X)<<2)))
	if aP == -1 {
		goto u
	}
	Z = aP + Y
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aQ == l {
		ab = Z
		goto v
	}
	E = Z
	F = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cF != X) != 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aR != cG {
		goto w
	}
	m.StepsLeft = b - 1
	cH = Fn10583(m, F+16, l+16, aR)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		ab = E
		goto v
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aS == -1 {
		goto u
	}
	aa = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aT != l {
		E = aa
		F = aT
		goto aa
	}
	ab = aa
v:
	ac = ab
ab:
	if ac == 0 {
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = cI
t:
	base.MemoryCopy(m, c+168, o, int32(112))
	m.StepsLeft = b - 1
	Fn9553(m, c+192)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cK&64 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = G
	t = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if t != 0 {
		goto af
	}
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aU != 0 {
		goto ah
	}
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if cQ == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	cS = Fn9388(m, o, c+168, c+284)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if cS != -1 {
		a0 = p
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV&64 != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = cU - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto i
	}
	if aV&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if q == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aX&64 != 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = cW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto g
	}
	if aX&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aZ != 0 {
		goto am
	}
an:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	c0 = Fn3120(m, cZ, 3)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	c4 = Fn527(m, c3, 0, 8461360, c+96)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4930(m, c6)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+280))) = g
	goto V
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b4 != 46 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b5 != 46 {
		goto h
	}
	f = 3
	g = 8566752
	goto b
O:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b3 != 46 {
		goto h
	}
	f = 4
	g = 8566724
	goto b
ao:
	f = 7
	g = 8470250
	goto b
c:
	goto ao
j:
	aL = 1
	goto U
ap:
	aG = 4
	aH = 8566724
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if D == 0 {
		f = aG
		g = aH
		goto b
	}
	if uint32(D) < 46 {
		d = s
		goto e
	}
	if D != 46 {
		goto aq
	}
	aI = 3
	aJ = 8566752
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aK == 47 {
		f = aI
		g = aJ
		goto b
	}
	if aK != 0 {
		d = s
		goto e
	}
	f = aI
	g = aJ
	goto b
T:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ch {
		goto c
	}
	goto s
ar:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((cg+112)&255) {
		goto c
	}
	goto s
as:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= cf {
		goto c
	}
	goto j
y:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ce {
		goto c
	}
	goto j
at:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= cd {
		goto c
	}
	n = d + 1
	goto f
au:
	s = d + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(W) < 46 {
		d = s
		goto e
	}
	if W == 46 {
		goto ap
	}
	if 48 <= uint32(W) {
		d = s
		goto e
	}
	f = 2
	g = 8519996
	goto b
av:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b9 == 47 {
		goto aw
	}
	A = j
	B = aw
ax:
	C = 1
	cc = base.B2i32(d+C+(A^-1) == B)
	if d+C+(A^-1) == B {
		goto ay
	}
	aE = 7
az:
	if d+C+(A^-1) == B {
		goto aA
	}
	aF = 8470250
aB:
	f = aE
	g = aF
	goto b
Q:
	if uint32(e) <= 41 {
		goto aC
	}
	if uint32(e) <= 47 {
		goto aD
	}
	if e != 63 {
		n = d
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b6 == 47 {
		goto aE
	}
	ay = j
aF:
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 1 + (ay ^ -1)
	az = 0
	f = az
	g = az
	goto b
aC:
	if uint32(e) <= 12 {
		goto aG
	}
	if uint32(e) < 26 {
		goto c
	}
	n = d
	goto f
aG:
	if e == 0 {
		goto av
	}
	goto c
aD:
	if e == 47 {
		goto au
	}
	if e != 42 {
		n = d
		goto f
	}
	f = 6
	g = 8475931
	goto b
aE:
	ax = j + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	ay = ax
	goto aF
R:
	if uint32(e) <= 193 {
		goto aH
	}
	if uint32(e) < 224 {
		goto at
	}
	if e != 224 {
		goto y
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b7&224 != 160 {
		goto c
	}
	goto j
aH:
	if e == 92 {
		goto aI
	}
	if base.I32_extend8_s(e) < 0 {
		goto c
	}
	n = d
	goto f
aI:
	f = 5
	g = 8519985
	goto b
S:
	switch e - 237 {
	case 0:
		goto as
	default:
		goto y
	case 3:
		goto ar
	}
aw:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = j + aC
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = ca - aC
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	A = cb
	B = aD
	goto ax
ay:
	aE = C
	goto az
aA:
	aF = 0
	goto aB
aq:
	if 48 <= uint32(D) {
		d = s
		goto e
	}
	f = aG
	g = aH
	goto b
W:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cl
	cp = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	cq = Fn527(m, cp, 0, 8622954, c - -64)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
X:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	cz = Fn527(m, cy, 0, 8539552, c+112)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
Y:
	m.StepsLeft = b - 1
	cC = Fn4485(m, l)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = cD
	goto Z
u:
	ac = 0
	goto ab
ac:
	o = 0
	goto t
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cL + 1
	goto ae
af:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cM&64 == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = t
	goto ag
aJ:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cN + 1
	goto aK
ah:
	m.StepsLeft = b - 1
	cO = Fn4987(m, aU)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cO
	goto ai
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	m.StepsLeft = b - 1
	a2 = Fn4536(m, a1+36, a0, c+288)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if a2 != 0 {
		goto aL
	}
aM:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+236)))
	df = de | 2
	*(*uint16)(unsafe.Add(a, uint32(a3)+236)) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	dh = Fn9547(m, dg, c+284)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if a4 != 0 {
		goto aN
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	a0 = cR
	goto x
ak:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
al:
	m.StepsLeft = b - 1
	Fn10608(m, q)
	a = m.M
	b = m.StepsLeft
	goto g
am:
	m.StepsLeft = b - 1
	Fn4930(m, aZ)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto an
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+40)))
	if c9&128 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dc = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ad = dc
aP:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad
	base.MemoryCopy(m, ad, c+168, int32(112))
	goto aM
aO:
	m.StepsLeft = b - 1
	da = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ad = da
	goto aP
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a4
	dj = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	dk = Fn527(m, dj, 0, 8461360, c+80)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4930(m, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn9516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, c, X, y, j, Y, Z, aa, p, z, ab, ac, ad, A, ae int32
	var af, ag, ah, d, ai, q, aj, ak, al, am, an, B, C, r, s, t int32
	var u, ao, ap, D, E, v, aq, ar, F, as, G, f, at, H, I, au int32
	var av, aw, ax, ay, az, aA, J, n, aB, aC, aD, aE, aF, aG, aH, aI int32
	var K, L, N, aJ, aK, aL, aM, w, aN, O, aO, aP, aQ, aR, aS, aT int32
	var P, aU, aV, aW, aX, aY, aZ, a0, Q, a1, k, h, a2, x, a3, R int32
	var a4, S, T, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, e int32
	var o, bg, bh, V, bi, bj, bk, bl, bm, bn, bo, bp, bq, g int32
	var l, br, bs, bt, bu, bv int64
	_, _ = bg, bk
	i = 0
	W = m.G0
	c = W - 272
	m.G0 = c
	m.StepsLeft = b - 1
	X = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	y = 2
	m.StepsLeft = b - 1
	j = Fn9564(m, l1, X, i, y, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 0
	m.StepsLeft = b - 1
	z = Fn9375(m, j+16, aa, p, p, p)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if af != 1 {
		goto d
	}
	if z != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 37, 8593716, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = i
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 16, 8595098, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = i
	goto b
d:
	m.StepsLeft = b - 1
	d = Fn9521(m, l0, l4, l1, 8400948, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		g = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != 0 {
		goto l
	}
e:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 61, 8713001, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = i
	goto b
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+236)))
	if ag&128 != 0 {
		goto d
	}
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if an == 4 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 44, 8712822, c+160)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = i
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
	m.StepsLeft = b - 1
	f = Fn9375(m, F+16, as, G, G, c+172)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = H + 17
	if f == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = 1
	m.StepsLeft = b - 1
	n = Fn9378(m, f, I, aA-J, 2, c+172, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if n != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = K + 17
	N = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if N != 0 {
		goto r
	}
	w = 0
	aN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	O = 1
	m.StepsLeft = b - 1
	aO = Fn9378(m, f, L, aN-O, w, c+172, O)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if P != 0 {
		goto t
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = l
	base.MemoryFill(m, c+176, int32(0), int32(36))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	k = a1 - 1
	m.StepsLeft = b - 1
	h = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = h + 16
	if k != 0 {
		goto u
	}
v:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+x))) = uint8(a3)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	S = f + 36
	m.StepsLeft = b - 1
	T = Fn4536(m, S, h, c+256)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if T != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 26, 8591666, c - -64)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 0
	goto b
m:
	B = q + 16
	C = 8476768
	if B == C {
		goto x
	}
	r = B
	s = C
	t = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto z
	}
	u = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[65]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[65]))))
	if D == E {
		r = r + u
		s = s + u
		t = t - u
		goto y
	}
	v = D - E
f:
	if v == 0 {
		goto o
	}
	goto n
x:
	v = 0
	goto f
z:
	v = 0
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 26, 8458689, c+48)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4930(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = i
	goto b
g:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = 0
	goto b
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+106)))
	if aC&32 != 0 {
		goto A
	}
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aG + 17
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 18, 8430171, c+144)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
A:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	Fn4930(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto B
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = L
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 26, 8460959, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4930(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aQ + 17
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 18, 8430426, c+112)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = w
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU + 17
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 26, 8460959, c+96)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4930(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = w
	goto b
u:
	base.MemoryCopy(m, x, Q+17, k)
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	br = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(e))) = bs
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2194728288767
	bt = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h
	base.MemoryCopy(m, e+52, c+176, int32(36))
	*(*int64)(unsafe.Add(a, uint32(e)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(a7)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = f
	*(*uint8)(unsafe.Add(a, uint32(e)+105)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = o
	*(*uint16)(unsafe.Add(a, uint32(e)+106)) = uint16(a6)
	m.StepsLeft = b - 1
	bg = Fn9547(m, f, c+172)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn9387(m, f, x, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = 1
	goto b
D:
	m.StepsLeft = b - 1
	be = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be
	goto h
w:
	U = 128
	a6 = a0<<2&U | R&64 | 11
	a7 = R << 25 >> 31 & 53
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if a8&U == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a9 = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
	goto h
C:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	m.StepsLeft = b - 1
	Fn3059(m, l0, l4, l3, 26, 8461078, c+80)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn4559(m, S, h)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4930(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = o
	goto b
}
func Fn9666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bf, f, Q, bg, bh, bi, R, am, bj, A, bk, bl, an, ao, bm int32
	var ap, bn, h, u, S, aq, ar, as, bo, T, U, V, W, bp, at, au int32
	var bq, av, X, br, bs, aw, ax, bt, ay, az, aA, aB, bu, bv, i, bw int32
	var bx, by, bz, bA, n, aC, B, aD, d, g, C, bB, aE, D, Y, E int32
	var bC, aF, F, Z, G, bD, aa, H, ab, I, bE, aG, aH, j, k, v int32
	var bF, J, ac, bG, aI, aJ, aK, aL, ad, aM, ae, o, p, K, aN, bH int32
	var aO, aP, q, bI, r, w, bJ, aQ, bK, aR, bL, c, af, ag, ah, bM int32
	var bN, bO, bP, bQ, aS, bR, aT, bS, aU, bT, aV, bU, ai, aW, aX, aY int32
	var aZ, a0, bV, a1, bW, bX, s, e, t, x, aj, y, ak, L, bY, bZ int32
	var a2, b0, b1, b2, a3, b3, a4, al, b4, b5, a5, l, a6, a7, b6, b7 int32
	var b8, b9, ca, cb, cc, N, a8, cd, a9, ba, ce, cf, cg, ch, ci, bb int32
	var O, cj, ck, bc, bd, cl, P, cm, cn, be, co, cp, cq int32
	var cr int64
	_, _ = bP, b8
	z = 0
	bf = m.G0
	f = bf - 32
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto q
	}
	at = 1
	if Q != at {
		goto r
	}
	X = l0 + 48
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if br == 6 {
		goto s
	}
	aw = 1
	m.StepsLeft = b - 1
	ax = Fn689(m, X, aw)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ax != 0 {
		n = ax
		goto d
	}
	ay = X
	az = 9
	aA = aw
	aB = 4
t:
	m.StepsLeft = b - 1
	Fn672(m, az, aA, 0, aB, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8425285, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
g:
	co = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	Fn682(m, co, 1, 8553784, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = y - 32
	m.StepsLeft = b - 1
	L = Fn4725(m, aj, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if base.B2i32(t == 0)|base.B2i32(e != 8) != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[143]))
	if x != bZ {
		goto e
	}
	cr = *(*int64)(unsafe.Add(a, uint32(L)))
	if cr != 7308057374787985247 {
		goto e
	}
	m.StepsLeft = b - 1
	a2 = Fn182(m, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if a2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4647(m, ak)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	N = a2
	a8 = 776
u:
	*(*int32)(unsafe.Add(a, uint32(y-24))) = a8
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a9 = y - 16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 0 {
		goto v
	}
w:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = O
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if cj&64 != 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ck + 1
	bc = 262
y:
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = P
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if cm&64 != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cn + 1
	be = 262
A:
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = N
	*(*int32)(unsafe.Add(a, uint32(y-12))) = x
	goto b
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int32)(unsafe.Add(a, _consts[144]))
	if a0 != 0 {
		goto C
	}
	a1 = bV
D:
	m.StepsLeft = b - 1
	bW = Fn718(m, l1, a1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	s = l1
	e = af
	t = ai
	x = ah
	aj = ag
	goto j
k:
	s = l0 + 16
	e = aW
	t = aX
	x = aY
	aj = aZ
	goto j
l:
	m.StepsLeft = b - 1
	ah = Fn3210(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ah == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU&64 != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto h
	}
	if aU&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
h:
	ai = 0
	if l2 == ai {
		goto B
	}
	aW = af
	aX = ai
	aY = ah
	aZ = ag
	goto k
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aC) < 2 {
		goto g
	}
	B = n + 16
	aD = B + aC
	d = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD-2) < uint32(d) {
		goto g
	}
	g = aD - 1 - d
	C = 0
	if base.B2i32(d&3 == C)|base.B2i32(g == C) == C {
		goto H
	}
	j = d
	k = g
	v = base.B2i32(g != C)
f:
	if v == 0 {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(58 == bF)|base.B2i32(uint32(k) < 4) == 0 {
		goto I
	}
	aM = j
	ae = k
J:
	if ae == 0 {
		goto m
	}
	o = aM
	p = ae
c:
	K = o
	aN = p
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 58 == bH {
		goto L
	}
	aO = 1
	aP = aN - aO
	if aP != 0 {
		K = K + aO
		aN = aP
		goto K
	}
m:
	q = 0
M:
	if q == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bI != 58 {
		d = q + 1
		goto G
	}
	r = q - B
	m.StepsLeft = b - 1
	w = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aQ = w + 16
	if r != 0 {
		goto N
	}
O:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aQ))) = uint8(bK)
	aR = 2
	bL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = w
	af = bL - r - aR
	ag = q + aR
	goto l
n:
	if u != 0 {
		goto i
	}
	n = h
	goto d
o:
	if u != 0 {
		goto P
	}
	if i == 0 {
		n = h
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if by&64 == 0 {
		goto Q
	}
R:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = h
	af = bA
	ag = i + 16
	goto l
S:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	i = bv
	goto o
q:
	if Q == 1 {
		goto T
	}
	R = Q
U:
	if uint32(R-3) <= 4294967293 {
		goto V
	}
	A = l0 + 48
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bk - 6 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	an = 1
	m.StepsLeft = b - 1
	ao = Fn689(m, A, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ao == 0 {
		goto Y
	}
	ap = ao
Z:
	h = ap
	u = 0
aa:
	if R == 1 {
		goto n
	}
	S = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto S
	}
	if aq == 1 {
		goto n
	}
	ar = 2
	m.StepsLeft = b - 1
	as = Fn689(m, S, ar)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if as != 0 {
		i = as
		goto o
	}
	T = 9
	U = S
	V = ar
	W = 5
p:
	m.StepsLeft = b - 1
	Fn672(m, T, V, 0, W, U)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8602070, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[53]))
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = bi
	goto U
a:
	m.StepsLeft = b
	return
V:
	am = 1
	m.StepsLeft = b - 1
	Fn671(m, am, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = am
	U = z
	V = z
	W = 0
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	h = z
	u = bn
	goto aa
Y:
	T = 9
	U = A
	V = an
	W = 34
	goto p
W:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = bl
	goto Z
r:
	au = 1
	m.StepsLeft = b - 1
	Fn671(m, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = 0
	ay = av
	az = at
	aA = z
	aB = av
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	n = bs
	goto d
P:
	if i == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aW = bw
	aX = u
	aY = bx
	aZ = i + 16
	goto k
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
	goto R
H:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 58 {
		goto ab
	}
	aE = 1
	D = g - aE
	Y = 0
	E = d + aE
	if base.B2i32(E&3 == Y)|base.B2i32(D == Y) != 0 {
		j = E
		k = D
		v = base.B2i32(D != Y)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bC == 58 {
		o = E
		p = D
		goto c
	}
	aF = 2
	F = g - aF
	Z = 0
	G = d + aF
	if base.B2i32(G&3 == Z)|base.B2i32(F == Z) != 0 {
		j = G
		k = F
		v = base.B2i32(F != Z)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 58 {
		o = G
		p = F
		goto c
	}
	aa = 3
	H = g - aa
	ab = 0
	I = d + aa
	if base.B2i32(I&aa == ab)|base.B2i32(H == ab) != 0 {
		j = I
		k = H
		v = base.B2i32(H != ab)
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bE == 58 {
		o = I
		p = H
		goto c
	}
	aG = 4
	aH = g - aG
	j = d + aG
	k = aH
	v = base.B2i32(aH != 0)
	goto f
ab:
	o = d
	p = g
	goto c
I:
	J = j
	ac = k
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = bG ^ 976894522
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		o = J
		p = ac
		goto c
	}
	aK = 4
	aL = J + aK
	ad = ac - aK
	if 3 < uint32(ad) {
		J = aL
		ac = ad
		goto ac
	}
	aM = aL
	ae = ad
	goto J
L:
	q = K
	goto M
N:
	base.MemoryCopy(m, aQ, B, r)
	goto O
E:
	bN = *(*int32)(unsafe.Add(a, _consts[53]))
	if bN == 0 {
		goto ad
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&64 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto b
	}
	if aS&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bO = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	bP = Fn527(m, bO, 0, 8406213, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
C:
	a1 = a0
	goto D
e:
	m.StepsLeft = b - 1
	a3 = Fn4501(m, x+44, L, e)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto ag
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn4647(m, ak)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = cb
	a8 = 0
	goto u
ag:
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a4 = e & -8
	al = a4 + 24
	if 32769 <= uint32(al) {
		goto ah
	}
	a5 = f - (a4+39)&-16
	m.G0 = a5
	l = a5
ai:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	a6 = l + 16
	if e != 0 {
		goto aj
	}
ak:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+e))) = uint8(a7)
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	b7 = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	b8 = Fn527(m, b7, a7, 8406120, f+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if uint32(al) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	b4 = Fn4978(m, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	l = b4
	goto ai
aj:
	base.MemoryCopy(m, a6, aj, e)
	goto ak
v:
	m.StepsLeft = b - 1
	Fn9629(m, ba)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4647(m, cf+32)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4647(m, ch+48)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto w
x:
	bc = 6
	goto y
z:
	be = 6
	goto A
}
func Fn10482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, bU, az, h, aA, n, aB, I, c, e, o, p, J, K, L, N int32
	var aC, z, O, bV, P, aD, aE, bW, bX, aF, bY, aG, aH, q, g, d int32
	var aI, aJ, aK, bZ, aL, b0, aM, b1, A, Q, aN, aO, aP, R, S, aQ int32
	var aR, T, r, U, s, V, aS, b2, b3, W, aT, aU, aV, X, Y, b4 int32
	var b5, b6, aW, b7, b8, aX, aY, aZ, Z, aa, a0, a1, ab, t, ac, u int32
	var ad, a2, b9, ca, ae, a3, a4, a5, af, ag, cb, cc, cd, a6, ce, a7 int32
	var cf, a8, a9, ba, cg, bb, ch, bc, ci, bd, cj, be, bf, bg, ck, bh int32
	var cl, bi, bj, bk, cm, bl, cn, bm, bn, co, i, j, k, l, cp, bo int32
	var B, ah, bp, cq, bq, br, ai, bs, bt, bu, aj, bv, bw, ak, C, al int32
	var v, bx, cr, w, am, cs, by, D, an, bz, ct, bA, ao, bB, bC, bD int32
	var ap, E, bE, bF, bG, aq, bH, F, bI, bJ, bK, ar, bL, as, bM, bN int32
	var at, x, au, y, av, bO, cu, cv, aw, bP, bQ, bR, ax, ay, cw, cx int32
	var cy, bS, cz, G, cA, bT, f int32
	_ = bV
	H = 0
	bU = m.G0
	az = 16
	h = bU - az
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = H
	aA = l2 + az
	n = l2 + 8
	aB = l2 + 24
	I = l2 + 20
	c = l0
	e = l1
	o = H
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p != 0 {
		goto n
	}
	if o == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(I))) = G
	if o&2 != 0 {
		goto o
	}
	if 68 < G {
		goto g
	}
	bT = G + 100
p:
	*(*int32)(unsafe.Add(b, uint32(I))) = bT
g:
	f = c
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return f
n:
	if p != 37 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	bV = base.B2i32(O == 43)
	if O == 43 {
		goto r
	}
	P = e + 1
s:
	if O == 43 {
		goto t
	}
	aD = 1
u:
	aE = int32(*(*int8)(unsafe.Add(b, uint32(e+aD))))
	if uint32(aE-48) <= 9 {
		goto v
	}
	aG = P
	aH = aE
	q = -1
w:
	g = aG + 1
	d = 0
	switch aH&255 - 37 {
	case 0:
		goto x
	default:
		f = d
		goto b
	case 28, 60:
		bF = 131072
		bG = aB
		aq = 7
		goto h
	case 29, 61, 67:
		goto y
	case 30:
		goto z
	case 31:
		goto A
	case 35:
		goto B
	case 36:
		goto C
	case 40:
		goto D
	case 45:
		goto E
	case 46:
		i = l2
		j = 61
		k = d
		l = d
		goto c
	case 47:
		goto F
	case 48, 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	case 62:
		goto J
	case 63, 64:
		goto K
	case 69:
		goto L
	case 72:
		goto M
	case 73, 79:
		goto N
	case 75:
		goto O
	case 77:
		goto P
	case 82:
		goto Q
	case 83:
		goto R
	case 84:
		goto S
	}
q:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(p != 32)&base.B2i32(uint32(base.I32_extend8_s(p)-14) < 4294967291) == 0 {
		goto T
	}
	if p != J&255 {
		goto U
	}
	z = c + 1
e:
	c = z
	e = e + 1
	goto a
T:
	if J&255 == 0 {
		z = c
		goto e
	}
	K = c
	L = J
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(L&255 != 32)&base.B2i32(uint32(base.I32_extend8_s(L)-14) < 4294967291) != 0 {
		z = K
		goto e
	}
	N = K + 1
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aC != 0 {
		K = N
		L = aC
		goto V
	}
	z = N
	goto e
U:
	f = 0
	goto b
r:
	P = e + 2
	goto s
t:
	aD = 2
	goto u
v:
	m.StepsLeft = a - 1
	bW = Fn10579(m, P, h, 10)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX == 0 {
		aF = *(*int32)(unsafe.Add(b, uint32(h)))
		bY = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
		aG = aF
		aH = bY
		q = bW
		goto w
	}
d:
	m.StepsLeft = a
	return 0
h:
	bH = 1
	F = aq << (uint(bH) % 32)
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F <= 0 {
		f = d
		goto b
	}
	bI = *(*int32)(unsafe.Add(b, _consts[51]))
	if bI != 0 {
		goto X
	}
	bJ = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = bJ
	bK = bJ
Y:
	m.StepsLeft = a - 1
	ar = Fn10500(m, F+(bF-bH), bK)
	b = m.M
	a = m.StepsLeft
	bL = F - 1
	m.StepsLeft = a - 1
	as = Fn10596(m, ar)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto Z
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bM != 0 {
		goto aa
	}
	bR = ar
ab:
	ax = bR
	ay = 0
i:
	m.StepsLeft = a - 1
	cw = Fn10497(m, ay)
	b = m.M
	a = m.StepsLeft
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	cy = Fn10497(m, cx)
	b = m.M
	a = m.StepsLeft
	bS = cw - cy
ac:
	if bS != 0 {
		F = bL
		goto W
	}
	cz = base.I32_rem_u_s(bL, aq)
	*(*int32)(unsafe.Add(b, uint32(bG))) = cz
	c = c + as
	e = g
	goto a
y:
	bF = 131086
	bG = aA
	aq = 12
	goto h
f:
	bx = 1
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cr - 43 {
	case 0:
		goto ad
	default:
		w = c
		am = bx
	case 2:
		goto ae
	}
j:
	cs = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	if 9 < uint32(cs-48) {
		f = d
		goto b
	}
	by = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = by
	if C <= by {
		goto af
	}
	D = w
	an = 0
	bz = C
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	bA = ct - 48
	if 9 < uint32(bA) {
		ap = D
		E = an
		goto k
	}
	ao = bA + an*10
	*(*int32)(unsafe.Add(b, uint32(v))) = ao
	bB = 1
	bC = D + bB
	bD = bz - bB
	if bD != 0 {
		D = bC
		an = ao
		bz = bD
		goto ag
	}
	ap = bC
	E = ao
k:
	if am != 0 {
		goto ah
	}
	bE = 0 - E
ai:
	*(*int32)(unsafe.Add(b, uint32(v))) = bE + ak
	c = ap
	e = g
	o = al
	goto a
z:
	bv = 0
	if q < bv {
		goto aj
	}
	bw = q
ak:
	ak = bv
	C = bw
	al = o | 2
	v = h + 8
	goto f
c:
	cp = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 9 < uint32(cp-48) {
		f = d
		goto b
	}
	bo = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = bo
	B = c
	ah = bo
	bp = 1
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	bq = cq - 48
	if uint32(bq) <= 9 {
		goto am
	}
	bu = B
	aj = ah
an:
	if uint32(j) <= uint32(aj-k) {
		goto ao
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = aj + l
	c = bu
	e = g
	goto a
K:
	i = l2 + 12
	j = 31
	k = 1
	l = d
	goto c
x:
	co = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if co == 37 {
		c = c + 1
		e = g
		goto a
	}
	f = d
	goto b
I:
	bm = 0
	if q < bm {
		goto ap
	}
	bn = q
aq:
	ak = -1900
	C = bn
	al = bm
	v = I
	goto f
S:
	ak = 0
	C = 2
	al = o | 1
	v = h + 4
	goto f
H:
	bi = *(*int32)(unsafe.Add(b, _consts[51]))
	if bi != 0 {
		goto ar
	}
	bj = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = bj
	bk = bj
as:
	m.StepsLeft = a - 1
	cm = Fn10500(m, 131114, bk)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bl = Fn10482(m, c, cm, l2)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto d
	}
	if bl != 0 {
		c = bl
		e = g
		goto a
	}
	f = d
	goto b
R:
	be = *(*int32)(unsafe.Add(b, _consts[51]))
	if be != 0 {
		goto at
	}
	bf = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = bf
	bg = bf
au:
	m.StepsLeft = a - 1
	ck = Fn10500(m, 131113, bg)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bh = Fn10482(m, c, ck, l2)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
	if bh != 0 {
		c = bh
		e = g
		goto a
	}
	f = d
	goto b
Q:
	i = aB
	j = 7
	k = d
	l = d
	goto c
G:
	i = h + 12
	j = 54
	k = d
	l = d
	goto c
F:
	m.StepsLeft = a - 1
	bd = Fn10482(m, c, 8627753, l2)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	if bd != 0 {
		c = bd
		e = g
		goto a
	}
	f = d
	goto b
E:
	m.StepsLeft = a - 1
	bc = Fn10482(m, c, 8634940, l2)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	if bc != 0 {
		c = bc
		e = g
		goto a
	}
	f = d
	goto b
P:
	a8 = *(*int32)(unsafe.Add(b, _consts[51]))
	if a8 != 0 {
		goto av
	}
	a9 = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = a9
	ba = a9
aw:
	m.StepsLeft = a - 1
	cg = Fn10500(m, 131115, ba)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn10482(m, c, cg, l2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	if bb != 0 {
		c = bb
		e = g
		goto a
	}
	f = d
	goto b
O:
	aN = *(*int32)(unsafe.Add(b, _consts[51]))
	if aN != 0 {
		goto ax
	}
	aO = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = aO
	aP = aO
ay:
	m.StepsLeft = a - 1
	R = Fn10500(m, 131110, aP)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn10596(m, R)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto az
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aQ != 0 {
		goto aA
	}
	aV = R
aB:
	X = aV
	Y = 0
l:
	m.StepsLeft = a - 1
	b4 = Fn10497(m, Y)
	b = m.M
	a = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	m.StepsLeft = a - 1
	b6 = Fn10497(m, b5)
	b = m.M
	a = m.StepsLeft
	aW = b4 - b6
aC:
	if aW == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(b, _consts[51]))
	if aX != 0 {
		goto aE
	}
	aY = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = aY
	aZ = aY
aF:
	m.StepsLeft = a - 1
	Z = Fn10500(m, 131111, aZ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn10596(m, Z)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		goto aG
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a0 != 0 {
		goto aH
	}
	a5 = Z
aI:
	af = a5
	ag = 0
m:
	m.StepsLeft = a - 1
	cb = Fn10497(m, ag)
	b = m.M
	a = m.StepsLeft
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cd = Fn10497(m, cc)
	b = m.M
	a = m.StepsLeft
	a6 = cb - cd
aJ:
	if a6 != 0 {
		f = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(b, uint32(n)))
	a7 = 12
	cf = base.I32_rem_s(ce, a7)
	*(*int32)(unsafe.Add(b, uint32(n))) = cf + a7
	c = c + aa
	e = g
	goto a
N:
	A = c
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if base.B2i32(Q == 0)|base.B2i32(Q != 32)&base.B2i32(uint32(base.I32_extend8_s(Q)-14) < 4294967291) != 0 {
		c = A
		e = g
		goto a
	}
	A = A + 1
	goto aK
D:
	i = l2 + 4
	j = 60
	k = d
	l = d
	goto c
M:
	i = aA
	j = 12
	k = 1
	l = -1
	goto c
L:
	i = l2 + 28
	j = 366
	k = 1
	l = -1
	goto c
C:
	i = n
	j = 12
	k = 1
	l = d
	goto c
B:
	i = n
	j = 24
	k = d
	l = d
	goto c
A:
	m.StepsLeft = a - 1
	aM = Fn10482(m, c, 8398547, l2)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	if aM != 0 {
		c = aM
		e = g
		goto a
	}
	f = d
	goto b
J:
	aI = *(*int32)(unsafe.Add(b, _consts[51]))
	if aI != 0 {
		goto aL
	}
	aJ = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = aJ
	aK = aJ
aM:
	m.StepsLeft = a - 1
	bZ = Fn10500(m, 131112, aK)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aL = Fn10482(m, c, bZ, l2)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	if aL != 0 {
		c = aL
		e = g
		goto a
	}
	f = d
	goto b
aL:
	aK = aI
	goto aM
ax:
	aP = aN
	goto ay
az:
	aW = 0
	goto aC
aA:
	aR = 1
	T = c + aR
	r = R
	U = S - aR
	s = aQ
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aS = 0
	if base.B2i32(V == aS)|base.B2i32(U == aS) != 0 {
		X = r
		Y = s
		goto l
	}
	if s != V {
		goto aO
	}
aP:
	W = 1
	aT = r + W
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aU != 0 {
		T = T + W
		r = aT
		U = U - W
		s = aU
		goto aN
	}
	aV = aT
	goto aB
aO:
	m.StepsLeft = a - 1
	b2 = Fn10497(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b3 = Fn10497(m, V)
	b = m.M
	a = m.StepsLeft
	if b2 != b3 {
		X = r
		Y = s
		goto l
	}
	goto aP
aD:
	b7 = *(*int32)(unsafe.Add(b, uint32(n)))
	b8 = base.I32_rem_s(b7, int32(12))
	*(*int32)(unsafe.Add(b, uint32(n))) = b8
	c = c + S
	e = g
	goto a
aE:
	aZ = aX
	goto aF
aG:
	a6 = 0
	goto aJ
aH:
	a1 = 1
	ab = c + a1
	t = Z
	ac = aa - a1
	u = a0
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	a2 = 0
	if base.B2i32(ad == a2)|base.B2i32(ac == a2) != 0 {
		af = t
		ag = u
		goto m
	}
	if u != ad {
		goto aR
	}
aS:
	ae = 1
	a3 = t + ae
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if a4 != 0 {
		ab = ab + ae
		t = a3
		ac = ac - ae
		u = a4
		goto aQ
	}
	a5 = a3
	goto aI
aR:
	m.StepsLeft = a - 1
	b9 = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ca = Fn10497(m, ad)
	b = m.M
	a = m.StepsLeft
	if b9 != ca {
		af = t
		ag = u
		goto m
	}
	goto aS
av:
	ba = a8
	goto aw
at:
	bg = be
	goto au
ar:
	bk = bi
	goto as
ap:
	bn = 4
	goto aq
am:
	br = 10
	ai = bq + ah*br
	*(*int32)(unsafe.Add(b, uint32(i))) = ai
	bs = B + 1
	bt = bp * br
	if uint32(bt) <= uint32(j+k) {
		B = bs
		ah = ai
		bp = bt
		goto al
	}
	bu = bs
	aj = ai
	goto an
ao:
	f = 0
	goto b
aj:
	bw = 2
	goto ak
ae:
	w = c + 1
	am = 0
	goto j
ad:
	w = c + 1
	am = bx
	goto j
af:
	ap = w
	E = 0
	goto k
ah:
	bE = E
	goto ai
X:
	bK = bI
	goto Y
Z:
	bS = 0
	goto ac
aa:
	bN = 1
	at = c + bN
	x = ar
	au = as - bN
	y = bM
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bO = 0
	if base.B2i32(av == bO)|base.B2i32(au == bO) != 0 {
		ax = x
		ay = y
		goto i
	}
	if y != av {
		goto aU
	}
aV:
	aw = 1
	bP = x + aw
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bQ != 0 {
		at = at + aw
		x = bP
		au = au - aw
		y = bQ
		goto aT
	}
	bR = bP
	goto ab
aU:
	m.StepsLeft = a - 1
	cu = Fn10497(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cv = Fn10497(m, av)
	b = m.M
	a = m.StepsLeft
	if cu != cv {
		ax = x
		ay = y
		goto i
	}
	goto aV
o:
	cA = *(*int32)(unsafe.Add(b, uint32(h)+8))
	bT = G + cA*100 - 1900
	goto p
}
func Fn10534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[51]))
	if f != 0 {
		goto f
	}
	g = 29503808
	*(*int32)(unsafe.Add(b, _consts[51])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, _consts[42])) = 25
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 != 57216 {
		goto l
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a4, n, G, a5, a6, a7, a8, o, H, I, a9, ba, bb, bc, p int32
	var h, ak, J, bd, be, bf, bg, t, K, bh, bi, bj, bk, L, al, bl int32
	var am, bm, N, an, ao, O, bn, bo, bp, P, ap, aq, Q, R, S, ar int32
	var as, T, bq, br, bs, bt, at, U, V, W, X, bu, bv, bw, bx, u int32
	var Y, c, i, au, av, aw, ax, ay, Z, by, bz, bA, bB, v, az, aA int32
	var w, bC, aB, aa, bD, bE, bF, bG, x, aC, aD, aE, ab, bH, bI, bJ int32
	var bK, y, ac, z, bL, aF, aG, ad, bM, bN, bO, bP, q, aH, d, e int32
	var bQ, ae, bR, bS, bT, bU, aI, bV, aJ, r, bW int32
	var af, A, bX, ag, aK, bY, ah, ai, aL, aM, s, aN, aO, B, aP, aQ int64
	var aR, C, aS, D, aj, aT, aU, j, aV, k, aW, aX, E, aY, aZ, a0 int64
	var a1, a2, bZ, f, l, b0, a3, g int64
	F = 0
	af = 0
	a4 = m.G0
	n = a4 - 16
	m.G0 = n
	if base.B2i32(l1 == 1)|base.B2i32(36 < uint32(l1)) == F {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 28
	g = 0
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return g
d:
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if 0 <= b0 {
		goto j
	}
k:
	if uint64(l) < uint64(l3) {
		goto g
	}
	if base.I32_wrap_i64(l3)&1|r == 0 {
		goto l
	}
	if uint64(l) <= uint64(l3) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 68
	g = l3
	goto c
a:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
	if uint32(d) <= uint32(bQ) {
		r = h
		l = f
		goto d
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ae != bR {
		goto n
	}
	m.StepsLeft = b - 1
	bT = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	aI = bT
o:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[145]))))
	if uint32(bV) < uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 68
	if l3&1 == 0 {
		goto p
	}
	aJ = 0
q:
	r = aJ
	l = l3
	goto d
f:
	if c&(c-1) != 0 {
		goto r
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))))
	if uint32(c) <= uint32(av) {
		d = c
		e = i
		f = af
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c*23)>>5)&7)+uint32(_consts[146]))))
	ax = av
	ay = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Z != by {
		goto t
	}
	m.StepsLeft = b - 1
	bA = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	v = bA
u:
	az = ay << (uint(aw) % 32)
	aA = int32(int64(ax) | int64(az))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))))
	bC = base.B2i32(uint32(c) <= uint32(w))
	if base.B2i32(bC == 0)&base.B2i32(uint32(az) < 134217728) != 0 {
		ax = w
		ay = aA
		goto s
	}
	B = base.I64_extend_i32_u(aA)
	if uint32(c) <= uint32(w) {
		d = c
		e = v
		f = B
		goto a
	}
	aP = base.I64_extend_i32_u(aw)
	aQ = int64(base.Ui64(int64(-1)) >> (uint(aP) % 64))
	if uint64(aQ) < uint64(B) {
		d = c
		e = v
		f = B
		goto a
	}
	aB = w
	aR = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa != bD {
		goto w
	}
	m.StepsLeft = b - 1
	bF = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	x = bF
x:
	C = aR<<(uint(aP)%64) | base.I64_extend_i32_u(aB)&255
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[145]))))
	if uint32(c) <= uint32(aC) {
		d = c
		e = x
		f = C
		goto a
	}
	if uint64(C) <= uint64(aQ) {
		aB = aC
		aR = C
		goto v
	}
	d = c
	e = x
	f = C
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G != a5 {
		goto y
	}
	m.StepsLeft = b - 1
	a7 = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	o = a7
z:
	if uint32(o-9) < 5 {
		goto e
	}
	switch o - 32 {
	case 0:
		goto e
	default:
		p = o
		h = F
	case 11, 13:
		goto A
	}
h:
	ak = 0
	if base.B2i32(l1 != ak)&base.B2i32(l1 != 16)|base.B2i32(p != 48) == ak {
		goto B
	}
	if l1 != 0 {
		goto C
	}
	O = 10
D:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[145]))))
	if uint32(bn) < uint32(O) {
		Q = O
		R = p
		goto i
	}
	aK = 0
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aK <= bY {
		goto E
	}
F:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ah
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bp - P)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(ap-P) <= ah) != 0 {
		goto G
	}
	aq = P + base.I32_wrap_i64(ah)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aq
	*(*int32)(unsafe.Add(a, _consts[42])) = 28
	g = aK
	goto c
A:
	if o == 45 {
		goto I
	}
	H = 0
J:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if I != a9 {
		goto K
	}
	m.StepsLeft = b - 1
	bb = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	p = bb
	h = H
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = a6
	goto z
b:
	m.StepsLeft = b
	return 0
I:
	H = -1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = ba
	h = H
	goto h
i:
	if Q != 10 {
		c = Q
		i = R
		goto f
	}
	S = R - 48
	if uint32(S) <= 9 {
		goto L
	}
	W = S
	ai = af
M:
	if 9 < uint32(W) {
		r = h
		l = ai
		goto d
	}
	aL = ai * 10
	aM = base.I64_extend_i32_u(W)
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if X != bu {
		goto O
	}
	m.StepsLeft = b - 1
	bw = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	u = bw
P:
	Y = u - 48
	s = aL + aM
	if base.B2i32(uint32(Y) <= 9)&base.B2i32(uint64(s) < 1844674407370955162) == 0 {
		goto Q
	}
	aN = s * 10
	aO = base.I64_extend_i32_u(Y)
	if uint64(aN) <= uint64(aO^-1) {
		aL = aN
		aM = aO
		goto N
	}
	d = 10
	e = u
	f = s
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if J != bd {
		goto R
	}
	m.StepsLeft = b - 1
	bf = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	t = bf
S:
	if t&-33 == 88 {
		goto T
	}
	if l1 != 0 {
		Q = l1
		R = t
		goto i
	}
	c = 8
	i = t
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	t = be
	goto S
T:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if K != bh {
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	L = bj
V:
	al = 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[145]))))
	if uint32(bl) < uint32(al) {
		c = al
		i = L
		goto f
	}
	A = 0
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if A <= bX {
		goto W
	}
	if l2 != 0 {
		g = A
		goto c
	}
X:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bm - N)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(an-N) <= ag) != 0 {
		goto Y
	}
	ao = N + base.I32_wrap_i64(ag)
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	g = A
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = bi
	goto V
W:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am - 1
	if l2 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am - 2
	g = A
	goto c
Y:
	ao = an
	goto Z
C:
	O = l1
	goto D
E:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo - 1
	goto F
G:
	aq = ap
	goto H
L:
	ar = S
	as = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if T != bq {
		goto ab
	}
	m.StepsLeft = b - 1
	bs = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	at = bs
ac:
	U = as*10 + ar
	V = at - 48
	if base.B2i32(uint32(U) < 429496729)&base.B2i32(uint32(V) <= 9) != 0 {
		ar = V
		as = U
		goto aa
	}
	W = V
	ai = base.I64_extend_i32_u(U)
	goto M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	at = br
	goto ac
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	u = bv
	goto P
Q:
	if 9 < uint32(Y) {
		r = h
		l = s
		goto d
	}
	d = 10
	e = u
	f = s
	goto a
ad:
	aD = 0
	aE = au
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ab != bH {
		goto af
	}
	m.StepsLeft = b - 1
	bJ = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	y = bJ
ag:
	ac = aE + c*aD
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[145]))))
	bL = base.B2i32(uint32(c) <= uint32(z))
	if base.B2i32(bL == 0)&base.B2i32(uint32(ac) < 119304647) != 0 {
		aD = ac
		aE = z
		goto ae
	}
	aS = base.I64_extend_i32_u(ac)
	if uint32(c) <= uint32(z) {
		d = c
		e = y
		f = aS
		goto a
	}
	D = base.I64_extend_i32_u(c)
	aF = y
	aG = z
	aj = aS
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aj * D
	aU = base.I64_extend_i32_u(aG) & 255
	if uint64(aU^-1) < uint64(aT) {
		d = c
		e = aF
		f = aj
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ad != bM {
		goto ai
	}
	m.StepsLeft = b - 1
	bO = Fn10468(m, l0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	q = bO
aj:
	j = aT + aU
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))))
	if uint32(c) <= uint32(aH) {
		d = c
		e = q
		f = j
		goto a
	}
	aV = 0
	k = 32
	aW = int64(uint64(j) >> (uint(k) % 64))
	aX = int64(uint64(D) >> (uint(k) % 64))
	E = 4294967295
	aY = j & E
	aZ = D & E
	a0 = aY * aZ
	a1 = int64(uint64(a0)>>(uint(k)%64)) + aY*aX
	a2 = aZ*aW + a1&E
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = D*aV + aV*j + aW*aX + int64(uint64(a1)>>(uint(k)%64)) + int64(uint64(a2)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0&E | a2<<(uint(k)%64)
	bZ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if bZ == 0 {
		aF = q
		aG = aH
		aj = j
		goto ah
	}
	d = c
	e = q
	f = j
	goto a
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))))
	if uint32(au) < uint32(c) {
		goto ad
	}
	d = c
	e = i
	f = af
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	v = bz
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	x = bE
	goto x
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	y = bI
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	q = bN
	goto aj
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aI = bS
	goto o
p:
	aJ = h
	goto q
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW - 1
	goto k
g:
	a3 = base.I64_extend_i32_s(r)
	g = l ^ a3 - a3
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[42])) = 68
	g = l3 - 1
	goto c
}
