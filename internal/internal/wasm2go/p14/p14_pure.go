package p14

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p13"
	"unsafe"
)

func Fn118(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, d, bf, c, C, bg, Z, bh, aa, D, ab, bi, k, bj, ac, bk int32
	var e, ad, ae, bl, p, bm, bn, E, bo, bp, F, q, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, G, af, ag, bz, ah, ai, aj, bA, bB, bC, bD int32
	var ak, r, al, bE, bF, H, l, s, bG, am, an, I, J, ao, ap, bH int32
	var bI, aq, t, ar, u, as, K, bJ, L, bK, bL, bM, bN, bO, bP, N int32
	var bQ, bR, O, bS, bT, h, bU, at, bV, bW, bX, bY, i, bZ, au, b0 int32
	var b1, b2, av, b3, b4, b5, b6, b7, b8, aw, P, Q, ax, ay, b9, ca int32
	var az, cb, aA, cc, cd, R, aB, aC, ce, aD, aE, aF, cf, cg, ch, ci int32
	var aG, v, cj, ck, cl, cm, n, cn, aH, aI, co, aJ, cp, aK, cq, aL int32
	var aM, cr, f, cs, ct, aN, cu, aO, cv, cw, aP, cx, aQ, cy, o, S int32
	var cz, w, aR, T, aS, cA, x, aT, aU, cB, aV, aW, y, aX, U, cC int32
	var cD, cE, j, aY, cF, z, cG, cH, V, cI, cJ, W, aZ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, a0, cS, A, X, cT, cU, cV, cW, g, cX, a1 int32
	var cY, a2, cZ, a3, c0, a4, a5, c1, c2, c3, a6, c4, c5, Y, c6, a7 int32
	var a8, c7, a9, c8, ba, c9, bb, bc, da, db, B int32
	var bd int64
	be = m.G0
	d = be - 64
	m.G0 = d
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0
	C = bf
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Z = Fn5264(m, 11253036, bg)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto w
	}
	aa = 0
x:
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if 1073741823 < uint32(ab) {
		c = D
		C = ab
		goto u
	}
	B = D
f:
	m.G0 = d + 64
	m.StepsLeft = b
	return B
v:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ac = Fn5264(m, 11253036, bj)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto y
	}
	e = 0
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C&1073741824 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad & 1073741823
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if bl&4 == 0 {
		F = ae
		goto l
	}
	m.StepsLeft = b - 1
	p = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, p, bn, int32(152))
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bo&64 != 0 {
		F = p
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bp + 1
	F = p
l:
	q = 0
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4818(m, F, bq, br, d+48, 1, d+32, q)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu | -1073741824
	n = q
b:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto C
	}
	aI = 0
	m.StepsLeft = b - 1
	Fn5351(m, aI, 8453239, aI)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
D:
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	B = 0
	goto f
w:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bh
	goto x
y:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = bk
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad & 2147483647
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == 0 {
		goto m
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cs&64 != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ct + 1
m:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aN != 0 {
		goto E
	}
	j = 0
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+6)))
	if cF&4 == 0 {
		W = aY
		goto n
	}
	m.StepsLeft = b - 1
	z = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, z, cH, int32(152))
	V = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if cI&64 != 0 {
		W = z
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ + 1
	W = z
n:
	aZ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4818(m, W, cK, cL, d+48, 1, d+32, aZ)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	if cN == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn119(m, c, j, f)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Y = aZ
o:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto H
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn5351(m, a8, 8453239, a8)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return 0
B:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if bv == 8 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw | -1073741824
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	G = d + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if af != 10 {
		ah = G
		ai = af
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	ai = bz
J:
	aj = ai & 255
	switch aj {
	case 0:
		ak = 8464064
		goto p
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	bD = Fn3416(m, aj)
	a = m.M
	b = m.StepsLeft
	r = bD
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by + al
	m.StepsLeft = b - 1
	Fn5353(m, 8506288, d+al)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+48)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	n = q
	goto b
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+48))
	l = *(*int32)(unsafe.Add(a, uint32(H)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == s {
		N = H
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bG&1 == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if am != 0 {
		goto P
	}
	as = 0
Q:
	if as == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+108))
	L = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if bJ != bK {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+188))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+188))
	if bL != bM {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)+192))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+192))
	if bN != bO {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = bP
N:
	if N == c {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(bQ) < 1073741824 {
		goto S
	}
R:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR | -1073741824
	O = 0
	m.StepsLeft = b - 1
	Fn5351(m, O, 8408563, O)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+48)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	n = O
	goto b
p:
	r = ak
	goto g
L:
	ak = 8477836
	goto p
K:
	r = 8481809
	goto g
M:
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	r = bC + 16
	goto g
c:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd | -1073741824
	R = d + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aB != 10 {
		aD = R
		aE = aB
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = ce
T:
	aF = aE & 255
	switch aF {
	case 0:
		aG = 8464064
		goto q
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	ci = Fn3416(m, aF)
	a = m.M
	b = m.StepsLeft
	v = ci
h:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ck + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8556535, d)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+48)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = q
	goto b
d:
	as = u
	goto Q
O:
	aq = s
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(t == l)
	if t == l {
		u = ar
		goto d
	}
	if t != 0 {
		aq = t
		goto X
	}
	u = ar
	goto d
P:
	an = am + 1
	I = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = an + -1
	ao = 0
	ap = base.B2i32(J != ao)
	if J == ao {
		u = ap
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)+284))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+I)))
	if bI != l {
		an = J
		I = I + 4
		goto Y
	}
	u = ap
	goto d
S:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	at = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn3458(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if i == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	au = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
j:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(e))) = bd
	m.StepsLeft = b - 1
	Fn5095(m, e+24)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	b6 = b5 | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7 | 1073741824
	m.StepsLeft = b - 1
	Fn3216(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	P = aw
	Q = av
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if b9 <= P {
		n = ax
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ay)+180))
	az = *(*int32)(unsafe.Add(a, uint32(ca+Q)))
	if az == 0 {
		goto ac
	}
	cb = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = c + 32 + (cb+-32)&-16
	m.StepsLeft = b - 1
	Fn3217(m, c, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 21474836480
ac:
	P = P + 1
	Q = Q + 4
	goto ab
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bW&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5072(m, h)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto i
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b1&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5072(m, i)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto j
q:
	v = aG
	goto h
V:
	aG = 8477836
	goto q
U:
	v = 8481809
	goto h
W:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	v = ch + 16
	goto h
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aJ != 26 {
		aL = c
		aM = aJ
		goto ad
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cp&2 == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = aK
	aM = cq
ad:
	if aM&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5072(m, aL)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
r:
	B = n
	goto f
E:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if cu&2 == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if aO == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+aO)))
	aP = cw
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	aQ = Fn5415(m, aN<<4)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	o = 0
	S = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cz <= S {
		j = aQ
		goto F
	}
	w = c + o
	aR = w + 32
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = w + 36
	cA = *(*int32)(unsafe.Add(a, uint32(aS)))
	x = aQ + o
	aT = w + 40
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(x+4))) = cA
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	if aU&65280 == 0 {
		goto ag
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cB + 1
ag:
	aV = w + 44
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aW
	if aW&4 == 0 {
		goto ah
	}
	y = cx + o
	aX = *(*int32)(unsafe.Add(a, uint32(y+8)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cC
	*(*int32)(unsafe.Add(a, uint32(aR))) = U
	*(*int32)(unsafe.Add(a, uint32(aT))) = aX
	if aX&65280 == 0 {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
ai:
	cE = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE
ah:
	o = o + 16
	S = S + 1
	goto af
s:
	aP = k + 28
	goto ae
G:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if cP == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn119(m, c, j, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+48)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = b - 1
	Fn5353(m, 8478529, a0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Y = a0
	goto o
aj:
	if j == 0 {
		goto ak
	}
	A = j
	X = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if X < cU {
		goto am
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
ak:
	if f == 0 {
		goto k
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c2&64 != 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn111(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Y = c
	goto o
am:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if cW == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	A = A + 16
	X = X + 1
	goto al
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a2 != 26 {
		a4 = a2
		a5 = g
		goto ao
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if cZ&2 == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = c0
	a5 = a3
ao:
	if a4&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, a5)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto e
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a9 != 26 {
		bb = c
		bc = a9
		goto ap
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if c8&2 == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ba
	bc = c9
ap:
	if bc&-1008 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5072(m, bb)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
t:
	B = Y
	goto f
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aO, i, d, r, s, aP, e, S, aQ, T, aR, aS, U, V, t int32
	var aT, l, aU, C, n, D, aV, aW, aX, aY, aZ, w, a0, a1, a2, a3 int32
	var W, a4, a5, a6, E, a7, a8, a9, u, ba, X, F, f, bb, bc, bd int32
	var Y, be, bf, bg, bh, bi, Z, bj, bk, bl, bm, bn, bo, bp, aa, bq int32
	var br, bs, G, ab, ac, bt, bu, ad, v, g, bv, bw, ae, j, bx, by int32
	var H, af, bz, I, ag, ah, bA, bB, o, ai, bC, bD, aj, ak, al, bE int32
	var am, an, ao, J, bF, ap, bG, aq, K, bH, ar, as, at, p, bI, bJ int32
	var x, y, au, av, aw, k, bK, ax, bL, L, N, O, ay, az, aA, aB int32
	var aC, P, Q, aD, bM, aE, h, z, A, bN, B, aF, aG, bO, bP, aH int32
	var aI, bQ, bR, aJ, bS, bT, q, bU, c int32
	var aK, aL, bV, aM, aN, bW, bX, bY int64
	_, _ = ba, bx
	R = 0
	aO = m.G0
	i = aO - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = R
	base.MemoryFill(m, i+8, R, int32(144))
	d = l2
	r = l6
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(d) {
		goto v
	}
	if l7 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
w:
	c = l1
a:
	m.G0 = i + 160
	m.StepsLeft = b
	return c
e:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(E)
	if l1 == E {
		goto f
	}
	if l5 == 0 {
		goto f
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a8 == a7 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	if aK != 0 {
		aN = aK
		goto x
	}
	a9 = m.G0
	u = a9 - 16
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	aL = 1000000000
	m.StepsLeft = b - 1
	ba = Fn6949(m, 0, aL, u+8)
	a = m.M
	b = m.StepsLeft
	bV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aM = base.I64_div_u_s(bV, aL)
	m.G0 = u + 16
	*(*int64)(unsafe.Add(a, uint32(l4))) = aM
	aN = aM
x:
	m.StepsLeft = b - 1
	X = Fn262(m, l0, d)
	a = m.M
	b = m.StepsLeft
	F = X&1023<<2 + 11159660
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
		goto j
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	if bc == bb {
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if aN <= bW {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if be != bf {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = bg - Y + -33
z:
	*(*int32)(unsafe.Add(a, _consts[4])) = Z
	m.StepsLeft = b - 1
	Fn7238(m, f)
	a = m.M
	b = m.StepsLeft
	goto i
A:
	m.StepsLeft = b - 1
	t = Fn268(m, l0, l1, e+-1, l3, l4, l5, 1, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if uint32(t) <= uint32(l1) {
		goto l
	}
	if t == -1 {
		goto l
	}
	l = t + -1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(l) {
		goto C
	}
	C = U
	n = l1
D:
	if l1 != 0 {
		c = n
		goto a
	}
	if n != 0 {
		goto E
	}
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aV != 46 {
		c = D
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aW != 46 {
		c = D
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aX != 47 {
		c = D
		goto a
	}
	aY = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aY)
	aZ = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(aZ)
	c = 5
	goto a
v:
	s = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(s) {
		goto G
	}
	e = l1
H:
	if d == e {
		goto m
	}
	S = e + 1
	if S != d {
		T = S
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if aQ == 46 {
		goto m
	}
	T = d
I:
	if e+2 != d {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if aR != 46 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+T))))
	if aS != 46 {
		goto e
	}
	if l7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
J:
	U = l1 + 1
	if uint32(U) < uint32(e) {
		goto A
	}
	if l1 != 0 {
		goto K
	}
	V = d
L:
	c = V
	goto a
G:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s+-1))))
	if aP == 47 {
		e = s
		goto H
	}
	s = s + -1
	goto F
m:
	d = e - base.B2i32(e != 0)
	r = 1
	goto u
K:
	V = l1
	goto L
l:
	if t|l1 != 0 {
		c = t
		goto a
	}
	a5 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(a5)
	a6 = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a6)
	c = 2
	goto a
b:
	m.StepsLeft = b
	return 0
M:
	C = l + 1
	n = l + 0
	goto D
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	if aU != 47 {
		l = l + -1
		goto B
	}
	goto M
E:
	w = l0 + C
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a0 != 46 {
		c = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if a1 != 46 {
		c = n
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if a2 != 47 {
		c = n
		goto a
	}
	a3 = 11822
	*(*uint16)(unsafe.Add(a, uint32(w+3))) = uint16(a3)
	W = C + 5
	a4 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(a4)
	c = W
	goto a
g:
	g = d + 1
	if uint32(g) < 32769 {
		goto N
	}
	m.StepsLeft = b - 1
	bv = Fn5415(m, g)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	j = bv
O:
	bx = base.B2i32(g == 0)
	if g == 0 {
		goto P
	}
	base.MemoryCopy(m, j, l0, g)
P:
	if v == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = by & 61440
	if H != 40960 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af + 1
	if 31 < af {
		goto R
	}
	bz = m.G0
	I = bz - 16
	m.G0 = I
	m.StepsLeft = b - 1
	ag = Fn7001(m, j, I+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	ah = -1
	if ag != ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	o = ah
T:
	m.G0 = I + 16
	if o != -1 {
		goto U
	}
R:
	ai = -1
	if uint32(g) < 32769 {
		c = ai
		goto a
	}
	q = ai
c:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	c = q
	goto a
o:
	bs = m.G0
	G = bs - 16
	m.G0 = G
	m.StepsLeft = b - 1
	ab = Fn7001(m, l0, G+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	ac = -1
	if ab != ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	ad = ac
W:
	m.G0 = G + 16
	if -1 < ad {
		v = 1
		goto g
	}
	if l5 == 2 {
		c = -1
		goto a
	}
	v = 0
	goto g
f:
	if l5 == 0 {
		v = E
		goto g
	}
	goto o
X:
	if f == 0 {
		goto o
	}
	if r&1 == 0 {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bn&1 == 0 {
		c = -1
		goto a
	}
Y:
	if l7 == 0 {
		goto Z
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bo & 1
Z:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	aa = bp + 1
	if aa == 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, l0, bq, aa)
aa:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	c = br
	goto a
j:
	goto X
k:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if X != bj {
		goto p
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if d != bk {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bm = Fn7207(m, l0, bl, d)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto j
	}
p:
	F = f + 12
	goto i
y:
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	Z = bh - (Y + bi) + -34
	goto z
V:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bu = Fn6992(m, ab, bt, i+8, 1)
	a = m.M
	b = m.StepsLeft
	ad = bu
	goto W
N:
	ae = i - (d+16)&-16
	m.G0 = ae
	j = ae
	goto O
h:
	if base.B2i32(l1 == 0)|(v^1) != 0 {
		goto d
	}
	bK = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	if ax == bK {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if k != d {
		goto q
	}
	L = 0
	if d == L {
		P = L
		goto r
	}
	N = j
	O = l0
	ay = d
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if az != aA {
		goto ac
	}
	aB = 1
	aC = ay + -1
	if aC != 0 {
		N = N + aB
		O = O + aB
		ay = aC
		goto ab
	}
	P = L
r:
	if P != 0 {
		goto q
	}
	Q = d + 33
	aD = 0
ad:
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = bM + Q
	if ax < aE {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn7236(m, Q)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto d
	}
	z = j
	A = -2128831035
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j+d) <= uint32(z) {
		goto af
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	z = z + 1
	A = A*16777619 ^ bN
	goto ae
n:
	if uint32(e) <= uint32(l1+1) {
		y = l1
		goto ag
	}
	if v != 0 {
		goto ah
	}
	at = l5
ai:
	m.StepsLeft = b - 1
	p = Fn268(m, l0, l1, e+-1, l3, l4, at, 1, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if uint32(p) <= uint32(l1) {
		x = p
		goto s
	}
	if p == -1 {
		x = p
		goto s
	}
	bJ = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+p))) = uint8(bJ)
	x = p + 1
s:
	if x == -1 {
		goto aj
	}
	y = x
ag:
	if uint32(y+d) < uint32(e+4095) {
		goto ak
	}
aj:
	au = -1
	if 32769 <= uint32(g) {
		q = au
		goto c
	}
	c = au
	goto a
Q:
	ar = base.B2i32(H == 16384)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = ar
	if l7 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = ar
al:
	if r&base.B2i32(H != 16384) != 1 {
		goto n
	}
	as = -1
	if 32769 <= uint32(g) {
		q = as
		goto c
	}
	c = as
	goto a
U:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+o))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bD != 47 {
		goto am
	}
	aj = -1
	ak = 1
	m.StepsLeft = b - 1
	al = Fn268(m, l0, ak, o, l3, l4, l5, r&ak, i+156)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if al != -1 {
		K = al
		goto t
	}
	if 32769 <= uint32(g) {
		q = aj
		goto c
	}
	c = aj
	goto a
S:
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bB = Fn6986(m, ag, bA, l0, 4096)
	a = m.M
	b = m.StepsLeft
	o = bB
	goto T
t:
	if l7 == 0 {
		k = K
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bH
	k = K
	goto h
am:
	am = o + e
	if uint32(am) < 4095 {
		goto an
	}
	an = -1
	if 32769 <= uint32(g) {
		q = an
		goto c
	}
	c = an
	goto a
an:
	ao = o + 1
	if ao == 0 {
		goto ao
	}
	base.MemoryCopy(m, l0+e, l0, ao)
ao:
	J = e + -1
	if J == 0 {
		goto ap
	}
	base.MemoryCopy(m, l0, j, J)
ap:
	bF = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(bF)
	m.StepsLeft = b - 1
	ap = Fn268(m, l0, l1, am, l3, l4, l5, r&1, i+156)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if ap != -1 {
		K = ap
		goto t
	}
	aq = -1
	if 32769 <= uint32(g) {
		q = aq
		goto c
	}
	c = aq
	goto a
ak:
	av = d - e
	aw = av + 1
	if aw == 0 {
		goto aq
	}
	base.MemoryCopy(m, l0+y, j+e, aw)
aq:
	k = y + av
	goto h
ah:
	at = 1
	goto ai
d:
	if uint32(g) < 32769 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
ar:
	c = k
	goto a
q:
	Q = d + k + 34
	aD = 1
	goto ad
ac:
	P = az - aA
	goto r
af:
	B = h + 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if g == 0 {
		goto as
	}
	base.MemoryCopy(m, B, j, g)
as:
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(d)
	if aD != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	aH = 0
	aI = A
au:
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(k)
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aE
	bR = aH | base.B2i32(bQ < bL)
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(bR)
	bY = int64(*(*int32)(unsafe.Add(a, _consts[3])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bX + bY
	aJ = aI & 1023 << 2
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bS
	goto d
at:
	aF = B + g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	aG = k + 1
	if aG == 0 {
		goto av
	}
	base.MemoryCopy(m, aF, l0, aG)
av:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bO & -2
	aI = bP
	goto au
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Z, p, aJ, q, aK, aa, aL, ab, ac, ad, aM, aN, r, aO, s int32
	var aP, t, aQ, aR, u, ae, aS, aT, g, aU, h, v, aV, w, aW, x int32
	var aX, y, aY, aZ, z, af, a0, a1, a2, A, a3, B, a4, C, a5, a6 int32
	var D, ag, a7, a8, i, a9, ba, bb, E, ah, F, bc, G, bd, ai, be int32
	var aj, ak, al, am, bf, bg, bh, bi, an, j, H, ao, I, bj, J, bk int32
	var ap, bl, aq, ar, as, at, bm, k, K, au, bn, L, bo, c, bp, av int32
	var N, bq, O, br, aw, bs, ax, ay, az, bt, bu, bv, P, aA, bw, Q int32
	var bx, aB, R, by, S, bz, aC, bA, aD, aE, aF, aG, bB, bC, bD, bE int32
	var bF, bG, T, aH, bH, U, bI, d, e, bJ, bK, f, l, n, bL, bM int32
	var V, bN, W, bO, X, bP, bQ, Y, aI, bR, bS, bT int32
	_, _ = bf, bB
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto e
	}
	q = 2
f:
	m.StepsLeft = b - 1
	Fn5447(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = aa
	ac = q
	ad = aL
g:
	aM = 31520
	*(*uint16)(unsafe.Add(a, uint32(ab+ad)+16)) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto h
	}
	t = 1
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t
	ae = aR
j:
	aS = 10
	*(*uint8)(unsafe.Add(a, uint32(ae+u+15))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = u
	g = l2 + 1
	m.StepsLeft = b - 1
	Fn456(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = 0
	v = l1 + 12
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(aV) {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto m
	}
	y = 1
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	af = aZ
o:
	a0 = 10
	*(*uint8)(unsafe.Add(a, uint32(af+z+15))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = z
	m.StepsLeft = b - 1
	Fn456(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto p
	}
	C = 1
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, C)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = C
	ag = a6
r:
	a7 = 125
	*(*uint8)(unsafe.Add(a, uint32(ag+D+15))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = D
	m.StepsLeft = b
	return
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Z + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(aJ) {
		ab = o
		ac = p
		ad = Z
		goto g
	}
	q = p
	goto f
a:
	m.StepsLeft = b
	return
h:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aP) {
		u = s
		ae = r
		goto j
	}
	t = s
	goto i
l:
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn453(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bb&32 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto t
	}
	G = 6
u:
	m.StepsLeft = b - 1
	Fn5447(m, l0, G)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = G
	al = be
v:
	am = aj + al
	bf = 0
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(am)+20)) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ak
s:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(an)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		J = j
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ao + j
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bj) {
		aq = I
		ar = H
		as = ao
		goto x
	}
	J = I
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, J)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = J
	ar = ap
	as = bl
x:
	if j == 0 {
		goto y
	}
	at = 16
	base.MemoryCopy(m, ar+as+at, an+at, j)
y:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = aq
	k = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if k != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto d
	}
	au = 59
	bn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) <= uint32(L) {
		d = L
		e = au
		goto b
	}
	f = L
	l = K
	n = au
c:
	*(*uint8)(unsafe.Add(a, uint32(l+f+15))) = uint8(n)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = f
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bM+-1) <= uint32(h) {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto B
	}
	X = 1
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, X)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = X
	aI = bQ
D:
	bR = 10
	*(*uint8)(unsafe.Add(a, uint32(aI+Y+15))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = Y
	m.StepsLeft = b - 1
	Fn456(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
A:
	h = h + 1
	v = v + 4
	goto k
m:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aX) {
		z = x
		af = w
		goto o
	}
	y = x
	goto n
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(a4) {
		D = B
		ag = A
		goto r
	}
	C = B
	goto q
t:
	ah = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ah + 6
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bc) {
		aj = E
		ak = F
		al = ah
		goto v
	}
	G = F
	goto u
b:
	m.StepsLeft = b - 1
	Fn5447(m, l0, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = d
	l = bK
	n = e
	goto c
d:
	d = 1
	e = 59
	goto b
z:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bp != 287 {
		goto E
	}
	if c != 0 {
		goto F
	}
	O = 4
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, O)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = O
	az = bs
H:
	*(*int32)(unsafe.Add(a, uint32(ax+az)+16)) = 540949792
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ay
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn451(m, l0, bu, 0, g)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto d
	}
	aA = 59
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bx) <= uint32(Q) {
		d = Q
		e = aA
		goto b
	}
	f = Q
	l = P
	n = aA
	goto c
E:
	if c != 0 {
		goto I
	}
	S = 3
J:
	m.StepsLeft = b - 1
	Fn5447(m, l0, S)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = aC
	aE = S
	aF = bA
K:
	aG = aD + aF
	bB = 0
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(aG)+18)) = uint8(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+16)) = uint16(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = aE
	m.StepsLeft = b - 1
	Fn455(m, l0, k, l2+2)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn456(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto L
	}
	d = 1
	e = 125
	goto b
F:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = av + 4
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bq) {
		ax = c
		ay = N
		az = av
		goto H
	}
	O = N
	goto G
I:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = aB + 3
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(by) {
		aD = c
		aE = R
		aF = aB
		goto K
	}
	S = R
	goto J
L:
	aH = 125
	bH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(bI) {
		f = U
		l = T
		n = aH
		goto c
	}
	d = U
	e = aH
	goto b
B:
	bN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bN + 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(bO) {
		Y = W
		aI = V
		goto D
	}
	X = W
	goto C
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, c, au, av, bE, e, aw, p, ax, q, bF, r, bG, ay, bH, az int32
	var aA, aB, bI, s, aC, t, bJ, u, bK, aD, bL, aE, aF, aG, aH, bM int32
	var bN, bO, bP, v, aI, w, bQ, x, bR, aJ, bS, aK, aL, aM, bT, aN int32
	var y, aO, f, z, aP, aQ, bU, A, bV, bW, g, aR, B, aS, aT, bX int32
	var C, h, D, aU, E, bY, F, bZ, aV, b0, aW, aX, aY, b1, G, b2 int32
	var H, b3, I, b4, b5, aZ, J, b6, b7, b8, b9, K, ca, L, cb, N int32
	var cc, cd, O, a0, ce, cf, P, cg, Q, ch, R, ci, cj, a1, S, ck int32
	var cl, a2, T, cm, cn, a3, i, U, d, V, a4, co, cp, cq, j, k int32
	var a5, a6, cr, W, a7, X, cs, Y, ct, a8, cu, a9, ba, bb, cv, cw int32
	var Z, cx, aa, cy, ab, cz, cA, ac, bc, cB, cC, cD, ad, bd, ae, cE int32
	var af, cF, be, cG, bf, bg, bh, bi, cH, cI, cJ, bj, l, ag, bk, bl int32
	var cK, ah, cL, cM, n, bm, ai, bn, bo, cN, aj, o, ak, bp, al, cO int32
	var am, cP, bq, cQ, br, bs, bt, cR, an, bu, ao, cS, ap, cT, bv, cU int32
	var bw, bx, by, bz, cV, bA, cW, bB, aq, cX, ar, cY, as, cZ, c0, at int32
	var bC, c1, c2, c3, c4, c5, c6 int32
	var c7 float64
	_, _ = bM, cH
	bD = m.G0
	c = bD - 32
	m.G0 = c
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au != 10 {
		e = l1
		aw = au
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	e = av + 8
	aw = bE
c:
	switch aw&255 + -1 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7, 8, 9:
		goto j
	case 10:
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto l
	}
	r = 4
m:
	m.StepsLeft = b - 1
	Fn5447(m, l0, r)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = ay
	aA = bH
	aB = r
n:
	*(*int32)(unsafe.Add(a, uint32(az+aA)+16)) = 1819047278
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = aB
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	c7 = *(*float64)(unsafe.Add(a, uint32(e)))
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn5449(m, l0, c7, c5, 1)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn451(m, l0, c3+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto o
	}
	R = 1
p:
	m.StepsLeft = b - 1
	Fn5447(m, l0, R)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = cj
	S = R
q:
	ck = 91
	*(*uint8)(unsafe.Add(a, uint32(a1+S+15))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = S
	a2 = c + 31
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(T)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	a3 = 0
	i = a3
	U = 1
	d = cn
	V = cm
	a4 = a3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto s
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if co&4 == 0 {
		goto t
	}
	j = i
	k = a4
	a5 = i + 1
	a6 = d + 16
u:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cr == 0 {
		bB = U
		goto v
	}
	if U&1 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		goto x
	}
	Y = 2
y:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = Y
	ba = a8
	bb = cu
z:
	cv = 8236
	*(*uint16)(unsafe.Add(a, uint32(ba+bb)+16)) = uint16(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = a9
w:
	if k == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto B
	}
	ab = 1
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = ab
	bc = cA
D:
	cB = 39
	*(*uint8)(unsafe.Add(a, uint32(bc+ac+15))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = ac
	m.StepsLeft = b - 1
	Fn469(m, l0, k)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto E
	}
	af = 5
F:
	m.StepsLeft = b - 1
	Fn5447(m, l0, af)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = af
	bg = cG
	bh = be
G:
	bi = bh + bg
	cH = 0
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(bi)+20)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = cJ
	bz = bf
H:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bz
	bA = 0
	m.StepsLeft = b - 1
	Fn467(m, l0, d, bA, l3)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bB = bA
v:
	i = a5
	U = bB
	d = a6
	V = V + -1
	a4 = k
	goto r
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto I
	}
	I = 1
J:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = b5
	J = I
K:
	b6 = 39
	*(*uint8)(unsafe.Add(a, uint32(aZ+J+15))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = J
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn469(m, l0, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto L
	}
	N = 1
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, N)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = N
	a0 = cd
N:
	ce = 39
	*(*uint8)(unsafe.Add(a, uint32(a0+O+15))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = O
	goto b
f:
	aN = c + 31
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < y {
		goto O
	}
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aO)
	f = aO - y
	z = c + 30
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 10
	aQ = base.I32_div_u_s(f, aP)
	bU = f - aQ*aP | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bU)
	A = z + -1
	if 9 < uint32(f) {
		f = aQ
		z = A
		goto P
	}
	bV = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bV)
	C = A
Q:
	h = aN - C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		F = h
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aU + h
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(bY) {
		aW = E
		aX = aU
		aY = D
		goto S
	}
	F = E
R:
	m.StepsLeft = b - 1
	Fn5447(m, l0, F)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = F
	aX = b0
	aY = aV
S:
	if h == 0 {
		goto T
	}
	base.MemoryCopy(m, aY+aX+16, C, h)
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = aW
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto U
	}
	x = 4
V:
	m.StepsLeft = b - 1
	Fn5447(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = bS
	aM = x
W:
	*(*int32)(unsafe.Add(a, uint32(aK+aL)+16)) = 1702195828
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aM
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto X
	}
	u = 5
Y:
	m.StepsLeft = b - 1
	Fn5447(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = bL
	aG = u
Z:
	aH = aE + aF
	bM = 0
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+20)) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aG
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ax + 4
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bF) {
		az = p
		aA = ax
		aB = q
		goto n
	}
	r = q
	goto m
a:
	m.StepsLeft = b
	return
X:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = aC + 5
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(bJ) {
		aE = s
		aF = aC
		aG = t
		goto Z
	}
	u = t
	goto Y
U:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = aI + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bQ) {
		aK = v
		aL = aI
		aM = w
		goto W
	}
	x = w
	goto V
O:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bW)
	g = y
	aR = aN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aR + -1
	aS = 10
	aT = base.I32_div_u_s(g, aS)
	bX = g - aT*aS | 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bX)
	if 9 < uint32(g) {
		g = aT
		aR = B
		goto aa
	}
	C = B
	goto Q
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(b3) {
		aZ = G
		J = H
		goto K
	}
	I = H
	goto J
L:
	ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ca + 1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(cb) {
		O = L
		a0 = K
		goto N
	}
	N = L
	goto M
o:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cg + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(ch) {
		a1 = P
		S = Q
		goto q
	}
	R = Q
	goto p
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 0 {
		goto ab
	}
	as = 1
ac:
	m.StepsLeft = b - 1
	Fn5447(m, l0, as)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as
	bC = c0
ad:
	c1 = 93
	*(*uint8)(unsafe.Add(a, uint32(bC+at+15))) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = at
	goto b
t:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = cq
	k = cp
	a5 = i
	a6 = d + 24
	goto u
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = a7 + 2
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cs) {
		a9 = X
		ba = W
		bb = a7
		goto z
	}
	Y = X
	goto y
A:
	if -1 < j {
		goto ae
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bj)
	l = bj - j
	ag = c + 30
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 10
	bl = base.I32_div_u_s(l, bk)
	cK = l - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cK)
	ah = ag + -1
	if 9 < uint32(l) {
		l = bl
		ag = ah
		goto af
	}
	cL = 45
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cL)
	aj = ah
ag:
	o = a2 - aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		am = o
		goto ah
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bp + o
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(cO) {
		br = al
		bs = ak
		bt = bp
		goto ai
	}
	am = al
ah:
	m.StepsLeft = b - 1
	Fn5447(m, l0, am)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = am
	bs = bq
	bt = cQ
ai:
	if o == 0 {
		goto aj
	}
	base.MemoryCopy(m, bs+bt+16, aj, o)
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = br
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
		goto ak
	}
	ap = 4
al:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = ap
	bx = cU
	by = bv
am:
	*(*int32)(unsafe.Add(a, uint32(by+bx)+16)) = 540949792
	bz = bw
	goto H
B:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = cx + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(cy) {
		ac = aa
		bc = Z
		goto D
	}
	ab = aa
	goto C
E:
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bd + 5
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(cE) {
		bf = ae
		bg = bd
		bh = ad
		goto G
	}
	af = ae
	goto F
ae:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(cM)
	n = j
	bm = a2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = bm + -1
	bn = 10
	bo = base.I32_div_u_s(n, bn)
	cN = n - bo*bn | 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cN)
	if 9 < uint32(n) {
		n = bo
		bm = ai
		goto an
	}
	aj = ai
	goto ag
ak:
	bu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bu + 4
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(cS) {
		bw = ao
		bx = bu
		by = an
		goto am
	}
	ap = ao
	goto al
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = cX + 1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(cY) {
		at = ar
		bC = aq
		goto ad
	}
	as = ar
	goto ac
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, d, ag, D, ah, ai, aj, l, ak, E, v, w, al, am, F, k int32
	var n, G, f, b, H, h, an, x, ao, I, j, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, J, s, o, K, p, az, aA, aB, aC, aD, aE int32
	var L, i, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, N, O, aP, aQ int32
	var aR, y, z, aS, aT, aU, aV, P, Q, R, S, A, B, aW, aX, aY int32
	var aZ, a0, a1, T, U, V, a2, C, W, X, a3, a4, a5, a6, g, e int32
	var a7, a8, a9, ba, bb, Y, t, Z, aa, ab, ac, bc, bd, be, bf, bg int32
	var q, r, bh, ad, ae, bi, bj, bk, u int32
	_, _, _, _, _ = ah, aC, aK, a9, bd
	af = m.G0
	d = af - 16
	m.G0 = d
	if 1 < uint32(l2) {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
d:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	if aa != 0 {
		goto u
	}
	u = 0
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return u
s:
	m.StepsLeft = c - 1
	l = Fn5415(m, l2&-8+24)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	v = l + 16
	if l2 == E {
		goto v
	}
	base.MemoryCopy(m, v, l1, l2)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	w = v + l2
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	F = l2
	k = v
	n = am
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G + -10 {
	case 0:
		goto j
	case 1, 2:
		t = n
		goto c
	case 3:
		goto x
	default:
	}
	if G != 92 {
		t = n
		goto c
	}
	f = k
	b = k
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(w) <= uint32(f) {
		x = b
		goto z
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H != 92 {
		goto A
	}
	h = f + 1
	if uint32(h) < uint32(w) {
		goto B
	}
	an = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	x = b + 1
z:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ao)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = x - I + -16
	goto d
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch D + -10 {
	case 0, 3:
		goto C
	default:
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	goto d
C:
	ah = 24
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ai + 1
	goto D
b:
	m.StepsLeft = c
	return 0
c:
	Z = F + -1
	if Z != 0 {
		F = Z
		k = k + 1
		n = t
		goto w
	}
	goto d
j:
	Y = n + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	t = Y
	goto c
x:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bb == 10 {
		t = n
		goto c
	}
	goto j
a:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch a7 + -10 {
	case 0:
		goto k
	default:
	case 3:
		goto E
	}
l:
	f = e + 1
	b = g
	goto y
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((T+-48)&255) < 10 {
		goto n
	}
	U = T & 255
	if uint32(U+-97) < 6 {
		goto n
	}
	if 5 < uint32(U+-65) {
		goto F
	}
n:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(V)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a2)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((C+-48)&255) < 10 {
		goto f
	}
	W = C & 255
	if uint32(W+-97) < 6 {
		goto f
	}
	if uint32(W+-65) <= 5 {
		goto f
	}
	X = f + 2
G:
	m.StepsLeft = c - 1
	a3 = Fn7204(m, d+12, 0, 16)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
	g = b + 1
	e = X
	goto a
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	g = b + 1
	e = f
	goto a
B:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch j + -101 {
	case 0:
		goto H
	case 1:
		goto I
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 14, 18:
		goto g
	case 9:
		goto J
	case 13:
		goto K
	case 15:
		goto L
	case 16:
		goto M
	case 17:
		goto N
	case 19:
		goto m
	default:
	}
	switch j + -34 {
	case 0:
		goto o
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	switch j + -92 {
	case 0:
		goto h
	case 1, 2, 3:
		goto g
	case 4:
		goto o
	default:
	}
	if j == 88 {
		goto m
	}
g:
	if j&248 != 48 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(P)
	Q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if R&248 != 48 {
		A = Q
		B = h
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if S&248 == 48 {
		goto P
	}
	A = Q
	B = f + 2
p:
	if A != 0 {
		goto i
	}
	if P < 52 {
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if aW&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	Fn5342(m, 128, 8551555, d)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
i:
	m.StepsLeft = c - 1
	aY = Fn7204(m, d+12, 0, 8)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	g = b + 1
	e = B
	goto a
M:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ax == 123 {
		goto Q
	}
	ay = 30044
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
	g = b + 2
	e = h
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	g = b + 1
	e = h
	goto a
o:
	if j == l3&255 {
		goto h
	}
	av = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aw)
	g = b + 2
	e = h
	goto a
H:
	au = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	g = b + 1
	e = h
	goto a
N:
	at = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	g = b + 1
	e = h
	goto a
I:
	as = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	g = b + 1
	e = h
	goto a
L:
	ar = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
	g = b + 1
	e = h
	goto a
K:
	aq = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	g = b + 1
	e = h
	goto a
J:
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	g = b + 1
	e = h
	goto a
Q:
	J = 3
	s = J
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = f + s
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = K & 255
	az = base.B2i32(p == 125)
	if p == 125 {
		goto q
	}
	if uint32((K+-48)&255) < 10 {
		goto r
	}
	if uint32(p+-97) < 6 {
		goto r
	}
	if 5 < uint32(p+-65) {
		goto q
	}
r:
	s = s + 1
	goto R
q:
	if p != 125 {
		goto S
	}
	if 2 < uint32(az+s+-2) {
		goto T
	}
S:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = c - 1
	aC = Fn3385(m, aB, 8493580, aA)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = -1
	goto e
T:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	m.StepsLeft = c - 1
	i = Fn7203(m, f+J, L, 16)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if 1114111 < uint32(i) {
		goto U
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH == aG {
		goto V
	}
U:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = c - 1
	aK = Fn3385(m, aJ, 8490689, aI)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = -1
	goto e
V:
	if !(127 < uint32(i)) {
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
		g = b + 1
		e = o
		goto a
	}
	if !(2047 < uint32(i)) {
		aN = i&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aN)
		aO = int32(uint32(i)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
		g = b + 2
		e = o
		goto a
	}
	if !(65535 < uint32(i)) {
		N = 63
		O = 128
		aP = i&N | O
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aP)
		aQ = int32(uint32(i)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aQ)
		aR = int32(uint32(i)>>6)&N | O
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aR)
		g = b + 3
		e = o
		goto a
	}
	y = 63
	z = 128
	aS = i&y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aS)
	aT = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	aU = int32(uint32(i)>>6)&y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aU)
	aV = int32(uint32(i)>>12)&y | z
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aV)
	g = b + 4
	e = o
	goto a
O:
	a0 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a1)
	g = b + 2
	e = h
	goto a
P:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(S)
	A = 0
	B = f + 3
	goto p
F:
	a5 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a6)
	g = b + 2
	e = h
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(C)
	X = f + 3
	goto G
k:
	a9 = 24
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ba + 1
	goto l
E:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a8 == 10 {
		goto l
	}
	goto k
u:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.StepsLeft = c - 1
	bd = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+8, d+12, ac+16, bc)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	r = Fn5415(m, q&-8+24)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ae = r + 16
	if q == ad {
		goto W
	}
	base.MemoryCopy(m, ae, bg, q)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+q))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	Fn5416(m, bj)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	u = ab
	goto e
}
func Fn685(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dv, c, dw, bx, dx, dy, dz, dA, dB, by, at, bz, K, bA, L, bB int32
	var N, au, dC, dD, av, bC, aw, ax, dE, bD, dF, bE, y, ay, e, dG int32
	var O, dH, P, dI, bF, Q, dJ, az, q, bG, bH, bI, bJ, aA, bK, bL int32
	var bM, aB, bN, bO, dK, z, bP, j, f, dL, bQ, dM, dN, dO, dP, bR int32
	var dQ, dR, dS, dT, bS, A, dU, dV, aC, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, bT, d5, aD, R, bU, aE, aF, B, r, s, d6, bV, d7, aG int32
	var bW, bX, d8, d9, ea, bY, eb, bZ, ec, ed, ee, b0, ef, aH, b1, eg int32
	var aI, S, b2, eh, b3, n, k, b4, ei, ej, ek, el, b5, em, en, eo int32
	var ep, aJ, eq, er, b6, b7, b8, b9, ca, cb, cc, cd, aK, ce, cf, aL int32
	var aM, aN, aO, aP, aQ, es, cg, aR, ch, g, ci, cj, et, aS, eu, ev int32
	var ew, T, ex, U, ey, ck, V, ez, aT, t, cl, cm, cn, co, aU, cp int32
	var cq, cr, aV, cs, ct, eA, C, u, D, eB, cu, cv, eC, eD, eE, E int32
	var eF, eG, cw, eH, cx, eI, eJ, eK, eL, eM, W, cy, X, aW, eN, eO int32
	var aX, cz, aY, aZ, eP, cA, eQ, cB, F, a0, a1, eR, eS, cC, G, eT int32
	var eU, eV, cD, eW, o, Y, cE, cF, eX, Z, eY, aa, eZ, d, e0, ab int32
	var e1, ac, e2, cG, ad, e3, a2, v, cH, cI, cJ, cK, a3, cL, cM, cN int32
	var a4, cO, cP, e4, H, a5, cQ, e5, cR, a6, a7, a8, l, cS, ae, e6 int32
	var cT, e7, af, a9, ag, ba, bb, bc, ah, cU, ai, aj, cV, e8, cW, e9 int32
	var fa, fb, fc, fd, fe, bd, cX, cY, ff, fg, fh, cZ, fi, c0, fj, fk int32
	var fl, c1, fm, be, c2, fn, bf, bg, fo, fp, fq, p, fr, ak, fs, al int32
	var ft, am, fu, bh, w, c3, c4, c5, c6, bi, c7, c8, c9, bj, da, db int32
	var fv, I, bk, fw, fx, fy, dc, fz, an, fA, bl, bm, fB, fC, dd, h int32
	var fD, ao, fE, ap, fF, de, aq, fG, bn, x, df, dg, dh, di, bo, dj int32
	var dk, dl, bp, dm, dn, fH, J, do, ar, i, dp, fI, dq, as, fJ, bq int32
	var dr, br, fK, fL, fM, bs, ds, bt, fN, fO, dt, fP, bu, bv, fQ, fR int32
	var fS, fT, du, bw, fU, fV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dy, dA, dO, dP, dS, dT, dY, dZ, d2, d3, eg, ej, eu, eD, fa, fc
	_, _, _, _, _, _, _, _ = fn, fK, fL, fN, fO, fQ, fR, fU
	dv = m.G0
	c = dv - 4368
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 0
	m.StepsLeft = b - 1
	Fn5199(m, 11164772, 8, 135, 1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[24]))
	if bx == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, 11164772)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
E:
	dy = 11164816
	dz = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(dz)
	*(*int32)(unsafe.Add(a, _consts[26])) = 136
	*(*int32)(unsafe.Add(a, _consts[27])) = 4
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	*(*int64)(unsafe.Add(a, _consts[29])) = 0
	dA = 11164844
	dB = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(dB)
	*(*int32)(unsafe.Add(a, _consts[31])) = 136
	*(*int32)(unsafe.Add(a, _consts[32])) = 4
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	by = *(*int32)(unsafe.Add(a, _consts[35]))
	at = *(*int32)(unsafe.Add(a, _consts[36]))
	if at == 0 {
		goto F
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = bz
	B = at
	r = bz
	s = at
G:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if d6 == 0 {
		n = r
		k = s
		goto b
	}
	bV = c + 112
	base.MemoryFill(m, bV, int32(0), int32(144))
	d7 = m.G0
	aG = d7 - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bW = Fn7001(m, B, aG+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	bX = -1
	if bW != bX {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	bY = bX
I:
	m.G0 = aG + 16
	if bY != 0 {
		n = r
		k = s
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if eb&61440 == 16384 {
		n = r
		k = s
		goto b
	}
	bZ = 8446267
	ec = int32(*(*int8)(unsafe.Add(a, _consts[37])))
	m.StepsLeft = b - 1
	ed = Fn7206(m, 8515888, ec, 4)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		goto J
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	S = ee
K:
	if S == 0 {
		n = r
		k = s
		goto b
	}
	m.StepsLeft = b - 1
	b2 = Fn2809(m, B, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b3 = 1
	if r != 0 {
		aN = b2
		aO = s
		aP = S
		aQ = b3
		goto o
	}
	b8 = b2
	b9 = S
	ca = b3
L:
	*(*int32)(unsafe.Add(a, _consts[35])) = by
	g = b8
	ci = b9
	cj = ca
M:
	m.StepsLeft = b - 1
	Fn317(m, c+112, ci, g)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(aS)
	*(*int32)(unsafe.Add(a, _consts[39])) = aS
	m.StepsLeft = b - 1
	eu = Fn669(m, c+112, 1, aS, 137, 11164772)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if g&3 == 0 {
		t = g
		goto c
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ew != 0 {
		goto N
	}
	u = g - g
O:
	m.StepsLeft = b - 1
	D = Fn5420(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(D))) = 644245094401
	cv = D + 16
	if u == cu {
		goto P
	}
	base.MemoryCopy(m, cv, g, u)
P:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+u))) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = D
	m.StepsLeft = b - 1
	eD = Fn5232(m, 11164772, 8469371, 13, c+4216)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if E == 0 {
		goto p
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eF&64 != 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	cw = eG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
p:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eI = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	eJ = Fn5427(m, cx+16, eI)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = eJ
	m.StepsLeft = b - 1
	Fn326(m, c+112)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if cj == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
t:
	W = 8524537
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn7212(m, W, 61)
	a = m.M
	b = m.StepsLeft
	if cy != W {
		goto Q
	}
	a0 = 0
R:
	if a0 != 0 {
		goto S
	}
	a1 = 8581403
T:
	*(*int32)(unsafe.Add(a, _consts[43])) = a1
	eR = *(*int32)(unsafe.Add(a, _consts[44]))
	if eR != 0 {
		goto u
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eS&255 == 0 {
		goto u
	}
	cC = 0
	base.MemoryFill(m, c+4216, cC, int32(144))
	G = c + 80
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+20)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 136
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	cD = Fn5425(m, eV)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	o = cD
	Y = eU
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto U
	}
	cE = 58
	m.StepsLeft = b - 1
	cF = Fn7212(m, o, cE)
	a = m.M
	b = m.StepsLeft
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if eX == cE {
		goto V
	}
	Z = 0
W:
	if Z != 0 {
		goto X
	}
	aa = 0
Y:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if eZ != 0 {
		goto Z
	}
	d = 8581403
aa:
	if d&3 == 0 {
		v = d
		goto d
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e0 != 0 {
		goto ab
	}
	a5 = d - d
ac:
	if a5 == 0 {
		o = aa
		goto q
	}
	m.StepsLeft = b - 1
	cQ = Fn7019(m, d, c+4360, 0, 138)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if cQ < 1 {
		o = aa
		goto q
	}
	cR = 0
	a6 = cR
	a7 = cQ
	a8 = cR
	l = Y
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if a7 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn7239(m, cS)
	a = m.M
	b = m.StepsLeft
	o = aa
	Y = l
	goto q
a:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, _consts[35])) = by
	if aR == 0 {
		goto t
	}
	g = cg
	ci = aR
	cj = ch
	goto M
o:
	m.StepsLeft = b - 1
	Fn5416(m, aO)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cg = aN
	aR = aP
	ch = aQ
	goto v
w:
	aM = 0
	if ce == aM {
		cg = aK
		aR = aL
		ch = aM
		goto v
	}
	aN = aK
	aO = cf
	aP = aL
	aQ = aM
	goto o
x:
	aK = cb
	ce = cc
	cf = cd
	aL = 0
	goto w
b:
	b4 = 0
	ei = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ei
	m.StepsLeft = b - 1
	ej = Fn5312(m, c+112, b4, 8468051, c+32)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	b5 = Fn2816(m, el, 8446267, k, c+4364)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn5416(m, en)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if b5 == 0 {
		goto af
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	aK = ep + 16
	ce = n
	cf = k
	aL = b5
	goto w
F:
	K = 0
	bA = *(*int32)(unsafe.Add(a, _consts[44]))
	if bA != 0 {
		aD = K
		R = K
		bU = K
		goto ag
	}
	L = 8533599
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bB = Fn7212(m, L, 61)
	a = m.M
	b = m.StepsLeft
	if bB != L {
		goto ah
	}
	ay = 0
ai:
	if ay != 0 {
		goto aj
	}
	e = 8581403
ak:
	if e&3 == 0 {
		q = e
		goto e
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG != 0 {
		goto al
	}
	bP = e - e
am:
	j = bP + 16388
	m.StepsLeft = b - 1
	f = Fn5415(m, j)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bQ)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dM == bQ {
		bR = 0
		goto an
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dN == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	dO = Fn7219(m, f, 9007200, j)
	a = m.M
	b = m.StepsLeft
ao:
	m.StepsLeft = b - 1
	dP = Fn7219(m, f, e, j)
	a = m.M
	b = m.StepsLeft
	bR = e
an:
	dQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if dQ != 0 {
		goto ap
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dR == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	dS = Fn7219(m, f, 9007200, j)
	a = m.M
	b = m.StepsLeft
aq:
	m.StepsLeft = b - 1
	dT = Fn7219(m, f, 8558067, j)
	a = m.M
	b = m.StepsLeft
ap:
	bS = *(*int32)(unsafe.Add(a, _consts[48]))
	if bS == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	A = Fn5425(m, bS)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dV = Fn7221(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn7208(m, A, 47, dV+1)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto y
	}
	if aC == A {
		goto y
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dW)
y:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dX == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	dY = Fn7219(m, f, 9007200, j)
	a = m.M
	b = m.StepsLeft
as:
	m.StepsLeft = b - 1
	dZ = Fn7219(m, f, A, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
ar:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d1 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	d2 = Fn7219(m, f, 9007200, j)
	a = m.M
	b = m.StepsLeft
at:
	m.StepsLeft = b - 1
	d3 = Fn7219(m, f, 8515727, j)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, _consts[44]))
	bT = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = bR
	R = f
	bU = base.B2i32(d4 == bT) | base.B2i32(d5 != bT)
ag:
	aE = 0
	aF = base.B2i32(bA == aE)
	*(*int32)(unsafe.Add(a, _consts[35])) = aE
	if bU == aE {
		cb = K
		cc = aF
		cd = R
		goto x
	}
	if aD == 0 {
		n = aF
		k = R
		goto b
	}
	B = aD
	r = aF
	s = R
	goto G
ah:
	N = 0
	au = bB - L
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[49]))))
	if dC != 0 {
		y = N
		goto m
	}
	dD = 0
	av = *(*int32)(unsafe.Add(a, _consts[50]))
	if av == dD {
		y = N
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if bC == 0 {
		y = N
		goto m
	}
	aw = bC
	ax = av + 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dE = Fn7223(m, L, aw, au)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto av
	}
	bD = aw + au
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dF == 61 {
		goto aw
	}
av:
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE != 0 {
		aw = bE
		ax = ax + 4
		goto au
	}
	y = N
m:
	ay = y
	goto ai
aw:
	y = bD + 1
	goto m
aj:
	e = ay
	goto ak
f:
	bP = z - e
	goto am
e:
	bG = q + -5
	bH = q + -4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aA = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aA
		goto ax
	}
	bM = bJ
	aB = aA
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dK != 0 {
		bM = bO
		aB = aB + bN
		goto ay
	}
	z = bO
	goto f
al:
	O = e + 1
	if O&3 == 0 {
		q = O
		goto e
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dH == 0 {
		z = O
		goto f
	}
	P = e + 2
	if P&3 == 0 {
		q = P
		goto e
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dI == 0 {
		z = P
		goto f
	}
	bF = 3
	Q = e + bF
	if Q&bF == 0 {
		q = Q
		goto e
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dJ == 0 {
		z = Q
		goto f
	}
	az = e + 4
	if az&3 != 0 {
		z = az
		goto f
	}
	q = az
	goto e
H:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ea = Fn6992(m, bW, d9, bV, d8)
	a = m.M
	b = m.StepsLeft
	bY = ea
	goto I
J:
	b0 = 0
	m.StepsLeft = b - 1
	ef = Fn7161(m, bZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn7009(m, B, ef)
	a = m.M
	b = m.StepsLeft
	if aH < b0 {
		aI = b0
		goto z
	}
	m.StepsLeft = b - 1
	b1 = Fn7144(m, aH, bZ)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		aI = b1
		goto z
	}
	m.StepsLeft = b - 1
	eg = Fn6946(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = 0
z:
	S = aI
	goto K
af:
	m.StepsLeft = b - 1
	aJ = Fn2816(m, 8468134, 8446267, k, c+4364)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aJ == 0 {
		cb = b4
		cc = n
		cd = k
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	b6 = er + 16
	b7 = 0
	if n != 0 {
		aN = b6
		aO = k
		aP = aJ
		aQ = b7
		goto o
	}
	b8 = b6
	b9 = aJ
	ca = b7
	goto L
g:
	u = C - g
	goto O
c:
	cl = t + -5
	cm = t + -4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 4
	co = cl + cn
	aU = cm + cn
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	cq = -2139062144
	if (16843008-cp|cp)&cq == cq {
		cl = co
		cm = aU
		goto az
	}
	cr = co
	aV = aU
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 1
	ct = cr + cs
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eA != 0 {
		cr = ct
		aV = aV + cs
		goto aA
	}
	C = ct
	goto g
N:
	T = g + 1
	if T&3 == 0 {
		t = T
		goto c
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ex == 0 {
		C = T
		goto g
	}
	U = g + 2
	if U&3 == 0 {
		t = U
		goto c
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ey == 0 {
		C = U
		goto g
	}
	ck = 3
	V = g + ck
	if V&ck == 0 {
		t = V
		goto c
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ez == 0 {
		C = V
		goto g
	}
	aT = g + 4
	if aT&3 != 0 {
		C = aT
		goto g
	}
	t = aT
	goto c
Q:
	X = 0
	aW = cy - W
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[51]))))
	if eN != 0 {
		F = X
		goto n
	}
	eO = 0
	aX = *(*int32)(unsafe.Add(a, _consts[50]))
	if aX == eO {
		F = X
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cz == 0 {
		F = X
		goto n
	}
	aY = cz
	aZ = aX + 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eP = Fn7223(m, W, aY, aW)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		goto aC
	}
	cA = aY + aW
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if eQ == 61 {
		goto aD
	}
aC:
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cB != 0 {
		aY = cB
		aZ = aZ + 4
		goto aB
	}
	F = X
n:
	a0 = F
	goto R
aD:
	F = cA + 1
	goto n
S:
	a1 = a0
	goto T
A:
	du = *(*int32)(unsafe.Add(a, _consts[52]))
	if du == 0 {
		goto aE
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(bw)
	*(*int32)(unsafe.Add(a, _consts[39])) = bw
	m.StepsLeft = b - 1
	fU = Fn679(m, du, 1, bw, 137, 11164772)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
aE:
	m.G0 = c + 4368
	m.StepsLeft = b
	return
u:
	fT = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = fT
	goto A
U:
	m.StepsLeft = b - 1
	Fn5416(m, cD)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if Y == 0 {
		goto B
	}
	dd = 0
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	if h == dd {
		ar = dd
		goto aF
	}
	if h&3 == 0 {
		x = h
		goto h
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fD != 0 {
		goto aG
	}
	do = h - h
aH:
	ar = do + 1
aF:
	i = ar + Y
	m.StepsLeft = b - 1
	dp = Fn7241(m, h, i+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[53])) = dp
	if ar != 0 {
		goto aI
	}
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(fI)
aI:
	dq = c + 80
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(dq)))
	if as == 0 {
		goto B
	}
	fJ = 0
	bq = *(*int32)(unsafe.Add(a, _consts[53]))
	if ar == fJ {
		bs = bq
		goto aK
	}
	dr = 8580365
	m.StepsLeft = b - 1
	br = Fn7226(m, bq, i)
	a = m.M
	b = m.StepsLeft
	if i != br {
		goto aL
	}
	m.StepsLeft = b - 1
	fK = Fn7221(m, dr)
	a = m.M
	b = m.StepsLeft
aM:
	fM = *(*int32)(unsafe.Add(a, _consts[53]))
	bs = fM
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	bt = Fn7226(m, bs, i)
	a = m.M
	b = m.StepsLeft
	if i != bt {
		goto aN
	}
	m.StepsLeft = b - 1
	fN = Fn7221(m, ds)
	a = m.M
	b = m.StepsLeft
aO:
	dt = *(*int32)(unsafe.Add(a, _consts[53]))
	fP = *(*int32)(unsafe.Add(a, uint32(as)))
	if fP != 0 {
		goto aP
	}
	bu = 8581385
aQ:
	m.StepsLeft = b - 1
	bv = Fn7226(m, dt, i)
	a = m.M
	b = m.StepsLeft
	if i != bv {
		goto aR
	}
	m.StepsLeft = b - 1
	fQ = Fn7221(m, bu)
	a = m.M
	b = m.StepsLeft
aS:
	dq = as
	goto aJ
X:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eY)
	aa = Z + 1
	goto Y
V:
	Z = cF
	goto W
Z:
	d = o
	goto aa
i:
	a5 = H - d
	goto ac
d:
	cH = v + -5
	cI = v + -4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 4
	cK = cH + cJ
	a3 = cI + cJ
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	cM = -2139062144
	if (16843008-cL|cL)&cM == cM {
		cH = cK
		cI = a3
		goto aT
	}
	cN = cK
	a4 = a3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = 1
	cP = cN + cO
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if e4 != 0 {
		cN = cP
		a4 = a4 + cO
		goto aU
	}
	H = cP
	goto i
ab:
	ab = d + 1
	if ab&3 == 0 {
		v = ab
		goto d
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if e1 == 0 {
		H = ab
		goto i
	}
	ac = d + 2
	if ac&3 == 0 {
		v = ac
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if e2 == 0 {
		H = ac
		goto i
	}
	cG = 3
	ad = d + cG
	if ad&cG == 0 {
		v = ad
		goto d
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if e3 == 0 {
		H = ad
		goto i
	}
	a2 = d + 4
	if a2&3 != 0 {
		H = a2
		goto i
	}
	v = a2
	goto d
ae:
	ae = cS + a6
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	cT = e6 + 9
	m.StepsLeft = b - 1
	e7 = Fn7221(m, cT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn7208(m, cT, 46, e7+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af
	if af == 0 {
		bl = ae
		bm = l
		goto C
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == 0 {
		ai = a9
		aj = ag
		goto r
	}
	if ag != a9&255 {
		ai = a9
		aj = ag
		goto r
	}
	ba = af + 1
	bb = 8468138
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if ah == 0 {
		ai = bc
		aj = ah
		goto r
	}
	cU = 1
	if ah == bc&255 {
		ba = ba + cU
		bb = bb + cU
		goto aV
	}
	ai = bc
	aj = ah
r:
	if aj-ai&255 != 0 {
		bl = ae
		bm = l
		goto C
	}
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = cV
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cV)
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	cW = e8 + 9
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+a5+-1))))
	if e9 != 47 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	fa = Fn536(m, c+112, 4096, 8426928, c)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
aX:
	fe = m.G0
	bd = fe - 16
	m.G0 = bd
	m.StepsLeft = b - 1
	cX = Fn7001(m, c+112, bd+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	cY = -1
	if cX != cY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	cZ = cY
aZ:
	m.G0 = bd + 16
	if cZ != 0 {
		an = l
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if fi&61440 != 32768 {
		an = l
		goto s
	}
	c0 = 8446267
	fj = int32(*(*int8)(unsafe.Add(a, _consts[37])))
	m.StepsLeft = b - 1
	fk = Fn7206(m, 8515888, fj, 4)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		goto a0
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	bg = fl
a1:
	if bg == 0 {
		an = l
		goto s
	}
	m.StepsLeft = b - 1
	Fn317(m, c+40, bg, c+112)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fp = Fn669(m, c+40, 1, 0, 137, 11164772)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp != 0 {
		dc = l
		goto a2
	}
	p = c + 112
	if p&3 == 0 {
		w = p
		goto j
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if fr != 0 {
		goto a3
	}
	bk = p - p
a4:
	m.StepsLeft = b - 1
	fw = Fn5426(m, p, bk)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fw
	m.StepsLeft = b - 1
	Fn132(m, c+80, c+108)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	dc = l + bk + 2
a2:
	m.StepsLeft = b - 1
	Fn326(m, c+40)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	an = dc
s:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	bl = fA + a8<<2
	bm = an
C:
	fB = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	Fn7239(m, fB)
	a = m.M
	b = m.StepsLeft
	a6 = a6 + 4
	a7 = a7 + -1
	a8 = a8 + 1
	l = bm
	goto ad
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 47
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	fc = Fn536(m, c+112, 4096, 8426969, c+16)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto aX
aY:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fh = Fn6992(m, cX, fg, c+4216, ff)
	a = m.M
	b = m.StepsLeft
	cZ = fh
	goto aZ
a0:
	c1 = 0
	m.StepsLeft = b - 1
	fm = Fn7161(m, c0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn7009(m, c+112, fm)
	a = m.M
	b = m.StepsLeft
	if be < c1 {
		bf = c1
		goto D
	}
	m.StepsLeft = b - 1
	c2 = Fn7144(m, be, c0)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		bf = c2
		goto D
	}
	m.StepsLeft = b - 1
	fn = Fn6946(m, be)
	a = m.M
	b = m.StepsLeft
	bf = 0
D:
	bg = bf
	goto a1
k:
	bk = I - p
	goto a4
j:
	c3 = w + -5
	c4 = w + -4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = 4
	c6 = c3 + c5
	bi = c4 + c5
	c7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c8 = -2139062144
	if (16843008-c7|c7)&c8 == c8 {
		c3 = c6
		c4 = bi
		goto a5
	}
	c9 = c6
	bj = bi
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 1
	db = c9 + da
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if fv != 0 {
		c9 = db
		bj = bj + da
		goto a6
	}
	I = db
	goto k
a3:
	ak = c + 113
	if ak&3 == 0 {
		w = ak
		goto j
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fs == 0 {
		I = ak
		goto k
	}
	al = c + 114
	if al&3 == 0 {
		w = al
		goto j
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ft == 0 {
		I = al
		goto k
	}
	am = c + 115
	if am&3 == 0 {
		w = am
		goto j
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fu == 0 {
		I = am
		goto k
	}
	bh = c + 116
	if bh&3 != 0 {
		I = bh
		goto k
	}
	w = bh
	goto j
B:
	m.StepsLeft = b - 1
	Fn134(m, c+80)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto A
l:
	do = J - h
	goto aH
h:
	df = x + -5
	dg = x + -4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 4
	di = df + dh
	bo = dg + dh
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	dk = -2139062144
	if (16843008-dj|dj)&dk == dk {
		df = di
		dg = bo
		goto a7
	}
	dl = di
	bp = bo
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if fH != 0 {
		dl = dn
		bp = bp + dm
		goto a8
	}
	J = dn
	goto l
aG:
	ao = h + 1
	if ao&3 == 0 {
		x = ao
		goto h
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fE == 0 {
		J = ao
		goto l
	}
	ap = h + 2
	if ap&3 == 0 {
		x = ap
		goto h
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if fF == 0 {
		J = ap
		goto l
	}
	de = 3
	aq = h + de
	if aq&de == 0 {
		x = aq
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fG == 0 {
		J = aq
		goto l
	}
	bn = h + 4
	if bn&3 != 0 {
		J = bn
		goto l
	}
	x = bn
	goto h
aL:
	m.StepsLeft = b - 1
	fL = Fn7220(m, bq+br, dr, i-br)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = b - 1
	fO = Fn7220(m, bs+bt, ds, i-bt)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	bu = 8580365
	goto aQ
aR:
	m.StepsLeft = b - 1
	fR = Fn7220(m, dt+bv, bu, i-bv)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dw, c, ax, dx, dy, dz, dA, ay, ah, az, dB, dC, dD, dE, bi, H int32
	var aA, dF, dG, dH, dI, bj, aB, dJ, dK, dL, dM, aC, aD, dN, dO, dP int32
	var dQ, aE, bk, bl, bm, bn, aF, aG, aH, r, i, D, ai, v, bo, bp int32
	var bq, x, br, dR, I, bs, bt, bu, J, K, aI, aJ, aK, aL, aM, dS int32
	var dT, dU, dV, aN, dW, dX, dY, bv, dZ, L, bw, bx, by, bz, E, d0 int32
	var d1, d2, d3, d4, bA, d5, N, bB, bC, d6, O, bD, bE, bF, bG, aO int32
	var bH, bI, bJ, aj, P, d7, bK, bL, aP, bM, bN, bO, ak, bP, d8, Q int32
	var bQ, bR, bS, bT, j, bU, bV, bW, bX, R, d9, S, bY, bZ, ea, T int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, U, aQ, aR, eb, V, b9, ca int32
	var ec, cb, W, cc, cd, ce, cf, X, cg, k, ed, d, ch, ci, cj, ck int32
	var Y, cl, ee, Z, cm, cn, co int32
	var cp, cq, aS, al, am, s, n, o, t, e, cr, cs, ef, ct, eg, cu int64
	var cv, eh, ei, cw, cx, ej, ek, el, em, en, eo, ep, eq, aa, ab, ac int64
	var ad, aT, aU, aV, aW, aX, aY, er, aZ, y, a0, a1, es, et, an, ao int64
	var ap, eu, ev, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ew, cI, cJ int64
	var ex, a2, a3, z, a4, a5, ey, ez, aq, ar, as, eA, eB, cK, at, cL int64
	var cM, eC, cN, eD, cO, cP, eE, eF, cQ, cR, eG, eH, eI, eJ, p, h int64
	var cS, A, B, a6, cT, eK, cU, eL, cV, cW, cX, cY, w, q, a7, cZ int64
	var c0, c1, eM, c2, eN, c3, c4, c5, eO, eP, a8, C, a9, ba, eQ, eR int64
	var au, av, aw, c6, c7, eS, c8, eT, c9, da, eU, db, eV, eW, bb, bc int64
	var bd, be, f, bf, dc, dd, eX, eY, de, df, eZ, e0, e1, e2, dg, dh int64
	var e3, e4, e5, e6, e7, e8, e9, fa, u, l, g, bg, di, dj, dk, fb int64
	var fc, dl, dm, fd, fe, ae, af, ff, fg, fh, fi, dn, do, fj, dp, fk int64
	var dq, dr, fl, fm, ds, dt, fn, fo, fp, fq, F, G int64
	var bh, du, dv, ag float64
	dw = m.G0
	c = dw - 416
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ax == dx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = dy
B:
	ah = 0
	switch ay + -46 {
	case 0:
		bj = ah
		goto m
	default:
		aF = ay
		aG = ah
		aH = ah
		aS = 0
	case 2:
		goto C
	}
n:
	al = 0
	r = aF
	i = ah
	D = aG
	ai = aH
	am = aS
	s = 4611404543450677248
	n = al
	o = al
	t = al
	v = 0
	e = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = r + -48
	if uint32(bo) < 10 {
		bq = r
		goto p
	}
	bp = r | 32
	if r == 46 {
		goto D
	}
	if 5 < uint32(bp+-97) {
		goto q
	}
D:
	if r != 46 {
		bq = bp
		goto p
	}
	if D != 0 {
		goto q
	}
	aI = i
	aJ = 1
	aK = ai
	aT = e
	aU = s
	aV = n
	aW = o
	aX = t
	aL = v
	aY = e
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aM == dS {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM + 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	r = dT
	i = aI
	D = aJ
	ai = aK
	am = aT
	s = aU
	n = aV
	o = aW
	t = aX
	v = aL
	e = aY
	goto o
A:
	m.StepsLeft = b - 1
	dz = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		ay = dz
		goto B
	}
a:
	m.StepsLeft = b
	return
r:
	aF = bl
	aG = bm
	aH = bn
	aS = 0
	goto n
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aB == dJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB + 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = dK
H:
	if aC == 48 {
		goto I
	}
	bl = aC
	bm = 1
	bn = bj
	goto r
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if az == dB {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az + 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bi = dC
K:
	H = bi
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 48 {
		goto L
	}
	if H != 46 {
		goto M
	}
	bj = 1
	goto m
J:
	m.StepsLeft = b - 1
	dD = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bi = dD
	goto K
M:
	bl = H
	bm = 0
	bn = 1
	goto r
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aA != dF {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aA + 1
		dG = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
		H = dG
		goto s
	}
	m.StepsLeft = b - 1
	dH = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	H = dH
	goto s
G:
	m.StepsLeft = b - 1
	dL = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aC = dL
	goto H
I:
	cp = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aD == dN {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD + 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = dO
P:
	cq = cp + -1
	if aE == 48 {
		cp = cq
		goto N
	}
	bk = 1
	aF = aE
	aG = bk
	aH = bk
	aS = cq
	goto n
O:
	m.StepsLeft = b - 1
	dP = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aE = dP
	goto P
q:
	if ai != 0 {
		goto Q
	}
	er = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if er < 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN + -1
	if l5 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN + -2
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN + -3
i:
	bv = c + 96
	dZ = m.G0
	L = dZ - 16
	m.G0 = L
	aZ = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	y = aZ & 4503599627370495
	a0 = int64(uint64(aZ)>>52) & 2047
	if a0 == 0 {
		goto S
	}
	if a0 == 2047 {
		goto T
	}
	an = y << 60
	ao = a0 + 15360
	ap = int64(uint64(y) >> 4)
j:
	*(*int64)(unsafe.Add(a, uint32(bv))) = an
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = ao<<48 | aZ&int64(-9223372036854775807-1) | ap
	m.G0 = L + 16
	eu = *(*int64)(unsafe.Add(a, uint32(c)+104))
	ev = *(*int64)(unsafe.Add(a, uint32(c)+96))
	F = ev
	G = eu
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	m.G0 = c + 416
	m.StepsLeft = b
	return
p:
	if 57 < r {
		goto U
	}
	x = bo
V:
	if 7 < e {
		goto W
	}
	J = x + i<<4
	aa = s
	ab = n
	ac = o
	ad = t
	K = v
c:
	aI = J
	aJ = D
	aK = 1
	aT = am
	aU = aa
	aV = ab
	aW = ac
	aX = ad
	aL = K
	aY = e + 1
	goto E
U:
	x = bq + -87
	goto V
W:
	if 28 < uint64(e) {
		goto X
	}
	br = c + 48
	dR = m.G0
	I = dR - 16
	m.G0 = I
	if x != 0 {
		goto Y
	}
	cr = 0
	cu = cr
	cv = cr
Z:
	*(*int64)(unsafe.Add(a, uint32(br))) = cu
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = cv
	m.G0 = I + 16
	m.StepsLeft = b - 1
	Fn7256(m, c+32, t, s, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	eh = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ei = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn7256(m, c+16, eh, ei, cw, cx)
	a = m.M
	b = m.StepsLeft
	ej = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ek = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn7245(m, c, ej, ek, n, o)
	a = m.M
	b = m.StepsLeft
	el = *(*int64)(unsafe.Add(a, uint32(c)+8))
	em = *(*int64)(unsafe.Add(a, uint32(c)))
	J = i
	aa = cx
	ab = em
	ac = el
	ad = cw
	K = v
	goto c
X:
	if x == 0 {
		J = i
		aa = s
		ab = n
		ac = o
		ad = t
		K = v
		goto c
	}
	if v != 0 {
		J = i
		aa = s
		ab = n
		ac = o
		ad = t
		K = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn7256(m, c+80, t, s, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	en = *(*int64)(unsafe.Add(a, uint32(c)+80))
	eo = *(*int64)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn7245(m, c+64, en, eo, n, o)
	a = m.M
	b = m.StepsLeft
	ep = *(*int64)(unsafe.Add(a, uint32(c)+72))
	eq = *(*int64)(unsafe.Add(a, uint32(c)+64))
	J = i
	aa = s
	ab = eq
	ac = ep
	ad = t
	K = 1
	goto c
Y:
	bs = x >> 31
	bt = x ^ bs - bs
	cs = 0
	bu = base.I32_clz(bt)
	m.StepsLeft = b - 1
	Fn7260(m, I, base.I64_extend_i32_u(bt), cs, bu+81)
	a = m.M
	b = m.StepsLeft
	ef = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if x < 0 {
		goto aa
	}
	ct = cs
ab:
	eg = *(*int64)(unsafe.Add(a, uint32(I)))
	cu = eg
	cv = ef ^ 281474976710656 + base.I64_extend_i32_u(16414-bu)<<48 | ct
	goto Z
aa:
	ct = int64(-9223372036854775807 - 1)
	goto ab
F:
	m.StepsLeft = b - 1
	dU = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	r = dU
	i = aI
	D = aJ
	ai = aK
	am = aT
	s = aU
	n = aV
	o = aW
	t = aX
	v = aL
	e = aY
	goto o
Q:
	if 7 < e {
		E = i
		goto u
	}
	cy = 0
	cz = (cy - e) & 7
	if base.B2i32(cz == cy) == 0 {
		goto ac
	}
	bz = i
	cE = e
ad:
	if uint64(e+-1) < 7 {
		E = bz
		goto u
	}
	cF = cE + -8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = cF + 8
	if cG != 0 {
		cF = cG
		goto ae
	}
	E = 0
u:
	if r&-33 != 80 {
		goto af
	}
	m.StepsLeft = b - 1
	cH = Fn781(m, l1, l5)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if cH != int64(-9223372036854775807-1) {
		a2 = cH
		goto v
	}
	if l5 == 0 {
		goto ag
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < ew {
		goto w
	}
ah:
	a2 = 0
v:
	if E != 0 {
		goto ai
	}
	bA = c + 112
	d5 = m.G0
	N = d5 - 16
	m.G0 = N
	a3 = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	z = a3 & 4503599627370495
	a4 = int64(uint64(a3)>>52) & 2047
	if a4 == 0 {
		goto aj
	}
	if a4 == 2047 {
		goto ak
	}
	aq = z << 60
	ar = a4 + 15360
	as = int64(uint64(z) >> 4)
k:
	*(*int64)(unsafe.Add(a, uint32(bA))) = aq
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = ar<<48 | a3&int64(-9223372036854775807-1) | as
	m.G0 = N + 16
	eA = *(*int64)(unsafe.Add(a, uint32(c)+120))
	eB = *(*int64)(unsafe.Add(a, uint32(c)+112))
	F = eB
	G = eA
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(dW - dX)
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dY
	goto i
R:
	if l5 != 0 {
		goto i
	}
	goto t
S:
	if base.B2i32(y == 0) == 0 {
		goto al
	}
	a1 = 0
	an = a1
	ao = a1
	ap = a1
	goto j
T:
	an = y << 60
	ao = 32767
	ap = int64(uint64(y) >> 4)
	goto j
al:
	bw = base.I32_wrap_i64(base.I64_clz(y))
	m.StepsLeft = b - 1
	Fn7260(m, L, y, 0, bw+49)
	a = m.M
	b = m.StepsLeft
	es = *(*int64)(unsafe.Add(a, uint32(L)+8))
	et = *(*int64)(unsafe.Add(a, uint32(L)))
	an = et
	ao = base.I64_extend_i32_u(15372 - bw)
	ap = es ^ 281474976710656
	goto j
ac:
	bx = i
	cA = e
	cB = cz
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = cA + 1
	by = bx << 4
	cD = cB + -1
	if cD != 0 {
		bx = by
		cA = cC
		cB = cD
		goto am
	}
	bz = by
	cE = cC
	goto ad
w:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d4 + -1
	goto ah
af:
	cJ = 0
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ex < cJ {
		a2 = cJ
		goto v
	}
	goto w
ag:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = cI
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(d1 - d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d3
	F = cI
	G = 0
	goto b
ai:
	if D != 0 {
		goto an
	}
	cK = e
ao:
	at = cK<<2 + a2 + -32
	if at <= base.I64_extend_i32_u(0-l3) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
	bC = c + 160
	d6 = m.G0
	O = d6 - 16
	m.G0 = O
	if l4 != 0 {
		goto aq
	}
	cL = 0
	cO = cL
	cP = cL
ar:
	*(*int64)(unsafe.Add(a, uint32(bC))) = cO
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = cP
	m.G0 = O + 16
	eE = *(*int64)(unsafe.Add(a, uint32(c)+160))
	eF = *(*int64)(unsafe.Add(a, uint32(c)+168))
	cQ = -1
	cR = 9223090561878065151
	m.StepsLeft = b - 1
	Fn7256(m, c+144, eE, eF, cQ, cR)
	a = m.M
	b = m.StepsLeft
	eG = *(*int64)(unsafe.Add(a, uint32(c)+144))
	eH = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn7256(m, c+128, eG, eH, cQ, cR)
	a = m.M
	b = m.StepsLeft
	eI = *(*int64)(unsafe.Add(a, uint32(c)+136))
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+128))
	F = eJ
	G = eI
	goto b
aj:
	if base.B2i32(z == 0) == 0 {
		goto as
	}
	a5 = 0
	aq = a5
	ar = a5
	as = a5
	goto k
ak:
	aq = z << 60
	ar = 32767
	as = int64(uint64(z) >> 4)
	goto k
as:
	bB = base.I32_wrap_i64(base.I64_clz(z))
	m.StepsLeft = b - 1
	Fn7260(m, N, z, 0, bB+49)
	a = m.M
	b = m.StepsLeft
	ey = *(*int64)(unsafe.Add(a, uint32(N)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(N)))
	aq = ez
	ar = base.I64_extend_i32_u(15372 - bB)
	as = ey ^ 281474976710656
	goto k
ap:
	if at < base.I64_extend_i32_s(l3+-226) {
		goto at
	}
	if E < 0 {
		aP = E
		w = n
		q = o
		a7 = at
		goto au
	}
	bG = E
	p = n
	h = o
	cS = at
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	m.StepsLeft = b - 1
	Fn7245(m, c+400, p, h, A, -4611967493404098560)
	a = m.M
	b = m.StepsLeft
	B = 4611123068473966592
	aO = -1
	a6 = h & 9223372036854775807
	cT = 9223090561878065152
	if a6 == cT {
		goto aw
	}
	bH = base.B2i32(uint64(cT) < uint64(a6))
ax:
	if bH != 0 {
		aj = aO
		goto d
	}
	if base.B2i32(A|p|(4611123068473966592|a6) == 0) == 0 {
		goto ay
	}
	P = 0
x:
	eK = *(*int64)(unsafe.Add(a, uint32(c)+400))
	d7 = base.B2i32(-1 < P)
	if -1 < P {
		goto az
	}
	cU = p
aA:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+408))
	if -1 < P {
		goto aB
	}
	cV = h
aC:
	m.StepsLeft = b - 1
	Fn7245(m, c+384, p, h, cU, cV)
	a = m.M
	b = m.StepsLeft
	bK = bG << 1
	bL = bK | d7
	cW = cS + -1
	cX = *(*int64)(unsafe.Add(a, uint32(c)+392))
	cY = *(*int64)(unsafe.Add(a, uint32(c)+384))
	if -1 < bK {
		bG = bL
		p = cY
		h = cX
		cS = cW
		goto av
	}
	aP = bL
	w = cY
	q = cX
	a7 = cW
au:
	cZ = a7 + base.I64_extend_i32_u(32-l3)
	bM = base.I32_wrap_i64(cZ)
	bN = 0
	if bN < bM {
		goto aD
	}
	bO = bN
aE:
	if cZ < base.I64_extend_i32_u(l2) {
		goto aF
	}
	ak = l2
aG:
	if uint32(ak) < 113 {
		goto aH
	}
	bP = c + 368
	d8 = m.G0
	Q = d8 - 16
	m.G0 = Q
	if l4 != 0 {
		goto aI
	}
	c0 = 0
	c3 = c0
	c4 = c0
aJ:
	*(*int64)(unsafe.Add(a, uint32(bP))) = c3
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = c4
	m.G0 = Q + 16
	c5 = 0
	eO = *(*int64)(unsafe.Add(a, uint32(c)+376))
	eP = *(*int64)(unsafe.Add(a, uint32(c)+368))
	bb = c5
	bc = eO
	bd = eP
	be = c5
aK:
	b3 = c + 320
	b4 = 1
	f = 0
	bf = q & 9223372036854775807
	dc = 9223090561878065152
	if bf == dc {
		goto aL
	}
	b5 = base.B2i32(uint64(dc) < uint64(bf))
aM:
	if b5 != 0 {
		b8 = b4
		goto y
	}
	if base.B2i32(f|w|(0|bf) == 0) == 0 {
		goto aN
	}
	U = 0
e:
	aQ = base.B2i32(aP&b4 == 0) & (base.B2i32(uint32(ak) < 32) & base.B2i32(U != 0))
	aR = aP | aQ
	eb = m.G0
	V = eb - 16
	m.G0 = V
	if aR != 0 {
		goto aO
	}
	dd = 0
	de = dd
	df = dd
aP:
	*(*int64)(unsafe.Add(a, uint32(b3))) = de
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = df
	m.G0 = V + 16
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+320))
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	Fn7256(m, c+304, bd, bc, eZ, e0)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn7245(m, c+272, e1, e2, bb, be)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto aQ
	}
	dg = w
aR:
	if aQ != 0 {
		goto aS
	}
	dh = q
aT:
	m.StepsLeft = b - 1
	Fn7256(m, c+288, bd, bc, dg, dh)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	Fn7245(m, c+256, e3, e4, e5, e6)
	a = m.M
	b = m.StepsLeft
	ca = c + 240
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	ec = m.G0
	cb = 16
	W = ec - cb
	m.G0 = W
	m.StepsLeft = b - 1
	Fn7245(m, W, e7, e8, bb, be^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	e9 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = fa
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = e9
	m.G0 = W + cb
	u = *(*int64)(unsafe.Add(a, uint32(c)+240))
	l = *(*int64)(unsafe.Add(a, uint32(c)+248))
	g = 0
	bg = l & 9223372036854775807
	di = 9223090561878065152
	if bg == di {
		goto aU
	}
	cc = base.B2i32(uint64(di) < uint64(bg))
aV:
	if cc != 0 {
		cf = 1
		goto z
	}
	if base.B2i32(g|u|(0|bg) == 0) == 0 {
		goto aW
	}
	X = 0
f:
	if X != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
aX:
	cg = c + 224
	k = base.I32_wrap_i64(a7)
	ed = m.G0
	d = ed - 80
	m.G0 = d
	if k < 16384 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn7256(m, d+32, u, l, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	dj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	dk = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if 32767 <= uint32(k) {
		goto aZ
	}
	ae = dk
	af = dj
	Y = k + -16383
g:
	m.StepsLeft = b - 1
	Fn7256(m, d, ae, af, 0, base.I64_extend_i32_u(Y+16383)<<48)
	a = m.M
	b = m.StepsLeft
	ff = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = fg
	m.G0 = d + 80
	fh = *(*int64)(unsafe.Add(a, uint32(c)+232))
	fi = *(*int64)(unsafe.Add(a, uint32(c)+224))
	F = fi
	G = fh
	goto b
an:
	cK = am
	goto ao
aq:
	bD = l4 >> 31
	bE = l4 ^ bD - bD
	cM = 0
	bF = base.I32_clz(bE)
	m.StepsLeft = b - 1
	Fn7260(m, O, base.I64_extend_i32_u(bE), cM, bF+81)
	a = m.M
	b = m.StepsLeft
	eC = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if l4 < 0 {
		goto a0
	}
	cN = cM
a1:
	eD = *(*int64)(unsafe.Add(a, uint32(O)))
	cO = eD
	cP = eC ^ 281474976710656 + base.I64_extend_i32_u(16414-bF)<<48 | cN
	goto ar
a0:
	cN = int64(-9223372036854775807 - 1)
	goto a1
at:
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
	cl = c + 208
	ee = m.G0
	Z = ee - 16
	m.G0 = Z
	if l4 != 0 {
		goto a2
	}
	dn = 0
	dq = dn
	dr = dn
a3:
	*(*int64)(unsafe.Add(a, uint32(cl))) = dq
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = dr
	m.G0 = Z + 16
	fl = *(*int64)(unsafe.Add(a, uint32(c)+208))
	fm = *(*int64)(unsafe.Add(a, uint32(c)+216))
	ds = 0
	dt = 281474976710656
	m.StepsLeft = b - 1
	Fn7256(m, c+192, fl, fm, ds, dt)
	a = m.M
	b = m.StepsLeft
	fn = *(*int64)(unsafe.Add(a, uint32(c)+192))
	fo = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn7256(m, c+176, fn, fo, ds, dt)
	a = m.M
	b = m.StepsLeft
	fp = *(*int64)(unsafe.Add(a, uint32(c)+184))
	fq = *(*int64)(unsafe.Add(a, uint32(c)+176))
	F = fq
	G = fp
	goto b
d:
	P = aj
	goto x
aw:
	bH = base.B2i32(p != A)
	goto ax
ay:
	if B&h < 0 {
		goto a4
	}
	if h == B {
		goto a5
	}
	bI = base.B2i32(h < B)
a6:
	if bI != 0 {
		aj = aO
		goto d
	}
	P = base.B2i32(p^A|(h^B) != 0)
	goto x
a4:
	if h == B {
		goto a7
	}
	bJ = base.B2i32(B < h)
a8:
	if bJ != 0 {
		aj = aO
		goto d
	}
	aj = base.B2i32(p^A|(h^B) != 0)
	goto d
a5:
	bI = base.B2i32(uint64(p) < uint64(A))
	goto a6
a7:
	bJ = base.B2i32(uint64(A) < uint64(p))
	goto a8
az:
	cU = eK
	goto aA
aB:
	cV = eL
	goto aC
aH:
	bT = c + 352
	bh = float64(1)
	j = 144 - ak
	if j < 1024 {
		goto a9
	}
	du = base.F64_mul(bh, float64(8.98846567431158e+307))
	if 2047 <= uint32(j) {
		goto ba
	}
	ag = du
	R = j + -1023
h:
	d9 = m.G0
	S = d9 - 16
	m.G0 = S
	a8 = base.I64_reinterpret_f64(base.F64_mul(ag, base.F64_reinterpret_i64(base.I64_extend_i32_u(R+1023)<<52)))
	C = a8 & 4503599627370495
	a9 = int64(uint64(a8)>>52) & 2047
	if a9 == 0 {
		goto bb
	}
	if a9 == 2047 {
		goto bc
	}
	au = C << 60
	av = a9 + 15360
	aw = int64(uint64(C) >> 4)
l:
	*(*int64)(unsafe.Add(a, uint32(bT))) = au
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = av<<48 | a8&int64(-9223372036854775807-1) | aw
	m.G0 = S + 16
	bZ = c + 336
	ea = m.G0
	T = ea - 16
	m.G0 = T
	if l4 != 0 {
		goto bd
	}
	c6 = 0
	c9 = c6
	da = c6
be:
	*(*int64)(unsafe.Add(a, uint32(bZ))) = c9
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = da
	m.G0 = T + 16
	eU = *(*int64)(unsafe.Add(a, uint32(c)+360))
	db = *(*int64)(unsafe.Add(a, uint32(c)+344))
	eV = *(*int64)(unsafe.Add(a, uint32(c)+336))
	eW = *(*int64)(unsafe.Add(a, uint32(c)+352))
	bb = eW
	bc = db
	bd = eV
	be = eU&9223372036854775807 | db&int64(-9223372036854775807-1)
	goto aK
aD:
	bO = bM
	goto aE
aF:
	ak = bO
	goto aG
aI:
	bQ = l4 >> 31
	bR = l4 ^ bQ - bQ
	c1 = 0
	bS = base.I32_clz(bR)
	m.StepsLeft = b - 1
	Fn7260(m, Q, base.I64_extend_i32_u(bR), c1, bS+81)
	a = m.M
	b = m.StepsLeft
	eM = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if l4 < 0 {
		goto bf
	}
	c2 = c1
bg:
	eN = *(*int64)(unsafe.Add(a, uint32(Q)))
	c3 = eN
	c4 = eM ^ 281474976710656 + base.I64_extend_i32_u(16414-bS)<<48 | c2
	goto aJ
bf:
	c2 = int64(-9223372036854775807 - 1)
	goto bg
a9:
	if -1023 < j {
		ag = bh
		R = j
		goto h
	}
	dv = base.F64_mul(bh, float64(2.004168360008973e-292))
	if uint32(j) <= 4294965304 {
		goto bh
	}
	ag = dv
	R = j + 969
	goto h
ba:
	bU = 3069
	if uint32(j) < uint32(bU) {
		goto bi
	}
	bV = bU
bj:
	ag = base.F64_mul(du, float64(8.98846567431158e+307))
	R = bV + -2046
	goto h
bi:
	bV = j
	goto bj
bh:
	bW = -2960
	if uint32(bW) < uint32(j) {
		goto bk
	}
	bX = bW
bl:
	ag = base.F64_mul(dv, float64(2.004168360008973e-292))
	R = bX + 1938
	goto h
bk:
	bX = j
	goto bl
bb:
	if base.B2i32(C == 0) == 0 {
		goto bm
	}
	ba = 0
	au = ba
	av = ba
	aw = ba
	goto l
bc:
	au = C << 60
	av = 32767
	aw = int64(uint64(C) >> 4)
	goto l
bm:
	bY = base.I32_wrap_i64(base.I64_clz(C))
	m.StepsLeft = b - 1
	Fn7260(m, S, C, 0, bY+49)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int64)(unsafe.Add(a, uint32(S)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(S)))
	au = eR
	av = base.I64_extend_i32_u(15372 - bY)
	aw = eQ ^ 281474976710656
	goto l
bd:
	b0 = l4 >> 31
	b1 = l4 ^ b0 - b0
	c7 = 0
	b2 = base.I32_clz(b1)
	m.StepsLeft = b - 1
	Fn7260(m, T, base.I64_extend_i32_u(b1), c7, b2+81)
	a = m.M
	b = m.StepsLeft
	eS = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if l4 < 0 {
		goto bn
	}
	c8 = c7
bo:
	eT = *(*int64)(unsafe.Add(a, uint32(T)))
	c9 = eT
	da = eS ^ 281474976710656 + base.I64_extend_i32_u(16414-b2)<<48 | c8
	goto be
bn:
	c8 = int64(-9223372036854775807 - 1)
	goto bo
y:
	U = b8
	goto e
aL:
	b5 = base.B2i32(w != f)
	goto aM
aN:
	if f&q < 0 {
		goto bp
	}
	if q == f {
		goto bq
	}
	b6 = base.B2i32(q < f)
br:
	if b6 == 0 {
		goto bs
	}
	U = -1
	goto e
bp:
	if q == f {
		goto bt
	}
	b7 = base.B2i32(f < q)
bu:
	if b7 == 0 {
		goto bv
	}
	U = -1
	goto e
bs:
	U = base.B2i32(w^f|(q^f) != 0)
	goto e
bq:
	b6 = base.B2i32(uint64(w) < uint64(f))
	goto br
bv:
	b8 = base.B2i32(w^f|(q^f) != 0)
	goto y
bt:
	b7 = base.B2i32(uint64(f) < uint64(w))
	goto bu
aO:
	b9 = base.I32_clz(aR)
	m.StepsLeft = b - 1
	Fn7260(m, V, base.I64_extend_i32_u(aR), 0, 112-(b9^31))
	a = m.M
	b = m.StepsLeft
	eX = *(*int64)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(V)))
	de = eY
	df = eX ^ 281474976710656 + base.I64_extend_i32_u(16414-b9)<<48
	goto aP
aQ:
	dg = 0
	goto aR
aS:
	dh = 0
	goto aT
z:
	X = cf
	goto f
aU:
	cc = base.B2i32(u != g)
	goto aV
aW:
	if g&l < 0 {
		goto bw
	}
	if l == g {
		goto bx
	}
	cd = base.B2i32(l < g)
by:
	if cd == 0 {
		goto bz
	}
	X = -1
	goto f
bw:
	if l == g {
		goto bA
	}
	ce = base.B2i32(g < l)
bB:
	if ce == 0 {
		goto bC
	}
	X = -1
	goto f
bz:
	X = base.B2i32(u^g|(l^g) != 0)
	goto f
bx:
	cd = base.B2i32(uint64(u) < uint64(g))
	goto by
bC:
	cf = base.B2i32(u^g|(l^g) != 0)
	goto z
bA:
	ce = base.B2i32(uint64(g) < uint64(u))
	goto bB
aY:
	if -16383 < k {
		ae = u
		af = l
		Y = k
		goto g
	}
	m.StepsLeft = b - 1
	Fn7256(m, d+64, u, l, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	dl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	dm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if uint32(k) <= 4294934644 {
		goto bD
	}
	ae = dm
	af = dl
	Y = k + 16269
	goto g
aZ:
	m.StepsLeft = b - 1
	Fn7256(m, d+16, dk, dj, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	ch = 49149
	if uint32(k) < uint32(ch) {
		goto bE
	}
	ci = ch
bF:
	fb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ae = fc
	af = fb
	Y = ci + -32766
	goto g
bE:
	ci = k
	goto bF
bD:
	m.StepsLeft = b - 1
	Fn7256(m, d+48, dm, dl, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	cj = -48920
	if uint32(cj) < uint32(k) {
		goto bG
	}
	ck = cj
bH:
	fd = *(*int64)(unsafe.Add(a, uint32(d)+56))
	fe = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ae = fe
	af = fd
	Y = ck + 32538
	goto g
bG:
	ck = k
	goto bH
a2:
	cm = l4 >> 31
	cn = l4 ^ cm - cm
	do = 0
	co = base.I32_clz(cn)
	m.StepsLeft = b - 1
	Fn7260(m, Z, base.I64_extend_i32_u(cn), do, co+81)
	a = m.M
	b = m.StepsLeft
	fj = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if l4 < 0 {
		goto bI
	}
	dp = do
bJ:
	fk = *(*int64)(unsafe.Add(a, uint32(Z)))
	dq = fk
	dr = fj ^ 281474976710656 + base.I64_extend_i32_u(16414-co)<<48 | dp
	goto a3
bI:
	dp = int64(-9223372036854775807 - 1)
	goto bJ
}
func Fn829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, aH, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aI int32
	var cN, aJ, cO, aK, cP, aL, R, S, aM, i, e, E, aN, o, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, s, cY, aO, T, cZ, aP, U, c0, aQ, V int32
	var c1, aR, W, c2, aS, X, c3, aT, aU, c4, Y, aV, c5, aW, aX, J int32
	var c6, Z, c7, c8, aY, aZ, a0, c9, da, a1, db, t, dc, a2, a3, a4 int32
	var dd, a5, de, n, df, aa, dg, dh, a6, ab, ac, j, f, F, a7, p int32
	var di, dj, dk, dl, dm, dn, do, dp, u, dq, a8, ad, dr, a9, ae, ds int32
	var ba, af, dt, bb, ag, du, bc, ah, dv, bd, be, dw, ai, bf, dx, bg int32
	var bh, K, dy, aj, dz, dA, bi, bj, bk, dB, dC, bl, dD, v, dE, ak int32
	var bm, dF, bn, dG, dH, dI, bo, dJ, bp, al, am, bq, k, g, G, br int32
	var q, dK, dL, dM, dN, dO, dP, dQ, dR, w, dS, bs, an, dT, bt, ao int32
	var dU, bu, ap, dV, bv, aq, dW, bw, ar, dX, bx, by, dY, as, bz, dZ int32
	var bA, bB, L, d0, at, d1, d2, bC, bD, bE, d3, d4, bF, d5, x, d6 int32
	var bG, bH, d7, bI, d8, d, d9, au, ea, eb, ec, bJ, av, aw, l, h int32
	var H, bK, r, ed, ee, ef, eg, eh, ei, ej, ek, y, el, bL, ax, em int32
	var bM, ay, en, bN, az, eo, bO, aA, ep, bP, aB, eq, bQ, bR, er, aC int32
	var bS, es, bT, bU, N, et, aD, eu, ev, bV, bW, bX, ew, ex, bY, ey int32
	var z, ez, O, bZ, eA, b0, eB, eC, eD, b1, eE, eF, eG, b2, A, eH int32
	var b3, b4, b5, eI, b6, eJ, I, eK, aE, b7, eL, eM, eN, B, eO, b8 int32
	var b9, eP, ca, eQ, c, eR, aF, cb, eS, eT, eU, C, eV, P, cc, eW int32
	var cd, eX, eY, eZ, ce, e0, e1, e2, cf, D, e3, aG, cg, e4, ch, e5 int32
	var e6, e7, ci, e8, Q int32
	var e9, fa, fb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cj, cm, co, cq, cs, cu, cw, cy, cA, cD, cF, cH, cJ, cL
	m.StepsLeft = b - 1
	cj = Fn176(m, 9188480, l1, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn830(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cm = Fn240(m, 8527487, 9, 8525559, 1, l1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	co = Fn240(m, 8532212, 11, 8522075, 1, l1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn240(m, 8554340, 12, 8526397, 1, l1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn240(m, 8533383, 21, 8525573, 1, l1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn240(m, 8553897, 11, 8526737, 1, l1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cw = Fn240(m, 8554979, 11, 8522058, 1, l1)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cy = Fn240(m, 8552200, 12, 8526737, 1, l1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn240(m, 8553323, 12, 8526754, 1, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn240(m, 8554289, 12, 8520123, 5, l1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cD = Fn240(m, 8553909, 12, 8526754, 1, l1)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cF = Fn240(m, 8550562, 12, 8525559, 1, l1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cH = Fn240(m, 8533361, 21, 8525529, 1, l1)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cJ = Fn240(m, 8522363, 8, 8526754, 1, l1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn240(m, 8533968, 8, 8525559, 1, l1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn238(m, 8525722, 22, 0, 5, l1)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn238(m, 8529860, 19, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn238(m, 8532051, 19, 2, 5, l1)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[56]))
	R = 8485879
	S = 8
	aM = 0
	i = 5381
	e = aM
	E = aM
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = S + E
	if uint32(aN) < 8 {
		goto E
	}
	o = 33
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))))
	i = (((((((i*o+cQ)*o+cR)*o+cS)*o+cT)*o+cU)*o+cV)*o+cW)*o + cX
	e = e + 8
	E = E + -8
	goto D
a:
	m.StepsLeft = b
	return 0
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[65]))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+312))
	a1 = 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	m.StepsLeft = b - 1
	t = Fn222(m, aZ+32, da, a1, base.B2i32(db != a1), a0, a0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+332))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = a3
	a4 = 6
	dd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if dd&64 != 0 {
		goto G
	}
	a5 = 262
H:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = a5
	de = *(*int32)(unsafe.Add(a, uint32(a2)+316))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = de
	m.StepsLeft = b - 1
	n = Fn5420(m, 56)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	base.MemoryCopy(m, n+16, int32(8511413), int32(39))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+55)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = n
	dg = *(*int32)(unsafe.Add(a, _consts[65]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+108))
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = dh
	a6 = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = 8485877
	ac = 10
	j = 5381
	f = aa
	F = aa
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ac + F
	if uint32(a7) < 8 {
		goto J
	}
	p = 33
	di = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
	dj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))))
	dk = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	dl = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))))
	dn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	do = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))))
	dp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))))
	j = (((((((j*p+di)*p+dj)*p+dk)*p+dl)*p+dm)*p+dn)*p+do)*p + dp
	f = f + 8
	F = F + -8
	goto I
E:
	s = R - E
	switch aN {
	default:
		Y = i
	case 1:
		goto K
	case 2:
		aS = i
		X = s
		goto f
	case 3:
		goto L
	case 4:
		aQ = i
		V = s
		goto g
	case 5:
		goto M
	case 6:
		aO = i
		T = s
		goto h
	case 7:
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aW = aV + (c5|Y)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != -1 {
		goto Q
	}
	aY = 0
R:
	goto F
i:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	Y = aT*33 + c4
	goto O
f:
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aT = aS*33 + c3
	aU = X + 1
	goto i
j:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aS = aR*33 + c2
	X = W + 1
	goto f
g:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aR = aQ*33 + c1
	W = V + 1
	goto j
k:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aQ = aP*33 + c0
	V = U + 1
	goto g
h:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aP = aO*33 + cZ
	U = T + 1
	goto k
N:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	aO = i*33 + cY
	T = R - E + 1
	goto h
K:
	aT = i
	aU = s
	goto i
L:
	aR = i
	W = s
	goto j
M:
	aP = i
	U = s
	goto k
Q:
	J = aV + aX
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c6 != Y|-2147483648 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if Z == 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if c7 != S {
		goto b
	}
	m.StepsLeft = b - 1
	c8 = Fn7207(m, Z+16, R, S)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		aY = J
		goto R
	}
b:
	aW = J + 12
	goto P
G:
	a5 = a4
	goto H
S:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = 0
	dB = *(*int32)(unsafe.Add(a, _consts[65]))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+312))
	bl = 2
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	m.StepsLeft = b - 1
	v = Fn222(m, bj+32, dC, bl, base.B2i32(dD != bl), bk, bk)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+332))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bm
	dF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if dF&64 != 0 {
		goto T
	}
	bn = 262
U:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bn
	dG = *(*int32)(unsafe.Add(a, uint32(ak)+316))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = dG
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = n
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dH&64 != 0 {
		bo = 6
		goto V
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dI + 1
	bo = 262
V:
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = bo
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = dJ
	bp = *(*int32)(unsafe.Add(a, _consts[56]))
	al = 8481815
	am = 12
	bq = 0
	k = 5381
	g = bq
	G = bq
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = am + G
	if uint32(br) < 8 {
		goto X
	}
	q = 33
	dK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[69]))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))))
	dN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))))
	dR = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))))
	k = (((((((k*q+dK)*q+dL)*q+dM)*q+dN)*q+dO)*q+dP)*q+dQ)*q + dR
	g = g + 8
	G = G + -8
	goto W
J:
	u = ab - F
	switch a7 {
	default:
		ai = j
	case 1:
		goto Y
	case 2:
		bc = j
		ah = u
		goto l
	case 3:
		goto Z
	case 4:
		ba = j
		af = u
		goto m
	case 5:
		goto aa
	case 6:
		a8 = j
		ad = u
		goto n
	case 7:
		goto ab
	}
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bg = bf + (dx|ai)<<2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != -1 {
		goto ae
	}
	bi = 0
af:
	goto S
o:
	dw = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	ai = bd*33 + dw
	goto ac
l:
	dv = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bd = bc*33 + dv
	be = ah + 1
	goto o
p:
	du = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bc = bb*33 + du
	ah = ag + 1
	goto l
m:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bb = ba*33 + dt
	ag = af + 1
	goto p
q:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	ba = a9*33 + ds
	af = ae + 1
	goto m
n:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a9 = a8*33 + dr
	ae = ad + 1
	goto q
ab:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
	a8 = j*33 + dq
	ad = ab - F + 1
	goto n
Y:
	bd = j
	be = u
	goto o
Z:
	bb = j
	ag = u
	goto p
aa:
	a9 = j
	ae = u
	goto q
ae:
	K = bf + bh
	dy = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dy != ai|-2147483648 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aj == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if dz != ac {
		goto c
	}
	m.StepsLeft = b - 1
	dA = Fn7207(m, aj+16, ab, ac)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		bi = K
		goto af
	}
c:
	bg = K + 12
	goto ad
T:
	bn = 6
	goto U
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[65]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+312))
	bF = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	m.StepsLeft = b - 1
	x = Fn222(m, bD+32, d4, bF, base.B2i32(d5 != bF), bE, bE)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[65]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+332))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = bH
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if d7&64 != 0 {
		goto ah
	}
	bI = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bI
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)+316))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = d8
	m.StepsLeft = b - 1
	d = Fn5420(m, 48)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(au)
	e9 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fb
	ea = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d)+39)) = ea
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = 262
	eb = *(*int32)(unsafe.Add(a, _consts[65]))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+108))
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = ec
	bJ = *(*int32)(unsafe.Add(a, _consts[56]))
	av = 8407097
	aw = 11
	l = 5381
	h = au
	H = au
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = aw + H
	if uint32(bK) < 8 {
		goto ak
	}
	r = 33
	ed = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))))
	ei = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))))
	l = (((((((l*r+ed)*r+ee)*r+ef)*r+eg)*r+eh)*r+ei)*r+ej)*r + ek
	h = h + 8
	H = H + -8
	goto aj
X:
	w = al - G
	switch br {
	default:
		as = k
	case 1:
		goto al
	case 2:
		bw = k
		ar = w
		goto r
	case 3:
		goto am
	case 4:
		bu = k
		ap = w
		goto s
	case 5:
		goto an
	case 6:
		bs = k
		an = w
		goto t
	case 7:
		goto ao
	}
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bA = bz + (dZ|as)<<2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != -1 {
		goto ar
	}
	bC = 0
as:
	goto ag
u:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	as = bx*33 + dY
	goto ap
r:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bx = bw*33 + dX
	by = ar + 1
	goto u
v:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bw = bv*33 + dW
	ar = aq + 1
	goto r
s:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bv = bu*33 + dV
	aq = ap + 1
	goto v
w:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bu = bt*33 + dU
	ap = ao + 1
	goto s
t:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bt = bs*33 + dT
	ao = an + 1
	goto w
ao:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))))
	bs = k*33 + dS
	an = al - G + 1
	goto t
al:
	bx = k
	by = w
	goto u
am:
	bv = k
	aq = w
	goto v
an:
	bt = k
	ao = w
	goto w
ar:
	L = bz + bB
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if d0 != as|-2147483648 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if at == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if d1 != am {
		goto d
	}
	m.StepsLeft = b - 1
	d2 = Fn7207(m, at+16, al, am)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		bC = L
		goto as
	}
d:
	bA = L + 12
	goto aq
ah:
	bI = 6
	goto ai
at:
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = 0
	ew = *(*int32)(unsafe.Add(a, _consts[65]))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+312))
	bY = 2
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	m.StepsLeft = b - 1
	z = Fn222(m, bW+32, ex, bY, base.B2i32(ey != bY), bX, bX)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+332))
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = bZ
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if eA&64 != 0 {
		goto au
	}
	b0 = 262
av:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = b0
	eB = *(*int32)(unsafe.Add(a, uint32(O)+316))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = eB
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = d
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eC&64 != 0 {
		b1 = a4
		goto aw
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eD + 1
	b1 = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = b1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+108))
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+312))
	eG = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	b2 = 0
	m.StepsLeft = b - 1
	A = Fn222(m, aH+24, eF, 2, base.B2i32(eG&-256 != 2147483392), b2, b2)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[65]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+348))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = b4
	b5 = 6
	eI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if eI&64 != 0 {
		goto ax
	}
	b6 = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = b6
	eJ = *(*int32)(unsafe.Add(a, uint32(b3)+316))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = eJ
	m.StepsLeft = b - 1
	I = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 283467841536
	*(*int64)(unsafe.Add(a, uint32(I))) = 644245094401
	base.MemoryCopy(m, I+16, int32(8521273), int32(66))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+82)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = I
	b7 = *(*int32)(unsafe.Add(a, _consts[65]))
	eL = *(*int32)(unsafe.Add(a, uint32(b7)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(b7)+312))
	eN = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.StepsLeft = b - 1
	B = Fn222(m, aI+24, eM, 2, base.B2i32(eN&-256 != 2147483392), aE, aE)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[65]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+344))
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = b9
	eP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if eP&64 != 0 {
		goto az
	}
	ca = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = ca
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)+316))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = eQ
	m.StepsLeft = b - 1
	c = Fn5420(m, 80)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 249108103168
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	base.MemoryCopy(m, c+16, int32(8554402), int32(58))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = c
	cb = *(*int32)(unsafe.Add(a, _consts[65]))
	eS = *(*int32)(unsafe.Add(a, uint32(cb)+108))
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cb)+312))
	eU = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.StepsLeft = b - 1
	C = Fn222(m, aJ+24, eT, 2, base.B2i32(eU&-256 != 2147483392), aF, aF)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+344))
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = cc
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if eW&64 != 0 {
		goto aB
	}
	cd = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = cd
	eX = *(*int32)(unsafe.Add(a, uint32(P)+316))
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = eX
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = c
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if eY&64 != 0 {
		ce = 6
		goto aD
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ + 1
	ce = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = ce
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+108))
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)+312))
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	cf = 0
	m.StepsLeft = b - 1
	D = Fn222(m, aK+24, e1, 2, base.B2i32(e2&-256 != 2147483392), cf, cf)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+344))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cg
	e4 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if e4&64 != 0 {
		goto aE
	}
	ch = 262
aF:
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = ch
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+316))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = e5
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = c
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if e6&64 != 0 {
		ci = b5
		goto aG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
	ci = 262
aG:
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = ci
	e8 = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = e8
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = Q
	*(*int32)(unsafe.Add(a, _consts[89])) = Q
	*(*int32)(unsafe.Add(a, _consts[90])) = Q
	m.StepsLeft = b
	return Q
ak:
	y = av - H
	switch bK {
	default:
		aC = l
	case 1:
		goto aH
	case 2:
		bP = l
		aB = y
		goto x
	case 3:
		goto aI
	case 4:
		bN = l
		az = y
		goto y
	case 5:
		goto aJ
	case 6:
		bL = l
		ax = y
		goto z
	case 7:
		goto aK
	}
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	es = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bT = bS + (es|aC)<<2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != -1 {
		goto aN
	}
	bV = 0
aO:
	goto at
A:
	er = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	aC = bQ*33 + er
	goto aL
x:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bQ = bP*33 + eq
	bR = aB + 1
	goto A
B:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bP = bO*33 + ep
	aB = aA + 1
	goto x
y:
	eo = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bO = bN*33 + eo
	aA = az + 1
	goto B
C:
	en = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bN = bM*33 + en
	az = ay + 1
	goto y
z:
	em = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bM = bL*33 + em
	ay = ax + 1
	goto C
aK:
	el = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	bL = l*33 + el
	ax = av - H + 1
	goto z
aH:
	bQ = l
	bR = y
	goto A
aI:
	bO = l
	aA = y
	goto B
aJ:
	bM = l
	ay = y
	goto C
aN:
	N = bS + bU
	et = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if et != aC|-2147483648 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aD == 0 {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if eu != aw {
		goto e
	}
	m.StepsLeft = b - 1
	ev = Fn7207(m, aD+16, av, aw)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		bV = N
		goto aO
	}
e:
	bT = N + 12
	goto aM
au:
	b0 = 6
	goto av
ax:
	b6 = b5
	goto ay
az:
	ca = 6
	goto aA
aB:
	cd = 6
	goto aC
aE:
	ch = 6
	goto aF
}
func Fn1421(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bw, d, J, au, av, bx, aw, R, by, bz, ax, bA, bB, S, ay int32
	var T, bC, bD, az, bE, bF, U, bG, aA, aB, bH, bI, aC, aD, V, W int32
	var bJ, aE, aF, aG, bK, bL, c, j, aH, i, bM, bN, aI, X, bO, r int32
	var bP, Y, Z, aa, aJ, bQ, aK, k, o, s, aL, ab, aM, aN, t, u int32
	var bR, ac, K, bS, aO, bT, bU, aP, L, bV, aQ, aR, aS, aT, N, e int32
	var f, ad, p, ae, g, h, af, ag, ah, bW, bX, D, bY, bZ, E, b0 int32
	var b1, F, b2, aU, b3, aV, aW, b4, b5, aX, aY, aZ, b6, b7, a0, v int32
	var n, a1, a2, G, ai, a3, b8, aj, a4, ak, w, al, H, a5, a6, a7 int32
	var a8, O, P, a9, ba, b9, bb, am, l, Q, bc, bd, ca, cb, be, bf int32
	var bg, an, bh, bi, ao, bj, q, bk, cc, cd, ce, I, cf, cg, x, ch int32
	var bl, bm, ci, cj, ap, bn, bo, bp, y, z, A, B, C, bq, br, aq int32
	var ar, as, bs, bt, bu, bv, ck int32
	_ = ca
	at = 0
	bw = m.G0
	d = bw - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 75
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(at)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	au = -5
	if uint32(au) < uint32(J+au) {
		goto r
	}
	av = 1
	m.StepsLeft = b - 1
	Fn3420(m, av, 4)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aw = 0
	bs = av
	bt = at
	bu = aw
	bv = aw
s:
	m.StepsLeft = b - 1
	Fn3421(m, bs, bv, 0, bt, bu)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
r:
	R = l0 + 48
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if by != 6 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
u:
	S = 1
	ay = 8581385
	if J == S {
		c = S
		j = ay
		goto c
	}
	T = l0 + 64
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC != 4 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bD
w:
	if uint32(J) < 3 {
		c = S
		j = ay
		goto c
	}
	U = l0 + 80
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bG != 6 {
		goto x
	}
	aC = U
y:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	V = aD + 16
	W = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if J != 4 {
		c = W
		j = V
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch bJ + -2 {
	case 0:
		goto z
	case 1:
		aE = 1
		goto i
	default:
	}
	aF = 4
	aG = l0 + 96
	m.StepsLeft = b - 1
	bK = Fn3443(m, aG, d+3, aF)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		c = W
		j = V
		goto c
	}
	aq = 2
	ar = aG
	as = aF
j:
	bs = 9
	bt = aq
	bu = ar
	bv = as
	goto s
a:
	m.StepsLeft = b
	return
k:
	aq = 4
	ar = bq
	as = br
	goto j
t:
	ax = 1
	m.StepsLeft = b - 1
	bA = Fn3453(m, R, d+8, ax)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		bq = R
		br = ax
		goto k
	}
	goto u
c:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bM
	goto b
v:
	az = 2
	m.StepsLeft = b - 1
	bE = Fn3446(m, T, d+4, az)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto w
	}
	aq = 0
	ar = T
	as = az
	goto j
x:
	aA = d + 12
	aB = 3
	m.StepsLeft = b - 1
	bH = Fn3453(m, U, aA, aB)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		bq = U
		br = aB
		goto k
	}
	aC = aA
	goto y
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aE)
	c = W
	j = V
	goto c
z:
	aE = 0
	goto i
A:
	if c != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3436(m, 3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 0 {
		goto l
	}
	if aI&1 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8555350, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
l:
	if c != 1 {
		goto m
	}
	if aI&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Z = r + 16
	if i == Y {
		goto C
	}
	base.MemoryCopy(m, Z, aH+16, i)
C:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+i))) = uint8(aa)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aa
	o = Y
	s = aa
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ <= k {
		goto E
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+16+k))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aL != ab {
		goto F
	}
	aM = k + 1
	t = aM
	u = aM
d:
	k = k + 1
	o = t
	s = u
	goto D
m:
	if X < 1 {
		goto G
	}
	bR = base.I32_div_u_s(i, X)
	ac = bR + 1
	m.StepsLeft = b - 1
	K = Fn5419(m, ac, c, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	aO = ac * c
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aO + i
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aR = bU + aO
	aS = K
	aT = ac
H:
	N = 0
	e = N
	f = aS
	ad = aT
	p = N
	ae = aR + 1
	g = N
	h = N
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag <= e {
		goto J
	}
	if ad != 0 {
		a0 = af
		v = f
		n = ad
		a1 = ae
		a2 = ag
		goto K
	}
	ah = 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = base.I32_div_u_s(ag-e+ah, bW)
	D = ae + (bX+ah)*c + ah
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bY&64 != 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bZ != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	E = Fn5417(m, f, D&-8+24)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b1 & -513
	aX = E
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = base.I32_div_u_s(aZ-e, b6)
	a0 = aY
	v = aX
	n = b7 + 1
	a1 = D
	a2 = aZ
K:
	G = a0 + 16
	ai = G + e
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a3 != b8 {
		goto f
	}
	aj = e + c
	if uint32(a2) <= uint32(aj) {
		goto f
	}
	if c != 0 {
		goto M
	}
	bb = 0
N:
	if bb != 0 {
		goto f
	}
	am = e - g + c
	if am == 0 {
		goto O
	}
	base.MemoryCopy(m, v+h+16, G+g, am)
O:
	y = c + -1 + e
	z = n + -1
	A = aj
	B = aj
	C = h + am
e:
	e = y + 1
	f = v
	ad = z
	p = A
	ae = a1
	g = B
	h = C
	goto I
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto b
F:
	aN = k - s
	if aL != 32 {
		goto P
	}
	if aN < aK {
		t = k
		u = s
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(r+k+16))) = uint8(ab)
	t = k
	u = k + 1
	goto d
P:
	if aN < aK {
		t = o
		u = s
		goto d
	}
	if s == o {
		t = o
		u = s
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(Z+o))) = uint8(ab)
	t = o
	u = o + 1
	goto d
G:
	aP = c + 1
	m.StepsLeft = b - 1
	L = Fn5419(m, i, aP, 24)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = i * aP
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	aR = aQ
	aS = L
	aT = i
	goto H
o:
	y = e
	z = bn
	A = e
	B = bo
	C = bp
	goto e
J:
	if e == g {
		q = h
		goto Q
	}
	ao = e - g
	if ao == 0 {
		goto R
	}
	bj = 16
	base.MemoryCopy(m, f+h+bj, af+g+bj, ao)
R:
	q = h + ao
Q:
	bk = f + 16
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+q))) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cd&64 != 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn5417(m, f, q&-8+24)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	cg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cg & -513
	ap = I
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto b
n:
	m.StepsLeft = b - 1
	F = Fn5415(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = b3 + 1
	if aV == aU {
		goto S
	}
	aW = 16
	base.MemoryCopy(m, F+aW, f+aW, aV)
S:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b4&64 != 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + -1
T:
	aX = F
	goto L
f:
	l = e - g
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 != 32 {
		goto U
	}
	if l < Q {
		bn = n
		bo = g
		bp = h
		goto o
	}
	bc = v + 16
	if l == 0 {
		goto V
	}
	base.MemoryCopy(m, bc+h, G+g, l)
V:
	bd = h + l
	if c == 0 {
		goto W
	}
	base.MemoryCopy(m, bc+bd, j, c)
W:
	bn = n + -1
	bo = e + 1
	bp = bd + c
	goto o
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a4 != 0 {
		goto X
	}
	a9 = j
	ba = 0
Y:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bb = ba - b9
	goto N
X:
	ak = ai + 1
	w = j
	al = c + -1
	H = a4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if H&255 != a5 {
		O = w
		P = H
		goto g
	}
	if a5 == 0 {
		O = w
		P = H
		goto g
	}
	if al == 0 {
		O = w
		P = H
		goto g
	}
	a6 = 1
	a7 = w + a6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a8 != 0 {
		ak = ak + a6
		w = a7
		al = al + -1
		H = a8
		goto Z
	}
	O = a7
	P = 0
g:
	a9 = O
	ba = P & 255
	goto Y
U:
	ca = base.B2i32(l < Q)
	if l < Q {
		goto h
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if cb&1 == 0 {
		goto h
	}
	if g < p {
		goto h
	}
	be = v + 16
	if l == 0 {
		goto aa
	}
	base.MemoryCopy(m, be+h, G+g, l)
aa:
	bf = h + l
	if c == 0 {
		goto ab
	}
	base.MemoryCopy(m, be+bf, j, c)
ab:
	y = e
	z = n + -1
	A = e
	B = e
	C = bf + c
	goto e
h:
	if l < Q {
		y = e
		z = n
		A = p
		B = g
		C = h
		goto e
	}
	if p <= g {
		y = e
		z = n
		A = p
		B = g
		C = h
		goto e
	}
	bg = v + 16
	an = p - g
	if an == 0 {
		goto ac
	}
	base.MemoryCopy(m, bg+h, G+g, an)
ac:
	bh = h + an
	if c == 0 {
		goto ad
	}
	base.MemoryCopy(m, bg+bh, j, c)
ad:
	bi = p + 1
	y = e
	z = n + -1
	A = bi
	B = bi
	C = bh + c
	goto e
p:
	m.StepsLeft = b - 1
	x = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bm = q + 1
	if bm == bl {
		goto ae
	}
	base.MemoryCopy(m, x+16, bk, bm)
ae:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ci&64 != 0 {
		ap = x
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + -1
	ap = x
	goto q
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, bM, ae, aj, bN, aF, bO, bP, ak, S, al, aG, aH, aI, aJ, aK int32
	var aL, T, p, af, U, J, aM, aN, am, aO, bQ, an, aP, bR, ao, aQ int32
	var bS, bT, aR, aS, d, u, ap, v, w, s, f, X, V, aT, aU, bU int32
	var aV, aq, aW, bV, K, ar, bW, aX, ag, z, bX, L, as, at, Y, N int32
	var Z, aY, O, bY, aa, bZ, aZ, a0, b0, b1, a1, a2, b2, a3, au, ab int32
	var t, av, aw, a4, b3, a5, a6, a7, ax, a8, a9, ba, bb, bc, bd, be int32
	var b4, bf, bg, b5, bh, bi, bj, ay, bk, bl, bm, bn, bo, bp, b6, b7 int32
	var b8, b9, ac, A, ca, az, bq, br, bs, cb, aA, o, P, g, x, B int32
	var cc, bt, bu, cd, ce, ad, aB, cf, bv, cg, ch, ci, cj, ck, cl, cm int32
	var cn, q, r, bw, bx, co, h, e, Q, c, i, R, C, cp, cq, cr int32
	var cs, by, bz, bA, bB, bC, ct, cu, bD, bE, bF, aC, bG, j, k, l int32
	var n, bH, bI, bJ, y, aD, bK, cv, bL, aE, D, E, F, G, H, W int32
	var cw, cx, cy, cz, ah, ai int32
	m.StepsLeft = a - 1
	I = Fn5426(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	ae = 0
	if l2 == ae {
		ak = ae
		S = ae
		al = ae
		goto u
	}
	m.StepsLeft = a - 1
	aj = Fn5183(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	if aj != 0 {
		goto v
	}
	aF = l2
w:
	m.StepsLeft = a - 1
	bO = Fn5404(m)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	ak = bO
	S = aF
	al = aj
u:
	aG = l1 + -1
	aH = 0
	aI = l0
	aJ = ak
	aK = ak
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = 0
	T = aH
	p = aI
	af = aJ
	U = aK
	J = aL
	aM = aL
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(T) {
		W = U
		goto g
	}
	aN = I + T
	am = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	switch am + -60 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	if am == 0 {
		ah = p
		ai = J
		goto k
	}
z:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(am)
B:
	ah = p + 1
	ai = J
k:
	T = T + 1
	p = ah
	J = ai
	goto n
c:
	m.StepsLeft = a
	return 0
v:
	aF = aj
	goto w
g:
	if uint32(l0+l1) <= uint32(p) {
		goto C
	}
	cw = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(cw)
C:
	m.StepsLeft = a - 1
	Fn5416(m, I)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	if W == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn5416(m, W)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
D:
	if al == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	Fn5416(m, al)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
E:
	m.StepsLeft = a
	return p - l0
o:
	d = aR
	u = J
	ap = aM
	v = 60
	w = T + 1
	s = aS
	f = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(w) {
		W = d
		goto g
	}
	X = I + w
	V = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	switch V + -33 {
	case 0:
		goto F
	case 1, 6:
		goto G
	case 2, 3, 4, 5:
		y = f
		goto d
	default:
	}
	switch V + -60 {
	case 0:
		goto H
	case 1:
		y = f
		goto d
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	if V != 0 {
		y = f
		goto d
	}
	D = d
	E = u
	F = v
	G = s
	H = f
e:
	d = D
	u = E
	v = F
	w = w + 1
	s = G
	f = H
	goto l
A:
	if J == 0 {
		goto K
	}
	ah = p
	ai = J + -1
	goto k
y:
	if l4 != 0 {
		goto L
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN+1))))
	if base.B2i32(aO&255 != 32)&base.B2i32(uint32(base.I32_extend8_s(aO)+-14) < 4294967291) == 0 {
		bQ = 60
		*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(bQ)
		goto B
	}
L:
	if S == 0 {
		aR = U
		aS = af
		goto o
	}
	an = af - U
	if an < 1023 {
		ao = af
		aQ = U
		goto M
	}
	m.StepsLeft = a - 1
	aP = Fn5417(m, U, an+1024)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	ao = aP + an
	aQ = aP
M:
	bS = 60
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(bS)
	aR = aQ
	aS = ao + 1
	goto o
K:
	bT = 62
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(bT)
	ah = p + 1
	ai = 0
	goto k
d:
	if S == 0 {
		D = d
		E = u
		F = v
		G = s
		H = y
		goto e
	}
	aD = s - d
	if aD < 1023 {
		bL = d
		aE = s
		goto N
	}
	m.StepsLeft = a - 1
	bK = Fn5417(m, d, aD+1024)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	bL = bK
	aE = bK + aD
N:
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(V)
	D = bL
	E = u
	F = v
	G = aE + 1
	H = y
	goto e
p:
	T = bI
	af = d
	U = d
	J = bJ
	aM = ap
	goto n
q:
	bI = bH + 2
	bJ = 0
	goto p
J:
	if w < 1 {
		y = f
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(X+-1))))
	if co != 60 {
		y = f
		goto d
	}
	h = u
	e = v
	Q = w
	c = f
	i = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG == Q {
		W = d
		goto g
	}
	R = I + Q
	C = int32(*(*uint8)(unsafe.Add(b, uint32(R+1))))
	switch C + -34 {
	case 0, 5:
		goto P
	case 1, 2, 3, 4:
		j = h
		k = e
		l = c
		n = i
		goto a
	case 6:
		goto Q
	case 7:
		goto R
	default:
	}
	if C == 62 {
		goto S
	}
	if C == 76 {
		goto T
	}
	if C != 108 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
T:
	if uint32(Q) < 4 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cp|32 != 109 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(R+-1))))
	if cq|32 != 120 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(R+-2))))
	if cr != 63 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(R+-3))))
	if cs != 60 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	u = h
	ap = 1
	v = e
	w = Q + 2
	f = c
	goto l
U:
	if f == V {
		goto V
	}
	bx = f
W:
	y = bx
	goto d
F:
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(X+-1))))
	if cb != 60 {
		y = f
		goto d
	}
	aA = w + 3
	o = u
	P = w
	g = f
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG == P {
		W = d
		goto g
	}
	x = I + -5 + P
	B = int32(*(*uint8)(unsafe.Add(b, uint32(x+6))))
	if B == 34 {
		goto Y
	}
	if B != 39 {
		goto Z
	}
Y:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(x+5))))
	if cc == 92 {
		q = o
		r = g
		goto b
	}
	if g != 0 {
		goto aa
	}
	q = o
	r = B
b:
	bw = 1
	aA = aA + bw
	o = q
	P = P + bw
	g = r
	goto X
G:
	if f != 0 {
		goto U
	}
	y = V
	goto d
I:
	if u == 0 {
		goto ab
	}
	D = d
	E = u + -1
	F = v
	G = s
	H = f
	goto e
H:
	if f != 0 {
		D = d
		E = u
		F = v
		G = s
		H = f
		goto e
	}
	if l4 != 0 {
		goto ac
	}
	aT = 0
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(X)+1)))
	if base.B2i32(aU&255 != 32)&base.B2i32(uint32(base.I32_extend8_s(aU)+-14) < 4294967291) == aT {
		y = aT
		goto d
	}
ac:
	D = d
	E = u + 1
	F = v
	G = s
	H = 0
	goto e
ab:
	if f != 0 {
		D = d
		E = 0
		F = v
		G = s
		H = f
		goto e
	}
	if ap&255 == 0 {
		goto ad
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(X+-1))))
	if bU == 45 {
		aV = 0
		D = d
		E = aV
		F = 62
		G = s
		H = aV
		goto e
	}
ad:
	if S != 0 {
		goto ae
	}
	bq = p
	br = s
	bs = d
af:
	aH = w + 1
	aI = bq
	aJ = br
	aK = bs
	goto x
ae:
	aq = s - d
	if 1023 <= aq {
		goto ag
	}
	K = d
	ar = s
ah:
	bW = 62
	*(*uint16)(unsafe.Add(b, uint32(ar))) = uint16(bW)
	aX = ar + 1
	if aX == K {
		az = p
		goto m
	}
	ag = aX - K
	m.StepsLeft = a - 1
	z = Fn5415(m, ag+1)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	L = z
	as = K + -1
	at = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 0
	N = as
	Z = at
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y&1 != 0 {
		goto ai
	}
	aY = 1
	O = N + aY
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aa = int32(*(*int8)(unsafe.Add(b, uint32(bY)+uint32(_consts[91]))))
	switch aa&255 + -60 {
	case 0:
		goto aj
	default:
	case 2:
		Y = aY
		N = O
		goto i
	}
	if aa == 32 {
		goto s
	}
	if 4294967290 < uint32(aa+-14) {
		goto s
	}
	if aa != 47 {
		goto ak
	}
	aZ = 0
	a0 = 1
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if b0 == 60 {
		Y = aZ
		N = O
		Z = a0
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(N+2))))
	if b1 == 62 {
		Y = aZ
		N = O
		Z = a0
		goto i
	}
ak:
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(aa)
	a1 = 1
	L = L + a1
	as = O
	at = a1
	goto r
ag:
	m.StepsLeft = a - 1
	aW = Fn5417(m, d, aq+1024)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	K = aW
	ar = aW + aq
	goto ah
m:
	bq = az
	br = K
	bs = K
	goto af
ai:
	b2 = 62
	*(*uint16)(unsafe.Add(b, uint32(L))) = uint16(b2)
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	au = a3 & 255
	if au != 0 {
		goto al
	}
	A = S
f:
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto c
	}
	if A == 0 {
		az = p
		goto m
	}
	if ag == 0 {
		goto am
	}
	base.MemoryCopy(m, p, K, ag)
am:
	az = p + ag
	goto m
aj:
	bZ = 60
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(bZ)
	L = L + 1
	as = O
	at = Z
	goto r
s:
	a2 = base.B2i32(Z == 1)
	Y = a2
	N = O
	Z = a2
	goto i
al:
	ab = 0
	m.StepsLeft = a - 1
	t = Fn7211(m, S, a3)
	b = m.M
	a = m.StepsLeft
	if t == ab {
		ac = ab
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(z)+1)))
	if av != 0 {
		goto an
	}
	A = t
	goto f
h:
	A = ac
	goto f
an:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(t)+1)))
	if aw == 0 {
		ac = ab
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(z)+2)))
	if a4 != 0 {
		goto ao
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	a5 = 8
	a6 = b3<<(uint(a5)%32) | aw
	a7 = au<<(uint(a5)%32) | av
	if a6 != a7 {
		goto ap
	}
	A = t
	goto f
ao:
	be = int32(*(*uint8)(unsafe.Add(b, uint32(t)+2)))
	if be == 0 {
		ac = ab
		goto h
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(z)+3)))
	if b4 != 0 {
		goto aq
	}
	bf = 8
	bg = 16
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bh = 24
	bi = be<<(uint(bf)%32) | aw<<(uint(bg)%32) | b5<<(uint(bh)%32)
	bj = av<<(uint(bg)%32) | au<<(uint(bh)%32) | a4<<(uint(bf)%32)
	if bi != bj {
		goto ar
	}
	A = t
	goto f
ap:
	ax = t
	a8 = a6
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = ax + 1
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ax+2))))
	bb = ba & 255
	if bb == 0 {
		goto at
	}
	bc = a8<<8&65280 | bb
	if bc != a7 {
		ax = a9
		a8 = bc
		goto as
	}
at:
	if ba&255 != 0 {
		goto au
	}
	bd = 0
av:
	A = bd
	goto f
au:
	bd = a9
	goto av
aq:
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(t)+3)))
	if b6 == 0 {
		ac = ab
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(z)+4)))
	if b7 != 0 {
		goto aw
	}
	m.StepsLeft = a - 1
	b8 = Fn7231(m, t, z)
	b = m.M
	a = m.StepsLeft
	A = b8
	goto f
ar:
	ay = t
	bk = bi
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = ay + 1
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(ay+3))))
	bn = bm & 255
	if bn == 0 {
		goto ay
	}
	bo = (bk | bn) << 8
	if bo != bj {
		ay = bl
		bk = bo
		goto ax
	}
ay:
	if bm&255 != 0 {
		goto az
	}
	bp = 0
aA:
	A = bp
	goto f
az:
	bp = bl
	goto aA
aw:
	m.StepsLeft = a - 1
	b9 = Fn7232(m, t, z)
	b = m.M
	a = m.StepsLeft
	ac = b9
	goto h
t:
	if uint32(P) < 6 {
		q = o
		r = g
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(x+5))))
	if ci|32 != 112 {
		q = o
		r = g
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(x+4))))
	if cj|32 != 121 {
		q = o
		r = g
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(x+3))))
	if ck|32 != 116 {
		q = o
		r = g
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(x+2))))
	if cl|32 != 99 {
		q = o
		r = g
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(x+1))))
	if cm|32 != 111 {
		q = o
		r = g
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cn|32 != 100 {
		q = o
		r = g
		goto b
	}
	u = o
	v = 33
	w = P + 2
	f = g
	goto l
aB:
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(x+5))))
	if cd != 45 {
		q = o
		r = g
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(x+4))))
	if ce != 33 {
		q = o
		r = g
		goto b
	}
	ad = aA
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = ad + -1
	if uint32(l1) <= uint32(aB) {
		W = d
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(aB+I))))
	if cf != 62 {
		goto j
	}
	if g != 0 {
		goto j
	}
	if uint32(aB) < 2 {
		goto j
	}
	bv = I + ad
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(bv+-2))))
	if cg != 45 {
		goto j
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(bv+-3))))
	if ch == 45 {
		bI = ad
		bJ = o
		goto p
	}
j:
	ad = ad + 1
	goto aC
aa:
	if g == B {
		goto aD
	}
	bu = g
aE:
	q = o
	r = bu
	goto b
Z:
	if B == 45 {
		goto aB
	}
	if B == 101 {
		goto t
	}
	if B == 69 {
		goto t
	}
	if B != 62 {
		q = o
		r = g
		goto b
	}
	if o != 0 {
		q = o + -1
		r = g
		goto b
	}
	bt = 0
	if g == bt {
		bH = P
		goto q
	}
	q = bt
	r = g
	goto b
aD:
	bu = 0
	goto aE
V:
	bx = 0
	goto W
a:
	h = j
	e = k
	Q = Q + 1
	c = l
	i = n
	goto O
P:
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cu == 92 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	bD = 92
	bE = e & 255
	if bE == bD {
		goto aF
	}
	bF = C
aG:
	if bE == C {
		goto aH
	}
	aC = bF
aI:
	if c != 0 {
		goto aJ
	}
	j = h
	k = aC
	l = C
	n = i
	goto a
S:
	if h == 0 {
		goto aK
	}
	j = h + -1
	k = e
	l = c
	n = i
	goto a
R:
	bz = e & 255
	if bz == 34 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	if bz == 39 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	j = h
	k = 41
	l = c
	n = i + -1
	goto a
Q:
	by = e & 255
	if by == 34 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	if by == 39 {
		j = h
		k = e
		l = c
		n = i
		goto a
	}
	j = h
	k = 40
	l = c
	n = i + 1
	goto a
aK:
	if c|i != 0 {
		j = 0
		k = e
		l = c
		n = i
		goto a
	}
	bA = 0
	if e&255 == 34 {
		bB = 0
		j = bB
		k = 34
		l = bB
		n = bA
		goto a
	}
	bC = 0
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ct != 63 {
		j = bC
		k = e
		l = bC
		n = bA
		goto a
	}
	bH = Q
	goto q
aF:
	bF = bD
	goto aG
aH:
	aC = 0
	goto aI
aJ:
	if c == C {
		goto aL
	}
	bG = c
aM:
	j = h
	k = aC
	l = bG
	n = i
	goto a
aL:
	bG = 0
	goto aM
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, d, c, cl, cm, w, cn, E, aP, aQ, aR, F, G, H, co, cp int32
	var aS, aT, aU, I, aV, cq, J, K, aW, aX, L, N, O, cr, cs, aY int32
	var aZ, a0, P, a1, ct, Q, R, a2, a3, S, T, U, cu, cv, a4, a5 int32
	var a6, V, a7, cw, W, X, a8, a9, Y, Z, aa, cx, cy, ba, bb, bc int32
	var ab, bd, cz, ac, ad, be, bf, ae, af, ag, cA, cB, bg, bh, bi, ah int32
	var bj, cC, ai, aj, bk, bl, ak, al, am, cD, cE, bm, bn, bo, an, bp int32
	var cF, ao, bq, br, bs, ap, aq, ar, cG, cH, bt, bu, bv, as, cI, e int32
	var at, bw, cJ, cK, au, av, cL, bx, aw, by, x, y, cM, bz, cN, cO int32
	var bA, ax, bB, ay, az, t, cP, cQ, cR, cS, cT, cU, cV, z, cW, cX int32
	var j, bC, cY, cZ, c0, c1, k, c2, bD, c3, c4, bE, c5, c6, c7, c8 int32
	var c9, f, g, da, db, dc, l, bF, dd, bG, de, df, dg, dh, di, bH int32
	var bI, bJ, h, n, bK, dj, dk, A, bL, aA, B, u, C, i, bM, bN int32
	var bO, bP, v, aB, o, bQ, D, bR, bS, bT, p, aC, q, dl, bU, dm int32
	var bV, bW, bX, aD, aE, aF, dn, do, bY, bZ, b0, aG, dp, b1, dq, dr int32
	var aH, ds, dt, aI, r, b2, du, b3, b4, b5, aJ, aK, aL, dv, dw, b6 int32
	var b7, b8, aM, dx, b9, ca, cb, cc, dy, dz, s, cd, dA, ce, dB, dC int32
	var aN, cf, dD, dE, dF, dG, aO, dH, cg, ch, ci, dI, dJ, dK, cj, dL int32
	_, _, _ = cJ, cW, db
	ck = m.G0
	d = ck - 48
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	w = cm & 128
	switch l3 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	dl = *(*int32)(unsafe.Add(a, _consts[65]))
	bU = *(*int32)(unsafe.Add(a, uint32(dl)+260))
	dm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if q != dm {
		b1 = aC
		goto A
	}
	bV = 16
	bW = aC + bV
	bX = bU + bV
	if bW != bX {
		goto B
	}
	aG = 0
m:
	if aG == 0 {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = dp
A:
	m.StepsLeft = b - 1
	dq = Fn1583(m, l4, b1, base.B2i32(w != 0))
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH == ds {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = aH
	ch = dt
E:
	ci = 3
	*(*int32)(unsafe.Add(a, uint32(ch+cg<<(uint(ci)%32)))) = dq
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dI+dJ<<(uint(ci)%32))+4)) = p
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj
	dL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = cj
	goto b
h:
	bL = 255
	if uint32(A) < uint32(bL) {
		goto F
	}
	aA = bL
G:
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aA)
	B = aA
	u = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 5 {
		goto b
	}
	if uint32(B) < uint32(h) {
		goto I
	}
	C = B
J:
	i = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != i {
		goto L
	}
	bP = C
	v = C
M:
	*(*uint16)(unsafe.Add(a, uint32(g+16+u<<1))) = uint16(v)
	if uint32(h) < uint32(v) {
		goto N
	}
	aB = h
O:
	o = bP
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != o {
		goto Q
	}
	D = aB
n:
	bR = D - v&65535
	bS = 255
	if uint32(bR) < uint32(bS) {
		goto R
	}
	bT = bS
S:
	*(*uint8)(unsafe.Add(a, uint32(g+26+u))) = uint8(bT)
	B = D
	u = u + 1
	goto H
d:
	dk = *(*int32)(unsafe.Add(a, _consts[17]))
	p = dk
	goto c
i:
	dj = *(*int32)(unsafe.Add(a, _consts[92]))
	p = dj
	goto c
z:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(bC) < 65536 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bC
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8495973, d+16)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cn == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aP != 2 {
		J = E
		K = aP
		goto U
	}
	aQ = E + 16
	aR = 8456007
	if aQ != aR {
		goto V
	}
	I = 0
o:
	if I == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	J = aV
	K = cq
U:
	if K != 3 {
		Q = J
		R = K
		goto W
	}
	aW = J + 16
	aX = 8421599
	if aW != aX {
		goto X
	}
	P = 0
p:
	if P == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Q = a1
	R = ct
W:
	if R != 4 {
		W = Q
		X = R
		goto Y
	}
	a2 = Q + 16
	a3 = 8477836
	if a2 != a3 {
		goto Z
	}
	V = 0
q:
	if V == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = a7
	X = cw
Y:
	if X != 2 {
		ac = W
		ad = X
		goto aa
	}
	a8 = W + 16
	a9 = 8448630
	if a8 != a9 {
		goto ab
	}
	ab = 0
r:
	if ab == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ac = bd
	ad = cz
aa:
	if ad != 3 {
		ai = ac
		aj = ad
		goto ac
	}
	be = ac + 16
	bf = 8476085
	if be != bf {
		goto ad
	}
	ah = 0
s:
	if ah == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ai = bj
	aj = cC
ac:
	if aj != 4 {
		ao = ai
		bq = aj
		goto ae
	}
	bk = ai + 16
	bl = 8485079
	if bk != bl {
		goto af
	}
	an = 0
t:
	if an == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ao = bp
	bq = cF
ae:
	if bq != 5 {
		e = ao
		goto ag
	}
	br = ao + 16
	bs = 8481809
	if br != bs {
		goto ah
	}
	as = 0
u:
	if as == 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = cI
ag:
	at = l4 + 12
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bw != 0 {
		au = bw
		goto ai
	}
	m.StepsLeft = b - 1
	cJ = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = cK
ai:
	av = *(*int32)(unsafe.Add(a, uint32(at)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(av+(cL|au)<<2)))
	if bx == -1 {
		goto v
	}
	aw = av + bx
	by = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if by == e {
		ay = aw
		goto w
	}
	x = aw
	y = by
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cM != au {
		goto j
	}
	if y == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bz != cN {
		goto j
	}
	m.StepsLeft = b - 1
	cO = Fn7207(m, y+16, e+16, bz)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		ay = x
		goto w
	}
j:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bA == -1 {
		goto v
	}
	ax = av + bA
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bB != e {
		x = ax
		y = bB
		goto aj
	}
	ay = ax
w:
	az = ay
ak:
	if az == 0 {
		goto al
	}
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cP&64 != 0 {
		p = t
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ + 1
	p = t
	goto c
V:
	F = aQ
	G = aR
	H = 2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto an
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aS = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[91]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[91]))))
	if aT == aU {
		F = F + aS
		G = G + aS
		H = H + -1
		goto am
	}
	I = aT - aU
	goto o
an:
	I = 0
	goto o
X:
	L = aW
	N = aX
	O = 3
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto ap
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aY = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[91]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[91]))))
	if aZ == a0 {
		L = L + aY
		N = N + aY
		O = O + -1
		goto ao
	}
	P = aZ - a0
	goto p
ap:
	P = 0
	goto p
Z:
	S = a2
	T = a3
	U = 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto ar
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a4 = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[91]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[91]))))
	if a5 == a6 {
		S = S + a4
		T = T + a4
		U = U + -1
		goto aq
	}
	V = a5 - a6
	goto q
ar:
	V = 0
	goto q
ab:
	Y = a8
	Z = a9
	aa = 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto at
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ba = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[91]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[91]))))
	if bb == bc {
		Y = Y + ba
		Z = Z + ba
		aa = aa + -1
		goto as
	}
	ab = bb - bc
	goto r
at:
	ab = 0
	goto r
ad:
	ae = be
	af = bf
	ag = 3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto av
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bg = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[91]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[91]))))
	if bh == bi {
		ae = ae + bg
		af = af + bg
		ag = ag + -1
		goto au
	}
	ah = bh - bi
	goto s
av:
	ah = 0
	goto s
af:
	ak = bk
	al = bl
	am = 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto ax
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bm = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[91]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[91]))))
	if bn == bo {
		ak = ak + bm
		al = al + bm
		am = am + -1
		goto aw
	}
	an = bn - bo
	goto t
ax:
	an = 0
	goto t
ah:
	ap = br
	aq = bs
	ar = 5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto az
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bt = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[91]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[91]))))
	if bu == bv {
		ap = ap + bt
		aq = aq + bt
		ar = ar + -1
		goto ay
	}
	as = bu - bv
	goto u
az:
	as = 0
	goto u
al:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cR&64 != 0 {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
aA:
	if w == 0 {
		z = e
		goto aB
	}
	cT = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	z = cU
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	m.StepsLeft = b - 1
	cW = Fn5228(m, at, z, d+32)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	p = z
	goto c
v:
	az = 0
	goto ak
a:
	m.StepsLeft = b
	return
T:
	if w == 0 {
		goto aC
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[93]))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c0&64 != 0 {
		goto aD
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c1 + 1
aD:
	m.StepsLeft = b - 1
	k = m.T0[cZ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD&64 == 0 {
		goto aE
	}
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(c3)
k:
	m.StepsLeft = b - 1
	c6 = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	f = k
	g = c6
aF:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	m.StepsLeft = b - 1
	db = Fn5226(m, da, f, d+32)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bF&64 != 0 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = dd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto e
	}
	if bF&128 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
e:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if df&64 != 0 {
		goto aH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = f
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dh&64 != 0 {
		goto aI
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = di + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bH
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bI
	bJ = f + 16
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = bI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != n {
		goto aK
	}
	A = h
	goto h
aC:
	m.StepsLeft = b - 1
	c8 = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f = j
	g = c8
	goto aF
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto k
	}
	if bD&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, k)
		a = m.M
		b = m.StepsLeft
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto k
aG:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto e
aK:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+n))))
	if bK == 42 {
		A = n
		goto h
	}
	if bK == 63 {
		A = n
		goto h
	}
	n = n + 1
	goto aJ
F:
	aA = A
	goto G
I:
	C = h
	goto J
aL:
	bP = i
	v = i
	goto M
L:
	bM = f + i
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if bN == 42 {
		goto f
	}
	if bN == 63 {
		goto f
	}
	if uint32(h) <= uint32(i+1) {
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+17))))
	if bO == 63 {
		goto f
	}
	if bO != 42 {
		goto aL
	}
f:
	i = i + 1
	goto K
N:
	aB = v
	goto O
Q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+o))))
	if bQ == 42 {
		D = o
		goto n
	}
	if bQ == 63 {
		D = o
		goto n
	}
	o = o + 1
	goto P
R:
	bT = bR
	goto S
D:
	aN = aH << 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	dD = Fn5422(m, cf, 8, aN, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aO = dD
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = dH
	ch = aO
	goto E
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aI == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if r != du {
		goto l
	}
	b3 = 16
	b4 = aI + b3
	b5 = b2 + b3
	if b4 != b5 {
		goto aO
	}
	aM = 0
x:
	if aM != 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b9 = 0
	m.StepsLeft = b - 1
	ca = Fn185(m, 8447838, 8, 0, b9)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aP
	}
	cb = b9
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cb
	cc = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = dx + cc
	m.StepsLeft = b - 1
	Fn5342(m, cc, 8560439, d)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
B:
	aD = bW
	aE = bX
	aF = q
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		goto aS
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bY = 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[91]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[91]))))
	if bZ == b0 {
		aD = aD + bY
		aE = aE + bY
		aF = aF + -1
		goto aR
	}
	aG = bZ - b0
	goto m
aS:
	aG = base.B2i32(uint32(q) < uint32(q)) - base.B2i32(uint32(q) < uint32(q))
	goto m
l:
	dz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if s == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cd&64 != 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	ce = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto g
	}
	if cd&128 == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
g:
	dC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = p
	goto b
aO:
	aJ = b4
	aK = b5
	aL = r
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto aV
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	b6 = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[91]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[91]))))
	if b7 == b8 {
		aJ = aJ + b6
		aK = aK + b6
		aL = aL + -1
		goto aU
	}
	aM = b7 - b8
	goto x
aV:
	aM = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto x
aP:
	cb = ca + 16
	goto aQ
aT:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto g
aM:
	m.StepsLeft = b - 1
	dF = Fn5421(m, cf, 8, aN, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aO = dF
	goto aN
}
func Fn1580(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, b1, c, Q, b2, aK, R, aL, aM, b3, b4, b5, aN, b6, aO, aP int32
	var aQ, b7, b8, S, T, U, V, b9, ca, cb, cc, cd, aR, ce, cf, cg int32
	var ch, q, aS, ci, cj, ck, cl, cm, aT, W, X, aU, j, f, y, aV int32
	var r, cn, co, cp, cq, cr, cs, ct, cu, v, cv, aW, Y, cw, aX, Z int32
	var cx, aY, aa, cy, aZ, ab, cz, a0, ac, cA, a1, a2, cB, ad, a3, cC int32
	var a4, a5, E, cD, ae, cE, cF, af, a6, cG, a7, a8, e, cH, a9, ba int32
	var cI, cJ, ag, ah, cK, bb, ai, bc, F, G, cL, bd, cM, cN, be, aj int32
	var bf, ak, al, cO, bg, bh, bi, cP, z, cQ, cR, H, bj, I, am, cS int32
	var A, cT, cU, cV, cW, cX, cY, bk, bl, an, ao, bm, k, g, B, bn int32
	var s, cZ, c0, c1, c2, c3, c4, c5, c6, w, c7, bo, ap, c8, bp, aq int32
	var c9, bq, ar, da, br, as, db, bs, at, dc, bt, bu, dd, au, bv, de int32
	var bw, bx, J, df, av, dg, dh, aw, di, dj, dk, by, dl, bz, dm, ax int32
	var o, dn, do, bA, dp, dq, dr, ds, bB, x, dt, ay, bC, bD, az, aA int32
	var K, aB, bE, u, du, dv, l, dw, d, aC, aD, bF, C, dx, dy, dz int32
	var bG, dA, dB, dC, dD, n, p, bH, bI, dE, dF, bJ, dG, bK, h, dH int32
	var dI, dJ, dK, dL, dM, dN, bL, dO, L, dP, dQ, bM, i, dR, dS, dT int32
	var dU, dV, dW, dX, bN, dY, D, dZ, d0, bO, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, bP, ec, ed, ee, ef, bQ, bR, t, bS, bT, eg int32
	var eh, aE, aF, ei, bU, aG, bV, N, O, ej, bW, ek, el, bX, aH, bY int32
	var aI, aJ, bZ, em, b0 int32
	var en, eo, ep, eq int64
	_, _, _, _, _, _ = cI, dK, dU, d3, d8, eg
	P = 0
	b1 = m.G0
	c = b1 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q) < 3 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aK = 0
	S = 1
	T = P
	U = aK
	V = aK
j:
	m.StepsLeft = b - 1
	Fn3421(m, S, T, 0, U, V)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	ca = 0
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if cb == ca {
		goto R
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[95]))
	if cd == cc {
		goto S
	}
	q = 11168716
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != 0 {
		a8 = aS
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if ci == 7 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, _consts[65]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+288))
	m.StepsLeft = b - 1
	cl = Fn4908(m, ck)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto m
	}
T:
	aT = *(*int32)(unsafe.Add(a, _consts[97]))
	W = 8521199
	X = 15
	aU = 0
	j = 5381
	f = aU
	y = aU
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = X + y
	if uint32(aV) < 8 {
		goto V
	}
	r = 33
	cn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))))
	cq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	j = (((((((j*r+cn)*r+co)*r+cp)*r+cq)*r+cr)*r+cs)*r+ct)*r + cu
	f = f + 8
	y = y + -8
	goto U
Q:
	if Q == 0 {
		goto d
	}
	R = l0 + 48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 6 {
		goto W
	}
	aM = 1
	if aL == aM {
		aN = 0
		goto n
	}
	m.StepsLeft = b - 1
	b3 = Fn3453(m, R, c+12, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto o
	}
	S = 9
	T = aM
	U = 5
	V = R
	goto j
a:
	m.StepsLeft = b
	return
o:
	if Q != 2 {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch b6 + -2 {
	case 0:
		goto X
	case 1:
		aO = 1
		goto p
	default:
	}
	aP = 2
	aQ = l0 + 64
	m.StepsLeft = b - 1
	b7 = Fn3443(m, aQ, c+11, aP)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto d
	}
	S = 9
	T = aP
	U = 2
	V = aQ
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	goto o
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = b5
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aO)
	goto d
X:
	aO = 0
	goto p
q:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dn&64 != 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
r:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ds != 0 {
		goto Y
	}
	bB = 2
Z:
	m.StepsLeft = b - 1
	x = Fn5201(m, dq-dr+bB)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = ay + 16
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = bD
	aA = bC
	K = bD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto ab
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bE = aB + -40
	if 6 < uint32(bE) {
		goto s
	}
	if int32(1)<<(uint(bE)%32)&79 == 0 {
		goto s
	}
t:
	b0 = K + 1
ac:
	az = az + -1
	aA = aA + 1
	K = b0
	goto aa
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	o = ax
	goto q
ad:
	bz = 0
	m.StepsLeft = b - 1
	Fn6840(m, bz, 2, 8407486, bz)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
R:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[106]))
	if ch == cg {
		goto ad
	}
	q = 11172828
	goto k
S:
	aR = 11168716
	m.StepsLeft = b - 1
	ce = Fn1574(m, 11168732, aR, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != -1 {
		q = aR
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	m.StepsLeft = b - 1
	e = Fn5184(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ba != 0 {
		ag = ba
		goto ae
	}
	m.StepsLeft = b - 1
	cI = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = cJ
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ah+(cK|ag)<<2)))
	if bb == -1 {
		goto v
	}
	ai = ah + bb
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bc == e {
		ak = ai
		goto w
	}
	F = ai
	G = bc
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cL != ag {
		goto f
	}
	if G == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bd != cM {
		goto f
	}
	m.StepsLeft = b - 1
	cN = Fn7207(m, G+16, e+16, bd)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		ak = F
		goto w
	}
f:
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if be == -1 {
		goto v
	}
	aj = ah + be
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bf != e {
		F = aj
		G = bf
		goto af
	}
	ak = aj
w:
	al = ak
ag:
	if al == 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	ax = cO
	goto u
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	a8 = a7
	goto l
m:
	a6 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a6, 2, 8486949, a6)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
aj:
	if af != 0 {
		goto ai
	}
	goto m
V:
	v = W - y
	switch aV {
	default:
		ad = j
	case 1:
		goto ak
	case 2:
		a0 = j
		ac = v
		goto x
	case 3:
		goto al
	case 4:
		aY = j
		aa = v
		goto y
	case 5:
		goto am
	case 6:
		aW = j
		Y = v
		goto z
	case 7:
		goto an
	}
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	a4 = a3 + (cC|ad)<<2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != -1 {
		goto aq
	}
	af = 0
ar:
	goto aj
A:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ad = a1*33 + cB
	goto ao
x:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a1 = a0*33 + cA
	a2 = ac + 1
	goto A
B:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a0 = aZ*33 + cz
	ac = ab + 1
	goto x
y:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aZ = aY*33 + cy
	ab = aa + 1
	goto B
C:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aY = aX*33 + cx
	aa = Z + 1
	goto y
z:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aX = aW*33 + cw
	Z = Y + 1
	goto C
an:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))))
	aW = j*33 + cv
	Y = W - y + 1
	goto z
ak:
	a1 = j
	a2 = v
	goto A
al:
	aZ = j
	ab = v
	goto B
am:
	aX = j
	Z = v
	goto C
aq:
	E = a3 + a5
	cD = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cD != ad|-2147483648 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ae == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cE != X {
		goto g
	}
	m.StepsLeft = b - 1
	cF = Fn7207(m, ae+16, W, X)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		af = E
		goto ar
	}
g:
	a4 = E + 12
	goto ap
ah:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	z = bi
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == bi+cP*24 {
		goto D
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if cQ == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+31)))
	I = 26
	am = bj
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 31 {
		goto au
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	I = I + 1
	am = am + cS
	goto at
v:
	al = 0
	goto ag
D:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bk != 0 {
		o = bk
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	an = 8421136
	ao = 35
	bm = 0
	k = 5381
	g = bm
	B = bm
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = ao + B
	if uint32(bn) < 8 {
		goto aw
	}
	s = 33
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))))
	k = (((((((k*s+cZ)*s+c0)*s+c1)*s+c2)*s+c3)*s+c4)*s+c5)*s + c6
	g = g + 8
	B = B + -8
	goto av
e:
	z = z + 24
	goto as
au:
	if uint32(cR) < uint32(am) {
		goto e
	}
	A = 16
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0-bj+A == 16 {
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(e+A))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+A))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[91]))))
	if cU == cW {
		A = A + 1
		goto ax
	}
	goto e
ay:
	m.StepsLeft = b - 1
	cX = Fn1581(m, H, e, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto D
	}
	goto e
az:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dj&64 != 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	by = dk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
aA:
	if aw == 0 {
		goto az
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = di
	goto u
aw:
	w = an - B
	switch bn {
	default:
		au = k
	case 1:
		goto aB
	case 2:
		bs = k
		at = w
		goto F
	case 3:
		goto aC
	case 4:
		bq = k
		ar = w
		goto G
	case 5:
		goto aD
	case 6:
		bo = k
		ap = w
		goto H
	case 7:
		goto aE
	}
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	de = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bw = bv + (de|au)<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != -1 {
		goto aH
	}
	aw = 0
aI:
	goto aA
I:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	au = bt*33 + dd
	goto aF
F:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bt = bs*33 + dc
	bu = at + 1
	goto I
J:
	db = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bs = br*33 + db
	at = as + 1
	goto F
G:
	da = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	br = bq*33 + da
	as = ar + 1
	goto J
K:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bq = bp*33 + c9
	ar = aq + 1
	goto G
H:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bp = bo*33 + c8
	aq = ap + 1
	goto K
aE:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))))
	bo = k*33 + c7
	ap = an - B + 1
	goto H
aB:
	bt = k
	bu = w
	goto I
aC:
	br = k
	as = w
	goto J
aD:
	bp = k
	aq = w
	goto K
aH:
	J = bv + bx
	df = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if df != au|-2147483648 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if av == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dg != ao {
		goto h
	}
	m.StepsLeft = b - 1
	dh = Fn7207(m, av+16, an, ao)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		aw = J
		goto aI
	}
h:
	bw = J + 12
	goto aG
Y:
	bB = 3
	goto Z
s:
	if aB == 126 {
		goto t
	}
	if aB != 92 {
		b0 = K
		goto ac
	}
	goto t
ab:
	m.StepsLeft = b - 1
	u = Fn5415(m, (K+4)&-8+24)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = 24190
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	l = u + 16
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	d = 2
	aC = dw
	aD = bC
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto aK
	}
	bF = 46
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	switch C + -40 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4, 5:
		goto L
	case 6:
		goto aP
	default:
	}
	if C == 63 {
		n = d
		p = bF
		goto b
	}
	if C == 92 {
		goto aQ
	}
	if C != 126 {
		goto L
	}
	dx = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dx)
	n = d + 1
	p = 126
b:
	*(*uint8)(unsafe.Add(a, uint32(l+n))) = uint8(p)
	bH = 1
	d = n + bH
	aC = aC + -1
	aD = aD + bH
	goto aJ
aK:
	bI = d + 2
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bI))) = uint8(dE)
	dF = 32292
	*(*uint16)(unsafe.Add(a, uint32(l+d))) = uint16(dF)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	bJ = 6
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dG&64 != 0 {
		goto aR
	}
	bK = 262
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	m.StepsLeft = b - 1
	h = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+34)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 79689343683
	en = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = en
	eo = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eo
	dJ = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(dJ)
	m.StepsLeft = b - 1
	dK = Fn5228(m, x, h, c+16)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dM&64 != 0 {
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if dP&64 != 0 {
		bM = bJ
		goto aT
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ + 1
	bM = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bM
	m.StepsLeft = b - 1
	i = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(dS)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 89351830022
	ep = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eq
	dT = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dT
	m.StepsLeft = b - 1
	dU = Fn5228(m, x, i, c+16)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dW&64 != 0 {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
N:
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if dZ&64 != 0 {
		bO = 6
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d0 + 1
	bO = 262
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO
	d1 = *(*int32)(unsafe.Add(a, _consts[65]))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+260))
	m.StepsLeft = b - 1
	d3 = Fn5228(m, x, d2, c+16)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aU:
	m.StepsLeft = b - 1
	Fn1582(m, q, o, x)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if d6 != 1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
aX:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = eb
aY:
	bR = o
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if t == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bT != 0 {
		aE = bT
		goto a0
	}
	m.StepsLeft = b - 1
	eg = Fn5285(m, t)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = eh
a0:
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aF+(ei|aE)<<2)))
	if bU == -1 {
		goto O
	}
	aG = aF + bU
	bV = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bV == t {
		aI = aG
		goto P
	}
	N = aG
	O = bV
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ej != aE {
		goto i
	}
	if O == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bW != ek {
		goto i
	}
	m.StepsLeft = b - 1
	el = Fn7207(m, O+16, t+16, bW)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		aI = N
		goto P
	}
i:
	bX = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bX == -1 {
		goto O
	}
	aH = aF + bX
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if bY != t {
		N = aH
		O = bY
		goto a1
	}
	aI = aH
P:
	aJ = aI
a2:
	if aJ == 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	Fn1582(m, q, bZ, bQ)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bR = bZ
	goto aZ
L:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[91]))))
	n = d
	p = dD
	goto b
aO:
	dC = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dC)
	n = d + 1
	p = 43
	goto b
aM:
	dB = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dB)
	n = d + 1
	p = 41
	goto b
aL:
	dA = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dA)
	n = d + 1
	p = 40
	goto b
aQ:
	bG = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(bG)
	n = d + 1
	p = bG
	goto b
aP:
	dz = 92
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dz)
	n = d + 1
	p = bF
	goto b
aN:
	dy = 46
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(dy)
	n = d + 1
	p = 42
	goto b
aR:
	bK = bJ
	goto aS
a3:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+56))
	m.StepsLeft = b - 1
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bQ = ee
	goto aY
aW:
	d7 = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	d8 = Fn3472(m, l1, d7, x)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ea != 1 {
		goto a3
	}
	goto aX
O:
	aJ = 0
	goto a2
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, i, E, aS, F, G, H, I, aT, aU, J, aV, aW, aX, p, K int32
	var k, q, L, N, u, aY, v, O, P, aZ, Q, a0, a1, a2, R, S int32
	var a3, a4, T, U, V, W, X, Y, Z, r, w, x, l, aa, c, d int32
	var g, e, j, f, a5, ab, ac, ad, a6, a7, a8, ae, af, ag, ah, y int32
	var ai, aj, ak, al, a9, ba, bb, am, z, an, ao, ap, aq, bc, bd, be int32
	var ar, as, at, A, au, av, aw, ax, bf, bg, bh, ay, B, az, aA, aB int32
	var aC, bi, bj, bk, aD, aE, aF, aG, bl, bm, bn, h, s, aH, aI, aJ int32
	var aK, aL, bo, aM, bp, bq, br, bs, aN, aO, C, bt, aP, aQ, aR, n int32
	var o, D int32
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aS != E {
		goto f
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H+I) <= uint32(aT) {
		goto o
	}
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aU)
	m.StepsLeft = b
	return 15
a:
	m.StepsLeft = b
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 0 {
		R = t
		S = t
		goto g
	}
	if uint32(i) < uint32(l2) {
		goto p
	}
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	m.StepsLeft = b
	return K
o:
	J = H << 2
	if J == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aV+I<<2, G, J)
q:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + aX
	goto f
h:
	r = V
	w = W
	x = X
	l = Y
	aa = Z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch w {
	case 0:
		goto r
	default:
	}
	h = r
	s = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(l2) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aH = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	m.StepsLeft = b
	return aH
j:
	V = T
	W = 1
	X = U
	Y = k
	Z = q
	goto h
u:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4<<6 | u&63
	T = i + 1
	U = p + -1
	goto j
g:
	V = i
	W = 0
	X = p
	Y = R
	Z = S
	goto h
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(k) {
		D = 15
		goto d
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		T = i
		U = p
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(u) < uint32(N) {
		goto v
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(aY) {
		goto u
	}
v:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if !(uint32(P+k) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		aZ = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
		m.StepsLeft = b
		return 15
	}
	Q = P << 2
	if Q == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a0+k<<2, O, Q)
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1 + a2
	R = k
	S = q
	goto g
c:
	r = n
	w = 1
	x = o
	l = d
	aa = g
	goto i
k:
	n = c + 1
	o = aR
	goto c
r:
	c = r
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto x
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(d) {
		goto e
	}
	e = c + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = j & 255
	if j < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a5+d<<2))) = f
	c = e
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	D = 0
	goto d
y:
	if 4294967263 < uint32(j) {
		goto z
	}
	if 4294967233 < uint32(j) {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ac+d) {
		goto e
	}
	ad = ac << 2
	if ad == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+d<<2, ab, ad)
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	c = e
	goto b
z:
	if 4294967279 < uint32(j) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if e != l2 {
		goto D
	}
	if f != 224 {
		goto E
	}
	af = 160
	ag = 191
F:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(af)
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	m.StepsLeft = b
	return 14
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
	ae = 1
	n = c + ae
	o = ae
	goto c
C:
	if 4294967284 < uint32(j) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if e != l2 {
		goto I
	}
	switch f + -240 {
	case 0:
		ar = 191
		as = 144
		goto l
	default:
	case 4:
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	m.StepsLeft = b
	return 14
D:
	if f == 237 {
		goto L
	}
	if f == 224 {
		goto M
	}
	aR = 2
	goto k
E:
	if f != 237 {
		goto G
	}
	af = 128
	ag = 159
	goto F
L:
	am = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if am < -96 {
		goto N
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == z {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ao+d) <= uint32(g) {
		goto O
	}
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + ap
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	m.StepsLeft = b
	return 15
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 223 < uint32((ah+64)&255) {
		goto P
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == y {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aj+d) <= uint32(g) {
		goto Q
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
	m.StepsLeft = b
	return 15
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah & 63
	n = c + 2
	o = 1
	goto c
Q:
	al = aj << 2
	if al == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+d<<2, ai, al)
R:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	c = e
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am&31 | 832
	n = c + 2
	o = 1
	goto c
O:
	aq = ao << 2
	if aq == 0 {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+d<<2, an, aq)
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	c = e
	goto b
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(aF+d) {
		goto e
	}
	aG = aF << 2
	if aG == 0 {
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bl+d<<2, aE, aG)
T:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm + bn
	c = e
	goto b
I:
	switch f + -240 {
	case 0:
		goto U
	default:
		aR = 3
		goto k
	case 4:
		goto V
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(as)
	goto K
J:
	ar = 143
	as = 128
	goto l
m:
	aD = 2
	n = c + aD
	o = aD
	goto c
V:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if ay < -112 {
		goto W
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == B {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA+d) <= uint32(g) {
		goto X
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aB
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aB)
	m.StepsLeft = b
	return 15
U:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 207 < uint32((at+64)&255) {
		goto Y
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == A {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av+d) <= uint32(g) {
		goto Z
	}
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aw
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aw)
	m.StepsLeft = b
	return 15
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at & 63
	goto m
Z:
	ax = av << 2
	if ax == 0 {
		goto aa
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf+d<<2, au, ax)
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	c = e
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay&15 | 256
	goto m
X:
	aC = aA << 2
	if aC == 0 {
		goto ab
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bi+d<<2, az, aC)
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + bk
	c = e
	goto b
n:
	r = aP
	w = 0
	x = aQ
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bt+l<<2))) = aN
	aP = aO
	aQ = C
	goto n
t:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if aI < -64 {
		goto ad
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == aJ {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aL+l) <= uint32(aa) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bo)
	m.StepsLeft = b
	return 15
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = bs<<6 | aI&63
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = h + 1
	C = s + -1
	if C != 0 {
		h = aO
		s = C
		goto s
	}
	goto ac
ae:
	aM = aL << 2
	if aM == 0 {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bp+l<<2, aK, aM)
af:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bq + br
	aP = h
	aQ = s
	goto n
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, ae, a6, af, ag, ah, ai, a7, a8, aj, a9, ba, bb, O, bc, P int32
	var bd, u, l, v, ak, be, bf, bg, bh, bi, bj, Q, bk, bl, bm, bn int32
	var bo, al, w, x, y, z, A, B, p, e, H, R, C, S, b, h int32
	var n, D, f, E, I, T, U, J, V, am, an, ao, bp, bq, W, br int32
	var bs, bt, ap, bu, aq, ar, as, bv, at, au, av, bw, bx, aw, by, bz int32
	var bA, ax, q, X, g, ay, Y, az, bB, bC, aA, aB, aC, bD, bE, aD int32
	var aE, aF, bF, bG, aG, bH, bI, bJ, aH, bK, bL, bM, aI, bN, bO, bP int32
	var bQ, aJ, aK, aL, aM, bR, aN, aO, bS, bT, bU, aP, bV, bW, bX, Z int32
	var aa, bY, bZ, aQ, ab, b0, aR, o, aS, aT, F, r, G, b1, i, K int32
	var L, b2, aU, aV, aW, N, aX, ac, ad, b3, s, aY, aZ, a0, b4, a1 int32
	var b5, b6, b7, a2, b8, j, k, a3, t, a4, a5 int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	ae = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a6 != ae {
		goto j
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == af {
		t = ae
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ah+ai) <= uint32(a7) {
		goto o
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a8)
a:
	m.StepsLeft = d
	return 15
k:
	a5 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	m.StepsLeft = d
	return a5
g:
	m.StepsLeft = d
	return 1
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(H)
	goto k
c:
	m.StepsLeft = d
	return t
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if O == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bc) {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bd) <= uint32(P) {
		t = 15
		goto c
	}
	u = l0 + 40
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if v == 0 {
		goto q
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ak)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if be != 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 4
	x = l
	y = v
	z = bf
	A = c
	B = c
e:
	e = w
	R = O
	S = x
	h = y
	D = z
	E = A
	T = B
	p = e
	H = R
	C = S
	b = h
	n = D
	f = E
	I = T
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch p {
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 245 < uint32((bQ+-58)&255) {
		goto w
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		t = aJ
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aL+aM) <= uint32(bR) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aN)
	goto a
o:
	aj = ah << 2
	if aj == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+ai<<2, ag, aj)
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	goto j
z:
	w = 3
	x = l
	y = v
	z = c
	A = c
	B = bn
	goto e
m:
	w = 2
	x = l
	y = al
	z = c
	A = c
	B = c
	goto e
p:
	w = 1
	x = c
	y = c
	z = c
	A = c
	B = c
	goto e
q:
	if l == 0 {
		goto A
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(Q)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Q)
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Q
	x = l
	y = l
	z = c
	A = bk
	B = c
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+P<<2))) = l
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == bi {
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
		m.StepsLeft = d
		return 15
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bj)
	al = v
	goto m
A:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bm == 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(l1)))
		goto z
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bo)
	al = O
	goto m
B:
	e = 0
	h = g
	E = q
	p = e
	b = h
	f = E
	goto d
C:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(V)
	a4 = b
	goto l
D:
	a3 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	t = a3
	goto c
b:
	e = 1
	h = j
	E = k
	p = e
	b = h
	f = E
	goto d
w:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + aQ
	ab = 255
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aR = H&ab*12600 + C&ab*1260 + b&ab*10 + b0
	o = aR + -1687218
	aS = 2097151
	if 1237575 < uint32(o) {
		s = aS
		goto h
	}
	if uint32(aR+-1726637) < 149581 {
		s = aS
		goto h
	}
	if o == 7457 {
		s = 59335
		goto h
	}
	aT = 0
	F = 207
	r = aT
	G = aT
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(G) < uint32(F) {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[122])))
	aU = r
	aV = b1
F:
	ac = aV
	ad = aU
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(ad<<3)+uint32(_consts[123])))
	s = b3 + o - ac
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	if s != 2097151 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		t = aQ
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b4) < uint32(aZ+a0) {
		goto a
	}
	a1 = aZ << 2
	if a1 == 0 {
		goto H
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b5+a0<<2, aY, a1)
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6 + b7
	j = b
	k = f
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bY)
	bZ = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bZ)
	goto a
i:
	e = 2
	h = Z
	D = aa
	p = e
	b = h
	n = D
	goto d
J:
	if J == l2 {
		goto C
	}
	e = 4
	S = b
	h = V
	D = J
	p = e
	C = S
	b = h
	n = D
	goto d
K:
	aI = an << 2
	if aI == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bN+ao<<2, am, aI)
L:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO + bP
	Z = b
	aa = J
	goto i
v:
	q = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	g = base.I32_extend8_s(X)
	if 245 < uint32((X+-58)&255) {
		goto M
	}
	if g < -1 {
		goto N
	}
	if 62 < uint32((g+-64)&255) {
		goto O
	}
N:
	if uint32(g) < 127 {
		goto P
	}
	ay = -260
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(10607632+H&255*760+ay+X<<2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	if Y == 2097151 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az + 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bB+az<<2))) = Y
	j = g
	k = q
	goto b
u:
	if base.I32_extend8_s(b) < 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bu+ap<<2))) = b & 255
	j = b
	k = f
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(W) < uint32(l2) {
		goto T
	}
	m.StepsLeft = d
	return 0
s:
	U = 1
	J = f + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 129 < uint32((V+U)&255) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		t = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an+ao) <= uint32(bp) {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	bq = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bq)
	goto a
T:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bs) <= uint32(br) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Z = bt
	aa = n
	goto i
S:
	aq = 255
	ar = b & aq
	if ar == aq {
		goto U
	}
	if ar == 128 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as + 1
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(bv+as<<2))) = 8364
		j = b
		k = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == l2 {
		goto D
	}
	e = 3
	R = b
	T = ax
	p = e
	H = R
	I = T
	goto d
U:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(au+av) <= uint32(bw)) {
		bx = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bx + -1
		goto a
	}
	aw = au << 2
	if aw == 0 {
		goto V
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, by+av<<2, at, aw)
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bz + bA
	j = b
	k = f
	goto b
M:
	if q != l2 {
		goto B
	}
	a4 = g
	goto l
W:
	aH = aB << 2
	if aH == 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bK+aC<<2, aA, aH)
X:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bL + bM
	j = g
	k = q
	goto b
O:
	if g < 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aE+aF) <= uint32(bF) {
		goto Z
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bG)
	goto a
P:
	ay = -256
	goto Q
R:
	if g < 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC + -1
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB+aC) <= uint32(bD) {
		goto W
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bE)
	goto a
Z:
	aG = aE << 2
	if aG == 0 {
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bH+aF<<2, aD, aG)
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bI + bJ
	j = g
	k = q
	goto b
x:
	aO = aL << 2
	if aO == 0 {
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bS+aM<<2, aK, aO)
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = bT + bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bV+aP<<2))) = C & 255
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bW == bX {
		goto I
	}
	Z = b
	aa = n
	goto i
ad:
	ac = aX
	ad = N
	goto n
ae:
	aW = 0
	N = i + -1
	if N == aW {
		F = aW
		r = i
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[122])))
	if uint32(o) < uint32(aX) {
		F = N
		r = i
		goto f
	}
	goto ad
E:
	i = int32(uint32(F-G)>>1) + G
	K = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[122])))
	if uint32(o) <= uint32(K) {
		goto af
	}
	L = i + 1
	if uint32(F) <= uint32(L) {
		r = i
		G = L
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[122])))
	if uint32(b2) <= uint32(o) {
		r = i
		G = L
		goto f
	}
	ac = K
	ad = i
	goto n
af:
	if uint32(o) < uint32(K) {
		goto ae
	}
	aU = i
	aV = K
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b8+a2<<2))) = s
	j = b
	k = f
	goto b
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aM, c, S, j, B, T, f, U, aN, V, W, X, Y, o, C int32
	var aO, p, aP, aQ, aR, aS, Z, D, aT, aa, ab, ac, aU, aV, aW, E int32
	var aX, ad, aY, q, aZ, F, r, G, H, I, s, ae, t, u, af, ag int32
	var a0, k, a1, v, a2, a3, a4, a5, a6, ah, J, a7, a8, a9, ba, bb int32
	var ai, bc, bd, be, bf, bg, bh, aj, bi, bj, ak, al, bk, am, d, bl int32
	var w, bm, x, bn, an, y, bo, K, g, ao, ap, aq, ar, L, as, at int32
	var au, N, av, aw, bp, l, ax, ay, h, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, O, bA, bB, az, bC, i, aA, z, n, aB, aC, aD, A int32
	var aE, aF, aG, aH, e, aI, bD, bE, bF, bG, bH, bI, aJ, bJ, P, bK int32
	var Q, aK, bL int32
	var aL, bM, bN, bO int64
	_, _, _, _, _, _, _ = aU, a1, a8, ba, bu, by, bE
	R = 0
	aM = m.G0
	c = aM - 240
	m.G0 = c
	m.StepsLeft = b - 1
	S = Fn185(m, 8469339, 13, 0, R)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto r
	}
	j = R
s:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = B
	m.StepsLeft = b - 1
	T = Fn185(m, 8470677, 8, 0, B)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto t
	}
	f = B
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = U
	if f == U {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aN == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	V = Fn4810(m)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto v
	}
	W = 8519145
w:
	X = *(*int32)(unsafe.Add(a, _consts[125]))
	if X != -1 {
		aa = X
		goto l
	}
	Y = 11252760
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o != 0 {
		goto y
	}
	ab = 0
z:
	*(*int32)(unsafe.Add(a, uint32(c+208))) = l1
	if l3 != 0 {
		goto A
	}
	ac = 8581403
B:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	m.StepsLeft = b - 1
	aU = Fn5312(m, c+228, 0, 8434064, c+192)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l3 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	E = aW
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aX = Fn7216(m, E, 8581307)
	a = m.M
	b = m.StepsLeft
	ad = E + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aY != 0 {
		goto D
	}
	q = 0
E:
	if q == 0 {
		goto m
	}
	aZ = 32
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aZ)
	E = q
	goto C
r:
	j = S + 16
	goto s
t:
	f = T + 16
	goto u
f:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if bh != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, _consts[126]))
	if aj == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bi != 4 {
		al = 8581385
		goto G
	}
F:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if bj != 0 {
		goto H
	}
	ak = 8581307
I:
	al = ak
G:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bk != 1 {
		i = l3
		goto g
	}
	m.StepsLeft = b - 1
	am = Fn4810(m)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto J
	}
	d = 8519145
K:
	if d&3 == 0 {
		g = d
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bl != 0 {
		goto L
	}
	ax = d - d
M:
	ay = 0
	m.StepsLeft = b - 1
	h = Fn1434(m, d, ax, ay, ay)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if br == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bs = Fn2478(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = h + 16
	m.StepsLeft = b - 1
	bu = Fn5312(m, c+232, 0, 8426653, c+160)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
N:
	O = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bA&64 != 0 {
		i = O
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	az = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		i = O
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = O
g:
	if i == 0 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aA&255 == 0 {
		goto h
	}
	z = base.I32_extend8_s(aA)
	if z < 33 {
		goto b
	}
	if z == 58 {
		goto b
	}
	if z&255 == 127 {
		goto b
	}
	n = i
	aB = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB & 255
	switch aD + -10 {
	case 0:
		goto P
	case 1, 2:
		e = aC
		goto c
	case 3:
		goto Q
	default:
	}
	if aD == 0 {
		goto h
	}
	e = aC
c:
	aI = n + e
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	n = aI
	aB = bD
	goto O
v:
	W = V + 16
	goto w
l:
	ab = aa
	goto z
R:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+64))
	D = aP
p:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aa = aT
	goto l
y:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == 0 {
		goto T
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aO != 1 {
		goto R
	}
T:
	Y = o + 32
	goto x
S:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if aQ == 0 {
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aR != 149 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aS != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[129]))
	if Z != 0 {
		D = Z
		goto p
	}
i:
	D = p
	goto p
A:
	ac = l3
	goto B
a:
	m.StepsLeft = b
	return 0
m:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r == 0 {
		t = F
		u = r
		goto j
	}
	if r != F&255 {
		t = F
		u = r
		goto j
	}
	G = f + 1
	H = 8470653
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if s == 0 {
		t = I
		u = s
		goto j
	}
	ae = 1
	if s == I&255 {
		G = G + ae
		H = H + ae
		goto U
	}
	t = I
	u = s
j:
	if u-t&255 == 0 {
		goto V
	}
	af = c + 216
	ag = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aL = 1000000000
	m.StepsLeft = b - 1
	a1 = Fn6949(m, ag, aL, k+8)
	a = m.M
	b = m.StepsLeft
	bM = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bN = base.I64_div_u_s(bM, aL)
	if af == ag {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = bN
W:
	m.G0 = k + 16
	bO = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	v = Fn879(m, 8495925, 13, bO, 1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8581385
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = v + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a3
	m.StepsLeft = b - 1
	a4 = Fn5312(m, c+224, 0, 8426900, c+176)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ah = 0
	m.StepsLeft = b - 1
	J = Fn2969(m, f, 8518471, 1032, ah, ah)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if J == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	a8 = Fn2934(m, J, a6, a4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn2924(m, J, 3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
X:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ai&64 != 0 {
		goto q
	}
	if ai&128 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+224))
	m.StepsLeft = b - 1
	Fn5416(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
V:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn5416(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
D:
	q = ad
	goto E
Y:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto q
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if aK == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn5416(m, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
Z:
	m.G0 = c + 240
	m.StepsLeft = b
	return Q
n:
	Q = 0
	goto k
H:
	ak = 8581385
	goto I
J:
	d = am + 16
	goto K
e:
	ax = l - d
	goto M
d:
	ao = g + -5
	ap = g + -4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	L = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = L
		goto aa
	}
	au = ar
	N = L
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp != 0 {
		au = aw
		N = N + av
		goto ab
	}
	l = aw
	goto e
L:
	w = d + 1
	if w&3 == 0 {
		g = w
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bm == 0 {
		l = w
		goto e
	}
	x = d + 2
	if x&3 == 0 {
		g = x
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bn == 0 {
		l = x
		goto e
	}
	an = 3
	y = d + an
	if y&an == 0 {
		g = y
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bo == 0 {
		l = y
		goto e
	}
	K = d + 4
	if K&3 != 0 {
		l = K
		goto e
	}
	g = K
	goto d
o:
	m.StepsLeft = b - 1
	bw = Fn2478(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = h + 16
	m.StepsLeft = b - 1
	by = Fn5312(m, c+232, 0, 8427044, c+144)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto N
b:
	P = 0
	m.StepsLeft = b - 1
	Fn6840(m, P, 2, 8443622, P)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Q = P
	goto k
h:
	if j == 0 {
		goto n
	}
	if l4 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = j
	m.StepsLeft = b - 1
	bE = Fn5312(m, c+236, 0, 8430251, c+128)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
ad:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bG
	*(*int32)(unsafe.Add(a, _consts[5])) = 52
	if l4 == 0 {
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	Fn5416(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	aJ = 0
	m.StepsLeft = b - 1
	Fn6840(m, aJ, 2, 8564059, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Q = aJ
	goto k
af:
	if aE != 0 {
		e = A
		goto c
	}
	goto b
P:
	aG = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch aH + -10 {
	case 0, 3:
		goto b
	case 1, 2:
		e = aG
		goto c
	default:
	}
	if aH == 0 {
		goto b
	}
	e = aG
	goto c
Q:
	A = 2
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch aE + -10 {
	case 0:
	case 1, 2:
		e = A
		goto c
	case 3:
		goto b
	default:
		goto af
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	switch aF + -10 {
	case 0, 3:
		goto b
	case 1, 2:
		e = A
		goto c
	default:
	}
	if aF != 0 {
		e = A
		goto c
	}
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = j
	goto ad
}
func Fn2856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, I, J, K, L, h, N, O, P, Q, i, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, j int32
	var aj, ak, al, am, an, ao, ap, aq, k, ar, as, at, au, l, av, aw int32
	var ax, ay, n, az, aA, aB, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var p, bx, by, bz, bA, q, bB, bC, bD, bE, r, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, t, bX int32
	var bY, bZ, b0, b1, b2, u, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var v, cd, w, ce, x, cf, cg, ch, d, ci, y, z, cj, A, ck, c int32
	var cl, f, B, cm, cn, co, e, cp, g, C, cq, D, cr, cs, ct, E int32
	var cu int32
	var cv, cw, cx, cy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl, bn, bp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bt, bv, bx, bz, bB, bD, bF, bH, bJ, bL, bN, bP, bR, bT, bV
	_, _, _, _, _, _, _, _ = bX, bZ, b1, b3, b5, b7, b9, cb
	F = 0
	m.StepsLeft = a - 1
	G = Fn4859(m, 1416, F, 8397524, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[131])) = G
	base.MemoryFill(m, int32(11249176), int32(0), int32(48))
	*(*int32)(unsafe.Add(b, _consts[132])) = 8192
	m.StepsLeft = a - 1
	I = Fn176(m, 10146848, l1, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn238(m, 8521587, 8, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	N = Fn238(m, 8523811, 8, h, h, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn238(m, 8532806, 8, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	R = Fn238(m, 8529445, 7, i, i, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn238(m, 8519889, 7, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn238(m, 8526849, 7, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn238(m, 8534004, 7, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn238(m, 8521808, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn238(m, 8533237, 27, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn238(m, 8521434, 25, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn238(m, 8522662, 26, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn238(m, 8522635, 26, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = 6
	m.StepsLeft = a - 1
	aj = Fn238(m, 8533075, 24, j, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn238(m, 8522372, 22, 7, 1, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn238(m, 8531365, 21, 9, 1, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn238(m, 8533026, 23, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = 1
	m.StepsLeft = a - 1
	ar = Fn238(m, 8530805, 21, k, k, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn238(m, 8526460, 27, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 1
	m.StepsLeft = a - 1
	av = Fn238(m, 8526881, 27, l, l, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ax = Fn238(m, 8523866, 26, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 1
	m.StepsLeft = a - 1
	az = Fn238(m, 8533438, 18, n, n, l1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aB = Fn238(m, 8531026, 19, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn238(m, 8528098, 17, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = a - 1
	aF = Fn238(m, 8520769, 24, o, o, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn238(m, 8521852, 27, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn238(m, 8521830, 21, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn238(m, 8520888, 31, 127, 1, l1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn238(m, 8521057, 33, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn238(m, 8520952, 33, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn238(m, 8521022, 34, 57, 1, l1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn238(m, 8520920, 31, 121, 1, l1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn238(m, 8521163, 35, 9, 1, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aX = Fn238(m, 8521127, 35, 17, 1, l1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn238(m, 8521091, 35, 33, 1, l1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a1 = Fn238(m, 8520986, 35, 65, 1, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn238(m, 8524737, 31, 126, 1, l1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a5 = Fn238(m, 8524906, 33, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn238(m, 8524801, 33, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn238(m, 8524871, 34, 120, 1, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn238(m, 8524769, 31, 120, 1, l1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn238(m, 8525012, 35, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn238(m, 8524976, 35, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bh = Fn238(m, 8524940, 35, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn238(m, 8524835, 35, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bl = Fn238(m, 8553094, 25, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn238(m, 8554672, 27, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn238(m, 8554162, 27, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn238(m, 8553676, 27, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn238(m, 8553167, 27, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bv = Fn238(m, 8532722, 14, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = a - 1
	bx = Fn238(m, 8523717, 14, p, p, l1)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bz = Fn238(m, 8523782, 16, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	q = 1
	m.StepsLeft = a - 1
	bB = Fn238(m, 8521705, 14, q, q, l1)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bD = Fn238(m, 8551850, 15, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	r = 1
	m.StepsLeft = a - 1
	bF = Fn238(m, 8519846, 14, r, r, l1)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bH = Fn238(m, 8525770, 17, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bJ = Fn238(m, 8526353, 18, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bL = Fn238(m, 8526325, 18, 17, 1, l1)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	s = 1
	m.StepsLeft = a - 1
	bN = Fn238(m, 8525660, 19, s, s, l1)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bP = Fn238(m, 8520041, 18, 255, 1, l1)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bR = Fn238(m, 8527629, 18, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bT = Fn238(m, 8527589, 17, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bV = Fn238(m, 8528829, 11, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	t = 1
	m.StepsLeft = a - 1
	bX = Fn238(m, 8533993, 10, t, t, l1)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bZ = Fn238(m, 8532764, 18, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b1 = Fn238(m, 8527339, 20, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = 1
	m.StepsLeft = a - 1
	b3 = Fn238(m, 8529423, 21, u, u, l1)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b5 = Fn238(m, 8522859, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b7 = Fn238(m, 8522837, 21, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b9 = Fn238(m, 8532815, 11, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cb = Fn238(m, 8520155, 23, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn238(m, 8520145, 9, 0, 5, l1)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn238(m, 8519501, 11, 0, 5, l1)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	x = 0
	cf = *(*int32)(unsafe.Add(b, _consts[65]))
	cg = *(*int32)(unsafe.Add(b, uint32(cf)+312))
	ch = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	d = Fn222(m, v+24, cg, 2, base.B2i32(ch&-256 != 2147483392), x, x)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[65]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+332))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = z
	cj = *(*int32)(unsafe.Add(b, uint32(z)+4))
	if cj&64 != 0 {
		goto b
	}
	A = 262
c:
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = A
	ck = *(*int32)(unsafe.Add(b, uint32(y)+316))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = ck
	m.StepsLeft = a - 1
	c = Fn5420(m, 48)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 124554051584
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+45)) = uint8(f)
	cv = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = cv
	cw = *(*int64)(unsafe.Add(b, _consts[134]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = cw
	cx = *(*int64)(unsafe.Add(b, _consts[135]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = cx
	cy = *(*int64)(unsafe.Add(b, _consts[136]))
	*(*int64)(unsafe.Add(b, uint32(c)+37)) = cy
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 262
	B = *(*int32)(unsafe.Add(b, _consts[65]))
	cm = *(*int32)(unsafe.Add(b, uint32(B)+108))
	*(*int32)(unsafe.Add(b, uint32(d)+56)) = cm
	cn = *(*int32)(unsafe.Add(b, uint32(B)+312))
	co = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	e = Fn222(m, w+24, cn, 2, base.B2i32(co&-256 != 2147483392), f, f)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[65]))
	C = *(*int32)(unsafe.Add(b, uint32(g)+332))
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = C
	cq = *(*int32)(unsafe.Add(b, uint32(C)+4))
	if cq&64 != 0 {
		goto d
	}
	D = 262
e:
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = D
	cr = *(*int32)(unsafe.Add(b, uint32(g)+316))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = cr
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = c
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if cs&64 != 0 {
		E = j
		goto f
	}
	ct = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = ct + 1
	E = 262
f:
	*(*int32)(unsafe.Add(b, uint32(e)+72)) = E
	cu = *(*int32)(unsafe.Add(b, uint32(g)+108))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = cu
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	A = 6
	goto c
d:
	D = 6
	goto e
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, c, d, bj, bk, bl, bm, af, A, bn, ag, bo, ah, bp, bq, br int32
	var B, bs, bt, k, bu, bv, bw, bx, g, ai, C, by, aj, bz, ak, bA int32
	var bB, D, bC, bD, l, bE, bF, bG, bH, h, al, E, bI, am, bJ, an int32
	var bK, bL, F, bM, bN, bO, bP, bQ, G, bR, H, bS, bT, bU, bV, bW int32
	var ao, bX, bY, bZ, ap, b0, n, b1, aq, ar, I, J, as, at, b2, b3 int32
	var au, u, av, v, aw, ax, b4, K, b5, b6, ay, o, az, b7, b8, L int32
	var N, aA, b9, ca, cb, aB, cc, cd, aC, O, ce, aD, cf, aE, cg, ch int32
	var ci, cj, i, p, ck, aF, aG, P, Q, aH, aI, cl, cm, aJ, w, aK int32
	var x, aL, cn, q, co, aM, aN, R, S, aO, aP, cp, cq, aQ, y, aR int32
	var z, aS, aT, T, cr, aU, cs, aV, ct, cu, U, cv, cw, r, cx, cy int32
	var cz, cA, e, aW, V, cB, aX, cC, aY, cD, cE, W, cF, cG, cH, cI int32
	var cJ, X, cK, cL, cM, cN, aZ, a0, cO, cP, cQ, a1, cR, a2, cS, cT int32
	var cU, Y, cV, a3, Z, cW, a4, cX, a5, cY, cZ, aa, c0, c1, s, c2 int32
	var c3, c4, c5, j, a6, ab, c6, a7, c7, a8, c8, c9, ac, da, db, t int32
	var dc, dd, de, df, f, a9, ad, dg, ba, dh, bb, di, dj, ae, dk, dl int32
	var dm, dn, do, bc, dp, bd, be, dq, dr, ds, bf, dt, du, dv, bg, dw int32
	var dx, dy, dz, bh, dA, dB, dC int32
	var dD int64
	bi = m.G0
	c = bi - 112
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	m.StepsLeft = b - 1
	Fn5095(m, 11252712)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	if d == bl {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, _consts[138]))
	if d != bm {
		goto t
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	if af == A {
		ah = A
		goto u
	}
	m.StepsLeft = b - 1
	bn = Fn5173(m, af, A)
	a = m.M
	b = m.StepsLeft
	if bn&1 != 0 {
		goto v
	}
	ag = 11250216
w:
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bo
u:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[65]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+108))
	m.StepsLeft = b - 1
	B = Fn3563(m, ah, l0, br, bp, c+96)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bt != 6 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bu&64 != 0 {
		g = k
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bv + 1
	g = k
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	if ai == C {
		ak = C
		goto y
	}
	m.StepsLeft = b - 1
	by = Fn5173(m, ai, C)
	a = m.M
	b = m.StepsLeft
	if by&1 != 0 {
		goto z
	}
	aj = 11250216
A:
	bz = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bz
y:
	bA = *(*int32)(unsafe.Add(a, _consts[65]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	D = Fn3563(m, ak, l0, bB, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bD != 6 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bE&64 != 0 {
		h = l
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
	h = l
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	if al == E {
		an = E
		goto C
	}
	m.StepsLeft = b - 1
	bI = Fn5173(m, al, E)
	a = m.M
	b = m.StepsLeft
	if bI&1 != 0 {
		goto D
	}
	am = 11250216
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bJ
C:
	bK = *(*int32)(unsafe.Add(a, _consts[65]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = b - 1
	F = Fn3563(m, an, l0, bL, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bN != 4 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	G = bO
G:
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	if d == bR {
		goto H
	}
	H = 32832
I:
	m.StepsLeft = b - 1
	Fn3381(m, H, h, G, g)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	m.T0[bT].(func(*base.Module, int32, int32, int32, int32))(m, H, h, G, g)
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
	ao = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bY&64 != 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
b:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	if bh != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
g:
	m.G0 = c + 112
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
t:
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	if d == n {
		goto K
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b1&1 == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aq != 0 {
		goto M
	}
	aw = 0
N:
	if aw == 0 {
		goto O
	}
K:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+220))
	K = 0
	m.StepsLeft = b - 1
	Fn4818(m, b4, l0, ax, c+80, K, K, K)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b6 != 0 {
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ay != 10 {
		aB = ay
		goto P
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if az != 1 {
		goto Q
	}
	dD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dD
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
m:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	aB = cb
P:
	if aB&255 == 6 {
		goto R
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8472767, c+48)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[139]))
	if d == p {
		goto h
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ck&1 == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aF != 0 {
		goto T
	}
	aL = 0
U:
	if aL != 0 {
		goto h
	}
	cn = 0
	q = *(*int32)(unsafe.Add(a, _consts[142]))
	if d == q {
		goto h
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if co&1 == 0 {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aM != 0 {
		goto W
	}
	aS = 0
X:
	if aS == 0 {
		a2 = cn
		goto n
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, _consts[139]))
	if aT == T {
		aV = T
		goto Y
	}
	m.StepsLeft = b - 1
	cr = Fn5173(m, aT, T)
	a = m.M
	b = m.StepsLeft
	if cr&1 != 0 {
		goto Z
	}
	aU = 11250216
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cs
Y:
	ct = *(*int32)(unsafe.Add(a, _consts[65]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	U = Fn3563(m, aV, i, cu, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if cw != 6 {
		goto ab
	}
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cx&64 != 0 {
		e = r
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cy + 1
	e = r
o:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, _consts[139]))
	if aW == V {
		aY = V
		goto ac
	}
	m.StepsLeft = b - 1
	cB = Fn5173(m, aW, V)
	a = m.M
	b = m.StepsLeft
	if cB&1 != 0 {
		goto ad
	}
	aX = 11250216
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cC
ac:
	cD = *(*int32)(unsafe.Add(a, _consts[65]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.StepsLeft = b - 1
	W = Fn3563(m, aY, i, cE, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cG != 4 {
		goto af
	}
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	X = cH
ag:
	if e == 0 {
		a2 = X
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cN + aZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cM + aZ
	if cK != 0 {
		goto ah
	}
	a0 = 0
ai:
	m.StepsLeft = b - 1
	Fn3382(m, 2, a0, X, 8563506, c+32)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cP&64 != 0 {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	if a3 == Z {
		a5 = Z
		goto aj
	}
	m.StepsLeft = b - 1
	cW = Fn5173(m, a3, Z)
	a = m.M
	b = m.StepsLeft
	if cW&1 != 0 {
		goto ak
	}
	a4 = 11250216
al:
	cX = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cX
aj:
	cY = *(*int32)(unsafe.Add(a, _consts[65]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+116))
	m.StepsLeft = b - 1
	aa = Fn3563(m, a5, l0, cZ, 1, c+96)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if c1 != 6 {
		goto am
	}
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if c2&64 != 0 {
		j = s
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c3 + 1
	j = s
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	if a6 == ab {
		a8 = ab
		goto an
	}
	m.StepsLeft = b - 1
	c6 = Fn5173(m, a6, ab)
	a = m.M
	b = m.StepsLeft
	if c6&1 != 0 {
		goto ao
	}
	a7 = 11250216
ap:
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = c7
an:
	c8 = *(*int32)(unsafe.Add(a, _consts[65]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.StepsLeft = b - 1
	ac = Fn3563(m, a8, l0, c9, 1, c+96)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if db != 6 {
		goto aq
	}
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dc&64 != 0 {
		f = t
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dd + 1
	f = t
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[139]))
	if a9 == ad {
		bb = ad
		goto ar
	}
	m.StepsLeft = b - 1
	dg = Fn5173(m, a9, ad)
	a = m.M
	b = m.StepsLeft
	if dg&1 != 0 {
		goto as
	}
	ba = 11250216
at:
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dh
ar:
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	m.StepsLeft = b - 1
	ae = Fn3563(m, bb, l0, dj, 1, c+96)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if dl != 4 {
		goto au
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	bc = dm
av:
	if f != 0 {
		goto aw
	}
	be = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn3382(m, l1|32768, be, bc, 8449617, c)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dr&64 != 0 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
r:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if du&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	bw = Fn5123(m, B)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = bw
	goto i
v:
	ag = 11250092
	goto w
B:
	m.StepsLeft = b - 1
	bG = Fn5123(m, D)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	h = bG
	goto j
z:
	aj = 11250092
	goto A
F:
	m.StepsLeft = b - 1
	bP = Fn5109(m, F, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = bP
	goto G
D:
	am = 11250092
	goto E
H:
	H = 32772
	goto I
O:
	if d == 11250240 {
		goto b
	}
	if d == 11250568 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dx + 16
	m.StepsLeft = b - 1
	Fn5342(m, l1, 8430770, c+64)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
d:
	aw = v
	goto N
L:
	au = d
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == n)
	if u == n {
		v = av
		goto d
	}
	if u != 0 {
		au = u
		goto ay
	}
	v = av
	goto d
M:
	ar = aq + 1
	I = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ar + -1
	as = 0
	at = base.B2i32(J != as)
	if J == as {
		v = at
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+I)))
	if b3 != n {
		ar = J
		I = I + 4
		goto az
	}
	v = at
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(o))) = az + -1
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aA
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	if aA&65280 == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ca + 1
	goto m
R:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[139]))
	if aC == O {
		aE = O
		goto aA
	}
	m.StepsLeft = b - 1
	ce = Fn5173(m, aC, O)
	a = m.M
	b = m.StepsLeft
	if ce&1 != 0 {
		goto aB
	}
	aD = 11250216
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cf
aA:
	cg = *(*int32)(unsafe.Add(a, _consts[65]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+116))
	m.StepsLeft = b - 1
	Fn3555(m, aE, l0, ch, c+80)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto l
aB:
	aD = 11250092
	goto aC
n:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cU + Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cT + Y
	m.StepsLeft = b - 1
	Fn3382(m, 2, 0, a2, 8563506, c+Y)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
e:
	aL = x
	goto U
S:
	aJ = d
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = base.B2i32(w == p)
	if w == p {
		x = aK
		goto e
	}
	if w != 0 {
		aJ = w
		goto aD
	}
	x = aK
	goto e
T:
	aG = aF + 1
	P = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aG + -1
	aH = 0
	aI = base.B2i32(Q != aH)
	if Q == aH {
		x = aI
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+P)))
	if cm != p {
		aG = Q
		P = P + 4
		goto aE
	}
	x = aI
	goto e
f:
	aS = z
	goto X
V:
	aQ = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = base.B2i32(y == q)
	if y == q {
		z = aR
		goto f
	}
	if y != 0 {
		aQ = y
		goto aF
	}
	z = aR
	goto f
W:
	aN = aM + 1
	R = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aN + -1
	aO = 0
	aP = base.B2i32(S != aO)
	if S == aO {
		z = aP
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+R)))
	if cq != q {
		aN = S
		R = R + 4
		goto aG
	}
	z = aP
	goto f
ab:
	m.StepsLeft = b - 1
	cz = Fn5123(m, U)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	e = cz
	goto o
Z:
	aU = 11250092
	goto aa
af:
	m.StepsLeft = b - 1
	cI = Fn5109(m, W, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	X = cI
	goto ag
ad:
	aX = 11250092
	goto ae
ah:
	a0 = e
	goto ai
am:
	m.StepsLeft = b - 1
	c4 = Fn5123(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	j = c4
	goto p
ak:
	a4 = 11250092
	goto al
aq:
	m.StepsLeft = b - 1
	de = Fn5123(m, ac)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f = de
	goto q
ao:
	a7 = 11250092
	goto ap
au:
	m.StepsLeft = b - 1
	dn = Fn5109(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bc = dn
	goto av
as:
	ba = 11250092
	goto at
aw:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dp != 0 {
		goto aH
	}
	bd = 0
aI:
	be = bd
	goto ax
aH:
	bd = f
	goto aI
J:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dB&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, d, aR, N, O, aS, aT, aU, k, P, u, Q, R, v, f, aV int32
	var q, aW, aX, w, c, aY, aZ, a0, a1, a2, g, S, a3, x, T, U int32
	var V, W, X, y, h, a4, r, Y, a5, a6, z, A, a7, Z, B, aa int32
	var s, t, a8, ab, a9, ba, ac, C, ad, D, l, E, ae, bb, bc, i int32
	var bd, af, be, ag, bf, bg, bh, bi, ah, ai, bj, aj, ak, bk, bl, bm int32
	var bn, bo, F, al, bp, am, bq, br, bs, bt, bu, bv, bw, G, an, bx int32
	var by, n, bz, bA, bB, ao, bC, bD, bE, bF, bG, ap, bH, aq, ar, as int32
	var at, bI, bJ, bK, bL, bM, au, bN, bO, bP, av, bQ, bR, bS, bT, H int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aw, b4, e, b5, b6, ax int32
	var ay, b7, b8, az, b9, ca, cb, aA, cc, cd, ce, aB, cf, cg, ch, aC int32
	var ci, cj, o, ck, cl, cm, I, cn, co, cp, aD, aE, cq, aF, aG, j int32
	var aH, cr, cs, aI, ct, cu, aJ, aK, cv, p, cw, cx, cy, aL, cz, cA int32
	var aM, aN, cB, cC, cD, cE, J, aO, cF, cG, cH, K, aP, cI, cJ int32
	var cK, cL, L int64
	_, _, _, _, _ = a1, a5, bg, bC, cB
	aQ = m.G0
	d = aQ - 48
	m.G0 = d
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	N = aR & 33554431
	if N == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O | 256
	if l3&128 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O | 2097408
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aS != 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aT = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = aT
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if a0&64 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	a1 = Fn4884(m, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	g = l3 | base.B2i32(l3&7 == 0)
	if g&7297 != 129 {
		goto r
	}
	h = g | 2048
j:
	if h&512 == 0 {
		goto k
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
b:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bW&1 == 0 {
		e = l1
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+76)))
	if bY != 1 {
		aw = l1
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[93]))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b0&64 != 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b1 + 1
u:
	m.StepsLeft = b - 1
	b2 = m.T0[bZ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aw = b2
t:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if b4 != 0 {
		goto v
	}
	e = aw
s:
	if h&1 == 0 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b5&64 != 0 {
		o = e
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
	o = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ck = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cn&1 == I {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+76)))
	if cp != 1 {
		goto l
	}
	if base.I32_wrap_i64(int64(uint64(L)>>32))&4194304 != 0 {
		goto x
	}
	aF = c + 32
	aG = c + 24
y:
	j = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aH&16777216 == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	aI = m.T0[cs].(func(*base.Module, int32) int32)(m, cr)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, aI)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
m:
	aN = j + 8
	if uint32(aN) < uint32(aF) {
		j = aN
		goto z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	m.StepsLeft = b - 1
	cB = Fn5226(m, l0+84, e, d+32)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = b
	return c
q:
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(P-u) < 40 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 40
	q = u
C:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aW != 11 {
		c = q
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = aX & -4097
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if l3&16 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 67108864
	c = q
	goto d
a:
	m.StepsLeft = b
	return 0
B:
	Q = P - k
	R = 56
	if uint32(R) < uint32(Q) {
		goto E
	}
	v = R
F:
	m.StepsLeft = b - 1
	f = Fn5415(m, v)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + v
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	q = f + 16
	goto C
E:
	v = Q
	goto F
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 33554432
	c = q
	goto d
v:
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8501901, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cH + K
	if cG == 1 {
		goto H
	}
	aP = 64
I:
	m.StepsLeft = b - 1
	Fn5345(m, aP, 8390416, d+16)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + J
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + J
	if cD == 1 {
		goto K
	}
	aO = 64
L:
	m.StepsLeft = b - 1
	Fn5345(m, aO, 8483852, d)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = l3 & 7168
	if S == 0 {
		h = g
		goto j
	}
	if N == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g&7<<2)+uint32(_consts[144])))
	if uint32(S) < uint32(a3) {
		goto G
	}
	x = g & -7169
	T = 1025
	if g&T == T {
		goto M
	}
	U = g
N:
	V = 2050
	if l3&V == V {
		goto O
	}
	W = U
P:
	X = 4100
	if l3&X == X {
		goto Q
	}
	y = W
R:
	h = int32(uint32(y)>>7)&32 | y
	goto j
M:
	U = x
	goto N
O:
	W = x
	goto P
Q:
	y = x
	goto R
k:
	r = l0 + 84
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != 0 {
		z = Y
		goto S
	}
	m.StepsLeft = b - 1
	a5 = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = a6
S:
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(A+(a7|z)<<2)))
	if Z == -1 {
		goto n
	}
	B = A + Z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa == l1 {
		D = B
		goto o
	}
	s = B
	t = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a8 != z {
		goto f
	}
	if t == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != a9 {
		goto f
	}
	m.StepsLeft = b - 1
	ba = Fn7207(m, t+16, l1+16, ab)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		D = s
		goto o
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ac == -1 {
		goto n
	}
	C = A + ac
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad != l1 {
		s = C
		t = ad
		goto T
	}
	D = C
o:
	l = D
U:
	if h&16 == 0 {
		goto V
	}
	if l == 0 {
		goto W
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn5095(m, bb+ae<<4)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if i == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bd != l0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto c
	}
	if af&128 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	bg = Fn5247(m, r, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = bi
Y:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al + bp<<4
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(am))) = cK
	br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if br != 0 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bs != 1 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+76)))
	if bu != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	goto b
n:
	l = 0
	goto U
V:
	if l == 0 {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn5095(m, bx+(an+-32)&-16)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if n == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bz != l0 {
		goto g
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bA&64 != 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, n)
		a = m.M
		b = m.StepsLeft
	}
g:
	m.StepsLeft = b - 1
	bC = Fn5247(m, r, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bE+int32(uint32(bF+-32)>>2)&1073741820))) = c
p:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bS + (bT+-32)&-16
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(H))) = cL
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = base.B2i32(bV == 0)
	goto b
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + ai
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = bj << 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bk != ai {
		goto aa
	}
	m.StepsLeft = b - 1
	bl = Fn5423(m, ak, aj)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	F = bl
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	al = F
	goto Y
X:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
aa:
	m.StepsLeft = b - 1
	bn = Fn5417(m, ak, aj)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = bn
	goto ab
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = bG<<(uint(ap)%32) + 32
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = 1
	ar = bH + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	as = ar << (uint(ap) % 32)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bI != aq {
		goto ac
	}
	m.StepsLeft = b - 1
	bJ = Fn5423(m, at, as)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = bJ
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bN != 1 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	av = Fn5423(m, bO, bP<<2)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = av
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(av+bR<<2+-4))) = c
	goto p
ac:
	m.StepsLeft = b - 1
	bL = Fn5417(m, at, as)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	au = bL
	goto ad
w:
	if h&4 == 0 {
		goto ae
	}
	ax = 16
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b9&1 == az {
		aA = az
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+76)))
	aA = base.B2i32(cb == 1)
af:
	m.StepsLeft = b - 1
	cc = Fn4905(m, ay+ax, b8, e+ax, b7, aA)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	o = cc
	goto e
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cf&1 == aB {
		aC = aB
		goto ag
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+76)))
	aC = base.B2i32(ch == 1)
ag:
	m.StepsLeft = b - 1
	ci = Fn4905(m, 8558153, 1, e+16, ce, aC)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	o = ci
	goto e
x:
	aD = base.I32_wrap_i64(L)
	aE = aD + 4
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = aE + cq<<3
	aG = aE
	goto y
A:
	if aH&4194304 == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = aJ + 4
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	if cw&1 == 0 {
		goto ai
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	cy = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	aL = m.T0[cy].(func(*base.Module, int32) int32)(m, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, aL)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
ai:
	aM = p + 8
	if uint32(aM) < uint32(aK+cv<<3) {
		p = aM
		goto ah
	}
	goto m
K:
	aO = J
	goto L
H:
	aP = K
	goto I
}
func Fn3617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, Z, aa, ab, ac, u, F, d, h, a3, a4, G, a5, a6, ad int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, bl int32
	var bm, bn, bo, af, bp, bq, br, bs, bt, bu, r, i, ag, ah, ai, aj int32
	var bv, ak, bw, al, bx, am, k, by, bz, bA, l, bB, an, ao, ap, bC int32
	var H, aq, bD, v, bE, bF, t, ar, bG, bH, I, J, bI, as, bJ, bK int32
	var at, bL, bM, w, au, av, bN, aw, ax, ay, bO, bP, bQ, bR, az, x int32
	var bS, bT, aA, f, n, bU, bV, j, K, L, bW, y, aB, z, bX, N int32
	var O, aC, A, s, bY, aD, aE, bZ, aF, o, b0, aG, b1, b2, b3, b4 int32
	var aH, b5, aI, b6, g, aJ, b7, b8, P, Q, b9, aK, R, aL, B, C int32
	var ca, aM, cb, cc, aN, S, aO, T, U, aP, cd, ce, cf, cg, ch, ci int32
	var aQ, p, cj, ck, V, cl, aR, cm, aS, aT, D, cn, co, W, aU, cp int32
	var cq, cr, cs, aV, ct, cu, cv, cw, cx, cy, e, aW, aX, aY, cz, X int32
	var aZ, cA, E, cB int32
	var q, a0, Y, a1 float64
	var cC, cD, cE int64
	_ = b7
	a2 = m.G0
	c = a2 - 64
	m.G0 = c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch Z + -7 {
	case 0:
		aA = l1
		goto n
	default:
		u = l1
		F = Z
	case 3:
		goto y
	}
z:
	switch F + -6 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	if l3 == 3 {
		goto C
	}
	if F != 0 {
		w = u
		goto D
	}
	m.StepsLeft = b - 1
	Fn3620(m, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	w = 11252440
D:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if au != 10 {
		aw = w
		ax = au
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	ax = bN
E:
	ay = ax & 255
	switch ay {
	case 0:
		az = 8464064
		goto o
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	bR = Fn3416(m, ay)
	a = m.M
	b = m.StepsLeft
	x = bR
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430870, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return
n:
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = l2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch bU + -4 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	aG = -3
	if uint32(aG) < uint32(l3+aG) {
		goto M
	}
	m.StepsLeft = b - 1
	b1 = Fn3621(m, f, n, c+48, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aH = b1
N:
	switch aH + -4 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	if uint32(l3+-1) < 2 {
		goto Q
	}
	aI = 11252440
R:
	e = aI
b:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW&65280 == 0 {
		E = e
		goto p
	}
	if aW&255 != 10 {
		X = e
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = aX + 8
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if cz == 0 {
		E = aY
		goto p
	}
	X = aY
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA + 1
	E = X
p:
	cE = *(*int64)(unsafe.Add(a, uint32(E)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto c
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aa + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if ac == 7 {
		aA = ab
		goto n
	}
	u = ab
	F = ac
	goto z
T:
	m.StepsLeft = b - 1
	Fn3618(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
B:
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	m.StepsLeft = b - 1
	l = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l2, l3, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if l == 0 {
		goto U
	}
	if l0 == l {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if an&65280 == 0 {
		v = l
		goto q
	}
	if an&255 != 10 {
		H = l
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = ao + 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if bC == 0 {
		v = ap
		goto q
	}
	H = ap
W:
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bD + 1
	v = H
q:
	cC = *(*int64)(unsafe.Add(a, uint32(v)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
e:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	at = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3232(m, k)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
A:
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	h = l2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch a3 {
	case 0:
		goto Y
	case 1, 2, 3, 5:
		goto i
	case 4:
		goto Z
	case 6:
		goto aa
	default:
		goto T
	case 10:
		goto ab
	}
r:
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = 0
	if i < ai {
		goto ac
	}
	aj = i + ag
ad:
	if uint32(aj) <= uint32(ah) {
		goto ae
	}
	if l3 == 3 {
		am = ag
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512959, c+16)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	al = 11253836
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	am = 6
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	i = r
	goto r
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	r = bu
	goto f
ah:
	m.StepsLeft = b - 1
	bs = Fn5109(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	r = bs
	goto f
ab:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	h = br + 8
	goto X
i:
	if l3 == 3 {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bk&64 != 0 {
		goto ai
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
ai:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505325, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	af = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
Y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if be&64 != 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aj:
	m.StepsLeft = b - 1
	Fn3619(m, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bh&64 != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
aa:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(a4)
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(G)+16)))
	if 57 < a5 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ad = 0
	m.StepsLeft = b - 1
	a7 = Fn5102(m, G+16, a6, c+48, ad, 1, ad, c+60)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 4 {
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if a9 != 1 {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565367, c+32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = bc
	goto r
s:
	if l3 == 3 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3618(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
a:
	m.StepsLeft = b
	return
j:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bq != 5 {
		goto ah
	}
	q = *(*float64)(unsafe.Add(a, uint32(h)))
	if !(base.I64_reinterpret_f64(q)&9223372036854775807 <= 9218868437227405311) {
		r = 0
		goto f
	}
	if base.F64_gt(q, float64(2.147483647e+09)) != 0 {
		goto am
	}
	if base.F64_lt(q, float64(-2.147483648e+09)) == 0 {
		goto an
	}
am:
	a0 = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a0)), q)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ao
	}
	a1 = Y
ap:
	r = base.I32_trunc_sat_f64_u(a1)
	goto f
an:
	r = base.I32_trunc_sat_f64_s(q)
	goto f
ao:
	a1 = base.F64_add(base.F64_ceil(Y), a0)
	goto ap
ae:
	if -1 < i {
		ak = i
		goto aq
	}
	ak = ah + i
aq:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+ak+16))))
	al = 11253904 + bw<<2
	goto ag
ac:
	aj = ai - i
	goto ad
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
V:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bF != 10 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar != 1 {
		goto ar
	}
	cD = *(*int64)(unsafe.Add(a, uint32(t)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	m.StepsLeft = b - 1
	Fn5410(m, t)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	as = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if as&65280 == 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
	goto e
o:
	x = az
	goto h
G:
	az = 8477836
	goto o
F:
	x = 8481809
	goto h
H:
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	x = bQ + 16
	goto h
k:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = ci & 4
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l3 == 1 {
		goto as
	}
	if aQ == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(cj) <= uint32(p) {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = ck + p<<4
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if cl == 0 {
		aU = V
		goto u
	}
	e = V
	goto b
g:
	if l3 == 1 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ != 0 {
		P = aJ
		goto av
	}
	m.StepsLeft = b - 1
	b7 = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = b8
av:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Q+(b9|P)<<2)))
	if aK == -1 {
		goto v
	}
	R = Q + aK
	aL = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aL == g {
		T = R
		goto w
	}
	B = R
	C = aL
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ca != P {
		goto l
	}
	if C == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aM != cb {
		goto l
	}
	m.StepsLeft = b - 1
	cc = Fn7207(m, C+16, g+16, aM)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		T = B
		goto w
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aN == -1 {
		goto v
	}
	S = Q + aN
	aO = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aO != g {
		B = S
		C = aO
		goto aw
	}
	T = S
w:
	U = T
ax:
	if U != 0 {
		e = U
		goto b
	}
	aP = 11252440
	switch l3 {
	default:
	case 1, 4:
		goto ay
	case 2:
		goto az
	case 3, 5:
		e = aP
		goto b
	}
	m.StepsLeft = b - 1
	Fn3611(m, g)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aP
	goto b
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	n = b0 + 8
	goto I
K:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	K = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < K {
		g = j
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 47 < K {
		goto aA
	}
	if K != 45 {
		g = j
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bW+-58)&255) < 246 {
		g = j
		goto g
	}
aA:
	y = j + 16
	aB = c + 60
	z = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	N = base.B2i32(bX == 45)
	O = int32(*(*int8)(unsafe.Add(a, uint32(y+N))))
	if uint32(L) < 2 {
		goto aB
	}
	if O == 48 {
		o = z
		goto d
	}
aB:
	aC = L - N
	if 10 < aC {
		o = z
		goto d
	}
	if O < 51 {
		goto aC
	}
	if aC == 10 {
		o = z
		goto d
	}
aC:
	A = N + 1
	s = O + -48
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = s
	if L != A {
		goto aE
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bY != 45 {
		goto aF
	}
	aD = 0
	if s+-1 < aD {
		o = aD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0 - s
aG:
	o = 1
d:
	if o != 0 {
		goto k
	}
	g = j
	goto g
J:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bV
	goto k
aE:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	aF = (bZ + -48) & 255
	if 9 < uint32(aF) {
		o = z
		goto d
	}
	A = A + 1
	s = s*10 + aF
	goto aD
aF:
	aE = 0
	if s < aE {
		o = aE
		goto d
	}
	goto aG
M:
	m.StepsLeft = b - 1
	b3 = Fn3622(m, f, n, c+48, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aH = b3
	goto N
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b6
	goto k
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = b5
	goto g
Q:
	aI = 0
	goto R
ay:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	cg = Fn5230(m, f, g)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = cg
	goto b
v:
	U = 0
	goto ax
az:
	m.StepsLeft = b - 1
	ce = Fn3610(m, f, g)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = ce
	goto b
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	cx = Fn3608(m, f, cw)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = cx
	goto b
as:
	if aQ == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(cr) <= uint32(p) {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = cs + p<<4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if ct != 0 {
		e = aV
		goto b
	}
x:
	m.StepsLeft = b - 1
	cu = Fn5243(m, f, p)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = cu
	goto b
u:
	switch l3 {
	case 0:
		goto aI
	default:
		e = aU
		goto b
	case 2:
		goto aH
	case 3, 5:
		goto m
	}
t:
	aU = 0
	goto u
at:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = aR + (cm|p)<<2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != -1 {
		goto aK
	}
	W = 0
aL:
	if W != 0 {
		e = W
		goto b
	}
	goto t
aK:
	D = aR + aT
	cn = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cn != p {
		goto aM
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if co == 0 {
		W = D
		goto aL
	}
aM:
	aS = D + 12
	goto aJ
m:
	e = 11252440
	goto b
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn3609(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, g, be, W, ao, ap, bf, aq, h, bg, bh, r, bi, X, ar, Y int32
	var as, bj, x, y, Z, bk, bl, bm, bn, bo, at, k, K, z, bp, bq int32
	var br, bs, bt, A, B, bu, bv, au, bw, i, av, bx, by, d, bz, bA int32
	var C, aw, o, D, ax, aa, ab, bB, ay, bC, az, bD, bE, bF, L, aA int32
	var bG, aB, bH, s, aC, E, bI, N, ac, bJ, bK, O, ad, bL, bM, aD int32
	var ae, aE, bN, P, j, bO, af, e, F, bP, bQ, bR, bS, t, bT, u int32
	var ag, aF, bU, bV, aG, aH, bW, G, bX, bY, bZ, aI, aJ, b0, Q, b1 int32
	var b2, aK, aL, b3, b4, R, ah, b5, aM, b6, aN, ai, H, b7, b8, b9 int32
	var ca, aj, cb, cc, cd, ce, v, cf, cg, aO, ch, aP, ci, cj, aQ, ck int32
	var cl, cm, aR, S, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var ak, cz, cA, cB, cC, cD, cE, al, aS, cF, cG, cH, cI, cJ, cK, aT int32
	var aU, cL, aV, aW, aX, cM, cN, cO, cP, aY, T, cQ, cR, cS, cT, cU int32
	var aZ, cV, cW, cX, cY, l, n, cZ, c0, c1, c2, p, c3, c4, a0, c5 int32
	var c6, am, c7, c8, c9, da, db, dc, I, J, dd, a1, a2, a3, de, c int32
	var f, df, w, dg, dh, di, a4, U, an, dj, dk, q, dl, a5, dm, a6 int32
	var dn, a7, do, a8, a9, dp, ba, dq, bb, dr, bc, ds, dt, V int32
	var du, dv int64
	_ = c9
	bd = m.G0
	g = bd - 48
	m.G0 = g
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = l0 + be
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ao != 10 {
		aq = ao
		h = W
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = bf
	h = ap + 8
w:
	switch aq&255 + -7 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aT != 10 {
		aV = h
		aW = aT
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	aV = aU + 8
	aW = cL
z:
	aX = aW & 255
	switch aX {
	case 0:
		aY = 8464064
		goto n
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 8:
		goto C
	}
	m.StepsLeft = b - 1
	cP = Fn3416(m, aX)
	a = m.M
	b = m.StepsLeft
	T = cP
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
D:
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	if cR == 0 {
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cS&6 == 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cT)+8)) = 0
c:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = dt
i:
	m.G0 = g + 48
	m.StepsLeft = b
	return V
b:
	if f&255 == 10 {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = df
E:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if di != 8 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = l0 + a4
	if U == c {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dj + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if dk == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5094(m, q)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(U))) = an
	bc = a4
I:
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 778
G:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = ds + 28
	goto i
f:
	cZ = *(*int32)(unsafe.Add(a, _consts[145]))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+c0)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ+c1*12)+4)) = P + 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c2 == 0 {
		c = l
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if p != 0 {
		goto J
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = l0 + c4
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3
	c = l
	f = n
	goto b
j:
	l = j
	n = af
	goto f
K:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cY + 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	c = k
	f = z
	goto b
d:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = l1 + cU
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if cV != 1 {
		V = aZ
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn3659(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	V = cW
	goto i
y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bw == 8582548 {
		goto L
	}
	i = 0
M:
	if i != 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = *(*int32)(unsafe.Add(a, uint32(av)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	m.StepsLeft = b - 1
	d = m.T0[by].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0+bA)+12))
	aw = *(*int32)(unsafe.Add(a, _consts[145]))
	o = aw + C*12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == d {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ax == C {
		L = D
		goto p
	}
	aa = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == C {
		goto P
	}
	ab = aw + aa*12
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB != d {
		goto Q
	}
	if 4294967293 < uint32(D+-1) {
		goto q
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D)+10)))
	if ay == 255 {
		goto q
	}
	bC = ay + -1
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(bC)
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if az == 255 {
		goto R
	}
	bD = az + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bD)
R:
	du = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o))) = du
	m.StepsLeft = b - 1
	Fn5219(m, C)
	a = m.M
	b = m.StepsLeft
o:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = aE
	j = bN + aE*24
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bO) <= uint32(P) {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if af == 0 {
		goto g
	}
	if af != 12 {
		goto T
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	m.StepsLeft = b - 1
	bR = Fn3124(m, bP, bQ, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto g
	}
	if F&255 == 10 {
		l = e
		n = F
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if bT&64 == 0 {
		goto U
	}
	u = t
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = (e - u + -32) >> 4
	if ag < 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if bU <= ag {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aF)+180))
	aG = *(*int32)(unsafe.Add(a, uint32(bV+ag<<2)))
	if aG == 0 {
		aJ = u
		goto s
	}
	Q = aG
k:
	ai = Q
W:
	if ai == 0 {
		l = e
		n = F
		goto f
	}
	H = ai
X:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if b7&128 == 0 {
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ca + aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b9 + aj
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427917, g+aj)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cc&6 == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cd)+8)) = 0
	goto c
x:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+bg)+12))
	m.StepsLeft = b - 1
	r = Fn5220(m, bh, h)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(ar) < uint32(r) {
		goto Z
	}
	Y = ar
aa:
	as = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if bj&4 == 0 {
		goto ab
	}
	x = as + r<<4
	y = r
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if Z != 0 {
		goto ad
	}
	x = x + 16
	y = y + 1
	goto ac
a:
	m.StepsLeft = b
	return 0
Z:
	Y = r
	goto aa
ab:
	k = as + r*24
	K = r
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == K {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z != 0 {
		goto af
	}
	k = k + 24
	K = K + 1
	goto ae
ad:
	bk = *(*int32)(unsafe.Add(a, _consts[145]))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+bl)+12))
	*(*int32)(unsafe.Add(a, uint32(bk+bm*12)+4)) = y + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		c = x
		f = Z
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bo
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	c = x
	f = Z
	goto b
af:
	bp = *(*int32)(unsafe.Add(a, _consts[145]))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0+bq)+12))
	*(*int32)(unsafe.Add(a, uint32(bp+br*12)+4)) = K + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bs == 0 {
		c = k
		f = z
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + bt
	B = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if B == 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(k+16)))
		*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(A))) = bu
		c = k
		f = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bv&64 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 6
	c = k
	f = z
	goto b
N:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+68))
	aR = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aR
	S = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if aR == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if cp == 0 {
		goto ag
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cq&6 == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = 0
	goto c
L:
	i = au
	goto M
p:
	if 4294967293 < uint32(L+-1) {
		goto u
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if aA == 255 {
		goto u
	}
	bG = aA + -1
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(bG)
u:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aB == 255 {
		goto ah
	}
	bH = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bH)
ah:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aC) < uint32(s) {
		goto ai
	}
	E = aC
aj:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bI&4 == 0 {
		goto ak
	}
	N = s
	ac = s<<4 | 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == N {
		ae = E
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+ac))))
	if bK != 0 {
		aD = N
		goto v
	}
	N = N + 1
	ac = ac + 16
	goto al
P:
	m.StepsLeft = b - 1
	Fn5219(m, C)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	L = bF
	goto p
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aa = bE
	goto O
ai:
	E = s
	goto aj
l:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	goto o
v:
	ae = aD
	goto l
ak:
	O = s
	ad = s*24 + 8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == O {
		ae = E
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+ad))))
	if bM != 0 {
		aD = O
		goto v
	}
	O = O + 1
	ad = ad + 24
	goto am
g:
	P = P + 1
	j = j + 24
	goto S
T:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if cj == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if aQ == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ck = Fn3124(m, aP, aQ, 1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto j
	}
	goto g
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+180))
	aK = *(*int32)(unsafe.Add(a, uint32(b2+(e-t+-32)>>2)))
	if aK != 0 {
		H = aK
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+100))
	R = b4
	ah = b3 * 24
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto ao
	}
	aN = 0
ap:
	ai = aN
	goto W
s:
	m.StepsLeft = b - 1
	b0 = Fn3233(m, aJ, e)
	a = m.M
	b = m.StepsLeft
	Q = b0
	goto k
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+180))
	aI = *(*int32)(unsafe.Add(a, uint32(bZ+(e-G+-32)>>2)))
	if aI != 0 {
		Q = aI
		goto k
	}
	aJ = G
	goto s
r:
	aH = 0
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bW < aH {
		Q = aH
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn109(m, u)
	a = m.M
	b = m.StepsLeft
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	if bX&64 != 0 {
		u = G
		goto V
	}
	goto aq
ao:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if b5 == 0 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b6 == e-t {
		aN = aM
		goto ap
	}
ar:
	R = R + 24
	ah = ah + -24
	goto an
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if ce&33554431 == 0 {
		l = e
		n = F
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	dv = *(*int64)(unsafe.Add(a, uint32(e)))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dv
	aO = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	m.StepsLeft = b - 1
	Fn3630(m, v+24, H)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	l = e
	n = aO
	goto f
t:
	cy = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	ak = m.T0[cy].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	if cA == 0 {
		goto as
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cB&6 == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cC)+8)) = 0
	goto c
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != -1 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	if cv == 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cw&6 == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cx)+8)) = 0
	goto c
as:
	if ak == 0 {
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cD == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = l0 + cE
	aS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aS == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, i, al)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if cG == 0 {
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cH&6 == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cI)+8)) = 0
	goto c
m:
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = ak
	f = cK
	goto b
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	goto m
n:
	T = aY
	goto h
B:
	aY = 8477836
	goto n
A:
	T = 8481809
	goto h
C:
	cM = *(*int32)(unsafe.Add(a, uint32(aV)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	T = cO + 16
	goto h
J:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if c5 == 0 {
		goto au
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + c6
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if c7&64 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 6
	c = l
	f = n
	goto b
au:
	m.StepsLeft = b - 1
	c9 = Fn4906(m, p, g+44, g+40, g+36)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	I = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	J = Fn5415(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	a2 = J + 16
	if I == a1 {
		goto aw
	}
	base.MemoryCopy(m, a2, dc, I)
aw:
	a3 = l0 + db
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(a3))) = J
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+I))) = uint8(de)
	c = l
	f = n
	goto b
av:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 262
	c = l
	f = n
	goto b
F:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = dq + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+bb))) = dr
	bc = bb
	goto I
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a6 != 26 {
		a8 = q
		a9 = a6
		goto ax
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if dn&2 == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	do = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = a7
	a9 = do
ax:
	if a9&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, a8)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, o, B, C, h, D, c, aW, aX, Q, R, aY, S, p, q, T int32
	var U, aZ, r, V, W, a0, a1, s, a2, a3, a4, X, a5, Y, a6, Z int32
	var d, aa, ab, a7, ac, a8, a9, ba, ad, bb, bc, bd, be, E, bf, bg int32
	var ae, bh, e, bi, F, bj, bk, af, bl, ag, i, bm, G, t, j, bn int32
	var bo, ah, bp, bq, ai, H, aj, br, ak, al, k, am, an, ao, ap, aq int32
	var ar, as, at, bs, bt, au, I, av, aw, J, bu, bv, ax, u, bw, K int32
	var bx, v, by, bz, ay, bA, az, bB, aA, bC, bD, L, bE, w, bF, bG int32
	var aB, bH, aC, bI, aD, bJ, bK, bL, x, bM, bN, g, N, bO, y, bP int32
	var bQ, aE, bR, aF, bS, aG, bT, bU, aH, bV, aI, bW, bX, bY, aJ, bZ int32
	var b0, aK, l, aL, b1, aM, b2, aN, b3, b4, aO, b5, b6, b7, aP, z int32
	var aQ, O, b8, n, b9, aR, ca, cb, cc, cd, ce, aS, P, cf, cg, ch int32
	var A, ci, cj, aT, aU, f int32
	var ck, cl int64
	_ = ce
	aV = m.G0
	o = aV - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto m
	}
	s = 0
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[147])) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a4&16 != 0 {
		goto o
	}
	X = 212
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+X)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Y
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if s != 0 {
		goto q
	}
	Z = 7
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Z
	if s != 0 {
		goto s
	}
	d = 10170688
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if a6&64 != 0 {
		goto u
	}
	aa = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aa
	ab = B & 134217728
	if ab == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a7 != 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a9
i:
	if h != 11253396 {
		goto x
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = ae
	*(*int32)(unsafe.Add(a, _consts[149])) = ae
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bi != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if F&1 == 0 {
		af = F
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+F)))
	af = bk
A:
	if af != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(i) <= uint32(bm) {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if bn&1 != 0 {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bo + j*28
D:
	ah = G << 4
	bp = *(*int32)(unsafe.Add(a, uint32(t)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+56))
	ai = bp + bq
	if ai != j {
		goto E
	}
	H = l0 + ah + 41
	aj = j - G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if br != 0 {
		goto j
	}
	ak = aj + 1
	if ak != 0 {
		H = H + -16
		aj = ak
		goto F
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if uint32(au) <= uint32(i) {
		goto G
	}
	I = i<<4 + l0 + 56
	av = i - au
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	aw = av + 1
	if aw != 0 {
		I = I + 16
		av = aw
		goto H
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if J&1 == 0 {
		ax = J
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+J)))
	ax = bv
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ax
	*(*int32)(unsafe.Add(a, _consts[147])) = l0
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	if u != 1426 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if bx&260 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if v == 0 {
		goto d
	}
	if v&1 == 0 {
		ay = v
		goto K
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+v)))
	ay = bz
K:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bA == 1 {
		goto L
	}
	az = 11164416
M:
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bB<<2
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bC == 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn384(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	f = bw | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return f
m:
	m.StepsLeft = b - 1
	c = Fn5201(m, D)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5205(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = l0 + 48
	R = 4
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = Q
	q = aY + S<<(uint(R)%32)
	T = S
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int64)(unsafe.Add(a, uint32(p)))
	U = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(p+U)))
	*(*int32)(unsafe.Add(a, uint32(q+U))) = aZ
	*(*int64)(unsafe.Add(a, uint32(q))) = ck
	r = T + 1
	V = 16
	W = p + V
	if W != Q+D<<(uint(R)%32) {
		p = W
		q = q + V
		T = r
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 - a0 + r
	s = c
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	X = 216
	goto p
q:
	Z = 775
	goto r
s:
	d = s
	goto t
u:
	aa = 6
	goto v
w:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(ba) {
		goto O
	}
	E = d
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5260(m, E, bf, 117)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto i
O:
	m.StepsLeft = b - 1
	ad = Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		E = ad
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + -1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = be
	goto k
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto y
e:
	aP = 1
	z = *(*int32)(unsafe.Add(a, _consts[147]))
	if z == 0 {
		f = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aQ == 0 {
		f = aP
		goto b
	}
	O = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if b8 == O {
		f = O
		goto b
	}
	if B&131072 != 0 {
		f = O
		goto b
	}
	if B&2097152 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3232(m, n)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
f:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cd&4 == 0 {
		goto Q
	}
	ce = 312
	aS = *(*int32)(unsafe.Add(a, _consts[151]))
	P = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, _consts[152])) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, _consts[153])) = cg
	*(*int32)(unsafe.Add(a, _consts[151])) = P
	m.StepsLeft = b - 1
	Fn5416(m, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
R:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	if ci == 0 {
		goto S
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if cj == 149 {
		aU = A
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = A
	aT = 11253092
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	aU = aT
T:
	f = aU | 1
	goto b
z:
	*(*int32)(unsafe.Add(a, _consts[147])) = l0
	if C != 0 {
		goto U
	}
	g = o
V:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bO&260 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if y == 0 {
		goto g
	}
	if y&1 == 0 {
		aE = y
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+y)))
	aE = bQ
W:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bR == 1 {
		goto X
	}
	aF = 11164416
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aE + bS<<2
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bT == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn384(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, _consts[154]))
	if aH != 0 {
		aI = aH
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aI = bV
Z:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[155]))
	if l0 != bX {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	if bY != 0 {
		goto ab
	}
	aJ = g
ac:
	m.StepsLeft = b - 1
	Fn389(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[147])) = b0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK == 0 {
		goto ad
	}
	l = l0 + 48
	aL = aK
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if b1 == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
l:
	aO = aL + -1
	if aO != 0 {
		l = l + 16
		aL = aO
		goto ae
	}
ad:
	if ab == 0 {
		goto af
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3653(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
af:
	if g != o {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
C:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bt&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + i*28
	goto c
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bs | 524288
	goto c
E:
	al = j - G
	k = l0 + ah
	am = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = k + (ai-j)<<4
	ao = 40
	ap = k + ao
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = aq
	ar = 32
	cl = *(*int64)(unsafe.Add(a, uint32(k+ar)))
	*(*int64)(unsafe.Add(a, uint32(an+ar))) = cl
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	as = aq | am
	at = al + 1
	if at != 0 {
		al = at
		k = k + -16
		am = as
		goto ag
	}
	if as&65280 == 0 {
		goto c
	}
	goto j
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bE&260 != 0 {
		x = u
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if w == 0 {
		x = u
		goto h
	}
	if w&1 == 0 {
		aB = w
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+w)))
	aB = bG
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bH == 1 {
		goto ai
	}
	aC = 11164416
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bI<<2
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bJ == 3 {
		x = u
		goto h
	}
	m.StepsLeft = b - 1
	Fn384(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[150]))
	x = bL
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bM | 131072
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto e
L:
	az = 11164420
	goto M
ai:
	aC = 11164420
	goto aj
U:
	g = C
	goto V
X:
	aF = 11164420
	goto Y
ab:
	aJ = 0
	goto ac
P:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cb&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
Q:
	*(*int32)(unsafe.Add(a, _consts[152])) = l0
	goto R
S:
	f = A + 28 | 1
	goto b
}
func Fn4795(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, aI, aJ, aK, aL, aM, d, aN, aO, aP, N, j, g, O, aQ, aR int32
	var r, h, aS, P, aT, Q, aU, aV, l, aW, aX, R, aY, n, aZ, a0 int32
	var S, a1, e, a2, a3, T, a4, a5, a6, a7, a8, a9, U, ba, bb, V int32
	var W, bc, bd, X, Y, Z, aa, ab, be, bf, bg, ac, ad, bh, s, D int32
	var bi, t, bj, u, bk, ae, af, bl, ag, bm, ah, bn, ai, E, F, aj int32
	var bo, c, bp, bq, ak, br, bs, bt, bu, bv, bw, bx, v, G, by, o int32
	var bz, bA, al, bB, am, bC, bD, an, bE, p, H, bF, i, bG, ao, bH int32
	var ap, bI, aq, bJ, ar, as, bK, bL, bM, bN, bO, bP, bQ, bR, bS, f int32
	var bT, bU, at, bV, bW, bX, bY, bZ, b0, w, I, b1, x, b2, y, b3 int32
	var au, av, b4, aw, b5, b6, ax, b7, q, b8, J, b9, ca, z, cb, A int32
	var B, cc, ay, az, cd, aA, ce, k, aB, cf, aC, aD, aE, aF, C, K int32
	var L, cg, ch, ci, cj, ck, aG, cl int32
	_ = aH
	aH = 741
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	aJ = aI | 4
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(aJ)
	m.StepsLeft = b - 1
	Fn4854(m, 11252816)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, _consts[157])) = uint8(aL)
	if l0 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5256(m, 11252608)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if aN != 1 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5259(m, d, 2674)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
x:
	m.StepsLeft = b - 1
	Fn5095(m, 11252712)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[160]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	s = ad*24 + bh + -24
	D = ad
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto o
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if bi == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bj == 1 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if u == 0 {
		goto c
	}
	if u&1 == 0 {
		af = u
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(bk+u)))
	if ae == 0 {
		goto c
	}
	af = ae
z:
	m.StepsLeft = b - 1
	Fn5253(m, af)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if ag&1 == 0 {
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bm+ag))) = 0
c:
	s = s + -24
	D = D + -1
	goto y
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn3229(m, 11253020, l0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	aB = *(*int32)(unsafe.Add(a, _consts[161]))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aB
	aC = 24
	aD = cf * aC
	aE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aF = aE + aD
	C = aF + -12
	K = aB*aC - aD
	L = aF
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(L+-16))))
	if cg == 0 {
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ch + -1
	ci = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(aE+(ci|cj)<<2))) = ck
C:
	aG = -24
	C = C + aG
	K = K + 24
	L = L + aG
	goto B
w:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = N
	g = aP + N*24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto p
	}
	O = g + -24
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+-16))))
	if aQ == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[161]))
	if j == aR {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aS == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l == 0 {
		goto k
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aW&64 != 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if n == 0 {
		goto l
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aZ&64 != 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	S = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if e == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a2&64 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	T = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5251(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a8&64 != 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	U = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
s:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb + -1
	V = j*24 + -24
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	X = W + (bc|bd)<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if V == Y {
		goto F
	}
	Z = Y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = W + Z
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != V {
		Z = ab
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = be
q:
	j = j + -1
	g = O
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	goto x
E:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
F:
	bf = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bf
	goto q
o:
	ah = *(*int32)(unsafe.Add(a, _consts[162]))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	E = ai
	F = bn + ai*24
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto I
	}
	aj = F + -24
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F+-16))))
	if bo == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bp == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3012(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
J:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ak == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+ak)))
	if bs == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3013(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
f:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bS != 2 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if f == 0 {
		goto m
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bT&64 != 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	at = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5251(m, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bW&128 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 0
m:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if bY&64 == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = b0
	I = bZ * 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto N
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if b1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b2 != 2 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if y == 0 {
		goto b
	}
	if y&1 == 0 {
		av = y
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(b3+y)))
	if au == 0 {
		goto b
	}
	av = au
O:
	m.StepsLeft = b - 1
	Fn5253(m, av)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if aw&1 == 0 {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b5+aw))) = 0
b:
	w = w + 24
	I = I + -24
	goto M
A:
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = 0
	goto c
e:
	E = E + -1
	F = aj
	goto H
I:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if bL == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn5095(m, 11252912)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
Q:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if bN == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5095(m, 11252928)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
R:
	m.StepsLeft = b - 1
	Fn101(m, 11252944, 0, 1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn101(m, 11252960, 80, 1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn101(m, 11252976, 80, 1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto j
K:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bu != 2 {
		goto m
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bv&128 != 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+144))
	v = bx
	G = bw * 24
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto T
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if by == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bz != c {
		goto t
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
t:
	v = v + 24
	G = G + -24
	goto S
T:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = an
	H = bE << 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if bF == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn5094(m, i)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	p = p + 16
	H = H + -16
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap != 26 {
		ar = ap
		as = i
		goto W
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bI&2 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bJ
	as = aq
W:
	if ar&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, as)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto g
L:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto n
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if b6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	q = ax
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == ax+b7*24 {
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if b8 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if b9 != c {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if ca == 0 {
		goto h
	}
	z = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 8 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)+36))
	A = *(*int32)(unsafe.Add(a, uint32(cb+z)))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if B == 0 {
		goto i
	}
	if B&1 == 0 {
		az = B
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(cc+B)))
	if ay == 0 {
		goto i
	}
	az = ay
Z:
	m.StepsLeft = b - 1
	Fn5253(m, az)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if aA&1 == 0 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ce+aA))) = 0
i:
	z = z + 4
	goto Y
P:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = 0
	goto b
h:
	q = q + 24
	goto X
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = 0
	goto i
	goto j
}
func Fn4797(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aF, b, I, s, h, t, A, aG, aH, aI, aJ, aK, aL, aM, J int32
	var K, i, u, L, aN, aO, v, aP, aQ, aR, aS, aT, N, O, e, d int32
	var B, P, aU, aV, f, n, Q, aW, R, S, T, U, w, C, D, aX int32
	var aY, aZ, a0, a1, V, o, W, a2, X, Y, Z, aa, x, E, F, a3 int32
	var a4, a5, a6, a7, ab, a8, g, a9, ba, bb, bc, bd, ac, p, j, ad int32
	var be, bf, y, bg, bh, bi, bj, ae, bk, bl, af, ag, bm, bn, ah, ai int32
	var aj, ak, al, bo, bp, k, bq, am, q, l, an, br, bs, z, bt, bu int32
	var bv, ao, bw, bx, ap, aq, by, bz, ar, as, at, au, av, bA, bB, aw int32
	var ax, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ay, bN, bO, bP int32
	var az, bQ, aA, bR, aB, aC, G, aD, aE, bS, H, bT, bU, bV, bW int32
	var bX int64
	_, _ = aK, aS
	r = 0
	aF = m.G0
	b = aF - 368
	m.G0 = b
	I = -1
	s = r
	h = r
	t = r
	A = r
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch I + -1 {
	case 0:
		e = s
		d = h
		B = t
		P = A
		goto l
	case 1:
		i = s
		u = t
		L = A
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h
	aG = t & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aG)
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[165]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = 256
	aL = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = b + 192
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	J = b + 192
	K = b + 12
	if K == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	i = aL
	u = base.B2i32(aJ == aH) & (aM ^ 1)
	L = 0
m:
	if L != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h
	aN = u & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aN)
	m.StepsLeft = c - 1
	Fn330(m)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, _consts[166])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	v = u & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(v)
	m.StepsLeft = c - 1
	Fn4795(m, v)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(v)
	m.StepsLeft = c - 1
	Fn3180(m)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(v)
	m.StepsLeft = c - 1
	Fn3297(m)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 256
	aT = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = b + 16
	N = b + 16
	O = b + 12
	if O == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	e = i
	d = aT
	B = u
	P = 0
l:
	if P != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	aU = B & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aU)
	m.StepsLeft = c - 1
	Fn137(m, 11249468, 2675)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	f = B & 1
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	Q = *(*int32)(unsafe.Add(a, _consts[167]))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Q
	R = 24
	S = aW * R
	T = *(*int32)(unsafe.Add(a, uint32(n)+16))
	U = T + S
	w = U + -12
	C = Q*R - S
	D = U
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == 0 {
		goto t
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D+-16))))
	if aX == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aY + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(T+(aZ|a0)<<2))) = a1
u:
	V = -24
	w = w + V
	C = C + 24
	D = D + V
	goto s
v:
	m.G0 = b + 368
	m.StepsLeft = c
	return
a:
	bR = int32(m.ExcTag)
	bX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bR == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	m.StepsLeft = c
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[169])) = aA
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn3573(m)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if a9 != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5259(m, g, 2676)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	bb = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = c - 1
	Fn5259(m, bb, 2677)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(aw) <= 11252472 {
		goto z
	}
	ax = aw + -4
	*(*int32)(unsafe.Add(a, _consts[170])) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = c - 1
	Fn5251(m, bC)
	a = m.M
	c = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	bE = *(*int32)(unsafe.Add(a, _consts[170]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = c - 1
	Fn5411(m, bF)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	o = *(*int32)(unsafe.Add(a, _consts[162]))
	W = *(*int32)(unsafe.Add(a, _consts[171]))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	X = 24
	Y = a2 * X
	Z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aa = Z + Y
	x = aa + -12
	E = W*X - Y
	F = aa
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+-16))))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a4 + -1
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(Z+(a5|a6)<<2))) = a7
B:
	ab = -24
	x = x + ab
	E = E + 24
	F = F + ab
	goto A
y:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = ac
	j = bd + ac*24
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 0 {
		goto d
	}
	ad = j + -24
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j+-16))))
	if be == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, _consts[167]))
	if p == bf {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	y = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = c - 1
	Fn3008(m, bg)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bi&64 != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5416(m, y)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bl + -1
	af = p*24 + -24
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	ah = ag + (bm|bn)<<2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if af == ai {
		goto D
	}
	aj = ai
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = ag + aj
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if al != af {
		aj = al
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+-12)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bo
e:
	p = p + -1
	j = ad
	goto C
d:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	am = *(*int32)(unsafe.Add(a, uint32(k)+20))
	q = am
	l = bq + am*24
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q == 0 {
		goto g
	}
	an = l + -24
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+-16))))
	if br == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, _consts[171]))
	if q == bs {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	z = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	m.StepsLeft = c - 1
	Fn3014(m, an)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bu&64 != 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5416(m, z)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bx + -1
	ap = q*24 + -24
	aq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l+-8)))
	ar = aq + (by|bz)<<2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ap == as {
		goto G
	}
	at = as
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = aq + at
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if av != ap {
		at = av
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+-12)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bA
h:
	q = q + -1
	l = an
	goto F
D:
	bp = *(*int32)(unsafe.Add(a, uint32(j+-12)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	goto c
G:
	bB = *(*int32)(unsafe.Add(a, uint32(l+-12)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5251(m, 11252652)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn97(m, 11252944)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn97(m, 11252960)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn97(m, 11252976)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn106(m, 11253036)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn3226(m, 11253020)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[172]))
	if ay == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5251(m, ay)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	bO = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = c - 1
	Fn5411(m, bO)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
I:
	az = *(*int32)(unsafe.Add(a, _consts[145]))
	if az == 11253200 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(f)
	m.StepsLeft = c - 1
	Fn5416(m, az)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
w:
	aB = int32(bX)
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = b + 12
	aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aE == 0 {
		goto j
	}
	if aD == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if bS == aD {
		goto J
	}
	H = 0
K:
	if H != 0 {
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+367)))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+360))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+356))
		I = H
		s = bU
		h = bV
		t = bT
		A = aC
		goto k
	}
	m.StepsLeft = c - 1
	Fn6904(m, G, aC)
	a = m.M
	c = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	H = aE
	goto K
}
func Fn4931(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, d, c, f, a6, a7, Y, a8, Z, a9, aa, ba, bb, ab, bc, bd int32
	var be, ac, bf, ad, bg, ae, bh, af, bi, ag, bj, bk, bl, ah, bm, ai int32
	var bn, B, bo, aj, bp, ak, al, bq, am, br, bs, an, ao, bt, ap, bu int32
	var bv, bw, bx, by, aq, bz, bA, bB, bC, ar, C, bD, bE, bF, bG, D int32
	var bH, bI, bJ, bK, bL, bM, bN, as, bO, at, bP, bQ, bR, bS, au, bT int32
	var bU, av, aw, bV, ax, ay, bW, bX, bY, bZ, az, E, b0, F, b1, b2 int32
	var b3, b4, b5, l, b6, g, b7, b8, b9, n, r, ca, cb, cc, aA, cd int32
	var aB, ce, aC, aD, s, cf, cg, j, G, ch, aE, ci, h, e, H, I int32
	var cj, aF, t, aG, u, ck, J, K, aH, v, k, cl, aI, aJ, cm, aK int32
	var i, w, cn, co, cp, aL, cq, aM, cr, aN, aO, x, cs, ct, L, aP int32
	var cu, cv, N, O, cw, aQ, P, aR, y, z, cx, aS, cy, cz, aT, Q int32
	var aU, R, aV, o, S, cA, aW, cB, cC, aX, T, cD, cE, U, cF, cG int32
	var cH, A, aY, cI, cJ, cK, cL, cM, cN, cO, aZ, cP, cQ, p, cR, cS int32
	var cT, cU, cV, cW, a0, cX, a1, cY, cZ, V, c0, c1, a2, c2, q, c3 int32
	var c4, c5, c6, c7, c8, a3, c9, da, db, dc, W, X, dd, de, df, dg int32
	var dh, di, dj, dk, a4, dl, dm, dn, do, dp, dq, dr, ds int32
	_, _ = bj, cu
	a5 = m.G0
	d = a5 - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch f + -512 {
	case 0:
		goto q
	case 1, 2:
		goto r
	case 3, 4, 6, 7, 8, 14, 16, 17:
		goto b
	case 5:
		goto s
	case 9:
		goto t
	case 10, 11:
		goto u
	case 12, 13:
		goto v
	case 15:
		goto w
	case 18:
		goto x
	default:
	}
	switch f + -257 {
	case 0:
		goto y
	case 1:
		goto b
	case 2, 3:
		goto z
	case 4:
		goto A
	default:
	}
	switch f + -128 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if f == 0 {
		goto D
	}
	if f == 269 {
		goto E
	}
	if f == 275 {
		goto F
	}
	if f == 549 {
		goto G
	}
	if f == 771 {
		goto H
	}
	if f != 777 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
I:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dq = Fn421(m, d+16)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq
	goto b
A:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if dl != 64 {
		goto b
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	dn = Fn4943(m, d+16, dm, a4+8)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto b
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
B:
	W = 0
	X = c + 12
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dd) <= uint32(W) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4931(m, X)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	W = W + 1
	X = X + 4
	goto J
F:
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	db = Fn4942(m, d+16, da)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto c
	}
	goto b
s:
	a1 = c + 8
	m.StepsLeft = b - 1
	Fn4931(m, a1)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if c0 != 64 {
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if c1 != 6 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if c2 != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4940(m, a2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.StepsLeft = b - 1
	c5 = Fn4941(m, d+16, q, c4)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if c7&64 != 0 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
g:
	if c5 != 0 {
		goto c
	}
	goto b
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+2)))
	m.StepsLeft = b - 1
	p = Fn4938(m, cP, cQ, d+12)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	cT = Fn4939(m, d+16, p, cS)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cV&64 != 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
h:
	if cT != 0 {
		goto c
	}
	goto b
D:
	m.StepsLeft = b - 1
	cN = Fn4937(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto c
	}
	goto b
C:
	m.StepsLeft = b - 1
	cL = Fn4936(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	goto b
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ == 0 {
		goto I
	}
	az = c + 12
	E = c + 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b0&1 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if b1 != 512 {
		goto i
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	b3 = b2 | 1
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(b3)
i:
	m.StepsLeft = b - 1
	Fn4931(m, E)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4931(m, az)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if b6 != 64 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b7 != 64 {
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	switch b8 + -6 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto b
	}
H:
	as = c + 8
	m.StepsLeft = b - 1
	Fn4931(m, as)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bP == 64 {
		goto M
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bQ == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
N:
	m.StepsLeft = b - 1
	Fn4931(m, c+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
x:
	ar = c + 8
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bD != 512 {
		goto O
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	bF = bE | 1
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bF)
O:
	m.StepsLeft = b - 1
	Fn4931(m, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bH == 64 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if bz != 64 {
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bB = Fn4935(m, d+16, bA, aq+8)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto c
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if bu != 64 {
		goto b
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	bw = Fn4934(m, d+16, bv, ap+8)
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
v:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ah = c + 12
	m.StepsLeft = b - 1
	Fn4931(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bn != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn5140(m, ai+8)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bp = base.B2i32(aj == 525)
	if B^bp != 0 {
		goto Q
	}
	if aj == 525 {
		goto R
	}
	ak = 2
S:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	goto c
u:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = c + 12
	m.StepsLeft = b - 1
	Fn4931(m, ac)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bg != 64 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bh != 64 {
		goto b
	}
	af = 8
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bi == 522 {
		goto T
	}
	ag = 85
U:
	m.StepsLeft = b - 1
	bj = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, d+16, ae+af, ad+af)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	Fn4931(m, c+8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Y = c + 12
	m.StepsLeft = b - 1
	Fn4931(m, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if a9 != 64 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if ba != 64 {
		goto b
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ab = 8
	m.StepsLeft = b - 1
	bc = Fn4933(m, d+16, bb, Z+ab, aa+ab)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
T:
	ag = 84
	goto U
Q:
	al = *(*int32)(unsafe.Add(a, uint32(ah)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bq != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn5140(m, al+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bs != 525 {
		goto V
	}
	if (B|am)&1 != 0 {
		goto W
	}
	an = 2
X:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	goto c
R:
	ak = 3
	goto S
V:
	if B&am != 0 {
		goto Y
	}
	ao = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	goto c
W:
	an = 3
	goto X
Y:
	ao = 3
	goto Z
P:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if bJ != 1 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4931(m, c+12)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
M:
	au = 8
	m.StepsLeft = b - 1
	bT = Fn5140(m, at+au)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto ab
	}
	av = au
ac:
	aw = as + av
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bV != 0 {
		goto ad
	}
	ax = -4
ae:
	ay = aw + ax
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW
	m.StepsLeft = b - 1
	Fn4931(m, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
ab:
	av = 4
	goto ac
ad:
	ax = 0
	goto ae
K:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch cC + -4 {
	case 0:
		goto af
	default:
		goto b
	case 2:
		goto ag
	}
L:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch b9 + -4 {
	case 0:
		goto ah
	default:
		goto b
	case 2:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < H {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 47 < H {
		goto ai
	}
	if H != 45 {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((cj+-58)&255) < 246 {
		goto e
	}
ai:
	aF = 16
	t = e + aF
	aG = d + aF
	u = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	J = base.B2i32(ck == 45)
	K = int32(*(*int8)(unsafe.Add(a, uint32(t+J))))
	if uint32(I) < 2 {
		goto aj
	}
	if K == 48 {
		i = u
		goto d
	}
aj:
	aH = I - J
	if 10 < aH {
		i = u
		goto d
	}
	if K < 51 {
		goto ak
	}
	if aH == 10 {
		i = u
		goto d
	}
ak:
	v = J + 1
	k = K + -48
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	if I != v {
		goto am
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cl != 45 {
		goto an
	}
	aI = 0
	if k+-1 < aI {
		i = aI
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - k
ao:
	i = 1
d:
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cn&4 == 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(co) <= uint32(w) {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = cp + w<<4
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if cq != 0 {
		L = aL
		goto k
	}
j:
	L = 0
k:
	o = L
aq:
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	if aW&65280 == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cB + 1
	goto c
ah:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ca&4 == 0 {
		goto ar
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(cb) <= uint32(r) {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = cc + r<<4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if cd != 0 {
		j = aA
		goto m
	}
l:
	j = 0
m:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	if aE&65280 == 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ci + 1
	goto c
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aC = aB + (ce|r)<<2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == -1 {
		goto l
	}
	s = aB + aD
	cf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cf != r {
		goto at
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if cg == 0 {
		j = s
		goto m
	}
at:
	aC = s + 12
	goto as
e:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != 0 {
		N = aP
		goto au
	}
	m.StepsLeft = b - 1
	cu = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = cv
au:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(O+(cw|N)<<2)))
	if aQ == -1 {
		goto n
	}
	P = O + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aR == e {
		R = P
		goto o
	}
	y = P
	z = aR
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cx != N {
		goto f
	}
	if z == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS != cy {
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn7207(m, z+16, e+16, aS)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		R = y
		goto o
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aT == -1 {
		goto n
	}
	Q = O + aT
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aU != e {
		y = Q
		z = aU
		goto av
	}
	R = Q
o:
	aV = R
aw:
	o = aV
	goto aq
am:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t+v))))
	aK = (cm + -48) & 255
	if 9 < uint32(aK) {
		i = u
		goto d
	}
	v = v + 1
	k = k*10 + aK
	goto al
an:
	aJ = 0
	if k < aJ {
		i = aJ
		goto d
	}
	goto ao
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = aM + (cr|w)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == -1 {
		goto j
	}
	x = aM + aO
	cs = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cs != w {
		goto ay
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ct == 0 {
		L = x
		goto k
	}
ay:
	aN = x + 12
	goto ax
n:
	aV = 0
	goto aw
p:
	if A < 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if uint32(cI) <= uint32(A) {
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+A)+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 6
	cK = *(*int32)(unsafe.Add(a, uint32(cJ<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cK
	goto c
ag:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(T)+16)))
	if 57 < cD {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = 0
	m.StepsLeft = b - 1
	cF = Fn5102(m, T+16, cE, d+12, U, 1, U, U)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 4 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = cH
	goto p
af:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	A = aX
	goto p
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, K, V, aS, k, W, aT, aU, X, aV, aW, aX, aY, aZ, Y int32
	var a0, a1, D, a2, Z, a3, y, g, E, a4, aa, ab, a5, L, a6, v int32
	var a7, a8, a9, ba, bb, ac, bc, bd, ad, be, ae, bf, bg, af, bh, N int32
	var F, d, f, c, e, w, bi, bj, p, bk, ag, bl, ah, bm, ai, bn int32
	var aj, ak, bo, bp, al, am, bq, z, br, bs, q, bt, an, bu, ao, bv int32
	var ap, bw, aq, ar, bx, by, as, at, bz, O, P, bA, au, bB, bC, bD int32
	var av, bE, aw, bF, r, bG, bH, s, bI, ax, bJ, ay, bK, az, bL, aA int32
	var aB, bM, bN, aC, bO, A, bP, bQ, x, bR, aD, bS, aE, aF, bT, bU int32
	var B, aG, bV, bW, aH, bX, i, bY, aI, aJ, bZ, t, b0, aK, b1, aL int32
	var b2, aM, b3, aN, aO, b4, h, l, j, n, b5, aP, b6, Q, G, H int32
	var R, I, J, b7, b8, aQ, b9, o, C, S, ca, cb, aR, cc, u int32
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch T + -6 {
	case 0:
		goto z
	default:
		k = l1
		W = T
	case 4:
		goto A
	}
B:
	if W != 8 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	X = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if X == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aV = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto f
	}
i:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return u
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto C
	}
	if l0 != N {
		goto D
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		Q = f
		G = c
		H = e
		goto k
	}
D:
	if l0 != l1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = bp & 64
	if e == 0 {
		goto F
	}
	if al != 0 {
		goto G
	}
	am = 262
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
p:
	R = 0
	if f == R {
		u = R
		goto b
	}
	I = c
	J = R
I:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		o = I
		C = J
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		o = I
		C = J
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = I
	C = J
g:
	if C == 0 {
		goto i
	}
	S = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ca&64 != 0 {
		u = S
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		u = S
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = S
	goto b
l:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch a4 + -6 {
	case 0:
		L = l2
		goto q
	default:
		v = l2
	case 4:
		goto J
	}
K:
	if E != 0 {
		goto r
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
r:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ac == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bc = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, y, v)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto i
	}
s:
	m.StepsLeft = b - 1
	ad = Fn5118(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ad == 0 {
		goto L
	}
	ae = 1
	N = v
	F = y
	d = g
	f = ae
	c = ad
	e = ae
	goto j
t:
	y = k
	g = D
	E = Z
	goto l
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1
	g = a3
	E = 0
	goto l
A:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = U + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if V != 6 {
		k = K
		W = V
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	y = K
	g = aS
	E = 0
	goto l
f:
	m.StepsLeft = b - 1
	D = Fn5118(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if D != 0 {
		goto M
	}
	if l1 == l0 {
		u = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 8 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if Y == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto i
	}
	goto f
a:
	m.StepsLeft = b
	return 0
M:
	Z = 1
	if l0 != k {
		goto t
	}
	if k != l2 {
		goto t
	}
	N = l2
	F = l2
	d = D
	f = Z
	c = D
	e = 0
	goto j
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = L
	F = y
	d = g
	f = E
	c = a6
	e = 0
	goto j
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = aa + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if a5 != 6 {
		v = ab
		goto K
	}
	L = ab
	goto q
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	af = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	if l1 == l0 {
		u = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
k:
	if Q == 0 {
		o = G
		C = H
		goto g
	}
	I = G
	J = H
	goto I
C:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto N
	}
	if l0 != F {
		goto O
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		Q = f
		G = c
		H = e
		goto k
	}
O:
	if l0 != l1 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn5094(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = by & 64
	if f == 0 {
		goto Q
	}
	if as != 0 {
		goto R
	}
	at = 262
S:
	O = at
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	o = c
	C = e
	goto g
E:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah != 26 {
		aj = ah
		ak = p
		goto T
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bm&2 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = bn
	ak = ai
T:
	if aj&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
F:
	if al == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto p
G:
	am = 6
	goto H
U:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto p
N:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(w) <= uint32(-25-z) {
		goto V
	}
	if f&base.B2i32(P&64 == 0) != 1 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	au = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if e == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bC&64 != 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
m:
	aw = 0
	m.StepsLeft = b - 1
	Fn5351(m, aw, 8396130, aw)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l1 == l0 {
		u = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ao != 26 {
		aq = ao
		ar = q
		goto W
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bv&2 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bw
	ar = ap
W:
	if aq&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
Q:
	if as != 0 {
		O = 6
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	O = 262
	goto v
R:
	at = 6
	goto S
V:
	r = z + w
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0 != F {
		goto X
	}
	if f == 0 {
		aC = P
		goto Y
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = bN
Y:
	if aC&64 != 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	A = Fn5417(m, d, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bQ & -513
	B = A
y:
	if d != c {
		h = B
		l = 0
		j = c
		n = e
		goto c
	}
	aG = 0
	if e == aG {
		goto n
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
n:
	h = B
	l = aG
	j = B
	n = 0
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b5 | P&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aP = h + 16
	if z == 0 {
		goto aa
	}
	base.MemoryCopy(m, aP+w, j+16, z)
aa:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+r))) = uint8(b6)
	Q = l
	G = j
	H = n
	goto k
X:
	m.StepsLeft = b - 1
	i = Fn5415(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if w == aI {
		goto ab
	}
	aJ = 16
	base.MemoryCopy(m, i+aJ, d+aJ, w)
ab:
	if l0 != l1 {
		h = i
		l = f
		j = c
		n = e
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		h = i
		l = f
		j = c
		n = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = i
	l = f
	j = c
	n = e
	goto c
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay != 26 {
		aA = ay
		aB = s
		goto ad
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if bK&2 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bL
	aB = az
ad:
	if aA&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5072(m, aB)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn5415(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bS + 1
	if aE == aD {
		goto ae
	}
	aF = 16
	base.MemoryCopy(m, x+aF, d+aF, aE)
ae:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		B = x
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + -1
	B = x
	goto y
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL != 26 {
		aN = t
		aO = aL
		goto af
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if b2&2 == 0 {
		h = i
		l = f
		j = c
		n = e
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = b3
af:
	if aO&-1008 != 0 {
		h = i
		l = f
		j = c
		n = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = i
	l = f
	j = c
	n = e
	goto c
}
func Fn5417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, c, a9, ba, bb, bc, ag, bd, be, bf, bg, d, bh, ah, f, o int32
	var ai, y, p, aj, g, bi, z, ak, A, bj, al, am, B, an, ao, ap int32
	var aq, q, C, bk, bl, ar, as, bm, bn, D, bo, at, E, au, bp, F int32
	var r, av, G, bq, aw, ax, H, ay, az, aA, s, I, br, bs, aB, aC int32
	var bt, bu, J, bv, aD, K, aE, bw, aF, aG, e, aH, t, aI, k, bx int32
	var L, by, aJ, l, u, aK, bz, aL, aM, v, N, O, aN, aO, bA, aP int32
	var P, Q, aQ, bB, R, aR, bC, w, S, j, aS, i, n, T, bD, aT int32
	var U, V, aU, bE, W, aV, aW, bF, bG, aX, X, bH, aY, bI, Y, aZ int32
	var a0, bJ, a1, a2, x, Z, aa, a3, a4, bK, ab, ac, a5, ad, ae, af int32
	var a6, bL, bM, bN, bO, bP, h, a7, bQ, bR int32
	a8 = 0
	c = *(*int32)(unsafe.Add(a, _consts[165]))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 == a8 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return bb
g:
	ag = l0 & 2097151
	if ag != 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bd = Fn5376(m, c, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		m.StepsLeft = b
		return bd
	}
a:
	m.StepsLeft = b
	return 0
h:
	d = l0 & -2097152
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != c {
		goto j
	}
	ah = 8
	if uint32(ah) < uint32(l1) {
		goto k
	}
	f = ah
l:
	o = int32(uint32(ag) >> 12)
	ai = d | o<<2
	y = *(*int32)(unsafe.Add(a, uint32(ai)+416))
	if -1 < y {
		goto m
	}
	p = y & 31
	aj = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	if uint32(g) < uint32(f) {
		goto n
	}
	if p == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	if uint32(bi) <= uint32(f) {
		goto c
	}
	z = f + -1
	if 64 < uint32(l1) {
		goto o
	}
	A = int32(uint32(z) >> 3)
p:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = A << 2
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[173])))
	B = bj + am
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(an) {
		goto q
	}
	ao = B
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = c + 20
	aq = ap + al
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(q+am+-4)))
	ar = bk ^ bl
	as = 16711935
	if C != base.I32_rotr(ar&as, int32(8))|base.I32_rotr(ar, int32(24))&as {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	D = q
v:
	if f == 0 {
		goto w
	}
	base.MemoryCopy(m, D, l0, f)
w:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo - g
	at = ap + p<<2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	au = 16711935
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g+-4))) = base.I32_rotr(E&au, int32(8)) | base.I32_rotr(E, int32(24))&au ^ bp
	*(*int32)(unsafe.Add(a, uint32(at))) = l0
	m.StepsLeft = b
	return D
i:
	m.StepsLeft = b - 1
	bf = Fn5382(m, c, l0, l1, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b
	return bf
b:
	if uint32(h) < uint32(l1) {
		goto x
	}
	a7 = l1
y:
	m.StepsLeft = b - 1
	bQ = Fn5383(m, c, l0, f, a7)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b
	return bQ
z:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = l1
	goto l
c:
	m.StepsLeft = b
	return l0
m:
	if l0&4095 != 0 {
		goto z
	}
	e = y << 12 & 4190208
	if 2089983 < uint32(l1+-3073) {
		h = e
		goto b
	}
	aH = f + 4095
	t = aH & 4190208
	if t == e {
		goto c
	}
	aI = ai + 416
	k = int32(uint32(aH) >> 12)
	if uint32(e) <= uint32(t) {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = e - t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx - L
	*(*int32)(unsafe.Add(a, uint32(aI))) = k | 1073741824
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = int32(uint32(L) >> 12)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by + aJ
	l = k + o
	u = d + 352
	if L != 4096 {
		goto C
	}
	aK = u + int32(uint32(l)>>3)&262140
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bz & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
n:
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	F = f + -1
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 64 < uint32(l1) {
		goto D
	}
	G = int32(uint32(F) >> 3)
E:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = G << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[173])))
	H = bq + ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(r) {
		goto F
	}
	ay = H
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = c + 20
	aA = az + aw
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	if s == 0 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I == 0 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(s+ax+-4)))
	aB = br ^ bs
	aC = 16711935
	if I != base.I32_rotr(aB&aC, int32(8))|base.I32_rotr(aB, int32(24))&aC {
		goto A
	}
I:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	J = s
J:
	if g == 0 {
		goto K
	}
	base.MemoryCopy(m, J, l0, g)
K:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv - g
	aD = az + p<<2
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	aE = 16711935
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g+-4))) = base.I32_rotr(K&aE, int32(8)) | base.I32_rotr(K, int32(24))&aE ^ bw
	*(*int32)(unsafe.Add(a, uint32(aD))) = l0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aF) < uint32(r) {
		goto L
	}
	aG = aF
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	m.StepsLeft = b
	return J
o:
	ak = base.I32_clz(z)
	A = int32(uint32(z)>>(uint(29-ak)%32)) - ak<<2 + 104
	goto p
q:
	ao = an
	goto r
s:
	m.StepsLeft = b - 1
	bm = Fn5377(m, c, A)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = bm
	goto v
D:
	av = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-av)%32)) - av<<2 + 104
	goto E
F:
	ay = r
	goto G
H:
	m.StepsLeft = b - 1
	bt = Fn5377(m, c, G)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = bt
	goto J
L:
	aG = r
	goto M
B:
	S = k + o
	if 512 < uint32(S) {
		h = e
		goto b
	}
	j = d + 352
	aS = int32(uint32(e) >> 12)
	i = aS + o
	n = int32(uint32(i) >> 5)
	T = k - aS
	if T != 1 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bD)>>(uint(i)%32))&1 == 0 {
		goto d
	}
	h = e
	goto b
C:
	aL = l & 31
	aM = 5
	v = int32(uint32(l) >> (uint(aM) % 32))
	N = l + aJ + -1
	O = int32(uint32(N) >> (uint(aM) % 32))
	if v == O {
		goto O
	}
	aN = v << 2
	aO = u + aN
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA & int32(int64(aP<<(uint(aL)%32))^int64(aP))
	P = v - O + 1
	Q = aN + d + 356
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	P = P + 1
	Q = Q + 4
	goto P
O:
	aR = u + v<<2
	bC = *(*int32)(unsafe.Add(a, uint32(aR)))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bC & (int32(uint32(w)>>(uint(N^w)%32))&(w<<(uint(aL)%32)) ^ w)
	m.StepsLeft = b
	return l0
Q:
	aQ = u + O<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bB & (int32(uint32(R)>>(uint(N^R)%32)) ^ R)
	m.StepsLeft = b
	return l0
d:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = bI + (t - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Y) < uint32(aZ) {
		goto R
	}
	a0 = Y
S:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bJ - T
	if T != 1 {
		goto T
	}
	ae = int32(1) << (uint(i) % 32)
	af = int32(uint32(i) >> 5)
e:
	a6 = j + af<<2
	bL = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bL | ae
	*(*int32)(unsafe.Add(a, uint32(aI))) = k | 1073741824
	goto c
N:
	aT = i & 31
	U = S + -1
	V = int32(uint32(U) >> 5)
	if n == V {
		goto U
	}
	aU = n << 2
	bE = *(*int32)(unsafe.Add(a, uint32(j+aU)))
	if int32(uint32(bE)>>(uint(aT)%32)) != 0 {
		h = e
		goto b
	}
	W = aU + d + 356
	aV = n - V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV + 1
	if aW == 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if bF != 0 {
		h = e
		goto b
	}
	W = W + 4
	aV = aW
	goto V
f:
	if aY != 0 {
		h = e
		goto b
	}
	goto d
U:
	X = -1
	bH = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	aY = X << (uint(aT) % 32) & int32(uint32(X)>>(uint(U^X)%32)) & bH
	goto f
W:
	bG = *(*int32)(unsafe.Add(a, uint32(j+V<<2)))
	aX = -1
	aY = bG & int32(uint32(aX)>>(uint(U^aX)%32))
	goto f
R:
	a0 = aZ
	goto S
T:
	a1 = i & 31
	a2 = 5
	x = int32(uint32(i) >> (uint(a2) % 32))
	Z = S + -1
	aa = int32(uint32(Z) >> (uint(a2) % 32))
	if x == aa {
		goto X
	}
	a3 = x << 2
	a4 = j + a3
	bK = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(bK) | int64(int32(-1)<<(uint(a1)%32)))
	ab = x - aa + 1
	ac = a3 + d + 356
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	ab = ab + 1
	ac = ac + 4
	goto Y
X:
	ad = -1
	ae = ad << (uint(a1) % 32) & int32(uint32(ad)>>(uint(Z^ad)%32))
	af = x
	goto e
Z:
	a5 = -1
	ae = int32(uint32(a5) >> (uint(Z^a5) % 32))
	af = aa
	goto e
x:
	a7 = h
	goto y
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, c, bb, bc, bd, be, ai, bf, bg, bh, bi, d, bj, aj, f, o int32
	var ak, y, p, al, g, bk, z, am, A, bl, an, ao, B, ap, aq, ar int32
	var as, q, C, bm, bn, at, au, bo, bp, D, E, bq, av, F, aw, br int32
	var G, r, ax, H, bs, ay, az, I, aA, aB, aC, s, J, bt, bu, aD int32
	var aE, bv, bw, K, L, bx, aF, N, aG, by, aH, aI, e, aJ, t, aK int32
	var k, bz, O, bA, aL, l, u, aM, bB, aN, aO, v, P, Q, aP, aQ int32
	var bC, aR, R, S, aS, bD, T, aT, bE, w, U, j, aU, i, n, V int32
	var bF, aV, W, X, aW, bG, Y, aX, aY, bH, bI, aZ, Z, bJ, a0, bK int32
	var aa, a1, a2, bL, a3, a4, x, ab, ac, a5, a6, bM, ad, ae, a7, af int32
	var ag, ah, a8, bN, bO, bP, bQ, bR, h, a9, bS, bT int32
	ba = 0
	c = *(*int32)(unsafe.Add(a, _consts[165]))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb == ba {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b
	return bd
g:
	ai = l0 & 2097151
	if ai != 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bf = Fn5376(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		m.StepsLeft = b
		return bf
	}
a:
	m.StepsLeft = b
	return 0
h:
	d = l0 & -2097152
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj != c {
		goto j
	}
	aj = 8
	if uint32(aj) < uint32(l1) {
		goto k
	}
	f = aj
l:
	o = int32(uint32(ai) >> 12)
	ak = d | o<<2
	y = *(*int32)(unsafe.Add(a, uint32(ak)+416))
	if -1 < y {
		goto m
	}
	p = y & 31
	al = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[173])))
	if uint32(g) < uint32(f) {
		goto n
	}
	if p == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[174])))
	if uint32(bk) <= uint32(f) {
		goto c
	}
	z = f + -1
	if 64 < uint32(l1) {
		goto o
	}
	A = int32(uint32(z) >> 3)
p:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = A << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	B = bl + ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(ap) {
		goto q
	}
	aq = B
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = c + 20
	as = ar + an
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	if q == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(q+ao+-4)))
	at = bm ^ bn
	au = 16711935
	if C != base.I32_rotr(at&au, int32(8))|base.I32_rotr(at, int32(24))&au {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	D = q
v:
	if uint32(f) < uint32(l2) {
		goto w
	}
	E = l2
x:
	if E == 0 {
		goto y
	}
	base.MemoryCopy(m, D, l0, E)
y:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq - g
	av = ar + p<<2
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	aw = 16711935
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g+-4))) = base.I32_rotr(F&aw, int32(8)) | base.I32_rotr(F, int32(24))&aw ^ br
	*(*int32)(unsafe.Add(a, uint32(av))) = l0
	m.StepsLeft = b
	return D
i:
	m.StepsLeft = b - 1
	bh = Fn5382(m, c, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b
	return bh
b:
	if uint32(h) < uint32(l2) {
		goto z
	}
	a9 = l2
A:
	m.StepsLeft = b - 1
	bS = Fn5383(m, c, l0, f, a9)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = b
	return bS
B:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = l1
	goto l
c:
	m.StepsLeft = b
	return l0
m:
	if l0&4095 != 0 {
		goto B
	}
	e = y << 12 & 4190208
	if 2089983 < uint32(l1+-3073) {
		h = e
		goto b
	}
	aJ = f + 4095
	t = aJ & 4190208
	if t == e {
		goto c
	}
	aK = ak + 416
	k = int32(uint32(aJ) >> 12)
	if uint32(e) <= uint32(t) {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = e - t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz - O
	*(*int32)(unsafe.Add(a, uint32(aK))) = k | 1073741824
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = int32(uint32(O) >> 12)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bA + aL
	l = k + o
	u = d + 352
	if O != 4096 {
		goto E
	}
	aM = u + int32(uint32(l)>>3)&262140
	bB = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bB & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
n:
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	G = f + -1
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 64 < uint32(l1) {
		goto F
	}
	H = int32(uint32(G) >> 3)
G:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = H << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[173])))
	I = bs + az
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if uint32(I) < uint32(r) {
		goto H
	}
	aA = I
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = c + 20
	aC = aB + ay
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	if s == 0 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J == 0 {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(s+az+-4)))
	aD = bt ^ bu
	aE = 16711935
	if J != base.I32_rotr(aD&aE, int32(8))|base.I32_rotr(aD, int32(24))&aE {
		goto C
	}
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = J
	K = s
L:
	if uint32(g) < uint32(l2) {
		goto M
	}
	L = l2
N:
	if L == 0 {
		goto O
	}
	base.MemoryCopy(m, K, l0, L)
O:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx - g
	aF = aB + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	aG = 16711935
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g+-4))) = base.I32_rotr(N&aG, int32(8)) | base.I32_rotr(N, int32(24))&aG ^ by
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aH) < uint32(r) {
		goto P
	}
	aI = aH
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	m.StepsLeft = b
	return K
o:
	am = base.I32_clz(z)
	A = int32(uint32(z)>>(uint(29-am)%32)) - am<<2 + 104
	goto p
q:
	aq = ap
	goto r
s:
	m.StepsLeft = b - 1
	bo = Fn5377(m, c, A)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	D = bo
	goto v
w:
	E = f
	goto x
F:
	ax = base.I32_clz(G)
	H = int32(uint32(G)>>(uint(29-ax)%32)) - ax<<2 + 104
	goto G
H:
	aA = r
	goto I
J:
	m.StepsLeft = b - 1
	bv = Fn5377(m, c, H)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	K = bv
	goto L
M:
	L = g
	goto N
P:
	aI = r
	goto Q
D:
	U = k + o
	if 512 < uint32(U) {
		h = e
		goto b
	}
	j = d + 352
	aU = int32(uint32(e) >> 12)
	i = aU + o
	n = int32(uint32(i) >> 5)
	V = k - aU
	if V != 1 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bF)>>(uint(i)%32))&1 == 0 {
		goto d
	}
	h = e
	goto b
E:
	aN = l & 31
	aO = 5
	v = int32(uint32(l) >> (uint(aO) % 32))
	P = l + aL + -1
	Q = int32(uint32(P) >> (uint(aO) % 32))
	if v == Q {
		goto S
	}
	aP = v << 2
	aQ = u + aP
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC & int32(int64(aR<<(uint(aN)%32))^int64(aR))
	R = aP + d + 356
	S = v - Q + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	R = R + 4
	S = S + 1
	goto T
S:
	aT = u + v<<2
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bE & (int32(uint32(w)>>(uint(P^w)%32))&(w<<(uint(aN)%32)) ^ w)
	m.StepsLeft = b
	return l0
U:
	aS = u + Q<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aS)))
	T = -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD & (int32(uint32(T)>>(uint(P^T)%32)) ^ T)
	m.StepsLeft = b
	return l0
d:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bK + (t - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aa) < uint32(a1) {
		goto V
	}
	a2 = aa
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bL - V
	if V != 1 {
		goto X
	}
	ag = int32(1) << (uint(i) % 32)
	ah = int32(uint32(i) >> 5)
e:
	a8 = j + ah<<2
	bN = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bN | ag
	*(*int32)(unsafe.Add(a, uint32(aK))) = k | 1073741824
	goto c
R:
	aV = i & 31
	W = U + -1
	X = int32(uint32(W) >> 5)
	if n == X {
		goto Y
	}
	aW = n << 2
	bG = *(*int32)(unsafe.Add(a, uint32(j+aW)))
	if int32(uint32(bG)>>(uint(aV)%32)) != 0 {
		h = e
		goto b
	}
	Y = aW + d + 356
	aX = n - X
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX + 1
	if aY == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bH != 0 {
		h = e
		goto b
	}
	Y = Y + 4
	aX = aY
	goto Z
f:
	if a0 != 0 {
		h = e
		goto b
	}
	goto d
Y:
	Z = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	a0 = Z << (uint(aV) % 32) & int32(uint32(Z)>>(uint(W^Z)%32)) & bJ
	goto f
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(j+X<<2)))
	aZ = -1
	a0 = bI & int32(uint32(aZ)>>(uint(W^aZ)%32))
	goto f
V:
	a2 = a1
	goto W
X:
	a3 = i & 31
	a4 = 5
	x = int32(uint32(i) >> (uint(a4) % 32))
	ab = U + -1
	ac = int32(uint32(ab) >> (uint(a4) % 32))
	if x == ac {
		goto ab
	}
	a5 = x << 2
	a6 = j + a5
	bM = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = int32(int64(bM) | int64(int32(-1)<<(uint(a3)%32)))
	ad = a5 + d + 356
	ae = x - ac + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = -1
	ad = ad + 4
	ae = ae + 1
	goto ac
ab:
	af = -1
	ag = af << (uint(a3) % 32) & int32(uint32(af)>>(uint(ab^af)%32))
	ah = x
	goto e
ad:
	a7 = -1
	ag = int32(uint32(a7) >> (uint(ab^a7) % 32))
	ah = ac
	goto e
z:
	a9 = h
	goto A
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, bt, c, bu, aB, bv, bw, bx, by, aC, bz, o, H, bA, p, bB int32
	var bC, bD, bE, bF, I, J, u, q, aD, K, v, ae, aE, bG, aF, aG int32
	var aH, af, ag, w, d, ah, bH, aI, x, bI, bJ, aJ, bK, bL, ai, bM int32
	var aK, l, n, L, y, aL, aM, aN, aO, N, O, aP, bN, aQ, z, bO int32
	var aj, aR, P, bP, aS, Q, bQ, ak, aT, aU, bR, aV, aW, aX, bS, bT int32
	var al, am, an, bU, i, R, bV, bW, bX, A, bY, bZ, B, b0, aY, b1 int32
	var aZ, a0, b2, b3, C, j, S, ao, ap, b4, a1, b5, k, aq, ar, T int32
	var U, a2, a3, V, W, a4, b6, a5, D, b7, as, a6, X, b8, a7, Y int32
	var a8, b9, a9, ba, bb, ca, cb, bc, bd, at, cc, au, cd, be, Z, av int32
	var g, ce, bf, cf, cg, aa, ch, ci, aw, bg, cj, bh, bi, ck, cl, cm int32
	var cn, ax, ab, e, ay, co, cp, az, h, cq, cr, E, cs, ct, r, cu int32
	var bj, bk, bl, bm, cv, cw, ac, cx, s, bn, cy, F, t, bo, ad, G int32
	var cz, cA, bp, cB, bq, br, cC, f, cD, cE, aA int32
	bs = 0
	bt = m.G0
	c = bt - 32
	m.G0 = c
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[175])) = bs
	aB = bu + 1
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if bv != 0 {
		goto k
	}
	if 32 < uint32(aB) {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, _consts[177]))
	o = bw
w:
	H = l4 + 16
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = o + 56
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	bE = Fn5531(m, bB, l2, l3, bC, (bA^-1)<<11&1073741824, o, bD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	I = 0
	J = l5
	u = I
	q = bE
	aD = I
	K = I
	v = I
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = l2 + u
	if q < 0 {
		goto l
	}
	if J == 0 {
		goto l
	}
	if q != 0 {
		aF = q
		goto y
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn6840(m, aE, 8, 8421172, aE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aF = aB
y:
	aG = J
	aH = u
	af = aF
	ag = aD
	w = K
	d = v
	ah = ae
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aI) <= uint32(bH) {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = 1
	x = 0
	if d == x {
		f = x
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bI&64 != 0 {
		f = x
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		f = x
		goto b
	}
	bq = x
	br = d
B:
	m.StepsLeft = b - 1
	Fn5416(m, br)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	f = bq
b:
	cD = *(*int32)(unsafe.Add(a, _consts[177]))
	if o == cD {
		aA = f
		goto m
	}
	m.StepsLeft = b - 1
	Fn5526(m, o)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aA = f
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return aA
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, _consts[179]))
	m.StepsLeft = b - 1
	aC = Fn5525(m, bx, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aC != 0 {
		o = aC
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = 1
	aA = 0
	goto m
a:
	m.StepsLeft = b
	return 0
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558745, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if F == -36 {
		goto D
	}
	if F != -47 {
		goto E
	}
	ad = 2
c:
	*(*int32)(unsafe.Add(a, _consts[175])) = ad
	G = 0
	if t == G {
		f = G
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cz&64 != 0 {
		f = G
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp == 0 {
		bq = G
		br = t
		goto B
	}
	f = G
	goto b
d:
	if l1 == 0 {
		goto o
	}
	if e != 0 {
		goto o
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if co&64 != 0 {
		f = l1
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cp + 1
	f = l1
	goto b
l:
	if q == -1 {
		ax = u
		ab = K
		e = v
		ay = ae
		goto d
	}
	if J != 0 {
		F = q
		t = v
		goto n
	}
	ax = u
	ab = K
	e = v
	ay = ae
	goto d
p:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	cm = Fn5531(m, ck, l2, l3, bi, 1073741824, o, cl)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	J = Z
	u = g
	q = cm
	aD = C
	K = av
	v = j
	goto x
F:
	if aa == -1 {
		goto G
	}
	if Z != 0 {
		F = aa
		t = j
		goto n
	}
G:
	if uint32(l3) <= uint32(g) {
		ax = g
		ab = av
		e = j
		ay = bf
		goto d
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ci&8 == 0 {
		bh = 1
		goto H
	}
	aw = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = aw + 1
	cj = int32(*(*int8)(unsafe.Add(a, uint32(l2+1+g+aw))))
	if cj < -64 {
		aw = bg
		goto I
	}
	bh = bg
H:
	bi = bh + g
	goto p
A:
	if l6 == 0 {
		ai = aI
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bK + 1
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = bL
J:
	bM = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aK = H + bM
	l = H
	n = w - aH + ai
	L = 1
	y = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aK) <= uint32(l) {
		goto K
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aL == 92 {
		goto L
	}
	if aL != 36 {
		ak = l
		aT = L
		goto r
	}
L:
	if y&255 != 92 {
		goto M
	}
	aM = 0
	l = l + 1
	L = aM
	y = aM
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	if uint32(n) < uint32(ag) {
		C = ag
		j = d
		goto e
	}
	if 2147483636 <= uint32(n) {
		goto C
	}
	i = n << 1
	if d != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	R = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	C = i
	j = R
e:
	S = l2 + ai - ah
	if S < 1 {
		ao = w
		goto O
	}
	if S == 0 {
		goto P
	}
	base.MemoryCopy(m, j+w+16, ah, S)
P:
	ao = S + w
O:
	ap = j + ao + 16
	if L&1 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	a1 = b4 + 1
	if a1 == 0 {
		goto R
	}
	base.MemoryCopy(m, ap, H, a1)
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	be = b5
S:
	Z = aG + -1
	av = be + ao
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == ce {
		goto T
	}
	bi = g
	goto p
f:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = bU
	n = al
	L = am
	y = an
	goto q
U:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af <= aW {
		al = n
		am = aV
		an = y
		goto f
	}
	aX = p + aW<<3
	bS = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	al = bS + n - bT
	am = aV
	an = y
	goto f
r:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak + aU
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = n + aU
	am = aT
	an = bR
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aN = c + 24
	aO = c + 28
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if aP == N {
		Q = N
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aQ = base.B2i32(aP != 123) | base.B2i32(bN != 36)
	if aQ != 0 {
		goto V
	}
	z = O + 1
W:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	aj = (bO + -48) & 255
	if 9 < uint32(aj) {
		Q = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = aj
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if uint32((aR+-48)&255) <= 9 {
		goto X
	}
	P = z + 2
Y:
	if aQ != 0 {
		aS = P
		goto Z
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bP != 125 {
		Q = N
		goto g
	}
	aS = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aS
	Q = 1
g:
	if Q != 0 {
		goto U
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = bQ
	aT = 0
	goto r
V:
	z = O
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aj*10 + aR + -48
	P = z + 3
	goto Y
N:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bW&64 != 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn5417(m, d, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bZ & -513
	C = i
	j = A
	goto e
s:
	m.StepsLeft = b - 1
	B = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = b1 + 1
	if aZ == aY {
		goto aa
	}
	a0 = 16
	base.MemoryCopy(m, B+a0, d+a0, aZ)
aa:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b2&64 != 0 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + -1
ab:
	C = i
	j = B
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	k = ap
	aq = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aK) <= uint32(T) {
		goto ac
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U == 92 {
		goto ad
	}
	if U != 36 {
		a9 = T
		ba = U
		goto u
	}
ad:
	if ar&255 != 92 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
	*(*uint8)(unsafe.Add(a, uint32(k+-1))) = uint8(U)
	ar = 0
	goto h
ac:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cd)
	be = k - ap
	goto S
af:
	cc = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	au = cc - at
	if au == 0 {
		goto ag
	}
	base.MemoryCopy(m, k, l2+at, au)
ag:
	k = k + au
	aq = ar
	goto t
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af <= bc {
		goto h
	}
	bd = p + bc<<3
	at = *(*int32)(unsafe.Add(a, uint32(bd)))
	if at == -1 {
		goto h
	}
	goto af
u:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9 + bb
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ba)
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+-1))))
	k = k + bb
	aq = cb
	goto t
ae:
	a2 = c + 24
	a3 = c + 28
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if a4 == V {
		Y = V
		goto i
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a5 = base.B2i32(a4 != 123) | base.B2i32(b6 != 36)
	if a5 != 0 {
		goto ai
	}
	D = W + 1
aj:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	as = (b7 + -48) & 255
	if 9 < uint32(as) {
		Y = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = as
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	X = D + 2
al:
	if a5 != 0 {
		a7 = X
		goto am
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b8 != 125 {
		Y = V
		goto i
	}
	a7 = X + 1
am:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a7
	Y = 1
i:
	if Y != 0 {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
	ba = b9
	goto u
ai:
	D = W
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(a3))) = as*10 + a6 + -48
	X = D + 3
	goto al
T:
	bf = l2 + g
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aa = Fn5531(m, cf, l2, l3, g, -1073741816, o, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aa < 0 {
		goto an
	}
	if Z != 0 {
		aG = Z
		aH = g
		af = aa
		ag = C
		w = av
		d = j
		ah = bf
		goto z
	}
an:
	goto F
o:
	az = l3 - ax
	h = az + ab
	if e == 0 {
		goto ao
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cq&64 != 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	E = Fn5417(m, e, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ct & -513
	s = E
j:
	bn = s + 16
	if az == 0 {
		goto ap
	}
	base.MemoryCopy(m, bn+ab, ay, az)
ap:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+h))) = uint8(cy)
	f = s
	goto b
ao:
	m.StepsLeft = b - 1
	ac = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	s = ac
	goto j
v:
	m.StepsLeft = b - 1
	r = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(h) < uint32(bj) {
		goto aq
	}
	bk = bj
ar:
	bl = bk + 1
	if bl == 0 {
		goto as
	}
	bm = 16
	base.MemoryCopy(m, r+bm, e+bm, bl)
as:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cv&64 != 0 {
		s = r
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + -1
	s = r
	goto j
aq:
	bk = h
	goto ar
at:
	if uint32(F+23) < 21 {
		goto au
	}
	bo = 1
av:
	ad = bo
	goto c
D:
	ad = 5
	goto c
E:
	if F != -53 {
		goto at
	}
	ad = 3
	goto c
au:
	bo = 4
	goto av
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, U, V, W, X, bN, bO, bP, bQ, bR, bS, bT, z, Y, Z int32
	var aa, g, A, B, ab, ac, h, C, D, ad, i, E, F, ae, j, G int32
	var k, af, l, r, ag, H, ah, f, I, s, ai, n, aj, J, ak, al int32
	var o, am, K, L int32
	var bU, bV, bW, an, t, ao, p, ap, aq, N, ar, as, at, au, av, bX int64
	var bY, aw, u, bZ, d, ax, ay, az, aA, aB, aC, aD, v, aE, q, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, b0, aS, aT, b1 int64
	var b2, e, b3, b4, w, aU, x, aV, aW, y, aX, aY, aZ, a0, a1, a2 int64
	var b5, O, a3, a4, a5, a6, a7, a8, a9, ba, bb, b6, b7, b8, b9, bc int64
	var bd, be, bf, bg, bh, P, bi, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, bj, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var bk, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bl, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bm, Q, R, bn int64
	var bo, bp, bq, br, bs, bt, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, bu, c9, da, bv, bw, bx, by, bz, bA, bB, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, bC, dm, dn, do, dp, bD, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, bE, S, T, bF, bG, bH, bI, bJ, bK, bL int64
	bM = m.G0
	b = bM - 192
	m.G0 = b
	if 16 < uint32(l2) {
		P = base.I64_extend_i32_u(l2)
		bi = P * -7046029288634856825
		if 128 < uint32(l2) {
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
			k = 0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if k == 128 {
					break
				}
				cY = *(*int64)(unsafe.Add(a, uint32(b)+176))
				*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
				cZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
				*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
				af = b + 160
				l = b + 144
				r = l1 + k
				ag = 16
				H = r + ag
				ah = l4 + k
				c0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
				c1 = *(*int64)(unsafe.Add(a, uint32(H)))
				c2 = *(*int64)(unsafe.Add(a, uint32(l)))
				m.StepsLeft = c - 1
				c3 = Fn5793(m, r, ah, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(l))) = c0 + c1 ^ (c2 + c3)
				m.StepsLeft = c - 1
				c4 = Fn5793(m, H, ah+ag, l3)
				a = m.M
				c = m.StepsLeft
				c5 = *(*int64)(unsafe.Add(a, uint32(l)))
				*(*int64)(unsafe.Add(a, uint32(af))) = c5
				c6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
				c7 = *(*int64)(unsafe.Add(a, uint32(r)))
				c8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
				bu = c6 + c7 ^ (c4 + c8)
				*(*int64)(unsafe.Add(a, uint32(l)+8)) = bu
				*(*int64)(unsafe.Add(a, uint32(af)+8)) = bu
				c9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
				*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
				da = *(*int64)(unsafe.Add(a, uint32(b)+160))
				*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
				k = k + 32
				continue
				break
			}
			bv = *(*int64)(unsafe.Add(a, uint32(b)+176))
			bw = 37
			bx = 1609587791953885689
			by = (int64(uint64(bv)>>(uint(bw)%64)) ^ bv) * bx
			bz = 32
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = int64(uint64(by)>>(uint(bz)%64)) ^ by
			bA = *(*int64)(unsafe.Add(a, uint32(b)+184))
			bB = (int64(uint64(bA)>>(uint(bw)%64)) ^ bA) * bx
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(bB)>>(uint(bz)%64)) ^ bB
			f = l1 + 128
			I = int32(uint32(l2)>>5) + -4
			s = l4 + 3
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if I == 0 {
					break
				}
				db = *(*int64)(unsafe.Add(a, uint32(b)+176))
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = db
				dc = *(*int64)(unsafe.Add(a, uint32(b)+184))
				*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
				ai = b + 160
				n = b + 128
				aj = 16
				J = f + aj
				dd = *(*int64)(unsafe.Add(a, uint32(J)+8))
				de = *(*int64)(unsafe.Add(a, uint32(J)))
				df = *(*int64)(unsafe.Add(a, uint32(n)))
				m.StepsLeft = c - 1
				dg = Fn5793(m, f, s, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(n))) = dd + de ^ (df + dg)
				m.StepsLeft = c - 1
				dh = Fn5793(m, J, s+aj, l3)
				a = m.M
				c = m.StepsLeft
				di = *(*int64)(unsafe.Add(a, uint32(n)))
				*(*int64)(unsafe.Add(a, uint32(ai))) = di
				dj = *(*int64)(unsafe.Add(a, uint32(f)+8))
				dk = *(*int64)(unsafe.Add(a, uint32(f)))
				dl = *(*int64)(unsafe.Add(a, uint32(n)+8))
				bC = dj + dk ^ (dh + dl)
				*(*int64)(unsafe.Add(a, uint32(n)+8)) = bC
				*(*int64)(unsafe.Add(a, uint32(ai)+8)) = bC
				dm = *(*int64)(unsafe.Add(a, uint32(b)+168))
				*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
				dn = *(*int64)(unsafe.Add(a, uint32(b)+160))
				*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
				ak = 32
				f = f + ak
				I = I + -1
				s = s + ak
				continue
				break
			}
			do = *(*int64)(unsafe.Add(a, uint32(b)+176))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
			dp = *(*int64)(unsafe.Add(a, uint32(b)+184))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
			al = b + 160
			o = b + 112
			am = l1 + l2
			K = am + -16
			L = am + -32
			bD = 0 - l3
			dq = *(*int64)(unsafe.Add(a, uint32(L)+8))
			dr = *(*int64)(unsafe.Add(a, uint32(L)))
			ds = *(*int64)(unsafe.Add(a, uint32(o)))
			m.StepsLeft = c - 1
			dt = Fn5793(m, K, l4+103, bD)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(o))) = dq + dr ^ (ds + dt)
			m.StepsLeft = c - 1
			du = Fn5793(m, L, l4+119, bD)
			a = m.M
			c = m.StepsLeft
			dv = *(*int64)(unsafe.Add(a, uint32(o)))
			*(*int64)(unsafe.Add(a, uint32(al))) = dv
			dw = *(*int64)(unsafe.Add(a, uint32(K)+8))
			dx = *(*int64)(unsafe.Add(a, uint32(K)))
			dy = *(*int64)(unsafe.Add(a, uint32(o)+8))
			bE = dw + dx ^ (du + dy)
			*(*int64)(unsafe.Add(a, uint32(o)+8)) = bE
			*(*int64)(unsafe.Add(a, uint32(al)+8)) = bE
			S = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
			T = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
			bF = S + T
			bG = 37
			bH = 1609587791953885689
			bI = (int64(uint64(bF)>>(uint(bG)%64)) ^ bF) * bH
			bJ = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bI)>>(uint(bJ)%64)) ^ bI
			bK = T*-7046029288634856825 + (P-l3)*-4417276706812531889 + S*-8796714831421723037
			bL = (int64(uint64(bK)>>(uint(bG)%64)) ^ bK) * bH
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bL)>>(uint(bJ)%64)) ^ bL)
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
			if uint32(l2) < 33 {
			} else {
				if uint32(l2) < 65 {
				} else {
					if uint32(l2) < 97 {
					} else {
						ca = *(*int64)(unsafe.Add(a, uint32(b)+176))
						*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
						cb = *(*int64)(unsafe.Add(a, uint32(b)+184))
						*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
						Z = b + 160
						aa = 96
						g = b + aa
						A = l1 + 48
						B = l1 + l2 + -64
						cc = *(*int64)(unsafe.Add(a, uint32(B)+8))
						cd = *(*int64)(unsafe.Add(a, uint32(B)))
						ce = *(*int64)(unsafe.Add(a, uint32(g)))
						m.StepsLeft = c - 1
						cf = Fn5793(m, A, l4+aa, l3)
						a = m.M
						c = m.StepsLeft
						*(*int64)(unsafe.Add(a, uint32(g))) = cc + cd ^ (ce + cf)
						m.StepsLeft = c - 1
						cg = Fn5793(m, B, l4+112, l3)
						a = m.M
						c = m.StepsLeft
						ch = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(Z))) = ch
						ci = *(*int64)(unsafe.Add(a, uint32(A)+8))
						cj = *(*int64)(unsafe.Add(a, uint32(A)))
						ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
						bj = ci + cj ^ (cg + ck)
						*(*int64)(unsafe.Add(a, uint32(g)+8)) = bj
						*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bj
						cl = *(*int64)(unsafe.Add(a, uint32(b)+168))
						*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
						cm = *(*int64)(unsafe.Add(a, uint32(b)+160))
						*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
					}
					cn = *(*int64)(unsafe.Add(a, uint32(b)+176))
					*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
					co = *(*int64)(unsafe.Add(a, uint32(b)+184))
					*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
					ab = b + 160
					ac = 80
					h = b + ac
					C = l1 + 32
					D = l1 + l2 + -48
					cp = *(*int64)(unsafe.Add(a, uint32(D)+8))
					cq = *(*int64)(unsafe.Add(a, uint32(D)))
					cr = *(*int64)(unsafe.Add(a, uint32(h)))
					m.StepsLeft = c - 1
					cs = Fn5793(m, C, l4+64, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(h))) = cp + cq ^ (cr + cs)
					m.StepsLeft = c - 1
					ct = Fn5793(m, D, l4+ac, l3)
					a = m.M
					c = m.StepsLeft
					cu = *(*int64)(unsafe.Add(a, uint32(h)))
					*(*int64)(unsafe.Add(a, uint32(ab))) = cu
					cv = *(*int64)(unsafe.Add(a, uint32(C)+8))
					cw = *(*int64)(unsafe.Add(a, uint32(C)))
					cx = *(*int64)(unsafe.Add(a, uint32(h)+8))
					bk = cv + cw ^ (ct + cx)
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = bk
					*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bk
					cy = *(*int64)(unsafe.Add(a, uint32(b)+168))
					*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
					cz = *(*int64)(unsafe.Add(a, uint32(b)+160))
					*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
				}
				cA = *(*int64)(unsafe.Add(a, uint32(b)+176))
				*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
				cB = *(*int64)(unsafe.Add(a, uint32(b)+184))
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
				ad = b + 160
				i = b + 64
				E = l1 + 16
				F = l1 + l2 + -32
				cC = *(*int64)(unsafe.Add(a, uint32(F)+8))
				cD = *(*int64)(unsafe.Add(a, uint32(F)))
				cE = *(*int64)(unsafe.Add(a, uint32(i)))
				m.StepsLeft = c - 1
				cF = Fn5793(m, E, l4+32, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(i))) = cC + cD ^ (cE + cF)
				m.StepsLeft = c - 1
				cG = Fn5793(m, F, l4+48, l3)
				a = m.M
				c = m.StepsLeft
				cH = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(ad))) = cH
				cI = *(*int64)(unsafe.Add(a, uint32(E)+8))
				cJ = *(*int64)(unsafe.Add(a, uint32(E)))
				cK = *(*int64)(unsafe.Add(a, uint32(i)+8))
				bl = cI + cJ ^ (cG + cK)
				*(*int64)(unsafe.Add(a, uint32(i)+8)) = bl
				*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bl
				cL = *(*int64)(unsafe.Add(a, uint32(b)+168))
				*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
				cM = *(*int64)(unsafe.Add(a, uint32(b)+160))
				*(*int64)(unsafe.Add(a, uint32(b)+176)) = cM
			}
			cN = *(*int64)(unsafe.Add(a, uint32(b)+176))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
			cO = *(*int64)(unsafe.Add(a, uint32(b)+184))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
			ae = b + 160
			j = b + 48
			G = l1 + l2 + -16
			cP = *(*int64)(unsafe.Add(a, uint32(G)+8))
			cQ = *(*int64)(unsafe.Add(a, uint32(G)))
			cR = *(*int64)(unsafe.Add(a, uint32(j)))
			m.StepsLeft = c - 1
			cS = Fn5793(m, l1, l4, l3)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(j))) = cP + cQ ^ (cR + cS)
			m.StepsLeft = c - 1
			cT = Fn5793(m, G, l4+16, l3)
			a = m.M
			c = m.StepsLeft
			cU = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(ae))) = cU
			cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			cW = *(*int64)(unsafe.Add(a, uint32(l1)))
			cX = *(*int64)(unsafe.Add(a, uint32(j)+8))
			bm = cV + cW ^ (cT + cX)
			*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
			*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bm
			Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
			R = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
			bn = Q + R
			bo = 37
			bp = 1609587791953885689
			bq = (int64(uint64(bn)>>(uint(bo)%64)) ^ bn) * bp
			br = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bq)>>(uint(br)%64)) ^ bq
			bs = R*-7046029288634856825 + (P-l3)*-4417276706812531889 + Q*-8796714831421723037
			bt = (int64(uint64(bs)>>(uint(bo)%64)) ^ bs) * bp
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bt)>>(uint(br)%64)) ^ bt)
		}
	} else {
		if uint32(l2) < 9 {
			if uint32(l2) < 4 {
				if l2 == 0 {
					b6 = *(*int64)(unsafe.Add(a, uint32(l4)+88))
					b7 = *(*int64)(unsafe.Add(a, uint32(l4)+80))
					b8 = *(*int64)(unsafe.Add(a, uint32(l4)+64))
					b9 = *(*int64)(unsafe.Add(a, uint32(l4)+72))
					bc = b8 ^ b9 ^ l3
					bd = (int64(uint64(bc)>>33) ^ bc) * -4417276706812531889
					be = (int64(uint64(bd)>>29) ^ bd) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(be)>>32) ^ be
					bf = b7 ^ b6 ^ l3
					bg = (int64(uint64(bf)>>33) ^ bf) * -4417276706812531889
					bh = (int64(uint64(bg)>>29) ^ bg) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(bh)>>32) ^ bh
				} else {
					bN = *(*int32)(unsafe.Add(a, uint32(l4)+12))
					bO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
					bP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					bQ = *(*int32)(unsafe.Add(a, uint32(l4)))
					bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l2)>>1)))))
					bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
					bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))))
					z = bR<<24 | bS<<16 | bT | l2<<8
					a6 = l3 + base.I64_extend_i32_u(bP^bQ) ^ base.I64_extend_i32_u(z)
					a7 = (int64(uint64(a6)>>33) ^ a6) * -4417276706812531889
					a8 = (int64(uint64(a7)>>29) ^ a7) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a8)>>32) ^ a8
					Y = 16711935
					a9 = base.I64_extend_i32_u(bN^bO) - l3 ^ base.I64_extend_i32_u(base.I32_rotl(base.I32_rotr(z&Y, int32(8))|base.I32_rotr(z, int32(24))&Y, int32(13)))
					ba = (int64(uint64(a9)>>33) ^ a9) * -4417276706812531889
					bb = (int64(uint64(ba)>>29) ^ ba) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(bb)>>32) ^ bb
				}
			} else {
				V = b + 32
				b1 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
				b2 = *(*int64)(unsafe.Add(a, uint32(l4)+16))
				W = base.I32_wrap_i64(l3)
				X = 16711935
				e = 32
				b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l2+-4))))
				b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				w = b1 ^ b2 + (base.I64_extend_i32_u(base.I32_rotr(W&X, int32(8))|base.I32_rotr(W, int32(24))&X)<<(uint(e)%64) ^ l3) ^ (b3<<(uint(e)%64) | b4)
				aU = 0
				x = base.I64_extend_i32_u(l2<<2) + -7046029288634856825
				aV = int64(uint64(x) >> (uint(e) % 64))
				aW = int64(uint64(w) >> (uint(e) % 64))
				y = 4294967295
				aX = x & y
				aY = w & y
				aZ = aX * aY
				a0 = int64(uint64(aZ)>>(uint(e)%64)) + aX*aW
				a1 = a0&y + aV*aY
				*(*int64)(unsafe.Add(a, uint32(V)+8)) = aU*w + aU*x + aV*aW + int64(uint64(a0)>>(uint(e)%64)) + int64(uint64(a1)>>(uint(e)%64))
				*(*int64)(unsafe.Add(a, uint32(V))) = a1<<(uint(e)%64) | aZ&y
				a2 = w * x
				b5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
				O = a2<<1 + b5
				a3 = (int64(uint64(O)>>37) ^ O) * 1609587791953885689
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(a3)>>32) ^ a3
				a4 = int64(uint64(O)>>3) ^ a2
				a5 = (int64(uint64(a4)>>35) ^ a4) * -6939452855193903323
				*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a5)>>28) ^ a5
			}
		} else {
			U = b + 16
			bU = *(*int64)(unsafe.Add(a, uint32(l1)))
			bV = *(*int64)(unsafe.Add(a, uint32(l4)+40))
			bW = *(*int64)(unsafe.Add(a, uint32(l4)+32))
			an = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
			t = bU ^ (bV ^ bW - l3) ^ an
			ao = 0
			p = 32
			ap = 2654435761
			aq = int64(uint64(t) >> (uint(p) % 64))
			N = 4294967295
			ar = 2246822535
			as = t & N
			at = ar * as
			au = int64(uint64(at)>>(uint(p)%64)) + ar*aq
			av = au&N + ap*as
			*(*int64)(unsafe.Add(a, uint32(U)+8)) = ao*t + ao + ap*aq + int64(uint64(au)>>(uint(p)%64)) + int64(uint64(av)>>(uint(p)%64))
			*(*int64)(unsafe.Add(a, uint32(U))) = av<<(uint(p)%64) | at&N
			bX = *(*int64)(unsafe.Add(a, uint32(l4)+56))
			bY = *(*int64)(unsafe.Add(a, uint32(l4)+48))
			aw = an ^ (bX ^ bY + l3)
			u = 4294967295
			bZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
			d = aw&u*2246822519 + aw&-4294967296 + bZ
			ax = 56
			ay = 65280
			az = 40
			aA = 16711680
			aB = 24
			aC = 4278190080
			aD = 8
			v = d<<(uint(ax)%64) | d&ay<<(uint(az)%64) | (d&aA<<(uint(aB)%64) | d&aC<<(uint(aD)%64)) | (int64(uint64(d)>>(uint(aD)%64))&aC | int64(uint64(d)>>(uint(aB)%64))&aA | (int64(uint64(d)>>(uint(az)%64))&ay | int64(uint64(d)>>(uint(ax)%64)))) ^ (t*-7046029288634856825 + base.I64_extend_i32_u(l2+-1)<<54)
			aE = 0
			q = 32
			aF = 3266489917
			aG = int64(uint64(v) >> (uint(q) % 64))
			aH = 668265295
			aI = v & u
			aJ = aH * aI
			aK = int64(uint64(aJ)>>(uint(q)%64)) + aH*aG
			aL = aK&u + aF*aI
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE*v + aE + aF*aG + int64(uint64(aK)>>(uint(q)%64)) + int64(uint64(aL)>>(uint(q)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = aL<<(uint(q)%64) | aJ&u
			aM = -4417276706812531889
			aN = v * aM
			aO = 37
			aP = 1609587791953885689
			aQ = (int64(uint64(aN)>>(uint(aO)%64)) ^ aN) * aP
			aR = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aQ)>>(uint(aR)%64)) ^ aQ
			b0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
			aS = d*aM + b0
			aT = (int64(uint64(aS)>>(uint(aO)%64)) ^ aS) * aP
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aT)>>(uint(aR)%64)) ^ aT
		}
	}
	m.G0 = b + 192
	m.StepsLeft = c
	return
}
func Fn5816(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var ak, c, t, al, u, h, A, B, d, C, D, e, E, F, f, G int32
	var H, g, I, J, v, O, am, an, o, i, ao, ap, aq, ar, as, at int32
	var P, au, Q, av, aw, ax, R, ay, az, aA, S, aB, K, p, j, aC int32
	var aD, aE, aF, aG, aH, w, aI, T, aJ, L, aK, x, aL, U, V, aM int32
	var y, W, aN, X, q, k, aO, aP, aQ, Y, aR, Z, aS, N, aT, aU int32
	var aV, aW, aX, aa, aY, aZ, a0, a1, a2, r, ab, l, a3, a4, a5, a6 int32
	var a7, a8, ac, a9, ad, ba, z, bb, ae, bc, af, ag, bd, be, bf, ah int32
	var s, n, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ai, bq, br, bs int32
	var bt, bu, aj, bv int32
	ak = m.G0
	c = ak - 160
	m.G0 = c
	t = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t == 128 {
			break
		}
		al = *(*int32)(unsafe.Add(a, uint32(l1+t)))
		*(*int32)(unsafe.Add(a, uint32(c+t))) = al
		t = t + 4
		continue
		break
	}
	u = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if u != 32 {
			bv = *(*int32)(unsafe.Add(a, uint32(l0+u)))
			*(*int32)(unsafe.Add(a, uint32(c+128+u))) = bv
			u = u + 4
			continue
		}
		break
		break
	}
	h = -64
	A = 0
	B = c
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			s = c + 128
			n = 2
			bg = *(*int32)(unsafe.Add(a, uint32(B)))
			bh = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[180]))))
			bi = *(*int32)(unsafe.Add(a, uint32(s+bh<<(uint(n)%32))))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))))
			bk = *(*int32)(unsafe.Add(a, uint32(s+bj<<(uint(n)%32))))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[182]))))
			bm = *(*int32)(unsafe.Add(a, uint32(s+bl<<(uint(n)%32))))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))))
			bo = *(*int32)(unsafe.Add(a, uint32(s+bn<<(uint(n)%32))))
			bp = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))))
			ai = *(*int32)(unsafe.Add(a, uint32(s+bp<<(uint(n)%32))))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[185]))))
			br = *(*int32)(unsafe.Add(a, uint32(s+bq<<(uint(n)%32))))
			bs = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))))
			bt = *(*int32)(unsafe.Add(a, uint32(s+bs<<(uint(n)%32))))
			bu = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[187]))))
			aj = *(*int32)(unsafe.Add(a, uint32(s+bu<<(uint(n)%32))))
			*(*int32)(unsafe.Add(a, uint32(s+(A^-1)&7<<(uint(n)%32)))) = bg + base.I32_rotl(bi, int32(21)) + base.I32_rotl(bk&bm^bo&ai^br&bt^aj&ai^aj, int32(25))
			h = h + n
			A = A + 1
			B = B + 4
			continue
		}
		break
		break
	}
	d = -64
	C = 0
	D = 10374064
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			r = c + 128
			ab = -1
			l = 2
			a3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[188]))))
			a4 = *(*int32)(unsafe.Add(a, uint32(c+a3<<(uint(l)%32))))
			a5 = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[180]))))
			a6 = *(*int32)(unsafe.Add(a, uint32(r+a5<<(uint(l)%32))))
			a7 = *(*int32)(unsafe.Add(a, uint32(D)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))))
			ac = *(*int32)(unsafe.Add(a, uint32(r+a8<<(uint(l)%32))))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))))
			ad = *(*int32)(unsafe.Add(a, uint32(r+a9<<(uint(l)%32))))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))))
			z = *(*int32)(unsafe.Add(a, uint32(r+ba<<(uint(l)%32))))
			bb = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))))
			ae = *(*int32)(unsafe.Add(a, uint32(r+bb<<(uint(l)%32))))
			bc = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))))
			af = *(*int32)(unsafe.Add(a, uint32(r+bc<<(uint(l)%32))))
			ag = af & ae
			bd = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))))
			be = *(*int32)(unsafe.Add(a, uint32(r+bd<<(uint(l)%32))))
			bf = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[182]))))
			ah = *(*int32)(unsafe.Add(a, uint32(r+bf<<(uint(l)%32))))
			*(*int32)(unsafe.Add(a, uint32(r+(C^ab)&7<<(uint(l)%32)))) = a4 + base.I32_rotl(a6, int32(21)) + a7 + base.I32_rotl(ac&(ad^ab)&z^ae&ac^ag&z^af&ad^be&z^ah&z^ag^ah, int32(25))
			d = d + l
			C = C + 1
			D = D + 4
			continue
		}
		break
		break
	}
	e = -64
	E = 0
	F = 10374256
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			q = c + 128
			k = 2
			aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))))
			aP = *(*int32)(unsafe.Add(a, uint32(q+aO<<(uint(k)%32))))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))))
			Y = *(*int32)(unsafe.Add(a, uint32(q+aQ<<(uint(k)%32))))
			aR = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))))
			Z = *(*int32)(unsafe.Add(a, uint32(q+aR<<(uint(k)%32))))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))))
			N = *(*int32)(unsafe.Add(a, uint32(q+aS<<(uint(k)%32))))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))))
			aU = *(*int32)(unsafe.Add(a, uint32(q+aT<<(uint(k)%32))))
			aV = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[184]))))
			aW = *(*int32)(unsafe.Add(a, uint32(q+aV<<(uint(k)%32))))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))))
			aa = *(*int32)(unsafe.Add(a, uint32(q+aX<<(uint(k)%32))))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))))
			aZ = *(*int32)(unsafe.Add(a, uint32(q+aY<<(uint(k)%32))))
			a0 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))))
			a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(k)%32))))
			a2 = *(*int32)(unsafe.Add(a, uint32(F)))
			*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(k)%32)))) = base.I32_rotl(aP&Y^Z&Y&N^aU&Z^aW&N^aa&N^aa, int32(25)) + base.I32_rotl(aZ, int32(21)) + a1 + a2
			e = e + k
			E = E + 1
			F = F + 4
			continue
		}
		break
		break
	}
	f = -64
	G = 0
	H = 10374448
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			p = c + 128
			j = 2
			aC = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))))
			aD = *(*int32)(unsafe.Add(a, uint32(c+aC<<(uint(j)%32))))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))))
			aF = *(*int32)(unsafe.Add(a, uint32(p+aE<<(uint(j)%32))))
			aG = *(*int32)(unsafe.Add(a, uint32(H)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))))
			w = *(*int32)(unsafe.Add(a, uint32(p+aH<<(uint(j)%32))))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))))
			T = *(*int32)(unsafe.Add(a, uint32(p+aI<<(uint(j)%32))))
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))))
			L = *(*int32)(unsafe.Add(a, uint32(p+aJ<<(uint(j)%32))))
			aK = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))))
			x = *(*int32)(unsafe.Add(a, uint32(p+aK<<(uint(j)%32))))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[182]))))
			U = *(*int32)(unsafe.Add(a, uint32(p+aL<<(uint(j)%32))))
			V = U & w
			aM = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))))
			y = *(*int32)(unsafe.Add(a, uint32(p+aM<<(uint(j)%32))))
			W = w & x
			aN = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))))
			X = *(*int32)(unsafe.Add(a, uint32(p+aN<<(uint(j)%32))))
			*(*int32)(unsafe.Add(a, uint32(p+(G^-1)&7<<(uint(j)%32)))) = aD + base.I32_rotl(aF, int32(21)) + aG + base.I32_rotl(w&T^L&T&x^V&L^U&x^y&W^y&L^y&x^y&w^X&w^V^W^X, int32(25))
			f = f + j
			G = G + 1
			H = H + 4
			continue
		}
		break
		break
	}
	g = -64
	I = 0
	J = 10374640
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			o = c + 128
			i = 2
			ao = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))))
			ap = *(*int32)(unsafe.Add(a, uint32(c+ao<<(uint(i)%32))))
			aq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))))
			ar = *(*int32)(unsafe.Add(a, uint32(o+aq<<(uint(i)%32))))
			as = *(*int32)(unsafe.Add(a, uint32(J)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))))
			P = *(*int32)(unsafe.Add(a, uint32(o+at<<(uint(i)%32))))
			au = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))))
			Q = *(*int32)(unsafe.Add(a, uint32(o+au<<(uint(i)%32))))
			av = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))))
			aw = *(*int32)(unsafe.Add(a, uint32(o+av<<(uint(i)%32))))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[185]))))
			R = *(*int32)(unsafe.Add(a, uint32(o+ax<<(uint(i)%32))))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))))
			az = *(*int32)(unsafe.Add(a, uint32(o+ay<<(uint(i)%32))))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[187]))))
			S = *(*int32)(unsafe.Add(a, uint32(o+aA<<(uint(i)%32))))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))))
			K = *(*int32)(unsafe.Add(a, uint32(o+aB<<(uint(i)%32))))
			*(*int32)(unsafe.Add(a, uint32(o+(I^-1)&7<<(uint(i)%32)))) = ap + base.I32_rotl(ar, int32(21)) + as + base.I32_rotl(P&Q^aw&R^az&S^K&P^Q&R&S&K^K, int32(25))
			g = g + i
			I = I + 1
			J = J + 4
			continue
		}
		break
		break
	}
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if v == 32 {
			break
		}
		O = l0 + v
		am = *(*int32)(unsafe.Add(a, uint32(O)))
		an = *(*int32)(unsafe.Add(a, uint32(c+128+v)))
		*(*int32)(unsafe.Add(a, uint32(O))) = am + an
		v = v + 4
		continue
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn5873(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, c, s, Z, aa, n, O, t, e, j, f, h, ab, ac, o, k int32
	var P, Q, bf, ad, R, S, ae, af, ag, ah, d, p, g, ai, bg, aj int32
	var bh, bi, bj, bk, bl, bm, ak, bn, al, bo, bp, i, am, bq, q, u int32
	var v, br, an, r, bs, w, x, l, ao, ap, aq, bt, ar, bu, as, at int32
	var au, bv, bw, bx, by, av, bz, bA, aw, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, ax, bL, bM, bN, bO, bP, ay, az, aA, bQ, bR, bS, bT int32
	var aB, bU, bV, aC, bW, bX, bY, bZ, b0, b1, b2, b3, aD, b4, b5, b6 int32
	var b7, b8, aE, aF, b9, T, aG, aH, aI, ca, U, cb, aJ, cc, aK, aL int32
	var aM, aN, aO, aP, cd, y, z, A, B, C, D, aQ, ce, cf, aR, cg int32
	var aS, aT, aU, aV, E, F, G, H, I, J, aW, aX, K, L, aY, V int32
	var ch, aZ, ci, W, N, cj, ck, cl int32
	_, _, _, _, _, _ = bC, bF, bW, bZ, b2, b5
	X = 0
	be = m.G0
	c = be - 3440
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+3432)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+3424)) = X
	s = l0 + 32
	Z = c + 16
	aa = c + 3216
	n = 200
	O = Z
	t = Z
	e = aa
	j = aa
	f = 0
	h = -2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(f)
	if uint32(j) < uint32(e+n+-1) {
		ag = n
		ah = O
		d = t
		p = e
		g = j
		goto t
	}
	if 9999 < n {
		goto h
	}
	ab = n << 1
	ac = 10000
	if ab < ac {
		goto u
	}
	o = ac
v:
	m.StepsLeft = b - 1
	k = Fn7236(m, o*17+15)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto h
	}
	P = j - e
	Q = P + 1
	if Q == 0 {
		goto w
	}
	base.MemoryCopy(m, k, e, Q)
w:
	bf = base.I32_div_s(o+15, int32(16))
	ad = 4
	R = k + bf<<(uint(ad)%32)
	S = Q << (uint(ad) % 32)
	if S == 0 {
		goto x
	}
	base.MemoryCopy(m, R, O, S)
x:
	if e != c+3216 {
		m.StepsLeft = b - 1
		Fn7239(m, e)
		a = m.M
		b = m.StepsLeft
	}
	ae = k + P
	af = R + S + -16
	if o+-1 <= P {
		goto y
	}
	ag = o
	ah = R
	d = af
	p = k
	g = ae
t:
	ai = 0
	if f == 16 {
		aS = d
		aT = g
		aU = h
		aV = ai
		goto i
	}
	Y = int64(1) << (uint(base.I64_extend_i32_u(f)) % 64)
	if Y&771450936318 != 0 {
		r = h
		goto g
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[192]))))
	if h != -2 {
		i = h
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn5869(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bi != 2961 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bj != 2962 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bk != 2963 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bl != 2964 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if bm == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5416(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+3432)) = 0
	i = aj
j:
	if 1 <= i {
		goto z
	}
	am = 0
	q = am
	u = am
l:
	v = u + bg
	if 26 < uint32(v) {
		r = q
		goto g
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[193]))))
	if u != br {
		r = q
		goto g
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[194]))))
	if v == 20 {
		goto A
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+3432))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+3424))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	aK = d + 16
	aL = g
	aM = an
	aN = -2
B:
	n = ag
	O = ah
	t = aK
	e = p
	j = aL + 1
	f = aM
	h = aN
	goto s
m:
	if K == -2 {
		goto C
	}
	if 266 < uint32(K) {
		aZ = 2
		goto D
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(K)+uint32(_consts[195]))))
	aZ = ch
D:
	m.StepsLeft = b - 1
	Fn5880(m, aZ, c+3424)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
C:
	W = aW - V<<4
	N = aX - V
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == L {
		goto F
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj)+uint32(_consts[196]))))
	m.StepsLeft = b - 1
	Fn5880(m, ck, W)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	W = W + -16
	N = N + -1
	goto E
e:
	aW = E
	aX = G
	K = H
	L = F
	aY = I
	V = J
	goto m
i:
	E = aS
	F = p
	G = aT
	H = aU
	I = aV
	J = 0
	goto e
f:
	C = y
	D = z
	aQ = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != p {
		goto H
	}
	aS = C
	aT = D
	aU = B
	aV = 1
	goto i
c:
	aP = g - l
	cd = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	y = d - l<<4
	z = aP
	A = cd
	B = x
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aO
	goto c
o:
	aO = 1
	goto n
b:
	T = d - l<<4
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = bd
	aG = g - l
	aH = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[197]))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(aI)+uint32(_consts[198]))))
	U = aH + ca
	if 26 < uint32(U) {
		goto p
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[193]))))
	if cb != aH&255 {
		goto p
	}
	aJ = U + 10377184
I:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	aK = T + 16
	aL = aG
	aM = cc
	aN = x
	goto B
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto b
y:
	aW = af
	aX = ae
	K = h
	L = k
	aY = 1
	V = 0
	goto m
h:
	aE = 2
	aF = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b9 != 0 {
		E = t
		F = e
		G = j
		H = h
		I = aE
		J = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	E = t
	F = e
	G = j
	H = h
	I = aE
	J = aF
	goto e
u:
	o = ab
	goto v
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b8 != 0 {
		y = d
		z = g
		A = f
		B = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	y = d
	z = g
	A = f
	B = r
	goto f
r:
	l = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[199]))))
	ao = d + (1-l)<<4
	a4 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	switch w + -2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		goto b
	case 4, 12:
		aO = 2
		goto n
	case 5:
		goto N
	case 7:
		goto O
	case 8:
		goto P
	case 9:
		goto Q
	case 10:
		goto R
	case 13:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	}
g:
	if Y&328041767937 != 0 {
		goto J
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))))
	w = bs
	x = r
	goto r
a:
	m.StepsLeft = b
	return 0
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+3432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+3424)) = a1
	i = aj
	goto j
z:
	if i == 256 {
		y = d
		z = g
		A = f
		B = 257
		goto f
	}
	if !(uint32(i) <= 266) {
		q = i
		u = 2
		goto l
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[195]))))
	q = i
	u = bq
	goto l
A:
	w = 0 - an
	x = q
	goto r
U:
	aD = d + -32
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, l0, aD, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(aD)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+-24)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	goto b
T:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
S:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aC == 2966 {
		goto q
	}
	m.StepsLeft = b - 1
	bW = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
R:
	ba = *(*int64)(unsafe.Add(a, uint32(d+-16)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aB == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bU = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != -1 {
		goto b
	}
	goto c
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if az == 0 {
		goto V
	}
	if az <= ay {
		goto o
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ay + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bQ = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == -1 {
		goto c
	}
	goto b
P:
	ax = d + -64
	bL = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ax, bL, d)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == -1 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = *(*int64)(unsafe.Add(a, uint32(d+-60)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	goto b
O:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, bH, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		goto c
	}
	goto b
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bB&1 == 0 {
		goto W
	}
	if aw == 2965 {
		goto q
	}
W:
	m.StepsLeft = b - 1
	bC = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
M:
	a8 = *(*int64)(unsafe.Add(a, uint32(d+-16)))
	bx = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = by + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if av == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bz = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == -1 {
		goto c
	}
	goto b
L:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if at == 0 {
		goto X
	}
	if at <= as {
		goto o
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == -1 {
		goto c
	}
	goto b
K:
	ap = d + -16
	a6 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = d + -8
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(ar))) = a7
	E = d
	F = p
	G = g
	H = x
	I = ai
	J = l
	goto e
p:
	aJ = aI + 10377322
	goto I
H:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[196]))))
	m.StepsLeft = b - 1
	Fn5880(m, ce, C)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aR = D + -1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	C = C + -16
	D = aR
	aQ = cg
	goto G
F:
	if L != c+3216 {
		m.StepsLeft = b - 1
		Fn7239(m, L)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = c + 3440
	m.StepsLeft = b
	return aY
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, aY, c4, aZ, I, a0, c5, c6, c7, c8, c, e, c9, u, da, v int32
	var db, a1, w, dc, J, f, a2, a3, a4, a5, K, a6, a7, a8, L, a9 int32
	var ba, dd, k, l, N, bb, O, de, P, df, bc, dg, bd, be, bf, dh int32
	var Q, bg, R, di, S, dj, bh, dk, bi, bj, bk, bl, dl, dm, dn, T int32
	var do, U, dp, V, dq, dr, W, bm, ds, dt, X, bn, Y, du, Z, dv int32
	var bo, dw, bp, bq, br, bs, dx, dy, dz, bt, aa, bu, ab, dA, ac, dB int32
	var bv, dC, bw, bx, by, dD, dE, ad, bz, ae, dF, af, dG, bA, dH, bB int32
	var bC, bD, bE, dI, dJ, ag, bF, ah, dK, ai, dL, bG, dM, bH, bI, bJ int32
	var dN, dO, aj, bK, ak, dP, al, dQ, bL, dR, bM, bN, bO, bP, dS, dT int32
	var dU, am, bQ, an, dV, ao, dW, bR, dX, bS, bT, bU, dY, dZ, d0, x int32
	var d1, y, d2, bV, z, d3, ap, g, bW, bX, bY, bZ, aq, b0, b1, b2 int32
	var ar, b3, b4, d4, n, o, as, b5, at, d5, au, d6, b6, d7, b7, b8 int32
	var b9, d8, av, d9, aw, ea, ax, eb, ec, ay, ca, ed, ee, ef, A, eg int32
	var B, eh, cb, C, ei, az, h, cc, cd, ce, cf, aA, cg, ch, ci, aB int32
	var cj, ck, ej, p, q, aC, cl, aD, ek, aE, el, cm, em, cn, co, cp int32
	var en, aF, cq, aG, eo, aH, ep, cr, eq, cs, ct, cu, cv, er, es, et int32
	var eu, ev, ew, ex, cw, D, aI, cx, aJ, ey, aK, ez, cy, eA, cz, cA int32
	var cB, cC, eB, r, d, eC, E, eD, F, eE, G, eF, aL, i, cD, cE int32
	var cF, cG, aM, cH, cI, cJ, aN, cK, cL, eG, s, t, aO, cM, aP, eH int32
	var aQ, eI, cN, eJ, cO, cP, cQ, eK, j, eL, H, aR, cR, aS, eM, aT int32
	var eN, cS, eO, cT, cU, cV, cW, eP, eQ, eR, cX, eS, aU, cY, aV, eT int32
	var aW, eU, cZ, eV, c0, c1, c2, c3, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4 int64
	_, _, _, _ = dI, dS, er, eW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 10 {
		aZ = l2
		I = aX
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	aZ = aY + 8
	I = c4
m:
	a0 = I & 255
	if a0 != 0 {
		goto n
	}
	c = 8464064
k:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3&3 == 0 {
		f = l3
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c9 != 0 {
		goto o
	}
	l = l3 - l3
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		P = l
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bb + l
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(de) {
		bd = O
		be = N
		bf = bb
		goto r
	}
	P = O
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, P)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = P
	be = bc
	bf = dg
r:
	if l == 0 {
		goto s
	}
	base.MemoryCopy(m, be+bf+16, l3, l)
s:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bd
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto t
	}
	S = 11
u:
	m.StepsLeft = b - 1
	Fn5447(m, l0, S)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = bh
	bj = S
	bk = dk
v:
	bl = bi + bk
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(bl)+23)) = dm
	e0 = *(*int64)(unsafe.Add(a, _consts[202]))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = e0
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bj
	if e&7 == dl {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto x
	}
	V = 1
y:
	m.StepsLeft = b - 1
	Fn5447(m, l0, V)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	bm = dr
z:
	ds = 60
	*(*uint8)(unsafe.Add(a, uint32(bm+W+15))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = W
	if e&1 == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto B
	}
	Z = 10
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo
	bq = Z
	br = dw
D:
	bs = bp + br
	dx = 0
	dy = int32(*(*uint16)(unsafe.Add(a, _consts[203])))
	*(*uint16)(unsafe.Add(a, uint32(bs)+24)) = uint16(dy)
	e1 = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = e1
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = bq
	bt = 2
	if e&bt == dx {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		ac = bt
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bu + 2
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(dA) {
		bw = ab
		bx = aa
		by = bu
		goto G
	}
	ac = ab
F:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = ac
	bx = bv
	by = dC
G:
	dD = 8236
	*(*uint16)(unsafe.Add(a, uint32(bx+by)+16)) = uint16(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bw
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto I
	}
	af = 13
J:
	m.StepsLeft = b - 1
	Fn5447(m, l0, af)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = bA
	bC = af
	bD = dH
K:
	bE = bB + bD
	dI = 0
	e2 = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(bE)+21)) = e2
	e3 = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(bE)+16)) = e3
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bC
E:
	if e&4 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto L
	}
	ai = 2
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = ai
	bJ = dM
N:
	dN = 8236
	*(*uint16)(unsafe.Add(a, uint32(bH+bJ)+16)) = uint16(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = bI
O:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto P
	}
	al = 10
Q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, al)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = bL
	bN = al
	bO = dR
R:
	bP = bM + bO
	dS = 0
	dT = int32(*(*uint16)(unsafe.Add(a, _consts[207])))
	*(*uint16)(unsafe.Add(a, uint32(bP)+24)) = uint16(dT)
	e4 = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(bP)+16)) = e4
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = bN
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto S
	}
	ao = 2
T:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = bR
	bT = ao
	bU = dX
U:
	dY = 8254
	*(*uint16)(unsafe.Add(a, uint32(bS+bU)+16)) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = bT
w:
	if c&3 == 0 {
		g = c
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d0 != 0 {
		goto V
	}
	o = c - c
W:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		au = o
		goto X
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = b5 + o
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(d5) {
		b7 = at
		b8 = as
		b9 = b5
		goto Y
	}
	au = at
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, au)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = au
	b8 = b6
	b9 = d7
Y:
	if o == 0 {
		goto Z
	}
	base.MemoryCopy(m, b8+b9+16, c, o)
Z:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = b7
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 0 {
		goto aa
	}
	ax = 1
ab:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = ax
	ca = ec
ac:
	ed = 32
	*(*uint8)(unsafe.Add(a, uint32(ca+ay+15))) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ay
	if l1&3 == 0 {
		h = l1
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ef != 0 {
		goto ad
	}
	q = l1 - l1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		aE = q
		goto af
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = cl + q
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(ek) {
		cn = aD
		co = aC
		cp = cl
		goto ag
	}
	aE = aD
af:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = aE
	co = cm
	cp = em
ag:
	if q == 0 {
		goto ah
	}
	base.MemoryCopy(m, co+cp+16, l1, q)
ah:
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = cn
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		goto ai
	}
	aH = 5
aj:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	eq = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = aH
	cu = eq
ak:
	cv = cs + cu
	er = 0
	es = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+20)) = uint8(es)
	et = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = ct
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ev + -6 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	m.StepsLeft = b - 1
	j = Fn5123(m, l2)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR == 0 {
		aT = H
		goto an
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = cR + H
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(eM) {
		cT = aS
		cU = aR
		cV = cR
		goto ao
	}
	aT = aS
an:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = aT
	cU = cS
	cV = eO
ao:
	if H == 0 {
		goto ap
	}
	cW = 16
	base.MemoryCopy(m, cU+cV+cW, j+cW, H)
ap:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = cT
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eQ&64 != 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	cX = eR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU != 0 {
		goto aq
	}
	aW = 3
ar:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = aW
	c2 = eV
as:
	c3 = c0 + c2
	eW = 0
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	*(*uint8)(unsafe.Add(a, uint32(c3)+18)) = uint8(eX)
	eY = int32(*(*uint16)(unsafe.Add(a, _consts[212])))
	*(*uint16)(unsafe.Add(a, uint32(c3)+16)) = uint16(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = c1
	m.StepsLeft = b
	return
n:
	if a0 == 8 {
		c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5)+16))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
		c = c7 + 16
		goto k
	}
	m.StepsLeft = b - 1
	c8 = Fn3416(m, I&255)
	a = m.M
	b = m.StepsLeft
	c = c8
	goto k
e:
	l = k - l3
	goto p
b:
	a2 = f + -5
	a3 = f + -4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	K = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = K
		goto at
	}
	a8 = a5
	L = K
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dd != 0 {
		a8 = ba
		L = L + a9
		goto au
	}
	k = ba
	goto e
o:
	u = l3 + 1
	if u&3 == 0 {
		f = u
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if da == 0 {
		k = u
		goto e
	}
	v = l3 + 2
	if v&3 == 0 {
		f = v
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if db == 0 {
		k = v
		goto e
	}
	a1 = 3
	w = l3 + a1
	if w&a1 == 0 {
		f = w
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dc == 0 {
		k = w
		goto e
	}
	J = l3 + 4
	if J&3 != 0 {
		k = J
		goto e
	}
	f = J
	goto b
a:
	m.StepsLeft = b
	return
t:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bg + 11
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(di) {
		bi = Q
		bj = R
		bk = bg
		goto v
	}
	S = R
	goto u
x:
	do = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = do + 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(dp) {
		W = U
		bm = T
		goto z
	}
	V = U
	goto y
A:
	if e&2 != 0 {
		goto H
	}
	if e&4 != 0 {
		goto O
	}
	goto l
B:
	bn = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bn + 10
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(du) {
		bp = X
		bq = Y
		br = bn
		goto D
	}
	Z = Y
	goto C
I:
	bz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bz + 13
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(dF) {
		bB = ad
		bC = ae
		bD = bz
		goto K
	}
	af = ae
	goto J
L:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = bF + 2
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(dK) {
		bH = ag
		bI = ah
		bJ = bF
		goto N
	}
	ai = ah
	goto M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bK + 10
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(dP) {
		bM = aj
		bN = ak
		bO = bK
		goto R
	}
	al = ak
	goto Q
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = bQ + 2
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(dV) {
		bS = am
		bT = an
		bU = bQ
		goto U
	}
	ao = an
	goto T
f:
	o = n - c
	goto W
c:
	bW = g + -5
	bX = g + -4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 4
	bZ = bW + bY
	aq = bX + bY
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b1 = -2139062144
	if (16843008-b0|b0)&b1 == b1 {
		bW = bZ
		bX = aq
		goto av
	}
	b2 = bZ
	ar = aq
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 1
	b4 = b2 + b3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d4 != 0 {
		b2 = b4
		ar = ar + b3
		goto aw
	}
	n = b4
	goto f
V:
	x = c + 1
	if x&3 == 0 {
		g = x
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if d1 == 0 {
		n = x
		goto f
	}
	y = c + 2
	if y&3 == 0 {
		g = y
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if d2 == 0 {
		n = y
		goto f
	}
	bV = 3
	z = c + bV
	if z&bV == 0 {
		g = z
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if d3 == 0 {
		n = z
		goto f
	}
	ap = c + 4
	if ap&3 != 0 {
		n = ap
		goto f
	}
	g = ap
	goto c
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = d9 + 1
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(ea) {
		ay = aw
		ca = av
		goto ac
	}
	ax = aw
	goto ab
g:
	q = p - l1
	goto ae
d:
	cc = h + -5
	cd = h + -4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	aA = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = aA
		goto ax
	}
	ci = cf
	aB = aA
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if ej != 0 {
		ci = ck
		aB = aB + cj
		goto ay
	}
	p = ck
	goto g
ad:
	A = l1 + 1
	if A&3 == 0 {
		h = A
		goto d
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if eg == 0 {
		p = A
		goto g
	}
	B = l1 + 2
	if B&3 == 0 {
		h = B
		goto d
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if eh == 0 {
		p = B
		goto g
	}
	cb = 3
	C = l1 + cb
	if C&cb == 0 {
		h = C
		goto d
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ei == 0 {
		p = C
		goto g
	}
	az = l1 + 4
	if az&3 != 0 {
		p = az
		goto g
	}
	h = az
	goto d
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cq + 5
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aG) < uint32(eo) {
		cs = aF
		ct = aG
		cu = cq
		goto ak
	}
	aH = aG
	goto aj
al:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = r + 16
	if d&3 == 0 {
		i = d
		goto h
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eC != 0 {
		goto az
	}
	t = d - d
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		aQ = t
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cM + t
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(eH) {
		cO = aP
		cP = aO
		cQ = cM
		goto aC
	}
	aQ = aP
aB:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aQ)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = aQ
	cP = cN
	cQ = eJ
aC:
	if t == 0 {
		goto aD
	}
	base.MemoryCopy(m, cP+cQ+16, d, t)
aD:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = cO
	goto j
am:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[65]))
	cw = *(*int32)(unsafe.Add(a, uint32(ex)+204))
	D = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI == ew {
		aK = D
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = cx + D
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aJ) < uint32(ey) {
		cz = aJ
		cA = aI
		cB = cx
		goto aF
	}
	aK = aJ
aE:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aK)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = aK
	cA = cy
	cB = eA
aF:
	if D == 0 {
		goto aG
	}
	cC = 16
	base.MemoryCopy(m, cA+cB+cC, cw+cC, D)
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = cz
	goto j
i:
	t = s - d
	goto aA
h:
	cD = i + -5
	cE = i + -4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 4
	cG = cD + cF
	aM = cE + cF
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	cI = -2139062144
	if (16843008-cH|cH)&cI == cI {
		cD = cG
		cE = aM
		goto aH
	}
	cJ = cG
	aN = aM
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 1
	cL = cJ + cK
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eG != 0 {
		cJ = cL
		aN = aN + cK
		goto aI
	}
	s = cL
	goto i
az:
	E = r + 17
	if E&3 == 0 {
		i = E
		goto h
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eD == 0 {
		s = E
		goto i
	}
	F = r + 18
	if F&3 == 0 {
		i = F
		goto h
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eE == 0 {
		s = F
		goto i
	}
	G = r + 19
	if G&3 == 0 {
		i = G
		goto h
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if eF == 0 {
		s = G
		goto i
	}
	aL = r + 20
	if aL&3 != 0 {
		s = aL
		goto i
	}
	i = aL
	goto h
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cY + 3
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(eT) {
		c0 = aU
		c1 = aV
		c2 = cY
		goto as
	}
	aW = aV
	goto ar
}
func Fn6627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, ao, z, bU, bV, o, J, K, ap, g, d int32
	var A, aq, j, bW, bX, bY, bZ, b0, b1, b2, b3, p, b4, ar, L, b5 int32
	var as, N, b6, at, O, b7, au, P, b8, av, Q, b9, aw, ax, ca, R int32
	var ay, cb, az, aA, G, cc, S, cd, ce, aB, aC, aD, cf, cg, aE, ch int32
	var q, ci, aF, aG, cj, aH, ck, B, cl, T, cm, cn, U, V, h, e int32
	var C, aI, k, co, cp, cq, cr, cs, ct, cu, cv, r, cw, aJ, W, cx int32
	var aK, X, cy, aL, Y, cz, aM, Z, cA, aN, aa, cB, aO, aP, cC, ab int32
	var aQ, cD, aR, aS, H, cE, ac, cF, cG, aT, aU, aV, cH, cI, aW, cJ int32
	var s, cK, aX, aY, cL, aZ, cM, D, cN, ad, cO, cP, ae, af, i, f int32
	var E, a0, l, cQ, cR, cS, cT, cU, cV, cW, cX, t, cY, a1, ag, cZ int32
	var a2, ah, c0, a3, ai, c1, a4, aj, c2, a5, ak, c3, a6, a7, c4, al int32
	var a8, c5, a9, ba, I, c6, am, c7, c8, bb, bc, bd, c9, da, be, db int32
	var u, dc, bf, bg, dd, bh, de, F, df, bi, bj, dg, dh, an, bk, di int32
	var dj, dk, dl, bl, n, dm, dn, do, dp, v, dq, dr, ds, bm, dt, bn int32
	var du, bo, dv, w, dw, dx, dy, bp, dz, bq, dA, dB, dC, x, dD, dE int32
	var dF, br, dG, bs, dH, dI, y, dJ, dK, dL, bt, dM, bu, dN, dO int32
	var bv, bw, bx, by int64
	_, _, _, _ = dr, dx, dE, dK
	bz = 0
	bA = m.G0
	c = bA - 496
	m.G0 = c
	base.MemoryFill(m, c+168, bz, int32(328))
	bB = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, 8440693, 11, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 10401120
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bC
	m.StepsLeft = b - 1
	bE = Fn3530(m, c+168)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[214])) = bE
	bG = 0
	base.MemoryFill(m, c+168, bG, int32(328))
	bH = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, 8408490, 10, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 10401216
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bI
	m.StepsLeft = b - 1
	bK = Fn3530(m, c+168)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[215])) = bK
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[216]))
	bO = *(*int32)(unsafe.Add(a, _consts[217]))
	bP = *(*int32)(unsafe.Add(a, _consts[218]))
	bQ = *(*int32)(unsafe.Add(a, _consts[219]))
	base.MemoryFill(m, c+168, bM, int32(328))
	bR = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, 8491337, 16, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 10401376
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bS
	ao = 0
	m.StepsLeft = b - 1
	z = Fn3526(m, c+168, ao, ao)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN
	m.StepsLeft = b - 1
	Fn3528(m, z, 4, c+48)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	o = z + 40
	J = 8470338
	K = 6
	ap = 0
	g = 5381
	d = ap
	A = ap
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = K + A
	if uint32(aq) < 8 {
		goto B
	}
	j = 33
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[221]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[222]))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[223]))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[224]))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[225]))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[226]))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[227]))))
	g = (((((((g*j+bW)*j+bX)*j+bY)*j+bZ)*j+b0)*j+b1)*j+b2)*j + b3
	d = d + 8
	A = A + -8
	goto A
a:
	m.StepsLeft = b
	return 0
C:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = 0
	cf = *(*int32)(unsafe.Add(a, _consts[65]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+312))
	aE = 2
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	q = Fn222(m, aC+32, cg, aE, base.B2i32(ch != aE), aD, aD)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+348))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aG
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if cj&64 != 0 {
		goto D
	}
	aH = 262
E:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aH
	ck = *(*int32)(unsafe.Add(a, uint32(aF)+316))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = ck
	m.StepsLeft = b - 1
	B = Fn5420(m, 72)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	base.MemoryCopy(m, B+16, int32(8511321), int32(48))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+64)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = B
	cm = *(*int32)(unsafe.Add(a, _consts[65]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+108))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = cn
	U = 8470345
	V = 6
	h = 5381
	e = T
	C = T
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = V + C
	if uint32(aI) < 8 {
		goto G
	}
	k = 33
	co = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))))
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[230]))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[231]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[233]))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	h = (((((((h*k+co)*k+cp)*k+cq)*k+cr)*k+cs)*k+ct)*k+cu)*k + cv
	e = e + 8
	C = C + -8
	goto F
B:
	p = J - A
	switch aq {
	default:
		R = g
	case 1:
		goto H
	case 2:
		av = g
		Q = p
		goto i
	case 3:
		goto I
	case 4:
		at = g
		O = p
		goto j
	case 5:
		goto J
	case 6:
		ar = g
		L = p
		goto k
	case 7:
		goto K
	}
L:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = ay + (cb|R)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != -1 {
		goto N
	}
	aB = 0
O:
	goto C
l:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	R = aw*33 + ca
	goto L
i:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aw = av*33 + b9
	ax = Q + 1
	goto l
m:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	av = au*33 + b8
	Q = P + 1
	goto i
j:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	au = at*33 + b7
	P = O + 1
	goto m
n:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	at = as*33 + b6
	O = N + 1
	goto j
k:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	as = ar*33 + b5
	N = L + 1
	goto n
K:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))))
	ar = g*33 + b4
	L = J - A + 1
	goto k
H:
	aw = g
	ax = p
	goto l
I:
	au = g
	P = p
	goto m
J:
	as = g
	N = p
	goto n
N:
	G = ay + aA
	cc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cc != R|-2147483648 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if S == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cd != K {
		goto c
	}
	m.StepsLeft = b - 1
	ce = Fn7207(m, S+16, J, K)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		aB = G
		goto O
	}
c:
	az = G + 12
	goto M
D:
	aH = 6
	goto E
P:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 0
	cH = *(*int32)(unsafe.Add(a, _consts[65]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+312))
	aW = 2
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	m.StepsLeft = b - 1
	s = Fn222(m, aU+32, cI, aW, base.B2i32(cJ != aW), aV, aV)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+348))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = aY
	cL = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cL&64 != 0 {
		goto Q
	}
	aZ = 262
R:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = aZ
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+316))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cM
	m.StepsLeft = b - 1
	D = Fn5420(m, 72)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 214748364800
	*(*int64)(unsafe.Add(a, uint32(D))) = 644245094401
	base.MemoryCopy(m, D+16, int32(8511205), int32(50))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+66)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = D
	cO = *(*int32)(unsafe.Add(a, _consts[65]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+108))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = cP
	ae = 8419926
	af = 8
	i = 5381
	f = ad
	E = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = af + E
	if uint32(a0) < 8 {
		goto T
	}
	l = 33
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[235]))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[237]))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[238]))))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[239]))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[240]))))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[241]))))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))))
	i = (((((((i*l+cQ)*l+cR)*l+cS)*l+cT)*l+cU)*l+cV)*l+cW)*l + cX
	f = f + 8
	E = E + -8
	goto S
G:
	r = U - C
	switch aI {
	default:
		ab = h
	case 1:
		goto U
	case 2:
		aN = h
		aa = r
		goto o
	case 3:
		goto V
	case 4:
		aL = h
		Y = r
		goto p
	case 5:
		goto W
	case 6:
		aJ = h
		W = r
		goto q
	case 7:
		goto X
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = aQ + (cD|ab)<<2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != -1 {
		goto aa
	}
	aT = 0
ab:
	goto P
r:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	ab = aO*33 + cC
	goto Y
o:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aO = aN*33 + cB
	aP = aa + 1
	goto r
s:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aN = aM*33 + cA
	aa = Z + 1
	goto o
p:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aM = aL*33 + cz
	Z = Y + 1
	goto s
t:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aL = aK*33 + cy
	Y = X + 1
	goto p
q:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aK = aJ*33 + cx
	X = W + 1
	goto t
X:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))))
	aJ = h*33 + cw
	W = U - C + 1
	goto q
U:
	aO = h
	aP = r
	goto r
V:
	aM = h
	Z = r
	goto s
W:
	aK = h
	X = r
	goto t
aa:
	H = aQ + aS
	cE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cE != ab|-2147483648 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ac == 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cF != V {
		goto d
	}
	m.StepsLeft = b - 1
	cG = Fn7207(m, ac+16, U, V)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		aT = H
		goto ab
	}
d:
	aR = H + 12
	goto Z
Q:
	aZ = 6
	goto R
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[65]))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+312))
	be = 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	m.StepsLeft = b - 1
	u = Fn222(m, bc+32, da, be, base.B2i32(db != be), bd, bd)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[65]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+348))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = bg
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dd&64 != 0 {
		goto ad
	}
	bh = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bh
	de = *(*int32)(unsafe.Add(a, uint32(bf)+316))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = de
	m.StepsLeft = b - 1
	F = Fn5420(m, 72)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 219043332096
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	bi = 16
	base.MemoryCopy(m, F+bi, int32(8511453), int32(51))
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+67)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = F
	dg = *(*int32)(unsafe.Add(a, _consts[65]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+108))
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = dh
	*(*int32)(unsafe.Add(a, _consts[243])) = z
	*(*int32)(unsafe.Add(a, uint32(z)+248)) = 3543
	an = 11256356
	*(*int32)(unsafe.Add(a, uint32(z)+236)) = an
	bk = 104
	base.MemoryCopy(m, an, int32(10147600), bk)
	*(*int32)(unsafe.Add(a, _consts[244])) = 3544
	*(*int32)(unsafe.Add(a, _consts[245])) = 64
	*(*int32)(unsafe.Add(a, _consts[246])) = 3545
	*(*int32)(unsafe.Add(a, _consts[247])) = 3546
	*(*int32)(unsafe.Add(a, _consts[248])) = 3547
	*(*int32)(unsafe.Add(a, _consts[249])) = 3548
	*(*int32)(unsafe.Add(a, _consts[250])) = 3549
	*(*int32)(unsafe.Add(a, _consts[251])) = 3550
	*(*int32)(unsafe.Add(a, _consts[252])) = 3551
	base.MemoryCopy(m, int32(11256460), an, bk)
	*(*int32)(unsafe.Add(a, _consts[253])) = 3552
	di = *(*int32)(unsafe.Add(a, _consts[254]))
	base.MemoryFill(m, c+168, bj, int32(328))
	dj = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, 8438117, bi, 1)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 10402688
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = dk
	bl = 0
	m.StepsLeft = b - 1
	n = Fn3526(m, c+168, bl, bl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = di
	m.StepsLeft = b - 1
	Fn3528(m, n, 1, c+32)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 4
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = do
	dp = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	v = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, 8519518, 12, 1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = bv
	m.StepsLeft = b - 1
	dr = Fn3553(m, n, v, c+152, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bm&64 != 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn != 0 {
		goto e
	}
	if bm&128 == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 4
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bo
	dv = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	w = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, 8528143, 12, bo)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bw
	m.StepsLeft = b - 1
	dx = Fn3553(m, n, w, c+128, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bp&64 != 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto f
	}
	if bp&128 == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn7239(m, w)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 4
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dB
	dC = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	x = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, 8533853, 16, 1)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bx
	m.StepsLeft = b - 1
	dE = Fn3553(m, n, x, c+104, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if br&64 != 0 {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	bs = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto g
	}
	if br&128 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2
	dI = *(*int32)(unsafe.Add(a, _consts[213]))
	m.StepsLeft = b - 1
	y = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, 8533646, 14, 1)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	by = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = by
	m.StepsLeft = b - 1
	dK = Fn3553(m, n, y, c+80, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bt&64 != 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto b
	}
	if bt&128 == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn7239(m, y)
	a = m.M
	b = m.StepsLeft
b:
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[255])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+248)) = 3543
	*(*int32)(unsafe.Add(a, uint32(n)+236)) = 11256460
	m.G0 = c + 496
	m.StepsLeft = b
	return dO
T:
	t = ae - E
	switch a0 {
	default:
		al = i
	case 1:
		goto aj
	case 2:
		a5 = i
		ak = t
		goto u
	case 3:
		goto ak
	case 4:
		a3 = i
		ai = t
		goto v
	case 5:
		goto al
	case 6:
		a1 = i
		ag = t
		goto w
	case 7:
		goto am
	}
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a9 = a8 + (c5|al)<<2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != -1 {
		goto ap
	}
	bb = 0
aq:
	goto ac
x:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	al = a6*33 + c4
	goto an
u:
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	a6 = a5*33 + c3
	a7 = ak + 1
	goto x
y:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	a5 = a4*33 + c2
	ak = aj + 1
	goto u
v:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a4 = a3*33 + c1
	aj = ai + 1
	goto y
z:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a3 = a2*33 + c0
	ai = ah + 1
	goto v
w:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a2 = a1*33 + cZ
	ah = ag + 1
	goto z
am:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[235]))))
	a1 = i*33 + cY
	ag = ae - E + 1
	goto w
aj:
	a6 = i
	a7 = t
	goto x
ak:
	a4 = i
	aj = t
	goto y
al:
	a2 = i
	ah = t
	goto z
ap:
	I = a8 + ba
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if c6 != al|-2147483648 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if am == 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if c7 != af {
		goto h
	}
	m.StepsLeft = b - 1
	c8 = Fn7207(m, am+16, ae, af)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		bb = I
		goto aq
	}
h:
	a9 = I + 12
	goto ao
ad:
	bh = 6
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto e
ag:
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto f
ah:
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto g
ai:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, c, e, a5, ai, a6, n, C, a7, aj, D, E, F, ak, al, am int32
	var an, ao, G, a8, a9, H, I, ba, ap, J, K, L, aq, ar, as, at int32
	var au, N, f, O, bb, av, bc, bd, be, bf, bg, bh, bi, bj, d, bk int32
	var bl, bm, j, bn, bo, bp, bq, h, br, bs, bt, bu, bv, aw, P, ax int32
	var ay, az, aA, aB, bw, bx, Q, g, by, bz, aC, aD, bA, bB, bC, bD int32
	var bE, bF, bG, aE, bH, bI, bJ, bK, bL, aF, aG, bM, aH, bN, bO, aI int32
	var aJ, i, aK, aL, l, bP, R, bQ, o, bR, aM, bS, bT, aN, bU, bV int32
	var aO, aP, bW, bX, bY, k, S, p, T, U, V, q, aQ, r, s, W int32
	var t, X, Y, Z, u, aR, v, w, aa, x, ab, ac, ad, y, aS, z int32
	var A, bZ, b0, ae, b1, b2, b3, b4, b5, b6, aT, aU, b7, b8, b9, aV int32
	var aW, aX, ca, cb, aY, cc, aZ, cd, af, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, a0, a1, ag, a2, ah, cs, a3, ct, cu int32
	var B, cv int32
	_, _, _, _, _, _, _, _, _, _, _, _ = be, bA, bN, bS, bW, b1, b4, b7, ca, cm, cp, cr
	a4 = m.G0
	c = a4 - 208
	m.G0 = c
	e = l0 & 30719
	a5 = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[256])))
	if a6 != ai {
		f = ai
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[257]))
	if n == 0 {
		f = 1
		goto c
	}
	if n == l3 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if C != a7 {
		f = 1
		goto c
	}
	aj = 16
	D = 0
	if C == D {
		G = D
		goto k
	}
	E = n + aj
	F = l3 + aj
	ak = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != am {
		goto x
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		E = E + an
		F = F + an
		ak = ao
		goto w
	}
	G = D
k:
	if G != 0 {
		f = 1
		goto c
	}
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[258])))
	if a8 != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[259]))
	if a9 != l2 {
		f = 1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[260]))
	if H == l1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I != ba {
		f = 1
		goto c
	}
	ap = 16
	J = 0
	if I == J {
		N = J
		goto m
	}
	K = H + ap
	L = l1 + ap
	aq = I
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ar != as {
		goto z
	}
	at = 1
	au = aq + -1
	if au != 0 {
		K = K + at
		L = L + at
		aq = au
		goto y
	}
	N = J
m:
	if N != 0 {
		f = 1
		goto c
	}
l:
	f = 0
c:
	O = base.I32_popcnt(e)
	bb = *(*int32)(unsafe.Add(a, _consts[261]))
	if bb != 1 {
		goto e
	}
	if O != 1 {
		goto e
	}
	av = base.I32_ctz(e)
	if 9 < uint32(av) {
		goto e
	}
	if int32(1)<<(uint(av)%32)&674 == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if bc != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, _consts[262]))
	m.StepsLeft = b - 1
	be = Fn3406(m, bd, l3, 0, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
d:
	m.G0 = c + 208
	m.StepsLeft = b
	return
x:
	G = al - am
	goto k
z:
	N = ar - as
	goto m
e:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if bg == 0 {
		d = a5
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, _consts[263]))
	m.StepsLeft = b - 1
	bi = Fn3398(m, bh, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = bi
A:
	if f == 0 {
		h = l1
		goto B
	}
	m.StepsLeft = b - 1
	Fn6853(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if l1 != 0 {
		j = l1
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, _consts[65]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	j = bm
C:
	*(*int32)(unsafe.Add(a, _consts[264])) = e
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bn&64 != 0 {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo + 1
D:
	*(*int32)(unsafe.Add(a, _consts[257])) = l3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bp&64 != 0 {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
E:
	*(*int32)(unsafe.Add(a, _consts[259])) = l2
	*(*int32)(unsafe.Add(a, _consts[260])) = j
	h = j
B:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[165]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+152))
	if base.B2i32(bt != br) == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn2739(m)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
F:
	if f == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[265]))
	if bv&e|l0&48 == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	if ax != 0 {
		goto n
	}
	if P&255 != 0 {
		goto n
	}
	if aw&1 != 0 {
		goto b
	}
n:
	ay = 5
	az = 8439109
	if O != 1 {
		Q = ay
		g = az
		goto o
	}
	aA = base.I32_ctz(e)
	if 14 < uint32(aA) {
		Q = ay
		g = az
		goto o
	}
	aB = aA << 2
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[269])))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[270])))
	Q = bw
	g = bx
o:
	if ax != 0 {
		goto p
	}
	if aw&1 != 0 {
		aE = P
		goto G
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	if by != 1 {
		goto p
	}
	if P&255 != 0 {
		goto H
	}
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+180))) = d + 16
	if bz != 0 {
		goto I
	}
	aC = 8581403
J:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l2
	aD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = h + aD
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l3 + aD
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	m.StepsLeft = b - 1
	bA = Fn5312(m, c+196, 0, 8426536, c+160)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn6836(m, bC, Q)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn5416(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	aE = bG
G:
	if aE&255 == 0 {
		goto b
	}
H:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	if bH&(bI^-1)&1 != 0 {
		goto K
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	if bJ&1 == 0 {
		goto b
	}
K:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[273])))
	if bK != 1 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d + aF
	if bL != 0 {
		goto M
	}
	aG = 8581403
N:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aG
	bM = *(*int32)(unsafe.Add(a, _consts[274]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3 + aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + aH
	m.StepsLeft = b - 1
	bN = Fn6835(m, 8534824, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
b:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY&64 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto f
	}
	if aY&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
f:
	if O != 1 {
		goto d
	}
	af = base.I32_ctz(e)
	if 12 < uint32(af) {
		goto d
	}
	if int32(1)<<(uint(af)%32)&4421 != 0 {
		goto P
	}
	if af != 4 {
		goto d
	}
	ce = 0
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
	if cf == ce {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[275])) = 255
R:
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	if cj != 0 {
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[276])))
	if ck&255 != 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[277]))
	if cl != 200 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 8439542
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 34
	m.StepsLeft = b - 1
	cm = Fn2794(m, 0, c+196)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
g:
	if l0&32768 != 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, _consts[278]))
	m.StepsLeft = b - 1
	cp = Fn5428(m, co)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 11253020
	a0 = *(*int32)(unsafe.Add(a, _consts[279]))
	if a0 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[280]))
	if uint32(a1) < 2 {
		goto q
	}
	ag = a0 + 4
	a2 = a1<<2 + -4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&1 != 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cs | 256
T:
	a3 = a2 + -4
	if a3 != 0 {
		ag = ag + 4
		a2 = a3
		goto S
	}
q:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[281])))
	if ct != 1 {
		goto r
	}
	if e == 64 {
		goto U
	}
	if e != 4 {
		goto r
	}
U:
	m.StepsLeft = b - 1
	Fn4878(m)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn91(m, 11252060, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn91(m, 11252352, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn91(m, 11252420, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[282])) = 0
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[283])) = uint8(B)
	*(*uint8)(unsafe.Add(a, _consts[284])) = uint8(B)
	*(*uint8)(unsafe.Add(a, _consts[281])) = uint8(B)
	*(*int32)(unsafe.Add(a, _consts[285])) = B
r:
	m.StepsLeft = b - 1
	Fn5330(m, 8515355, 1540)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
I:
	aC = 8580108
	goto J
L:
	aI = 0
	m.StepsLeft = b - 1
	aJ = Fn185(m, 8471740, 20, 0, aI)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto V
	}
	i = aI
W:
	aK = 0
	m.StepsLeft = b - 1
	aL = Fn185(m, 8471720, 19, 0, aK)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto X
	}
	l = aK
Y:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	if bP != 1 {
		goto Z
	}
	if l != 0 {
		goto aa
	}
	R = 8581403
ab:
	switch e + -1 {
	case 0, 3:
		goto ac
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+60))) = R
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	if bV != 0 {
		goto ad
	}
	aO = 8581403
ae:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if i != 0 {
		goto af
	}
	aP = 8581403
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	m.StepsLeft = b - 1
	bW = Fn6837(m, 8435352, c+32)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
M:
	aG = 8580108
	goto N
V:
	i = aJ + 16
	goto W
X:
	l = aL + 16
	goto Y
Z:
	bY = 0
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == bY {
		r = S
		s = p
		goto h
	}
	if p != S&255 {
		r = S
		s = p
		goto h
	}
	T = k + 1
	U = 8468219
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if q == 0 {
		r = V
		s = q
		goto h
	}
	aQ = 1
	if q == V&255 {
		T = T + aQ
		U = U + aQ
		goto ah
	}
	r = V
	s = q
h:
	if s-r&255 == 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[288])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == 0 {
		v = W
		w = t
		goto i
	}
	if t != W&255 {
		v = W
		w = t
		goto i
	}
	X = k + 1
	Y = 8468776
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if u == 0 {
		v = Z
		w = u
		goto i
	}
	aR = 1
	if u == Z&255 {
		X = X + aR
		Y = Y + aR
		goto ai
	}
	v = Z
	w = u
i:
	if w-v&255 == 0 {
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[289])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x == 0 {
		z = aa
		A = x
		goto j
	}
	if x != aa&255 {
		z = aa
		A = x
		goto j
	}
	ab = k + 1
	ac = 8474551
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if y == 0 {
		z = ad
		A = y
		goto j
	}
	aS = 1
	if y == ad&255 {
		ab = ab + aS
		ac = ac + aS
		goto aj
	}
	z = ad
	A = y
j:
	if A-z&255 != 0 {
		goto t
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	if bZ&255 == 2 {
		goto u
	}
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto ak
	}
	aV = 8581403
al:
	*(*int32)(unsafe.Add(a, uint32(c+156))) = aV
	*(*int32)(unsafe.Add(a, uint32(c+152))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+144))) = l2
	if b9 != 0 {
		goto am
	}
	aW = 8581403
an:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	if i != 0 {
		goto ao
	}
	aX = 8581403
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aX
	m.StepsLeft = b - 1
	ca = Fn6837(m, 8435318, c+128)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
aa:
	R = l
	goto ab
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	o = Fn6839(m, l3+16, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+84))) = R
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	if i != 0 {
		goto aq
	}
	aM = 8581403
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o + 16
	m.StepsLeft = b - 1
	bS = Fn6835(m, 8435420, c+64)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aN&64 != 0 {
		goto b
	}
	if aN&128 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	aM = i
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
ad:
	aO = 8580108
	goto ae
af:
	aP = i
	goto ag
u:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	ae = *(*int32)(unsafe.Add(a, _consts[290]))
	m.StepsLeft = b - 1
	b1 = Fn7168(m, ae, 8570223, c+112)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	b4 = Fn7176(m, l3+16, 1, b3, ae)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d + aT
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h + aT
	if b6 != 0 {
		goto at
	}
	aU = 8581403
au:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aU
	m.StepsLeft = b - 1
	b7 = Fn7168(m, ae, 8572771, c+96)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
s:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	if b0 != 2 {
		goto t
	}
	goto u
at:
	aU = 8580108
	goto au
ak:
	aV = l
	goto al
am:
	aW = 8580108
	goto an
ao:
	aX = i
	goto ap
O:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, _consts[275])) = 255
	ch = 0
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
	if ci == ch {
		goto d
	}
	goto R
Q:
	m.StepsLeft = b - 1
	Fn7045(m, -2)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7261(m *base.Module) int32 {
	return 0
}
