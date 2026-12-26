package p6

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p5"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 <= b {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		return c + d*(b+-1)
	}
	return 0
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var al, be, b, w, f, O, V, am, bf, an, W, g, X, bg, ao, ap int32
	var aq, ar, as, bh, P, Y, h, bi, n, at, bj, bk, bl, bm, x, bn int32
	var bo, au, bp, k, Z, av, o, aw, bq, br, ax, Q, R, ay, az, p int32
	var aa, y, aA, aB, bs, i, ab, aC, aD, q, z, bt, r, aE, bu, bv int32
	var bw, bx, A, by, bz, aF, bA, S, B, bB, j, bC, bD, bE, aG, aH int32
	var ac, aI, e, s, ad, T, l, bF, aJ, aK, bG, bH, t, aL, bI, bJ int32
	var bK, bL, C, bM, bN, aM, bO, aN, aO, bP, bQ, ae, bR, bS, bT, af int32
	var bU, bV, bW, aP, bX, aQ, bY, ag, bZ, b0, b1, b2, D, b3, b4, aR int32
	var b5, aS, E, b6, b7, aT, b8, aU, F, b9, ca, aV, cb, u, aW, U int32
	var G, v, aX, cc, cd, aY, ce, aZ, cf, a0, cg, ch, H, ci, cj, a1 int32
	var ck, a2, I, cl, cm, a3, cn, a4, J, co, cp, a5, cq, cr, cs, ah int32
	var ct, cu, cv, ai, cw, cx, cy, a6, cz, a7, cA, aj, cB, cC, cD, cE int32
	var K, cF, cG, a8, cH, a9, L, cI, cJ, ba, cK, bb, N, cL, cM, bc int32
	var cN, bd, d int32
	var ak int64
	al = 0
	be = m.G0
	b = be - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	f = l0 + 16
	O = al
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = l0 + O
	am = V + 16
	if uint32(w+f) <= uint32(am) {
		goto m
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = bf + -9
	if 23 < uint32(an) {
		goto m
	}
	if int32(1)<<(uint(an)%32)&8388639 != 0 {
		O = O + 1
		goto F
	}
m:
	W = V + 16
	g = w + l0 + 15
	X = w - O
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(g+1) <= uint32(W) {
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ao = bg + -9
	if 23 < uint32(ao) {
		goto n
	}
	if int32(1)<<(uint(ao)%32)&8388639 != 0 {
		ap = -1
		g = g + ap
		X = X + ap
		goto G
	}
n:
	if X == 0 {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch aq + -43 {
	case 0:
		ar = 0
		goto p
	default:
	case 2:
		goto H
	}
	P = 0
	Y = aq
	h = W
I:
	if uint32(base.I32_extend8_s(Y)+-48) < 10 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, w)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*uint8)(unsafe.Add(a, uint32(at+bj)+16)) = uint8(n)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk + 16
	m.StepsLeft = c - 1
	bl = Fn5314(m, n, 8390250, b+96)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		d = n
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bn&64 != 0 {
		d = n
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	au = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		d = n
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, x)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
o:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd
	d = bd
	goto b
p:
	as = V + 17
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	P = ar
	Y = bh
	h = as
	goto I
H:
	ar = 1
	goto p
J:
	k = g + 1
	if Y&255 != 48 {
		goto q
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if uint32(Z+-48) < 10 {
		goto q
	}
	if k == h+1 {
		goto o
	}
	av = 0
	o = Z & 255
	switch o + -71 {
	case 0, 4, 6:
		S = av
		B = h
		goto d
	case 1, 2, 3, 5, 7:
		goto h
	case 8:
		goto r
	default:
	}
	switch o + -103 {
	case 0, 4, 6:
		S = av
		B = h
		goto d
	case 1, 2, 3, 5, 7:
		goto h
	case 8:
		goto r
	default:
	}
	if o == 66 {
		goto s
	}
	if o != 88 {
		goto K
	}
	Q = 16
	R = 0
i:
	ay = 2
	az = h + ay
	if k == az {
		goto c
	}
	p = ay
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = h + p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(k) <= uint32(aa) {
		goto M
	}
	aA = y + -9
	if 23 < uint32(aA) {
		goto t
	}
	if int32(1)<<(uint(aA)%32)&8388639 == 0 {
		goto t
	}
	p = p + 1
	goto L
a:
	m.StepsLeft = c
	return 0
d:
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = bB
	m.StepsLeft = c - 1
	j = Fn7203(m, B, b+140, S)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if bD == 68 {
		goto u
	}
	if l1 == 0 {
		goto N
	}
	if P != 0 {
		goto O
	}
	e = j
	s = 0
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ad == B {
		goto P
	}
	T = ad - l0 + -16
	l = ad
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) <= uint32(l) {
		goto j
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aJ = bF + -9
	if 23 < uint32(aJ) {
		goto j
	}
	if int32(1)<<(uint(aJ)%32)&8388639 == 0 {
		goto j
	}
	aK = 1
	T = T + aK
	l = l + aK
	goto Q
q:
	S = 0
	B = h
	goto d
s:
	ax = 2
	Q = ax
	R = ax
	goto i
r:
	Q = 8
	R = 2
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aw = 0
	m.StepsLeft = c - 1
	bq = Fn5314(m, aw, 8390346, b+64)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq
	d = aw
	goto b
K:
	if o == 98 {
		goto s
	}
	if o == 120 {
		Q = 16
		R = 0
		goto i
	}
	goto h
c:
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, w)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	r = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+bu)+16)) = uint8(r)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv + 16
	m.StepsLeft = c - 1
	bw = Fn5314(m, r, 8390150, b+80)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bw
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		d = r
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if by&64 != 0 {
		d = r
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		d = r
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, A)
	a = m.M
	c = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = r
	goto b
k:
	if ab&255 != 48 {
		z = i
		goto f
	}
	aC = h + i
	if k == aC+1 {
		z = i
		goto f
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	if uint32(aD+-48) < 10 {
		z = i
		goto f
	}
	q = aD & 255
	if q == 66 {
		goto R
	}
	if q == 79 {
		goto c
	}
	if q == 88 {
		goto c
	}
	if q == 120 {
		goto c
	}
	if q == 111 {
		goto c
	}
	if q != 98 {
		z = i
		goto f
	}
R:
	z = i + R
f:
	if z == 2 {
		S = Q
		B = az
		goto d
	}
	goto c
v:
	aB = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aB))))
	i = p + aB
	ab = bs
	goto k
t:
	switch y + -43 {
	case 0, 2:
		goto v
	default:
		i = p
		ab = y
		goto k
	}
M:
	switch y + -43 {
	case 0, 2:
		goto v
	default:
		i = p
		ab = y
		goto k
	}
u:
	e = j
	s = 1
	goto e
N:
	ac = 0
	if P&base.B2i32(j == -2147483648) == ac {
		goto S
	}
	e = -2147483648
	s = ac
	goto e
O:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aG = base.B2i32(j != 1) | base.B2i32(k != bE)
	if aG != 0 {
		goto T
	}
	aH = -1
U:
	e = aH
	s = aG
	goto e
T:
	aH = j
	goto U
S:
	if j < 0 {
		goto u
	}
	if P != 0 {
		goto V
	}
	aI = j
W:
	e = aI
	s = ac
	goto e
V:
	aI = 0 - j
	goto W
j:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if k == l {
		v = e
		aX = s
		goto w
	}
	aN = 1073741824
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aO + -71 {
	case 0:
		u = aN
		goto g
	case 1, 2, 3, 5:
		goto X
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	switch aO + -103 {
	case 0:
		u = aN
		goto g
	default:
	case 4:
		goto x
	case 6:
		goto y
	}
X:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, bP)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+bR)+16)) = uint8(bS)
Y:
	m.StepsLeft = c - 1
	Fn5448(m, b+120, f, T)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto Z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(af+bU)+16)) = uint8(bV)
Z:
	m.StepsLeft = c - 1
	Fn5448(m, b+112, g, 1)
	a = m.M
	c = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+bX)+16)) = uint8(aQ)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ag = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bY + ag
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ + ag
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0 + ag
	m.StepsLeft = c - 1
	b1 = Fn5314(m, aQ, 8390053, b+32)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		goto aa
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if b3&64 != 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn5416(m, D)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
aa:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == aS {
		goto ab
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if b6&64 != 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn5416(m, E)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == aU {
		d = e
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if b9&64 != 0 {
		d = e
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		d = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, F)
	a = m.M
	c = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = e
	goto b
P:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, bG)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	t = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+bI)+16)) = uint8(t)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 16
	m.StepsLeft = c - 1
	bK = Fn5314(m, t, 8390250, b)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bK
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		d = t
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bM&64 != 0 {
		d = t
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		d = t
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, C)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = t
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = v
	goto b
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, cr)
	a = m.M
	c = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+ct)+16)) = uint8(cu)
ae:
	m.StepsLeft = c - 1
	Fn5448(m, b+120, f, T)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+cw)+16)) = uint8(cx)
af:
	m.StepsLeft = c - 1
	Fn5448(m, b+112, g, 1)
	a = m.M
	c = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+cz)+16)) = uint8(a7)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj = 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + aj
	cB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB + aj
	cC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC + aj
	m.StepsLeft = c - 1
	cD = Fn5314(m, a7, 8389979, b+48)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cD
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto ag
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cF&64 != 0 {
		goto B
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn5416(m, K)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
ag:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == a9 {
		goto ah
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if cI&64 != 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn5416(m, L)
	a = m.M
	c = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
ah:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == bb {
		d = G
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if cL&64 != 0 {
		d = G
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		d = G
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, N)
	a = m.M
	c = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d = G
	goto b
w:
	if aX == 0 {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5448(m, b+128, f, cc)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+ce)+16)) = uint8(aZ)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a0 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf + a0
	m.StepsLeft = c - 1
	cg = Fn5314(m, aZ, 8389883, b+a0)
	a = m.M
	c = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto ai
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ci&64 != 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	a1 = cj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn5416(m, H)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
ai:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == a2 {
		goto aj
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if cl&64 != 0 {
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	a3 = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn5416(m, I)
	a = m.M
	c = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == a4 {
		d = v
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if co&64 != 0 {
		d = v
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		d = v
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, J)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = v
	goto b
g:
	if s != 0 {
		U = 1
		goto l
	}
	if l1 != 0 {
		goto ak
	}
	aW = base.I32_ctz(u)
	if e < 1 {
		goto al
	}
	U = base.B2i32(uint32(int32(base.Ui32(int32(2147483647))>>(uint(aW)%32))) < uint32(e))
l:
	G = u * e
	if g != l {
		goto ad
	}
	v = G
	aX = U
	goto w
y:
	u = 1048576
	goto g
x:
	u = 1024
	goto g
ak:
	U = base.B2i32(uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(u))%32))) < uint32(e))
	goto l
al:
	U = base.B2i32(e < 0-int32(base.Ui32(int32(-2147483648))>>(uint(aW)%32)))
	goto l
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cX, n4, c, cY, g4, g5, n5, g6, g7, n6, n7, U, cZ, n8, c0, n9 int32
	var oa, g8, ob, oc, c1, od, oe, g9, of, og, bG, bH, bI, bJ, oh, oi int32
	var ha, bg, oj, ok, ol, om, on, bK, oo, op, oq, bL, c2, hb, or, c3 int32
	var hc, hd, os, he, ot, ou, aE, ov, ow, ox, hf, oy, hg, oz, d, oA int32
	var g, oB, oC, hh, oD, P, z, oE, V, c4, oF, hi, hj, c5, hk, bM int32
	var bN, oG, hl, oH, oI, hm, c6, hn, c7, bh, oJ, ho, oK, bO, aF, c8 int32
	var hp, oL, c9, hq, oM, hr, da, db, hs, ht, hu, hv, hw, hx, oN, dc int32
	var oO, dd, de, df, hy, hz, hA, hB, hC, dg, oP, hD, oQ, bi, oR, oS int32
	var oT, oU, ag, hE, oV, oW, hF, oX, j, ah, oY, A, aN, dh, hG, oZ int32
	var di, hH, hI, o0, hJ, o1, dj, o2, dk, dl, dm, hK, hL, hM, hN, hO int32
	var dn, do, o3, hP, hQ, dp, hR, bP, bQ, o4, hS, o5, o6, hT, dq, hU int32
	var dr, bj, o7, o8, aO, o9, ds, dt, hV, hW, hX, hY, hZ, h0, pa, h1 int32
	var pb, bk, pc, pd, pe, pf, pg, ph, pi, pj, h2, pk, bl, pl, pm, pn int32
	var po, aG, h3, pp, pq, pr, h4, ps, h, W, pt, as, du, pu, h5, h6 int32
	var dv, h7, bR, bS, pv, h8, pw, px, h9, dw, ia, dx, bT, py, dy, pz int32
	var pA, ib, pB, pC, aP, pD, pE, ic, pF, pG, pH, p, aQ, id, ie, pI int32
	var dz, ig, ih, pJ, ii, pK, dA, pL, dB, dC, dD, ij, ik, il, im, in int32
	var dE, pM, io, pN, bm, pO, pP, ip, pQ, pR, dF, dG, pS, iq, dH, ir int32
	var bU, bV, pT, is, pU, pV, it, dI, iu, dJ, bn, pW, pX, bW, pY, pZ int32
	var p0, p1, aR, p2, p3, iv, p4, aH, iw, p5, p6, p7, ix, p8, e, w int32
	var p9, s, qa, dK, qb, iy, iz, dL, iA, bX, bY, qc, iB, qd, qe, iC int32
	var dM, iD, dN, bZ, qf, dO, qg, qh, iE, qi, qj, aS, qk, ql, iF, aT int32
	var iG, iH, qm, dP, iI, iJ, qn, iK, qo, dQ, qp, dR, dS, dT, iL, iM int32
	var iN, iO, iP, dU, qq, iQ, qr, bo, qs, qt, qu, qv, qw, qx, qy, q int32
	var aU, iR, iS, qz, dV, iT, iU, qA, iV, qB, dW, qC, dX, dY, dZ, iW int32
	var iX, iY, iZ, i0, d0, qD, i1, qE, bp, qF, qG, i2, qH, qI, d1, d2 int32
	var qJ, i3, d3, i4, b0, b1, qK, i5, qL, qM, i6, d4, i7, d5, bq, qN int32
	var qO, b2, qP, qQ, qR, qS, aV, qT, qU, i8, qV, X, i9, qW, qX, f int32
	var qY, ja, qZ, q0, q1, jb, q2, Q, at, q3, Y, d6, q4, jc, jd, d7 int32
	var je, b3, b4, q5, jf, q6, q7, jg, d8, jh, d9, br, ji, jj, jk, b5 int32
	var jl, aI, ea, jm, q8, eb, jn, q9, jo, ec, ed, jp, jq, jr, js, jt int32
	var ju, ra, ee, rb, ef, eg, eh, jv, jw, jx, jy, jz, ei, jA, rc, rd int32
	var re, aW, rf, jB, rg, rh, jC, ej, ri, b6, rj, rk, rl, rm, rn, ai int32
	var ro, jD, rp, B, C, rq, R, aX, jE, jF, rr, ek, jG, jH, rs, jI int32
	var rt, el, ru, em, en, eo, jJ, jK, jL, jM, jN, ep, eq, rv, jO, jP int32
	var er, jQ, b7, b8, rw, jR, rx, ry, jS, es, jT, et, b9, rz, eu, rA int32
	var jU, jV, jW, rB, ev, jX, rC, ca, rD, rE, rF, cb, rG, jY, rH, rI int32
	var rJ, Z, jZ, rK, rL, ew, aa, aj, j0, ex, cc, rM, rN, rO, j1, j2 int32
	var D, j3, rP, ey, aJ, j4, rQ, ez, j5, j6, rR, j7, rS, eA, rT, eB int32
	var eC, eD, j8, j9, ka, kb, kc, eE, rU, rV, au, eF, kd, rW, eG, ke int32
	var rX, kf, rY, rZ, kg, r0, aY, r1, r2, r3, r4, r5, r6, kh, r7, av int32
	var eH, ki, r8, eI, kj, r9, kk, sa, sb, kl, sc, sd, o, se, eJ, eK int32
	var sf, km, eL, eM, eN, kn, ko, kp, kq, kr, eO, ks, sg, sh, si, ak int32
	var kt, sj, sk, eP, eQ, sl, ku, eR, kv, cd, ce, sm, kw, sn, so, kx int32
	var eS, ky, eT, bs, sp, sq, cf, sr, kz, ss, st, eU, su, cg, sv, sw int32
	var sx, kA, sy, sz, sA, sB, sC, sD, ch, sE, eV, sF, kB, sG, eW, sH int32
	var eX, sI, kC, eY, eZ, sJ, aw, kD, sK, sL, e0, ax, kE, e1, al, ci int32
	var sM, sN, sO, kF, bt, kG, kH, sP, kI, sQ, sR, aZ, sS, sT, sU, sV int32
	var sW, sX, kJ, sY, E, a0, kK, kL, sZ, e2, kM, kN, s0, kO, s1, e3 int32
	var s2, e4, e5, e6, kP, kQ, kR, kS, kT, e7, kU, s3, s4, s5, am, kV int32
	var s6, s7, e8, e9, s8, kW, fa, kX, cj, ck, s9, kY, ta, tb, kZ, fb int32
	var k0, fc, bu, tc, td, cl, te, k1, tf, tg, fd, th, cm, ti, tj, tk int32
	var k2, tl, tm, tn, to, tp, tq, cn, tr, fe, ts, k3, tt, a1, tu, ff int32
	var tv, k4, tw, bv, tx, ty, k5, tz, r, x, tA, t, tB, fg, tC, k6 int32
	var k7, fh, k8, co, cp, tD, k9, tE, tF, la, fi, lb, fj, cq, tG, fk int32
	var tH, lc, ld, le, tI, fl, lf, tJ, cr, tK, a2, lg, lh, tL, fm, li int32
	var lj, tM, lk, tN, fn, tO, fo, fp, fq, ll, lm, ln, lo, lp, fr, tP int32
	var tQ, cs, tR, lq, tS, tT, tU, tV, tW, tX, F, a3, lr, ls, tY, fs int32
	var lt, lu, tZ, lv, t0, ft, t1, fu, fv, fw, lw, lx, ly, lz, lA, fx int32
	var lB, t2, t3, t4, an, lC, t5, t6, fy, fz, t7, lD, fA, lE, ct, cu int32
	var t8, lF, t9, ua, lG, fB, lH, fC, bw, ub, uc, cv, ud, lI, ue, uf int32
	var fD, ug, cw, uh, ui, uj, lJ, uk, ul, um, un, uo, up, cx, uq, fE int32
	var ur, lK, us, a4, ut, fF, uu, lL, uv, ab, uw, ux, lM, uy, G, ac int32
	var uz, ay, fG, uA, lN, lO, fH, lP, cy, cz, uB, lQ, uC, uD, lR, fI int32
	var lS, fJ, cA, uE, fK, uF, lT, lU, lV, uG, fL, lW, uH, cB, uI, uJ int32
	var uK, uL, H, a5, lX, lY, uM, fM, lZ, l2, uN, l3, uO, fN, uP, fO int32
	var fP, fQ, l4, l5, l6, l7, l8, fR, l9, uQ, uR, uS, ao, ma, uT, uU int32
	var fS, fT, uV, mb, fU, mc, cC, cD, uW, md, uX, uY, me, fV, mf, fW int32
	var bx, uZ, u0, cE, u1, mg, u2, u3, fX, u4, cF, u5, u6, u7, mh, u8 int32
	var u9, va, vb, vc, vd, cG, ve, fY, vf, mi, vg, a6, vh, fZ, vi, mj int32
	var vj, aK, vk, mk, vl, S, ap, vm, I, a7, f0, ml, vn, f1, mm, mn int32
	var vo, mo, vp, f2, vq, f3, f4, f5, mp, mq, mr, ms, mt, f6, mu, vr int32
	var f7, vs, mv, mw, f8, mx, cH, cI, vt, my, vu, vv, mz, f9, mA, ga int32
	var by, vw, vx, cJ, vy, gb, gc, mB, mC, mD, mE, mF, mG, vz, vA, a8 int32
	var vB, mH, vC, vD, gd, vE, cK, vF, vG, vH, vI, cL, vJ, mI, vK, vL int32
	var vM, vN, vO, vP, aL, k, i, l, vQ, vR, mJ, vS, n, J, vT, T int32
	var a9, mK, mL, vU, ge, mM, mN, vV, mO, vW, gf, vX, gg, gh, gi, mP int32
	var mQ, mR, mS, mT, gj, gk, vY, mU, mV, gl, mW, cM, cN, vZ, mX, v0 int32
	var v1, mY, gm, mZ, gn, cO, v2, gp, v3, v4, m0, v5, v6, ba, v7, v8 int32
	var m1, v9, m2, wa, bz, wb, wc, wd, we, ad, m3, wf, wg, gq, ae, u int32
	var m4, gr, cP, wh, wi, wj, m5, m6, K, m7, wk, gs, aM, m8, wl, gt int32
	var m9, na, wm, nb, wn, gu, wo, gv, gw, gx, nc, nd, ne, nf, ng, gy int32
	var wp, wq, az, gz, nh, wr, gA, ni, ws, nj, wt, wu, nk, wv, bb, ww int32
	var wx, wy, wz, wA, wB, nl, wC, aA, gB, nm, wD, gC, nn, wE, no, wF int32
	var wG, np, wH, wI, aq, wJ, gD, gE, wK, nq, gF, gG, gH, nr, ns, nt int32
	var nu, nv, gI, wL, nw, wM, bA, wN, wO, wP, L, nx, wQ, wR, gJ, gK int32
	var wS, ny, gL, nz, cQ, cR, wT, nA, wU, wV, nB, gM, nC, gN, bB, wW int32
	var wX, cS, wY, wZ, w0, w1, gO, w2, w3, nD, gP, gQ, w4, aB, nE, w5 int32
	var nF, w6, w7, gR, aC, nG, gS, v, cT, w8, w9, xa, nH, bC, nI, nJ int32
	var xb, nK, xc, xd, bc, xe, xf, xg, xh, xi, xj, nL, xk, aD, bd, nM int32
	var nN, xl, gT, nO, xm, nP, xn, gU, xo, gV, gW, gX, nQ, nR, nS, nT int32
	var nU, gY, xp, nV, xq, bD, xr, xs, xt, af, nW, xu, xv, gZ, g0, xw int32
	var nX, g1, nY, cU, cV, xx, nZ, xy, xz, n0, g2, n1, g3, bE, xA, xB int32
	var cW, xC, xD, xE, xF, be, bf, xG, xH, n2, xI, bF, n3, xJ, y, N int32
	var O, ar int32
	var xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ int64
	var x0, x1, x2, x3, x4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pn, pG, pQ, p0, qu, qx, qH, qR, rl, rI, rU, r3, sj, sz, sB, sQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sU, s6, tm, to, tT, tW, t5, ul, un, uK, uT, u9, vb, vL, vN, wd
	_, _, _, _, _, _, _, _ = wp, wy, wQ, w0, xc, xg, xu, xE
	cX = 0
	n4 = m.G0
	c = n4 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g4 = -4
	if uint32(g4) < uint32(cY+g4) {
		goto bH
	}
	g5 = 1
	m.StepsLeft = b - 1
	Fn3420(m, g5, 3)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	g6 = 0
	bG = g6
	bH = cX
	bI = g5
	bJ = g6
F:
	m.StepsLeft = b - 1
	Fn3421(m, bI, bH, 0, bG, bJ)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	ar = c
j:
	m.G0 = ar + 48
	m.StepsLeft = b
	return
w:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ha = oi & 256
	if ha == 0 {
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	oj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(oj) < 2 {
		goto G
	}
	m.StepsLeft = b - 1
	ok = Fn5221(m, bg)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(U))) = ok
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if om&64 != 0 {
		goto G
	}
	on = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = on + -1
G:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK
	if uint32(bK) < 7 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8483540, 0)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	ar = c
	goto j
bH:
	g7 = l0 + 48
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n6 != 10 {
		U = g7
		goto bJ
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g7)))
	U = n7 + 8
bJ:
	cZ = 9
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if n8 == 7 {
		goto bK
	}
	bG = 6
	bH = 1
	bI = cZ
	bJ = U
	goto F
a:
	m.StepsLeft = b
	return
bK:
	if cY == 1 {
		goto w
	}
	c0 = l0 + 64
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n9 != 4 {
		goto bL
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oa
bM:
	if cY != 3 {
		goto w
	}
	c1 = l0 + 80
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if od != 6 {
		goto bN
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oe
	goto w
bL:
	g8 = 2
	m.StepsLeft = b - 1
	ob = Fn3446(m, c0, c+28, g8)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	if ob != 0 {
		goto bM
	}
	bG = 0
	bH = g8
	bI = cZ
	bJ = c0
	goto F
bN:
	g9 = 3
	m.StepsLeft = b - 1
	of = Fn3453(m, c1, c+24, g9)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	if of != 0 {
		goto w
	}
	bG = 4
	bH = g9
	bI = cZ
	bJ = c1
	goto F
bI:
	if 6 < uint32(bK) {
		goto bO
	}
	if int32(1)<<(uint(bK)%32)&67 != 0 {
		goto al
	}
bO:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(op) {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8483499, 0)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	ar = c
	goto j
al:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bL == 0 {
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if c2 == 0 {
		goto H
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+16)))
	or = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hb)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(or)>>(uint(hb)%32))&1 == 0 {
		goto am
	}
	if c2 == 1 {
		goto H
	}
	c3 = bL + 17
	hc = c2 + -1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	os = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hd)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(os)>>(uint(hd)%32))&1 == 0 {
		goto am
	}
	he = hc + -1
	if he != 0 {
		c3 = c3 + 1
		hc = he
		goto bP
	}
H:
	ot = *(*int32)(unsafe.Add(a, _consts[3]))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot)+27)))
	if ou&2 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	aE = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391962, c)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hf&64 != 0 {
		ar = c
		goto j
	}
	oy = *(*int32)(unsafe.Add(a, uint32(aE)))
	hg = oy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hg
	if hg != 0 {
		ar = c
		goto j
	}
	if hf&128 == 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn7239(m, aE)
	a = m.M
	b = m.StepsLeft
	ar = c
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	ar = N
	goto j
I:
	y = l1
	N = c
	O = 0
	goto c
o:
	y = l1
	N = c
	O = -1
	goto c
bS:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gR = 0
	aC = gR
	nG = gR
	gS = w6
	v = w7
	cT = gR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gS == 0 {
		y = l1
		N = c
		O = aC
		goto c
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w8&4 == 0 {
		goto bU
	}
	nH = cT
	bC = nG
	nI = v + 16
	nJ = cT + 1
bV:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if xb == 0 {
		bF = aC
		goto x
	}
	if bC == 0 {
		goto bW
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if nK == 0 {
		bF = aC
		goto x
	}
	m.StepsLeft = b - 1
	xc = Fn1249(m, c+32, nF, bC+16, nK, 1)
	a = m.M
	b = m.StepsLeft
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bd == 0 {
		be = aC
		bf = aD
		goto K
	}
	nM = aD + 16
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM))))
	xl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nN)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(xl)>>(uint(nN)%32))&1 == 0 {
		be = aC
		bf = aD
		goto K
	}
	if bd == 1 {
		goto bX
	}
	gT = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aD+gT+17))))
	xm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nO)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(xm)>>(uint(nO)%32))&1 == 0 {
		be = aC
		bf = aD
		goto K
	}
	nP = gT + 1
	if bd+-1 != nP {
		gT = nP
		goto bY
	}
bX:
	xn = *(*int32)(unsafe.Add(a, _consts[4]))
	gU = *(*int32)(unsafe.Add(a, uint32(xn)+84))
	if aD == gU {
		goto an
	}
	xo = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	if bd != xo {
		goto bZ
	}
	gV = 0
	if bd == gV {
		gY = gV
		goto ao
	}
	gW = nM
	gX = gU + 16
	nQ = bd
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if nR != nS {
		goto b1
	}
	nT = 1
	nU = nQ + -1
	if nU != 0 {
		gW = gW + nT
		gX = gX + nT
		nQ = nU
		goto b0
	}
	gY = gV
ao:
	if gY == 0 {
		goto an
	}
bZ:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if xp != 10 {
		goto b2
	}
	nV = *(*int32)(unsafe.Add(a, uint32(v)))
	xq = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = xq + 1
	af = aD
b3:
	nW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if nW != 0 {
		gZ = nW
		goto b4
	}
	m.StepsLeft = b - 1
	xu = Fn5285(m, af)
	a = m.M
	b = m.StepsLeft
	xv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gZ = xv
b4:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(g0+(xw|gZ)<<2)))
	if nX == -1 {
		goto ap
	}
	g1 = g0 + nX
	nY = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	if nY == af {
		g3 = g1
		goto aq
	}
	cU = g1
	cV = nY
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xx = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if xx != gZ {
		goto L
	}
	if cV == 0 {
		goto L
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	xy = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if nZ != xy {
		goto L
	}
	m.StepsLeft = b - 1
	xz = Fn7207(m, cV+16, af+16, nZ)
	a = m.M
	b = m.StepsLeft
	if xz == 0 {
		g3 = cU
		goto aq
	}
L:
	n0 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if n0 == -1 {
		goto ap
	}
	g2 = g0 + n0
	n1 = *(*int32)(unsafe.Add(a, uint32(g2)+20))
	if n1 != af {
		cU = g2
		cV = n1
		goto b5
	}
	g3 = g2
aq:
	bE = g3
b6:
	if bE == 0 {
		goto b7
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+8)))
	if xA != 12 {
		cW = bE
		goto b8
	}
	xB = *(*int32)(unsafe.Add(a, uint32(bE)))
	cW = xB
b8:
	m.StepsLeft = b - 1
	Fn5095(m, cW)
	a = m.M
	b = m.StepsLeft
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	xD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cW))) = xD
b9:
	be = aC + 1
	bf = af
K:
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if xG == 0 {
		bF = be
		goto x
	}
	xH = *(*int32)(unsafe.Add(a, uint32(bf)))
	n2 = xH + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n2
	if n2 != 0 {
		bF = be
		goto x
	}
	m.StepsLeft = b - 1
	Fn5416(m, bf)
	a = m.M
	b = m.StepsLeft
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	bF = be
x:
	aC = bF
	nG = bC
	gS = gS + -1
	v = nI
	cT = nJ
	goto bT
ca:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	wf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	wg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gq = 0
	ae = gq
	u = wg
	m4 = gq
	gr = wf
	cP = gq
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gr == 0 {
		y = l1
		N = c
		O = ae
		goto c
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if wh&4 == 0 {
		goto cc
	}
	m5 = cP
	m6 = u + 16
	K = m4
	m7 = cP + 1
cd:
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if wk == 0 {
		aB = ae
		goto m
	}
	if K == 0 {
		goto ce
	}
	gs = K + 16
	aM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aM == 0 {
		goto y
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	wl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m8)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wl)>>(uint(m8)%32))&1 == 0 {
		goto y
	}
	if aM == 1 {
		goto cf
	}
	gt = K + 17
	m9 = aM + -1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	wm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(na)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(wm)>>(uint(na)%32))&1 == 0 {
		goto y
	}
	nb = m9 + -1
	if nb != 0 {
		gt = gt + 1
		m9 = nb
		goto cg
	}
cf:
	wn = *(*int32)(unsafe.Add(a, _consts[4]))
	gu = *(*int32)(unsafe.Add(a, uint32(wn)+84))
	if K == gu {
		goto y
	}
	wo = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	if aM != wo {
		goto ar
	}
	gv = 0
	if aM == gv {
		gy = gv
		goto as
	}
	gw = gs
	gx = gu + 16
	nc = aM
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if nd != ne {
		goto ci
	}
	nf = 1
	ng = nc + -1
	if ng != 0 {
		gw = gw + nf
		gx = gx + nf
		nc = ng
		goto ch
	}
	gy = gv
as:
	if gy != 0 {
		goto ar
	}
y:
	m.StepsLeft = b - 1
	wp = Fn1249(m, c+32, m3, gs, aM, 1)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if gz == 0 {
		goto M
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	wr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wr)>>(uint(nh)%32))&1 == 0 {
		goto M
	}
	if gz == 1 {
		aq = az
		goto s
	}
	gA = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(az+gA+17))))
	ws = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ni)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(ws)>>(uint(ni)%32))&1 == 0 {
		goto M
	}
	nj = gA + 1
	if gz+-1 != nj {
		gA = nj
		goto cj
	}
	aq = az
s:
	wJ = *(*int32)(unsafe.Add(a, _consts[4]))
	gD = *(*int32)(unsafe.Add(a, uint32(wJ)+84))
	if aq == gD {
		goto at
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	wK = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	if gE != wK {
		goto ck
	}
	nq = 16
	gF = 0
	if gE == gF {
		gI = gF
		goto au
	}
	gG = aq + nq
	gH = gD + nq
	nr = gE
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if ns != nt {
		goto cm
	}
	nu = 1
	nv = nr + -1
	if nv != 0 {
		gG = gG + nu
		gH = gH + nu
		nr = nv
		goto cl
	}
	gI = gF
au:
	if gI == 0 {
		goto at
	}
ck:
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if wL != 10 {
		goto cn
	}
	nw = *(*int32)(unsafe.Add(a, uint32(u)))
	wM = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = wM + 1
	L = aq
co:
	nx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if nx != 0 {
		gJ = nx
		goto cp
	}
	m.StepsLeft = b - 1
	wQ = Fn5285(m, L)
	a = m.M
	b = m.StepsLeft
	wR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gJ = wR
cp:
	gK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ny = *(*int32)(unsafe.Add(a, uint32(gK+(wS|gJ)<<2)))
	if ny == -1 {
		goto av
	}
	gL = gK + ny
	nz = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	if nz == L {
		gN = gL
		goto aw
	}
	cQ = gL
	cR = nz
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wT = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	if wT != gJ {
		goto N
	}
	if cR == 0 {
		goto N
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	wU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if nA != wU {
		goto N
	}
	m.StepsLeft = b - 1
	wV = Fn7207(m, cR+16, L+16, nA)
	a = m.M
	b = m.StepsLeft
	if wV == 0 {
		gN = cQ
		goto aw
	}
N:
	nB = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if nB == -1 {
		goto av
	}
	gM = gK + nB
	nC = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	if nC != L {
		cQ = gM
		cR = nC
		goto cq
	}
	gN = gM
aw:
	bB = gN
cr:
	if bB == 0 {
		goto cs
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+8)))
	if wW != 12 {
		cS = bB
		goto ct
	}
	wX = *(*int32)(unsafe.Add(a, uint32(bB)))
	cS = wX
ct:
	m.StepsLeft = b - 1
	Fn5095(m, cS)
	a = m.M
	b = m.StepsLeft
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cS))) = wZ
cu:
	gO = ae + 1
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if w2 == 0 {
		aB = gO
		goto m
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(L)))
	nD = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nD
	if nD != 0 {
		aB = gO
		goto m
	}
	gP = L
	gQ = gO
ax:
	m.StepsLeft = b - 1
	Fn5416(m, gP)
	a = m.M
	b = m.StepsLeft
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	aB = gQ
m:
	ae = aB
	u = m6
	m4 = K
	gr = gr + -1
	cP = m7
	goto cb
cv:
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if vR&4 != 0 {
		goto I
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	vS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = mJ
	J = 0
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == mJ+vS*24 {
		y = l1
		N = c
		O = J
		goto c
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if vT == 0 {
		ad = J
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T == 0 {
		ad = J
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if a9 == 0 {
		ad = J
		goto e
	}
	mK = T + 16
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	vU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mL)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vU)>>(uint(mL)%32))&1 == 0 {
		ad = J
		goto e
	}
	if a9 == 1 {
		goto cx
	}
	ge = T + 17
	mM = a9 + -1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	vV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mN)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(vV)>>(uint(mN)%32))&1 == 0 {
		ad = J
		goto e
	}
	mO = mM + -1
	if mO != 0 {
		ge = ge + 1
		mM = mO
		goto cy
	}
cx:
	vW = *(*int32)(unsafe.Add(a, _consts[4]))
	gf = *(*int32)(unsafe.Add(a, uint32(vW)+84))
	if T == gf {
		ad = J
		goto e
	}
	vX = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	if a9 != vX {
		goto cz
	}
	gg = 0
	if a9 == gg {
		gj = gg
		goto ay
	}
	gh = mK
	gi = gf + 16
	mP = a9
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if mQ != mR {
		goto cB
	}
	mS = 1
	mT = mP + -1
	if mT != 0 {
		gh = gh + mS
		gi = gi + mS
		mP = mT
		goto cA
	}
	gj = gg
ay:
	if gj == 0 {
		ad = J
		goto e
	}
cz:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	vY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(gk+(vY|mU)<<2)))
	if mV == -1 {
		goto az
	}
	gl = gk + mV
	mW = *(*int32)(unsafe.Add(a, uint32(gl)+20))
	if mW == T {
		gn = gl
		goto aA
	}
	cM = gl
	cN = mW
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	if vZ != mU {
		goto O
	}
	if cN == 0 {
		goto O
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	v0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if mX != v0 {
		goto O
	}
	m.StepsLeft = b - 1
	v1 = Fn7207(m, cN+16, T+16, mX)
	a = m.M
	b = m.StepsLeft
	if v1 == 0 {
		gn = cM
		goto aA
	}
O:
	mY = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if mY == -1 {
		goto az
	}
	gm = gk + mY
	mZ = *(*int32)(unsafe.Add(a, uint32(gm)+20))
	if mZ != T {
		cM = gm
		cN = mZ
		goto cC
	}
	gn = gm
aA:
	cO = gn
cD:
	if cO == 0 {
		goto cE
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	if v2 != 12 {
		ad = J
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cO)))
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+8)))
	if v3 != 0 {
		ad = J
		goto e
	}
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v4 != 10 {
		goto cF
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(n)))
	v5 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = v5 + 1
	v6 = *(*int32)(unsafe.Add(a, uint32(n)))
	m1 = v6
cG:
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(gp))) = m1
cH:
	ad = J + 1
e:
	n = n + 24
	J = ad
	goto cw
cI:
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	qY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ja
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = qY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if ja&65280 == 0 {
		goto cJ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qZ + 1
cJ:
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch q0 {
	case 0:
		goto cK
	default:
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ro&4 != 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = jD
	C = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == jD+rp*24 {
		k = l1
		i = c
		l = C
		goto b
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if rq == 0 {
		Z = C
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if R == 0 {
		Z = C
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aX == 0 {
		Z = C
		goto f
	}
	jE = R + 16
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	rr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rr)>>(uint(jF)%32))&1 == 0 {
		Z = C
		goto f
	}
	if aX == 1 {
		goto cR
	}
	ek = R + 17
	jG = aX + -1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	rs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(rs)>>(uint(jH)%32))&1 == 0 {
		Z = C
		goto f
	}
	jI = jG + -1
	if jI != 0 {
		ek = ek + 1
		jG = jI
		goto cS
	}
cR:
	rt = *(*int32)(unsafe.Add(a, _consts[4]))
	el = *(*int32)(unsafe.Add(a, uint32(rt)+84))
	if R == el {
		Z = C
		goto f
	}
	ru = *(*int32)(unsafe.Add(a, uint32(el)+12))
	if aX != ru {
		goto cT
	}
	em = 0
	if aX == em {
		ep = em
		goto aB
	}
	en = jE
	eo = el + 16
	jJ = aX
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if jK != jL {
		goto cV
	}
	jM = 1
	jN = jJ + -1
	if jN != 0 {
		en = en + jM
		eo = eo + jM
		jJ = jN
		goto cU
	}
	ep = em
aB:
	if ep == 0 {
		Z = C
		goto f
	}
cT:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(eq+(rv|jO)<<2)))
	if jP == -1 {
		goto aC
	}
	er = eq + jP
	jQ = *(*int32)(unsafe.Add(a, uint32(er)+20))
	if jQ == R {
		et = er
		goto aD
	}
	b7 = er
	b8 = jQ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if rw != jO {
		goto P
	}
	if b8 == 0 {
		goto P
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	rx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if jR != rx {
		goto P
	}
	m.StepsLeft = b - 1
	ry = Fn7207(m, b8+16, R+16, jR)
	a = m.M
	b = m.StepsLeft
	if ry == 0 {
		et = b7
		goto aD
	}
P:
	jS = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if jS == -1 {
		goto aC
	}
	es = eq + jS
	jT = *(*int32)(unsafe.Add(a, uint32(es)+20))
	if jT != R {
		b7 = es
		b8 = jT
		goto cW
	}
	et = es
aD:
	b9 = et
cX:
	if b9 == 0 {
		goto cY
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+8)))
	if rz != 12 {
		Z = C
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b9)))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+8)))
	if rA != 0 {
		Z = C
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jU&65280 == 0 {
		ca = B
		goto aE
	}
	if jU&255 != 10 {
		ev = B
		goto cZ
	}
	jV = *(*int32)(unsafe.Add(a, uint32(B)))
	jW = jV + 8
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+17)))
	if rB == 0 {
		ca = jW
		goto aE
	}
	ev = jW
cZ:
	jX = *(*int32)(unsafe.Add(a, uint32(ev)))
	rC = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = rC + 1
	ca = ev
aE:
	xT = *(*int64)(unsafe.Add(a, uint32(ca)))
	rD = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = rD
	*(*int64)(unsafe.Add(a, uint32(eu))) = xT
c0:
	Z = C + 1
f:
	B = B + 24
	C = Z
	goto cQ
am:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8442750, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	ar = c
	goto j
bQ:
	m.StepsLeft = b - 1
	d = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if ha == 0 {
		goto cI
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch oB {
	case 0:
		goto c1
	default:
		goto cv
	case 2:
		goto c2
	case 3:
		goto bS
	case 4:
		goto ca
	case 5:
		goto c3
	case 6:
		goto c4
	}
bR:
	m.StepsLeft = b - 1
	Fn5416(m, aE)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	ar = c
	goto j
c2:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p6&4 != 0 {
		y = l1
		N = c
		O = 0
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = ix
	w = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == ix+p8*24 {
		y = l1
		N = c
		O = w
		goto c
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p9 == 0 {
		X = w
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		X = w
		goto g
	}
	qa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if qa == 0 {
		X = w
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(dK+(qb|iy)<<2)))
	if iz == -1 {
		goto aF
	}
	dL = dK + iz
	iA = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if iA == s {
		dN = dL
		goto aG
	}
	bX = dL
	bY = iA
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if qc != iy {
		goto Q
	}
	if bY == 0 {
		goto Q
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	qd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if iB != qd {
		goto Q
	}
	m.StepsLeft = b - 1
	qe = Fn7207(m, bY+16, s+16, iB)
	a = m.M
	b = m.StepsLeft
	if qe == 0 {
		dN = bX
		goto aG
	}
Q:
	iC = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if iC == -1 {
		goto aF
	}
	dM = dK + iC
	iD = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if iD != s {
		bX = dM
		bY = iD
		goto c6
	}
	dN = dM
aG:
	bZ = dN
c7:
	if bZ == 0 {
		goto c8
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if qf != 12 {
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+8)))
	if qg != 0 {
		goto z
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qh != 10 {
		goto c9
	}
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	qi = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = qi + 1
	qj = *(*int32)(unsafe.Add(a, uint32(e)))
	iF = qj
da:
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dO))) = iF
db:
	X = w + 1
g:
	e = e + 24
	w = X
	goto c5
c3:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if pq&4 != 0 {
		y = l1
		N = c
		O = 0
		goto c
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = h4
	W = 0
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == h4+ps*24 {
		y = l1
		N = c
		O = W
		goto c
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pt == 0 {
		aH = W
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as == 0 {
		aH = W
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(du+(pu|h5)<<2)))
	if h6 == -1 {
		goto aH
	}
	dv = du + h6
	h7 = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if h7 == as {
		dx = dv
		goto aI
	}
	bR = dv
	bS = h7
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if pv != h5 {
		goto R
	}
	if bS == 0 {
		goto R
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if h8 != pw {
		goto R
	}
	m.StepsLeft = b - 1
	px = Fn7207(m, bS+16, as+16, h8)
	a = m.M
	b = m.StepsLeft
	if px == 0 {
		dx = bR
		goto aI
	}
R:
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if h9 == -1 {
		goto aH
	}
	dw = du + h9
	ia = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if ia != as {
		bR = dw
		bS = ia
		goto dd
	}
	dx = dw
aI:
	bT = dx
de:
	if bT == 0 {
		aH = W
		goto p
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if py != 12 {
		goto aJ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bT)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+8)))
	if pz != 0 {
		goto aJ
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pA != 10 {
		goto df
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	pB = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = pB + 1
	pC = *(*int32)(unsafe.Add(a, uint32(h)))
	ic = pC
dg:
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dy))) = ic
	aH = W + 1
p:
	h = h + 24
	W = aH
	goto dc
c1:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oW&4 != 0 {
		goto I
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = hF
	ah = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == hF+oX*24 {
		y = l1
		N = c
		O = ah
		goto c
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if oY == 0 {
		aG = ah
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if A == 0 {
		aG = ah
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aN == 0 {
		aG = ah
		goto q
	}
	dh = A + 16
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	oZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hG)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oZ)>>(uint(hG)%32))&1 == 0 {
		aG = ah
		goto q
	}
	if aN == 1 {
		goto di
	}
	di = A + 17
	hH = aN + -1
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	o0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hI)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(o0)>>(uint(hI)%32))&1 == 0 {
		aG = ah
		goto q
	}
	hJ = hH + -1
	if hJ != 0 {
		di = di + 1
		hH = hJ
		goto dj
	}
di:
	o1 = *(*int32)(unsafe.Add(a, _consts[4]))
	dj = *(*int32)(unsafe.Add(a, uint32(o1)+84))
	if A == dj {
		goto aK
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if aN != o2 {
		goto dk
	}
	dk = 0
	if aN == dk {
		dn = dk
		goto aL
	}
	dl = dh
	dm = dj + 16
	hK = aN
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hL != hM {
		goto dm
	}
	hN = 1
	hO = hK + -1
	if hO != 0 {
		dl = dl + hN
		dm = dm + hN
		hK = hO
		goto dl
	}
	dn = dk
aL:
	if dn == 0 {
		goto aK
	}
dk:
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(do+(o3|hP)<<2)))
	if hQ == -1 {
		goto aM
	}
	dp = do + hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	if hR == A {
		dr = dp
		goto aN
	}
	bP = dp
	bQ = hR
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if o4 != hP {
		goto S
	}
	if bQ == 0 {
		goto S
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if hS != o5 {
		goto S
	}
	m.StepsLeft = b - 1
	o6 = Fn7207(m, bQ+16, A+16, hS)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		dr = bP
		goto aN
	}
S:
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if hT == -1 {
		goto aM
	}
	dq = do + hT
	hU = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if hU != A {
		bP = dq
		bQ = hU
		goto dn
	}
	dr = dq
aN:
	bj = dr
do:
	if bj == 0 {
		goto dp
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if o7 != 12 {
		aO = bj
		goto dq
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	aO = o8
dq:
	o9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o9 != 7 {
		goto dr
	}
	ds = dh
	dt = 8522611
	hV = 7
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if hW != hX {
		goto dt
	}
	hY = 1
	hZ = hV + -1
	if hZ != 0 {
		ds = ds + hY
		dt = dt + hY
		hV = hZ
		goto ds
	}
	h0 = 0
du:
	if h0 == 0 {
		aG = ah
		goto q
	}
dr:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if pa != 10 {
		goto dv
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(j)))
	pb = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = pb + 1
dw:
	pe = *(*int32)(unsafe.Add(a, uint32(aO)))
	pf = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = pg
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = pf
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pe
	ph = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(aO))) = ph
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
dx:
	aG = ah + 1
q:
	j = j + 24
	ah = aG
	goto dh
c4:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oC&4 != 0 {
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = 0
	z = hh
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == hh+oD*24 {
		y = l1
		N = c
		O = P
		goto c
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if oE == 0 {
		ag = P
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V == 0 {
		ag = P
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(c4+(oF|hi)<<2)))
	if hj == -1 {
		goto aO
	}
	c5 = c4 + hj
	hk = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if hk == V {
		c7 = c5
		goto aP
	}
	bM = c5
	bN = hk
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if oG != hi {
		goto T
	}
	if bN == 0 {
		goto T
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	oH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if hl != oH {
		goto T
	}
	m.StepsLeft = b - 1
	oI = Fn7207(m, bN+16, V+16, hl)
	a = m.M
	b = m.StepsLeft
	if oI == 0 {
		c7 = bM
		goto aP
	}
T:
	hm = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if hm == -1 {
		goto aO
	}
	c6 = c4 + hm
	hn = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if hn != V {
		bM = c6
		bN = hn
		goto dz
	}
	c7 = c6
aP:
	bh = c7
dA:
	if bh == 0 {
		ag = P
		goto k
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if oJ != 12 {
		bO = bh
		goto dB
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bh)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+8)))
	if oK == 0 {
		ag = P
		goto k
	}
	bO = ho
dB:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aF == 0 {
		ag = P
		goto k
	}
	c8 = V + 16
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	oL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(oL)>>(uint(hp)%32))&1 == 0 {
		ag = P
		goto k
	}
	if aF == 1 {
		goto aQ
	}
	c9 = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(V+17+c9))))
	oM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hq)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(oM)>>(uint(hq)%32))&1 == 0 {
		ag = P
		goto k
	}
	hr = c9 + 1
	if aF+-1 != hr {
		c9 = hr
		goto dC
	}
	if aF != 7 {
		goto aQ
	}
	da = c8
	db = 8522611
	hs = 7
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if ht != hu {
		goto dE
	}
	hv = 1
	hw = hs + -1
	if hw != 0 {
		da = da + hv
		db = db + hv
		hs = hw
		goto dD
	}
	hx = 0
dF:
	if hx == 0 {
		ag = P
		goto k
	}
aQ:
	oN = *(*int32)(unsafe.Add(a, _consts[4]))
	dc = *(*int32)(unsafe.Add(a, uint32(oN)+84))
	if V == dc {
		goto aR
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if aF != oO {
		goto dG
	}
	dd = 0
	if aF == dd {
		dg = dd
		goto aS
	}
	de = c8
	df = dc + 16
	hy = aF
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if hz != hA {
		goto dI
	}
	hB = 1
	hC = hy + -1
	if hC != 0 {
		de = de + hB
		df = df + hB
		hy = hC
		goto dH
	}
	dg = dd
aS:
	if dg == 0 {
		goto aR
	}
dG:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if oP != 10 {
		goto dJ
	}
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	oQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = oQ + 1
dK:
	m.StepsLeft = b - 1
	Fn5095(m, bO)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bO))) = oU
	ag = P + 1
k:
	P = ag
	z = z + 24
	goto dy
dL:
	hE = 0
	m.StepsLeft = b - 1
	Fn5351(m, hE, 8420733, hE)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	goto o
aR:
	goto dL
aO:
	bh = 0
	goto dA
dE:
	hx = ht - hu
	goto dF
dI:
	dg = hz - hA
	goto aS
dJ:
	m.StepsLeft = b - 1
	bi = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = 111669149698
	xK = *(*int64)(unsafe.Add(a, uint32(z)))
	oS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = oS
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = xK
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	goto dK
dM:
	h3 = 0
	m.StepsLeft = b - 1
	Fn5351(m, h3, 8420733, h3)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto o
aK:
	goto dM
dm:
	dn = hL - hM
	goto aL
dp:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if pj != 10 {
		goto dN
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	pk = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = pk + 1
dO:
	m.StepsLeft = b - 1
	pn = Fn5228(m, d, A, j)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto dx
aM:
	bj = 0
	goto do
dt:
	h0 = hW - hX
	goto du
dv:
	m.StepsLeft = b - 1
	bk = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bk))) = 111669149698
	xL = *(*int64)(unsafe.Add(a, uint32(j)))
	pd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = pd
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = xL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	goto dw
dN:
	m.StepsLeft = b - 1
	bl = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bl))) = 111669149698
	xM = *(*int64)(unsafe.Add(a, uint32(j)))
	pm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = pm
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = xM
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	goto dO
dP:
	iw = 0
	m.StepsLeft = b - 1
	Fn5351(m, iw, 8420733, iw)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto o
aT:
	goto dP
aH:
	bT = 0
	goto de
aJ:
	pF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	pG = Fn1249(m, c+32, pr, as+16, pF, 1)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aQ == 0 {
		aR = W
		goto U
	}
	id = p + 16
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	pI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ie)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(pI)>>(uint(ie)%32))&1 == 0 {
		aR = W
		goto U
	}
	if aQ == 1 {
		goto dQ
	}
	dz = p + 17
	ig = aQ + -1
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	pJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ih)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(pJ)>>(uint(ih)%32))&1 == 0 {
		aR = W
		goto U
	}
	ii = ig + -1
	if ii != 0 {
		dz = dz + 1
		ig = ii
		goto dR
	}
dQ:
	pK = *(*int32)(unsafe.Add(a, _consts[4]))
	dA = *(*int32)(unsafe.Add(a, uint32(pK)+84))
	if p == dA {
		goto aT
	}
	pL = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if aQ != pL {
		goto dS
	}
	dB = 0
	if aQ == dB {
		dE = dB
		goto aU
	}
	dC = id
	dD = dA + 16
	ij = aQ
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if ik != il {
		goto dU
	}
	im = 1
	in = ij + -1
	if in != 0 {
		dC = dC + im
		dD = dD + im
		ij = in
		goto dT
	}
	dE = dB
aU:
	if dE == 0 {
		goto aT
	}
dS:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pM != 10 {
		goto dV
	}
	io = *(*int32)(unsafe.Add(a, uint32(h)))
	pN = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = pN + 1
dW:
	ip = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ip != 0 {
		dF = ip
		goto dX
	}
	m.StepsLeft = b - 1
	pQ = Fn5285(m, p)
	a = m.M
	b = m.StepsLeft
	pR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dF = pR
dX:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(dG+(pS|dF)<<2)))
	if iq == -1 {
		goto aV
	}
	dH = dG + iq
	ir = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	if ir == p {
		dJ = dH
		goto aW
	}
	bU = dH
	bV = ir
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if pT != dF {
		goto V
	}
	if bV == 0 {
		goto V
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if is != pU {
		goto V
	}
	m.StepsLeft = b - 1
	pV = Fn7207(m, bV+16, p+16, is)
	a = m.M
	b = m.StepsLeft
	if pV == 0 {
		dJ = bU
		goto aW
	}
V:
	it = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if it == -1 {
		goto aV
	}
	dI = dG + it
	iu = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if iu != p {
		bU = dI
		bV = iu
		goto dY
	}
	dJ = dI
aW:
	bn = dJ
dZ:
	if bn == 0 {
		goto d0
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if pW != 12 {
		bW = bn
		goto d1
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bn)))
	bW = pX
d1:
	m.StepsLeft = b - 1
	Fn5095(m, bW)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bW))) = pZ
d2:
	aR = W + 1
U:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if p2 == 0 {
		aH = aR
		goto p
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(p)))
	iv = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iv
	if iv != 0 {
		aH = aR
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	aH = aR
	goto p
df:
	m.StepsLeft = b - 1
	aP = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 111669149698
	xN = *(*int64)(unsafe.Add(a, uint32(h)))
	pE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = pE
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = xN
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	ic = aP
	goto dg
dU:
	dE = ik - il
	goto aU
dV:
	m.StepsLeft = b - 1
	bm = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bm))) = 111669149698
	xO = *(*int64)(unsafe.Add(a, uint32(h)))
	pP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = pP
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = xO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	goto dW
d0:
	m.StepsLeft = b - 1
	p0 = Fn5228(m, d, p, h)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto d2
aV:
	bn = 0
	goto dZ
d3:
	i9 = 0
	m.StepsLeft = b - 1
	Fn5351(m, i9, 8420733, i9)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	goto o
aX:
	goto d3
z:
	qw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	qx = Fn1249(m, c+32, p7, s+16, qw, 1)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aU == 0 {
		aV = w
		goto W
	}
	iR = q + 16
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	qz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iS)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qz)>>(uint(iS)%32))&1 == 0 {
		aV = w
		goto W
	}
	if aU == 1 {
		goto d4
	}
	dV = q + 17
	iT = aU + -1
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	qA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iU)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(qA)>>(uint(iU)%32))&1 == 0 {
		aV = w
		goto W
	}
	iV = iT + -1
	if iV != 0 {
		dV = dV + 1
		iT = iV
		goto d5
	}
d4:
	qB = *(*int32)(unsafe.Add(a, _consts[4]))
	dW = *(*int32)(unsafe.Add(a, uint32(qB)+84))
	if q == dW {
		goto aX
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if aU != qC {
		goto d6
	}
	dX = 0
	if aU == dX {
		d0 = dX
		goto aY
	}
	dY = iR
	dZ = dW + 16
	iW = aU
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if iX != iY {
		goto d8
	}
	iZ = 1
	i0 = iW + -1
	if i0 != 0 {
		dY = dY + iZ
		dZ = dZ + iZ
		iW = i0
		goto d7
	}
	d0 = dX
aY:
	if d0 == 0 {
		goto aX
	}
d6:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qD != 10 {
		goto d9
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)))
	qE = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = qE + 1
ea:
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if i2 != 0 {
		d1 = i2
		goto eb
	}
	m.StepsLeft = b - 1
	qH = Fn5285(m, q)
	a = m.M
	b = m.StepsLeft
	qI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d1 = qI
eb:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(d2+(qJ|d1)<<2)))
	if i3 == -1 {
		goto aZ
	}
	d3 = d2 + i3
	i4 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if i4 == q {
		d5 = d3
		goto a0
	}
	b0 = d3
	b1 = i4
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if qK != d1 {
		goto X
	}
	if b1 == 0 {
		goto X
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if i5 != qL {
		goto X
	}
	m.StepsLeft = b - 1
	qM = Fn7207(m, b1+16, q+16, i5)
	a = m.M
	b = m.StepsLeft
	if qM == 0 {
		d5 = b0
		goto a0
	}
X:
	i6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if i6 == -1 {
		goto aZ
	}
	d4 = d2 + i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	if i7 != q {
		b0 = d4
		b1 = i7
		goto ec
	}
	d5 = d4
a0:
	bq = d5
ed:
	if bq == 0 {
		goto ee
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if qN != 12 {
		b2 = bq
		goto ef
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bq)))
	b2 = qO
ef:
	m.StepsLeft = b - 1
	Fn5095(m, b2)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b2))) = qQ
eg:
	aV = w + 1
W:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if qT == 0 {
		X = aV
		goto g
	}
	qU = *(*int32)(unsafe.Add(a, uint32(q)))
	i8 = qU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = i8
	if i8 != 0 {
		X = aV
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	X = aV
	goto g
c8:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aT == 0 {
		X = w
		goto g
	}
	iG = s + 16
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	qm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iH)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(qm)>>(uint(iH)%32))&1 == 0 {
		X = w
		goto g
	}
	if aT == 1 {
		goto eh
	}
	dP = s + 17
	iI = aT + -1
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	qn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iJ)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(qn)>>(uint(iJ)%32))&1 == 0 {
		X = w
		goto g
	}
	iK = iI + -1
	if iK != 0 {
		dP = dP + 1
		iI = iK
		goto ei
	}
eh:
	qo = *(*int32)(unsafe.Add(a, _consts[4]))
	dQ = *(*int32)(unsafe.Add(a, uint32(qo)+84))
	if s == dQ {
		goto z
	}
	qp = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	if aT != qp {
		goto ej
	}
	dR = 0
	if aT == dR {
		dU = dR
		goto a1
	}
	dS = iG
	dT = dQ + 16
	iL = aT
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iM != iN {
		goto el
	}
	iO = 1
	iP = iL + -1
	if iP != 0 {
		dS = dS + iO
		dT = dT + iO
		iL = iP
		goto ek
	}
	dU = dR
a1:
	if dU == 0 {
		goto z
	}
ej:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if qq != 10 {
		goto em
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(e)))
	qr = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = qr + 1
en:
	m.StepsLeft = b - 1
	qu = Fn5228(m, d, s, e)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	goto db
aF:
	bZ = 0
	goto c7
c9:
	m.StepsLeft = b - 1
	aS = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aS))) = 111669149698
	xP = *(*int64)(unsafe.Add(a, uint32(e)))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ql
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = xP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	iF = aS
	goto da
el:
	dU = iM - iN
	goto a1
em:
	m.StepsLeft = b - 1
	bo = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bo))) = 111669149698
	xQ = *(*int64)(unsafe.Add(a, uint32(e)))
	qt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = qt
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = xQ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	goto en
d8:
	d0 = iX - iY
	goto aY
d9:
	m.StepsLeft = b - 1
	bp = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bp))) = 111669149698
	xR = *(*int64)(unsafe.Add(a, uint32(e)))
	qG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = qG
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = xR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	goto ea
ee:
	m.StepsLeft = b - 1
	qR = Fn5228(m, d, q, e)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	goto eg
aZ:
	bq = 0
	goto ed
b:
	m.StepsLeft = b - 1
	Fn5095(m, i+8)
	a = m.M
	b = m.StepsLeft
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	y = k
	N = i
	O = l
	goto c
t:
	k = l1
	i = c
	l = 0
	goto b
d:
	k = l1
	i = c
	l = -1
	goto b
cK:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if vk&4 != 0 {
		goto t
	}
	mk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	vl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = mk
	ap = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == mk+vl*24 {
		k = l1
		i = c
		l = ap
		goto b
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vm == 0 {
		aL = ap
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if I == 0 {
		aL = ap
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a7 == 0 {
		aL = ap
		goto n
	}
	f0 = I + 16
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	vn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ml)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(vn)>>(uint(ml)%32))&1 == 0 {
		aL = ap
		goto n
	}
	if a7 == 1 {
		goto ep
	}
	f1 = I + 17
	mm = a7 + -1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	vo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mn)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(vo)>>(uint(mn)%32))&1 == 0 {
		aL = ap
		goto n
	}
	mo = mm + -1
	if mo != 0 {
		f1 = f1 + 1
		mm = mo
		goto eq
	}
ep:
	vp = *(*int32)(unsafe.Add(a, _consts[4]))
	f2 = *(*int32)(unsafe.Add(a, uint32(vp)+84))
	if I == f2 {
		goto er
	}
	vq = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	if a7 != vq {
		goto a2
	}
	f3 = 0
	if a7 == f3 {
		f6 = f3
		goto a3
	}
	f4 = f0
	f5 = f2 + 16
	mp = a7
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if mq != mr {
		goto et
	}
	ms = 1
	mt = mp + -1
	if mt != 0 {
		f4 = f4 + ms
		f5 = f5 + ms
		mp = mt
		goto es
	}
	f6 = f3
a3:
	if f6 != 0 {
		goto a2
	}
er:
	mu = 0
	m.StepsLeft = b - 1
	Fn5351(m, mu, 8420733, mu)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	goto d
cO:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uw&4 != 0 {
		goto t
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	uy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = lM
	ac = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == lM+uy*24 {
		k = l1
		i = c
		l = ac
		goto b
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if uz == 0 {
		aK = ac
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ay == 0 {
		aK = ac
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(fG+(uA|lN)<<2)))
	if lO == -1 {
		goto a4
	}
	fH = fG + lO
	lP = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	if lP == ay {
		fJ = fH
		goto a5
	}
	cy = fH
	cz = lP
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uB = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if uB != lN {
		goto Y
	}
	if cz == 0 {
		goto Y
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if lQ != uC {
		goto Y
	}
	m.StepsLeft = b - 1
	uD = Fn7207(m, cz+16, ay+16, lQ)
	a = m.M
	b = m.StepsLeft
	if uD == 0 {
		fJ = cy
		goto a5
	}
Y:
	lR = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if lR == -1 {
		goto a4
	}
	fI = fG + lR
	lS = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	if lS != ay {
		cy = fI
		cz = lS
		goto ev
	}
	fJ = fI
a5:
	cA = fJ
ew:
	if cA == 0 {
		aK = ac
		goto r
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+8)))
	if uE != 12 {
		goto a6
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cA)))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+8)))
	if uF != 0 {
		goto a6
	}
	lT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if lT&65280 == 0 {
		cB = G
		goto a7
	}
	if lT&255 != 10 {
		fL = G
		goto ex
	}
	lU = *(*int32)(unsafe.Add(a, uint32(G)))
	lV = lU + 8
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+17)))
	if uG == 0 {
		cB = lV
		goto a7
	}
	fL = lV
ex:
	lW = *(*int32)(unsafe.Add(a, uint32(fL)))
	uH = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = uH + 1
	cB = fL
a7:
	xY = *(*int64)(unsafe.Add(a, uint32(cB)))
	uI = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = uI
	*(*int64)(unsafe.Add(a, uint32(fK))) = xY
	aK = ac + 1
r:
	G = G + 24
	ac = aK
	goto eu
cL:
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if tx&4 != 0 {
		goto t
	}
	ty = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = k5
	x = 0
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == k5+tz*24 {
		k = l1
		i = c
		l = x
		goto b
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if tA == 0 {
		ab = x
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if t == 0 {
		ab = x
		goto h
	}
	tB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if tB == 0 {
		ab = x
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(fg+(tC|k6)<<2)))
	if k7 == -1 {
		goto a8
	}
	fh = fg + k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if k8 == t {
		fj = fh
		goto a9
	}
	co = fh
	cp = k8
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(co)+16))
	if tD != k6 {
		goto Z
	}
	if cp == 0 {
		goto Z
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	tE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if k9 != tE {
		goto Z
	}
	m.StepsLeft = b - 1
	tF = Fn7207(m, cp+16, t+16, k9)
	a = m.M
	b = m.StepsLeft
	if tF == 0 {
		fj = co
		goto a9
	}
Z:
	la = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if la == -1 {
		goto a8
	}
	fi = fg + la
	lb = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	if lb != t {
		co = fi
		cp = lb
		goto ez
	}
	fj = fi
a9:
	cq = fj
eA:
	if cq == 0 {
		goto eB
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if tG != 12 {
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cq)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+8)))
	if tH != 0 {
		goto A
	}
	lc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lc&65280 == 0 {
		cr = r
		goto ba
	}
	if lc&255 != 10 {
		fl = r
		goto eC
	}
	ld = *(*int32)(unsafe.Add(a, uint32(r)))
	le = ld + 8
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ld)+17)))
	if tI == 0 {
		cr = le
		goto ba
	}
	fl = le
eC:
	lf = *(*int32)(unsafe.Add(a, uint32(fl)))
	tJ = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = tJ + 1
	cr = fl
ba:
	xW = *(*int64)(unsafe.Add(a, uint32(cr)))
	tK = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = tK
	*(*int64)(unsafe.Add(a, uint32(fk))) = xW
eD:
	ab = x + 1
h:
	r = r + 24
	x = ab
	goto ey
cM:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	sK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	sL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e0 = 0
	ax = e0
	kE = e0
	e1 = sK
	al = sL
	ci = e0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		k = l1
		i = c
		l = ax
		goto b
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if sM&4 == 0 {
		goto eF
	}
	kF = ci
	bt = kE
	kG = al + 16
	kH = ci + 1
eG:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if sP == 0 {
		bv = ax
		goto u
	}
	if bt == 0 {
		goto eH
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if kI == 0 {
		bv = ax
		goto u
	}
	m.StepsLeft = b - 1
	sQ = Fn1249(m, c+32, kD, bt+16, kI, 1)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
aa:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a0 == 0 {
		a1 = ax
		goto B
	}
	kK = E + 16
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	sZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kL)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(sZ)>>(uint(kL)%32))&1 == 0 {
		a1 = ax
		goto B
	}
	if a0 == 1 {
		goto eI
	}
	e2 = E + 17
	kM = a0 + -1
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	s0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kN)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(s0)>>(uint(kN)%32))&1 == 0 {
		a1 = ax
		goto B
	}
	kO = kM + -1
	if kO != 0 {
		e2 = e2 + 1
		kM = kO
		goto eJ
	}
eI:
	s1 = *(*int32)(unsafe.Add(a, _consts[4]))
	e3 = *(*int32)(unsafe.Add(a, uint32(s1)+84))
	if E == e3 {
		goto eK
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if a0 != s2 {
		goto bb
	}
	e4 = 0
	if a0 == e4 {
		e7 = e4
		goto bc
	}
	e5 = kK
	e6 = e3 + 16
	kP = a0
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if kQ != kR {
		goto eM
	}
	kS = 1
	kT = kP + -1
	if kT != 0 {
		e5 = e5 + kS
		e6 = e6 + kS
		kP = kT
		goto eL
	}
	e7 = e4
bc:
	if e7 != 0 {
		goto bb
	}
eK:
	kU = 0
	m.StepsLeft = b - 1
	Fn5351(m, kU, 8420733, kU)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	goto d
cN:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	rL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ew = 0
	aa = ew
	aj = rL
	j0 = ew
	ex = rK
	cc = ew
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ex == 0 {
		k = l1
		i = c
		l = aa
		goto b
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if rM&4 == 0 {
		goto eO
	}
	j1 = cc
	j2 = aj + 16
	D = j0
	j3 = cc + 1
eP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if rP == 0 {
		aw = aa
		goto l
	}
	if D == 0 {
		goto eQ
	}
	ey = D + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aJ == 0 {
		goto C
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	rQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rQ)>>(uint(j4)%32))&1 == 0 {
		goto C
	}
	if aJ == 1 {
		goto eR
	}
	ez = D + 17
	j5 = aJ + -1
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	rR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j6)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(rR)>>(uint(j6)%32))&1 == 0 {
		goto C
	}
	j7 = j5 + -1
	if j7 != 0 {
		ez = ez + 1
		j5 = j7
		goto eS
	}
eR:
	rS = *(*int32)(unsafe.Add(a, _consts[4]))
	eA = *(*int32)(unsafe.Add(a, uint32(rS)+84))
	if D == eA {
		goto C
	}
	rT = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if aJ != rT {
		goto bd
	}
	eB = 0
	if aJ == eB {
		eE = eB
		goto be
	}
	eC = ey
	eD = eA + 16
	j8 = aJ
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if j9 != ka {
		goto eU
	}
	kb = 1
	kc = j8 + -1
	if kc != 0 {
		eC = eC + kb
		eD = eD + kb
		j8 = kc
		goto eT
	}
	eE = eB
be:
	if eE != 0 {
		goto bd
	}
C:
	m.StepsLeft = b - 1
	rU = Fn1249(m, c+32, jZ, ey, aJ, 1)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if eF == 0 {
		goto ab
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	rW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kd)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(rW)>>(uint(kd)%32))&1 == 0 {
		goto ab
	}
	if eF == 1 {
		o = au
		goto v
	}
	eG = 0
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(au+eG+17))))
	rX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ke)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(rX)>>(uint(ke)%32))&1 == 0 {
		goto ab
	}
	kf = eG + 1
	if eF+-1 != kf {
		eG = kf
		goto eV
	}
	o = au
v:
	se = *(*int32)(unsafe.Add(a, _consts[4]))
	eJ = *(*int32)(unsafe.Add(a, uint32(se)+84))
	if o == eJ {
		goto eW
	}
	eK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	sf = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if eK != sf {
		goto bf
	}
	km = 16
	eL = 0
	if eK == eL {
		eO = eL
		goto bg
	}
	eM = o + km
	eN = eJ + km
	kn = eK
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if ko != kp {
		goto eY
	}
	kq = 1
	kr = kn + -1
	if kr != 0 {
		eM = eM + kq
		eN = eN + kq
		kn = kr
		goto eX
	}
	eO = eL
bg:
	if eO != 0 {
		goto bf
	}
eW:
	ks = 0
	m.StepsLeft = b - 1
	Fn5351(m, ks, 8420733, ks)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto d
cP:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q1&4 != 0 {
		goto t
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Q = 0
	at = jb
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == jb+q2*24 {
		k = l1
		i = c
		l = Q
		goto b
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if q3 == 0 {
		ai = Q
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if Y == 0 {
		ai = Q
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(d6+(q4|jc)<<2)))
	if jd == -1 {
		goto bh
	}
	d7 = d6 + jd
	je = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	if je == Y {
		d9 = d7
		goto bi
	}
	b3 = d7
	b4 = je
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if q5 != jc {
		goto ac
	}
	if b4 == 0 {
		goto ac
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if jf != q6 {
		goto ac
	}
	m.StepsLeft = b - 1
	q7 = Fn7207(m, b4+16, Y+16, jf)
	a = m.M
	b = m.StepsLeft
	if q7 == 0 {
		d9 = b3
		goto bi
	}
ac:
	jg = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if jg == -1 {
		goto bh
	}
	d8 = d6 + jg
	jh = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if jh != Y {
		b3 = d8
		b4 = jh
		goto e0
	}
	d9 = d8
bi:
	br = d9
e1:
	if br == 0 {
		ai = Q
		goto i
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(br)+8)))
	if ji != 12 {
		b5 = br
		jl = ji
		goto e2
	}
	jj = *(*int32)(unsafe.Add(a, uint32(br)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+8)))
	if jk == 0 {
		ai = Q
		goto i
	}
	b5 = jj
	jl = jk
e2:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aI == 0 {
		ai = Q
		goto i
	}
	ea = Y + 16
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	q8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(q8)>>(uint(jm)%32))&1 == 0 {
		ai = Q
		goto i
	}
	if aI == 1 {
		goto bj
	}
	eb = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(Y+17+eb))))
	q9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jn)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(q9)>>(uint(jn)%32))&1 == 0 {
		ai = Q
		goto i
	}
	jo = eb + 1
	if aI+-1 != jo {
		eb = jo
		goto e3
	}
	if aI != 7 {
		goto bj
	}
	ec = ea
	ed = 8522611
	jp = 7
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if jq != jr {
		goto e5
	}
	js = 1
	jt = jp + -1
	if jt != 0 {
		ec = ec + js
		ed = ed + js
		jp = jt
		goto e4
	}
	ju = 0
e6:
	if ju == 0 {
		ai = Q
		goto i
	}
bj:
	ra = *(*int32)(unsafe.Add(a, _consts[4]))
	ee = *(*int32)(unsafe.Add(a, uint32(ra)+84))
	if Y == ee {
		goto e7
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	if aI != rb {
		goto bk
	}
	ef = 0
	if aI == ef {
		ei = ef
		goto bl
	}
	eg = ea
	eh = ee + 16
	jv = aI
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if jw != jx {
		goto e9
	}
	jy = 1
	jz = jv + -1
	if jz != 0 {
		eg = eg + jy
		eh = eh + jy
		jv = jz
		goto e8
	}
	ei = ef
bl:
	if ei != 0 {
		goto bk
	}
e7:
	jA = 0
	m.StepsLeft = b - 1
	Fn5351(m, jA, 8420733, jA)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto d
i:
	Q = ai
	at = at + 24
	goto eZ
bh:
	br = 0
	goto e1
e5:
	ju = jq - jr
	goto e6
bk:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if rd != 10 {
		aW = at
		goto fa
	}
	re = *(*int32)(unsafe.Add(a, uint32(at)))
	aW = re + 8
fa:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+9)))
	if rf == 0 {
		jC = jl
		goto fb
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aW)))
	rg = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = rg + 1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	jC = rh
fb:
	if jC&255 != 10 {
		b6 = b5
		goto fc
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b5)))
	ri = *(*int32)(unsafe.Add(a, uint32(ej)+24))
	if ri != 0 {
		goto fd
	}
	b6 = ej + 8
fc:
	m.StepsLeft = b - 1
	Fn5096(m, b6)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	xS = *(*int64)(unsafe.Add(a, uint32(aW)))
	rk = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = rk
	*(*int64)(unsafe.Add(a, uint32(b6))) = xS
fe:
	rn = *(*int32)(unsafe.Add(a, _consts[5]))
	if rn != 0 {
		goto d
	}
	ai = Q + 1
	goto i
e9:
	ei = jw - jx
	goto bl
fd:
	m.StepsLeft = b - 1
	rl = Fn3552(m, ej, aW, 0)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto fe
cV:
	ep = jK - jL
	goto aB
cY:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if rE != 10 {
		cb = B
		goto ff
	}
	rF = *(*int32)(unsafe.Add(a, uint32(B)))
	cb = rF + 8
ff:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+9)))
	if rG == 0 {
		goto fg
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cb)))
	rH = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = rH + 1
fg:
	m.StepsLeft = b - 1
	rI = Fn5228(m, d, R, cb)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto c0
aC:
	b9 = 0
	goto cX
eO:
	rN = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	j1 = rO
	j2 = aj + 24
	D = rN
	j3 = cc
	goto eP
l:
	aa = aw
	aj = j2
	j0 = D
	ex = ex + -1
	cc = j3
	goto eN
ad:
	m.StepsLeft = b - 1
	Fn5416(m, eY)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	aw = eZ
	goto l
fh:
	sc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = sc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	sd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = sd
	goto v
eQ:
	m.StepsLeft = b - 1
	aY = Fn5115(m, j1)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	r3 = Fn1249(m, c+32, jZ, aY+16, r2, 1)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if r5&64 != 0 {
		goto bm
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	kh = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kh
	if kh != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn5416(m, aY)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
bm:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eH == 0 {
		goto ae
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	r8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ki)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(r8)>>(uint(ki)%32))&1 == 0 {
		goto ae
	}
	if eH == 1 {
		o = av
		goto v
	}
	eI = 0
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(av+eI+17))))
	r9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kj)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(r9)>>(uint(kj)%32))&1 == 0 {
		goto ae
	}
	kk = eI + 1
	if eH+-1 != kk {
		eI = kk
		goto fi
	}
	o = av
	goto v
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if r0&64 == 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 6
	o = D
	goto v
eU:
	eE = j9 - ka
	goto be
ab:
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if rY == 0 {
		aw = aa
		goto l
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(au)))
	kg = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kg
	if kg == 0 {
		eY = au
		eZ = aa
		goto ad
	}
	aw = aa
	goto l
ae:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if sa == 0 {
		aw = aa
		goto l
	}
	sb = *(*int32)(unsafe.Add(a, uint32(av)))
	kl = sb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kl
	if kl == 0 {
		eY = av
		eZ = aa
		goto ad
	}
	aw = aa
	goto l
bf:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if sh != 10 {
		ak = aj
		goto fj
	}
	si = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = si + 8
fj:
	kt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kt != 0 {
		eP = kt
		goto fk
	}
	m.StepsLeft = b - 1
	sj = Fn5285(m, o)
	a = m.M
	b = m.StepsLeft
	sk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eP = sk
fk:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(eQ+(sl|eP)<<2)))
	if ku == -1 {
		goto bn
	}
	eR = eQ + ku
	kv = *(*int32)(unsafe.Add(a, uint32(eR)+20))
	if kv == o {
		eT = eR
		goto bo
	}
	cd = eR
	ce = kv
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if sm != eP {
		goto af
	}
	if ce == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	sn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kw != sn {
		goto af
	}
	m.StepsLeft = b - 1
	so = Fn7207(m, ce+16, o+16, kw)
	a = m.M
	b = m.StepsLeft
	if so == 0 {
		eT = cd
		goto bo
	}
af:
	kx = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if kx == -1 {
		goto bn
	}
	eS = eQ + kx
	ky = *(*int32)(unsafe.Add(a, uint32(eS)+20))
	if ky != o {
		cd = eS
		ce = ky
		goto fl
	}
	eT = eS
bo:
	bs = eT
fm:
	if bs == 0 {
		goto fn
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if sp != 12 {
		cf = bs
		goto fo
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bs)))
	cf = sq
fo:
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if sr == 0 {
		goto fp
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	ss = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = ss + 1
fp:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+8)))
	if st != 10 {
		cg = cf
		goto fq
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cf)))
	su = *(*int32)(unsafe.Add(a, uint32(eU)+24))
	if su != 0 {
		goto fr
	}
	cg = eU + 8
fq:
	m.StepsLeft = b - 1
	Fn5096(m, cg)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	xU = *(*int64)(unsafe.Add(a, uint32(ak)))
	sw = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = sw
	*(*int64)(unsafe.Add(a, uint32(cg))) = xU
fs:
	sD = *(*int32)(unsafe.Add(a, _consts[5]))
	if sD == 0 {
		goto bp
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if sE&64 != 0 {
		k = l1
		i = c
		l = -1
		goto b
	}
	eV = -1
	sF = *(*int32)(unsafe.Add(a, uint32(ch)))
	kB = sF + eV
	*(*int32)(unsafe.Add(a, uint32(ch))) = kB
	if kB != 0 {
		k = l1
		i = c
		l = eV
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, ch)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	k = l1
	i = c
	l = eV
	goto b
eY:
	eO = ko - kp
	goto bg
bp:
	eW = aa + 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if sH == 0 {
		aw = eW
		goto l
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sI = *(*int32)(unsafe.Add(a, uint32(eX)))
	kC = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = kC
	if kC != 0 {
		aw = eW
		goto l
	}
	eY = eX
	eZ = eW
	goto ad
fr:
	m.StepsLeft = b - 1
	sB = Fn3552(m, eU, ak, 0)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	goto fs
fn:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if sx == 0 {
		goto ft
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ak)))
	sy = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = sy + 1
ft:
	m.StepsLeft = b - 1
	sz = Fn5228(m, d, o, ak)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	goto bp
bn:
	bs = 0
	goto fm
eF:
	sN = *(*int32)(unsafe.Add(a, uint32(al)+20))
	sO = *(*int32)(unsafe.Add(a, uint32(al)+16))
	kF = sO
	bt = sN
	kG = al + 24
	kH = ci
	goto eG
u:
	ax = bv
	kE = bt
	e1 = e1 + -1
	al = kG
	ci = kH
	goto eE
eH:
	m.StepsLeft = b - 1
	aZ = Fn5115(m, kF)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = b - 1
	sU = Fn1249(m, c+32, kD, aZ+16, sT, 1)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if sW&64 != 0 {
		goto aa
	}
	sX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	kJ = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kJ
	if kJ != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn5416(m, aZ)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	goto aa
B:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if tu == 0 {
		bv = a1
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tv = *(*int32)(unsafe.Add(a, uint32(ff)))
	k4 = tv + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = k4
	if k4 != 0 {
		bv = a1
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, ff)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	bv = a1
	goto u
bb:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if s4 != 10 {
		am = al
		goto fu
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = s5 + 8
fu:
	kV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if kV != 0 {
		e8 = kV
		goto fv
	}
	m.StepsLeft = b - 1
	s6 = Fn5285(m, E)
	a = m.M
	b = m.StepsLeft
	s7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e8 = s7
fv:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(e9+(s8|e8)<<2)))
	if kW == -1 {
		goto bq
	}
	fa = e9 + kW
	kX = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	if kX == E {
		fc = fa
		goto br
	}
	cj = fa
	ck = kX
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if s9 != e8 {
		goto ag
	}
	if ck == 0 {
		goto ag
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if kY != ta {
		goto ag
	}
	m.StepsLeft = b - 1
	tb = Fn7207(m, ck+16, E+16, kY)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		fc = cj
		goto br
	}
ag:
	kZ = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if kZ == -1 {
		goto bq
	}
	fb = e9 + kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if k0 != E {
		cj = fb
		ck = k0
		goto fw
	}
	fc = fb
br:
	bu = fc
fx:
	if bu == 0 {
		goto fy
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if tc != 12 {
		cl = bu
		goto fz
	}
	td = *(*int32)(unsafe.Add(a, uint32(bu)))
	cl = td
fz:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if te == 0 {
		goto fA
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(am)))
	tf = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = tf + 1
fA:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if tg != 10 {
		cm = cl
		goto fB
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cl)))
	th = *(*int32)(unsafe.Add(a, uint32(fd)+24))
	if th != 0 {
		goto fC
	}
	cm = fd + 8
fB:
	m.StepsLeft = b - 1
	Fn5096(m, cm)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(a, uint32(am)))
	tj = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = tj
	*(*int64)(unsafe.Add(a, uint32(cm))) = xV
fD:
	tq = *(*int32)(unsafe.Add(a, _consts[5]))
	if tq == 0 {
		goto bs
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if tr&64 != 0 {
		k = l1
		i = c
		l = -1
		goto b
	}
	fe = -1
	ts = *(*int32)(unsafe.Add(a, uint32(cn)))
	k3 = ts + fe
	*(*int32)(unsafe.Add(a, uint32(cn))) = k3
	if k3 != 0 {
		k = l1
		i = c
		l = fe
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, cn)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	k = l1
	i = c
	l = fe
	goto b
eM:
	e7 = kQ - kR
	goto bc
bs:
	a1 = ax + 1
	goto B
fC:
	m.StepsLeft = b - 1
	to = Fn3552(m, fd, am, 0)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto fD
fy:
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if tk == 0 {
		goto fE
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(am)))
	tl = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = tl + 1
fE:
	m.StepsLeft = b - 1
	tm = Fn5228(m, d, E, am)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	goto bs
bq:
	bu = 0
	goto fx
A:
	tV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	tW = Fn1249(m, c+32, ty, t+16, tV, 1)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a3 == 0 {
		a4 = x
		goto D
	}
	lr = F + 16
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	tY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ls)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tY)>>(uint(ls)%32))&1 == 0 {
		a4 = x
		goto D
	}
	if a3 == 1 {
		goto fF
	}
	fs = F + 17
	lt = a3 + -1
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	tZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lu)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(tZ)>>(uint(lu)%32))&1 == 0 {
		a4 = x
		goto D
	}
	lv = lt + -1
	if lv != 0 {
		fs = fs + 1
		lt = lv
		goto fG
	}
fF:
	t0 = *(*int32)(unsafe.Add(a, _consts[4]))
	ft = *(*int32)(unsafe.Add(a, uint32(t0)+84))
	if F == ft {
		goto fH
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if a3 != t1 {
		goto bt
	}
	fu = 0
	if a3 == fu {
		fx = fu
		goto bu
	}
	fv = lr
	fw = ft + 16
	lw = a3
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if lx != ly {
		goto fJ
	}
	lz = 1
	lA = lw + -1
	if lA != 0 {
		fv = fv + lz
		fw = fw + lz
		lw = lA
		goto fI
	}
	fx = fu
bu:
	if fx != 0 {
		goto bt
	}
fH:
	lB = 0
	m.StepsLeft = b - 1
	Fn5351(m, lB, 8420733, lB)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	goto d
eB:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a2 == 0 {
		ab = x
		goto h
	}
	lg = t + 16
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	tL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lh)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(tL)>>(uint(lh)%32))&1 == 0 {
		ab = x
		goto h
	}
	if a2 == 1 {
		goto fK
	}
	fm = t + 17
	li = a2 + -1
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	tM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lj)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(tM)>>(uint(lj)%32))&1 == 0 {
		ab = x
		goto h
	}
	lk = li + -1
	if lk != 0 {
		fm = fm + 1
		li = lk
		goto fL
	}
fK:
	tN = *(*int32)(unsafe.Add(a, _consts[4]))
	fn = *(*int32)(unsafe.Add(a, uint32(tN)+84))
	if t == fn {
		goto A
	}
	tO = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if a2 != tO {
		goto fM
	}
	fo = 0
	if a2 == fo {
		fr = fo
		goto bv
	}
	fp = lg
	fq = fn + 16
	ll = a2
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if lm != ln {
		goto fO
	}
	lo = 1
	lp = ll + -1
	if lp != 0 {
		fp = fp + lo
		fq = fq + lo
		ll = lp
		goto fN
	}
	fr = fo
bv:
	if fr == 0 {
		goto A
	}
fM:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if tP != 10 {
		cs = r
		goto fP
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = tQ + 8
fP:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+9)))
	if tR == 0 {
		goto fQ
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cs)))
	tS = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = tS + 1
fQ:
	m.StepsLeft = b - 1
	tT = Fn5228(m, d, t, cs)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto eD
a8:
	cq = 0
	goto eA
fO:
	fr = lm - ln
	goto bv
D:
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ut == 0 {
		ab = a4
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	uu = *(*int32)(unsafe.Add(a, uint32(fF)))
	lL = uu + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = lL
	if lL != 0 {
		ab = a4
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, fF)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	ab = a4
	goto h
bt:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if t3 != 10 {
		an = r
		goto fR
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(r)))
	an = t4 + 8
fR:
	lC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if lC != 0 {
		fy = lC
		goto fS
	}
	m.StepsLeft = b - 1
	t5 = Fn5285(m, F)
	a = m.M
	b = m.StepsLeft
	t6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fy = t6
fS:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(fz+(t7|fy)<<2)))
	if lD == -1 {
		goto bw
	}
	fA = fz + lD
	lE = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if lE == F {
		fC = fA
		goto bx
	}
	ct = fA
	cu = lE
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if t8 != fy {
		goto ah
	}
	if cu == 0 {
		goto ah
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	t9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if lF != t9 {
		goto ah
	}
	m.StepsLeft = b - 1
	ua = Fn7207(m, cu+16, F+16, lF)
	a = m.M
	b = m.StepsLeft
	if ua == 0 {
		fC = ct
		goto bx
	}
ah:
	lG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if lG == -1 {
		goto bw
	}
	fB = fz + lG
	lH = *(*int32)(unsafe.Add(a, uint32(fB)+20))
	if lH != F {
		ct = fB
		cu = lH
		goto fT
	}
	fC = fB
bx:
	bw = fC
fU:
	if bw == 0 {
		goto fV
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if ub != 12 {
		cv = bw
		goto fW
	}
	uc = *(*int32)(unsafe.Add(a, uint32(bw)))
	cv = uc
fW:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if ud == 0 {
		goto fX
	}
	lI = *(*int32)(unsafe.Add(a, uint32(an)))
	ue = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = ue + 1
fX:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+8)))
	if uf != 10 {
		cw = cv
		goto fY
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cv)))
	ug = *(*int32)(unsafe.Add(a, uint32(fD)+24))
	if ug != 0 {
		goto fZ
	}
	cw = fD + 8
fY:
	m.StepsLeft = b - 1
	Fn5096(m, cw)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	xX = *(*int64)(unsafe.Add(a, uint32(an)))
	ui = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(cw))) = xX
f0:
	up = *(*int32)(unsafe.Add(a, _consts[5]))
	if up == 0 {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	if uq&64 != 0 {
		goto d
	}
	fE = -1
	ur = *(*int32)(unsafe.Add(a, uint32(cx)))
	lK = ur + fE
	*(*int32)(unsafe.Add(a, uint32(cx))) = lK
	if lK != 0 {
		k = l1
		i = c
		l = fE
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, cx)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	k = l1
	i = c
	l = fE
	goto b
fJ:
	fx = lx - ly
	goto bu
by:
	a4 = x + 1
	goto D
fZ:
	m.StepsLeft = b - 1
	un = Fn3552(m, fD, an, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	goto f0
fV:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if uj == 0 {
		goto f1
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(an)))
	uk = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = uk + 1
f1:
	m.StepsLeft = b - 1
	ul = Fn5228(m, d, F, an)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	goto by
bw:
	bw = 0
	goto fU
a4:
	cA = 0
	goto ew
a6:
	uJ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	uK = Fn1249(m, c+32, ux, ay+16, uJ, 1)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a5 == 0 {
		a6 = ac
		goto E
	}
	lX = H + 16
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	uM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lY)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(uM)>>(uint(lY)%32))&1 == 0 {
		a6 = ac
		goto E
	}
	if a5 == 1 {
		goto f2
	}
	fM = H + 17
	lZ = a5 + -1
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	uN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l2)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(uN)>>(uint(l2)%32))&1 == 0 {
		a6 = ac
		goto E
	}
	l3 = lZ + -1
	if l3 != 0 {
		fM = fM + 1
		lZ = l3
		goto f3
	}
f2:
	uO = *(*int32)(unsafe.Add(a, _consts[4]))
	fN = *(*int32)(unsafe.Add(a, uint32(uO)+84))
	if H == fN {
		goto f4
	}
	uP = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	if a5 != uP {
		goto bz
	}
	fO = 0
	if a5 == fO {
		fR = fO
		goto bA
	}
	fP = lX
	fQ = fN + 16
	l4 = a5
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if l5 != l6 {
		goto f6
	}
	l7 = 1
	l8 = l4 + -1
	if l8 != 0 {
		fP = fP + l7
		fQ = fQ + l7
		l4 = l8
		goto f5
	}
	fR = fO
bA:
	if fR != 0 {
		goto bz
	}
f4:
	l9 = 0
	m.StepsLeft = b - 1
	Fn5351(m, l9, 8420733, l9)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto d
E:
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if vh == 0 {
		aK = a6
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vi = *(*int32)(unsafe.Add(a, uint32(fZ)))
	mj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = mj
	if mj != 0 {
		aK = a6
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, fZ)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	aK = a6
	goto r
bz:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if uR != 10 {
		ao = G
		goto f7
	}
	uS = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = uS + 8
f7:
	ma = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ma != 0 {
		fS = ma
		goto f8
	}
	m.StepsLeft = b - 1
	uT = Fn5285(m, H)
	a = m.M
	b = m.StepsLeft
	uU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fS = uU
f8:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mb = *(*int32)(unsafe.Add(a, uint32(fT+(uV|fS)<<2)))
	if mb == -1 {
		goto bB
	}
	fU = fT + mb
	mc = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if mc == H {
		fW = fU
		goto bC
	}
	cC = fU
	cD = mc
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uW = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	if uW != fS {
		goto ai
	}
	if cD == 0 {
		goto ai
	}
	md = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if md != uX {
		goto ai
	}
	m.StepsLeft = b - 1
	uY = Fn7207(m, cD+16, H+16, md)
	a = m.M
	b = m.StepsLeft
	if uY == 0 {
		fW = cC
		goto bC
	}
ai:
	me = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if me == -1 {
		goto bB
	}
	fV = fT + me
	mf = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	if mf != H {
		cC = fV
		cD = mf
		goto f9
	}
	fW = fV
bC:
	bx = fW
ga:
	if bx == 0 {
		goto gb
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if uZ != 12 {
		cE = bx
		goto gc
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	cE = u0
gc:
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if u1 == 0 {
		goto gd
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ao)))
	u2 = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = u2 + 1
gd:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+8)))
	if u3 != 10 {
		cF = cE
		goto ge
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cE)))
	u4 = *(*int32)(unsafe.Add(a, uint32(fX)+24))
	if u4 != 0 {
		goto gf
	}
	cF = fX + 8
ge:
	m.StepsLeft = b - 1
	Fn5096(m, cF)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	xZ = *(*int64)(unsafe.Add(a, uint32(ao)))
	u6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(cF))) = xZ
gg:
	vd = *(*int32)(unsafe.Add(a, _consts[5]))
	if vd == 0 {
		goto bD
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+4)))
	if ve&64 != 0 {
		goto d
	}
	fY = -1
	vf = *(*int32)(unsafe.Add(a, uint32(cG)))
	mi = vf + fY
	*(*int32)(unsafe.Add(a, uint32(cG))) = mi
	if mi != 0 {
		k = l1
		i = c
		l = fY
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, cG)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	k = l1
	i = c
	l = fY
	goto b
f6:
	fR = l5 - l6
	goto bA
bD:
	a6 = ac + 1
	goto E
gf:
	m.StepsLeft = b - 1
	vb = Fn3552(m, fX, ao, 0)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto gg
gb:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if u7 == 0 {
		goto gh
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ao)))
	u8 = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = u8 + 1
gh:
	m.StepsLeft = b - 1
	u9 = Fn5228(m, d, H, ao)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	goto bD
bB:
	bx = 0
	goto ga
n:
	S = S + 24
	ap = aL
	goto eo
a2:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	vs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(f7+(vs|mv)<<2)))
	if mw == -1 {
		goto bE
	}
	f8 = f7 + mw
	mx = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	if mx == I {
		ga = f8
		goto bF
	}
	cH = f8
	cI = mx
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if vt != mv {
		goto aj
	}
	if cI == 0 {
		goto aj
	}
	my = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	vu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if my != vu {
		goto aj
	}
	m.StepsLeft = b - 1
	vv = Fn7207(m, cI+16, I+16, my)
	a = m.M
	b = m.StepsLeft
	if vv == 0 {
		ga = cH
		goto bF
	}
aj:
	mz = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if mz == -1 {
		goto bE
	}
	f9 = f7 + mz
	mA = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if mA != I {
		cH = f9
		cI = mA
		goto gi
	}
	ga = f9
bF:
	by = ga
gj:
	if by == 0 {
		goto gk
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	if vw != 12 {
		cJ = by
		goto gl
	}
	vx = *(*int32)(unsafe.Add(a, uint32(by)))
	cJ = vx
gl:
	vy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if vy != 7 {
		goto gm
	}
	gb = f0
	gc = 8522611
	mB = 7
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if mC != mD {
		goto gp
	}
	mE = 1
	mF = mB + -1
	if mF != 0 {
		gb = gb + mE
		gc = gc + mE
		mB = mF
		goto gn
	}
	mG = 0
gq:
	if mG == 0 {
		aL = ap
		goto n
	}
gm:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vz != 10 {
		a8 = S
		goto gr
	}
	vA = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = vA + 8
gr:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+9)))
	if vB == 0 {
		goto gs
	}
	mH = *(*int32)(unsafe.Add(a, uint32(a8)))
	vC = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = vC + 1
gs:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+8)))
	if vD != 10 {
		cK = cJ
		goto gt
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	vE = *(*int32)(unsafe.Add(a, uint32(gd)+24))
	if vE != 0 {
		goto gu
	}
	cK = gd + 8
gt:
	m.StepsLeft = b - 1
	Fn5096(m, cK)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(a8)))
	vG = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(cK))) = x0
gv:
	vP = *(*int32)(unsafe.Add(a, _consts[5]))
	if vP != 0 {
		goto d
	}
gw:
	aL = ap + 1
	goto n
et:
	f6 = mq - mr
	goto a3
gu:
	m.StepsLeft = b - 1
	vN = Fn3552(m, gd, a8, 0)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	goto gv
gk:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if vH != 10 {
		cL = S
		goto gx
	}
	vI = *(*int32)(unsafe.Add(a, uint32(S)))
	cL = vI + 8
gx:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if vJ == 0 {
		goto gy
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cL)))
	vK = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = vK + 1
gy:
	m.StepsLeft = b - 1
	vL = Fn5228(m, d, I, cL)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	goto gw
bE:
	by = 0
	goto gj
gp:
	mG = mC - mD
	goto gq
cB:
	gj = mQ - mR
	goto ay
cE:
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v9 != 10 {
		goto gz
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(n)))
	wa = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = wa + 1
gA:
	m.StepsLeft = b - 1
	wd = Fn5228(m, d, T, n)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	goto cH
az:
	cO = 0
	goto cD
cF:
	m.StepsLeft = b - 1
	ba = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ba))) = 111669149698
	x1 = *(*int64)(unsafe.Add(a, uint32(n)))
	v8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = v8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = x1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	m1 = ba
	goto cG
gz:
	m.StepsLeft = b - 1
	bz = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bz))) = 111669149698
	x2 = *(*int64)(unsafe.Add(a, uint32(n)))
	wc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = wc
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = x2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	goto gA
gB:
	nE = 0
	m.StepsLeft = b - 1
	Fn5351(m, nE, 8420733, nE)
	a = m.M
	b = m.StepsLeft
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	goto o
cc:
	wi = *(*int32)(unsafe.Add(a, uint32(u)+20))
	wj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m5 = wj
	m6 = u + 24
	K = wi
	m7 = cP
	goto cd
at:
	goto gB
gC:
	wH = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = wH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	wI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = wI
	goto s
ce:
	m.StepsLeft = b - 1
	bb = Fn5115(m, m5)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	wx = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	m.StepsLeft = b - 1
	wy = Fn1249(m, c+32, m3, bb+16, wx, 1)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if wA&64 != 0 {
		goto bG
	}
	wB = *(*int32)(unsafe.Add(a, uint32(bb)))
	nl = wB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nl
	if nl != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn5416(m, bb)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
bG:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if gB == 0 {
		goto ak
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	wD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nm)>>3)&28)+uint32(_consts[1])))
	if int32(uint32(wD)>>(uint(nm)%32))&1 == 0 {
		goto ak
	}
	if gB == 1 {
		aq = aA
		goto s
	}
	gC = 0
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(aA+gC+17))))
	wE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(nn)>>3)&28)+uint32(_consts[2])))
	if int32(uint32(wE)>>(uint(nn)%32))&1 == 0 {
		goto ak
	}
	no = gC + 1
	if gB+-1 != no {
		gC = no
		goto gD
	}
	aq = aA
	goto s
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if wv&64 == 0 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 6
	aq = K
	goto s
ci:
	gy = nd - ne
	goto as
M:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if wt == 0 {
		aB = ae
		goto m
	}
	wu = *(*int32)(unsafe.Add(a, uint32(az)))
	nk = wu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nk
	if nk == 0 {
		gP = az
		gQ = ae
		goto ax
	}
	aB = ae
	goto m
ak:
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if wF == 0 {
		aB = ae
		goto m
	}
	wG = *(*int32)(unsafe.Add(a, uint32(aA)))
	np = wG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = np
	if np == 0 {
		gP = aA
		gQ = ae
		goto ax
	}
	aB = ae
	goto m
cm:
	gI = ns - nt
	goto au
cn:
	m.StepsLeft = b - 1
	bA = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = 111669149698
	x3 = *(*int64)(unsafe.Add(a, uint32(u)))
	wO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = wO
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = x3
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 778
	wP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = wP
	goto co
cs:
	m.StepsLeft = b - 1
	w0 = Fn5228(m, d, L, u)
	a = m.M
	b = m.StepsLeft
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	goto cu
av:
	bB = 0
	goto cr
gE:
	n3 = 0
	m.StepsLeft = b - 1
	Fn5351(m, n3, 8420733, n3)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	goto o
bU:
	w9 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	xa = *(*int32)(unsafe.Add(a, uint32(v)+16))
	nH = xa
	bC = w9
	nI = v + 24
	nJ = cT
	goto bV
an:
	goto gE
bW:
	m.StepsLeft = b - 1
	bc = Fn5115(m, nH)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.StepsLeft = b - 1
	xg = Fn1249(m, c+32, nF, bc+16, xf, 1)
	a = m.M
	b = m.StepsLeft
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if xi&64 != 0 {
		goto J
	}
	xj = *(*int32)(unsafe.Add(a, uint32(bc)))
	nL = xj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nL
	if nL != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5416(m, bc)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	goto J
b1:
	gY = nR - nS
	goto ao
b2:
	m.StepsLeft = b - 1
	bD = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD))) = 111669149698
	x4 = *(*int64)(unsafe.Add(a, uint32(v)))
	xs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = xs
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = x4
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	xt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = xt
	goto b3
b7:
	m.StepsLeft = b - 1
	xE = Fn5228(m, d, af, v)
	a = m.M
	b = m.StepsLeft
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	goto b9
ap:
	bE = 0
	goto b6
}
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, je, d, f, jf, jg, el, em, ax, jh, ji, jj, jk, jl, ce, cf int32
	var ae, jm, jn, en, cg, ay, eo, ep, ch, jo, I, ci, af, eq, er, jp int32
	var jq, es, C, cj, et, ck, eu, J, ag, jr, cl, n, ev, js, jt, cm int32
	var cn, ew, co, a5, ex, ey, ju, K, az, cp, ez, jv, cq, a6, jw, jx int32
	var j, jy, jz, eA, jA, jB, eB, a7, eC, cr, eD, eE, jC, cs, D, eF int32
	var jD, jE, eG, a8, ct, eH, eI, jF, aA, jG, jH, eJ, jI, jJ, eK, cu int32
	var eL, cv, eM, jK, jL, cw, jM, jN, jO, cx, cy, eN, cz, a9, eO, eP int32
	var jP, L, aB, cA, eQ, jQ, cB, ba, jR, jS, E, jT, eR, eS, jU, eT int32
	var bb, cC, jV, eU, eV, jW, jX, jY, eW, N, cD, cE, bc, cF, jZ, cG int32
	var p, eX, cH, j0, j1, j2, bd, F, eY, j3, j4, j5, eZ, O, be, cI int32
	var e0, j6, e1, e2, j7, ah, e3, j8, j9, ka, e4, kb, e5, kc, e6, e7 int32
	var bf, kd, ke, bg, kf, bh, P, kg, kh, e8, ki, kj, aC, kk, e9, fa int32
	var kl, km, bi, bj, kn, fb, ko, fc, kp, kq, g, kr, ks, kt, ku, fd int32
	var kv, kw, fe, h, kx, ky, bk, kz, ff, kA, kB, cJ, cK, kC, fg, cL int32
	var fh, bl, bm, kD, fi, kE, kF, fj, cM, fk, cN, fl, kG, kH, fm, kI int32
	var fn, aD, fo, fp, kJ, cO, kK, kL, fq, kM, kN, kO, kP, fr, kQ, kR int32
	var bn, cP, kS, kT, fs, ft, fu, kU, kV, cQ, cR, kW, fv, cS, fw, bo int32
	var bp, kX, fx, kY, kZ, fy, cT, fz, cU, cV, bq, k0, cW, k1, k2, fA int32
	var k3, fB, aE, fC, fD, k4, k5, k6, fE, k7, cX, k8, k9, fF, la, lb int32
	var fG, lc, ld, le, lf, lg, fH, lh, li, cY, lj, lk, fI, o, ll, lm int32
	var ln, br, lo, bs, lp, fJ, bt, lq, cZ, ai, fK, fL, fM, fN, c0, fO int32
	var fP, fQ, c1, fR, fS, lr, aF, aj, aG, ls, fT, fU, lt, lu, lv, fV int32
	var lw, fW, fX, lx, ly, lz, lA, lB, lC, lD, lE, fY, lF, lG, lH, lI int32
	var c2, lJ, lK, lL, lM, fZ, lN, lO, lP, c3, f0, lQ, f1, lR, Q, f2 int32
	var lS, aH, f3, f4, aI, lT, aJ, f5, f6, aK, lU, aL, f7, f8, aM, lV int32
	var f9, G, r, s, lW, bu, c4, lX, ga, gb, gc, c5, c6, bv, ak, al int32
	var bw, gd, lY, ge, bx, gf, lZ, gg, aN, l, l4, gh, aO, l5, gi, by int32
	var i, l6, gj, c7, gk, gl, aP, gm, gn, l7, am, l8, l9, ma, mb, mc int32
	var gp, md, gq, gr, me, mf, bz, gs, mg, mh, c8, c9, mi, gt, da, gu int32
	var bA, bB, mj, gv, mk, ml, gw, db, gx, dc, dd, mm, R, mn, mo, mp int32
	var mq, gy, mr, de, ms, mt, gz, mu, mv, mw, gA, mx, my, mz, gB, mA int32
	var mB, mC, mD, mE, df, mF, gC, gD, mG, y, mH, gE, gF, t, bC, gG int32
	var gH, bD, aQ, aR, gI, dg, gJ, gK, gL, dh, mI, mJ, mK, mL, gM, mM int32
	var bE, gN, mN, mO, mP, mQ, mR, S, di, dj, mS, bF, gO, bG, mT, dk int32
	var dl, gP, bH, an, mU, gQ, gR, mV, gS, T, mW, bI, ao, mX, mY, mZ int32
	var m0, gT, m1, gU, m2, m3, m4, gV, m5, gW, m6, m7, m8, gX, m9, gY int32
	var dm, na, gZ, nb, aS, nc, nd, ne, aT, nf, ng, nh, g0, g1, g2, ni int32
	var dn, g3, nj, g4, nk, g5, nl, nm, g6, nn, no, g7, aU, np, g8, g9 int32
	var nq, nr, ns, nt, bJ, nu, ha, do, nv, hb, nw, hc, hd, nx, he, k int32
	var u, ny, nz, aV, nA, nB, nC, nD, hf, ap, nE, dp, aW, nF, nG, bK int32
	var hg, bL, nH, hh, nI, hi, nJ, nK, nL, nM, nN, nO, dq, nP, nQ, x int32
	var nR, nS, hj, bM, nT, nU, nV, hk, dr, H, nW, nX, nY, nZ, hl, bN int32
	var n0, ds, n1, n2, hm, n3, dt, n4, n5, hn, n6, du, n7, n8, n9, dv int32
	var oa, ob, ho, oc, od, dw, oe, of, hp, og, oh, oi, hq, oj, hr, aX int32
	var ok, ol, dx, hs, dy, om, bO, ht, on, oo, op, oq, or, U, dz, dA int32
	var os, bP, hu, bQ, ot, dB, dC, hv, bR, aq, ou, hw, hx, ov, hy, V int32
	var ow, bS, ar, ox, oy, oz, oA, hz, oB, hA, oC, oD, oE, hB, oF, hC int32
	var oG, oH, oI, hD, oJ, oK, oL, bT, hE, dD, hF, as, oM, dE, oN, oO int32
	var oP, oQ, bU, bV, dF, dG, hG, hH, hI, hJ, W, dH, oR, hK, oS, hL int32
	var dI, oT, hM, oU, aY, oV, oW, oX, aZ, oY, oZ, o0, hN, hO, hP, o1 int32
	var o2, o3, hQ, hR, o4, o5, bW, hS, hT, o6, hU, o7, X, hV, o8, o9 int32
	var dJ, dK, pa, hW, dL, hX, bX, bY, pb, hY, pc, pd, hZ, dM, h0, dN int32
	var h1, pe, dO, dP, pf, pg, Y, ph, h2, pi, pj, z, dQ, h3, dR, pk int32
	var bZ, h4, pl, pm, pn, po, pp, Z, h5, pq, pr, dS, dT, ps, h6, dU int32
	var h7, b0, b1, pt, h8, pu, pv, h9, dV, ia, dW, aa, pw, px, ib, py int32
	var pz, pA, ic, pB, dX, id, pC, pD, pE, pF, pG, pH, pI, ie, pJ, ig int32
	var pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, ih, pU, ii, pV, pW, pX int32
	var pY, pZ, p0, a0, p1, p2, ij, p3, p4, ik, p5, p6, p7, b2, b3, p8 int32
	var dY, p9, il, qa, im, dZ, qb, in, io, v, qc, at, d0, ip, qd, qe int32
	var iq, ir, qf, a1, qg, qh, qi, is, it, qj, b4, qk, ql, iu, iv, qm int32
	var qn, b5, d1, qo, iw, qp, ix, d2, a2, qq, qr, qs, qt, qu, iy, qv int32
	var qw, b6, qx, d3, iz, qy, d4, iA, q, A, qz, iB, qA, iC, qB, qC int32
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, iD, qP, qQ, qR int32
	var qS, qT, iE, qU, qV, qW, iF, qX, qY, qZ, iG, iH, iI, q0, q1, q2 int32
	var iJ, iK, q3, w, q4, q5, b7, d5, d6, d7, d8, iL, d9, ea, iM, iN int32
	var iO, iP, iQ, iR, eb, au, ec, a3, iS, iT, iU, iV, b8, b9, iW, iX int32
	var q6, iY, iZ, q7, q8, ca, q9, ra, ed, rb, i0, rc, rd, re, rf, i1 int32
	var i2, ee, av, ef, a4, i3, i4, i5, i6, cb, cc, i7, i8, rg, eg, ab int32
	var B, i9, aw, ac, ad, cd, rh, ja, jb, eh, ei, ej, ek, ri, jc, c int32
	var jd int32
	var rj, rk int64
	var rl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kA, kU, la, ld, lu, lx, lz, lH, lN, mg, nA, nL, o8, pq, pE, pO
	_, _ = qv, qX
	e = 0
	je = m.G0
	d = je - 336
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(f) {
		c = e
		goto a
	}
	if l3 == 0 {
		goto a3
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jf == 82 {
		goto W
	}
	jg = *(*int32)(unsafe.Add(a, uint32(l3)))
	el = *(*int32)(unsafe.Add(a, uint32(jg)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em != 1018 {
		ce = el
		cf = em
		goto a4
	}
	m.StepsLeft = b - 1
	ax = Fn5405(m, 4080)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(l3)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj)+4)) = ax
	jk = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = ax
	jl = *(*int32)(unsafe.Add(a, uint32(ax)))
	ce = ax
	cf = jl
a4:
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ce+cf<<2+8))) = l0
a3:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ae + -78 {
	case 0:
		goto a5
	case 1:
		goto X
	case 2, 3:
		c = e
		goto a
	case 4:
		goto W
	case 5:
		goto a6
	default:
	}
	switch ae + -97 {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2, 4, 5, 6, 7:
		c = e
		goto a
	case 3:
		goto a9
	case 8:
		goto ba
	default:
	}
	switch ae + -67 {
	case 0:
		goto X
	case 1:
		c = e
		goto a
	case 2:
		goto bb
	default:
	}
	switch ae + -114 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
	if ae != 125 {
		c = e
		goto a
	}
	cH = 0
	m.StepsLeft = b - 1
	Fn6840(m, cH, 2, 8516539, cH)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	c = cH
a:
	m.G0 = d + 336
	m.StepsLeft = b
	return c
Y:
	jc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jc
	c = jc
	goto a
d:
	c = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ek
	m.StepsLeft = b - 1
	rl = Fn143(m, f+2, 0)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = rl
	goto d
y:
	ek = ej + 1
	goto x
r:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if 44 < uint32(cd) {
		goto be
	}
	if cd != 43 {
		c = e
		goto a
	}
bf:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32((rh+-58)&255) < 246 {
		c = e
		goto a
	}
	ja = ad + 2
bg:
	jb = ja
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = jb + 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if uint32(ei) < 48 {
		c = e
		goto a
	}
	if uint32(ei) < 58 {
		jb = eh
		goto bh
	}
	if ei != 59 {
		c = e
		goto a
	}
	ej = eh
	goto y
Z:
	aw = i9 + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 59 < uint32(ac) {
		goto bj
	}
	if uint32(ac) < 48 {
		c = e
		goto a
	}
	if uint32(ac) < 58 {
		aw = aw + 1
		goto bi
	}
	if ac != 59 {
		c = e
		goto a
	}
	ej = aw + 0
	goto y
z:
	ab = eg + 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 58 < uint32(B) {
		goto bl
	}
	if 46 < uint32(B) {
		goto bm
	}
	if B == 46 {
		i9 = ab
		goto Z
	}
	c = e
	goto a
aa:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+1)))
	if rb != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ed + 2
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if i0 == 73 {
		goto bn
	}
	if i0 != 78 {
		goto k
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if rc != 65 {
		goto k
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if rd != 78 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto d
ab:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1)))
	if q9 != 78 {
		c = e
		goto a
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+2)))
	if ra != 70 {
		c = e
		goto a
	}
	ed = ca + 2
	goto aa
ac:
	d5 = 0
	d6 = d5
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+d6+1))))
	if uint32(d7) < 48 {
		c = d5
		goto a
	}
	d8 = d6 + 1
	if uint32(d7) < 58 {
		d6 = d8
		goto bo
	}
	if d7 != 59 {
		c = d5
		goto a
	}
	iL = 1
	d9 = b7 + d8
	ea = d9 + iL
	iM = -4
	if O == 43 {
		goto bp
	}
	iN = -3
bq:
	if O == 45 {
		goto br
	}
	iO = iN
bs:
	iP = iO + (b7 - f) + d8
	if iP+1 < 10 {
		goto ad
	}
	if iP+-9 != 0 {
		ek = ea
		goto x
	}
	iQ = 9196273
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(d9+-10))))
	if iR != 0 {
		goto bt
	}
	iW = iQ
	iX = 0
bu:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iY = iX - q6
	if iY < 0 {
		goto ad
	}
	iZ = 0
	if base.B2i32(O == 45)&base.B2i32(iY == iZ) == iZ {
		ek = ea
		goto x
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ea
	m.StepsLeft = b - 1
	q7 = Fn1543(m, eZ)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = q7
	c = iL
	goto a
ae:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((q5+-58)&255) < 246 {
		c = e
		goto a
	}
	b7 = f + 3
	goto ac
e:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto b
	}
	c = w
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if ny&32 == 0 {
		goto bv
	}
	nz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = nz + 16
	aV = 0
	m.StepsLeft = b - 1
	nA = Fn3405(m, aV, aV, 8500281, d+112)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto b
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nC&64 != 0 {
		c = aV
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(g)))
	hf = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf == 0 {
		w = aV
		goto e
	}
	c = aV
	goto a
af:
	k = he
	u = 0
	goto f
ag:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto b
	}
	k = hc
	u = hd
	goto f
s:
	c = 0
	goto a
ah:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto b
	}
	goto s
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(do) {
		c = e
		goto a
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if nv != 125 {
		c = e
		goto a
	}
	hb = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = do + hb
	c = hb
	goto a
bx:
	dn = f + p + bc
	g3 = dn + 4
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if nj == 34 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g3
	c = N
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(cu)+20)) = eL + 1
	bE = aA
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE < 1 {
		goto bA
	}
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = gN
	m.StepsLeft = b - 1
	mN = Fn1540(m, d+320, l1, l2, gN)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto b
	}
	if mN != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+320)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto b
	}
A:
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ni = *(*int32)(unsafe.Add(a, uint32(g2)+20))
	*(*int32)(unsafe.Add(a, uint32(g2)+20)) = ni + -1
	goto s
bC:
	m.StepsLeft = b - 1
	y = Fn5419(m, 1, D, 24)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = D
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gE
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	gF = y + 16
	t = eE
	bC = gE
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == D {
		goto bE
	}
	if uint32(l2) <= uint32(t) {
		goto ah
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gG != 92 {
		gJ = t
		gK = gG
		goto aj
	}
	gH = 0
	bD = gH
	aQ = gH
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD == 2 {
		gJ = t + 2
		gK = aQ
		goto aj
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t+1+bD))))
	gI = aR + -48
	if 9 < uint32(gI&255) {
		goto bG
	}
	dg = gI | aQ<<4
ak:
	bD = bD + 1
	aQ = dg
	goto bF
bH:
	c3 = f + n + J
	f0 = c3 + 4
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if lQ == 34 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f0
	c = C
	goto a
bJ:
	bi = f + af + ay
	bj = bi + 4
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if kn == 34 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	c = I
	goto a
bL:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if km != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
B:
	kk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kk
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if e9&65280 == 0 {
		goto d
	}
	fa = 1
	kl = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = kl + fa
	c = fa
	goto a
bM:
	e2 = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = *(*int32)(unsafe.Add(a, uint32(j7)+16))
	if ah == e2 {
		bh = e2
		goto al
	}
	e3 = 0
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if j8&4 == e3 {
		goto bN
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if uint32(j9) <= uint32(j) {
		goto am
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e4 = ka + j<<4
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+8)))
	if kb != 0 {
		bg = e4
		goto an
	}
am:
	bg = 0
an:
	if bg == 0 {
		bh = e3
		goto al
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = kf
al:
	m.StepsLeft = b - 1
	P = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 111669149697
	rj = *(*int64)(unsafe.Add(a, uint32(j)))
	kh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = e8
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = kh
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = rj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if bh == e8 {
		aC = P
		goto B
	}
	m.StepsLeft = b - 1
	Fn3630(m, P+24, bh)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = kj
	goto B
bO:
	e1 = f + 3
	if 58 <= uint32(be) {
		goto bP
	}
	eg = e1
	goto z
C:
	e0 = f + cI
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+1)))
	if 9 < uint32((j6+-48)&255) {
		c = e
		goto a
	}
	i9 = e0 + 1
	goto Z
bQ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 47 < uint32(be) {
		goto bO
	}
	if be != 46 {
		c = e
		goto a
	}
	cI = 3
	goto C
ba:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if j5 != 58 {
		c = e
		goto a
	}
	eZ = f + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 44 < uint32(O) {
		goto bR
	}
	if O != 43 {
		c = e
		goto a
	}
	goto ae
a9:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if j2 != 58 {
		c = e
		goto a
	}
	bd = f + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 47 < uint32(F) {
		goto bS
	}
	if 44 < uint32(F) {
		goto bT
	}
	if F != 43 {
		c = e
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if eY == 46 {
		cI = 3
		goto C
	}
	if 9 < uint32((eY+-48)&255) {
		c = e
		goto a
	}
	eg = f + 3
	goto z
a5:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if j1 != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	goto Y
bd:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jX != 58 {
		c = e
		goto a
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jY+-48)&255) {
		c = e
		goto a
	}
	eW = f + 2
	N = 0
	cD = N
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f+cD+3))))
	if uint32(cE) < 48 {
		c = N
		goto a
	}
	bc = cD + 1
	if uint32(cE) < 58 {
		cD = bc
		goto bU
	}
	if cE != 58 {
		c = N
		goto a
	}
	cF = f + bc
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cF+3))))
	if jZ != 34 {
		c = N
		goto a
	}
	cG = eW
	p = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if 9 < uint32((eX+-48)&255) {
		goto bW
	}
	cG = cG + 1
	p = p*10 + eX + -48
	goto bV
bc:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jN != 58 {
		c = e
		goto a
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jO+-48)&255) {
		c = e
		goto a
	}
	cx = f + 3
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if uint32(cy) < 48 {
		c = e
		goto a
	}
	eN = cx + 1
	if uint32(cy) < 58 {
		cx = eN
		goto bX
	}
	if cy != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eN
	if l3 == 0 {
		c = e
		goto a
	}
	cz = f + 2
	a9 = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if 9 < uint32((eO+-48)&255) {
		goto bZ
	}
	cz = cz + 1
	a9 = a9*10 + eO + -48
	goto bY
a8:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jL != 58 {
		c = e
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(cw) < 48 {
		c = e
		goto a
	}
	if cw == 48 {
		goto bL
	}
	if 50 <= uint32(cw) {
		c = e
		goto a
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if jM != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
a7:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jD != 58 {
		c = e
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jE+-48)&255) {
		c = e
		goto a
	}
	eG = l2 - f + -4
	a8 = f + 4
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a8+-1))))
	if uint32(ct) < 48 {
		c = e
		goto a
	}
	eH = a8 + 1
	eI = eG + -1
	if uint32(ct) < 58 {
		eG = eI
		a8 = eH
		goto b0
	}
	if ct != 58 {
		c = e
		goto a
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(a8+0))))
	if jF != 123 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn1543(m, f+2)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eH
	if l3 == 0 {
		c = e
		goto a
	}
	if 33554431 < uint32(aA) {
		c = e
		goto a
	}
	jH = base.I32_div_s(eI, int32(2))
	if jH < aA {
		c = e
		goto a
	}
	if aA == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	eJ = Fn5201(m, aA)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = eJ
	m.StepsLeft = b - 1
	Fn5206(m, eJ)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(l3)))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	if cv < 1 {
		goto ai
	}
	if eL < cv {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = cv
	eM = 0
	m.StepsLeft = b - 1
	Fn6840(m, eM, 2, 8470986, d+224)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto b
	}
	c = eM
	goto a
a6:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jA != 58 {
		c = e
		goto a
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jB+-48)&255) {
		c = e
		goto a
	}
	eB = f + 2
	a7 = f + 4
	eC = l2 - f + -4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a7+-1))))
	if uint32(cr) < 48 {
		c = e
		goto a
	}
	eD = eC + -1
	eE = a7 + 1
	if uint32(cr) < 58 {
		a7 = eE
		eC = eD
		goto b1
	}
	if cr != 58 {
		c = e
		goto a
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(a7+0))))
	if jC != 34 {
		c = e
		goto a
	}
	cs = eB
	D = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if 9 < uint32((eF+-48)&255) {
		goto b3
	}
	cs = cs + 1
	D = D*10 + eF + -48
	goto b2
W:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if js != 58 {
		c = e
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jt+-48)&255) {
		c = e
		goto a
	}
	cm = f + 3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if uint32(cn) < 48 {
		c = e
		goto a
	}
	ew = cm + 1
	if uint32(cn) < 58 {
		cm = ew
		goto b4
	}
	if cn != 59 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ew
	if l3 == 0 {
		c = e
		goto a
	}
	co = f + 2
	a5 = 0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if 9 < uint32((ex+-48)&255) {
		goto b6
	}
	co = co + 1
	a5 = a5*10 + ex + -48
	goto b5
b:
	m.StepsLeft = b
	return 0
bb:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jp != 58 {
		c = e
		goto a
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((jq+-48)&255) {
		c = e
		goto a
	}
	es = f + 2
	C = 0
	cj = C
	et = 12
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+cj+3))))
	if uint32(ck) < 48 {
		c = C
		goto a
	}
	eu = et + -1
	J = cj + 1
	if uint32(ck) < 58 {
		cj = J
		et = eu
		goto b7
	}
	if ck != 58 {
		c = C
		goto a
	}
	ag = f + J
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	if jr != 34 {
		c = C
		goto a
	}
	if l3 == 0 {
		c = C
		goto a
	}
	cl = es
	n = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if 9 < uint32((ev+-48)&255) {
		goto b9
	}
	cl = cl + 1
	n = n*10 + ev + -48
	goto b8
X:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jm != 58 {
		c = e
		goto a
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((jn+-58)&255) < 246 {
		c = e
		goto a
	}
	en = f + 2
	cg = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = cg + 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f+cg+3))))
	if 245 < uint32((eo+-58)&255) {
		cg = ay
		goto ca
	}
	ep = 0
	if 11 <= uint32((eo+-48)&255) {
		c = ep
		goto a
	}
	ch = f + ay
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ch+3))))
	if jo != 34 {
		c = ep
		goto a
	}
	I = 0
	if l3 == I {
		c = I
		goto a
	}
	ci = en
	af = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if !(9 < uint32((eq+-48)&255)) {
		ci = ci + 1
		af = af*10 + eq + -48
		goto cb
	}
	er = l2 - f
	if uint32(af+-1) < uint32(er-ay+-4) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = en
	c = I
	goto a
b9:
	if uint32(n+-1) < uint32(l2-f-J+-4) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = es
	c = C
	goto a
b6:
	if a5 == 0 {
		c = e
		goto a
	}
	ey = a5 + -1
	ju = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = ju + 28
	az = ey
	cp = ey<<2 + 8
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = base.B2i32(K != 0)
	if az < 1018 {
		cq = ez
		goto ao
	}
	if K == 0 {
		cq = ez
		goto ao
	}
	jv = *(*int32)(unsafe.Add(a, uint32(K)))
	if jv == 1018 {
		goto cd
	}
	cq = 1
ao:
	a6 = 0
	if az < a6 {
		j = a6
		goto D
	}
	if cq == 0 {
		j = a6
		goto D
	}
	jw = *(*int32)(unsafe.Add(a, uint32(K)))
	if jw <= az {
		j = a6
		goto D
	}
	jx = *(*int32)(unsafe.Add(a, uint32(K+cp)))
	j = jx
D:
	if j == 0 {
		c = e
		goto a
	}
	if j == l0 {
		c = e
		goto a
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if jz != 10 {
		goto bM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if eA+8 != l0 {
		aC = eA
		goto B
	}
	c = e
	goto a
cd:
	jy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	K = jy
	az = az + -1018
	cp = cp + -4072
	goto cc
b3:
	if uint32(D) <= uint32(eD) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eB
	c = e
	goto a
bZ:
	if a9 == 0 {
		c = e
		goto a
	}
	eP = a9 + -1
	jP = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = jP + 28
	aB = eP
	cA = eP<<2 + 8
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = base.B2i32(L != 0)
	if aB < 1018 {
		cB = eQ
		goto ap
	}
	if L == 0 {
		cB = eQ
		goto ap
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if jQ == 1018 {
		goto cf
	}
	cB = 1
ap:
	ba = 0
	if aB < ba {
		E = ba
		goto E
	}
	if cB == 0 {
		E = ba
		goto E
	}
	jR = *(*int32)(unsafe.Add(a, uint32(L)))
	if jR <= aB {
		E = ba
		goto E
	}
	jS = *(*int32)(unsafe.Add(a, uint32(L+cA)))
	E = jS
E:
	if E == 0 {
		c = e
		goto a
	}
	if E == l0 {
		c = e
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if eR != 10 {
		eT = eR
		bb = E
		goto cg
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+16)))
	eT = jU
	bb = eS + 8
cg:
	if eT&255 != 8 {
		c = e
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	jV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jV
	*(*int32)(unsafe.Add(a, uint32(l0))) = cC
	if eU&65280 == 0 {
		goto d
	}
	eV = 1
	jW = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = jW + eV
	c = eV
	goto a
cf:
	jT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	L = jT
	aB = aB + -1018
	cA = cA + -4072
	goto ce
bW:
	if uint32(p) <= uint32(l2-f-bc+-4) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eW
	c = N
	goto a
bS:
	if 73 < uint32(F) {
		goto ch
	}
	if uint32(F) < 58 {
		eg = bd
		goto z
	}
	if F != 73 {
		c = e
		goto a
	}
	ca = bd
	goto ab
bT:
	switch F + -45 {
	case 0:
		goto bQ
	default:
		cI = 2
		goto C
	case 2:
		c = e
		goto a
	}
ch:
	if F != 78 {
		c = e
		goto a
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if j3 != 65 {
		c = e
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if j4 != 78 {
		c = e
		goto a
	}
	ed = f + 4
	goto aa
bR:
	if O == 45 {
		goto ae
	}
	if 10 <= uint32((O+-48)&255) {
		c = e
		goto a
	}
	b7 = eZ
	goto ac
bP:
	if be == 73 {
		ca = e1
		goto ab
	}
	c = e
	goto a
bN:
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e6 = e5 + (kc|j)<<2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if e7 == -1 {
		goto am
	}
	bf = e5 + e7
	kd = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if kd != j {
		goto cj
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ke == 0 {
		bg = bf
		goto an
	}
cj:
	e6 = bf + 12
	goto ci
bK:
	fb = bi + 5
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if ko != 58 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = fb
		c = I
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ch+4))))
	if fc == 0 {
		c = I
		goto a
	}
	if fc == 92 {
		c = I
		goto a
	}
	kp = 0
	kq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	g = m.T0[kq].(func(*base.Module, int32, int32, int32) int32)(m, ch+4, af, kp)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l3)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if kt != 0 {
		goto F
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ku&32 == 0 {
		goto F
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	kv = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(kv) <= uint32(int32(uint32(fd+-1)>>2)) {
		goto F
	}
	kw = *(*int32)(unsafe.Add(a, _consts[8]))
	fe = *(*int32)(unsafe.Add(a, uint32(kw+fd)))
	if fe != 0 {
		he = fe
		goto af
	}
F:
	m.StepsLeft = b - 1
	h = Fn5184(m, g, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	bk = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	if bk == 0 {
		goto l
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if kz == 0 {
		goto ck
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ff != 0 {
		cJ = ff
		goto cl
	}
	m.StepsLeft = b - 1
	kA = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	kB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = kB
cl:
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cK+(kC|cJ)<<2)))
	if fg == -1 {
		goto aq
	}
	cL = cK + fg
	fh = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if fh == h {
		cN = cL
		goto ar
	}
	bl = cL
	bm = fh
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if kD != cJ {
		goto G
	}
	if bm == 0 {
		goto G
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fi != kE {
		goto G
	}
	m.StepsLeft = b - 1
	kF = Fn7207(m, bm+16, h+16, fi)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		cN = bl
		goto ar
	}
G:
	fj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if fj == -1 {
		goto aq
	}
	cM = cK + fj
	fk = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if fk != h {
		bl = cM
		bm = fk
		goto cm
	}
	cN = cM
ar:
	fl = cN
cn:
	if fl != 0 {
		goto co
	}
ck:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if kG&64 != 0 {
		goto as
	}
	kH = *(*int32)(unsafe.Add(a, uint32(h)))
	fm = kH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto b
	}
as:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fn == aD {
		goto cq
	}
	fo = 1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(g+16+aD))))
	kJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fp)>>3)&28)+uint32(_consts[9])))
	if int32(uint32(kJ)>>(uint(fp)%32))&fo != 0 {
		aD = aD + fo
		goto cp
	}
cq:
	if uint32(fn) <= uint32(aD) {
		goto cr
	}
	cO = 0
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kK&64 != 0 {
		c = cO
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(g)))
	fq = kL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		c = cO
		goto a
	}
	w = cO
	goto e
l:
	ft = *(*int32)(unsafe.Add(a, _consts[10]))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fu != 0 {
		cQ = fu
		goto cs
	}
	m.StepsLeft = b - 1
	kU = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	kV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = kV
cs:
	cR = *(*int32)(unsafe.Add(a, uint32(ft)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(cR+(kW|cQ)<<2)))
	if fv == -1 {
		goto at
	}
	cS = cR + fv
	fw = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if fw == h {
		cU = cS
		goto au
	}
	bo = cS
	bp = fw
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if kX != cQ {
		goto H
	}
	if bp == 0 {
		goto H
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fx != kY {
		goto H
	}
	m.StepsLeft = b - 1
	kZ = Fn7207(m, bp+16, h+16, fx)
	a = m.M
	b = m.StepsLeft
	if kZ == 0 {
		cU = bo
		goto au
	}
H:
	fy = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if fy == -1 {
		goto at
	}
	cT = cR + fy
	fz = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if fz != h {
		bo = cT
		bp = fz
		goto ct
	}
	cU = cT
au:
	cV = cU
cu:
	if cV == 0 {
		goto av
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cV)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if k0&12 != 8 {
		goto av
	}
	cW = 0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if k1&64 != 0 {
		k = bq
		u = cW
		goto f
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(h)))
	fA = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fA
	if fA == 0 {
		hc = bq
		hd = cW
		goto ag
	}
	k = bq
	u = cW
	goto f
co:
	kN = *(*int32)(unsafe.Add(a, uint32(l3)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	if kO == 0 {
		goto l
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kP&32 == 0 {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	kQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(kQ) <= uint32(int32(uint32(fr+-1)>>2)) {
		goto l
	}
	kR = *(*int32)(unsafe.Add(a, _consts[8]))
	bn = *(*int32)(unsafe.Add(a, uint32(kR+fr)))
	if bn == 0 {
		goto l
	}
	cP = 0
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if kS&64 != 0 {
		k = bn
		u = cP
		goto f
	}
	kT = *(*int32)(unsafe.Add(a, uint32(h)))
	fs = kT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	if fs != 0 {
		k = bn
		u = cP
		goto f
	}
	hc = bn
	hd = cP
	goto ag
aq:
	fl = 0
	goto cn
cr:
	kM = *(*int32)(unsafe.Add(a, _consts[11]))
	k = kM
	u = 1
	goto f
av:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if k3&32 != 0 {
		goto aw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fB == aE {
		goto cw
	}
	fC = 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(g+16+aE))))
	k4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fD)>>3)&28)+uint32(_consts[9])))
	if int32(uint32(k4)>>(uint(fD)%32))&fC != 0 {
		aE = aE + fC
		goto cv
	}
cw:
	if uint32(fB) <= uint32(aE) {
		goto aw
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if k5&64 != 0 {
		goto ax
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(h)))
	fE = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fE
	if fE != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto b
	}
ax:
	cX = 0
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if k8&64 != 0 {
		c = cX
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(g)))
	fF = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fF
	if fF == 0 {
		w = cX
		goto e
	}
	c = cX
	goto a
at:
	cV = 0
	goto cu
aw:
	la = 756
	lb = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lb + 1
	m.StepsLeft = b - 1
	fG = Fn4822(m, g, h, 0)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto b
	}
	ld = 756
	le = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = le + -1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if lf&64 != 0 {
		goto ay
	}
	lg = *(*int32)(unsafe.Add(a, uint32(h)))
	fH = lg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fH
	if fH != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto b
	}
ay:
	li = *(*int32)(unsafe.Add(a, _consts[5]))
	if li == 0 {
		goto cx
	}
	cY = 0
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lj&64 != 0 {
		c = cY
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)))
	fI = lk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI == 0 {
		w = cY
		goto e
	}
	c = cY
	goto a
cx:
	if fG != 0 {
		he = fG
		goto af
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	if o == 0 {
		goto cy
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ll != 0 {
		goto cz
	}
cy:
	lm = *(*int32)(unsafe.Add(a, _consts[11]))
	k = lm
	u = 1
	goto f
cz:
	if o&3 == 0 {
		ai = o
		goto m
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ln != 0 {
		goto cA
	}
	aj = o - o
cB:
	m.StepsLeft = b - 1
	aG = Fn5415(m, aj&-8+24)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aj
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	fU = aG + 16
	if aj == fT {
		goto cC
	}
	base.MemoryCopy(m, fU, o, aj)
cC:
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(fU+aj))) = uint8(lt)
	lu = 756
	lv = *(*int32)(unsafe.Add(a, _consts[12]))
	fV = 262
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = fV
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = g
	lw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[12])) = lv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = aG
	if lw&64 != 0 {
		goto cD
	}
	fW = fV
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = fW
	fX = 0
	m.StepsLeft = b - 1
	lx = Fn4815(m, fX, d+280, d+264, 1, d+240, fX)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto b
	}
	lz = 756
	lA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lA + -1
	m.StepsLeft = b - 1
	Fn5095(m, d+264)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, _consts[5]))
	if lC == 0 {
		goto cF
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lD&64 != 0 {
		goto az
	}
	lE = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = lE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto b
	}
az:
	m.StepsLeft = b - 1
	Fn5095(m, d+280)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto b
	}
	goto s
n:
	aj = aF - o
	goto cB
m:
	fK = ai + -5
	fL = ai + -4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 4
	fN = fK + fM
	c0 = fL + fM
	fO = *(*int32)(unsafe.Add(a, uint32(c0)))
	fP = -2139062144
	if (16843008-fO|fO)&fP == fP {
		fK = fN
		fL = c0
		goto cG
	}
	fQ = fN
	c1 = c0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 1
	fS = fQ + fR
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if lr != 0 {
		fQ = fS
		c1 = c1 + fR
		goto cH
	}
	aF = fS
	goto n
cA:
	br = o + 1
	if br&3 == 0 {
		ai = br
		goto m
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if lo == 0 {
		aF = br
		goto n
	}
	bs = o + 2
	if bs&3 == 0 {
		ai = bs
		goto m
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if lp == 0 {
		aF = bs
		goto n
	}
	fJ = 3
	bt = o + fJ
	if bt&fJ == 0 {
		ai = bt
		goto m
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if lq == 0 {
		aF = bt
		goto n
	}
	cZ = o + 4
	if cZ&3 != 0 {
		aF = cZ
		goto n
	}
	ai = cZ
	goto m
cD:
	fW = 6
	goto cE
cF:
	lH = 756
	lI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lI + 1
	m.StepsLeft = b - 1
	c2 = Fn4823(m, g)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto b
	}
	if c2 != 0 {
		fZ = c2
		goto cI
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = lK + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8439769, d+128)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, _consts[11]))
	fZ = lM
cI:
	lN = 756
	lO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = lO + -1
	m.StepsLeft = b - 1
	Fn5095(m, d+280)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto b
	}
	k = fZ
	u = base.B2i32(c2 == 0)
	goto f
bI:
	f1 = c3 + 5
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if lR != 59 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = f1
		c = C
		goto a
	}
	Q = ag + 4
	f2 = 0
	if Q&3 == f2 {
		goto aA
	}
	if n == 0 {
		goto aA
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if lS != 58 {
		goto cJ
	}
	ak = Q
	al = n
o:
	bw = ak
	gd = al
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if lY != 58 {
		goto cL
	}
	bx = bw
cM:
	if bx != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = n
	gf = 0
	m.StepsLeft = b - 1
	Fn6840(m, gf, 2, 8560597, d+144)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto b
	}
	c = gf
	goto a
cN:
	gg = bx - f
	aN = gg - J + -4
	m.StepsLeft = b - 1
	l = Fn5415(m, aN&-8+24)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aO = l + 16
	if aN == gh {
		goto cO
	}
	base.MemoryCopy(m, aO, Q, aN)
cO:
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(gg+l+eu))) = uint8(l5)
	gi = n - bx
	by = f + gi + J + 3
	m.StepsLeft = b - 1
	i = Fn5415(m, by&-8+24)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = by
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	c7 = i + 16
	if by == gj {
		goto cP
	}
	base.MemoryCopy(m, c7, Q+aN+1, by)
cP:
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(i+gi+f+J+19))) = uint8(gk)
	gl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = gk
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gl == aP {
		goto cR
	}
	gm = 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l+16+aP))))
	l7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[9])))
	if int32(uint32(l7)>>(uint(gn)%32))&gm != 0 {
		aP = aP + gm
		goto cQ
	}
cR:
	if base.B2i32(uint32(gl) <= uint32(aP)) == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	am = Fn4823(m, l)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto b
	}
	if am != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = aO
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8496657, d+160)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto b
	}
t:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if mp&64 != 0 {
		goto aB
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l)))
	gy = mq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gy
	if gy != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto b
	}
aB:
	de = 0
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ms&64 != 0 {
		c = de
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(i)))
	gz = mt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gz
	if gz != 0 {
		c = de
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto b
	}
	c = de
	goto a
I:
	bx = 0
	goto cM
g:
	if G == 0 {
		goto I
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if lW == 58 {
		c6 = r
		bv = s
		goto aC
	}
	if uint32(s) < 4 {
		c6 = r
		bv = s
		goto aC
	}
	bu = r
	c4 = s
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bu)))
	ga = lX ^ 976894522
	gb = -2139062144
	if (16843008-ga|ga)&gb != gb {
		ak = bu
		al = c4
		goto o
	}
	gc = bu + 4
	c5 = c4 + -4
	if 3 < uint32(c5) {
		bu = gc
		c4 = c5
		goto cT
	}
	c6 = gc
	bv = c5
aC:
	if bv == 0 {
		goto I
	}
	ak = c6
	al = bv
	goto o
aA:
	G = base.B2i32(n != f2)
	r = Q
	s = n
	goto g
cJ:
	aH = n + -1
	f3 = 0
	f4 = base.B2i32(aH != f3)
	aI = ag + 5
	if aI&3 == f3 {
		G = f4
		r = aI
		s = aH
		goto g
	}
	if aH == 0 {
		G = f4
		r = aI
		s = aH
		goto g
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if lT == 58 {
		ak = aI
		al = aH
		goto o
	}
	aJ = n + -2
	f5 = 0
	f6 = base.B2i32(aJ != f5)
	aK = ag + 6
	if aK&3 == f5 {
		G = f6
		r = aK
		s = aJ
		goto g
	}
	if aJ == 0 {
		G = f6
		r = aK
		s = aJ
		goto g
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if lU == 58 {
		ak = aK
		al = aJ
		goto o
	}
	aL = n + -3
	f7 = 0
	f8 = base.B2i32(aL != f7)
	aM = ag + 7
	if aM&3 == f7 {
		G = f8
		r = aM
		s = aL
		goto g
	}
	if aL == 0 {
		G = f8
		r = aM
		s = aL
		goto g
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if lV == 58 {
		ak = aM
		al = aL
		goto o
	}
	f9 = n + -4
	G = base.B2i32(f9 != 0)
	r = ag + 8
	s = f9
	goto g
cL:
	ge = gd + -1
	if ge != 0 {
		bw = bw + 1
		gd = ge
		goto cK
	}
	goto I
cU:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if mv&64 != 0 {
		goto aD
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l)))
	gA = mw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gA
	if gA != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto b
	}
aD:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if my&64 != 0 {
		goto aE
	}
	mz = *(*int32)(unsafe.Add(a, uint32(i)))
	gB = mz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto b
	}
aE:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if mB != 11 {
		goto cV
	}
	mC = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	mD = Fn4814(m, R, mC)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto b
	}
	if mD == -1 {
		goto s
	}
cV:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	mF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mF
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	if gC&65280 == 0 {
		goto d
	}
	gD = 1
	mG = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = mG + gD
	c = gD
	goto a
cS:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if ma&16 != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aO
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8461024, d+176)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto b
	}
	goto t
cW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c3 + 6
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if mc&1 == 0 {
		goto aF
	}
	gp = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if gp == 0 {
		goto aF
	}
	md = *(*int32)(unsafe.Add(a, _consts[8]))
	gq = *(*int32)(unsafe.Add(a, uint32(md+gp)))
	if gq == 0 {
		goto cX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gr != 0 {
		bz = gr
		goto aG
	}
cX:
	m.StepsLeft = b - 1
	me = Fn3464(m, am)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto b
	}
	bz = me
aG:
	gs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gs != 0 {
		c8 = gs
		goto cY
	}
	m.StepsLeft = b - 1
	mg = Fn5285(m, i)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c8 = mh
cY:
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(c9+(mi|c8)<<2)))
	if gt == -1 {
		goto aH
	}
	da = c9 + gt
	gu = *(*int32)(unsafe.Add(a, uint32(da)+20))
	if gu == i {
		dc = da
		goto aI
	}
	bA = da
	bB = gu
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if mj != c8 {
		goto J
	}
	if bB == 0 {
		goto J
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gv != mk {
		goto J
	}
	m.StepsLeft = b - 1
	ml = Fn7207(m, bB+16, i+16, gv)
	a = m.M
	b = m.StepsLeft
	if ml == 0 {
		dc = bA
		goto aI
	}
J:
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if gw == -1 {
		goto aH
	}
	db = c9 + gw
	gx = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if gx != i {
		bA = db
		bB = gx
		goto cZ
	}
	dc = db
aI:
	dd = dc
c0:
	if dd != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aO
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8427248, d+192)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto b
	}
	goto t
aF:
	bz = am + 128
	goto aG
c1:
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if mn&64 != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aO
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8481898, d+208)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto b
	}
	goto t
aH:
	dd = 0
	goto c0
bE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = D
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(gF+D))) = uint8(dh)
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if mI == 34 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	c = dh
	goto a
aj:
	*(*uint8)(unsafe.Add(a, uint32(gF+bC))) = uint8(gK)
	gL = 1
	t = gJ + gL
	bC = bC + gL
	goto bD
bG:
	if !(5 < uint32((aR+-97)&255)) {
		dg = aQ<<4 + aR + -87
		goto ak
	}
	if 5 < uint32((aR+-65)&255) {
		goto ah
	}
	dg = aQ<<4 + aR + -55
	goto ak
c2:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if mK == 59 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = dh
	goto a
c3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	gM = 0
	m.StepsLeft = b - 1
	Fn6840(m, gM, 8192, 8503162, gM)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto b
	}
	goto d
p:
	m.StepsLeft = b - 1
	nf = Fn1540(m, aT, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto b
	}
	if nf == 0 {
		goto A
	}
	if bE == 1 {
		goto K
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l1)))
	g0 = nh + -1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if g1 == 59 {
		goto K
	}
	if g1 == 125 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g0
	goto A
u:
	nb = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	aS = Fn5243(m, eK, nb)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto b
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if nd == 1 {
		aT = aS
		goto p
	}
	m.StepsLeft = b - 1
	Fn1544(m, l3, aS)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 1
	aT = aS
	goto p
bA:
	gX = *(*int32)(unsafe.Add(a, uint32(l3)))
	m9 = *(*int32)(unsafe.Add(a, uint32(gX)+20))
	*(*int32)(unsafe.Add(a, uint32(gX)+20)) = m9 + -1
	gY = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dm) {
		c = gY
		goto a
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if na != 125 {
		c = gY
		goto a
	}
	gZ = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm + gZ
	c = gZ
	goto a
bB:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	switch mQ + -4 {
	case 0:
		goto c4
	default:
	case 2:
		goto c5
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+320)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto b
	}
	goto A
c5:
	S = *(*int32)(unsafe.Add(a, uint32(d)+320))
	di = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	if 57 < di {
		bI = S
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 47 < di {
		goto c6
	}
	if di != 45 {
		bI = S
		goto L
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if uint32((mS+-58)&255) < 246 {
		bI = S
		goto L
	}
c6:
	bF = S + 16
	gO = d + 296
	bG = 0
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dk = base.B2i32(mT == 45)
	dl = int32(*(*int8)(unsafe.Add(a, uint32(bF+dk))))
	if uint32(dj) < 2 {
		goto c7
	}
	if dl == 48 {
		T = bG
		goto i
	}
c7:
	gP = dj - dk
	if 10 < gP {
		T = bG
		goto i
	}
	if dl < 51 {
		goto c8
	}
	if gP == 10 {
		T = bG
		goto i
	}
c8:
	bH = dk + 1
	an = dl + -48
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = an
	if dj != bH {
		goto da
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if mU != 45 {
		goto db
	}
	gQ = 0
	if an+-1 < gQ {
		T = gQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0 - an
dc:
	T = 1
i:
	if T != 0 {
		goto dd
	}
	mW = *(*int32)(unsafe.Add(a, uint32(d)+320))
	bI = mW
L:
	m.StepsLeft = b - 1
	ao = Fn5230(m, eK, bI)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto b
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if mY == 1 {
		goto de
	}
	m.StepsLeft = b - 1
	Fn1544(m, l3, ao)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 1
de:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if m0 == 0 {
		aT = ao
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gU != 0 {
		aT = ao
		goto p
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn5416(m, m2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto b
	}
	aT = ao
	goto p
c4:
	mR = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = mR
	goto u
dd:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if m4 == 0 {
		goto u
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m5 = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	if gW != 0 {
		goto u
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn5416(m, m6)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto b
	}
	goto u
da:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bF+bH))))
	gS = (mV + -48) & 255
	if 9 < uint32(gS) {
		T = bG
		goto i
	}
	bH = bH + 1
	an = an*10 + gS
	goto c9
db:
	gR = 0
	if an < gR {
		T = gR
		goto i
	}
	goto dc
K:
	bE = bE + -1
	goto bz
by:
	g4 = dn + 5
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	if nk != 59 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g4
		c = N
		goto a
	}
	g5 = cF + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = dn + 6
	if l3 != 0 {
		goto df
	}
	nl = 0
	nm = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	g6 = m.T0[nm].(func(*base.Module, int32, int32, int32) int32)(m, g5, p, nl)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6
	no = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	if no&64 != 0 {
		goto dg
	}
	g7 = 262
dh:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g7
	goto d
df:
	if uint32(p) < 2 {
		goto di
	}
	m.StepsLeft = b - 1
	aU = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = p
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = g8
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	g9 = aU + 16
	if p == g8 {
		goto dj
	}
	base.MemoryCopy(m, g9, g5, p)
dj:
	nq = 0
	*(*uint8)(unsafe.Add(a, uint32(g9+p))) = uint8(nq)
	bJ = aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	nu = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if nu&64 != 0 {
		goto dk
	}
	ha = 262
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ha
	goto d
dg:
	g7 = 6
	goto dh
di:
	if p == 0 {
		nr = *(*int32)(unsafe.Add(a, _consts[15]))
		bJ = nr
		goto aJ
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(cF+4))))
	nt = *(*int32)(unsafe.Add(a, uint32(ns<<2)+uint32(_consts[16])))
	bJ = nt
	goto aJ
dk:
	ha = 6
	goto dl
bv:
	if ae != 67 {
		goto dm
	}
	m.StepsLeft = b - 1
	ap = Fn1545(m, bi+6, l1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto b
	}
	dp = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2-aW < 2 {
		x = dp
		goto h
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if nF != 58 {
		x = dp
		goto h
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if nG == 123 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW + 1
	x = dp
h:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nR&64 != 0 {
		c = x
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(g)))
	hj = nS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hj
	if hj == 0 {
		w = x
		goto e
	}
	c = x
	goto a
dm:
	if uint32(bj) < uint32(l2+-2) {
		goto do
	}
	bM = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8516518, bM)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nU&64 != 0 {
		c = bM
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(g)))
	hk = nV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hk
	if hk == 0 {
		w = bM
		goto e
	}
	c = bM
	goto a
dn:
	bK = aW + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
	hg = l2 - bK
	bL = 0
	if ap < bL {
		goto dp
	}
	if ap < hg {
		goto dq
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8403309, d+16)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto b
	}
	x = bL
	goto h
dq:
	hh = bK + ap
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if nI != 125 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = hh
		x = bL
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(k)+264))
	if hi != 0 {
		goto dr
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = nJ + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8440511, d)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nL = Fn3473(m, l0, k)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto b
	}
ds:
	dq = 1
	nP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = nP + ap + dq
	if u == 0 {
		x = dq
		goto h
	}
	m.StepsLeft = b - 1
	Fn1053(m, l0, g)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto b
	}
	x = dq
	goto h
dr:
	m.StepsLeft = b - 1
	nN = m.T0[hi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, bK, ap, l3)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	if nN != 0 {
		x = bL
		goto h
	}
	goto ds
do:
	dr = 0
	m.StepsLeft = b - 1
	H = Fn1545(m, bi+6, l1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto b
	}
	if H < 0 {
		goto dt
	}
	nX = base.I32_div_s(er-af-ay+-4, int32(2))
	if H <= nX {
		goto du
	}
dt:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nY&64 != 0 {
		c = dr
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(g)))
	hl = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hl
	if hl == 0 {
		w = dr
		goto e
	}
	c = dr
	goto a
du:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if n0 == 58 {
		goto dv
	}
	ds = 0
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n1&64 != 0 {
		c = ds
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(g)))
	hm = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hm
	if hm == 0 {
		w = ds
		goto e
	}
	c = ds
	goto a
dv:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	if n3 == 123 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 1
	dt = 0
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n4&64 != 0 {
		c = dt
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hn
	if hn == 0 {
		w = dt
		goto e
	}
	c = dt
	goto a
dw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 2
	if u != 0 {
		du = 0
		goto dx
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(k)+232))
	du = base.B2i32(n6 != 0)
dx:
	n7 = *(*int32)(unsafe.Add(a, uint32(k)+260))
	if n7 == 0 {
		goto aK
	}
	if du != 0 {
		goto aK
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = n8 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8564135, d+96)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto b
	}
	dv = 0
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oa&64 != 0 {
		c = dv
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(g)))
	ho = ob + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ho
	if ho == 0 {
		w = dv
		goto e
	}
	c = dv
	goto a
aK:
	m.StepsLeft = b - 1
	oc = Fn3473(m, l0, k)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto b
	}
	if oc != -1 {
		goto dy
	}
	dw = 0
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oe&64 != 0 {
		c = dw
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	hp = of + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hp
	if hp == 0 {
		w = dw
		goto e
	}
	c = dw
	goto a
dy:
	if u == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	Fn1053(m, l0, g)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto b
	}
dz:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oh&64 != 0 {
		goto aL
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)))
	hq = oi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hq
	if hq != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto b
	}
aL:
	if du == 0 {
		goto dA
	}
	hr = 0
	if 33554431 < uint32(H) {
		c = hr
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn5201(m, H)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = aX
	m.StepsLeft = b - 1
	Fn5206(m, aX)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l3)))
	hs = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+24))
	if dy < 1 {
		goto aM
	}
	if hs < dy {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dy
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8470986, d+32)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto b
	}
dB:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o2 != 10 {
		hQ = l0
		goto dC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hQ = o3 + 8
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	o4 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = o4 | 256
	m.StepsLeft = b - 1
	Fn5095(m, d+296)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto b
	}
	c = hr
	goto a
dA:
	bW = 0
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	o6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if hT == o6 {
		dO = hS
		dP = bW
		goto dD
	}
	hU = hT + 40
	o7 = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(o7)+268))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hV != 0 {
		dJ = hV
		goto dE
	}
	m.StepsLeft = b - 1
	o8 = Fn5285(m, X)
	a = m.M
	b = m.StepsLeft
	o9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = o9
dE:
	dK = *(*int32)(unsafe.Add(a, uint32(hU)+16))
	pa = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(dK+(pa|dJ)<<2)))
	if hW == -1 {
		goto aN
	}
	dL = dK + hW
	hX = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if hX == X {
		dN = dL
		goto aO
	}
	bX = dL
	bY = hX
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if pb != dJ {
		goto M
	}
	if bY == 0 {
		goto M
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if hY != pc {
		goto M
	}
	m.StepsLeft = b - 1
	pd = Fn7207(m, bY+16, X+16, hY)
	a = m.M
	b = m.StepsLeft
	if pd == 0 {
		dN = bX
		goto aO
	}
M:
	hZ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if hZ == -1 {
		goto aN
	}
	dM = dK + hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if h0 != X {
		bX = dM
		bY = h0
		goto dF
	}
	dN = dM
aO:
	h1 = dN
dG:
	pe = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = pe
	dP = base.B2i32(h1 != 0)
dD:
	pf = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+56))
	m.StepsLeft = b - 1
	Y = m.T0[pg].(func(*base.Module, int32) int32)(m, dO)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if 33554432-h2 <= H {
		c = bW
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	Fn5212(m, Y, h2+H, int32(uint32(pi&4)>>2))
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+24))
	if dR < 1 {
		goto aP
	}
	if h3 < dR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dR
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8470986, d+80)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto b
	}
dH:
	if dP == 0 {
		c = bW
		goto a
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q1 != 10 {
		iJ = l0
		goto dI
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iJ = q2 + 8
dI:
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	q3 = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	*(*int32)(unsafe.Add(a, uint32(iK)+4)) = q3 | 256
	c = bW
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(dx)+20)) = hs + 1
	bO = H
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO < 1 {
		goto dK
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ht
	m.StepsLeft = b - 1
	on = Fn1540(m, d+320, l1, l2, ht)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto b
	}
	if on != 0 {
		goto dL
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+320)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto b
	}
N:
	hP = *(*int32)(unsafe.Add(a, uint32(l3)))
	o1 = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	*(*int32)(unsafe.Add(a, uint32(hP)+20)) = o1 + -1
	goto dB
q:
	m.StepsLeft = b - 1
	oY = Fn1540(m, aZ, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto b
	}
	if oY == 0 {
		goto N
	}
	if bO == 1 {
		goto O
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	hN = o0 + -1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	if hO == 59 {
		goto O
	}
	if hO == 125 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hN
	goto N
v:
	oU = *(*int32)(unsafe.Add(a, uint32(d)+316))
	m.StepsLeft = b - 1
	aY = Fn5243(m, aX, oU)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto b
	}
	oW = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if oW == 1 {
		aZ = aY
		goto q
	}
	m.StepsLeft = b - 1
	Fn1544(m, l3, aY)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 1
	aZ = aY
	goto q
dK:
	hD = *(*int32)(unsafe.Add(a, uint32(l3)))
	oJ = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	*(*int32)(unsafe.Add(a, uint32(hD)+20)) = oJ + -1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if oK != 10 {
		bT = l0
		goto dM
	}
	oL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = oL + 8
dM:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hE != 0 {
		goto dN
	}
	W = 0
dO:
	dH = *(*int32)(unsafe.Add(a, uint32(bT)))
	oR = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = oR
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if hK&65280 == 0 {
		goto dP
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = oS + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 2
	rk = *(*int64)(unsafe.Add(a, uint32(d)+300))
	*(*int64)(unsafe.Add(a, uint32(W)+20)) = rk
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aX
	hL = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dI) {
		c = hL
		goto a
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if oT != 125 {
		c = hL
		goto a
	}
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dI + hM
	c = hM
	goto a
dL:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	switch oq + -4 {
	case 0:
		goto dQ
	default:
	case 2:
		goto dR
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+320)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto b
	}
	goto N
dR:
	U = *(*int32)(unsafe.Add(a, uint32(d)+320))
	dz = int32(*(*int8)(unsafe.Add(a, uint32(U)+16)))
	if 57 < dz {
		bS = U
		goto P
	}
	dA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if 47 < dz {
		goto dS
	}
	if dz != 45 {
		bS = U
		goto P
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(U)+17)))
	if uint32((os+-58)&255) < 246 {
		bS = U
		goto P
	}
dS:
	bP = U + 16
	hu = d + 316
	bQ = 0
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	dB = base.B2i32(ot == 45)
	dC = int32(*(*int8)(unsafe.Add(a, uint32(bP+dB))))
	if uint32(dA) < 2 {
		goto dT
	}
	if dC == 48 {
		V = bQ
		goto j
	}
dT:
	hv = dA - dB
	if 10 < hv {
		V = bQ
		goto j
	}
	if dC < 51 {
		goto dU
	}
	if hv == 10 {
		V = bQ
		goto j
	}
dU:
	bR = dB + 1
	aq = dC + -48
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = aq
	if dA != bR {
		goto dW
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if ou != 45 {
		goto dX
	}
	hw = 0
	if aq+-1 < hw {
		V = hw
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = 0 - aq
dY:
	V = 1
j:
	if V != 0 {
		goto dZ
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+320))
	bS = ow
P:
	m.StepsLeft = b - 1
	ar = Fn5230(m, aX, bS)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto b
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if oy == 1 {
		goto d0
	}
	m.StepsLeft = b - 1
	Fn1544(m, l3, ar)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 1
d0:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if oA == 0 {
		aZ = ar
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+320))
	oB = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = oB + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	if hA != 0 {
		aZ = ar
		goto q
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn5416(m, oC)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto b
	}
	aZ = ar
	goto q
dQ:
	or = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = or
	goto v
dZ:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+329)))
	if oE == 0 {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+320))
	oF = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = oF + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	if hC != 0 {
		goto v
	}
	oG = *(*int32)(unsafe.Add(a, uint32(d)+320))
	m.StepsLeft = b - 1
	Fn5416(m, oG)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto b
	}
	goto v
dW:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bR))))
	hy = (ov + -48) & 255
	if 9 < uint32(hy) {
		V = bQ
		goto j
	}
	bR = bR + 1
	aq = aq*10 + hy
	goto dV
dX:
	hx = 0
	if aq < hx {
		V = hx
		goto j
	}
	goto dY
dN:
	dD = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	if dD == 0 {
		goto d1
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hF < 254 {
		bU = dD
		bV = hF
		goto d2
	}
d1:
	m.StepsLeft = b - 1
	as = Fn5405(m, 4088)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	oN = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if oN != 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = as
d4:
	oP = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(oP)+8)) = as
	oQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bU = as
	bV = oQ
d2:
	dF = bU + 8
	dG = bV
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV+2 <= dG {
		goto d6
	}
	hG = 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(dF+dG<<(uint(hG)%32))+8)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(bU)))
	hJ = hI + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hJ
	*(*int32)(unsafe.Add(a, uint32(dF+hI<<(uint(hG)%32))+12)) = hH
	dG = hJ
	goto d5
d3:
	oO = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*int32)(unsafe.Add(a, uint32(oO)+4)) = as
	goto d4
d6:
	W = dF + bV<<4
	goto dO
O:
	bO = bO + -1
	goto dJ
aN:
	h1 = 0
	goto dG
aP:
	*(*int32)(unsafe.Add(a, uint32(dQ)+20)) = h3 + 1
	bZ = H
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ < 1 {
		goto d8
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = h4
	m.StepsLeft = b - 1
	pl = Fn1540(m, d+296, l1, l2, h4)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto b
	}
	if pl != 0 {
		goto d9
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+296)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto b
	}
c:
	iI = *(*int32)(unsafe.Add(a, uint32(l3)))
	q0 = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	*(*int32)(unsafe.Add(a, uint32(iI)+20)) = q0 + -1
	goto dH
w:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if qz == 0 {
		goto aQ
	}
	iB = *(*int32)(unsafe.Add(a, uint32(d)+296))
	qA = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = qA + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC
	if iC != 0 {
		goto aQ
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn5416(m, qB)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto b
	}
aQ:
	m.StepsLeft = b - 1
	qD = Fn1540(m, q, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto b
	}
	if qD != 0 {
		goto ea
	}
	if A == 0 {
		goto c
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if qF != 10 {
		goto c
	}
	qG = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn3630(m, qG+24, A)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto b
	}
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = 1
	q = d4
	A = iA
	goto w
aS:
	m.StepsLeft = b - 1
	Fn1544(m, l3, d3)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto b
	}
	d4 = d3
	iA = iz
	goto aR
aT:
	v = *(*int32)(unsafe.Add(a, uint32(io)))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if qc&64 == 0 {
		goto eb
	}
	at = z
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = (v - at + -32) >> 4
	if d0 < 0 {
		goto aU
	}
	ip = *(*int32)(unsafe.Add(a, uint32(at)+16))
	qd = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	if qd <= d0 {
		goto aU
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ip)+180))
	iq = *(*int32)(unsafe.Add(a, uint32(qe+d0<<2)))
	if iq == 0 {
		it = at
		goto aV
	}
	b4 = iq
Q:
	d2 = b4
ed:
	if d2 == 0 {
		goto aW
	}
	a2 = d2
ee:
	qq = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if qq&33554431 == 0 {
		goto aW
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if qr != 10 {
		goto ef
	}
	qs = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn3639(m, qs+24, a2)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto b
	}
ef:
	qu = *(*int32)(unsafe.Add(a, uint32(l3)))
	iy = *(*int32)(unsafe.Add(a, uint32(qu)+16))
	if iy == 0 {
		b6 = a2
		goto aX
	}
	m.StepsLeft = b - 1
	qv = Fn5250(m, iy, v)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto b
	}
	b6 = a2
aX:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if qx == 0 {
		d4 = v
		iA = b6
		goto aR
	}
	d3 = v
	iz = b6
	goto aS
d8:
	ik = *(*int32)(unsafe.Add(a, uint32(l3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	*(*int32)(unsafe.Add(a, uint32(ik)+20)) = p5 + -1
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p6 != 10 {
		b2 = l0
		goto eg
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = p7 + 8
eg:
	if dP == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	b3 = Fn1537(m, l3)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b2)))
	p9 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	il = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = p9
	*(*int32)(unsafe.Add(a, uint32(b3))) = dY
	if il&65280 == 0 {
		goto ei
	}
	qa = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = qa + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 1
eh:
	im = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dZ) {
		c = im
		goto a
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if qb != 125 {
		c = im
		goto a
	}
	in = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + in
	c = in
	goto a
d9:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	switch po + -4 {
	case 0:
		goto ej
	default:
	case 2:
		goto aY
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+296)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto b
	}
	goto c
aY:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+296))
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if h5 != 0 {
		dS = h5
		goto ek
	}
	m.StepsLeft = b - 1
	pq = Fn5285(m, Z)
	a = m.M
	b = m.StepsLeft
	pr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dS = pr
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(dT+(ps|dS)<<2)))
	if h6 == -1 {
		goto aZ
	}
	dU = dT + h6
	h7 = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if h7 == Z {
		dW = dU
		goto a0
	}
	b0 = dU
	b1 = h7
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if pt != dS {
		goto R
	}
	if b1 == 0 {
		goto R
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	pu = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if h8 != pu {
		goto R
	}
	m.StepsLeft = b - 1
	pv = Fn7207(m, b1+16, Z+16, h8)
	a = m.M
	b = m.StepsLeft
	if pv == 0 {
		dW = b0
		goto a0
	}
R:
	h9 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if h9 == -1 {
		goto aZ
	}
	dV = dT + h9
	ia = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	if ia != Z {
		b0 = dV
		b1 = ia
		goto el
	}
	dW = dV
a0:
	aa = dW
em:
	if aa == 0 {
		goto en
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if pw == 12 {
		io = aa
		goto aT
	}
	px = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	ib = Fn1546(m, px, d+296)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto b
	}
	if 0 < ib {
		goto a1
	}
	if ib != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1544(m, l3, aa)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 1
	q = aa
	A = 0
	goto w
ej:
	m.StepsLeft = b - 1
	Fn5114(m, d+296)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto b
	}
	goto aY
a1:
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	a0 = Fn5230(m, Y, p0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto b
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if p2 == 12 {
		io = a0
		goto aT
	}
	ij = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if p3 == 1 {
		q = a0
		A = ij
		goto w
	}
	d3 = a0
	iz = ij
	goto aS
en:
	pA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	ic = Fn1546(m, pA, d+296)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto b
	}
	if ic != 0 {
		goto eo
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	id = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	if id&8192 == 0 {
		goto ep
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	pE = Fn4906(m, pD, d+320, d+316, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = pC + 16
	pG = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = pG
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428655, d+64)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto b
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if pI == 0 {
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+296))
	pJ = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if ig != 0 {
		goto c
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn5416(m, pK)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto b
	}
	goto c
aZ:
	aa = 0
	goto em
eo:
	if ic < 0 {
		goto c
	}
	goto a1
ep:
	if id&32768 != 0 {
		goto a2
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	pO = Fn4906(m, pN, d+320, d+316, 0)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pM + 16
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pQ
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503482, d+48)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto b
	}
	pS = *(*int32)(unsafe.Add(a, _consts[5]))
	if pS == 0 {
		goto a2
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if pT == 0 {
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+296))
	pU = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	if ii != 0 {
		goto c
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	Fn5416(m, pV)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto b
	}
	goto c
a2:
	pX = *(*int32)(unsafe.Add(a, uint32(d)+296))
	m.StepsLeft = b - 1
	pY = Fn5228(m, Y, pX, 11252440)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto b
	}
	q = pY
	A = 0
	goto w
aW:
	b6 = 0
	goto aX
eb:
	qk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+180))
	iu = *(*int32)(unsafe.Add(a, uint32(ql+(v-(z+32))>>2)))
	if iu != 0 {
		a2 = iu
		goto ee
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qm = *(*int32)(unsafe.Add(a, uint32(iv)+104))
	qn = *(*int32)(unsafe.Add(a, uint32(iv)+100))
	b5 = qn
	d1 = qm * 24
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d1 != 0 {
		goto er
	}
	ix = 0
es:
	d2 = ix
	goto ed
aV:
	m.StepsLeft = b - 1
	qj = Fn3233(m, it, v)
	a = m.M
	b = m.StepsLeft
	b4 = qj
	goto Q
et:
	qh = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+180))
	is = *(*int32)(unsafe.Add(a, uint32(qi+(v-a1+-32)>>2)))
	if is != 0 {
		b4 = is
		goto Q
	}
	it = a1
	goto aV
aU:
	ir = 0
	qf = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if qf < ir {
		b4 = ir
		goto Q
	}
	m.StepsLeft = b - 1
	a1 = Fn109(m, at)
	a = m.M
	b = m.StepsLeft
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+15)))
	if qg&64 != 0 {
		at = a1
		goto ec
	}
	goto et
er:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	if qo == 0 {
		goto eu
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	qp = *(*int32)(unsafe.Add(a, uint32(iw)))
	if qp == v-z {
		ix = iw
		goto es
	}
eu:
	b5 = b5 + 24
	d1 = d1 + -24
	goto eq
ea:
	if A == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	qI = Fn3638(m, A, q, 1)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto b
	}
	if qI != 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn5095(m, q)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	goto c
S:
	if bZ == 1 {
		goto T
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	iG = qZ + -1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if iH == 59 {
		goto T
	}
	if iH == 125 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iG
	goto c
ev:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if qL != 10 {
		goto ew
	}
	qM = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn3630(m, qM+24, A)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto b
	}
	goto S
ew:
	qO = *(*int32)(unsafe.Add(a, uint32(l3)))
	iD = *(*int32)(unsafe.Add(a, uint32(qO)+16))
	if iD != 0 {
		iF = iD
		goto ex
	}
	m.StepsLeft = b - 1
	qP = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto b
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(qR)+16)) = qP
	qS = *(*int32)(unsafe.Add(a, uint32(l3)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+16))
	iE = 0
	m.StepsLeft = b - 1
	Fn5199(m, qT, 8, iE, iE)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto b
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l3)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+16))
	iF = qW
ex:
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = A
	m.StepsLeft = b - 1
	qX = Fn5242(m, iF, q, d+320)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto b
	}
	goto S
T:
	bZ = bZ + -1
	goto d7
bp:
	iN = iM
	goto bq
br:
	iO = iM
	goto bs
bt:
	eb = d9 + -9
	au = iQ
	ec = 9
	a3 = iR
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if a3&255 != iS {
		b8 = au
		b9 = a3
		goto U
	}
	if iS == 0 {
		b8 = au
		b9 = a3
		goto U
	}
	if ec == 0 {
		b8 = au
		b9 = a3
		goto U
	}
	iT = 1
	iU = au + iT
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iV != 0 {
		eb = eb + iT
		au = iU
		ec = ec + -1
		a3 = iV
		goto ey
	}
	b8 = iU
	b9 = 0
U:
	iW = b8
	iX = b9 & 255
	goto bu
k:
	i1 = 8530352
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if i2 != 0 {
		goto ez
	}
	i7 = i1
	i8 = 0
eA:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if i8-rg != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto d
bn:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if re != 78 {
		goto k
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if rf != 70 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto d
ez:
	jd = 3
	ee = f + jd
	av = i1
	ef = jd
	a4 = i2
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if a4&255 != i3 {
		cb = av
		cc = a4
		goto V
	}
	if i3 == 0 {
		cb = av
		cc = a4
		goto V
	}
	if ef == 0 {
		cb = av
		cc = a4
		goto V
	}
	i4 = 1
	i5 = av + i4
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if i6 != 0 {
		ee = ee + i4
		av = i5
		ef = ef + -1
		a4 = i6
		goto eB
	}
	cb = i5
	cc = 0
V:
	i7 = cb
	i8 = cc & 255
	goto eA
bl:
	if 69 < uint32(B) {
		goto eC
	}
	if B == 69 {
		ad = ab
		goto r
	}
	if B != 59 {
		c = e
		goto a
	}
	ej = ab
	goto y
bm:
	if B == 47 {
		c = e
		goto a
	}
	if B == 58 {
		c = e
		goto a
	}
	ab = ab + 1
	goto bk
eC:
	if B == 101 {
		ad = ab
		goto r
	}
	c = e
	goto a
bj:
	if 69 < uint32(ac) {
		goto eD
	}
	if ac == 69 {
		ad = aw
		goto r
	}
	c = e
	goto a
eD:
	if ac != 101 {
		c = e
		goto a
	}
	ad = aw
	goto r
be:
	if cd == 45 {
		goto bf
	}
	if 10 <= uint32((cd+-48)&255) {
		c = e
		goto a
	}
	ja = ad + 1
	goto bg
}
func Fn5696(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, dS, dT, dU, ad, e4, e5, u, e6, v, e7, dV, ae, e8, e9 int64
	var w, fa, x, fb, J, fc, fd, fe, ff, dW, fg, fh, fi, fj, dX, af int64
	var fk, fl, fm, fn, dY, ag, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, dZ, ah, fA, fB, fC, fD, d0, ai, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, d1, aj, fQ, fR, fS, fT, cy, ak, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, d2, d3, cz, d4, K, ck int64
	var d5, cA, d6, cl, d7, cB, cC, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, ge, gf, gg, gh, gi, gj, gk, gl, cm, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, cF int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, cH, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, d9, cJ, ea, eb, cK, ec, ed, cL int64
	var cM, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, hh, hi, hj int64
	var hk, hl, hm, hn, ho, cn, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, cP, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, cR, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ef, cS, eg, cT, eh, ei, ej, ek, cU, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, ik, il, im, in, io, ip, iq int64
	var ir, cp, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, c1, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, c3, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, ew int64
	var ex, de, ey, S, cq, ez, df, eA, cr, eB, dg, dh, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, ky, kz, kA, kB, kC, kD, kE, kF int64
	var cs, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, dk, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, dm, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, eD, do, eE int64
	var eF, dp, eG, eH, dq, dr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, lA, lB, lC, lD, lE, lF, lG, lH, ct, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, du, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int64
	var md, me, dw, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, eJ, dx, eK, dy, eL, eM, eN, eO, dz, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, mD, mE int64
	var mF, mG, mH, mI, mJ, mK, cv, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, dG, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, dI, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = base.I64_extend_i32_u(cw)<<3 + e3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK == 0 {
		bf = cx
	} else {
		dL = 8 - dK
		if dL == 0 {
		} else {
			base.MemoryFill(m, bh+cx, int32(0), dL)
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	}
	dN = bh + bf
	if uint32(bf) < 57 {
		dQ = 56 - bf
		if dQ == 0 {
		} else {
			base.MemoryFill(m, dN, int32(0), dQ)
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)))
		c4 = jn
		c5 = jf
		c6 = jl
		c7 = jg
		c8 = jm
		c9 = jh
		da = ji
		db = jj
		dc = jk
		dd = je
	} else {
		dO = 64 - bf
		if dO == 0 {
		} else {
			base.MemoryFill(m, dN, int32(0), dO)
		}
		dS = *(*int64)(unsafe.Add(a, uint32(l0)))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dT ^ dU
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[17])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[18])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		ae = dS - (e4 ^ e5 ^ e6 ^ e7) ^ dV
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[19])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[20])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		J = 5
		fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fh = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[18])))
		fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		af = (fc^fd^fe^ff+dW)*J - (fg ^ fh ^ fi ^ fj) ^ dX
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[18])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		ag = (e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn) ^ dY
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[19])))
		ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fx = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[18])))
		fy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		ah = (fs^ft^fu^fv+ae)*J - (fw ^ fx ^ fy ^ fz) ^ dZ
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[18])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		ai = (fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD) ^ d0
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fN = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[18])))
		fO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		aj = (fI^fJ^fK^fL+ag)*J - (fM ^ fN ^ fO ^ fP) ^ d1
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[17])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[18])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		ak = (fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT) ^ cy
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[20])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[19])))
		fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[20])))
		f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[17])))
		f3 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[18])))
		f4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		f5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		d2 = -6510615555426900571
		d3 = dT - (cy ^ d2)
		cz = d3 ^ dV
		d4 = cz + dX
		K = -1
		ck = 19
		d5 = dY - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d5 ^ dZ
		d6 = cA + d0
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = d7 ^ cy
		cC = cB + d3
		al = (fY^fZ^f0^f1+ai)*J - (f2 ^ f3 ^ f4 ^ f5) ^ cC
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[17])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[18])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		L = 7
		ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gj = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[18])))
		gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cm = cD ^ d4
		an = (ge^gf^gg^gh+ak)*L - (gi ^ gj ^ gk ^ gl) ^ cm
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[18])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gA = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[18])))
		gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		ap = (gv^gw^gx^gy+am)*L - (gz ^ gA ^ gB ^ gC) ^ cF
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[18])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gQ = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[18])))
		gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cH = cG + d7
		ar = (gL^gM^gN^gO+ao)*L - (gP ^ gQ ^ gR ^ gS) ^ cH
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[17])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[18])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[19])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[20])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[19])))
		g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[20])))
		g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[17])))
		g6 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[18])))
		g7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		g8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cJ + cm
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = eb ^ cF
		ec = cK + cG
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = ed ^ cI
		cM = cL + d9
		at = (g1^g2^g3^g4+aq)*L - (g5 ^ g6 ^ g7 ^ g8) ^ cM
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[17])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[18])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[19])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		Y = 9
		hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[19])))
		hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hm = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[18])))
		hn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		ho = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cn = cN ^ ea
		av = (hh^hi^hj^hk+as)*Y - (hl ^ hm ^ hn ^ ho) ^ cn
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[18])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cO = cn + eb
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[19])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[19])))
		hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hC = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[18])))
		hD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		ax = (hx^hy^hz^hA+au)*Y - (hB ^ hC ^ hD ^ hE) ^ cP
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[18])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[19])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[19])))
		hO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[20])))
		hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hS = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[18])))
		hT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		cR = cQ + ed
		az = (hN^hO^hP^hQ+aw)*Y - (hR ^ hS ^ hT ^ hU) ^ cR
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[17])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[18])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[19])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[20])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[19])))
		h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[20])))
		h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[17])))
		h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[18])))
		h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[17])))
		h8 = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[18])))
		h9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[19])))
		ia = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		dP = e1 & 1
		ef = cM
		cS = aA
		eg = cN
		cT = (h3^h4^h5^h6+ay)*Y - (h7 ^ h8 ^ h9 ^ ia)
		eh = cO
		ei = cP
		ej = cQ
		ek = cR
		cU = ee
		el = cn
		em = hZ ^ h0 ^ h1 ^ h2 + az
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 == 0 {
				break
			}
			eo = ef - (cU ^ -6510615555426900571)
			cV = eo ^ eg
			ep = cV + el
			co = -1
			eq = 19
			er = eh - (ep ^ (cV^co)<<(uint(eq)%64))
			cW = er ^ ei
			es = cW + ej
			et = 23
			eu = ek - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
			cX = eu ^ cU
			cY = cX + eo
			aB = cY ^ cT
			bG = base.I32_wrap_i64(aB)
			D = 13
			p = 2040
			ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[17])))
			j = 255
			h = 3
			ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[18])))
			N = 32
			id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			O = 48
			ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
			aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
			bH = base.I32_wrap_i64(aC)
			E = 21
			ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[19])))
			F = 5
			ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[20])))
			P = 40
			ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			Q = 56
			ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			Z = 9
			ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[19])))
			il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[20])))
			im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[17])))
			ip = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[18])))
			iq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			ir = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			cp = cZ ^ ep
			aD = (ik^il^im^in+cS)*Z - (io ^ ip ^ iq ^ ir) ^ cp
			bI = base.I32_wrap_i64(aD)
			is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[17])))
			it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[18])))
			iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			c0 = cp + er
			aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
			bJ = base.I32_wrap_i64(aE)
			iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[19])))
			ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[20])))
			iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[19])))
			iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[20])))
			iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[17])))
			iF = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[18])))
			iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
			aF = (iA^iB^iC^iD+aC)*Z - (iE ^ iF ^ iG ^ iH) ^ c1
			bK = base.I32_wrap_i64(aF)
			iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[17])))
			iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[18])))
			iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			c2 = c1 ^ es
			aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
			bL = base.I32_wrap_i64(aG)
			iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[19])))
			iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[20])))
			iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[19])))
			iR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[20])))
			iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[17])))
			iV = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[18])))
			iW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			iX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			c3 = c2 + eu
			aH = (iQ^iR^iS^iT+aE)*Z - (iU ^ iV ^ iW ^ iX) ^ c3
			bM = base.I32_wrap_i64(aH)
			iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[17])))
			iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[18])))
			i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			ev = cX - (c3 ^ 81985529216486895)
			aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
			bN = base.I32_wrap_i64(aI)
			i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[19])))
			i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[20])))
			i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[19])))
			i7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[20])))
			i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[17])))
			i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[18])))
			ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[17])))
			jb = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[18])))
			jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[19])))
			jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
			dP = 0
			ef = cY
			cS = aI
			eg = cZ
			cT = (i6^i7^i8^i9+aG)*Z - (ja ^ jb ^ jc ^ jd)
			eh = c0
			ei = c1
			ej = c2
			ek = c3
			cU = ev
			el = cp
			em = i2 ^ i3 ^ i4 ^ i5 + aH
			continue
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = en ^ dS
		c5 = aa
		c6 = cT + dU
		c7 = aa
		c8 = cS - dW
		c9 = aa
		da = aa
		db = aa
		dc = aa
		dd = aa
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = dc ^ c6
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[17])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[18])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aK = c4 - (jo ^ jp ^ jq ^ jr) ^ db
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[19])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[20])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[19])))
	jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[20])))
	jy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	jA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[17])))
	jB = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[18])))
	jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	jD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aL = (jw^jx^jy^jz+c8)*R - (jA ^ jB ^ jC ^ jD) ^ da
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[17])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[18])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c9
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[19])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[20])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	jM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[19])))
	jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[20])))
	jO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	jQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[17])))
	jR = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[18])))
	jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	jT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aN = (jM^jN^jO^jP+aK)*R - (jQ ^ jR ^ jS ^ jT) ^ c7
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[17])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[18])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c5
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[19])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[20])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	j2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[19])))
	j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[20])))
	j4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	j6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[17])))
	j7 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[18])))
	j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	j9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aP = (j2^j3^j4^j5+aM)*R - (j6 ^ j7 ^ j8 ^ j9) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[18])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	ki = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	km = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kn = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[18])))
	ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	ew = -6510615555426900571
	ex = dc - (bg ^ ew)
	de = db ^ ex
	ey = da + de
	S = -1
	cq = 19
	ez = c9 - (ey ^ (de^S)<<(uint(cq)%64))
	df = ez ^ c7
	eA = df + c5
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = eB ^ bg
	dh = dg + ex
	aR = (ki^kj^kk^kl+aO)*R - (km ^ kn ^ ko ^ kp) ^ dh
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[18])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	T = 7
	ky = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	kC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kD = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[18])))
	kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	cs = di ^ ey
	aT = (ky^kz^kA^kB+aQ)*T - (kC ^ kD ^ kE ^ kF) ^ cs
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[18])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	kO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[19])))
	kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[20])))
	kQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	kS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kT = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[18])))
	kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	aV = (kO^kP^kQ^kR+aS)*T - (kS ^ kT ^ kU ^ kV) ^ dk
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[17])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[18])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[19])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[20])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	k4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[19])))
	k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[20])))
	k6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	k8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[17])))
	k9 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[18])))
	la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dm = dl + eB
	aX = (k4^k5^k6^k7+aU)*T - (k8 ^ k9 ^ la ^ lb) ^ dm
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[17])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[18])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[19])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[20])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	lk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[19])))
	ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[20])))
	lm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	lo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lp = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[18])))
	lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = do + cs
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = eF ^ dk
	eG = dp + dl
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = eH ^ dn
	dr = dq + eD
	aZ = (lk^ll^lm^ln+aW)*T - (lo ^ lp ^ lq ^ lr) ^ dr
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[18])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[19])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[20])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	ab = 9
	lA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[19])))
	lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[20])))
	lC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	lE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lF = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[18])))
	lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	ct = ds ^ eE
	a1 = (lA^lB^lC^lD+aY)*ab - (lE ^ lF ^ lG ^ lH) ^ ct
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[18])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dt = ct + eF
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[19])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[20])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	lQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[19])))
	lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[20])))
	lS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	lU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lV = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[18])))
	lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	lX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	a3 = (lQ^lR^lS^lT+a0)*ab - (lU ^ lV ^ lW ^ lX) ^ du
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[17])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[18])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[19])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[20])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	l7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[19])))
	l8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[20])))
	l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	ma = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[17])))
	mc = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[18])))
	md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	dw = dv + eH
	a5 = (l7^l8^l9^ma+a2)*ab - (mb ^ mc ^ md ^ me) ^ dw
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[17])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[18])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[19])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[20])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	mn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[19])))
	mo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[20])))
	mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[17])))
	mq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[18])))
	mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[17])))
	ms = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[18])))
	mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[19])))
	mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dR = e2 & 1
	eJ = dr
	dx = a6
	eK = ds
	dy = (mn^mo^mp^mq+a4)*ab - (mr ^ ms ^ mt ^ mu)
	eL = dt
	eM = du
	eN = dv
	eO = dw
	dz = eI
	eP = ct
	eQ = mj ^ mk ^ ml ^ mm + a5
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 == 0 {
			break
		}
		eS = eJ - (dz ^ -6510615555426900571)
		dA = eS ^ eK
		eT = dA + eP
		cu = -1
		eU = 19
		eV = eL - (eT ^ (dA^cu)<<(uint(eU)%64))
		dB = eV ^ eM
		eW = dB + eN
		eX = 23
		eY = eO - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
		dC = eY ^ dz
		dD = dC + eS
		a7 = dD ^ dy
		cc = base.I32_wrap_i64(a7)
		G = 13
		t = 2040
		mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[17])))
		k = 255
		i = 3
		mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[18])))
		U = 32
		mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		V = 48
		my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
		a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
		cd = base.I32_wrap_i64(a8)
		H = 21
		mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[19])))
		I = 5
		mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[20])))
		W = 40
		mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		X = 56
		mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		ac = 9
		mD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[19])))
		mE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[20])))
		mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		mG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[17])))
		mI = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[18])))
		mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		cv = dE ^ eT
		a9 = (mD^mE^mF^mG+dx)*ac - (mH ^ mI ^ mJ ^ mK) ^ cv
		ce = base.I32_wrap_i64(a9)
		mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[17])))
		mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[18])))
		mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dF = cv + eV
		ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
		cf = base.I32_wrap_i64(ba)
		mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[19])))
		mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[20])))
		mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		mT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[19])))
		mU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[20])))
		mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		mW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[17])))
		mY = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[18])))
		mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
		bb = (mT^mU^mV^mW+a8)*ac - (mX ^ mY ^ mZ ^ m0) ^ dG
		cg = base.I32_wrap_i64(bb)
		m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[17])))
		m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[18])))
		m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dH = dG ^ eW
		bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
		ch = base.I32_wrap_i64(bc)
		m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[19])))
		m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[20])))
		m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		m9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[19])))
		na = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[20])))
		nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		nc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[17])))
		ne = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[18])))
		nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dI = dH + eY
		bd = (m9^na^nb^nc+ba)*ac - (nd ^ ne ^ nf ^ ng) ^ dI
		ci = base.I32_wrap_i64(bd)
		nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[17])))
		ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[18])))
		nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		eZ = dC - (dI ^ 81985529216486895)
		be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
		cj = base.I32_wrap_i64(be)
		nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[19])))
		nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[20])))
		nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		np = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[19])))
		nq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[20])))
		nr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[17])))
		ns = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[18])))
		nt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[17])))
		nu = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[18])))
		nv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[19])))
		nw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
		dR = 0
		eJ = dD
		dx = be
		eK = dE
		dy = (np^nq^nr^ns+bc)*ac - (nt ^ nu ^ nv ^ nw)
		eL = dF
		eM = dG
		eN = dH
		eO = dI
		dz = eZ
		eP = cv
		eQ = nl ^ nm ^ nn ^ no + bd
		continue
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dy + c6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - c8
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ c4
	m.StepsLeft = C
	return
}
func Fn5869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cK, eN, by, c, bz, ah, g, cL, eO, ai, R, eP, eQ, eR, eS, bA int32
	var aj, eT, eU, eV, bB, ak, eW, al, eX, bC, bD, bE, cM, cN, bF, bG int32
	var bH, cO, F, bI, am, cP, bJ, cQ, G, bK, cR, eY, an, eZ, bL, e0 int32
	var bM, e1, e2, e3, ao, e4, bN, e5, ap, cS, e6, cT, cU, cV, cW, bO int32
	var bP, bQ, S, aq, bR, bS, bT, cX, cY, e7, e8, ar, T, cZ, e9, U int32
	var fa, H, bU, r, s, t, bV, bW, c0, as, c1, fb, c2, at, fc, fd int32
	var c3, c4, I, bX, fe, c5, c6, c7, c8, c9, bY, J, bZ, V, da, db int32
	var dc, dd, au, av, de, df, ff, dg, dh, fg, fh, fi, W, X, fj, di int32
	var dj, fk, fl, b0, j, dk, d, h, dl, fm, fn, fo, K, fp, fq, l int32
	var b1, aw, fr, Y, fs, b2, b3, ft, dm, b4, fu, dn, i, o, b5, fv int32
	var ax, fw, do, fx, ay, fy, az, dp, fz, aA, x, aB, L, aC, aD, dq int32
	var fA, dr, fB, aE, Z, ds, fC, b6, dt, u, du, dv, aa, aF, aG, aH int32
	var aI, aJ, aK, dw, fD, dx, fE, fF, fG, b7, aL, aM, dy, fH, aN, v int32
	var dz, dA, dB, dC, dD, dE, dF, aO, b8, f, dG, ab, b9, dH, fI, aP int32
	var fJ, fK, fL, p, y, aQ, N, aR, aS, fM, dI, fN, aT, fO, fP, dJ int32
	var ca, fQ, dK, dL, fR, aU, fS, fT, dM, dN, fU, dO, fV, cb, fW, aV int32
	var O, aW, aX, aY, aZ, cc, dP, fX, a0, fY, fZ, dQ, cd, f0, dR, dS int32
	var dT, f1, dU, f2, ce, f3, f4, f5, f6, cf, a1, a2, dV, dW, f7, cg int32
	var ch, a3, ci, cj, ck, ac, dX, dY, cl, dZ, f8, a4, f9, ga, d0, a5 int32
	var d1, d2, gb, d3, cm, cn, gc, d4, gd, d5, ge, co, gf, d6, d7, gg int32
	var a6, gh, gi, gj, z, A, d8, d9, gk, a7, gl, ad, e, k, cp, ea int32
	var eb, a8, gm, gn, n, cq, a9, gp, cr, gq, cs, gr, ba, gs, q, B int32
	var bb, bc, gt, bd, ec, gu, P, be, bf, gv, ed, gw, bg, gx, gy, ee int32
	var ct, gz, ef, eg, gA, bh, gB, gC, eh, ei, gD, ej, gE, cu, gF, bi int32
	var ae, ek, gG, cv, el, bj, Q, bk, bl, bm, bn, cw, em, gH, bo, gI int32
	var gJ, en, cx, gK, eo, ep, eq, gL, er, gM, cy, gN, gO, gP, gQ, cz int32
	var bp, bq, es, et, gR, cA, cB, br, cC, cD, cE, af, eu, ev, cF, ew int32
	var gS, bs, gT, gU, ex, bt, ey, ez, gV, eA, cG, cH, gW, eB, gX, eC int32
	var gY, cI, gZ, bu, w, g0, eD, eE, g1, bv, g2, g3, g4, eF, cJ, g5 int32
	var eG, g6, eH, g7, eI, eJ, eK, g8, bw, g9, ha, hb, C, D, eL, eM int32
	var hc, bx, hd, ag, E int32
	var he, hf float64
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = eN
	bz = cK
	ah = cK
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if 1 < by {
		goto a5
	}
	if by != 1 {
		goto a6
	}
	dk = c
a7:
	d = dk
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 223 < uint32(h) {
		goto a8
	}
	if 91 < uint32(h) {
		goto a9
	}
	if uint32(h) < 32 {
		goto ba
	}
	if h != 34 {
		goto ag
	}
	dl = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dl
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = fm + fn ^ -1 + dl + fo
	if K != 0 {
		goto bb
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 6
	fq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fq
	m.StepsLeft = b
	return 264
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	m.StepsLeft = b
	return 266
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	goto l
c:
	E = d + 1
	goto m
ah:
	aO = dE
	b8 = dF
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch b8 {
	case 0:
		goto bc
	default:
	}
	e = aO
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 223 < uint32(k) {
		goto bd
	}
	if 91 < uint32(k) {
		goto be
	}
	if k != 34 {
		goto aj
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cp
	ea = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = cp + eb ^ -1 + ea
	if a8 == cp {
		goto bf
	}
	if a8 == 0 {
		goto bg
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gm, eb, a8)
bg:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gn + a8
bf:
	m.StepsLeft = b
	return 263
ak:
	dE = dD
	dF = 1
	goto ah
al:
	dE = dC
	dF = 0
	goto ah
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	m.StepsLeft = b
	return 266
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 5
	m.StepsLeft = b
	return 266
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
	goto g
w:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fe = base.B2i32(bX == 45)
	if bX == 45 {
		goto bh
	}
	c5 = 0
bi:
	c6 = c5 - c + I
	if uint32(c6) < 10 {
		goto am
	}
	if c6 != 10 {
		goto an
	}
	c7 = c + fe
	c8 = 8551303
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if c9 != 0 {
		goto bj
	}
	de = c8
	df = 0
bk:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	dg = df - ff
	if dg < 0 {
		goto am
	}
	dh = 0
	if base.B2i32(bX == 45)&base.B2i32(dg == dh) == dh {
		goto an
	}
am:
	m.StepsLeft = b - 1
	fg = Fn7204(m, c, 0, 10)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fg
	m.StepsLeft = b
	return 261
ao:
	if c4 != 0 {
		goto n
	}
	I = c3
	goto w
B:
	m.StepsLeft = b - 1
	he = Fn143(m, c, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = he
	m.StepsLeft = b
	return 262
K:
	c0 = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 44 < uint32(as) {
		goto bl
	}
	if as != 43 {
		goto ap
	}
bm:
	c1 = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if 246 <= uint32((fb+-58)&255) {
		c2 = c1
		goto aq
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if bW == 0 {
		goto B
	}
	c3 = t
	c4 = bV
	goto ao
bn:
	if bU&223 != 69 {
		goto B
	}
	t = H
	bV = 3
	bW = 0
	goto K
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c3 = r
	c4 = s
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if 9 < uint32((fa+-48)&255) {
		r = U
		s = 0
		goto h
	}
	H = U + 2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 68 < uint32(bU) {
		goto bn
	}
	if uint32((bU+-48)&255) < 10 {
		H = H + 1
		goto bo
	}
	goto B
bp:
	cZ = T + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cZ
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if e9 < -64 {
		j = cZ
		goto d
	}
	b0 = ar
	goto J
a6:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 93 < uint32(g) {
		goto bq
	}
	if 34 < uint32(g) {
		goto br
	}
	if 12 < uint32(g) {
		goto bs
	}
	if 8 < uint32(g) {
		goto bt
	}
	if g != 0 {
		goto L
	}
	cL = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cL
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(eO) < uint32(cL) {
		cT = 265
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 3
	m.StepsLeft = b
	return 266
a5:
	if by != 2 {
		dC = c
		goto al
	}
	dD = c
	goto ak
C:
	goto bp
at:
	bP = c
	S = cU
	bR = cV
	bT = cW
	bO = bP
	bQ = S
	aq = bR
	bS = bT
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bQ {
	case 0:
		goto bu
	default:
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bS&255)+uint32(_consts[21]))))
	if e8&64 == 0 {
		c = aq
		bz = aq
		ah = bS
		goto af
	}
	bP = aq
	S = 0
	bO = bP
	bQ = S
	goto au
bv:
	cU = 1
	cV = bC
	cW = bD
	goto at
av:
	cU = 0
	cV = bz
	cW = ah
	goto at
as:
	m.StepsLeft = b
	return cT
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	cT = 44
	goto as
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 4
	m.StepsLeft = b
	return 259
M:
	cS = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -64 <= e6 {
		b0 = ap
		goto J
	}
	ar = ap
	T = cS
	goto C
by:
	bN = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32((e5+112)&255) {
		goto g
	}
	ap = bN
	goto M
aw:
	ao = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= e4 {
		goto g
	}
	ar = ao
	T = ao
	goto C
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 2
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if e2 != 117 {
		r = ak
		s = bB
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 3
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if e3 == 101 {
		goto bx
	}
	r = ak
	s = bB
	goto h
bA:
	bM = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if e1 < -112 {
		ap = bM
		goto M
	}
	goto g
bB:
	bL = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= e0 {
		goto g
	}
	ap = bL
	goto M
bC:
	an = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -96 <= eZ {
		goto g
	}
	ar = an
	T = an
	goto C
bD:
	cR = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR
	eY = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if eY < -64 {
		j = cR
		goto d
	}
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 125
bF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 123
bG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 93
bH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 91
bI:
	if bI&223 != 69 {
		I = am
		goto w
	}
	t = am
	bV = 0
	bW = 1
	goto K
ax:
	cQ = 1
	G = bJ + cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	if 68 < uint32(bK) {
		goto bJ
	}
	if bK == 46 {
		U = G
		goto ar
	}
	I = G
	goto w
ay:
	F = cO + 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 245 < uint32((bI+-58)&255) {
		F = F + 1
		goto bK
	}
	am = F + 0
	cP = bI & 255
	if 68 < uint32(cP) {
		goto bI
	}
	if cP != 46 {
		I = am
		goto w
	}
	U = am
	goto ar
bL:
	bG = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bH) < 48 {
		goto n
	}
	if bH == 48 {
		bJ = bG
		goto ax
	}
	if 57 < uint32(bH) {
		goto n
	}
	cO = bG
	goto ay
bM:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967296
	bF = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = bF
	dk = bF
	goto a7
az:
	cN = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cN
	c = cN
	bz = bE
	ah = cM
	goto af
bN:
	bC = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 10 {
		goto bv
	}
	bE = bC
	cM = bD
	goto az
bq:
	if 125 < uint32(g) {
		goto bO
	}
	if 115 < uint32(g) {
		goto bP
	}
	if 102 < uint32(g) {
		goto bQ
	}
	if g != 102 {
		j = c
		goto d
	}
	ai = 1
	R = c + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eP != 97 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 2
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eQ != 108 {
		r = R
		s = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 3
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if eR != 115 {
		r = R
		s = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 4
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if eS != 101 {
		r = R
		s = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 5
	m.StepsLeft = b
	return 260
br:
	if 48 < uint32(g) {
		goto bR
	}
	if 44 < uint32(g) {
		goto bS
	}
	if g == 44 {
		goto bw
	}
	j = c
	goto d
bT:
	switch g + -32 {
	case 0:
		goto av
	default:
		j = c
		goto d
	case 2:
		goto bM
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 266
bs:
	if 31 < uint32(g) {
		goto bT
	}
	if g == 13 {
		goto bN
	}
	goto L
bt:
	if g == 9 {
		goto av
	}
	if 11 <= uint32(g) {
		goto L
	}
	bE = c
	cM = ah
	goto az
bR:
	if 90 < uint32(g) {
		goto bU
	}
	if uint32(g) < 58 {
		cO = c
		goto ay
	}
	if g != 58 {
		j = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = b
	return 58
bS:
	switch g + -45 {
	case 0:
		goto bL
	default:
		j = c
		goto d
	case 3:
		bJ = c
		goto ax
	}
bU:
	switch g + -91 {
	case 0:
		goto bH
	default:
		j = c
		goto d
	case 2:
		goto bG
	}
bO:
	if 236 < uint32(g) {
		goto bV
	}
	if 193 < uint32(g) {
		goto bW
	}
	if -1 < base.I32_extend8_s(g) {
		j = c
		goto d
	}
bX:
	b0 = c + 1
	goto J
bP:
	if 122 < uint32(g) {
		goto bY
	}
	if g != 116 {
		j = c
		goto d
	}
	bB = 1
	ak = c + bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eW == 114 {
		goto bz
	}
	goto n
bQ:
	if g != 110 {
		j = c
		goto d
	}
	bA = 1
	aj = c + bA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eT != 117 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eU != 108 {
		r = aj
		s = bA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 3
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if eV != 108 {
		r = aj
		s = bA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 4
	m.StepsLeft = b
	return 258
bY:
	switch g + -123 {
	case 0:
		goto bF
	default:
		j = c
		goto d
	case 2:
		goto bE
	}
bV:
	if 240 < uint32(g) {
		goto bZ
	}
	switch g + -237 {
	case 0:
		goto bC
	default:
		goto aw
	case 3:
		goto by
	}
bW:
	if uint32(g) < 224 {
		goto bD
	}
	if g != 224 {
		goto aw
	}
	al = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eX&224 != 160 {
		goto g
	}
	ar = al
	T = al
	goto C
bZ:
	if uint32(g) < 244 {
		goto bB
	}
	if g == 244 {
		goto bA
	}
	goto bX
bJ:
	if bK&223 != 69 {
		I = G
		goto w
	}
	t = G
	bV = 0
	bW = cQ
	goto K
bu:
	cX = 1
	cY = bO + cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	S = cX
	bR = cY
	bT = e7
	bQ = S
	aq = bR
	bS = bT
	goto au
aq:
	at = c2 + 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32((fc+-48)&255) < 10 {
		at = at + 1
		goto b0
	}
	goto B
bl:
	if as == 45 {
		goto bm
	}
	if 10 <= uint32((as+-48)&255) {
		goto ap
	}
	c2 = c0
	goto aq
x:
	m.StepsLeft = b
	return 0
an:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fi&2 == 0 {
		goto b1
	}
	W = I - c
	m.StepsLeft = b - 1
	X = Fn5415(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	di = 0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = di
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	dj = X + 16
	if W == di {
		goto b2
	}
	base.MemoryCopy(m, dj, c, W)
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(dj+W))) = uint8(fk)
	m.StepsLeft = b
	return 263
bh:
	c5 = -1
	goto bi
bj:
	bY = c7 + 1
	J = c8
	bZ = 9
	V = c9
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if V&255 != da {
		au = J
		av = V
		goto N
	}
	if da == 0 {
		au = J
		av = V
		goto N
	}
	if bZ == 0 {
		au = J
		av = V
		goto N
	}
	db = 1
	dc = J + db
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if dd != 0 {
		bY = bY + db
		J = dc
		bZ = bZ + -1
		V = dd
		goto b3
	}
	au = dc
	av = 0
N:
	de = au
	df = av & 255
	goto bk
b1:
	m.StepsLeft = b - 1
	hf = Fn143(m, c, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = hf
	m.StepsLeft = b
	return 262
b4:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 5
	m.StepsLeft = b
	return 266
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 5
	m.StepsLeft = b
	return 266
i:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dz&3145728 == 0 {
		goto b5
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if dz&2097152 != 0 {
		goto b6
	}
	dB = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dA + dB
	d = v
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	v = aN
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 10
	m.StepsLeft = b
	return 266
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 6
	goto aA
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 11
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 64 < uint32(aM) {
		goto b8
	}
	if uint32((aM+-58)&255) < 246 {
		goto e
	}
aB:
	dy = d + 12
	*(*int32)(unsafe.Add(a, uint32(l0))) = dy
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fH + 8
	d = dy
	goto k
b9:
	if uint32(aL) < 71 {
		goto P
	}
	if uint32((aL+-103)&255) < 250 {
		goto e
	}
	goto P
ca:
	if uint32(aK) < 71 {
		goto e
	}
	if 6 <= uint32((aK+-97)&255) {
		E = aa
		goto m
	}
	goto e
Q:
	dx = d + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = dx
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if fE != 92 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 7
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if fF != 117 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 8
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fG&223 != 68 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 9
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(b7) < 67 {
		goto e
	}
	if uint32(b7) < 71 {
		goto cb
	}
	if uint32((b7+-103)&255) < 252 {
		goto e
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 10
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 64 < uint32(aL) {
		goto b9
	}
	if uint32((aL+-58)&255) < 246 {
		goto e
	}
	goto P
cc:
	if uint32(aJ) < 71 {
		goto Q
	}
	if 6 <= uint32((aJ+-97)&255) {
		goto c
	}
	goto Q
R:
	dw = d + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = dw
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fD + 3
	d = dw
	goto k
cd:
	if uint32(aH) < 71 {
		goto R
	}
	if 6 <= uint32((aH+-97)&255) {
		goto c
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(aK) {
		goto ca
	}
	if 10 <= uint32((aK+-48)&255) {
		E = aa
		goto m
	}
	goto e
ce:
	if uint32(aF) < 71 {
		goto S
	}
	if 6 <= uint32((aF+-97)&255) {
		E = aa
		goto m
	}
	goto S
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(aI) {
		goto cf
	}
	if 10 <= uint32((aI+-48)&255) {
		goto c
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(aJ) {
		goto cc
	}
	if 10 <= uint32((aJ+-48)&255) {
		goto c
	}
	goto Q
cg:
	if uint32((u+-58)&255) < 7 {
		goto c
	}
	goto aC
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(aG) {
		goto ch
	}
	if 10 <= uint32((aG+-48)&255) {
		goto c
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(aH) {
		goto cd
	}
	if 10 <= uint32((aH+-48)&255) {
		goto c
	}
	goto R
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 66 < uint32(u) {
		goto ci
	}
	if 55 < uint32(u) {
		goto cg
	}
	if uint32(u) < 48 {
		goto c
	}
	goto o
T:
	dt = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt
	d = dt
	goto k
D:
	ds = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ds
	fC = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	if -64 <= fC {
		aN = aE
		goto O
	}
	b6 = ds
	goto T
cj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 57 < uint32(x) {
		goto ck
	}
	if uint32(x) < 48 {
		goto c
	}
	if x == 48 {
		goto cl
	}
	if 56 <= uint32(x) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(aB) {
		goto cm
	}
	if 10 <= uint32((aB+-48)&255) {
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(aC) {
		goto cn
	}
	if 10 <= uint32((aC+-48)&255) {
		goto c
	}
aG:
	dr = d + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = dr
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fB + 4
	d = dr
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 64 < uint32(aA) {
		goto co
	}
	if 10 <= uint32((aA+-48)&255) {
		goto c
	}
	goto o
cp:
	if o == 48 {
		goto cj
	}
	goto E
U:
	dp = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = dp
	fz = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= fz {
		aN = az
		goto O
	}
	aE = az
	Z = dp
	goto D
cq:
	ay = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((fy+112)&255) {
		v = ay
		goto i
	}
	az = ay
	goto U
cr:
	if b1&-32 != -96 {
		v = l
		goto i
	}
	aE = l
	Z = l
	goto D
cs:
	if 99 < uint32(o) {
		goto ct
	}
	if 230 <= uint32((o+-97)&255) {
		goto c
	}
	goto E
cu:
	if uint32(o) < 65 {
		goto c
	}
	if o != 68 {
		goto E
	}
	goto aF
p:
	do = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = do
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fx + 1
	d = do
	goto k
cv:
	if i != 98 {
		goto l
	}
	goto p
cw:
	ax = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	fw = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= fw {
		v = ax
		goto i
	}
	az = ax
	goto U
cx:
	if -96 <= b1 {
		v = l
		goto i
	}
	aE = l
	Z = l
	goto D
cy:
	b5 = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	fv = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= fv {
		v = b5
		goto i
	}
	b6 = b5
	goto T
aH:
	aN = d + 1
	goto O
cz:
	if 194 <= uint32(h) {
		goto cy
	}
	goto aH
cA:
	dn = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 101 < uint32(i) {
		goto cB
	}
	if 47 < uint32(i) {
		goto cC
	}
	if i == 34 {
		goto p
	}
	if i != 47 {
		goto l
	}
	goto p
bb:
	m.StepsLeft = b - 1
	Y = Fn5415(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = K
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(Y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	b3 = Y + 16
	*(*uint8)(unsafe.Add(a, uint32(b3+K))) = uint8(b2)
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ft|dm == b2 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	if dm == 0 {
		dC = b4
		goto al
	}
	dD = b4
	goto ak
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	m.StepsLeft = b
	return 266
a8:
	if 239 < uint32(h) {
		goto cE
	}
	l = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if h == 224 {
		goto cr
	}
	if h == 237 {
		goto cx
	}
	if -64 <= b1 {
		v = l
		goto i
	}
	aE = l
	Z = l
	goto D
ag:
	b6 = d
	goto T
a9:
	if h == 92 {
		goto cA
	}
	if base.I32_extend8_s(h) <= -1 {
		goto cz
	}
	goto ag
cE:
	if h == 240 {
		goto cq
	}
	if uint32(h) < 244 {
		goto cw
	}
	if h != 244 {
		goto aH
	}
	aw = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	fr = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= fr {
		v = aw
		goto i
	}
	az = aw
	goto U
cD:
	if K == 0 {
		goto cF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, b3, fu, K)
cF:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	m.StepsLeft = b
	return 263
cB:
	if 113 < uint32(i) {
		goto cG
	}
	if i&119 != 102 {
		goto l
	}
	goto p
cC:
	if 92 < uint32(i) {
		goto cv
	}
	if i != 92 {
		goto l
	}
	goto p
cG:
	if 115 < uint32(i) {
		goto cH
	}
	if i != 114 {
		goto l
	}
	goto p
cH:
	if i == 116 {
		goto p
	}
	if 118 <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 68 < uint32(o) {
		goto cs
	}
	if 57 < uint32(o) {
		goto cu
	}
	if 48 <= uint32(o) {
		goto cp
	}
	goto c
ct:
	if o == 100 {
		goto aF
	}
	if 103 <= uint32(o) {
		goto c
	}
	goto E
co:
	if uint32(aA) < 71 {
		goto o
	}
	if 6 <= uint32((aA+-97)&255) {
		goto c
	}
	goto o
cn:
	if uint32(aC) < 71 {
		goto aG
	}
	if 6 <= uint32((aC+-97)&255) {
		goto c
	}
	goto aG
cI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 64 < uint32(aD) {
		goto cJ
	}
	if 10 <= uint32((aD+-48)&255) {
		goto c
	}
aI:
	dq = d + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fA + 5
	d = dq
	goto k
cK:
	if 6 <= uint32((x+-97)&255) {
		goto c
	}
	goto o
cm:
	if uint32(aB) < 71 {
		goto y
	}
	if 6 <= uint32((aB+-97)&255) {
		goto c
	}
	goto y
cl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(L) {
		goto cL
	}
	if uint32(L) < 48 {
		goto c
	}
	if uint32(L) < 56 {
		goto cI
	}
	if 58 <= uint32(L) {
		goto c
	}
	goto y
ck:
	if 70 < uint32(x) {
		goto cK
	}
	if uint32(x) < 65 {
		goto c
	}
	goto o
cL:
	if uint32(L) < 71 {
		goto y
	}
	if 6 <= uint32((L+-97)&255) {
		goto c
	}
	goto y
cJ:
	if uint32(aD) < 71 {
		goto aI
	}
	if 6 <= uint32((aD+-97)&255) {
		goto c
	}
	goto aI
ci:
	if 96 < uint32(u) {
		goto cM
	}
	du = d + 1
	if 71 <= uint32(u) {
		E = du
		goto m
	}
	aa = du
cN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 64 < uint32(aF) {
		goto ce
	}
	if 10 <= uint32((aF+-48)&255) {
		E = aa
		goto m
	}
	goto S
cM:
	if uint32(u) < 99 {
		goto aC
	}
	dv = d + 1
	if 103 <= uint32(u) {
		E = dv
		goto m
	}
	aa = dv
	goto cN
ch:
	if uint32(aG) < 71 {
		goto aE
	}
	if 6 <= uint32((aG+-97)&255) {
		goto c
	}
	goto aE
cf:
	if uint32(aI) < 71 {
		goto aD
	}
	if 6 <= uint32((aI+-97)&255) {
		goto c
	}
	goto aD
b8:
	if uint32(aM) < 71 {
		goto aB
	}
	if uint32((aM+-103)&255) < 250 {
		goto e
	}
	goto aB
b6:
	if 2147483646 <= dA {
		goto b4
	}
	dB = 2
	goto b7
bc:
	f = aO
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	if dG == 92 {
		goto cO
	}
	if dG != 34 {
		f = ab
		goto u
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b9
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = b9 + dH ^ -1 + fI
	if aP == b9 {
		goto cP
	}
	if aP == 0 {
		goto cQ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, fJ, dH, aP)
cQ:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fK + aP
cP:
	m.StepsLeft = b
	return 263
cR:
	aO = ad
	b8 = 1
	goto ai
cO:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fL != 117 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 68 < uint32(p) {
		goto cS
	}
	if 57 < uint32(p) {
		goto cT
	}
	if uint32(p) < 48 {
		goto a
	}
	if p != 48 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 57 < uint32(y) {
		goto cU
	}
	if uint32(y) < 48 {
		goto a
	}
	if y == 48 {
		goto cV
	}
	if 56 <= uint32(y) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(aQ) {
		goto cW
	}
	if 10 <= uint32((aQ+-48)&255) {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 5
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(aR) {
		goto cX
	}
	if 10 <= uint32((aR+-48)&255) {
		goto a
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 6
	m.StepsLeft = b - 1
	dK = Fn5872(m, l0, 3, 1)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = 5 + dL ^ -1 + fR
	if aU == 0 {
		goto cY
	}
	if aU == 0 {
		goto cZ
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, fS, dL, aU)
cZ:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fT + aU
cY:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dM + dN
	fU = int32(uint32(dK)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(fU)
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dO + dN
	fV = dK&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(fV)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cb
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if fW == 0 {
		f = cb
		goto u
	}
	ad = cb
G:
	goto cR
aJ:
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = d6 + d7 ^ -1 + gg
	if a6 == d6 {
		goto c0
	}
	if a6 == 0 {
		goto c1
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gh, d7, a6)
c1:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gi + a6
c0:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	switch z + -110 {
	case 0:
		goto c2
	case 1, 2, 3, 5:
		goto aL
	case 4:
		goto c3
	case 6:
		goto c4
	default:
	}
	switch z + -98 {
	case 0:
		A = 8
		goto r
	case 1, 2, 3:
		goto aL
	case 4:
		goto c5
	default:
	}
	if z == 34 {
		goto aM
	}
	if z == 47 {
		goto aM
	}
	if z == 92 {
		A = z
		goto r
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	m.StepsLeft = b
	return 266
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto aJ
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 6
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if f4 != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 7
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if f5 != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 8
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if f6&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 9
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if uint32(cf) < 67 {
		goto a
	}
	if uint32(cf) < 71 {
		goto c6
	}
	if uint32((cf+-103)&255) < 252 {
		goto a
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 10
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if 64 < uint32(a1) {
		goto c7
	}
	if uint32((a1+-58)&255) < 246 {
		goto a
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 11
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if 64 < uint32(a2) {
		goto c8
	}
	if uint32((a2+-58)&255) < 246 {
		goto a
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 12
	m.StepsLeft = b - 1
	dV = Fn5872(m, l0, 4, 1)
	a = m.M
	b = m.StepsLeft
	dW = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = f7 - 7
	ci = dW
	ck = dW
	cg = ch
	a3 = ci
	cj = ck
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 16 == a3 {
		goto da
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	dX = ac + -48
	if uint32(dX&255) <= 9 {
		cl = dX
		goto aP
	}
	if 5 < uint32((ac+-65)&255) {
		goto db
	}
	cl = ac + -55
aP:
	ch = cg + -1
	ci = a3 + 4
	ck = int32(int64(cl<<(uint(a3)%32)) | int64(cj))
	cg = ch
	a3 = ci
	cj = ck
	goto c9
dc:
	if uint32(aZ) < 71 {
		goto V
	}
	if 6 <= uint32((aZ+-97)&255) {
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 6
	m.StepsLeft = b - 1
	cc = Fn5872(m, l0, 4, 1)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 5 + dP ^ -1 + fX
	if a0 == 0 {
		goto dd
	}
	if a0 == 0 {
		goto de
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, fY, dP, a0)
de:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fZ + a0
dd:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dQ + cd
	f0 = int32(uint32(cc)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(f0)
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dR + cd
	dS = 63
	dT = 128
	f1 = int32(uint32(cc)>>6)&dS | dT
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(f1)
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dU + cd
	f2 = cc&dS | dT
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(f2)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ce
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f3 == 0 {
		f = ce
		goto u
	}
	ad = ce
	goto G
df:
	if uint32(aY) < 71 {
		goto W
	}
	if 6 <= uint32((aY+-97)&255) {
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(aZ) {
		goto dc
	}
	if 10 <= uint32((aZ+-48)&255) {
		goto a
	}
	goto V
dg:
	if uint32(aW) < 71 {
		goto X
	}
	if 6 <= uint32((aW+-97)&255) {
		goto a
	}
	goto X
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(aX) {
		goto dh
	}
	if 10 <= uint32((aX+-48)&255) {
		goto a
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(aY) {
		goto df
	}
	if 10 <= uint32((aY+-48)&255) {
		goto a
	}
	goto W
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 64 < uint32(O) {
		goto di
	}
	if uint32(O) < 48 {
		goto a
	}
	if uint32(O) < 56 {
		goto q
	}
	if 58 <= uint32(O) {
		goto a
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(aW) {
		goto dg
	}
	if 10 <= uint32((aW+-48)&255) {
		goto a
	}
	goto X
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 64 < uint32(aV) {
		goto dj
	}
	if 10 <= uint32((aV+-48)&255) {
		goto a
	}
	goto q
cX:
	if uint32(aR) < 71 {
		goto aK
	}
	if 6 <= uint32((aR+-97)&255) {
		goto a
	}
	goto aK
dk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 5
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(aS) {
		goto dl
	}
	if 10 <= uint32((aS+-48)&255) {
		goto a
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 6
	m.StepsLeft = b - 1
	fM = Fn5872(m, l0, 2, 1)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = 5 + dI ^ -1 + fN
	if aT == 0 {
		goto dm
	}
	if aT == 0 {
		goto dn
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, fO, dI, aT)
dn:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fP + aT
dm:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(fM)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ca
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if fQ == 0 {
		f = ca
		goto u
	}
	ad = ca
	goto G
do:
	if 6 <= uint32((y+-97)&255) {
		goto a
	}
	goto q
cW:
	if uint32(aQ) < 71 {
		goto z
	}
	if 6 <= uint32((aQ+-97)&255) {
		goto a
	}
	goto z
cV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(N) {
		goto dp
	}
	if uint32(N) < 48 {
		goto a
	}
	if uint32(N) < 56 {
		goto dk
	}
	if 58 <= uint32(N) {
		goto a
	}
	goto z
cU:
	if 70 < uint32(y) {
		goto do
	}
	if uint32(y) < 65 {
		goto a
	}
	goto q
cS:
	if 99 < uint32(p) {
		goto dq
	}
	if 230 <= uint32((p+-97)&255) {
		goto a
	}
	goto F
cT:
	if uint32(p) < 65 {
		goto a
	}
	if p != 68 {
		goto F
	}
	goto aR
dq:
	if p == 100 {
		goto aR
	}
	if uint32(p) < 103 {
		goto F
	}
	goto a
dp:
	if uint32(N) < 71 {
		goto z
	}
	if 6 <= uint32((N+-97)&255) {
		goto a
	}
	goto z
dl:
	if uint32(aS) < 71 {
		goto aT
	}
	if 6 <= uint32((aS+-97)&255) {
		goto a
	}
	goto aT
dj:
	if uint32(aV) < 71 {
		goto q
	}
	if 6 <= uint32((aV+-97)&255) {
		goto a
	}
	goto q
di:
	if uint32(O) < 67 {
		goto aS
	}
	if 2 <= uint32((O+-97)&255) {
		goto a
	}
	goto aS
dh:
	if uint32(aX) < 71 {
		goto aQ
	}
	if 6 <= uint32((aX+-97)&255) {
		goto a
	}
	goto aQ
c7:
	if uint32(a1) < 71 {
		goto aN
	}
	if uint32((a1+-103)&255) < 250 {
		goto a
	}
	goto aN
c8:
	if uint32(a2) < 71 {
		goto aO
	}
	if uint32((a2+-103)&255) < 250 {
		goto a
	}
	goto aO
da:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = 11 + dZ ^ -1 + f8
	if a4 == 0 {
		goto dr
	}
	if a4 == 0 {
		goto ds
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, f9, dZ, a4)
ds:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ga + a4
dr:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d0 + a5
	d1 = cj<<10&1047552 | dV&1023
	d2 = d1 + 65536
	gb = int32(uint32(d2)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(gb)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d3 + a5
	cm = 63
	cn = 128
	gc = int32(uint32(d2)>>12)&cm | cn
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(gc)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d4 + a5
	gd = int32(uint32(d1)>>6)&cm | cn
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(gd)
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d5 + a5
	ge = dV&cm | cn
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(ge)
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = co
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gf == 0 {
		f = co
		goto u
	}
	ad = co
	goto G
db:
	if uint32((ac+-97)&255) < 6 {
		goto dt
	}
	dY = -1
du:
	cl = dY
	goto aP
dt:
	dY = ac + -87
	goto du
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d8 + d9
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(A)
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = gk + d9
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gl == 0 {
		f = a7
		goto u
	}
	ad = a7
	goto G
aM:
	A = z
	goto r
c5:
	A = 12
	goto r
c4:
	A = 9
	goto r
c3:
	A = 13
	goto r
c2:
	A = 10
	goto r
A:
	aO = ag
	b8 = 0
	goto ai
dv:
	ag = bx
	goto A
aU:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = eJ + eK ^ -1 + g8
	if bw == eJ {
		goto dw
	}
	if bw == 0 {
		goto dx
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, g9, eK, bw)
dx:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ha + bw
dw:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	switch C + -110 {
	case 0:
		goto dy
	case 1, 2, 3, 5:
		goto aV
	case 4:
		goto dz
	case 6:
		goto dA
	default:
	}
	switch C + -98 {
	case 0:
		D = 8
		goto s
	case 1, 2, 3:
		goto aV
	case 4:
		goto dB
	default:
	}
	if C == 34 {
		goto aW
	}
	if C == 47 {
		goto aW
	}
	if C == 92 {
		D = C
		goto s
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 4
	m.StepsLeft = b
	return 266
j:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g0 == 0 {
		e = w
		goto f
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = eD + eE ^ -1 + g1
	if bv == eD {
		goto dC
	}
	if bv == 0 {
		goto dD
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, g2, eE, bv)
dD:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g3 + bv
dC:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	if g4&32 == 0 {
		goto dE
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eF + cJ
	g5 = 239
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(g5)
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eG + cJ
	g6 = 191
	*(*uint8)(unsafe.Add(a, uint32(eG))) = uint8(g6)
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eH + cJ
	g7 = 189
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(g7)
dE:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eI
	e = eI
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu
	w = bu
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	goto aU
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 6
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if gO != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 7
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if gP != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 8
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gQ&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 9
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(cz) < 67 {
		goto b
	}
	if uint32(cz) < 71 {
		goto dF
	}
	if uint32((cz+-103)&255) < 252 {
		goto b
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 10
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(bp) {
		goto dG
	}
	if uint32((bp+-58)&255) < 246 {
		goto b
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 11
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if 64 < uint32(bq) {
		goto dH
	}
	if uint32((bq+-58)&255) < 246 {
		goto b
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 12
	m.StepsLeft = b - 1
	es = Fn5872(m, l0, 4, 1)
	a = m.M
	b = m.StepsLeft
	et = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = gR - 7
	cC = et
	cE = et
	cA = cB
	br = cC
	cD = cE
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 16 == br {
		goto dJ
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	eu = af + -48
	if uint32(eu&255) <= 9 {
		cF = eu
		goto aZ
	}
	if 5 < uint32((af+-65)&255) {
		goto dK
	}
	cF = af + -55
aZ:
	cB = cA + -1
	cC = br + 4
	cE = int32(int64(cF<<(uint(br)%32)) | int64(cD))
	cA = cB
	br = cC
	cD = cE
	goto dI
dL:
	if uint32(bn) < 71 {
		goto Z
	}
	if 6 <= uint32((bn+-97)&255) {
		goto b
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 6
	m.StepsLeft = b - 1
	cw = Fn5872(m, l0, 4, 1)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = 5 + em ^ -1 + gH
	if bo == 0 {
		goto dM
	}
	if bo == 0 {
		goto dN
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gI, em, bo)
dN:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gJ + bo
dM:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = en + cx
	gK = int32(uint32(cw)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(gK)
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eo + cx
	ep = 63
	eq = 128
	gL = int32(uint32(cw)>>6)&ep | eq
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(gL)
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = er + cx
	gM = cw&ep | eq
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(gM)
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cy
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gN != 0 {
		e = cy
		goto f
	}
	ag = cy
	goto A
dO:
	if uint32(bm) < 71 {
		goto aa
	}
	if 6 <= uint32((bm+-97)&255) {
		goto b
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 5
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bn) {
		goto dL
	}
	if 10 <= uint32((bn+-48)&255) {
		goto b
	}
	goto Z
dP:
	if uint32(bk) < 71 {
		goto ab
	}
	if 6 <= uint32((bk+-97)&255) {
		goto b
	}
	goto ab
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bl) {
		goto dQ
	}
	if 10 <= uint32((bl+-48)&255) {
		goto b
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bm) {
		goto dO
	}
	if 10 <= uint32((bm+-48)&255) {
		goto b
	}
	goto aa
a1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 64 < uint32(Q) {
		goto dR
	}
	if uint32(Q) < 48 {
		goto b
	}
	if uint32(Q) < 56 {
		goto t
	}
	if 58 <= uint32(Q) {
		goto b
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bk) {
		goto dP
	}
	if 10 <= uint32((bk+-48)&255) {
		goto b
	}
	goto ab
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 3
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 64 < uint32(bj) {
		goto dS
	}
	if 10 <= uint32((bj+-48)&255) {
		goto b
	}
	goto t
ac:
	el = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	e = el
	goto f
I:
	ek = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek
	gG = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	if -64 <= gG {
		bu = bi
		goto Y
	}
	cv = ek
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 6
	m.StepsLeft = b - 1
	ef = Fn5872(m, l0, 3, 1)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = 5 + eg ^ -1 + gA
	if bh == 0 {
		goto dT
	}
	if bh == 0 {
		goto dU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gB, eg, bh)
dU:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gC + bh
dT:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eh + ei
	gD = int32(uint32(ef)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(gD)
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ej + ei
	gE = ef&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(gE)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gF != 0 {
		e = cu
		goto f
	}
	ag = cu
	goto A
dV:
	if uint32(be) < 71 {
		goto ad
	}
	if 6 <= uint32((be+-97)&255) {
		goto b
	}
	goto ad
dW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 5
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bf) {
		goto dX
	}
	if 10 <= uint32((bf+-48)&255) {
		goto b
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 6
	m.StepsLeft = b - 1
	gv = Fn5872(m, l0, 2, 1)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = 5 + ed ^ -1 + gw
	if bg == 0 {
		goto dY
	}
	if bg == 0 {
		goto dZ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gx, ed, bg)
dZ:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gy + bg
dY:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ee + 1
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(gv)
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ct
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gz != 0 {
		e = ct
		goto f
	}
	ag = ct
	goto A
d0:
	if 6 <= uint32((B+-97)&255) {
		goto b
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(be) {
		goto dV
	}
	if 10 <= uint32((be+-48)&255) {
		goto b
	}
	goto ad
d1:
	if uint32(bb) < 71 {
		goto v
	}
	if 6 <= uint32((bb+-97)&255) {
		goto b
	}
	goto v
d2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(P) {
		goto d3
	}
	if uint32(P) < 48 {
		goto b
	}
	if uint32(P) < 56 {
		goto dW
	}
	if 58 <= uint32(P) {
		goto b
	}
	goto v
d4:
	if 70 < uint32(B) {
		goto d0
	}
	if uint32(B) < 65 {
		goto b
	}
	goto t
ae:
	ec = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = ec
	gu = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= gu {
		bu = bd
		goto Y
	}
	bi = bd
	ae = ec
	goto I
d5:
	bc = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((gt+112)&255) {
		w = bc
		goto j
	}
	bd = bc
	goto ae
d6:
	if cq&-32 != -96 {
		w = n
		goto j
	}
	bi = n
	ae = n
	goto I
d7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 68 < uint32(q) {
		goto d8
	}
	if 57 < uint32(q) {
		goto d9
	}
	if uint32(q) < 48 {
		goto b
	}
	if q != 48 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 57 < uint32(B) {
		goto d4
	}
	if uint32(B) < 48 {
		goto b
	}
	if B == 48 {
		goto d2
	}
	if 56 <= uint32(B) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bb) {
		goto d1
	}
	if 10 <= uint32((bb+-48)&255) {
		goto b
	}
	goto v
ea:
	ba = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	gs = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= gs {
		w = ba
		goto j
	}
	bd = ba
	goto ae
eb:
	if -96 <= cq {
		w = n
		goto j
	}
	bi = n
	ae = n
	goto I
ec:
	cs = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	gr = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= gr {
		w = cs
		goto j
	}
	cv = cs
	goto ac
a4:
	bu = e + 1
	goto Y
ed:
	if 194 <= uint32(k) {
		goto ec
	}
	goto a4
ee:
	cr = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gq == 117 {
		goto d7
	}
	goto aU
bd:
	if 239 < uint32(k) {
		goto ef
	}
	n = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if k == 224 {
		goto d6
	}
	if k == 237 {
		goto eb
	}
	if -64 <= cq {
		w = n
		goto j
	}
	bi = n
	ae = n
	goto I
aj:
	cv = e
	goto ac
be:
	if k == 92 {
		goto ee
	}
	if base.I32_extend8_s(k) <= -1 {
		goto ed
	}
	goto aj
ef:
	if k == 240 {
		goto d5
	}
	if uint32(k) < 244 {
		goto ea
	}
	if k != 244 {
		goto a4
	}
	a9 = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	gp = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= gp {
		w = a9
		goto j
	}
	bd = a9
	goto ae
d8:
	if 99 < uint32(q) {
		goto eg
	}
	if 230 <= uint32((q+-97)&255) {
		goto b
	}
	goto H
d9:
	if uint32(q) < 65 {
		goto b
	}
	if q != 68 {
		goto H
	}
	goto a1
eg:
	if q == 100 {
		goto a1
	}
	if uint32(q) < 103 {
		goto H
	}
	goto b
d3:
	if uint32(P) < 71 {
		goto v
	}
	if 6 <= uint32((P+-97)&255) {
		goto b
	}
	goto v
dX:
	if uint32(bf) < 71 {
		goto a3
	}
	if 6 <= uint32((bf+-97)&255) {
		goto b
	}
	goto a3
dS:
	if uint32(bj) < 71 {
		goto t
	}
	if 6 <= uint32((bj+-97)&255) {
		goto b
	}
	goto t
dR:
	if uint32(Q) < 67 {
		goto a2
	}
	if 2 <= uint32((Q+-97)&255) {
		goto b
	}
	goto a2
dQ:
	if uint32(bl) < 71 {
		goto a0
	}
	if 6 <= uint32((bl+-97)&255) {
		goto b
	}
	goto a0
dG:
	if uint32(bp) < 71 {
		goto aX
	}
	if uint32((bp+-103)&255) < 250 {
		goto b
	}
	goto aX
dH:
	if uint32(bq) < 71 {
		goto aY
	}
	if uint32((bq+-103)&255) < 250 {
		goto b
	}
	goto aY
dJ:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = 11 + ew ^ -1 + gS
	if bs == 0 {
		goto eh
	}
	if bs == 0 {
		goto ei
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	base.MemoryCopy(m, gT, ew, bs)
ei:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gU + bs
eh:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ex + bt
	ey = cD<<10&1047552 | es&1023
	ez = ey + 65536
	gV = int32(uint32(ez)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(gV)
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eA + bt
	cG = 63
	cH = 128
	gW = int32(uint32(ez)>>12)&cG | cH
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(gW)
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eB + bt
	gX = int32(uint32(ey)>>6)&cG | cH
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(gX)
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eC + bt
	gY = es&cG | cH
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(gY)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cI
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if gZ != 0 {
		e = cI
		goto f
	}
	ag = cI
	goto A
dK:
	if uint32((af+-97)&255) < 6 {
		goto ej
	}
	ev = -1
ek:
	cF = ev
	goto aZ
ej:
	ev = af + -87
	goto ek
s:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eL + eM
	*(*uint8)(unsafe.Add(a, uint32(eL))) = uint8(D)
	hc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = hc + eM
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if hd != 0 {
		e = bx
		goto f
	}
	goto dv
aW:
	D = C
	goto s
dB:
	D = 12
	goto s
dA:
	D = 9
	goto s
dz:
	D = 13
	goto s
dy:
	D = 10
	goto s
}
func Fn6221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, fN, c, fO, fP, fQ, fR, bY, fS, fT, fU, fV, fW, fX, bZ, fY int32
	var fZ, f0, f1, f2, f3, f4, aR, f5, f6, f7, f8, f9, ga, D, gb, gc int32
	var b0, gd, ge, gf, gg, gh, gi, gj, gk, ay, gl, gm, E, gn, gp, gq int32
	var b1, gr, b2, gs, b3, aS, aT, b4, o, g, az, b5, v, gt, gu, gv int32
	var gw, gx, gy, gz, gA, F, gB, b6, aU, gC, b7, aV, gD, b8, aW, gE int32
	var b9, aX, gF, ca, aY, gG, cb, cc, gH, aZ, cd, gI, ce, cf, aK, gJ int32
	var a0, gK, gL, cg, ch, ci, gM, gN, cj, gO, G, gP, ck, cl, cm, gQ int32
	var cn, gR, aA, gS, co, gT, gU, gV, gW, gX, gY, a1, gZ, g0, g1, g2 int32
	var g3, g4, H, g5, g6, cp, g7, g8, g9, ha, I, a2, a3, cq, p, h int32
	var aB, cr, w, hb, hc, hd, he, hf, hg, hh, hi, J, hj, cs, a4, hk int32
	var ct, a5, hl, cu, a6, hm, cv, a7, hn, cw, a8, ho, cx, cy, hp, a9 int32
	var cz, hq, cA, cB, aL, hr, ba, hs, ht, cC, cD, cE, hu, hv, cF, hw int32
	var K, hx, cG, cH, hy, cI, hz, e, hA, bb, hB, hC, bc, bd, q, i int32
	var aC, cJ, x, hD, hE, hF, hG, hH, hI, hJ, hK, L, hL, cK, be, hM int32
	var cL, bf, hN, cM, bg, hO, cN, bh, hP, cO, bi, hQ, cP, cQ, hR, bj int32
	var cR, hS, cS, cT, aM, hT, bk, hU, hV, cU, cV, cW, hW, hX, cX, hY int32
	var N, hZ, bl, cY, h0, cZ, h1, h2, h3, c0, h4, bm, bn, c1, r, j int32
	var aD, c2, y, h5, h6, h7, h8, h9, ia, ib, ic, O, id, c3, bo, ie int32
	var c4, bp, ig, c5, bq, ih, c6, br, ii, c7, bs, ij, c8, c9, ik, bt int32
	var da, il, db, dc, aN, im, bu, in, io, dd, de, df, ip, iq, dg, ir int32
	var P, is, bv, dh, it, di, iu, iv, iw, dj, ix, iy, iz, iA, iB, iC int32
	var aE, iD, iE, iF, iG, iH, iI, iJ, bw, iK, iL, iM, iN, iO, iP, iQ int32
	var bx, iR, iS, iT, iU, iV, iW, iX, by, iY, iZ, i0, i1, i2, i3, k int32
	var i4, i5, Q, i6, i7, i8, dk, i9, dl, ja, dm, jb, R, jc, jd, je int32
	var dn, jf, do, jg, jh, S, ji, jj, jk, dp, jl, dq, jm, dr, jn, T int32
	var jo, jp, jq, ds, jr, dt, js, jt, U, ju, jv, jw, du, jx, dv, jy int32
	var jz, V, jA, jB, jC, dw, jD, dx, jE, dy, jF, jG, jH, jI, dz, bz int32
	var bA, dA, s, l, aF, dB, z, jJ, jK, jL, jM, jN, jO, jP, jQ, W int32
	var jR, dC, bB, jS, dD, bC, jT, dE, bD, jU, dF, bE, jV, dG, bF, jW int32
	var dH, dI, jX, bG, dJ, jY, dK, dL, aO, jZ, bH, j0, j1, dM, dN, dO int32
	var j2, j3, dP, j4, X, j5, dQ, dR, j6, dS, j7, B, j8, dT, j9, ka int32
	var kb, kc, kd, ke, kf, f, kg, kh, ki, Y, kj, kk, kl, dU, km, dV int32
	var kn, ko, Z, kp, kq, kr, dW, ks, dX, kt, ku, aa, kv, kw, kx, dY int32
	var ky, dZ, kz, kA, ab, kB, kC, kD, d0, kE, d1, kF, kG, ac, kH, kI int32
	var kJ, d2, kK, d3, kL, kM, ad, kN, kO, kP, d4, kQ, d5, kR, d6, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, bI, k1, k2, k3, k4, k5, k6, d int32
	var k7, k8, k9, ae, la, lb, lc, d7, ld, d8, le, lf, af, lg, lh, li int32
	var d9, lj, ea, lk, eb, ll, ag, lm, ln, lo, ec, lp, ed, lq, lr, ah int32
	var ls, lt, lu, ee, lv, ef, lw, eg, lx, ai, ly, lz, lA, eh, lB, ei int32
	var lC, lD, aj, lE, lF, lG, ej, lH, ek, lI, lJ, ak, lK, lL, lM, el int32
	var lN, em, lO, lP, al, lQ, lR, lS, en, lT, eo, lU, lV, am, lW, lX int32
	var lY, ep, lZ, eq, l2, l3, an, l4, l5, l6, er, l7, es, l8, et, l9 int32
	var ma, mb, mc, eu, md, me, mf, mg, ev, bJ, bK, ew, t, n, aG, ex int32
	var A, mh, mi, mj, mk, ml, mm, mn, mo, ao, mp, ey, bL, mq, ez, bM int32
	var mr, eA, bN, ms, eB, bO, mt, eC, bP, mu, eD, eE, mv, bQ, eF, mw int32
	var eG, eH, aP, mx, bR, my, mz, eI, eJ, eK, mA, mB, eL, mC, ap, mD int32
	var eM, eN, mE, eO, mF, C, mG, eP, mH, mI, mJ, mK, mL, mM, mN, u int32
	var mO, mP, eQ, mQ, aq, mR, mS, mT, eR, mU, eS, mV, mW, ar, mX, mY int32
	var mZ, eT, m0, eU, m1, eV, m2, as, m3, m4, m5, eW, m6, eX, m7, m8 int32
	var at, m9, na, nb, eY, nc, eZ, nd, e0, ne, nf, ng, nh, e1, ni, nj int32
	var nk, nl, nm, nn, no, np, nq, aH, nr, ns, e2, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, aI, nC, nD, e3, nE, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, bS, nN, nO, nP, nQ, nR, nS, au, nT, nU, nV, av, nW, nX, nY int32
	var e4, nZ, e5, n0, e6, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, bT int32
	var ob, oc, od, oe, of, og, oh, aQ, oi, oj, ok, ol, om, on, bU, oo int32
	var op, oq, or, os, ot, bV, ou, ov, ow, ox, oy, oz, aJ, oA, oB, e7 int32
	var oC, oD, oE, oF, oG, bW, oH, aw, oI, oJ, oK, oL, oM, ax, oN, oO int32
	var oP, oQ, oR, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, oS, oT, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, oU int64
	var oV, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gf, gp, g9, i7, jd, jj, jp, jv, jB, jH, kk, kq, kw, kC, kI, kO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kU, lb, lh, ln, lt, lz, lF, lL, lR, lX, l5, mb, mf, mS, mY, m4
	_, _, _, _, _, _, _, _ = na, ng, nk, nv, nG, nX, n3, oE
	bX = 0
	fN = m.G0
	c = fN - 1072
	m.G0 = c
	base.MemoryCopy(m, int32(11255464), int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[22])) = 2985
	*(*int32)(unsafe.Add(a, _consts[23])) = 2986
	*(*int32)(unsafe.Add(a, _consts[24])) = 2987
	*(*int32)(unsafe.Add(a, _consts[25])) = 32
	*(*int32)(unsafe.Add(a, _consts[26])) = bX
	fO = *(*int32)(unsafe.Add(a, _consts[27]))
	base.MemoryFill(m, c+728, bX, int32(328))
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, 8451803, 19, 1)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = fQ
	m.StepsLeft = b - 1
	fS = Fn3526(m, c+728, fO, bY)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = fS
	fU = 0
	base.MemoryFill(m, c+728, fU, int32(328))
	fV = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fW = m.T0[fV].(func(*base.Module, int32, int32, int32) int32)(m, 8452967, 10, 1)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10378032
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = fW
	bZ = 0
	m.StepsLeft = b - 1
	fY = Fn3526(m, c+728, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = fY
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[30]))
	base.MemoryFill(m, c+728, f0, int32(328))
	f2 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	f3 = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, 8437108, 9, 1)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = f3
	m.StepsLeft = b - 1
	aR = Fn3530(m, c+728)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = f1
	m.StepsLeft = b - 1
	Fn3528(m, aR, 1, c+448)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = aR
	base.MemoryFill(m, c+728, f7, int32(328))
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, 8410535, 26, 1)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10378128
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = f9
	m.StepsLeft = b - 1
	D = Fn3526(m, c+728, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = aR
	m.StepsLeft = b - 1
	Fn3528(m, D, 1, c+432)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	e9 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = e9
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = b0
	gd = *(*int32)(unsafe.Add(a, _consts[4]))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = e9
	m.StepsLeft = b - 1
	gf = Fn3541(m, D, ge, c+1056, 1, b0, c+424)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	*(*int32)(unsafe.Add(a, uint32(D)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(D)+236)) = 11255464
	base.MemoryFill(m, c+728, gh, int32(328))
	gi = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	gj = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, 8452884, 18, 1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10379328
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gj
	m.StepsLeft = b - 1
	ay = Fn3526(m, c+728, D, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 2048
	gm = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	E = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, 8533100, 13, 1)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	fa = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = fa
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fa
	m.StepsLeft = b - 1
	gp = Fn3553(m, ay, E, c+1056, 1, 0, c+416)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if b1&64 != 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(E)))
	b2 = gr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto c
	}
	if b1&128 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn7239(m, E)
	a = m.M
	b = m.StepsLeft
c:
	b3 = ay + 40
	aS = 8507477
	aT = 10
	b4 = 0
	o = 5381
	g = b4
	az = b4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = aT + az
	if uint32(b5) < 8 {
		goto av
	}
	v = 33
	gt = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	gu = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	gv = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	gz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	gA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	o = (((((((o*v+gt)*v+gu)*v+gv)*v+gw)*v+gx)*v+gy)*v+gz)*v + gA
	g = g + 8
	az = az + -8
	goto au
a:
	m.StepsLeft = b
	return 0
at:
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto c
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = 0
	gM = *(*int32)(unsafe.Add(a, _consts[4]))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+312))
	cj = 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	m.StepsLeft = b - 1
	G = Fn222(m, ch+32, gN, cj, base.B2i32(gO != cj), ci, ci)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+328))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = cl
	cm = 6
	gQ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if gQ&64 != 0 {
		goto ax
	}
	cn = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = cn
	gR = *(*int32)(unsafe.Add(a, uint32(ck)+316))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = gR
	m.StepsLeft = b - 1
	aA = Fn5420(m, 96)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 313532612608
	*(*int64)(unsafe.Add(a, uint32(aA))) = 644245094401
	base.MemoryCopy(m, aA+16, int32(8419083), int32(73))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+89)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = aA
	gT = *(*int32)(unsafe.Add(a, _consts[4]))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+108))
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gU
	*(*int32)(unsafe.Add(a, _consts[41])) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(ay)+236)) = 11255464
	base.MemoryFill(m, c+728, co, int32(328))
	gV = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, 8438665, 19, 1)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10379680
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = gW
	gY = 0
	m.StepsLeft = b - 1
	a1 = Fn3526(m, c+728, gY, 536870944)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(a1)+236)) = 11255464
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, g0, int32(328))
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	g3 = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, 8441675, 19, 1)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380064
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = g3
	m.StepsLeft = b - 1
	H = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = g1
	m.StepsLeft = b - 1
	Fn3528(m, H, 1, c+400)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	fb = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fb
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = cp
	g7 = *(*int32)(unsafe.Add(a, _consts[4]))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = fb
	m.StepsLeft = b - 1
	g9 = Fn3541(m, H, g8, c+1056, 1, cp, c+392)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	I = H + 40
	a2 = 8415436
	a3 = 8
	cq = 0
	p = 5381
	h = cq
	aB = cq
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = a3 + aB
	if uint32(cr) < 8 {
		goto aA
	}
	w = 33
	hb = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))))
	hc = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
	hd = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))))
	he = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))))
	hf = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	hg = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
	hh = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
	hi = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))))
	p = (((((((p*w+hb)*w+hc)*w+hd)*w+he)*w+hf)*w+hg)*w+hh)*w + hi
	h = h + 8
	aB = aB + -8
	goto az
av:
	F = aS - az
	switch b5 {
	default:
		aZ = o
	case 1:
		goto aB
	case 2:
		ca = o
		aY = F
		goto J
	case 3:
		goto aC
	case 4:
		b8 = o
		aW = F
		goto K
	case 5:
		goto aD
	case 6:
		b6 = o
		aU = F
		goto L
	case 7:
		goto aE
	}
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ce = cd + (gI|aZ)<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cf != -1 {
		goto aH
	}
	cg = 0
aI:
	goto aw
M:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	aZ = cb*33 + gH
	goto aF
J:
	gG = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cb = ca*33 + gG
	cc = aY + 1
	goto M
N:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	ca = b9*33 + gF
	aY = aX + 1
	goto J
K:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	b9 = b8*33 + gE
	aX = aW + 1
	goto N
O:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	b8 = b7*33 + gD
	aW = aV + 1
	goto K
L:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	b7 = b6*33 + gC
	aV = aU + 1
	goto O
aE:
	gB = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	b6 = o*33 + gB
	aU = aS - az + 1
	goto L
aB:
	cb = o
	cc = F
	goto M
aC:
	b9 = o
	aX = F
	goto N
aD:
	b7 = o
	aV = F
	goto O
aH:
	aK = cd + cf
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if gJ != aZ|-2147483648 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if a0 == 0 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if gK != aT {
		goto d
	}
	m.StepsLeft = b - 1
	gL = Fn7207(m, a0+16, aS, aT)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		cg = aK
		goto aI
	}
d:
	ce = aK + 12
	goto aG
ax:
	cn = cm
	goto ay
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = 0
	hu = *(*int32)(unsafe.Add(a, _consts[4]))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+312))
	cF = 2
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	m.StepsLeft = b - 1
	K = Fn222(m, cD+32, hv, cF, base.B2i32(hw != cF), cE, cE)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+328))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = cH
	hy = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if hy&64 != 0 {
		goto aK
	}
	cI = 262
aL:
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = cI
	hz = *(*int32)(unsafe.Add(a, uint32(cG)+316))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = hz
	m.StepsLeft = b - 1
	e = Fn5420(m, 64)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	base.MemoryCopy(m, e+16, int32(8512023), int32(42))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = e
	hB = *(*int32)(unsafe.Add(a, _consts[4]))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+108))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = hC
	bc = 8393411
	bd = 7
	q = 5381
	i = bb
	aC = bb
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = bd + aC
	if uint32(cJ) < 8 {
		goto aN
	}
	x = 33
	hD = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))))
	hE = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))))
	hF = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))))
	hG = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
	hH = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))))
	hI = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))))
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))))
	hK = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))))
	q = (((((((q*x+hD)*x+hE)*x+hF)*x+hG)*x+hH)*x+hI)*x+hJ)*x + hK
	i = i + 8
	aC = aC + -8
	goto aM
aA:
	J = a2 - aB
	switch cr {
	default:
		a9 = p
	case 1:
		goto aO
	case 2:
		cw = p
		a8 = J
		goto P
	case 3:
		goto aP
	case 4:
		cu = p
		a6 = J
		goto Q
	case 5:
		goto aQ
	case 6:
		cs = p
		a4 = J
		goto R
	case 7:
		goto aR
	}
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cA = cz + (hq|a9)<<2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB != -1 {
		goto aU
	}
	cC = 0
aV:
	goto aJ
S:
	hp = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	a9 = cx*33 + hp
	goto aS
P:
	ho = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	cx = cw*33 + ho
	cy = a8 + 1
	goto S
T:
	hn = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	cw = cv*33 + hn
	a8 = a7 + 1
	goto P
Q:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	cv = cu*33 + hm
	a7 = a6 + 1
	goto T
U:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	cu = ct*33 + hl
	a6 = a5 + 1
	goto Q
R:
	hk = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ct = cs*33 + hk
	a5 = a4 + 1
	goto U
aR:
	hj = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))))
	cs = p*33 + hj
	a4 = a2 - aB + 1
	goto R
aO:
	cx = p
	cy = J
	goto S
aP:
	cv = p
	a7 = J
	goto T
aQ:
	ct = p
	a5 = J
	goto U
aU:
	aL = cz + cB
	hr = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if hr != a9|-2147483648 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if ba == 0 {
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if hs != a3 {
		goto e
	}
	m.StepsLeft = b - 1
	ht = Fn7207(m, ba+16, a2, a3)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		cC = aL
		goto aV
	}
e:
	cA = aL + 12
	goto aT
aK:
	cI = 6
	goto aL
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = 0
	hW = *(*int32)(unsafe.Add(a, _consts[4]))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+312))
	cX = 2
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	m.StepsLeft = b - 1
	N = Fn222(m, cV+32, hX, cX, base.B2i32(hY != cX), cW, cW)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+328))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = cY
	h0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if h0&64 != 0 {
		goto aX
	}
	cZ = 262
aY:
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = cZ
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)+316))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = h1
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = e
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if h2&64 != 0 {
		c0 = 6
		goto aZ
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h3 + 1
	c0 = 262
aZ:
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = c0
	h4 = *(*int32)(unsafe.Add(a, uint32(bl)+108))
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = h4
	bm = 8489397
	bn = 10
	c1 = 0
	r = 5381
	j = c1
	aD = c1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = bn + aD
	if uint32(c2) < 8 {
		goto a1
	}
	y = 33
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))))
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))))
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))))
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))))
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))))
	ia = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))))
	ib = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[65]))))
	ic = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	r = (((((((r*y+h5)*y+h6)*y+h7)*y+h8)*y+h9)*y+ia)*y+ib)*y + ic
	j = j + 8
	aD = aD + -8
	goto a0
aN:
	L = bc - aC
	switch cJ {
	default:
		bj = q
	case 1:
		goto a2
	case 2:
		cO = q
		bi = L
		goto V
	case 3:
		goto a3
	case 4:
		cM = q
		bg = L
		goto W
	case 5:
		goto a4
	case 6:
		cK = q
		be = L
		goto X
	case 7:
		goto a5
	}
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cS = cR + (hS|bj)<<2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != -1 {
		goto a8
	}
	cU = 0
a9:
	goto aW
Y:
	hR = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	bj = cP*33 + hR
	goto a6
V:
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	cP = cO*33 + hQ
	cQ = bi + 1
	goto Y
Z:
	hP = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	cO = cN*33 + hP
	bi = bh + 1
	goto V
W:
	hO = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	cN = cM*33 + hO
	bh = bg + 1
	goto Z
aa:
	hN = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	cM = cL*33 + hN
	bg = bf + 1
	goto W
X:
	hM = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	cL = cK*33 + hM
	bf = be + 1
	goto aa
a5:
	hL = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))))
	cK = q*33 + hL
	be = bc - aC + 1
	goto X
a2:
	cP = q
	cQ = L
	goto Y
a3:
	cN = q
	bh = L
	goto Z
a4:
	cL = q
	bf = L
	goto aa
a8:
	aM = cR + cT
	hT = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if hT != bj|-2147483648 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if bk == 0 {
		goto f
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if hU != bd {
		goto f
	}
	m.StepsLeft = b - 1
	hV = Fn7207(m, bk+16, bc, bd)
	a = m.M
	b = m.StepsLeft
	if hV == 0 {
		cU = aM
		goto a9
	}
f:
	cS = aM + 12
	goto a7
aX:
	cZ = 6
	goto aY
ba:
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = 0
	ip = *(*int32)(unsafe.Add(a, _consts[4]))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+312))
	dg = 2
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	m.StepsLeft = b - 1
	P = Fn222(m, de+32, iq, dg, base.B2i32(ir != dg), df, df)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+328))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = dh
	it = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if it&64 != 0 {
		goto bb
	}
	di = 262
bc:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = di
	iu = *(*int32)(unsafe.Add(a, uint32(bv)+316))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = iu
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = e
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if iv&64 != 0 {
		dj = cm
		goto bd
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = iw + 1
	dj = 262
bd:
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = dj
	ix = *(*int32)(unsafe.Add(a, uint32(bv)+108))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = ix
	iy = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = H
	*(*int32)(unsafe.Add(a, uint32(H)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(H)+236)) = 11255464
	iz = *(*int32)(unsafe.Add(a, _consts[30]))
	base.MemoryFill(m, c+728, iy, int32(328))
	iA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	iB = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, 8484309, 14, 1)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380832
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iB
	m.StepsLeft = b - 1
	aE = Fn3526(m, c+728, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = iz
	m.StepsLeft = b - 1
	Fn3528(m, aE, 1, c+384)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aE)+236)) = 11255464
	base.MemoryFill(m, c+728, iF, int32(328))
	iG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	iH = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, 8484392, 19, 1)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10380944
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iH
	iJ = 0
	m.StepsLeft = b - 1
	bw = Fn3526(m, c+728, aE, iJ)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bw)+236)) = 11255464
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[68]))
	base.MemoryFill(m, c+728, iL, int32(328))
	iN = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, 8484324, 19, 1)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381040
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iO
	iQ = 0
	m.StepsLeft = b - 1
	bx = Fn3526(m, c+728, iM, iQ)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bx)+236)) = 11255464
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[68]))
	base.MemoryFill(m, c+728, iS, int32(328))
	iU = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	iV = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, 8484282, 26, 1)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381104
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = iV
	iX = 0
	m.StepsLeft = b - 1
	by = Fn3526(m, c+728, iT, iX)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = by
	*(*int32)(unsafe.Add(a, uint32(by)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(by)+236)) = 11255464
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[32]))
	base.MemoryFill(m, c+728, iZ, int32(328))
	i1 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	i2 = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, 8496543, 16, 1)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381168
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = i2
	m.StepsLeft = b - 1
	k = Fn3526(m, c+728, i0, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	i5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Q = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 8533779, 9, 1)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	fc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = fc
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fc
	m.StepsLeft = b - 1
	i7 = Fn3553(m, k, Q, c+1056, 1, 0, c+376)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if dk&64 != 0 {
		goto g
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	dl = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto g
	}
	if dk&128 == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn7239(m, Q)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = dm
	jb = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	R = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, dm)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = fd
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = fd
	m.StepsLeft = b - 1
	jd = Fn3553(m, k, R, c+712, 1, 0, c+368)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dn&64 != 0 {
		goto h
	}
	jf = *(*int32)(unsafe.Add(a, uint32(R)))
	do = jf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto h
	}
	if dn&128 == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn7239(m, R)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 2
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	S = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fe = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = fe
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fe
	m.StepsLeft = b - 1
	jj = Fn3553(m, k, S, c+696, 1, 0, c+360)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if dp&64 != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(S)))
	dq = jl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dq
	if dq != 0 {
		goto i
	}
	if dp&128 == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn7239(m, S)
	a = m.M
	b = m.StepsLeft
i:
	dr = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = dr
	jn = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	T = m.T0[jn].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ff = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = ff
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = ff
	m.StepsLeft = b - 1
	jp = Fn3553(m, k, T, c+680, 1, 0, c+352)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ds&64 != 0 {
		goto j
	}
	jr = *(*int32)(unsafe.Add(a, uint32(T)))
	dt = jr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto j
	}
	if ds&128 == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn7239(m, T)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 64
	jt = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	U = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, 8521994, 11, 1)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fg
	m.StepsLeft = b - 1
	jv = Fn3553(m, k, U, c+664, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if du&64 != 0 {
		goto k
	}
	jx = *(*int32)(unsafe.Add(a, uint32(U)))
	dv = jx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dv
	if dv != 0 {
		goto k
	}
	if du&128 == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn7239(m, U)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 32
	jz = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	V = m.T0[jz].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	fh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = fh
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fh
	m.StepsLeft = b - 1
	jB = Fn3553(m, k, V, c+648, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if dw&64 != 0 {
		goto l
	}
	jD = *(*int32)(unsafe.Add(a, uint32(V)))
	dx = jD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dx
	if dx != 0 {
		goto l
	}
	if dw&128 == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn7239(m, V)
	a = m.M
	b = m.StepsLeft
l:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = dy
	fi = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fi
	jF = *(*int32)(unsafe.Add(a, _consts[4]))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = fi
	m.StepsLeft = b - 1
	jH = Fn3541(m, k, jG, c+584, 1, dy, c+328)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	dz = k + 40
	bz = 8488799
	bA = 13
	dA = 0
	s = 5381
	l = dA
	aF = dA
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = bA + aF
	if uint32(dB) < 8 {
		goto bl
	}
	z = 33
	jJ = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))))
	jK = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[73]))))
	jL = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))))
	jM = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[75]))))
	jN = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[76]))))
	jO = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[77]))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))))
	s = (((((((s*z+jJ)*z+jK)*z+jL)*z+jM)*z+jN)*z+jO)*z+jP)*z + jQ
	l = l + 8
	aF = aF + -8
	goto bk
a1:
	O = bm - aD
	switch c2 {
	default:
		bt = r
	case 1:
		goto bm
	case 2:
		c7 = r
		bs = O
		goto ab
	case 3:
		goto bn
	case 4:
		c5 = r
		bq = O
		goto ac
	case 5:
		goto bo
	case 6:
		c3 = r
		bo = O
		goto ad
	case 7:
		goto bp
	}
bq:
	da = *(*int32)(unsafe.Add(a, uint32(I)+16))
	il = *(*int32)(unsafe.Add(a, uint32(I)+12))
	db = da + (il|bt)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != -1 {
		goto bs
	}
	dd = 0
bt:
	goto ba
ae:
	ik = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	bt = c8*33 + ik
	goto bq
ab:
	ij = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	c8 = c7*33 + ij
	c9 = bs + 1
	goto ae
af:
	ii = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	c7 = c6*33 + ii
	bs = br + 1
	goto ab
ac:
	ih = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	c6 = c5*33 + ih
	br = bq + 1
	goto af
ag:
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	c5 = c4*33 + ig
	bq = bp + 1
	goto ac
ad:
	ie = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	c4 = c3*33 + ie
	bp = bo + 1
	goto ag
bp:
	id = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))))
	c3 = r*33 + id
	bo = bm - aD + 1
	goto ad
bm:
	c8 = r
	c9 = O
	goto ae
bn:
	c6 = r
	br = O
	goto af
bo:
	c4 = r
	bp = O
	goto ag
bs:
	aN = da + dc
	im = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if im != bt|-2147483648 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bu == 0 {
		goto m
	}
	in = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if in != bn {
		goto m
	}
	m.StepsLeft = b - 1
	io = Fn7207(m, bu+16, bm, bn)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		dd = aN
		goto bt
	}
m:
	db = aN + 12
	goto br
bb:
	di = 6
	goto bc
be:
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto g
bf:
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto h
bg:
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto i
bh:
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto k
bj:
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto l
bu:
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[4]))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+312))
	dP = 2
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	m.StepsLeft = b - 1
	X = Fn222(m, dN+32, j3, dP, base.B2i32(j4 != dP), dO, dO)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[4]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+348))
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = dR
	j6 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if j6&64 != 0 {
		goto bv
	}
	dS = 262
bw:
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = dS
	j7 = *(*int32)(unsafe.Add(a, uint32(dQ)+316))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = j7
	m.StepsLeft = b - 1
	B = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(B))) = 644245094401
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+35)) = uint8(dT)
	oS = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = oS
	oT = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = oT
	j9 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(B)+31)) = j9
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 262
	ka = *(*int32)(unsafe.Add(a, _consts[4]))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+108))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = kb
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = 2988
	*(*int32)(unsafe.Add(a, _consts[83])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+236)) = 11255464
	kc = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, dT, int32(328))
	kd = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ke = m.T0[kd].(func(*base.Module, int32, int32, int32) int32)(m, 8416090, 15, 1)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10381984
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = ke
	m.StepsLeft = b - 1
	f = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = kc
	m.StepsLeft = b - 1
	Fn3528(m, f, 1, c+320)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	ki = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Y = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, 8521973, 20, 1)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	fj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = fj
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fj
	m.StepsLeft = b - 1
	kk = Fn3553(m, f, Y, c+1056, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dU&64 != 0 {
		goto n
	}
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	dV = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto n
	}
	if dU&128 == 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn7239(m, Y)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 64
	ko = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Z = m.T0[ko].(func(*base.Module, int32, int32, int32) int32)(m, 8521952, 20, 1)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = fk
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = fk
	m.StepsLeft = b - 1
	kq = Fn3553(m, f, Z, c+712, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if dW&64 != 0 {
		goto o
	}
	ks = *(*int32)(unsafe.Add(a, uint32(Z)))
	dX = ks + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX
	if dX != 0 {
		goto o
	}
	if dW&128 == 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn7239(m, Z)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 32
	ku = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aa = m.T0[ku].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	fl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = fl
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fl
	m.StepsLeft = b - 1
	kw = Fn3553(m, f, aa, c+696, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if dY&64 != 0 {
		goto p
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aa)))
	dZ = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dZ
	if dZ != 0 {
		goto p
	}
	if dY&128 == 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn7239(m, aa)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 65536
	kA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ab = m.T0[kA].(func(*base.Module, int32, int32, int32) int32)(m, 8519615, 11, 1)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	fm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = fm
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fm
	m.StepsLeft = b - 1
	kC = Fn3553(m, f, ab, c+680, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if d0&64 != 0 {
		goto q
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ab)))
	d1 = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto q
	}
	if d0&128 == 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn7239(m, ab)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 8
	kG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ac = m.T0[kG].(func(*base.Module, int32, int32, int32) int32)(m, 8530772, 32, 1)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	fn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = fn
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fn
	m.StepsLeft = b - 1
	kI = Fn3553(m, f, ac, c+664, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if d2&64 != 0 {
		goto r
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ac)))
	d3 = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d3
	if d3 != 0 {
		goto r
	}
	if d2&128 == 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn7239(m, ac)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 16
	kM = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ad = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, 8524018, 15, 1)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fo = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = fo
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fo
	m.StepsLeft = b - 1
	kO = Fn3553(m, f, ad, c+648, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if d4&64 != 0 {
		goto s
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	d5 = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto s
	}
	if d4&128 == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn7239(m, ad)
	a = m.M
	b = m.StepsLeft
s:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = d6
	fp = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fp
	kS = *(*int32)(unsafe.Add(a, _consts[4]))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = fp
	m.StepsLeft = b - 1
	kU = Fn3541(m, f, kT, c+584, 1, d6, c+264)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = 11255464
	base.MemoryFill(m, c+728, kW, int32(328))
	kX = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	kY = m.T0[kX].(func(*base.Module, int32, int32, int32) int32)(m, 8409788, 16, 1)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10384656
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = kY
	k0 = 0
	m.StepsLeft = b - 1
	bI = Fn3526(m, c+728, f, k0)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bI)+236)) = 11255464
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, k2, int32(328))
	k4 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	k5 = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, 8389456, 18, 1)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10384752
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = k5
	m.StepsLeft = b - 1
	d = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = k3
	m.StepsLeft = b - 1
	Fn3528(m, d, 1, c+256)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 16
	k9 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ae = m.T0[k9].(func(*base.Module, int32, int32, int32) int32)(m, 8533779, 9, 1)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = fq
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fq
	m.StepsLeft = b - 1
	lb = Fn3553(m, d, ae, c+1056, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if d7&64 != 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ae)))
	d8 = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto t
	}
	if d7&128 == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn7239(m, ae)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 128
	lf = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	af = m.T0[lf].(func(*base.Module, int32, int32, int32) int32)(m, 8519615, 11, 1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	fr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = fr
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fr
	m.StepsLeft = b - 1
	lh = Fn3553(m, d, af, c+712, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if d9&64 != 0 {
		goto u
	}
	lj = *(*int32)(unsafe.Add(a, uint32(af)))
	ea = lj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ea
	if ea != 0 {
		goto u
	}
	if d9&128 == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn7239(m, af)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = eb
	ll = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ag = m.T0[ll].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, eb)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	fs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = fs
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = fs
	m.StepsLeft = b - 1
	ln = Fn3553(m, d, ag, c+696, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ec&64 != 0 {
		goto v
	}
	lp = *(*int32)(unsafe.Add(a, uint32(ag)))
	ed = lp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto v
	}
	if ec&128 == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn7239(m, ag)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 2
	lr = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ah = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	ft = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = ft
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = ft
	m.StepsLeft = b - 1
	lt = Fn3553(m, d, ah, c+680, 1, 0, c+224)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ee&64 != 0 {
		goto w
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ah)))
	ef = lv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto w
	}
	if ee&128 == 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn7239(m, ah)
	a = m.M
	b = m.StepsLeft
w:
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = eg
	lx = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ai = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	fu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = fu
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = fu
	m.StepsLeft = b - 1
	lz = Fn3553(m, d, ai, c+664, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if eh&64 != 0 {
		goto x
	}
	lB = *(*int32)(unsafe.Add(a, uint32(ai)))
	ei = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei
	if ei != 0 {
		goto x
	}
	if eh&128 == 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn7239(m, ai)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 64
	lD = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aj = m.T0[lD].(func(*base.Module, int32, int32, int32) int32)(m, 8521994, 11, 1)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	fv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = fv
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = fv
	m.StepsLeft = b - 1
	lF = Fn3553(m, d, aj, c+648, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ej&64 != 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aj)))
	ek = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ek
	if ek != 0 {
		goto y
	}
	if ej&128 == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn7239(m, aj)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 2048
	lJ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ak = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, 8521641, 16, 1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	fw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = fw
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = fw
	m.StepsLeft = b - 1
	lL = Fn3553(m, d, ak, c+584, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if el&64 != 0 {
		goto z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(ak)))
	em = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto z
	}
	if el&128 == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn7239(m, ak)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 4096
	lP = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	al = m.T0[lP].(func(*base.Module, int32, int32, int32) int32)(m, 8521610, 14, 1)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = fx
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = fx
	m.StepsLeft = b - 1
	lR = Fn3553(m, d, al, c+560, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if en&64 != 0 {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, uint32(al)))
	eo = lT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto A
	}
	if en&128 == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn7239(m, al)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 512
	lV = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	am = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, 8528242, 10, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	fy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = fy
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = fy
	m.StepsLeft = b - 1
	lX = Fn3553(m, d, am, c+536, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ep&64 != 0 {
		goto B
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(am)))
	eq = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto B
	}
	if ep&128 == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn7239(m, am)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 32
	l3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	an = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	fz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = fz
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = fz
	m.StepsLeft = b - 1
	l5 = Fn3553(m, d, an, c+512, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if er&64 != 0 {
		goto C
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(an)))
	es = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto C
	}
	if er&128 == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn7239(m, an)
	a = m.M
	b = m.StepsLeft
C:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = et
	fA = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = fA
	l9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = fA
	m.StepsLeft = b - 1
	mb = Fn3541(m, d, ma, c+488, 1, et, c+168)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	fB = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = fB
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = eu
	md = *(*int32)(unsafe.Add(a, _consts[4]))
	me = *(*int32)(unsafe.Add(a, uint32(md)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	mf = Fn3541(m, d, me, c+464, 1, eu, c+160)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	ev = d + 40
	bJ = 8488799
	bK = 13
	ew = 0
	t = 5381
	n = ew
	aG = ew
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = bK + aG
	if uint32(ex) < 8 {
		goto bO
	}
	A = 33
	mh = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[72]))))
	mi = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))))
	mj = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))))
	mk = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[75]))))
	ml = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))))
	mm = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))))
	mn = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))))
	mo = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))))
	t = (((((((t*A+mh)*A+mi)*A+mj)*A+mk)*A+ml)*A+mm)*A+mn)*A + mo
	n = n + 8
	aG = aG + -8
	goto bN
bl:
	W = bz - aF
	switch dB {
	default:
		bG = s
	case 1:
		goto bP
	case 2:
		dG = s
		bF = W
		goto ah
	case 3:
		goto bQ
	case 4:
		dE = s
		bD = W
		goto ai
	case 5:
		goto bR
	case 6:
		dC = s
		bB = W
		goto aj
	case 7:
		goto bS
	}
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	dK = dJ + (jY|bG)<<2
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL != -1 {
		goto bV
	}
	dM = 0
bW:
	goto bu
ak:
	jX = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bG = dH*33 + jX
	goto bT
ah:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dH = dG*33 + jW
	dI = bF + 1
	goto ak
al:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	dG = dF*33 + jV
	bF = bE + 1
	goto ah
ai:
	jU = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	dF = dE*33 + jU
	bE = bD + 1
	goto al
am:
	jT = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	dE = dD*33 + jT
	bD = bC + 1
	goto ai
aj:
	jS = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	dD = dC*33 + jS
	bC = bB + 1
	goto am
bS:
	jR = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))))
	dC = s*33 + jR
	bB = bz - aF + 1
	goto aj
bP:
	dH = s
	dI = W
	goto ak
bQ:
	dF = s
	bE = W
	goto al
bR:
	dD = s
	bC = W
	goto am
bV:
	aO = dJ + dL
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if jZ != bG|-2147483648 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bH == 0 {
		goto D
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if j0 != bA {
		goto D
	}
	m.StepsLeft = b - 1
	j1 = Fn7207(m, bH+16, bz, bA)
	a = m.M
	b = m.StepsLeft
	if j1 == 0 {
		dM = aO
		goto bW
	}
D:
	dK = aO + 12
	goto bU
bv:
	dS = 6
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5416(m, Y)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto n
by:
	m.StepsLeft = b - 1
	Fn5416(m, Z)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto o
bz:
	m.StepsLeft = b - 1
	Fn5416(m, aa)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto p
bA:
	m.StepsLeft = b - 1
	Fn5416(m, ab)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto q
bB:
	m.StepsLeft = b - 1
	Fn5416(m, ac)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto r
bC:
	m.StepsLeft = b - 1
	Fn5416(m, ad)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto s
bD:
	m.StepsLeft = b - 1
	Fn5416(m, ae)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto t
bE:
	m.StepsLeft = b - 1
	Fn5416(m, af)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto u
bF:
	m.StepsLeft = b - 1
	Fn5416(m, ag)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto v
bG:
	m.StepsLeft = b - 1
	Fn5416(m, ah)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto w
bH:
	m.StepsLeft = b - 1
	Fn5416(m, ai)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto x
bI:
	m.StepsLeft = b - 1
	Fn5416(m, aj)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto y
bJ:
	m.StepsLeft = b - 1
	Fn5416(m, ak)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto z
bK:
	m.StepsLeft = b - 1
	Fn5416(m, al)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto A
bL:
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	goto B
bM:
	m.StepsLeft = b - 1
	Fn5416(m, an)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto C
bX:
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = 0
	mA = *(*int32)(unsafe.Add(a, _consts[4]))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+312))
	eL = 2
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	m.StepsLeft = b - 1
	ap = Fn222(m, eJ+32, mB, eL, base.B2i32(mC != eL), eK, eK)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[4]))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+348))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = eN
	mE = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if mE&64 != 0 {
		goto bY
	}
	eO = 262
bZ:
	*(*int32)(unsafe.Add(a, uint32(ap)+48)) = eO
	mF = *(*int32)(unsafe.Add(a, uint32(eM)+316))
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = mF
	m.StepsLeft = b - 1
	C = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(C))) = 644245094401
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+35)) = uint8(eP)
	oU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = oU
	oV = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = oV
	mH = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(C)+31)) = mH
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(ap)+72)) = 262
	mI = *(*int32)(unsafe.Add(a, _consts[4]))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+108))
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = mJ
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 2988
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 11255464
	mK = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, eP, int32(328))
	mL = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	mM = m.T0[mL].(func(*base.Module, int32, int32, int32) int32)(m, 8405248, 23, 1)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10386240
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = mM
	m.StepsLeft = b - 1
	u = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = mK
	m.StepsLeft = b - 1
	Fn3528(m, u, 1, c+144)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = eQ
	mQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aq = m.T0[mQ].(func(*base.Module, int32, int32, int32) int32)(m, 8533890, 9, eQ)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fC
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = fC
	m.StepsLeft = b - 1
	mS = Fn3553(m, u, aq, c+1056, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if eR&64 != 0 {
		goto E
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aq)))
	eS = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eS
	if eS != 0 {
		goto E
	}
	if eR&128 == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn7239(m, aq)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 2
	mW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ar = m.T0[mW].(func(*base.Module, int32, int32, int32) int32)(m, 8533062, 12, 1)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	fD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fD
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = fD
	m.StepsLeft = b - 1
	mY = Fn3553(m, u, ar, c+712, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if eT&64 != 0 {
		goto F
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	eU = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eU
	if eU != 0 {
		goto F
	}
	if eT&128 == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn7239(m, ar)
	a = m.M
	b = m.StepsLeft
F:
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = eV
	m2 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	as = m.T0[m2].(func(*base.Module, int32, int32, int32) int32)(m, 8531111, 10, 1)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	fE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = fE
	m.StepsLeft = b - 1
	m4 = Fn3553(m, u, as, c+696, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if eW&64 != 0 {
		goto G
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(as)))
	eX = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto G
	}
	if eW&128 == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn7239(m, as)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 32
	m8 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	at = m.T0[m8].(func(*base.Module, int32, int32, int32) int32)(m, 8528552, 8, 1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = fF
	m.StepsLeft = b - 1
	na = Fn3553(m, u, at, c+680, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if eY&64 != 0 {
		goto H
	}
	nc = *(*int32)(unsafe.Add(a, uint32(at)))
	eZ = nc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eZ
	if eZ != 0 {
		goto H
	}
	if eY&128 == 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn7239(m, at)
	a = m.M
	b = m.StepsLeft
H:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = e0
	fG = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = fG
	ne = *(*int32)(unsafe.Add(a, _consts[4]))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fG
	m.StepsLeft = b - 1
	ng = Fn3541(m, u, nf, c+664, 1, e0, c+104)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	fH = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fH
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = e1
	ni = *(*int32)(unsafe.Add(a, _consts[4]))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fH
	m.StepsLeft = b - 1
	nk = Fn3541(m, u, nj, c+648, 1, e1, c+96)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(u)+236)) = 11255464
	nn = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, nm, int32(328))
	no = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	np = m.T0[no].(func(*base.Module, int32, int32, int32) int32)(m, 8455596, 19, 1)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10386800
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = np
	m.StepsLeft = b - 1
	aH = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nn
	m.StepsLeft = b - 1
	Fn3528(m, aH, 1, c+80)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	fI = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fI
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = e2
	nt = *(*int32)(unsafe.Add(a, _consts[4]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fI
	m.StepsLeft = b - 1
	nv = Fn3541(m, aH, nu, c+1056, 1, e2, c+72)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aH)+236)) = 11255464
	ny = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, nx, int32(328))
	nz = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	nA = m.T0[nz].(func(*base.Module, int32, int32, int32) int32)(m, 8455616, 23, 1)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387280
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = nA
	m.StepsLeft = b - 1
	aI = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ny
	m.StepsLeft = b - 1
	Fn3528(m, aI, 1, c+64)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	fJ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fJ
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = e3
	nE = *(*int32)(unsafe.Add(a, _consts[4]))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fJ
	m.StepsLeft = b - 1
	nG = Fn3541(m, aI, nF, c+1056, 1, e3, c+56)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aI)+236)) = 11255464
	base.MemoryFill(m, c+728, nI, int32(328))
	nJ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	nK = m.T0[nJ].(func(*base.Module, int32, int32, int32) int32)(m, 8494520, 19, 1)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387536
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = nK
	nM = 0
	m.StepsLeft = b - 1
	bS = Fn3526(m, c+728, nM, 536870944)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bS)+236)) = 11255464
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, nO, int32(328))
	nQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	nR = m.T0[nQ].(func(*base.Module, int32, int32, int32) int32)(m, 8480281, 19, 1)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10387744
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = nR
	m.StepsLeft = b - 1
	au = Fn3526(m, c+728, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nP
	m.StepsLeft = b - 1
	Fn3528(m, au, 1, c+48)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 2
	nV = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	av = m.T0[nV].(func(*base.Module, int32, int32, int32) int32)(m, 8530278, 13, 1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	fK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fK
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = fK
	m.StepsLeft = b - 1
	nX = Fn3553(m, au, av, c+1056, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if e4&64 != 0 {
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(av)))
	e5 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e5
	if e5 != 0 {
		goto b
	}
	if e4&128 == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn7239(m, av)
	a = m.M
	b = m.StepsLeft
b:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = e6
	fL = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = fL
	n1 = *(*int32)(unsafe.Add(a, _consts[4]))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fL
	m.StepsLeft = b - 1
	n3 = Fn3541(m, au, n2, c+712, 1, e6, c+32)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = au
	*(*int32)(unsafe.Add(a, uint32(au)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(au)+236)) = 11255464
	n6 = *(*int32)(unsafe.Add(a, _consts[84]))
	base.MemoryFill(m, c+728, n5, int32(328))
	n7 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	n8 = m.T0[n7].(func(*base.Module, int32, int32, int32) int32)(m, 8461100, 14, 1)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388016
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = n8
	oa = 0
	m.StepsLeft = b - 1
	bT = Fn3526(m, c+728, n6, oa)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bT)+236)) = 11255464
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, c+728, oc, int32(328))
	oe = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	of = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, 8482107, 22, 1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388304
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = of
	oh = 0
	m.StepsLeft = b - 1
	aQ = Fn3526(m, c+728, od, oh)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aQ)+236)) = 11255464
	oj = 0
	base.MemoryFill(m, c+728, oj, int32(328))
	ok = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ol = m.T0[ok].(func(*base.Module, int32, int32, int32) int32)(m, 8482157, 24, 1)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388448
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = ol
	on = 0
	m.StepsLeft = b - 1
	bU = Fn3526(m, c+728, aQ, on)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bU)+236)) = 11255464
	op = 0
	base.MemoryFill(m, c+728, op, int32(328))
	oq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	or = m.T0[oq].(func(*base.Module, int32, int32, int32) int32)(m, 8444659, 15, 1)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388560
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = or
	ot = 0
	m.StepsLeft = b - 1
	bV = Fn3526(m, c+728, ot, 536870944)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(bV)+236)) = 11255464
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[31]))
	base.MemoryFill(m, c+728, ov, int32(328))
	ox = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	oy = m.T0[ox].(func(*base.Module, int32, int32, int32) int32)(m, 8405287, 18, 1)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 10388864
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = oy
	m.StepsLeft = b - 1
	aJ = Fn3526(m, c+728, 0, 536879104)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ow
	m.StepsLeft = b - 1
	Fn3528(m, aJ, 1, c+16)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	fM = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = fM
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = e7
	oC = *(*int32)(unsafe.Add(a, _consts[4]))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fM
	m.StepsLeft = b - 1
	oE = Fn3541(m, aJ, oD, c+1056, 1, e7, c+8)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+248)) = 2988
	*(*int32)(unsafe.Add(a, uint32(aJ)+236)) = 11255464
	m.StepsLeft = b - 1
	bW = Fn411(m, 8484344, 6, oG)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(aw))) = 644245094401
	oJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+19)) = uint8(oJ)
	oK = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(aw)+16)) = uint16(oK)
	oL = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(aw)+18)) = uint8(oL)
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = aw
	m.StepsLeft = b - 1
	Fn413(m, bW, 8408171, c+728)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(ax))) = 644245094401
	oO = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+19)) = uint8(oO)
	oP = int32(*(*uint16)(unsafe.Add(a, _consts[99])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(oP)
	oQ = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+18)) = uint8(oQ)
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = ax
	m.StepsLeft = b - 1
	Fn413(m, bW, 8408148, c+1056)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = bW
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(e8)
	m.G0 = c + 1072
	m.StepsLeft = b
	return e8
bO:
	ao = bJ - aG
	switch ex {
	default:
		bQ = t
	case 1:
		goto b5
	case 2:
		eC = t
		bP = ao
		goto an
	case 3:
		goto b6
	case 4:
		eA = t
		bN = ao
		goto ao
	case 5:
		goto b7
	case 6:
		ey = t
		bL = ao
		goto ap
	case 7:
		goto b8
	}
b9:
	eF = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	eG = eF + (mw|bQ)<<2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH != -1 {
		goto cb
	}
	eI = 0
cc:
	goto bX
aq:
	mv = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	bQ = eD*33 + mv
	goto b9
an:
	mu = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	eD = eC*33 + mu
	eE = bP + 1
	goto aq
ar:
	mt = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	eC = eB*33 + mt
	bP = bO + 1
	goto an
ao:
	ms = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	eB = eA*33 + ms
	bO = bN + 1
	goto ar
as:
	mr = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	eA = ez*33 + mr
	bN = bM + 1
	goto ao
ap:
	mq = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	ez = ey*33 + mq
	bM = bL + 1
	goto as
b8:
	mp = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[72]))))
	ey = t*33 + mp
	bL = bJ - aG + 1
	goto ap
b5:
	eD = t
	eE = ao
	goto aq
b6:
	eB = t
	bO = ao
	goto ar
b7:
	ez = t
	bM = ao
	goto as
cb:
	aP = eF + eH
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if mx != bQ|-2147483648 {
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if bR == 0 {
		goto I
	}
	my = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if my != bK {
		goto I
	}
	m.StepsLeft = b - 1
	mz = Fn7207(m, bR+16, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if mz == 0 {
		eI = aP
		goto cc
	}
I:
	eG = aP + 12
	goto ca
bY:
	eO = 6
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	goto E
b1:
	m.StepsLeft = b - 1
	Fn5416(m, ar)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto F
b2:
	m.StepsLeft = b - 1
	Fn5416(m, as)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto G
b3:
	m.StepsLeft = b - 1
	Fn5416(m, at)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto H
b4:
	m.StepsLeft = b - 1
	Fn5416(m, av)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var fe, ld, c, B, ff, fg, am, z, fh, fi, fj, g, j, k, l, f int32
	var fk, aB, fl, fm, bR, cS, le, fn, cT, lf, U, cU, bS, fo, lg, lh int32
	var li, fp, fq, cV, fr, lj, lk, ba, bb, aC, bc, fs, ft, fu, fv, bd int32
	var fw, cW, cX, fx, fy, fz, N, be, V, ll, cY, lm, ln, fA, fB, fC int32
	var fD, lo, cZ, c0, bT, fE, fF, aD, aE, bU, bV, lp, c1, lq, fG, fH int32
	var lr, fI, fJ, ls, fK, fL, fM, fN, fO, fP, fQ, fR, fS, O, c2, lt int32
	var fT, t, h, an, d, lu, fU, lv, c3, lw, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, c4, c5, f3, f4, c6, f5, c7, lx, f6, ao, e, P, bW, bX int32
	var f7, n, aF, f8, f9, bY, bZ, i, ga, c8, gb, C, W, ly, lz, lA int32
	var lB, lC, lD, lE, gc, gd, b0, bf, c9, da, ge, gf, b1, lF, lG, gg int32
	var db, lH, b2, dc, gh, gi, gj, gk, gl, bg, bh, gm, dd, lI, de, b3 int32
	var gn, df, gp, gq, lJ, X, Y, G, Z, aa, dg, gr, gs, lK, lL, gt int32
	var gu, gv, gw, gx, lM, lN, lO, gy, gz, aG, gA, dh, gB, b4, di, gC int32
	var gD, lP, lQ, gE, lR, gF, dj, dk, bi, dl, gG, gH, lS, b5, dm, H int32
	var lT, gI, dn, gJ, gK, lU, do, dp, lV, lW, lX, ap, lY, gL, lZ, dq int32
	var gM, ab, b6, aH, gN, gO, gP, gQ, bj, gR, gS, gT, gU, aI, aJ, b7 int32
	var l5, dr, gV, l6, l7, l8, ds, l9, gW, dt, ma, mb, mc, bk, md, me int32
	var mf, gX, gY, gZ, g0, g1, mg, mh, aK, b8, mi, du, g2, mj, mk, ml int32
	var dv, g3, mm, mn, mo, g4, g5, bl, mp, ac, g6, g7, dw, mq, mr, g8 int32
	var g9, ha, hb, bm, hc, hd, he, hf, ms, hg, hh, aq, ar, bn, b9, mt int32
	var hi, D, dx, hj, mu, ca, dy, mv, as, hk, mw, bo, hl, hm, mx, hn int32
	var bp, dz, ho, hp, hq, hr, bq, dA, aL, dB, hs, dC, ht, cb, hu, hv int32
	var br, bs, hw, my, mz, cc, dD, dE, dF, mA, hx, at, aM, hy, hz, hA int32
	var bt, mB, hB, hC, cd, hD, hE, dG, hF, mC, dH, ce, dI, mD, dJ, dK int32
	var dL, hG, dM, ad, I, hH, hI, hJ, hK, hL, hM, aN, hN, mE, hO, dN int32
	var hP, hQ, hR, hS, Q, dO, hT, hU, hV, hW, hX, dP, hY, hZ, h0, h1 int32
	var h2, h3, au, h4, dQ, h5, cf, mF, h6, mG, h7, h8, h9, ia, ib, ic int32
	var dR, bu, id, av, cg, ie, dS, mH, ig, bv, dT, ih, ii, ij, ik, il int32
	var im, ch, ci, cj, in, io, dU, J, A, K, dV, mI, ip, iq, mJ, ir int32
	var dW, is, it, bw, iu, ck, iv, iw, dX, mK, ix, iy, iz, iA, mL, bx int32
	var iB, dY, iC, dZ, iD, d0, iE, d1, iF, u, aw, by, d2, iG, d3, mM int32
	var iH, iI, iJ, cl, iK, iL, iM, d4, iN, iO, mN, iP, d5, cm, d6, iQ int32
	var cn, d7, iR, iS, iT, d8, iU, ae, d9, aO, co, mO, ea, iV, mP, mQ int32
	var mR, eb, iW, mS, mT, mU, mV, mW, mX, aP, cp, mY, ec, iX, mZ, m0 int32
	var m1, ed, iY, m2, m3, m4, cq, bz, iZ, cr, bA, i0, i1, m5, i2, i3 int32
	var i4, m6, ee, ef, i5, bB, i6, aQ, m7, m8, m9, cs, na, nb, nc, bC int32
	var eg, i7, ct, i8, i9, ja, bD, jb, jc, nd, jd, je, eh, jf, ei, jg int32
	var ej, ne, jh, ji, nf, ng, ek, jj, cu, jk, nh, jl, bE, cv, jm, cw int32
	var jn, el, em, jo, ni, nj, aR, jp, nk, nl, nm, en, nn, no, np, aS int32
	var eo, nq, jq, nr, ns, cx, jr, ep, js, nt, nu, nv, nw, aT, cy, nx int32
	var eq, jt, ny, nz, nA, er, ju, nB, nC, nD, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, nE, jH, nF, jI, bF, jJ, nG, jK, bG, cz int32
	var jL, cA, jM, es, et, jN, nH, nI, eu, jO, ev, nJ, jP, bH, nK, cB int32
	var ew, jQ, jR, ax, nL, nM, jS, nN, bI, jT, jU, jV, ex, jW, nO, bJ int32
	var jX, jY, jZ, j0, bK, j1, ey, nP, cC, j2, j3, j4, j5, bL, j6, j7 int32
	var bM, j8, ez, af, eA, aU, cD, nQ, eB, j9, nR, nS, nT, eC, ka, nU int32
	var nV, nW, nX, nY, nZ, aV, cE, n0, eD, kb, n1, n2, n3, eE, kc, n4 int32
	var n5, n6, n7, n8, n9, ay, cF, oa, eF, kd, ob, oc, od, eG, ke, oe int32
	var of, og, oh, oi, oj, aW, cG, ok, eH, kf, ol, om, on, eI, kg, oo int32
	var op, oq, kh, ki, aX, az, ag, ah, aY, aZ, bN, cH, ai, R, eJ, a0 int32
	var cI, or, eK, kj, os, ot, ou, eL, kk, ov, ow, ox, oy, oz, oA, a1 int32
	var cJ, oB, eM, kl, oC, oD, oE, eN, km, oF, oG, oH, a2, cK, oI, eO int32
	var kn, oJ, oK, oL, eP, ko, oM, oN, oO, oP, oQ, oR, a3, cL, oS, eQ int32
	var kp, oT, oU, oV, eR, kq, oW, oX, oY, a4 int32
	var oZ, o0, o1, kr, eS, ks, kt, eT, ku, cM, kv, a5, cN, kw, eU, eV int64
	var kx, ky, q, cO, o, a6, S, eW, kz, kA, kB, kC, kD, kE, kF, o2 int64
	var o3, o4, o5, cP, cQ, kG, kH, E, v, w, eX, kI, o6, o7, kJ, kK int64
	var bO, eY, kL, o8, o9, kM, kN, pa, pb, pc, pd, pe, pf, r, aA, T int64
	var eZ, kO, kP, pg, e0, kQ, e1, ph, e2, e3, L, a7, kR, kS, cR, kT int64
	var F, e4, kU, a8, aj, e5, kV, e6, kW, kX, kY, kZ, k0, e7, e8, k1 int64
	var k2, ak, al, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu int64
	var pv, k3, k4, bP, bQ, k5, pw, px, py, pz, pA, pB, pC, pD, pE, pF int64
	var pG, pH, e9, fa, a9, fb, k6, k7, pI, k8, pJ, k9, la, pK, pL, pM int64
	var pN, pO, pP, s, x, p, fc, lb, y, fd, lc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lh, lp, lL, lW, l5, l7, ma, md, mg, mi, mk, mn, mt, mI, mM, mO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mQ, mT, mW, mY, m0, m3, m8, nb, nf, nl, no, nr, nv, nx, nz, nC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nQ, nS, nV, nY, n0, n2, n5, n8, oa, oc, of, oi, ok, om, op, or
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ot, ow, oz, oB, oD, oG, oI, oK, oN, oQ, oS, oU, oX
	fe = 0
	ld = m.G0
	c = ld - 8128
	m.G0 = c
	B = c + 448
	ff = c + 447
	fg = B | 8
	am = B | 9
	z = c + 408
	fh = l1
	fi = fe
	fj = fe
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = fh
	j = fi
	k = fj
	l = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k^2147483647 < l {
		goto c
	}
	f = l + k
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fk == 0 {
		goto aA
	}
	aB = g
	fl = fk
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fm = fl & 255
	if fm == 0 {
		goto aC
	}
	if fm != 37 {
		goto aD
	}
	bR = aB
	cS = aB
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	le = int32(*(*uint8)(unsafe.Add(b, uint32(bR+1))))
	if le != 37 {
		U = bR
		cU = cS
		goto Q
	}
	fn = cS + 1
	cT = bR + 2
	lf = int32(*(*uint8)(unsafe.Add(b, uint32(cT))))
	if lf == 37 {
		bR = cT
		cS = fn
		goto aE
	}
	U = cT
	cU = fn
Q:
	bS = cU - g
	fo = f ^ 2147483647
	if fo < bS {
		goto c
	}
	if l0 == 0 {
		goto R
	}
	lg = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if lg&32 != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	lh = Fn7175(m, g, bS, l0)
	b = m.M
	a = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
R:
	if bS != 0 {
		g = U
		k = f
		l = bS
		goto b
	}
	fp = U + 1
	fq = -1
	cV = int32(*(*int8)(unsafe.Add(b, uint32(U)+1)))
	fr = cV + -48
	if 9 < uint32(fr) {
		ba = j
		bb = fp
		aC = fq
		bc = cV
		goto S
	}
	lj = int32(*(*uint8)(unsafe.Add(b, uint32(U)+2)))
	if lj != 36 {
		ba = j
		bb = fp
		aC = fq
		bc = cV
		goto S
	}
	lk = int32(*(*int8)(unsafe.Add(b, uint32(U)+3)))
	ba = 1
	bb = U + 3
	aC = fr
	bc = lk
S:
	fs = 0
	ft = bc + -32
	if uint32(ft) <= 31 {
		goto aF
	}
	N = bb
	be = bc
	V = fs
v:
	if be != 42 {
		goto aG
	}
	ll = int32(*(*int8)(unsafe.Add(b, uint32(N)+1)))
	cY = ll + -48
	if 9 < uint32(cY) {
		goto T
	}
	lm = int32(*(*uint8)(unsafe.Add(b, uint32(N)+2)))
	if lm != 36 {
		goto T
	}
	if l0 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(b, uint32(l4+cY<<2))) = 10
	fA = 0
aI:
	cZ = N + 3
	c0 = 1
	bT = fA
aJ:
	if -1 < bT {
		t = cZ
		h = c0
		an = V
		d = bT
		goto k
	}
	t = cZ
	h = c0
	an = V | 8192
	d = 0 - bT
k:
	lu = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if lu == 46 {
		goto aK
	}
	ao = t
	e = -1
	P = 0
f:
	bW = ao
	bX = 0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f7 = int32(*(*int8)(unsafe.Add(b, uint32(bW))))
	if uint32(f7+-123) < 4294967238 {
		goto g
	}
	n = bW + 1
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(bX*58+f7)+uint32(_consts[103]))))
	if uint32((aF+-1)&255) < 8 {
		bW = n
		bX = aF
		goto aL
	}
	if aF == 27 {
		goto aM
	}
	if aF == 0 {
		goto g
	}
	if aC < 0 {
		goto aN
	}
	if l0 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(b, uint32(l4+aC<<2))) = aF
	fh = n
	fi = h
	fj = f
	goto az
h:
	m.G0 = c + 8128
	m.StepsLeft = a
	return a4
l:
	a4 = -1
	goto h
aP:
	*(*int32)(unsafe.Add(b, _consts[0])) = 61
	goto l
c:
	goto aP
i:
	bN = aX - az
	if bN < ah {
		goto aQ
	}
	cH = bN
aR:
	if ag^2147483647 < cH {
		goto c
	}
	ai = ag + cH
	if ai < d {
		goto aS
	}
	R = ai
aT:
	if uint32(fo) < uint32(R) {
		goto c
	}
	eJ = aY & 73728
	if eJ != 0 {
		goto w
	}
	if d <= ai {
		goto w
	}
	a0 = R - ai
	cI = 256
	or = base.B2i32(uint32(a0) < uint32(cI))
	if uint32(a0) < uint32(cI) {
		goto aU
	}
	eK = cI
aV:
	if eK == 0 {
		goto aW
	}
	base.MemoryFill(m, c+496, int32(32), eK)
aW:
	if uint32(a0) < uint32(cI) {
		kk = a0
		goto aX
	}
	kj = a0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	os = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if os&32 != 0 {
		goto aZ
	}
	m.StepsLeft = a - 1
	ot = Fn7175(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
aZ:
	eL = kj + -256
	if 255 < uint32(eL) {
		kj = eL
		goto aY
	}
	kk = eL
aX:
	ov = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ov&32 != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	ow = Fn7175(m, c+496, kk, l0)
	b = m.M
	a = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
w:
	oy = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oy&32 != 0 {
		goto a0
	}
	m.StepsLeft = a - 1
	oz = Fn7175(m, aZ, ag, l0)
	b = m.M
	a = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
a0:
	if eJ != 65536 {
		goto x
	}
	if d <= ai {
		goto x
	}
	a1 = R - ai
	cJ = 256
	oB = base.B2i32(uint32(a1) < uint32(cJ))
	if uint32(a1) < uint32(cJ) {
		goto a1
	}
	eM = cJ
a2:
	if eM == 0 {
		goto a3
	}
	base.MemoryFill(m, c+496, int32(48), eM)
a3:
	if uint32(a1) < uint32(cJ) {
		km = a1
		goto a4
	}
	kl = a1
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oC = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oC&32 != 0 {
		goto a6
	}
	m.StepsLeft = a - 1
	oD = Fn7175(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
a6:
	eN = kl + -256
	if 255 < uint32(eN) {
		kl = eN
		goto a5
	}
	km = eN
a4:
	oF = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oF&32 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	oG = Fn7175(m, c+496, km, l0)
	b = m.M
	a = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
x:
	if ah <= bN {
		goto U
	}
	a2 = cH - bN
	cK = 256
	oI = base.B2i32(uint32(a2) < uint32(cK))
	if uint32(a2) < uint32(cK) {
		goto a7
	}
	eO = cK
a8:
	if eO == 0 {
		goto a9
	}
	base.MemoryFill(m, c+496, int32(48), eO)
a9:
	if uint32(a2) < uint32(cK) {
		ko = a2
		goto ba
	}
	kn = a2
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oJ&32 != 0 {
		goto bc
	}
	m.StepsLeft = a - 1
	oK = Fn7175(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
bc:
	eP = kn + -256
	if 255 < uint32(eP) {
		kn = eP
		goto bb
	}
	ko = eP
ba:
	oM = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oM&32 != 0 {
		goto U
	}
	m.StepsLeft = a - 1
	oN = Fn7175(m, c+496, ko, l0)
	b = m.M
	a = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
U:
	oP = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oP&32 != 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	oQ = Fn7175(m, az, bN, l0)
	b = m.M
	a = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
bd:
	if eJ != 8192 {
		g = n
		j = h
		k = f
		l = R
		goto b
	}
	if d <= ai {
		g = n
		j = h
		k = f
		l = R
		goto b
	}
	a3 = R - ai
	cL = 256
	oS = base.B2i32(uint32(a3) < uint32(cL))
	if uint32(a3) < uint32(cL) {
		goto be
	}
	eQ = cL
bf:
	if eQ == 0 {
		goto bg
	}
	base.MemoryFill(m, c+496, int32(32), eQ)
bg:
	if uint32(a3) < uint32(cL) {
		kq = a3
		goto bh
	}
	kp = a3
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oT = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oT&32 != 0 {
		goto bj
	}
	m.StepsLeft = a - 1
	oU = Fn7175(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
bj:
	eR = kp + -256
	if 255 < uint32(eR) {
		kp = eR
		goto bi
	}
	kq = eR
bh:
	oW = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oW&32 != 0 {
		g = n
		j = h
		k = f
		l = R
		goto b
	}
	m.StepsLeft = a - 1
	oX = Fn7175(m, c+496, kq, l0)
	b = m.M
	a = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	g = n
	j = h
	k = f
	l = R
	goto b
V:
	*(*uint8)(unsafe.Add(b, uint32(c)+407)) = uint8(ki)
	aX = z
	az = c + 407
	ag = 0
	ah = 1
	aY = bZ
	aZ = 8395061
	goto i
W:
	jw = 26
	jx = aH + C<<(uint(jw)%32)>>31&9
	if uint32(jw) < uint32(e) {
		e9 = v
		fa = E
		goto X
	}
	jy = 27 - e
	jz = jy & 7
	if jz != 0 {
		goto bk
	}
	jE = jy
	e7 = 4612530443357519872
	e8 = 0
bl:
	if 19 < uint32(e) {
		bP = e7
		bQ = e8
		goto bm
	}
	jF = jE
	k1 = e7
	k2 = e8
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0
	al = 4612530443357519872
	m.StepsLeft = a - 1
	Fn7256(m, c+224, k2, k1, ak, al)
	b = m.M
	a = m.StepsLeft
	pi = *(*int64)(unsafe.Add(b, uint32(c)+224))
	pj = *(*int64)(unsafe.Add(b, uint32(c)+232))
	m.StepsLeft = a - 1
	Fn7256(m, c+208, pi, pj, ak, al)
	b = m.M
	a = m.StepsLeft
	pk = *(*int64)(unsafe.Add(b, uint32(c)+208))
	pl = *(*int64)(unsafe.Add(b, uint32(c)+216))
	m.StepsLeft = a - 1
	Fn7256(m, c+192, pk, pl, ak, al)
	b = m.M
	a = m.StepsLeft
	pm = *(*int64)(unsafe.Add(b, uint32(c)+192))
	pn = *(*int64)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	Fn7256(m, c+176, pm, pn, ak, al)
	b = m.M
	a = m.StepsLeft
	po = *(*int64)(unsafe.Add(b, uint32(c)+176))
	pp = *(*int64)(unsafe.Add(b, uint32(c)+184))
	m.StepsLeft = a - 1
	Fn7256(m, c+160, po, pp, ak, al)
	b = m.M
	a = m.StepsLeft
	pq = *(*int64)(unsafe.Add(b, uint32(c)+160))
	pr = *(*int64)(unsafe.Add(b, uint32(c)+168))
	m.StepsLeft = a - 1
	Fn7256(m, c+144, pq, pr, ak, al)
	b = m.M
	a = m.StepsLeft
	ps = *(*int64)(unsafe.Add(b, uint32(c)+144))
	pt = *(*int64)(unsafe.Add(b, uint32(c)+152))
	m.StepsLeft = a - 1
	Fn7256(m, c+128, ps, pt, ak, al)
	b = m.M
	a = m.StepsLeft
	pu = *(*int64)(unsafe.Add(b, uint32(c)+128))
	pv = *(*int64)(unsafe.Add(b, uint32(c)+136))
	m.StepsLeft = a - 1
	Fn7256(m, c+112, pu, pv, ak, al)
	b = m.M
	a = m.StepsLeft
	k3 = *(*int64)(unsafe.Add(b, uint32(c)+120))
	k4 = *(*int64)(unsafe.Add(b, uint32(c)+112))
	jG = jF + -8
	if jG != 0 {
		jF = jG
		k1 = k3
		k2 = k4
		goto bn
	}
	bP = k3
	bQ = k4
bm:
	nE = int32(*(*uint8)(unsafe.Add(b, uint32(jx))))
	if nE != 45 {
		goto bo
	}
	jH = c + 64
	k5 = int64(-9223372036854775807 - 1)
	nF = m.G0
	jI = 16
	bF = nF - jI
	m.G0 = bF
	m.StepsLeft = a - 1
	Fn7245(m, bF, E, v^k5, bQ, bP^k5)
	b = m.M
	a = m.StepsLeft
	pw = *(*int64)(unsafe.Add(b, uint32(bF)+8))
	px = *(*int64)(unsafe.Add(b, uint32(bF)))
	*(*int64)(unsafe.Add(b, uint32(jH))) = px
	*(*int64)(unsafe.Add(b, uint32(jH)+8)) = pw
	m.G0 = bF + jI
	py = *(*int64)(unsafe.Add(b, uint32(c)+64))
	pz = *(*int64)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	Fn7245(m, c+48, bQ, bP, py, pz)
	b = m.M
	a = m.StepsLeft
	pA = *(*int64)(unsafe.Add(b, uint32(c)+56))
	pB = *(*int64)(unsafe.Add(b, uint32(c)+48))
	e9 = pA ^ int64(-9223372036854775807-1)
	fa = pB
X:
	cz = *(*int32)(unsafe.Add(b, uint32(c)+492))
	if cz == 0 {
		goto bp
	}
	jL = cz >> 31
	cA = cz ^ jL - jL
	jM = B
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	es = jM + -1
	et = 10
	jN = base.I32_div_u_s(cA, et)
	nH = cA - jN*et | 48
	*(*uint8)(unsafe.Add(b, uint32(es))) = uint8(nH)
	if base.B2i32(uint32(cA) < uint32(et)) == 0 {
		cA = jN
		jM = es
		goto bq
	}
	eu = es
br:
	jO = ab | 2
	ev = eu + -2
	nJ = C + 15
	*(*uint8)(unsafe.Add(b, uint32(ev))) = uint8(nJ)
	if cz < 0 {
		goto bs
	}
	jP = 43
bt:
	*(*uint8)(unsafe.Add(b, uint32(eu+-1))) = uint8(jP)
	bH = c + 448
	a9 = e9
	fb = fa
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nK = m.G0
	cB = nK - 16
	m.G0 = cB
	ew = base.I32_wrap_i64(int64(uint64(a9)>>48)) & 32767
	if uint32(ew) < 16383 {
		ax = 0
		goto Y
	}
	if 4294967263 < uint32(ew+-16415) {
		goto bv
	}
	ax = base.I32_wrap_i64(a9>>63) ^ 2147483647
Y:
	m.G0 = cB + 16
	nL = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[104]))))
	nM = nL | C&32
	*(*uint8)(unsafe.Add(b, uint32(bH))) = uint8(nM)
	jS = c + 32
	nN = m.G0
	bI = nN - 16
	m.G0 = bI
	if ax != 0 {
		goto bw
	}
	k6 = 0
	k9 = k6
	la = k6
bx:
	*(*int64)(unsafe.Add(b, uint32(jS))) = k9
	*(*int64)(unsafe.Add(b, uint32(jS)+8)) = la
	m.G0 = bI + 16
	ex = 16
	jW = c + ex
	pK = *(*int64)(unsafe.Add(b, uint32(c)+32))
	pL = *(*int64)(unsafe.Add(b, uint32(c)+40))
	nO = m.G0
	bJ = nO - ex
	m.G0 = bJ
	m.StepsLeft = a - 1
	Fn7245(m, bJ, fb, a9, pK, pL^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	pM = *(*int64)(unsafe.Add(b, uint32(bJ)+8))
	pN = *(*int64)(unsafe.Add(b, uint32(bJ)))
	*(*int64)(unsafe.Add(b, uint32(jW))) = pN
	*(*int64)(unsafe.Add(b, uint32(jW)+8)) = pM
	m.G0 = bJ + ex
	pO = *(*int64)(unsafe.Add(b, uint32(c)+16))
	pP = *(*int64)(unsafe.Add(b, uint32(c)+24))
	s = 0
	m.StepsLeft = a - 1
	Fn7256(m, c, pO, pP, s, 4612530443357519872)
	b = m.M
	a = m.StepsLeft
	x = *(*int64)(unsafe.Add(b, uint32(c)))
	p = *(*int64)(unsafe.Add(b, uint32(c)+8))
	fc = p & 9223372036854775807
	lb = 9223090561878065152
	if fc == lb {
		goto by
	}
	jX = base.B2i32(uint64(lb) < uint64(fc))
bz:
	if jX != 0 {
		j0 = 1
		goto Z
	}
	if base.B2i32(s|x|(0|fc) == 0) == 0 {
		goto bA
	}
	bK = 0
m:
	j1 = 1
	ey = bH + j1
	if ey-(c+448) != j1 {
		cC = ey
		goto aa
	}
	if base.B2i32(i&8 == 0)&base.B2i32(e < 1)&base.B2i32(bK == 0) != 0 {
		cC = ey
		goto aa
	}
	nP = 46
	*(*uint8)(unsafe.Add(b, uint32(bH)+1)) = uint8(nP)
	cC = bH + 2
aa:
	y = 0
	fd = p & 9223372036854775807
	lc = 9223090561878065152
	if fd == lc {
		goto bB
	}
	j2 = base.B2i32(uint64(lc) < uint64(fd))
bC:
	if j2 != 0 {
		j5 = 1
		goto ab
	}
	if base.B2i32(y|x|(0|fd) == 0) == 0 {
		goto bD
	}
	bL = 0
n:
	if bL != 0 {
		bH = cC
		a9 = p
		fb = x
		goto bu
	}
	j6 = B - ev
	j7 = j6 + jO
	if 2147483645-j7 < e {
		goto c
	}
	bM = cC - (c + 448)
	if bM+-2 < e {
		goto bE
	}
	j8 = bM
bF:
	if e != 0 {
		goto bG
	}
	ez = bM
bH:
	af = ez + j7
	eA = i & 73728
	if eA != 0 {
		goto y
	}
	if d <= af {
		goto y
	}
	aU = d - af
	cD = 256
	nQ = base.B2i32(uint32(aU) < uint32(cD))
	if uint32(aU) < uint32(cD) {
		goto bI
	}
	eB = cD
bJ:
	if eB == 0 {
		goto bK
	}
	base.MemoryFill(m, c+7872, int32(32), eB)
bK:
	if uint32(aU) < uint32(cD) {
		ka = aU
		goto bL
	}
	j9 = aU
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nR = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nR&32 != 0 {
		goto bN
	}
	m.StepsLeft = a - 1
	nS = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
bN:
	eC = j9 + -256
	if 255 < uint32(eC) {
		j9 = eC
		goto bM
	}
	ka = eC
bL:
	nU = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nU&32 != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	nV = Fn7175(m, c+7872, ka, l0)
	b = m.M
	a = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
y:
	nX = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nX&32 != 0 {
		goto bO
	}
	m.StepsLeft = a - 1
	nY = Fn7175(m, jx, jO, l0)
	b = m.M
	a = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
bO:
	if eA != 65536 {
		goto z
	}
	if d <= af {
		goto z
	}
	aV = d - af
	cE = 256
	n0 = base.B2i32(uint32(aV) < uint32(cE))
	if uint32(aV) < uint32(cE) {
		goto bP
	}
	eD = cE
bQ:
	if eD == 0 {
		goto bR
	}
	base.MemoryFill(m, c+7872, int32(48), eD)
bR:
	if uint32(aV) < uint32(cE) {
		kc = aV
		goto bS
	}
	kb = aV
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n1&32 != 0 {
		goto bU
	}
	m.StepsLeft = a - 1
	n2 = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
bU:
	eE = kb + -256
	if 255 < uint32(eE) {
		kb = eE
		goto bT
	}
	kc = eE
bS:
	n4 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n4&32 != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	n5 = Fn7175(m, c+7872, kc, l0)
	b = m.M
	a = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
z:
	n7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n7&32 != 0 {
		goto bV
	}
	m.StepsLeft = a - 1
	n8 = Fn7175(m, c+448, bM, l0)
	b = m.M
	a = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
bV:
	ay = ez - bM
	if ay < 1 {
		goto ac
	}
	cF = 256
	oa = base.B2i32(uint32(ay) < uint32(cF))
	if uint32(ay) < uint32(cF) {
		goto bW
	}
	eF = cF
bX:
	if eF == 0 {
		goto bY
	}
	base.MemoryFill(m, c+7872, int32(48), eF)
bY:
	if uint32(ay) < uint32(cF) {
		ke = ay
		goto bZ
	}
	kd = ay
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ob = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ob&32 != 0 {
		goto b1
	}
	m.StepsLeft = a - 1
	oc = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
b1:
	eG = kd + -256
	if 255 < uint32(eG) {
		kd = eG
		goto b0
	}
	ke = eG
bZ:
	oe = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oe&32 != 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	of = Fn7175(m, c+7872, ke, l0)
	b = m.M
	a = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
ac:
	oh = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oh&32 != 0 {
		goto b2
	}
	m.StepsLeft = a - 1
	oi = Fn7175(m, ev, j6, l0)
	b = m.M
	a = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
b2:
	if eA != 8192 {
		goto A
	}
	if d <= af {
		goto A
	}
	aW = d - af
	cG = 256
	ok = base.B2i32(uint32(aW) < uint32(cG))
	if uint32(aW) < uint32(cG) {
		goto b3
	}
	eH = cG
b4:
	if eH == 0 {
		goto b5
	}
	base.MemoryFill(m, c+7872, int32(32), eH)
b5:
	if uint32(aW) < uint32(cG) {
		kg = aW
		goto b6
	}
	kf = aW
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ol = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ol&32 != 0 {
		goto b8
	}
	m.StepsLeft = a - 1
	om = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
b8:
	eI = kf + -256
	if 255 < uint32(eI) {
		kf = eI
		goto b7
	}
	kg = eI
b6:
	oo = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oo&32 != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	op = Fn7175(m, c+7872, kg, l0)
	b = m.M
	a = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
A:
	if af < d {
		goto b9
	}
	kh = af
ca:
	g = n
	j = h
	k = f
	l = kh
	goto b
B:
	if d9 != 8192 {
		goto C
	}
	if d <= ae {
		goto C
	}
	aT = d - ae
	cy = 256
	nx = base.B2i32(uint32(aT) < uint32(cy))
	if uint32(aT) < uint32(cy) {
		goto cb
	}
	eq = cy
cc:
	if eq == 0 {
		goto cd
	}
	base.MemoryFill(m, c+7872, int32(32), eq)
cd:
	if uint32(aT) < uint32(cy) {
		ju = aT
		goto ce
	}
	jt = aT
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ny = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ny&32 != 0 {
		goto cg
	}
	m.StepsLeft = a - 1
	nz = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
cg:
	er = jt + -256
	if 255 < uint32(er) {
		jt = er
		goto cf
	}
	ju = er
ce:
	nB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nB&32 != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	nC = Fn7175(m, c+7872, ju, l0)
	b = m.M
	a = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
C:
	if ae < d {
		goto ch
	}
	jv = ae
ci:
	g = n
	j = h
	k = f
	l = jv
	goto b
cj:
	if u < 0 {
		ep = u
		goto ad
	}
	if uint32(J) < uint32(K) {
		goto ck
	}
	jl = J + 4
cl:
	bE = u
	cv = J
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jm = *(*int32)(unsafe.Add(b, uint32(cv)))
	if jm == 0 {
		goto cn
	}
	cw = jm
	jn = am
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	el = jn + -1
	em = 10
	jo = base.I32_div_u_s(cw, em)
	ni = cw - jo*em | 48
	*(*uint8)(unsafe.Add(b, uint32(el))) = uint8(ni)
	if base.B2i32(uint32(cw) < uint32(em)) == 0 {
		cw = jo
		jn = el
		goto co
	}
	aR = el
cp:
	if cv == J {
		goto cq
	}
	if uint32(aR) <= uint32(c+448) {
		aS = aR
		goto o
	}
	jp = aR - (c + 448)
	if jp == 0 {
		goto cr
	}
	base.MemoryFill(m, c+448, int32(48), jp)
cr:
	aS = c + 448
o:
	eo = am - aS
	nq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nq&32 != 0 {
		goto cs
	}
	if eo < bE {
		goto ct
	}
	jq = bE
cu:
	m.StepsLeft = a - 1
	nr = Fn7175(m, aS, jq, l0)
	b = m.M
	a = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
cs:
	cx = bE - eo
	jr = cv + 4
	if uint32(jl) <= uint32(jr) {
		ep = cx
		goto ad
	}
	if -1 < cx {
		bE = cx
		cv = jr
		goto cm
	}
	ep = cx
ad:
	js = 18
	m.StepsLeft = a - 1
	Fn6913(m, l0, 48, ep+js, js, 0)
	b = m.M
	a = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nu&32 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	nv = Fn7175(m, d8, B-d8, l0)
	b = m.M
	a = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto B
cv:
	aX = z
	az = g
	ag = 0
	ah = e
	aY = i
	aZ = 8395061
	goto i
g:
	*(*int32)(unsafe.Add(b, _consts[0])) = 28
	goto l
aA:
	if l0 != 0 {
		a4 = f
		goto h
	}
	if j != 0 {
		goto cw
	}
	a4 = 0
	goto h
aD:
	fJ = aB + 1
	ls = int32(*(*uint8)(unsafe.Add(b, uint32(fJ))))
	aB = fJ
	fl = ls
	goto aB
aC:
	U = aB
	cU = aB
	goto Q
a:
	m.StepsLeft = a
	return 0
aF:
	fu = int32(1) << (uint(ft) % 32)
	if fu&75913 == 0 {
		N = bb
		be = bc
		V = fs
		goto v
	}
	fv = fu
	bd = bb + 1
	fw = 0
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = fv | fw
	cX = int32(*(*int8)(unsafe.Add(b, uint32(bd))))
	fx = cX + -32
	if 32 <= uint32(fx) {
		N = bd
		be = cX
		V = cW
		goto v
	}
	fy = 1
	fz = fy << (uint(fx) % 32)
	if fz&75913 != 0 {
		fv = fz
		bd = bd + fy
		fw = cW
		goto cx
	}
	N = bd
	be = cX
	V = cW
	goto v
aG:
	fE = 0
	fF = be + -48
	if 9 < uint32(fF) {
		t = N
		h = ba
		an = V
		d = fE
		goto k
	}
	aD = N
	aE = fF
	bU = fE
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 214748364 < uint32(bU) {
		goto cy
	}
	bV = bU * 10
	lp = base.B2i32(uint32(bV^2147483647) < uint32(aE))
	if uint32(bV^2147483647) < uint32(aE) {
		goto cz
	}
	c1 = bV + aE
cA:
	lq = int32(*(*int8)(unsafe.Add(b, uint32(aD)+1)))
	fG = aD + 1
	fH = lq + -48
	if uint32(fH) < 10 {
		aD = fG
		aE = fH
		bU = c1
		goto ae
	}
	if uint32(bV^2147483647) < uint32(aE) {
		goto c
	}
	t = fG
	h = ba
	an = V
	d = c1
	goto k
T:
	if ba != 0 {
		goto g
	}
	fB = N + 1
	if l0 != 0 {
		goto cB
	}
	fC = 0
	t = fB
	h = fC
	an = V
	d = fC
	goto k
aH:
	ln = *(*int32)(unsafe.Add(b, uint32(l3+cY<<4)))
	fA = ln
	goto aI
cB:
	fD = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = fD + 4
	lo = *(*int32)(unsafe.Add(b, uint32(fD)))
	cZ = fB
	c0 = 0
	bT = lo
	goto aJ
cy:
	lr = int32(*(*int8)(unsafe.Add(b, uint32(aD)+1)))
	fI = lr + -48
	if uint32(fI) < 10 {
		aD = aD + 1
		aE = fI
		bU = -1
		goto ae
	}
	goto c
cz:
	c1 = -1
	goto cA
cw:
	fK = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	if fK != 0 {
		goto cC
	}
	O = 1
d:
	c2 = O << 2
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lt = *(*int32)(unsafe.Add(b, uint32(l4+c2)))
	if lt != 0 {
		goto g
	}
	fT = c2 + 4
	if fT != 40 {
		c2 = fT
		goto cD
	}
	a4 = 1
	goto h
cC:
	m.StepsLeft = a - 1
	Fn6912(m, l3+16, fK, l2)
	b = m.M
	a = m.StepsLeft
	fL = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if fL == 0 {
		O = 2
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+32, fL, l2)
	b = m.M
	a = m.StepsLeft
	fM = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if fM == 0 {
		O = 3
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+48, fM, l2)
	b = m.M
	a = m.StepsLeft
	fN = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	if fN == 0 {
		O = 4
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+64, fN, l2)
	b = m.M
	a = m.StepsLeft
	fO = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	if fO == 0 {
		O = 5
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+80, fO, l2)
	b = m.M
	a = m.StepsLeft
	fP = *(*int32)(unsafe.Add(b, uint32(l4)+24))
	if fP == 0 {
		O = 6
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+96, fP, l2)
	b = m.M
	a = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(b, uint32(l4)+28))
	if fQ == 0 {
		O = 7
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+112, fQ, l2)
	b = m.M
	a = m.StepsLeft
	fR = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	if fR == 0 {
		O = 8
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+128, fR, l2)
	b = m.M
	a = m.StepsLeft
	fS = *(*int32)(unsafe.Add(b, uint32(l4)+36))
	if fS == 0 {
		O = 9
		goto d
	}
	m.StepsLeft = a - 1
	Fn6912(m, l3+144, fS, l2)
	b = m.M
	a = m.StepsLeft
	a4 = 1
	goto h
aK:
	fU = int32(*(*int8)(unsafe.Add(b, uint32(t)+1)))
	if fU != 42 {
		goto cE
	}
	lv = int32(*(*int8)(unsafe.Add(b, uint32(t)+2)))
	c3 = lv + -48
	if 9 < uint32(c3) {
		goto af
	}
	lw = int32(*(*uint8)(unsafe.Add(b, uint32(t)+3)))
	if lw != 36 {
		goto af
	}
	if l0 != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(b, uint32(l4+c3<<2))) = 10
	ao = t + 4
	e = 0
	P = 1
	goto f
cE:
	f0 = t + 1
	f1 = fU + -48
	if uint32(f1) <= 9 {
		goto cG
	}
	ao = f0
	e = 0
	P = 1
	goto f
af:
	if h != 0 {
		goto g
	}
	fX = t + 2
	if l0 != 0 {
		goto cH
	}
	ao = fX
	e = 0
	P = 1
	goto f
cF:
	fV = 4
	fW = *(*int32)(unsafe.Add(b, uint32(l3+c3<<(uint(fV)%32))))
	ao = t + fV
	e = fW
	P = base.B2i32(-1 < fW)
	goto f
cH:
	fY = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = fY + 4
	fZ = *(*int32)(unsafe.Add(b, uint32(fY)))
	ao = fX
	e = fZ
	P = base.B2i32(-1 < fZ)
	goto f
cG:
	f2 = f0
	c4 = 0
	c5 = f1
cI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 214748364 < uint32(c4) {
		c6 = -1
		goto cJ
	}
	f3 = c4 * 10
	if uint32(f3^2147483647) < uint32(c5) {
		goto cK
	}
	f4 = f3 + c5
cL:
	c6 = f4
cJ:
	f5 = 1
	c7 = f2 + f5
	lx = int32(*(*int8)(unsafe.Add(b, uint32(c7))))
	f6 = lx + -48
	if uint32(f6) < 10 {
		f2 = c7
		c4 = c6
		c5 = f6
		goto cI
	}
	ao = c7
	e = c6
	P = f5
	goto f
cK:
	f4 = -1
	goto cL
D:
	bY = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bY&32 != 0 {
		goto l
	}
	bZ = an & -65537
	if an&8192 != 0 {
		goto cM
	}
	i = an
cN:
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(bW+0))))
	c8 = base.I32_extend8_s(ga)
	if ga&15 == 3 {
		goto cO
	}
	gb = c8
cP:
	if bX != 0 {
		goto cQ
	}
	C = c8
cR:
	switch C + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cS
	default:
		goto cv
	case 2:
		goto cT
	case 18:
		goto cU
	case 23, 55:
		b0 = e
		bf = i
		c9 = C
		goto ag
	case 34:
		goto cV
	case 35, 40:
		goto cW
	case 44:
		goto cX
	case 45:
		goto cY
	case 46:
		goto cZ
	case 47:
		goto c0
	case 50:
		goto c1
	case 52:
		goto c2
	}
aM:
	if -1 < aC {
		goto g
	}
	f9 = 0
	if l0 == f9 {
		g = n
		j = h
		k = f
		l = f9
		goto b
	}
	goto D
aN:
	if l0 != 0 {
		goto c3
	}
	a4 = 0
	goto h
aO:
	f8 = l3 + aC<<4
	oZ = *(*int64)(unsafe.Add(b, uint32(f8)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+424)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(f8)))
	*(*int64)(unsafe.Add(b, uint32(c)+416)) = o0
	goto D
c3:
	m.StepsLeft = a - 1
	Fn6912(m, c+416, aF, l2)
	b = m.M
	a = m.StepsLeft
	goto D
cM:
	i = bZ
	goto cN
cS:
	lZ = base.B2i32(e < 0)
	if P&lZ != 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(b, uint32(c)+416))
	cO = *(*int64)(unsafe.Add(b, uint32(c)+424))
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = 0
	if -1 < cO {
		goto c4
	}
	o = cO ^ int64(-9223372036854775807-1)
	ab = 1
	b6 = 0
	aH = 8395071
ah:
	a6 = 0
	S = 9223090561878065152
	eW = o & 9223372036854775807
	if eW == S {
		goto c5
	}
	gN = base.B2i32(uint64(S) < uint64(eW))
c6:
	if gN != 0 {
		gQ = 1
		goto ai
	}
	if base.B2i32(a6|q|(9223090561878065152|eW) == 0) == 0 {
		goto c7
	}
	bj = 0
p:
	kz = 9223090561878065152
	kA = o & 9223372036854775807
	if kA == kz {
		goto c8
	}
	gR = base.B2i32(uint64(kz) < uint64(kA))
c9:
	gS = 0
	if base.B2i32(gR|0 == gS)&base.B2i32(bj != gS) != 0 {
		goto da
	}
	kB = o & 9223372036854775807
	kC = 9223090561878065152
	if kB == kC {
		goto db
	}
	gT = base.B2i32(uint64(kC) < uint64(kB))
dc:
	kD = o & 9223372036854775807
	kE = 9223090561878065152
	if kD == kE {
		goto dd
	}
	gU = base.B2i32(uint64(kE) < uint64(kD))
de:
	aI = ab + 3
	if i&8192 != 0 {
		bk = bY
		goto E
	}
	if uint32(d) <= uint32(aI) {
		bk = bY
		goto E
	}
	aJ = d - aI
	b7 = 256
	l5 = base.B2i32(uint32(aJ) < uint32(b7))
	if uint32(aJ) < uint32(b7) {
		goto df
	}
	dr = b7
dg:
	if dr == 0 {
		goto dh
	}
	base.MemoryFill(m, c+7872, int32(32), dr)
dh:
	if uint32(aJ) < uint32(b7) {
		gW = aJ
		dt = bY
		goto di
	}
	gV = aJ
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l6&32 != 0 {
		goto dk
	}
	m.StepsLeft = a - 1
	l7 = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
dk:
	ds = gV + -256
	if 255 < uint32(ds) {
		gV = ds
		goto dj
	}
	l9 = *(*int32)(unsafe.Add(b, uint32(l0)))
	gW = ds
	dt = l9
di:
	if dt&32 != 0 {
		bk = dt
		goto E
	}
	m.StepsLeft = a - 1
	ma = Fn7175(m, c+7872, gW, l0)
	b = m.M
	a = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(b, uint32(l0)))
	bk = mc
E:
	if bk&32 != 0 {
		gX = bk
		goto dl
	}
	m.StepsLeft = a - 1
	md = Fn7175(m, aH, ab, l0)
	b = m.M
	a = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	mf = *(*int32)(unsafe.Add(b, uint32(l0)))
	gX = mf
dl:
	if gX&32 != 0 {
		goto dm
	}
	gY = C & 32
	if gY != 0 {
		goto dn
	}
	gZ = 8527406
do:
	if gY != 0 {
		goto dp
	}
	g0 = 8530353
dq:
	if gT|gU != 0 {
		goto dr
	}
	g1 = g0
ds:
	m.StepsLeft = a - 1
	mg = Fn7175(m, g1, 3, l0)
	b = m.M
	a = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
dm:
	if i&73728 != 8192 {
		goto F
	}
	if uint32(d) <= uint32(aI) {
		goto F
	}
	aK = d - aI
	b8 = 256
	mi = base.B2i32(uint32(aK) < uint32(b8))
	if uint32(aK) < uint32(b8) {
		goto dt
	}
	du = b8
du:
	if du == 0 {
		goto dv
	}
	base.MemoryFill(m, c+7872, int32(32), du)
dv:
	if uint32(aK) < uint32(b8) {
		g3 = aK
		goto dw
	}
	g2 = aK
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mj = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mj&32 != 0 {
		goto dy
	}
	m.StepsLeft = a - 1
	mk = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
dy:
	dv = g2 + -256
	if 255 < uint32(dv) {
		g2 = dv
		goto dx
	}
	g3 = dv
dw:
	mm = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mm&32 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	mn = Fn7175(m, c+7872, g3, l0)
	b = m.M
	a = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
F:
	if uint32(aI) < uint32(d) {
		goto dz
	}
	g4 = aI
dA:
	g = n
	j = h
	k = f
	l = g4
	goto b
j:
	m.StepsLeft = a - 1
	Fn6913(m, l0, 32, d, ap, i^8192)
	b = m.M
	a = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if ap < d {
		goto dB
	}
	gL = ap
dC:
	g = n
	j = h
	k = f
	l = gL
	goto b
aj:
	bi = 0
	dl = dj
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gG = *(*int32)(unsafe.Add(b, uint32(dl)))
	if gG == 0 {
		H = bi
		goto ak
	}
	gH = c + 372
	if gH != 0 {
		goto dE
	}
	b5 = 0
dF:
	if b5 < 0 {
		goto l
	}
	if uint32(dk-bi) < uint32(b5) {
		H = bi
		goto ak
	}
	dm = b5 + bi
	if uint32(dm) < uint32(dk) {
		bi = dm
		dl = dl + 4
		goto dD
	}
	H = dm
ak:
	if H < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6913(m, l0, 32, d, H, i)
	b = m.M
	a = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if H != 0 {
		goto dG
	}
	ap = 0
	goto j
dH:
	*(*int32)(unsafe.Add(b, uint32(c)+380)) = 0
	*(*uint32)(unsafe.Add(b, uint32(c)+376)) = uint32(ky)
	gF = c + 376
	*(*int32)(unsafe.Add(b, uint32(c)+416)) = gF
	dj = gF
	dk = -1
	goto aj
cU:
	if e == 0 {
		goto dI
	}
	lQ = *(*int32)(unsafe.Add(b, uint32(c)+416))
	dj = lQ
	dk = e
	goto aj
cT:
	ky = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if base.B2i32(ky == 0) == 0 {
		goto dH
	}
	ki = 0
	goto V
al:
	gA = 2147483647
	if uint32(e) < uint32(gA) {
		goto dJ
	}
	dh = gA
dK:
	m.StepsLeft = a - 1
	gB = Fn7206(m, aG, 0, dh)
	b = m.M
	a = m.StepsLeft
	if gB != 0 {
		goto dL
	}
	b4 = dh
dM:
	di = aG + b4
	gC = 0
	gD = 8395061
	if -1 < e {
		aX = di
		az = aG
		ag = gC
		ah = b4
		aY = bZ
		aZ = gD
		goto i
	}
	lP = int32(*(*uint8)(unsafe.Add(b, uint32(di))))
	if lP == 0 {
		aX = di
		az = aG
		ag = gC
		ah = b4
		aY = bZ
		aZ = gD
		goto i
	}
	goto c
c1:
	gy = *(*int32)(unsafe.Add(b, uint32(c)+416))
	if gy != 0 {
		goto dN
	}
	gz = 8560737
dO:
	aG = gz
	goto al
cX:
	lL = 0
	gt = *(*int32)(unsafe.Add(b, _consts[0]))
	gu = *(*int32)(unsafe.Add(b, _consts[105]))
	if gu != 0 {
		gw = gu
		goto dP
	}
	gv = 28034768
	*(*int32)(unsafe.Add(b, _consts[105])) = gv
	gw = gv
dP:
	if 76 < uint32(gt) {
		goto dQ
	}
	gx = gt
dR:
	lM = int32(*(*uint16)(unsafe.Add(b, uint32(gx<<1)+uint32(_consts[106]))))
	lN = *(*int32)(unsafe.Add(b, uint32(gw)+20))
	m.StepsLeft = a - 1
	lO = Fn7088(m, lM+10414028, lN)
	b = m.M
	a = m.StepsLeft
	aG = lO
	goto al
cV:
	lK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+416)))
	ki = lK
	goto V
e:
	if P&base.B2i32(G < 0) != 0 {
		goto c
	}
	if P != 0 {
		goto dS
	}
	dg = Z
dT:
	kx = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if kx != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	aX = z
	az = z
	ag = Y
	ah = 0
	aY = dg
	aZ = aa
	goto i
q:
	if 4294967296 <= uint64(a5) {
		goto dU
	}
	de = z
	eV = a5
dV:
	if eV == 0 {
		X = de
		Y = bg
		G = e
		Z = i
		aa = bh
		goto e
	}
	b3 = base.I32_wrap_i64(eV)
	gn = de
dW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	df = gn + -1
	gp = 10
	gq = base.I32_div_u_s(b3, gp)
	lJ = b3 - gq*gp | 48
	*(*uint8)(unsafe.Add(b, uint32(df))) = uint8(lJ)
	if 9 < uint32(b3) {
		b3 = gq
		gn = df
		goto dW
	}
	X = df
	Y = bg
	G = e
	Z = i
	aa = bh
	goto e
cW:
	cM = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if -1 < cM {
		goto dX
	}
	kv = 0 - cM
	*(*int64)(unsafe.Add(b, uint32(c)+416)) = kv
	bg = 1
	bh = 8395061
	a5 = kv
	goto q
cZ:
	kt = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if kt == 0 {
		b2 = z
		goto dY
	}
	gg = z
	eT = kt
dZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = gg + -1
	lH = base.I32_wrap_i64(eT)&7 | 48
	*(*uint8)(unsafe.Add(b, uint32(db))) = uint8(lH)
	ku = int64(uint64(eT) >> 3)
	if ku != 0 {
		gg = db
		eT = ku
		goto dZ
	}
	b2 = db
dY:
	dc = 0
	gh = 8395061
	if i&8 == dc {
		X = b2
		Y = dc
		G = e
		Z = i
		aa = gh
		goto e
	}
	gi = c + 409 - b2
	if gi < e {
		goto d0
	}
	gj = gi
d1:
	X = b2
	Y = dc
	G = gj
	Z = i
	aa = gh
	goto e
ag:
	da = 0
	ge = 8395061
	kr = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if base.B2i32(kr == 0) == da {
		goto d2
	}
	X = z
	Y = da
	G = b0
	Z = bf
	aa = ge
	goto e
c0:
	gc = 8
	if uint32(gc) < uint32(e) {
		goto d3
	}
	gd = gc
d4:
	b0 = gd
	bf = i | 8
	c9 = 120
	goto ag
cY:
	W = 0
	switch bX {
	case 0:
		goto d5
	case 1:
		goto d6
	case 2:
		goto d7
	case 3:
		goto d8
	case 4:
		goto d9
	default:
		g = n
		j = h
		k = f
		l = W
		goto b
	case 6:
		goto ea
	case 7:
		goto eb
	}
c2:
	o1 = *(*int64)(unsafe.Add(b, uint32(c)+416))
	bg = 0
	bh = 8395061
	a5 = o1
	goto q
cO:
	gb = c8 & -45
	goto cP
cQ:
	C = gb
	goto cR
eb:
	lE = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int64)(unsafe.Add(b, uint32(lE))) = base.I64_extend_i32_s(f)
	g = n
	j = h
	k = f
	l = W
	goto b
ea:
	lD = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(lD))) = f
	g = n
	j = h
	k = f
	l = W
	goto b
d9:
	lC = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*uint8)(unsafe.Add(b, uint32(lC))) = uint8(f)
	g = n
	j = h
	k = f
	l = W
	goto b
d8:
	lB = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*uint16)(unsafe.Add(b, uint32(lB))) = uint16(f)
	g = n
	j = h
	k = f
	l = W
	goto b
d7:
	lA = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int64)(unsafe.Add(b, uint32(lA))) = base.I64_extend_i32_s(f)
	g = n
	j = h
	k = f
	l = W
	goto b
d6:
	lz = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(lz))) = f
	g = n
	j = h
	k = f
	l = W
	goto b
d5:
	ly = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(ly))) = f
	g = n
	j = h
	k = f
	l = W
	goto b
d3:
	gd = e
	goto d4
d2:
	gf = z
	eS = kr
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = gf + -1
	lF = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(eS)&15)+uint32(_consts[104]))))
	lG = lF | c9&32
	*(*uint8)(unsafe.Add(b, uint32(b1))) = uint8(lG)
	ks = int64(uint64(eS) >> 4)
	if ks != 0 {
		gf = b1
		eS = ks
		goto ec
	}
	if bf&8 == 0 {
		X = b1
		Y = da
		G = b0
		Z = bf
		aa = ge
		goto e
	}
	X = b1
	Y = 2
	G = b0
	Z = bf
	aa = int32(uint32(c9)>>4) + 8395061
	goto e
d0:
	gj = e
	goto d1
dX:
	if i&2048 != 0 {
		bg = 1
		bh = 8395062
		a5 = cM
		goto q
	}
	gk = i & 1
	if gk != 0 {
		goto ed
	}
	gl = 8395061
ee:
	bg = gk
	bh = gl
	a5 = cM
	goto q
ed:
	gl = 8395063
	goto ee
dU:
	gm = z
	cN = a5
ef:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dd = gm + -1
	kw = 10
	eU = base.I64_div_u_s(cN, kw)
	lI = base.I32_wrap_i64(cN-eU*kw) | 48
	*(*uint8)(unsafe.Add(b, uint32(dd))) = uint8(lI)
	if 42949672959 < uint64(cN) {
		gm = dd
		cN = eU
		goto ef
	}
	de = dd
	eV = eU
	goto dV
dS:
	dg = Z & -65537
	goto dT
am:
	gr = z - X + base.B2i32(kx == 0)
	if gr < G {
		goto eg
	}
	gs = gr
eh:
	aX = z
	az = X
	ag = Y
	ah = gs
	aY = dg
	aZ = aa
	goto i
eg:
	gs = G
	goto eh
dQ:
	gx = 0
	goto dR
dN:
	gz = gy
	goto dO
dJ:
	dh = e
	goto dK
dL:
	b4 = gB - aG
	goto dM
dI:
	gE = 0
	m.StepsLeft = a - 1
	Fn6913(m, l0, 32, d, gE, i)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ap = gE
	goto j
dE:
	m.StepsLeft = a - 1
	lS = Fn7142(m, gH, gG, 0)
	b = m.M
	a = m.StepsLeft
	b5 = lS
	goto dF
dG:
	gI = 0
	dn = dj
ei:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gJ = *(*int32)(unsafe.Add(b, uint32(dn)))
	if gJ == 0 {
		ap = H
		goto j
	}
	gK = c + 372
	if gK != 0 {
		goto ej
	}
	do = 0
ek:
	dp = do + gI
	if uint32(H) < uint32(dp) {
		ap = H
		goto j
	}
	lV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if lV&32 != 0 {
		goto el
	}
	m.StepsLeft = a - 1
	lW = Fn7175(m, c+372, do, l0)
	b = m.M
	a = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
el:
	if uint32(dp) < uint32(H) {
		gI = dp
		dn = dn + 4
		goto ei
	}
	ap = H
	goto j
ej:
	m.StepsLeft = a - 1
	lU = Fn7142(m, gK, gJ, 0)
	b = m.M
	a = m.StepsLeft
	do = lU
	goto ek
dB:
	gL = d
	goto dC
c4:
	if i&2048 != 0 {
		o = cO
		ab = 1
		b6 = 0
		aH = 8395074
		goto ah
	}
	dq = i & 1
	if dq != 0 {
		goto em
	}
	gM = 8395072
en:
	o = cO
	ab = dq
	b6 = base.B2i32(dq == 0)
	aH = gM
	goto ah
em:
	gM = 8395077
	goto en
ai:
	bj = gQ
	goto p
c5:
	gN = base.B2i32(q != a6)
	goto c6
c7:
	if S&o < 0 {
		goto eo
	}
	if o == S {
		goto ep
	}
	gO = base.B2i32(o < S)
eq:
	if gO == 0 {
		goto er
	}
	bj = -1
	goto p
eo:
	if o == S {
		goto es
	}
	gP = base.B2i32(S < o)
et:
	if gP == 0 {
		goto eu
	}
	bj = -1
	goto p
er:
	bj = base.B2i32(q^a6|(o^S) != 0)
	goto p
ep:
	gO = base.B2i32(uint64(q) < uint64(a6))
	goto eq
eu:
	gQ = base.B2i32(q^a6|(o^S) != 0)
	goto ai
es:
	gP = base.B2i32(uint64(a6) < uint64(q))
	goto et
da:
	g5 = c + 352
	bl = c + 492
	mp = m.G0
	ac = mp - 32
	m.G0 = ac
	g6 = base.I32_wrap_i64(int64(uint64(o) >> 48))
	g7 = 32767
	dw = g6 & g7
	if dw == g7 {
		cP = q
		cQ = o
		goto G
	}
	if dw != 0 {
		goto ev
	}
	kF = 0
	m.StepsLeft = a - 1
	mq = Fn7246(m, q, o, kF, kF)
	b = m.M
	a = m.StepsLeft
	if mq != 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(b, uint32(bl))) = 0
	cP = q
	cQ = o
G:
	*(*int64)(unsafe.Add(b, uint32(g5))) = cP
	*(*int64)(unsafe.Add(b, uint32(g5)+8)) = cQ
	m.G0 = ac + 32
	kG = *(*int64)(unsafe.Add(b, uint32(c)+352))
	kH = *(*int64)(unsafe.Add(b, uint32(c)+360))
	m.StepsLeft = a - 1
	Fn7245(m, c+336, kG, kH, kG, kH)
	b = m.M
	a = m.StepsLeft
	E = *(*int64)(unsafe.Add(b, uint32(c)+336))
	v = *(*int64)(unsafe.Add(b, uint32(c)+344))
	w = 0
	eX = v & 9223372036854775807
	kI = 9223090561878065152
	if eX == kI {
		goto ex
	}
	g8 = base.B2i32(uint64(kI) < uint64(eX))
ey:
	if g8 != 0 {
		hb = 1
		goto an
	}
	if base.B2i32(w|E|(0|eX) == 0) == 0 {
		goto ez
	}
	bm = 0
r:
	if bm == 0 {
		goto eA
	}
	hc = *(*int32)(unsafe.Add(b, uint32(c)+492))
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = hc + -1
	hd = C | 32
	if hd != 97 {
		goto eB
	}
	goto W
c8:
	gR = base.B2i32(q != 0)
	goto c9
db:
	gT = base.B2i32(q != 0)
	goto dc
dd:
	gU = base.B2i32(q != 0)
	goto de
df:
	dr = aJ
	goto dg
dn:
	gZ = 8460668
	goto do
dp:
	g0 = 8475189
	goto dq
dr:
	g1 = gZ
	goto ds
dt:
	du = aK
	goto du
dz:
	g4 = d
	goto dA
ev:
	*(*int32)(unsafe.Add(b, uint32(bl))) = dw + -16382
	cP = q
	cQ = base.I64_extend_i32_u(g6&32768|16382)<<48 | o&281474976710655
	goto G
ew:
	m.StepsLeft = a - 1
	Fn7256(m, ac, q, o, 0, 4645181540655955968)
	b = m.M
	a = m.StepsLeft
	o2 = *(*int64)(unsafe.Add(b, uint32(ac)))
	o3 = *(*int64)(unsafe.Add(b, uint32(ac)+8))
	m.StepsLeft = a - 1
	Fn7120(m, ac+16, o2, o3, bl)
	b = m.M
	a = m.StepsLeft
	o4 = *(*int64)(unsafe.Add(b, uint32(ac)+24))
	o5 = *(*int64)(unsafe.Add(b, uint32(ac)+16))
	mr = *(*int32)(unsafe.Add(b, uint32(bl)))
	*(*int32)(unsafe.Add(b, uint32(bl))) = mr + -120
	cP = o5
	cQ = o4
	goto G
ao:
	b9 = 0
	mt = base.B2i32(aq < b9)
	if aq < b9 {
		goto eC
	}
	hi = 6912
eD:
	D = c + 496 + hi
	dx = D
	bO = kJ
	eY = kK
eE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hj = 0
	mu = m.G0
	ca = mu - 16
	m.G0 = ca
	if bO < 0 {
		as = hj
		goto H
	}
	dy = base.I32_wrap_i64(int64(uint64(bO)>>48)) & 32767
	if uint32(dy) < 16383 {
		as = hj
		goto H
	}
	if uint32(dy+-16415) < 4294967264 {
		as = -1
		goto H
	}
	m.StepsLeft = a - 1
	Fn7263(m, ca, eY, bO&281474976710655|281474976710656, 16495-dy)
	b = m.M
	a = m.StepsLeft
	mv = *(*int32)(unsafe.Add(b, uint32(ca)))
	as = mv
H:
	m.G0 = ca + 16
	*(*int32)(unsafe.Add(b, uint32(dx))) = as
	hk = c + 304
	mw = m.G0
	bo = mw - 16
	m.G0 = bo
	if as != 0 {
		goto eF
	}
	kL = 0
	kM = kL
	kN = kL
eG:
	*(*int64)(unsafe.Add(b, uint32(hk))) = kM
	*(*int64)(unsafe.Add(b, uint32(hk)+8)) = kN
	m.G0 = bo + 16
	hm = c + 288
	pa = *(*int64)(unsafe.Add(b, uint32(c)+304))
	pb = *(*int64)(unsafe.Add(b, uint32(c)+312))
	mx = m.G0
	hn = 16
	bp = mx - hn
	m.G0 = bp
	m.StepsLeft = a - 1
	Fn7245(m, bp, eY, bO, pa, pb^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	pc = *(*int64)(unsafe.Add(b, uint32(bp)+8))
	pd = *(*int64)(unsafe.Add(b, uint32(bp)))
	*(*int64)(unsafe.Add(b, uint32(hm))) = pd
	*(*int64)(unsafe.Add(b, uint32(hm)+8)) = pc
	m.G0 = bp + hn
	pe = *(*int64)(unsafe.Add(b, uint32(c)+288))
	pf = *(*int64)(unsafe.Add(b, uint32(c)+296))
	r = 0
	m.StepsLeft = a - 1
	Fn7256(m, c+272, pe, pf, r, 4619810130798575616)
	b = m.M
	a = m.StepsLeft
	dz = dx + 4
	aA = *(*int64)(unsafe.Add(b, uint32(c)+272))
	T = *(*int64)(unsafe.Add(b, uint32(c)+280))
	eZ = T & 9223372036854775807
	kO = 9223090561878065152
	if eZ == kO {
		goto eH
	}
	ho = base.B2i32(uint64(kO) < uint64(eZ))
eI:
	if ho != 0 {
		hr = 1
		goto ap
	}
	if base.B2i32(r|aA|(0|eZ) == 0) == 0 {
		goto eJ
	}
	bq = 0
s:
	if bq != 0 {
		dx = dz
		bO = T
		eY = aA
		goto eE
	}
	if 1 <= aq {
		goto eK
	}
	dD = dz
	dE = D
	dF = aq
eL:
	if -1 < dF {
		ad = dD
		I = dE
		goto eM
	}
	mA = base.I32_div_u_s(ar+45, int32(9))
	hx = mA + 1
	at = dD
	aM = dE
	hy = dF
eN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hz = 0 - hy
	hA = 9
	if uint32(hz) < uint32(hA) {
		goto eO
	}
	bt = hA
eP:
	if uint32(aM) < uint32(at) {
		goto eQ
	}
	mB = *(*int32)(unsafe.Add(b, uint32(aM)))
	if mB != 0 {
		goto eR
	}
	hB = 4
eS:
	ce = at
	dI = hB
aq:
	mD = *(*int32)(unsafe.Add(b, uint32(c)+492))
	dJ = mD + bt
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = dJ
	dK = aM + dI
	if bn == 102 {
		goto eT
	}
	dL = dK
eU:
	hG = 2
	if hx < (ce-dL)>>(uint(hG)%32) {
		goto eV
	}
	dM = ce
eW:
	if dJ < 0 {
		at = dM
		aM = dK
		hy = dJ
		goto eN
	}
	ad = dM
	I = dK
eM:
	if uint32(ad) <= uint32(I) {
		aN = 0
		goto ar
	}
	hH = (D - I) >> 2 * 9
	hI = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(hI) < 10 {
		aN = hH
		goto ar
	}
	hJ = 10
	hK = hH
eX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hL = hK + 1
	hM = hJ * 10
	if uint32(hM) <= uint32(hI) {
		hJ = hM
		hK = hL
		goto eX
	}
	aN = hL
ar:
	if bn == 102 {
		goto eY
	}
	hN = aN
eZ:
	mE = base.B2i32(bn == 103)
	hO = ar - hN - base.B2i32(ar != 0)&mE
	if (ad-D)>>2*9+-9 <= hO {
		dU = ad
		J = I
		A = aN
		goto e0
	}
	if aq < b9 {
		goto e1
	}
	dN = -58620
e2:
	hP = hO + 147456
	hQ = 9
	hR = base.I32_div_s(hP, hQ)
	hS = hR << 2
	Q = c + 496 + dN + hS
	dO = hP - hR*hQ
	if 7 < dO {
		au = 10
		goto as
	}
	hT = 8 - dO
	hU = 7
	hV = hT & hU
	if uint32(dO+-1) < uint32(hU) {
		hZ = 10
		goto e3
	}
	hW = 10
	hX = hT & -8
e4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dP = hW * 100000000
	hY = hX + -8
	if hY != 0 {
		hW = dP
		hX = hY
		goto e4
	}
	if hV == 0 {
		au = dP
		goto as
	}
	hZ = dP
e3:
	h0 = hZ
	h1 = hV
e5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h2 = h0 * 10
	h3 = h1 + -1
	if h3 != 0 {
		h0 = h2
		h1 = h3
		goto e5
	}
	au = h2
as:
	h4 = Q + 4
	dQ = *(*int32)(unsafe.Add(b, uint32(Q)))
	h5 = base.I32_div_u_s(dQ, au)
	cf = dQ - h5*au
	if cf != 0 {
		goto e6
	}
	if h4 == ad {
		ch = I
		ci = aN
		cj = Q
		goto I
	}
e6:
	if h5&1 != 0 {
		goto e7
	}
	e2 = 4643211215818981376
	e3 = 0
	if au != 1000000000 {
		L = e3
		a7 = e2
		goto J
	}
	if uint32(Q) <= uint32(I) {
		L = e3
		a7 = e2
		goto J
	}
	mF = int32(*(*uint8)(unsafe.Add(b, uint32(Q+-4))))
	if mF&1 == 0 {
		L = e3
		a7 = e2
		goto J
	}
e7:
	L = 1
	a7 = 4643211215818981376
J:
	if h4 == ad {
		goto e8
	}
	kR = 4611545280939032576
e9:
	h6 = int32(uint32(au) >> 1)
	if cf == h6 {
		goto fa
	}
	kS = 4611545280939032576
fb:
	if uint32(cf) < uint32(h6) {
		goto fc
	}
	cR = kS
fd:
	if b6 != 0 {
		F = a7
		e4 = cR
		goto at
	}
	mG = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if mG != 45 {
		F = a7
		e4 = cR
		goto at
	}
	kT = int64(-9223372036854775807 - 1)
	F = a7 ^ kT
	e4 = cR | kT
at:
	h7 = dQ - cf
	*(*int32)(unsafe.Add(b, uint32(Q))) = h7
	kU = 0
	m.StepsLeft = a - 1
	Fn7245(m, c+256, L, F, kU, e4)
	b = m.M
	a = m.StepsLeft
	a8 = *(*int64)(unsafe.Add(b, uint32(c)+256))
	aj = *(*int64)(unsafe.Add(b, uint32(c)+264))
	h8 = 1
	e5 = aj & 9223372036854775807
	kV = 9223090561878065152
	if e5 == kV {
		goto fe
	}
	h9 = base.B2i32(uint64(kV) < uint64(e5))
ff:
	if h9 != 0 {
		dR = h8
		goto K
	}
	e6 = F & 9223372036854775807
	kW = 9223090561878065152
	if e6 == kW {
		goto fg
	}
	ia = base.B2i32(uint64(kW) < uint64(e6))
fh:
	if ia != 0 {
		dR = h8
		goto K
	}
	if base.B2i32(L|a8|(e6|e5) == 0) == 0 {
		goto fi
	}
	bu = 0
t:
	if bu == 0 {
		ch = I
		ci = aN
		cj = Q
		goto I
	}
	id = h7 + au
	*(*int32)(unsafe.Add(b, uint32(Q))) = id
	if uint32(id) < 1000000000 {
		bv = I
		dT = Q
		goto fj
	}
	av = c + 492 + (dN + hS)
	cg = I
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(av+4))) = 0
	if uint32(cg) <= uint32(av) {
		dS = cg
		goto fl
	}
	ie = cg + -4
	*(*int32)(unsafe.Add(b, uint32(ie))) = 0
	dS = ie
fl:
	mH = *(*int32)(unsafe.Add(b, uint32(av)))
	ig = mH + 1
	*(*int32)(unsafe.Add(b, uint32(av))) = ig
	if 999999999 < uint32(ig) {
		av = av + -4
		cg = dS
		goto fk
	}
	bv = dS
	dT = av + 0
fj:
	ih = (D - bv) >> 2 * 9
	ii = *(*int32)(unsafe.Add(b, uint32(bv)))
	if uint32(ii) < 10 {
		ch = bv
		ci = ih
		cj = dT
		goto I
	}
	ij = 10
	ik = ih
fm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	il = ik + 1
	im = ij * 10
	if uint32(im) <= uint32(ii) {
		ij = im
		ik = il
		goto fm
	}
	ch = bv
	ci = il
	cj = dT
I:
	in = cj + 4
	if uint32(in) < uint32(ad) {
		goto fn
	}
	io = ad
fo:
	dU = io
	J = ch
	A = ci
e0:
	K = dU
	dV = dU - D
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mI = base.B2i32(uint32(K) <= uint32(J))
	if uint32(K) <= uint32(J) {
		goto fq
	}
	ip = -4
	iq = K + ip
	mJ = *(*int32)(unsafe.Add(b, uint32(iq)))
	if mJ == 0 {
		K = iq
		dV = dV + ip
		goto fp
	}
fq:
	if bn == 103 {
		goto fr
	}
	u = ar
	aw = C
	by = i & 8
L:
	d2 = u | by
	if d2 != 0 {
		goto fs
	}
	iG = 2147483646
ft:
	if iG < u {
		goto c
	}
	d3 = u + base.B2i32(d2 != 0) + 1
	mM = base.B2i32(aw&-33 != 70)
	if aw&-33 != 70 {
		goto fu
	}
	if d3^2147483647 < A {
		goto c
	}
	iH = 0
	if iH < A {
		goto fv
	}
	iI = iH
fw:
	iT = iI
	d8 = b6
fx:
	iU = iT + d3
	if ab^2147483647 < iU {
		goto c
	}
	ae = iU + ab
	d9 = i & 73728
	if d9 != 0 {
		goto M
	}
	if d <= ae {
		goto M
	}
	aO = d - ae
	co = 256
	mO = base.B2i32(uint32(aO) < uint32(co))
	if uint32(aO) < uint32(co) {
		goto fy
	}
	ea = co
fz:
	if ea == 0 {
		goto fA
	}
	base.MemoryFill(m, c+7872, int32(32), ea)
fA:
	if uint32(aO) < uint32(co) {
		iW = aO
		goto fB
	}
	iV = aO
fC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mP = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mP&32 != 0 {
		goto fD
	}
	m.StepsLeft = a - 1
	mQ = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
fD:
	eb = iV + -256
	if 255 < uint32(eb) {
		iV = eb
		goto fC
	}
	iW = eb
fB:
	mS = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mS&32 != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	mT = Fn7175(m, c+7872, iW, l0)
	b = m.M
	a = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
M:
	mV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mV&32 != 0 {
		goto fE
	}
	m.StepsLeft = a - 1
	mW = Fn7175(m, aH, ab, l0)
	b = m.M
	a = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
fE:
	if d9 != 65536 {
		goto N
	}
	if d <= ae {
		goto N
	}
	aP = d - ae
	cp = 256
	mY = base.B2i32(uint32(aP) < uint32(cp))
	if uint32(aP) < uint32(cp) {
		goto fF
	}
	ec = cp
fG:
	if ec == 0 {
		goto fH
	}
	base.MemoryFill(m, c+7872, int32(48), ec)
fH:
	if uint32(aP) < uint32(cp) {
		iY = aP
		goto fI
	}
	iX = aP
fJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mZ&32 != 0 {
		goto fK
	}
	m.StepsLeft = a - 1
	m0 = Fn7175(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
fK:
	ed = iX + -256
	if 255 < uint32(ed) {
		iX = ed
		goto fJ
	}
	iY = ed
fI:
	m2 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if m2&32 != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	m3 = Fn7175(m, c+7872, iY, l0)
	b = m.M
	a = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
N:
	if aw&-33 != 70 {
		goto cj
	}
	if uint32(D) < uint32(J) {
		goto fL
	}
	cq = J
fM:
	bz = cq
fN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(bz)))
	if iZ == 0 {
		goto fO
	}
	cr = iZ
	bA = 8
fP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i0 = 10
	i1 = base.I32_div_u_s(cr, i0)
	m5 = cr - i1*i0 | 48
	*(*uint8)(unsafe.Add(b, uint32(c+448+bA))) = uint8(m5)
	i2 = bA + -1
	if 9 < uint32(cr) {
		cr = i1
		bA = i2
		goto fP
	}
	i3 = bA + 0
	i4 = i3 + (c + 448)
	if bz == cq {
		goto fQ
	}
	if bA+1 < 2 {
		aQ = i4
		goto u
	}
	ee = i3
fR:
	ef = c + 448
	i5 = ff + ee
	if uint32(ef) < uint32(i5) {
		goto fS
	}
	bB = i5
fT:
	i6 = ee + ef - bB
	if i6 == 0 {
		aQ = bB
		goto u
	}
	base.MemoryFill(m, bB, int32(48), i6)
	aQ = bB
u:
	m7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if m7&32 != 0 {
		goto fU
	}
	m.StepsLeft = a - 1
	m8 = Fn7175(m, aQ, am-aQ, l0)
	b = m.M
	a = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
fU:
	cs = bz + 4
	if uint32(cs) <= uint32(D) {
		bz = cs
		goto fN
	}
	if d2 == 0 {
		goto au
	}
	na = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if na&32 != 0 {
		goto au
	}
	m.StepsLeft = a - 1
	nb = Fn7175(m, 8558067, 1, l0)
	b = m.M
	a = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
au:
	if 1 <= u {
		goto fV
	}
	cu = u
O:
	jk = 9
	m.StepsLeft = a - 1
	Fn6913(m, l0, 48, cu+jk, jk, 0)
	b = m.M
	a = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto B
eB:
	m.StepsLeft = a - 1
	Fn7256(m, c+320, E, v, 0, 4619285842798575616)
	b = m.M
	a = m.StepsLeft
	hg = hc + -29
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = hg
	if e < 0 {
		goto fW
	}
	hh = e
fX:
	o6 = *(*int64)(unsafe.Add(b, uint32(c)+328))
	o7 = *(*int64)(unsafe.Add(b, uint32(c)+320))
	aq = hg
	ar = hh
	kJ = o6
	kK = o7
	bn = hd
	goto ao
eA:
	he = C | 32
	if he == 97 {
		goto W
	}
	if e < 0 {
		goto fY
	}
	hf = e
fZ:
	ms = *(*int32)(unsafe.Add(b, uint32(c)+492))
	aq = ms
	ar = hf
	kJ = v
	kK = E
	bn = he
	goto ao
an:
	bm = hb
	goto r
ex:
	g8 = base.B2i32(E != w)
	goto ey
ez:
	if w&v < 0 {
		goto f0
	}
	if v == w {
		goto f1
	}
	g9 = base.B2i32(v < w)
f2:
	if g9 == 0 {
		goto f3
	}
	bm = -1
	goto r
f0:
	if v == w {
		goto f4
	}
	ha = base.B2i32(w < v)
f5:
	if ha == 0 {
		goto f6
	}
	bm = -1
	goto r
f3:
	bm = base.B2i32(E^w|(v^w) != 0)
	goto r
f1:
	g9 = base.B2i32(uint64(E) < uint64(w))
	goto f2
f6:
	hb = base.B2i32(E^w|(v^w) != 0)
	goto an
f4:
	ha = base.B2i32(uint64(w) < uint64(E))
	goto f5
fY:
	hf = 6
	goto fZ
fW:
	hh = 6
	goto fX
eC:
	hi = b9
	goto eD
eF:
	hl = base.I32_clz(as)
	m.StepsLeft = a - 1
	Fn7260(m, bo, base.I64_extend_i32_u(as), 0, 112-(hl^31))
	b = m.M
	a = m.StepsLeft
	o8 = *(*int64)(unsafe.Add(b, uint32(bo)+8))
	o9 = *(*int64)(unsafe.Add(b, uint32(bo)))
	kM = o9
	kN = o8 ^ 281474976710656 + base.I64_extend_i32_u(16414-hl)<<48
	goto eG
ap:
	bq = hr
	goto s
eH:
	ho = base.B2i32(aA != r)
	goto eI
eJ:
	if r&T < 0 {
		goto f7
	}
	if T == r {
		goto f8
	}
	hp = base.B2i32(T < r)
f9:
	if hp == 0 {
		goto ga
	}
	bq = -1
	goto s
f7:
	if T == r {
		goto gb
	}
	hq = base.B2i32(r < T)
gc:
	if hq == 0 {
		goto gd
	}
	bq = -1
	goto s
ga:
	bq = base.B2i32(aA^r|(T^r) != 0)
	goto s
f8:
	hp = base.B2i32(uint64(aA) < uint64(r))
	goto f9
gd:
	hr = base.B2i32(aA^r|(T^r) != 0)
	goto ap
gb:
	hq = base.B2i32(uint64(r) < uint64(aA))
	goto gc
eK:
	dA = dz
	aL = D
	dB = aq
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hs = 29
	if uint32(dB) < uint32(hs) {
		goto gf
	}
	dC = hs
gg:
	ht = dA + -4
	if uint32(ht) < uint32(aL) {
		br = aL
		goto av
	}
	cb = ht
	kP = 0
gh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pg = int64(*(*uint32)(unsafe.Add(b, uint32(cb))))
	e0 = pg<<(uint(base.I64_extend_i32_u(dC))%64) + kP
	kQ = 1000000000
	e1 = base.I64_div_u_s(e0, kQ)
	ph = e0 - e1*kQ
	*(*uint32)(unsafe.Add(b, uint32(cb))) = uint32(ph)
	hu = cb + -4
	if uint32(aL) <= uint32(hu) {
		cb = hu
		kP = e1
		goto gh
	}
	if uint64(e0) < 1000000000 {
		br = aL
		goto av
	}
	hv = aL + -4
	*(*uint32)(unsafe.Add(b, uint32(hv))) = uint32(e1)
	br = hv
av:
	bs = dA
gi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bs) <= uint32(br) {
		goto gj
	}
	hw = bs + -4
	my = *(*int32)(unsafe.Add(b, uint32(hw)))
	if my == 0 {
		bs = hw
		goto gi
	}
gj:
	mz = *(*int32)(unsafe.Add(b, uint32(c)+492))
	cc = mz - dC
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = cc
	if 0 < cc {
		dA = bs
		aL = br
		dB = cc
		goto ge
	}
	dD = bs
	dE = br
	dF = cc
	goto eL
gf:
	dC = dB
	goto gg
eO:
	bt = hz
	goto eP
eQ:
	hC = -1
	cd = aM
	hD = 0
gk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hE = *(*int32)(unsafe.Add(b, uint32(cd)))
	*(*int32)(unsafe.Add(b, uint32(cd))) = int32(uint32(hE)>>(uint(bt)%32)) + hD
	dG = hE & int32(int64(hC<<(uint(bt)%32))^int64(hC)) * int32(base.Ui32(int32(1000000000))>>(uint(bt)%32))
	hF = cd + 4
	if uint32(hF) < uint32(at) {
		cd = hF
		hD = dG
		goto gk
	}
	mC = *(*int32)(unsafe.Add(b, uint32(aM)))
	if mC != 0 {
		goto gl
	}
	dH = 4
gm:
	if dG == 0 {
		ce = at
		dI = dH
		goto aq
	}
	*(*int32)(unsafe.Add(b, uint32(at))) = dG
	ce = at + 4
	dI = dH
	goto aq
eR:
	hB = 0
	goto eS
gl:
	dH = 0
	goto gm
eT:
	dL = D
	goto eU
eV:
	dM = dL + hx<<(uint(hG)%32)
	goto eW
eY:
	hN = 0
	goto eZ
e1:
	dN = -65532
	goto e2
e8:
	kR = 4611404543450677248
	goto e9
fa:
	kS = kR
	goto fb
fc:
	cR = 4611123068473966592
	goto fd
K:
	bu = dR
	goto t
fe:
	h9 = base.B2i32(a8 != kU)
	goto ff
fg:
	ia = base.B2i32(L != 0)
	goto fh
fi:
	if F&aj < 0 {
		goto gn
	}
	if aj == F {
		goto gp
	}
	ib = base.B2i32(aj < F)
gq:
	if ib == 0 {
		goto gr
	}
	bu = -1
	goto t
gn:
	if aj == F {
		goto gs
	}
	ic = base.B2i32(F < aj)
gt:
	if ic == 0 {
		goto gu
	}
	bu = -1
	goto t
gr:
	bu = base.B2i32(a8^L|(aj^F) != 0)
	goto t
gp:
	ib = base.B2i32(uint64(a8) < uint64(L))
	goto gq
gu:
	dR = base.B2i32(a8^L|(aj^F) != 0)
	goto K
gs:
	ic = base.B2i32(uint64(L) < uint64(a8))
	goto gt
fn:
	io = in
	goto fo
fr:
	ir = -1
	if ar != 0 {
		goto gv
	}
	dW = 1
gw:
	is = base.B2i32(A < dW) & base.B2i32(-5 < A)
	if is != 0 {
		goto gx
	}
	it = ir
gy:
	bw = it + dW
	if is != 0 {
		goto gz
	}
	iu = -2
gA:
	ck = iu + C
	iv = i & 8
	if iv != 0 {
		u = bw
		aw = ck
		by = iv
		goto L
	}
	iw = -9
	if uint32(K) <= uint32(J) {
		bx = iw
		goto P
	}
	dX = *(*int32)(unsafe.Add(b, uint32(K+-4)))
	if dX == 0 {
		bx = iw
		goto P
	}
	mK = base.I32_rem_u_s(dX, int32(10))
	if mK != 0 {
		bx = 0
		goto P
	}
	ix = 0
	iy = 10
gB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iz = ix + -1
	iA = iy * 10
	mL = base.I32_rem_u_s(dX, iA)
	if mL == 0 {
		ix = iz
		iy = iA
		goto gB
	}
	bx = iz
P:
	iB = dV >> 2 * 9
	if ck&-33 != 70 {
		goto gC
	}
	dY = 0
	iC = iB + bx + -9
	if dY < iC {
		goto gD
	}
	dZ = dY
gE:
	if bw < dZ {
		goto gF
	}
	iD = dZ
gG:
	u = iD
	aw = ck
	by = dY
	goto L
gv:
	dW = ar
	goto gw
gx:
	it = A ^ ir
	goto gy
gz:
	iu = -1
	goto gA
gC:
	d0 = 0
	iE = A + iB + bx + -9
	if d0 < iE {
		goto gH
	}
	d1 = d0
gI:
	if bw < d1 {
		goto gJ
	}
	iF = d1
gK:
	u = iF
	aw = ck
	by = d0
	goto L
gD:
	dZ = iC
	goto gE
gF:
	iD = bw
	goto gG
gH:
	d1 = iE
	goto gI
gJ:
	iF = bw
	goto gK
fs:
	iG = 2147483645
	goto ft
fu:
	if A != 0 {
		goto gL
	}
	d5 = B
	cm = B
gM:
	if 1 < B-cm {
		cn = d5
		goto aw
	}
	d6 = d5 + (c + 446 - cm)
	iQ = cm - (c + 436) + -10
	if iQ == 0 {
		cn = d6
		goto aw
	}
	base.MemoryFill(m, d6, int32(48), iQ)
	cn = d6
aw:
	d7 = cn + -2
	*(*uint8)(unsafe.Add(b, uint32(d7))) = uint8(aw)
	if A < 0 {
		goto gN
	}
	iR = 43
gO:
	*(*uint8)(unsafe.Add(b, uint32(cn+-1))) = uint8(iR)
	iS = B - d7
	if d3^2147483647 < iS {
		goto c
	}
	iT = iS
	d8 = d7
	goto fx
fv:
	iI = A
	goto fw
gL:
	iJ = A >> 31
	cl = A ^ iJ - iJ
	iK = B
	iL = B
gP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iM = -1
	d4 = iK + iM
	iN = 10
	iO = base.I32_div_u_s(cl, iN)
	mN = cl - iO*iN | 48
	*(*uint8)(unsafe.Add(b, uint32(d4))) = uint8(mN)
	iP = iL + iM
	if 9 < uint32(cl) {
		cl = iO
		iK = d4
		iL = iP
		goto gP
	}
	d5 = d4
	cm = iP
	goto gM
gN:
	iR = 45
	goto gO
fy:
	ea = aO
	goto fz
fF:
	ec = aP
	goto fG
fL:
	cq = D
	goto fM
ax:
	m6 = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+456)) = uint8(m6)
	aQ = fg
	goto u
fO:
	if bz != cq {
		ee = 9
		goto fR
	}
	goto ax
fQ:
	if i2 != 8 {
		aQ = i4
		goto u
	}
	goto ax
fS:
	bB = ef
	goto fT
fV:
	if !(uint32(cs) < uint32(K)) {
		cu = u
		goto O
	}
	bC = u
	eg = cs
gQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i7 = *(*int32)(unsafe.Add(b, uint32(eg)))
	if i7 != 0 {
		goto gR
	}
	je = am
	eh = am
gS:
	jf = c + 448
	ei = je + jf - eh
	jg = eh - jf
	if jg == 0 {
		ej = ei
		goto ay
	}
	base.MemoryFill(m, ei, int32(48), jg)
	ej = ei
ay:
	ne = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ne&32 != 0 {
		goto gT
	}
	jh = 9
	if uint32(bC) < uint32(jh) {
		goto gU
	}
	ji = jh
gV:
	m.StepsLeft = a - 1
	nf = Fn7175(m, ej, ji, l0)
	b = m.M
	a = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
gT:
	ek = bC + -9
	jj = eg + 4
	if uint32(K) <= uint32(jj) {
		cu = ek
		goto O
	}
	if 9 < bC {
		bC = ek
		eg = jj
		goto gQ
	}
	cu = ek
	goto O
gR:
	ct = i7
	i8 = am
	i9 = am
gW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ja = -1
	bD = i8 + ja
	jb = 10
	jc = base.I32_div_u_s(ct, jb)
	nd = ct - jc*jb | 48
	*(*uint8)(unsafe.Add(b, uint32(bD))) = uint8(nd)
	jd = i9 + ja
	if 9 < uint32(ct) {
		ct = jc
		i8 = bD
		i9 = jd
		goto gW
	}
	if uint32(bD) <= uint32(c+448) {
		ej = bD
		goto ay
	}
	je = bD
	eh = jd
	goto gS
gU:
	ji = bC
	goto gV
ck:
	jl = K
	goto cl
cn:
	nj = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+456)) = uint8(nj)
	aR = fg
	goto cp
cq:
	nk = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nk&32 != 0 {
		goto gX
	}
	m.StepsLeft = a - 1
	nl = Fn7175(m, aR, 1, l0)
	b = m.M
	a = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
gX:
	en = aR + 1
	if bE|by == 0 {
		aS = en
		goto o
	}
	nn = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nn&32 != 0 {
		aS = en
		goto o
	}
	m.StepsLeft = a - 1
	no = Fn7175(m, 8558067, 1, l0)
	b = m.M
	a = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	aS = en
	goto o
ct:
	jq = eo
	goto cu
cb:
	eq = aT
	goto cc
ch:
	jv = d
	goto ci
bk:
	jA = e + -27
	jB = jz
	kX = 4612530443357519872
	kY = 0
gY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7256(m, c+240, kY, kX, 0, 4612530443357519872)
	b = m.M
	a = m.StepsLeft
	jC = jA + 1
	kZ = *(*int64)(unsafe.Add(b, uint32(c)+248))
	k0 = *(*int64)(unsafe.Add(b, uint32(c)+240))
	jD = jB + -1
	if jD != 0 {
		jA = jC
		jB = jD
		kX = kZ
		kY = k0
		goto gY
	}
	jE = 0 - jC
	e7 = kZ
	e8 = k0
	goto bl
bo:
	m.StepsLeft = a - 1
	Fn7245(m, c+96, E, v, bQ, bP)
	b = m.M
	a = m.StepsLeft
	jJ = c + 80
	pC = *(*int64)(unsafe.Add(b, uint32(c)+96))
	pD = *(*int64)(unsafe.Add(b, uint32(c)+104))
	nG = m.G0
	jK = 16
	bG = nG - jK
	m.G0 = bG
	m.StepsLeft = a - 1
	Fn7245(m, bG, pC, pD, bQ, bP^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	pE = *(*int64)(unsafe.Add(b, uint32(bG)+8))
	pF = *(*int64)(unsafe.Add(b, uint32(bG)))
	*(*int64)(unsafe.Add(b, uint32(jJ))) = pF
	*(*int64)(unsafe.Add(b, uint32(jJ)+8)) = pE
	m.G0 = bG + jK
	pG = *(*int64)(unsafe.Add(b, uint32(c)+88))
	pH = *(*int64)(unsafe.Add(b, uint32(c)+80))
	e9 = pG
	fa = pH
	goto X
bp:
	nI = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+447)) = uint8(nI)
	eu = ff
	goto br
bs:
	jP = 45
	goto bt
bv:
	m.StepsLeft = a - 1
	Fn7263(m, cB, fb, a9&281474976710655|281474976710656, 16495-ew)
	b = m.M
	a = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(b, uint32(cB)))
	if -1 < a9 {
		goto gZ
	}
	jR = 0 - jQ
g0:
	ax = jR
	goto Y
gZ:
	jR = jQ
	goto g0
bw:
	jT = ax >> 31
	jU = ax ^ jT - jT
	k7 = 0
	jV = base.I32_clz(jU)
	m.StepsLeft = a - 1
	Fn7260(m, bI, base.I64_extend_i32_u(jU), k7, jV+81)
	b = m.M
	a = m.StepsLeft
	pI = *(*int64)(unsafe.Add(b, uint32(bI)+8))
	if ax < 0 {
		goto g1
	}
	k8 = k7
g2:
	pJ = *(*int64)(unsafe.Add(b, uint32(bI)))
	k9 = pJ
	la = pI ^ 281474976710656 + base.I64_extend_i32_u(16414-jV)<<48 | k8
	goto bx
g1:
	k8 = int64(-9223372036854775807 - 1)
	goto g2
Z:
	bK = j0
	goto m
by:
	jX = base.B2i32(x != s)
	goto bz
bA:
	if s&p < 0 {
		goto g3
	}
	if p == s {
		goto g4
	}
	jY = base.B2i32(p < s)
g5:
	if jY == 0 {
		goto g6
	}
	bK = -1
	goto m
g3:
	if p == s {
		goto g7
	}
	jZ = base.B2i32(s < p)
g8:
	if jZ == 0 {
		goto g9
	}
	bK = -1
	goto m
g6:
	bK = base.B2i32(x^s|(p^s) != 0)
	goto m
g4:
	jY = base.B2i32(uint64(x) < uint64(s))
	goto g5
g9:
	j0 = base.B2i32(x^s|(p^s) != 0)
	goto Z
g7:
	jZ = base.B2i32(uint64(s) < uint64(x))
	goto g8
ab:
	bL = j5
	goto n
bB:
	j2 = base.B2i32(x != y)
	goto bC
bD:
	if y&p < 0 {
		goto ha
	}
	if p == y {
		goto hb
	}
	j3 = base.B2i32(p < y)
hc:
	if j3 == 0 {
		goto hd
	}
	bL = -1
	goto n
ha:
	if p == y {
		goto he
	}
	j4 = base.B2i32(y < p)
hf:
	if j4 == 0 {
		goto hg
	}
	bL = -1
	goto n
hd:
	bL = base.B2i32(x^y|(p^y) != 0)
	goto n
hb:
	j3 = base.B2i32(uint64(x) < uint64(y))
	goto hc
hg:
	j5 = base.B2i32(x^y|(p^y) != 0)
	goto ab
he:
	j4 = base.B2i32(uint64(y) < uint64(x))
	goto hf
bE:
	j8 = e + 2
	goto bF
bG:
	ez = j8
	goto bH
bI:
	eB = aU
	goto bJ
bP:
	eD = aV
	goto bQ
bW:
	eF = ay
	goto bX
b3:
	eH = aW
	goto b4
b9:
	kh = d
	goto ca
aQ:
	cH = ah
	goto aR
aS:
	R = d
	goto aT
aU:
	eK = a0
	goto aV
a1:
	eM = a1
	goto a2
a7:
	eO = a2
	goto a8
be:
	eQ = a3
	goto bf
}
