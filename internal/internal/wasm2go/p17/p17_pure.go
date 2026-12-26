package p17

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p11"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Z, p, aJ, q, aK, aa, aL, ab, ac, ad, aM, aN, r, aO, s int32
	var aP, t, aQ, aR, ae, u, aS, aT, g, aU, h, v, aV, w, aW, x int32
	var aX, y, aY, aZ, af, z, a0, a1, a2, A, a3, B, a4, C, a5, a6 int32
	var ag, D, a7, a8, i, a9, ba, bb, E, ah, F, bc, G, bd, ai, be int32
	var aj, ak, al, am, bf, bg, bh, an, j, H, ao, I, bi, J, bj, ap int32
	var bk, aq, ar, as, at, bl, k, K, au, bm, L, bn, c, bo, av, N int32
	var bp, O, bq, aw, br, ax, ay, az, bs, bt, bu, P, aA, bv, Q, bw int32
	var aB, R, bx, S, by, aC, bz, aD, aE, aF, aG, bA, bB, bC, bD, bE int32
	var T, aH, bF, U, bG, d, e, bH, bI, f, l, n, bJ, bK, V, bL int32
	var W, bM, X, bN, bO, Y, aI, bP, bQ, bR int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Z + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(aJ) {
		ab = p
		ac = Z
		ad = o
		goto f
	}
	q = p
g:
	m.StepsLeft = b - 1
	Fn4634(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = q
	ac = aL
	ad = aa
f:
	aM = 31520
	*(*uint16)(unsafe.Add(a, uint32(ac+ad)+16)) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aP) {
		ae = r
		u = s
		goto i
	}
	t = s
j:
	m.StepsLeft = b - 1
	Fn4634(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = aR
	u = t
i:
	aS = 10
	*(*uint8)(unsafe.Add(a, uint32(ae+u+15))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = u
	g = l2 + 1
	m.StepsLeft = b - 1
	Fn334(m, l0, g)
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
	if uint32(aV) <= uint32(h) {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn331(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bb&32 != 0 {
		goto m
	}
n:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(an)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		goto o
	}
	J = j
p:
	m.StepsLeft = b - 1
	Fn4634(m, l0, J)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = J
	ar = ap
	as = bk
q:
	if j != 0 {
		goto r
	}
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aq
	k = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if k == 0 {
		goto t
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bo == 287 {
		goto u
	}
	if c == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = aB + 3
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(bx) {
		aD = c
		aE = R
		aF = aB
		goto w
	}
	S = R
x:
	m.StepsLeft = b - 1
	Fn4634(m, l0, S)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = aC
	aE = S
	aF = bz
w:
	aG = aD + aF
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(aG)+18)) = uint8(bA)
	bB = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+16)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = aE
	m.StepsLeft = b - 1
	Fn333(m, l0, k, l2+2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn334(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto y
	}
	aH = 125
	bF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(bG) {
		f = U
		l = T
		n = aH
		goto c
	}
	d = U
	e = aH
b:
	m.StepsLeft = b - 1
	Fn4634(m, l0, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = d
	l = bI
	n = e
c:
	*(*uint8)(unsafe.Add(a, uint32(f+l+15))) = uint8(n)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = f
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(bK-1) {
		goto z
	}
A:
	h = h + 1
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
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aX) {
		af = w
		z = x
		goto C
	}
	y = x
D:
	m.StepsLeft = b - 1
	Fn4634(m, l0, y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = aZ
	z = y
C:
	a0 = 10
	*(*uint8)(unsafe.Add(a, uint32(af+z+15))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = z
	m.StepsLeft = b - 1
	Fn334(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(a4) {
		ag = A
		D = B
		goto F
	}
	C = B
G:
	m.StepsLeft = b - 1
	Fn4634(m, l0, C)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = a6
	D = C
F:
	a7 = 125
	*(*uint8)(unsafe.Add(a, uint32(ag+D+15))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = D
	m.StepsLeft = b
	return
B:
	y = 1
	goto D
E:
	C = 1
	goto G
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ah + 6
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bc) {
		aj = E
		ak = F
		al = ah
		goto I
	}
	G = F
J:
	m.StepsLeft = b - 1
	Fn4634(m, l0, G)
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
I:
	am = aj + al
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(am)+20)) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ak
	goto n
H:
	G = 6
	goto J
o:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ao + j
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bi) {
		aq = I
		ar = H
		as = ao
		goto q
	}
	J = I
	goto p
r:
	at = 16
	base.MemoryCopy(m, ar+as+at, an+at, j)
	goto s
d:
	d = 1
	e = 59
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto d
	}
	au = 59
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bn) <= uint32(L) {
		d = L
		e = au
		goto b
	}
	f = L
	l = K
	n = au
	goto c
u:
	if c == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = av + 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bp) {
		ax = c
		ay = N
		az = av
		goto L
	}
	O = N
M:
	m.StepsLeft = b - 1
	Fn4634(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = O
	az = br
L:
	*(*int32)(unsafe.Add(a, uint32(ax+az)+16)) = 540949792
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn329(m, l0, bt, 0, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto d
	}
	aA = 59
	bv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) <= uint32(Q) {
		d = Q
		e = aA
		goto b
	}
	f = Q
	l = P
	n = aA
	goto c
K:
	O = 4
	goto M
v:
	S = 3
	goto x
y:
	d = 1
	e = 125
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(bM) {
		Y = W
		aI = V
		goto O
	}
	X = W
P:
	m.StepsLeft = b - 1
	Fn4634(m, l0, X)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = X
	aI = bO
O:
	bP = 10
	*(*uint8)(unsafe.Add(a, uint32(Y+aI+15))) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = Y
	m.StepsLeft = b - 1
	Fn334(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto A
N:
	X = 1
	goto P
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, aj, f, H, I, v, ak, al, g, J, K, L, w, N, h, o int32
	var d, am, an, p, c, e, O, P, ao, q, ap, r, aq, Q, s, ar int32
	var x, i, R, S, T, U, y, V, W, X, z, Y, Z, as, l, aa int32
	var ab, j, A, ac, ad, at, au, av, aw, ae, ax, af, ag, ay, k, t int32
	var u, B, ah, az, C, aA, aB, aC, aD, ai, D, E, F, n int32
	G = 0
	aj = m.G0
	f = aj - 32
	m.G0 = f
	H = 8439040
	I = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if I == -2 {
		c = H
		e = G
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = I
	v = 1
	ak = *(*int32)(unsafe.Add(b, uint32(l2)))
	al = int32(*(*int16)(unsafe.Add(b, uint32(ak))))
	g = int32(*(*int16)(unsafe.Add(b, uint32(al<<(uint(v)%32))+uint32(_consts[4]))))
	if g == -1077 {
		goto f
	}
	J = 185
	K = 11224 - g
	if J <= K {
		goto i
	}
	L = K
j:
	w = 0
	if w < g {
		goto k
	}
	N = w
l:
	h = (w - g) & (g >> 31)
	o = N << 1
	d = G
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < L {
		goto n
	}
	switch d + 2 {
	case 0:
		n = d
		goto b
	default:
	case 2:
		goto f
	}
	switch d + 3 {
	case 0:
		n = -2
		goto b
	default:
		c = H
		e = d + 1
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	}
a:
	O = 0
	if O < e {
		goto s
	}
	P = O
t:
	if c&3 == 0 {
		i = c
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ao == 0 {
		goto u
	}
	q = c + 1
	if q&3 == 0 {
		i = q
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ap == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		i = r
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aq == 0 {
		l = r
		goto d
	}
	Q = 3
	s = c + Q
	if s&Q == 0 {
		i = s
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ar == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	i = x
c:
	R = i - 5
	S = i - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 4
	U = R + T
	y = S + T
	V = *(*int32)(unsafe.Add(b, uint32(y)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = y
		goto v
	}
	X = U
	z = y
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 1
	Z = X + Y
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if as != 0 {
		X = Z
		z = z + Y
		goto w
	}
	l = Z
d:
	aa = l - c
x:
	ab = 1
	j = aa - e<<(uint(ab)%32) + ab
	A = f
	ac = P + 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = ac - 1
	if ad == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(b, uint32(A)))
	au = *(*int32)(unsafe.Add(b, uint32(at<<2)+uint32(_consts[5])))
	m.StepsLeft = a - 1
	av = Fn351(m, 0, au)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	ae = av + j
	if base.B2i32(ae < j) == 0 {
		j = ae
		A = A + 4
		ac = ad
		goto y
	}
	n = -2
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return n
f:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = -2
	c = 8433746
	e = v
	goto a
i:
	L = J
	goto j
k:
	N = g
	goto l
n:
	if h == 1 {
		p = d
		goto e
	}
	am = int32(*(*int16)(unsafe.Add(b, uint32(o)+uint32(_consts[6]))))
	if h != am {
		p = d
		goto e
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(o)+uint32(_consts[7]))))
	if an == 64929 {
		p = d
		goto e
	}
	if d == 4 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(f|4+d<<2))) = h
	p = d + 1
e:
	h = h + 1
	o = o + 2
	d = p
	goto m
A:
	c = 8433746
	e = v
	goto a
r:
	c = 8430330
	e = 5
	goto a
q:
	c = 8430390
	e = 4
	goto a
p:
	c = 8430505
	e = 3
	goto a
o:
	c = 8431698
	e = 2
	goto a
s:
	P = e
	goto t
u:
	aa = 0
	goto x
z:
	ax = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ax < j {
		goto B
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = 0
	t = ay
	u = c
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(B)
	if B != 37 {
		goto D
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(u)+1)))
	if base.B2i32(az != 115)|base.B2i32(e <= k) == 0 {
		goto E
	}
	ai = 1
	D = k
	E = ai
	F = ai
h:
	k = D
	t = t + F
	u = E + u
	goto C
g:
	m.StepsLeft = a
	return 0
B:
	af = j << 1
	if af < j {
		goto F
	}
	ag = af
G:
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	n = -1
	goto b
F:
	ag = 2147483647
	goto G
D:
	ah = 1
	if B != 0 {
		D = k
		E = ah
		F = ah
		goto h
	}
	n = 0
	goto b
E:
	C = 2
	aA = *(*int32)(unsafe.Add(b, uint32(f+k<<(uint(C)%32))))
	aB = *(*int32)(unsafe.Add(b, uint32(aA<<(uint(C)%32))+uint32(_consts[5])))
	m.StepsLeft = a - 1
	aC = Fn351(m, t, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	D = k + 1
	E = C
	F = aC
	goto h
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, c, aJ, n, B, bM, bN, aK, aL, S, T, U, V, bO, bP, aM int32
	var aN, W, aO, bQ, bR, bS, bT, aP, bU, C, bV, aQ, aR, X, Y, Z int32
	var aa, bW, bX, aS, aT, ab, bY, D, aU, bZ, E, b0, o, p, b1, aV int32
	var b2, aW, g, aX, b3, b4, ac, ad, b5, aY, ae, aZ, F, G, b6, a0 int32
	var b7, b8, a1, af, a2, ag, H, b9, a3, ca, cb, cc, cd, ah, q, I int32
	var a4, ai, ce, J, a5, r, cf, aj, ak, a6, a7, i, K, cg, ch, a8 int32
	var j, ci, cj, ck, cl, cm, cn, co, cp, L, N, cq, s, t, cr, a9 int32
	var cs, ba, h, O, bb, bc, bd, al, u, am, v, an, be, ct, cu, ao int32
	var bf, bg, bh, ap, aq, cv, cw, cx, bi, bj, bk, ar, w, as, x, at int32
	var bl, cy, cz, au, bm, bn, bo, av, aw, cA, cB, cC, bp, ax, bq, y int32
	var cD, cE, br, bs, z, bt, bu, cF, bv, cG, cH, cI, cJ, cK, P, k int32
	var ay, bw, Q, bx, d, az, A, e, by, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, f, bz, l, cT, bA, aA, cU, bB, aB, cV, bC, aC, cW, bD, aD int32
	var cX, bE, aE, cY, bF, bG, cZ, aF, bH, c0, bI, bJ, R, c1, aG, c2 int32
	var c3, aH, bK, c4, c5, c6, aI, c7, c8 int32
	_ = b3
	bL = m.G0
	c = bL - 32
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aJ != 0 {
		goto z
	}
	n = l4
A:
	switch l3 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
z:
	n = aJ
	goto A
h:
	P = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = br + P
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bw = 0
	if base.B2i32(base.B2i32(ay == 9)|base.B2i32(ay == 61) == bw)&base.B2i32(ay != 32) == bw {
		goto F
	}
	Q = z - P - 4
	bx = 0
	d = 5381
	az = bx
	A = bx
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + az
	by = Q + A
	if 8 <= uint32(by) {
		goto H
	}
	l = k - A
	switch by - 1 {
	case 0:
		goto I
	case 1:
		bE = d
		aE = l
		goto i
	case 2:
		goto J
	case 3:
		bC = d
		aC = l
		goto j
	case 4:
		goto K
	case 5:
		bA = d
		aA = l
		goto k
	case 6:
		goto L
	default:
		aF = d
	}
M:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bI = bH + (c0|aF)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == -1 {
		goto O
	}
	R = bJ + bH
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c1 != aF|-2147483648 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aG == 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if c2 != Q {
		goto e
	}
	m.StepsLeft = b - 1
	c3 = Fn6131(m, aG+16, k, Q)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		aH = R
		goto l
	}
e:
	bI = R + 12
	goto N
m:
	cK = 0
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(cK)
	goto b
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.StepsLeft = b - 1
	cH = Fn4620(m, bv+16, cG)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cH
	m.StepsLeft = b - 1
	Fn85(m, 11164816, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < 4 {
		goto m
	}
	bb = h + 16
	bc = 8529440
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bd != 0 {
		goto Q
	}
	bh = bc
R:
	ap = bh
	aq = 0
n:
	m.StepsLeft = b - 1
	cv = Fn6049(m, aq)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	m.StepsLeft = b - 1
	cx = Fn6049(m, cw)
	a = m.M
	b = m.StepsLeft
	if cv-cx == 0 {
		goto S
	}
	bj = 8520342
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bk != 0 {
		goto T
	}
	bo = bj
U:
	av = bo
	aw = 0
o:
	m.StepsLeft = b - 1
	cA = Fn6049(m, aw)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b - 1
	cC = Fn6049(m, cB)
	a = m.M
	b = m.StepsLeft
	if cA-cC != 0 {
		goto m
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bp)
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(bp)
	ax = h + 20
	bq = O - 4
	y = ax
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(ax+bq) {
		goto W
	}
	br = ax
	bs = bq
X:
	if bs == 0 {
		goto b
	}
	z = O
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 4 {
		goto h
	}
	bt = h + 15 + z
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if base.B2i32(bu != 92)&base.B2i32(bu != 47) != 0 {
		goto h
	}
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(cF)
	z = z - 1
	goto Y
D:
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aX == 0 {
		goto Z
	}
	ac = aX
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ad+(b5|ac)<<2)))
	if aY == -1 {
		goto p
	}
	ae = aY + ad
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aZ == g {
		ag = ae
		goto q
	}
	F = ae
	G = aZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if base.B2i32(G == 0)|base.B2i32(b6 != ac) != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a0 != b7 {
		goto r
	}
	m.StepsLeft = b - 1
	b8 = Fn6131(m, G+16, g+16, a0)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		ag = F
		goto q
	}
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a1 == -1 {
		goto p
	}
	af = a1 + ad
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a2 != g {
		F = af
		G = a2
		goto ab
	}
	ag = af
q:
	H = ag
ac:
	if H != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	a3 = Fn6155(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	m.StepsLeft = b - 1
	Fn4429(m, a3, 8, 135, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cc = Fn4453(m, n, cb, c+8)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ah = cc
af:
	if l2 == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ai {
		goto d
	}
	if ai <= 47 {
		goto ag
	}
ah:
	J = q + 16
	a5 = c + 28
	r = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aj = base.B2i32(cf == 45)
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J+aj))))
	if base.B2i32(ak == 48)&base.B2i32(2 <= uint32(I)) != 0 {
		j = r
		goto c
	}
	a6 = I - aj
	a7 = 10
	if base.B2i32(a7 < a6)|base.B2i32(a6 == a7)&base.B2i32(51 <= ak) != 0 {
		j = r
		goto c
	}
	i = ak - 48
	K = aj + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	if I == K {
		goto aj
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(J+K))))
	a8 = (ch - 48) & 255
	if 9 < uint32(a8) {
		j = r
		goto c
	}
	i = i*10 + a8
	K = K + 1
	goto ai
B:
	if l1 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bM != 0 {
		D = B
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bN == 9 {
		goto ak
	}
	C = B
al:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bV != 14 {
		D = C
		goto f
	}
	aQ = C + 16
	aR = 8455568
	if aQ == aR {
		goto am
	}
	X = aQ
	Y = aR
	Z = 14
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto ao
	}
	aa = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[11]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[11]))))
	if aS == aT {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto an
	}
	ab = aS - aT
t:
	if ab == 0 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = bY
f:
	m.StepsLeft = b - 1
	aU = Fn4453(m, n, D, l1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(aU)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if b0&64 != 0 {
		goto ap
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	p = Fn4614(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	aV = p + 16
	if o != 0 {
		goto aq
	}
ar:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aV))) = uint8(b2)
	aW = p
as:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW
	goto b
ak:
	aK = B + 16
	aL = 8455573
	if aK == aL {
		goto at
	}
	S = aK
	T = aL
	U = 9
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto av
	}
	V = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[11]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[11]))))
	if aM == aN {
		S = S + V
		T = T + V
		U = U - V
		goto au
	}
	W = aM - aN
u:
	if W == 0 {
		goto aw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bU != 0 {
		D = aP
		goto f
	}
	C = aP
	goto al
at:
	W = 0
	goto u
av:
	W = 0
	goto u
aw:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m.StepsLeft = b - 1
	bR = Fn4620(m, aO+16, bQ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	m.StepsLeft = b - 1
	Fn85(m, 11164844, c+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
am:
	ab = 0
	goto t
ao:
	ab = 0
	goto t
ap:
	aW = E
	goto as
aq:
	base.MemoryCopy(m, aV, E+16, o)
	goto ar
Z:
	m.StepsLeft = b - 1
	b3 = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = b4
	goto aa
p:
	H = 0
	goto ac
ad:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if b9 == 7 {
		ah = H
		goto af
	}
	goto ae
v:
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if cq&64 != 0 {
		goto ax
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	t = Fn4614(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	a9 = t + 16
	if s != 0 {
		goto ay
	}
az:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(s+a9))) = uint8(cs)
	ba = t
	goto v
s:
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	co = Fn4465(m, cn, l1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	L = co
	goto g
d:
	m.StepsLeft = b - 1
	cl = Fn4453(m, a4, q, l1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	L = cl
	goto g
ag:
	if ai != 45 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((ce-58)&255) < 246 {
		goto d
	}
	goto ah
aA:
	if j == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	cj = Fn4467(m, a4, ci, l1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	L = cj
	goto g
c:
	goto aA
aj:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cg == 45 {
		goto aB
	}
	if i < 0 {
		j = r
		goto c
	}
aC:
	j = 1
	goto c
aB:
	if i-1 < 0 {
		j = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0 - i
	goto aC
ax:
	ba = N
	goto v
ay:
	base.MemoryCopy(m, a9, N+16, s)
	goto az
Q:
	al = h + 17
	u = bc
	am = 3
	v = bd
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	be = 0
	if base.B2i32(an == be)|base.B2i32(am == be) != 0 {
		ap = u
		aq = v
		goto n
	}
	if v != an {
		goto aE
	}
aF:
	ao = 1
	bf = u + ao
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bg != 0 {
		al = al + ao
		u = bf
		am = am - ao
		v = bg
		goto aD
	}
	bh = bf
	goto R
aE:
	m.StepsLeft = b - 1
	ct = Fn6049(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn6049(m, an)
	a = m.M
	b = m.StepsLeft
	if ct != cu {
		ap = u
		aq = v
		goto n
	}
	goto aF
S:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(bi)
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(bi)
	br = h + 20
	bs = O - 4
	goto X
T:
	ar = h + 17
	w = bj
	as = 3
	x = bk
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bl = 0
	if base.B2i32(at == bl)|base.B2i32(as == bl) != 0 {
		av = w
		aw = x
		goto o
	}
	if x != at {
		goto aH
	}
aI:
	au = 1
	bm = w + au
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bn != 0 {
		ar = ar + au
		w = bm
		as = as - au
		x = bn
		goto aG
	}
	bo = bm
	goto U
aH:
	m.StepsLeft = b - 1
	cy = Fn6049(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn6049(m, at)
	a = m.M
	b = m.StepsLeft
	if cy != cz {
		av = w
		aw = x
		goto o
	}
	goto aI
W:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cE)
	y = y + 1
	goto V
F:
	P = P + 1
	goto E
aJ:
	if aH == 0 {
		goto aK
	}
	aI = aH
aL:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if c7 != 7 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, _consts[8])) = c8
	goto b
H:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	bz = 8
	d = cL + (cM+(cN+(cO+(cP+(cQ+(cR+(cS+d*f)*f)*f)*f)*f)*f)*f)*f
	az = az + bz
	A = A - bz
	goto G
w:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	aF = cZ + bF*33
	goto M
i:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bF = cY + bE*33
	bG = aE + 1
	goto w
x:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bE = cX + bD*33
	aE = aD + 1
	goto i
j:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bD = cW + bC*33
	aD = aC + 1
	goto x
y:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bC = cV + bB*33
	aC = aB + 1
	goto j
k:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bB = cU + bA*33
	aB = aA + 1
	goto y
L:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bA = cT + d*33
	aA = k - A + 1
	goto k
I:
	bF = d
	bG = l
	goto w
J:
	bD = d
	aD = l
	goto x
K:
	bB = d
	aB = l
	goto y
l:
	goto aJ
O:
	aH = 0
	goto l
aK:
	m.StepsLeft = b - 1
	bK = Fn6155(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	m.StepsLeft = b - 1
	Fn4429(m, bK, 8, 135, 1)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c5 = Fn4459(m, l4, k, Q, c+8)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aI = c5
	goto aL
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, c, ag, bM, bN, bO, bP, bQ, i, bR, a0, a1, bS, ah, a2, bT int32
	var ai, C, a3, J, bU, aj, K, bV, bW, ak, L, bX, bY, N, bZ, g int32
	var b0, d, al, am, an, l, ao, b1, a4, O, ap, b2, b3, P, aq, b4 int32
	var b5, Q, a5, n, b6, f, a6, o, p, ar, b7, a7, R, as, b8, b9 int32
	var S, at, ca, cb, q, au, av, a8, cc, cd, aw, ax, a9, ce, cf, ay int32
	var cg, r, ch, s, az, ba, ci, cj, bb, bc, ck, D, cl, cm, cn, bd int32
	var be, co, T, cp, cq, bf, bg, cr, cs, U, aA, ct, bh, cu, bi, bj int32
	var aB, aC, cv, t, cw, cx, cy, e, cz, E, cA, cB, aD, aE, u, aF int32
	var cC, bk, bl, V, aG, cD, cE, bm, W, aH, cF, cG, X, bn, cH, bo int32
	var F, cI, cJ, cK, v, w, x, aI, cL, bp, Y, aJ, cM, cN, Z, aK int32
	var cO, cP, y, aL, aM, bq, cQ, cR, aN, aO, br, cS, cT, aP, cU, cV int32
	var G, cW, cX, cY, cZ, c0, z, A, c1, bs, c2, c3, c4, c5, j, c6 int32
	var bt, c7, bu, c8, c9, da, bv, db, dc, dd, de, bw, df, dg, bx, dh int32
	var by, di, dj, dk, aa, dl, dm, dn, bz, do, dp, h, dq, bA, k, H int32
	var bB, aQ, aR, dr, bC, ds, bD, dt, du, dv, ab, bE, dw, bF, dx, B int32
	var bG, I, dy, ac, aS, dz, dA, ad, aT, dB, dC, bH, aU, dD, dE, dF int32
	var dG, dH, aV, ae, dI, aW, dJ, dK, aX, aY, bI, dL, dM, dN, dO, bJ int32
	var af, aZ, dP, bK int32
	var dQ, dR, dS int64
	bL = m.G0
	c = bL - 144
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bM != 7 {
		goto N
	}
	i = ag
O:
	base.MemoryCopy(m, c+24, l0, int32(48))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bR != 0 {
		goto P
	}
	bK = 0
Q:
	m.G0 = c + 144
	m.StepsLeft = b
	return bK
N:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+56))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ == 0 {
		i = bP
		goto O
	}
a:
	m.StepsLeft = b
	return 0
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a0
	if l2 == a0 {
		ai = 2
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a1
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bS
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ah
	a2 = 3
	if a1&65280 == 0 {
		ai = a2
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT + 1
	ai = a2
o:
	C = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 96
	a3 = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bU&4 != 0 {
		goto R
	}
	ak = 8
	L = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == J {
		N = J
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+ak))))
	if bY != 0 {
		goto T
	}
	ak = ak + 24
	L = L + 1
	goto S
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	g = Fn4445(m, i, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = i
	al = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = c + 76
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(l) < uint32(an) {
		goto W
	}
	ao = l
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = b1 & 4
	if a4 != 0 {
		goto Y
	}
	P = l
	aq = l*24 + 8
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == ao {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+aq))))
	if b5 != 0 {
		Q = P
		goto p
	}
	P = P + 1
	aq = aq + 24
	goto Z
d:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = N
	goto U
R:
	aj = 8
	K = a3
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == J {
		N = J
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+aj))))
	if bW == 0 {
		aj = aj + 16
		K = K + 1
		goto aa
	}
	N = K
	goto d
T:
	N = L
	goto d
f:
	if l2 != 0 {
		goto ab
	}
ac:
	dK = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = dK + g*12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 4294967293 < uint32(aY-1) {
		goto q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+10)))
	if bI == 255 {
		goto q
	}
	dL = bI - 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+10)) = uint8(dL)
q:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if g != dM {
		goto ad
	}
ae:
	dN = *(*int32)(unsafe.Add(a, _consts[14]))
	if dN-1 == g {
		goto af
	}
ag:
	bK = aW
	goto Q
ah:
	aW = -1
	goto f
g:
	if n == 0 {
		aW = al
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b6 != 12 {
		e = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a6 == 10 {
		e = f
		goto b
	}
	if a6 == 0 {
		goto ai
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cg != 8 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if ch&64 != 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+180))
	bf = *(*int32)(unsafe.Add(a, uint32(cq+(f-r-32)>>2)))
	if bf != 0 {
		aC = bf
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)+100))
	U = cs
	aA = cr * 24
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto al
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if ct != 0 {
		goto am
	}
an:
	bi = 24
	U = U + bi
	aA = aA - bi
	goto ak
W:
	ao = an
	goto X
e:
	n = 0
	goto g
p:
	if uint32(an) <= uint32(Q) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 != 0 {
		goto ao
	}
	n = a5 + Q*24
	goto g
Y:
	O = l
	ap = l<<4 | 8
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == ao {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ap))))
	if b3 != 0 {
		Q = O
		goto p
	}
	O = O + 1
	ap = ap + 16
	goto ap
ao:
	n = a5 + Q<<4
	goto g
h:
	goto ah
i:
	dI = *(*int32)(unsafe.Add(a, _consts[15]))
	if dI == 0 {
		d = aV
		al = ae
		goto V
	}
	aW = ae
	goto f
b:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cz != 10 {
		goto aq
	}
ar:
	aD = c + 76
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(u) < uint32(aE) {
		goto as
	}
	aF = u
at:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = cC & 4
	if bk != 0 {
		goto au
	}
	bm = 1
	W = u
	aH = u*24 + 8
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aF {
		v = bm
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+aH))))
	if cG != 0 {
		X = W
		bn = bm
		goto s
	}
	W = W + 1
	aH = aH + 24
	goto av
ai:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(p) < uint32(o) {
		goto aw
	}
	ar = p
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = b7 & 4
	if a7 != 0 {
		goto ay
	}
	S = p
	at = p*24 + 8
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == ar {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+at))))
	if cb != 0 {
		q = S
		goto t
	}
	S = S + 1
	at = at + 24
	goto az
u:
	aV = d
	ae = al
	goto i
aw:
	ar = o
	goto ax
j:
	goto u
t:
	if uint32(o) <= uint32(q) {
		goto j
	}
	if a7 != 0 {
		goto aA
	}
	aw = q
	ax = q*24 + 32
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == o-1 {
		goto v
	}
	a9 = aw + 1
	ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+ax))))
	if cf == 0 {
		aw = a9
		ax = ax + 24
		goto aB
	}
	ay = a9
w:
	*(*int32)(unsafe.Add(a, uint32(am))) = ay
	goto u
ay:
	R = p
	as = p<<4 | 8
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == ar {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+as))))
	if b9 != 0 {
		q = R
		goto t
	}
	R = R + 1
	as = as + 16
	goto aC
v:
	ay = o
	goto w
aA:
	au = q
	av = q<<4 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == o-1 {
		goto v
	}
	a8 = au + 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+av))))
	if cd == 0 {
		au = a8
		av = av + 16
		goto aD
	}
	ay = a8
	goto w
r:
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if cv&33554431 == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 111669149697
	dQ = *(*int64)(unsafe.Add(a, uint32(f)))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn2964(m, t+24, aC)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = f
	goto b
x:
	if aB == 0 {
		e = f
		goto b
	}
	aC = aB
	goto r
aj:
	s = r
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = (f - s - 32) >> 4
	if az < 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if ci <= az {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ba)+180))
	bb = *(*int32)(unsafe.Add(a, uint32(cj+az<<2)))
	if bb == 0 {
		be = s
		goto z
	}
	T = bb
k:
	aB = T
	goto x
z:
	m.StepsLeft = b - 1
	co = Fn2637(m, be, f)
	a = m.M
	b = m.StepsLeft
	T = co
	goto k
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+180))
	bd = *(*int32)(unsafe.Add(a, uint32(cn+(f-D-32)>>2)))
	if bd != 0 {
		T = bd
		goto k
	}
	be = D
	goto z
y:
	bc = 0
	ck = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ck < bc {
		T = bc
		goto k
	}
	m.StepsLeft = b - 1
	D = Fn70(m, s)
	a = m.M
	b = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+15)))
	if cl&64 != 0 {
		s = D
		goto aE
	}
	goto aF
aG:
	aB = bj
	goto x
A:
	goto aG
al:
	bj = 0
	goto A
am:
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	cu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cu == f-r {
		bj = bh
		goto A
	}
	goto an
aq:
	m.StepsLeft = b - 1
	E = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 111669149697
	dR = *(*int64)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	goto ar
aH:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(x) < uint32(w) {
		goto aI
	}
	aI = x
aJ:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = cL & 4
	if bp != 0 {
		goto aK
	}
	Z = x
	aK = x*24 + 8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == aI {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+aK))))
	if cP != 0 {
		y = Z
		goto B
	}
	Z = Z + 1
	aK = aK + 24
	goto aL
as:
	aF = aE
	goto at
c:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	goto aH
s:
	if uint32(aE) <= uint32(X) {
		v = bn
		goto c
	}
	if bk != 0 {
		goto aM
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = cH + X*24
	F = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if F != 0 {
		goto aN
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	*(*int32)(unsafe.Add(a, uint32(C))) = cK
aO:
	v = 4
	goto c
au:
	bl = 1
	V = u
	aG = u<<4 | 8
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aF {
		v = bl
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+aG))))
	if cE != 0 {
		X = V
		bn = bl
		goto s
	}
	V = V + 1
	aG = aG + 16
	goto aP
aM:
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	goto aO
aN:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cI&64 == 0 {
		cJ = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(F))) = cJ + 1
		v = 262
		goto c
	}
	v = 6
	goto c
C:
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(cU+g*12)+4)) = cV
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 == 0 {
		goto D
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if cW != 7 {
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cX
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cZ == 10 {
		goto aQ
	}
	z = e
aR:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(c1) < 2 {
		goto aS
	}
	m.StepsLeft = b - 1
	bs = Fn4449(m, A)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if c3&64 != 0 {
		j = bs
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c4 - 1
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	j = c5
E:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c6&32 == 0 {
		goto aT
	}
	bw = 0
	m.StepsLeft = b - 1
	Fn4551(m, bw, 8502164, bw)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto h
aI:
	aI = w
	goto aJ
l:
	goto C
B:
	if uint32(w) <= uint32(y) {
		goto l
	}
	if bp != 0 {
		goto aU
	}
	aN = y
	aO = y*24 + 32
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == w-1 {
		goto F
	}
	br = aN + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+aO))))
	if cT == 0 {
		aN = br
		aO = aO + 24
		goto aV
	}
	aP = br
G:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aP
	goto C
aK:
	Y = x
	aJ = x<<4 | 8
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aI {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aJ))))
	if cN != 0 {
		y = Y
		goto B
	}
	Y = Y + 1
	aJ = aJ + 16
	goto aW
F:
	aP = w
	goto G
aU:
	aL = y
	aM = y<<4 + 24
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == w-1 {
		goto F
	}
	bq = aL + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+aM))))
	if cR == 0 {
		aL = bq
		aM = aM + 16
		goto aX
	}
	aP = bq
	goto G
H:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if dl != 0 {
		goto aY
	}
aZ:
	if aa == -1 {
		goto h
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch dn - 7 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	m.StepsLeft = b - 1
	Fn4553(m, 8408695, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = G
	dg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dg
	if bx&65280 != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	by = Fn4109(m, c+24, l0+48)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if by == 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn4337(m, c+96)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aa = by
	goto H
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	z = c0 + 8
	goto aR
aS:
	j = A
	goto E
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = c7 + bu
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c8 | 32
	m.StepsLeft = b - 1
	c9 = Fn1007(m, l0, z, l2, bu)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	if db != 7 {
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if j != dc {
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dd & -33
I:
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aa = c9
	goto H
a2:
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dh + 1
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a5
aY:
	m.StepsLeft = b - 1
	Fn4337(m, C)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	goto aZ
a0:
	m.StepsLeft = b - 1
	dF = Fn4448(m, g, l1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = dH
	ae = aa
	goto i
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+56))
	m.StepsLeft = b - 1
	h = m.T0[dp].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[13]))
	k = bA + g*12
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == h {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g != bB {
		goto a6
	}
	ab = H
a7:
	if 4294967293 < uint32(ab-1) {
		goto J
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	if bE == 255 {
		goto J
	}
	dw = bE - 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+10)) = uint8(dw)
J:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bF != 255 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bG) < uint32(B) {
		goto ba
	}
	I = bG
bb:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dy&4 != 0 {
		goto bc
	}
	ad = B
	aT = B*24 + 8
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == I {
		aU = I
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aT))))
	if dC != 0 {
		bH = ad
		goto K
	}
	ad = ad + 1
	aT = aT + 24
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	aV = h
	ae = aa
	goto i
m:
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	goto be
a6:
	aQ = bB
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == aQ {
		m.StepsLeft = b - 1
		Fn4447(m, g)
		a = m.M
		b = m.StepsLeft
		dv = *(*int32)(unsafe.Add(a, uint32(k)))
		ab = dv
		goto a7
	}
	aR = bA + aQ*12
	dr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if h != dr {
		du = *(*int32)(unsafe.Add(a, uint32(aR)+8))
		aQ = du
		goto bf
	}
	if 4294967293 < uint32(H-1) {
		goto L
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+10)))
	if bC == 255 {
		goto L
	}
	ds = bC - 1
	*(*uint8)(unsafe.Add(a, uint32(H)+10)) = uint8(ds)
L:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bD != 255 {
		goto bg
	}
bh:
	dS = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dS
	m.StepsLeft = b - 1
	Fn4447(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
bg:
	dt = bD + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dt)
	goto bh
a8:
	dx = bF + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dx)
	goto a9
ba:
	I = B
	goto bb
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
	goto m
K:
	aU = bH
	goto n
bc:
	ac = B
	aS = B<<4 | 8
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == I {
		aU = I
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aS))))
	if dA != 0 {
		bH = ac
		goto K
	}
	ac = ac + 1
	aS = aS + 16
	goto bi
ab:
	m.StepsLeft = b - 1
	Fn4337(m, c+128)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4447(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	dO = *(*int32)(unsafe.Add(a, _consts[13]))
	bJ = 12
	af = g
	aZ = dO + g*bJ - bJ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto M
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dP != 0 {
		goto M
	}
	af = af - 1
	aZ = aZ - 12
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[14])) = af
	goto ag
M:
	goto bk
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, a7, aj, a8, ak, a9, ba, c, al, am, an, bb, l, bc, ao int32
	var bd, be, bf, bg, bh, g, bi, ap, bj, C, aq, ar, as, at, bk, au int32
	var av, aw, bl, bm, bn, t, bo, ax, u, h, i, D, bp, ay, n, bq int32
	var az, br, bs, E, bt, bu, aA, aB, aC, bv, bw, bx, j, v, F, by int32
	var G, aD, aE, aF, aG, aH, o, d, e, H, I, bz, aI, p, bA, aJ int32
	var bB, bC, J, bD, K, bE, bF, bG, w, L, bH, aK, bI, aL, bJ, N int32
	var bK, bL, bM, k, x, O, bN, P, aM, aN, aO, aP, Q, aQ, aR, aS int32
	var R, bO, S, aT, aU, aV, aW, bP, aX, aY, aZ, bQ, a0, bR, bS, a1 int32
	var T, f, q, U, V, bT, bU, W, bV, bW, a2, bX, a3, X, Y, bY int32
	var r, a4, y, bZ, Z, z, b0, b1, aa, A, b2, b3, B, b4, s, a5 int32
	var b5, b6, ab, ac, b7, a6, b8, ad, ae, af, ag, b9 int32
	var ca, cb, cc int64
	ah = 0
	ai = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != ai {
		goto j
	}
	ak = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 10 {
		goto k
	}
	c = ak
l:
	al = 1
	am = 6
	an = 9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(bc) {
		goto m
	}
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bh
o:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj&4 != 0 {
		goto p
	}
	S = 8
	aT = ap + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT - 1
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = S + 24
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+S))))
	if bP == 0 {
		S = aW
		aT = aU
		goto q
	}
	aX = aW + aV
	aY = aX - 32
	cb = *(*int64)(unsafe.Add(a, uint32(aY)))
	aZ = aX - 24
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l1))) = cb
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4471(m, bR, aY)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	a1 = 0
	T = a1
	f = a0
	q = a1
	U = 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(T) < uint32(bT) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = f
	if q == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4437(m, bY)
	a = m.M
	b = m.StepsLeft
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bZ&4 != 0 {
		goto t
	}
	aa = 8
	A = a4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == y {
		B = y
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+aa))))
	if b3 != 0 {
		goto v
	}
	aa = aa + 24
	A = A + 1
	goto u
d:
	m.StepsLeft = b - 1
	Fn2807(m, ae, af, 0, ad, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	aj = 1
	m.StepsLeft = b - 1
	Fn2806(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		ad = 0
		ae = ai
		af = ah
		ag = ah
		goto d
	}
b:
	m.StepsLeft = b
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = ba + 8
	goto l
m:
	m.StepsLeft = b - 1
	ao = Fn4449(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if be&64 != 0 {
		g = ao
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	goto n
a:
	m.StepsLeft = b
	return
p:
	C = 8
	aq = ap + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - 1
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = C + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as+C))))
	if bk == 0 {
		C = at
		aq = ar
		goto w
	}
	au = at + as
	av = au - 24
	ca = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = au - 16
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l1))) = ca
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4470(m, bm, av)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if bo == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bx = *(*int32)(unsafe.Add(a, _consts[13]))
	j = bw
	v = bx
	F = bv * 12
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto z
	}
	aH = 0
	o = aH
	d = aH
	e = j
	H = 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(bz) <= uint32(o) {
		aS = I
		R = d
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	p = aI + H
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bA != 0 {
		goto B
	}
	aQ = d
	aR = e
C:
	o = o + 1
	d = aQ
	e = aR
	H = H + 16
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO)+36)) = R
	goto e
x:
	ax = 0
	u = ax
	h = t
	i = ax
	D = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bp) <= uint32(u) {
		aS = h
		R = i
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = ay + D
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 0 {
		goto E
	}
	aB = h
	aC = i
F:
	u = u + 1
	h = aB
	i = aC
	D = D + 16
	goto D
E:
	if u != i {
		goto G
	}
	aA = h
H:
	aB = aA
	aC = i + 1
	goto F
G:
	az = 4
	br = *(*int32)(unsafe.Add(a, uint32(n-az)))
	bs = *(*int32)(unsafe.Add(a, uint32(n-8)))
	E = ay + i<<(uint(az)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bu
	goto H
z:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if t == by {
		goto I
	}
	aF = j
J:
	aG = 12
	j = aF
	v = v + aG
	F = F - aG
	goto y
I:
	G = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(G) < uint32(j) {
		goto K
	}
	aD = j
L:
	if uint32(G) < 0 {
		goto M
	}
	aE = aD
N:
	aF = aE
	goto J
K:
	aD = G
	goto L
M:
	aE = j
	goto N
B:
	if o == d {
		Q = e
		goto g
	}
	aJ = 4
	bB = *(*int32)(unsafe.Add(a, uint32(p-aJ)))
	bC = *(*int32)(unsafe.Add(a, uint32(p-8)))
	J = aI + d<<(uint(aJ)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if o != e {
		Q = e
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if bE != 0 {
		goto O
	}
	N = K
P:
	bK = *(*int32)(unsafe.Add(a, _consts[14]))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	k = bL
	x = bM
	O = bK * 12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto R
	}
	Q = k
g:
	aQ = d + 1
	aR = Q
	goto C
O:
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	w = bG
	L = bF * 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bJ
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if bH != K {
		goto h
	}
	aK = w + 4
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bI != e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
h:
	aL = 12
	w = w + aL
	L = L - aL
	goto S
R:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == bN {
		goto T
	}
	aO = k
U:
	aP = 12
	k = aO
	x = x + aP
	O = O - aP
	goto Q
T:
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(P) < uint32(k) {
		goto V
	}
	aM = k
W:
	if uint32(P) < uint32(e+1) {
		goto X
	}
	aN = aM
Y:
	aO = aN
	goto U
V:
	aM = P
	goto W
X:
	aN = k
	goto Y
s:
	bU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = bU + U
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W-12))))
	if bV == 0 {
		X = f
		Y = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW != 0 {
		X = f
		Y = q
		goto i
	}
	a2 = W - 4
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if f != bX {
		goto Z
	}
	a3 = q
aa:
	X = f + 1
	Y = a3
i:
	T = T + 1
	f = X
	q = Y
	U = U + 24
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = 1
	goto aa
ab:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 != 10 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a5 - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	if a6&65280 == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = B
	goto ab
t:
	Z = 8
	z = a4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == y {
		B = y
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+Z))))
	if b1 == 0 {
		Z = Z + 16
		z = z + 1
		goto ad
	}
	B = z
	goto c
v:
	B = A
	goto c
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l1))) = cc
	m.StepsLeft = b - 1
	Fn4605(m, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn1048(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aq, c, ar, K, as, k, L, at, r, au, N, O, av, aw, ax int32
	var n, ay, P, s, o, Q, az, R, aA, t, d, aB, S, aC, T, aD int32
	var U, aE, aF, aG, e, aH, V, W, u, p, v, aI, w, aJ, aK, X int32
	var aL, Y, f, aM, Z, aN, i, l, x, j, aa, aO, aP, ab, aQ, aR int32
	var ac, ad, ae, af, aS, aT, aU, g, aV, ag, ah, y, q, z, aW, aX int32
	var ai, aj, A, aY, aZ, a0, a1, B, a2, a3, h, C, a4, ak, a5, al int32
	var a6, am, a7, a8, a9, ba, an, bb, ao, ap, D, bc, bd, be, E, bf int32
	var bg, F, G, H, I, bh int32
	var bi, bj, bk int64
	_, _, _, _ = aZ, a7, a9, bd
	J = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 3 {
		goto e
	}
	k = l0 + 48
	L = 9
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at != 7 {
		goto f
	}
	r = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 4 {
		goto g
	}
	O = 2
	m.StepsLeft = b - 1
	av = Fn2822(m, r, c+12, O)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ax
i:
	if uint32(n-33554433) < 4227858431 {
		goto j
	}
	P = n >> 31
	s = n ^ P - P
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if s <= Q {
		goto k
	}
	t = l0 + 80
	d = s - Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aB != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	T = Fn4431(m, s)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aE&4 != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX < 0 {
		goto o
	}
	B = U
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	h = a3
	C = a2 * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb <= 0 {
		goto b
	}
	ao = 0
	if ao < d {
		goto s
	}
	ap = ao
t:
	D = ap
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bd = Fn4466(m, bc, t)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	D = D - 1
	goto u
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, G, I, 0, F, H)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
e:
	K = 3
	m.StepsLeft = b - 1
	Fn2806(m, K, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		F = 0
		G = 1
		H = J
		I = J
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	F = 6
	G = L
	H = k
	I = 1
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	n = N
	goto i
h:
	F = 0
	G = L
	H = r
	I = O
	goto c
j:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8476491, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if R&65280 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + d
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	E = ag + y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bg + (E - bf)
	goto b
n:
	m.StepsLeft = b - 1
	Fn4434(m, T)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG < 0 {
		goto w
	}
x:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(X)+20))
	Y = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+16))
	i = aN
	l = aM + Z<<(uint(Y)%32)
	x = aL << (uint(Y) % 32)
	j = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = j
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aT + (j - aS)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aU <= af {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ah = 0
	if ah < d {
		goto A
	}
	y = ah
B:
	q = aV + ag<<4
	z = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aW
	*(*int64)(unsafe.Add(a, uint32(q))) = bk
	q = q + 16
	z = z - 1
	goto C
w:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = 0
	if W < d {
		goto D
	}
	u = W
E:
	p = aH + V<<4
	v = u
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	w = V + u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aK + (w - aJ)
	goto x
D:
	u = d
	goto E
G:
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aI
	*(*int64)(unsafe.Add(a, uint32(p))) = bi
	p = p + 16
	v = v - 1
	goto F
z:
	aa = i + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aO != 0 {
		goto H
	}
	ac = l
	ad = j
I:
	ae = 16
	i = i + ae
	l = ac
	x = x - ae
	j = ad
	goto y
H:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aP != 0 {
		goto J
	}
K:
	bj = *(*int64)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	ac = l + 16
	ad = j + 1
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ + 1
	goto K
A:
	y = d
	goto B
o:
	ai = 0
	if ai < d {
		goto L
	}
	aj = ai
M:
	A = aj
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = a1
	goto p
L:
	aj = d
	goto M
O:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aZ = Fn4466(m, aY, t)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	A = A - 1
	goto N
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if a4 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if a5 != 0 {
		goto P
	}
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	a9 = Fn4466(m, am, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	an = 24
	h = h + an
	C = C - an
	goto q
P:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
	goto Q
R:
	m.StepsLeft = b - 1
	a7 = Fn4455(m, am, ak, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
s:
	ap = d
	goto t
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aS, d, U, aT, w, aU, aV, V, aW, aX, x, aY, aZ, W, a0 int32
	var a1, y, a2, a3, X, a4, a5, Y, a6, o, h, Z, a7, aa, ab, a8 int32
	var ac, z, A, ad, ae, a9, ba, p, B, bb, bc, af, bd, c, be, k int32
	var bf, ag, bg, bh, ah, bi, bj, ai, bk, bl, aj, ak, bm, bn, al, bo int32
	var bp, C, am, D, an, i, f, E, e, bq, q, g, br, F, ao, ap int32
	var bs, aq, G, ar, as, at, bt, au, bu, av, H, aw, ax, bv, j, bw int32
	var I, J, K, ay, az, aA, L, aB, N, r, bx, n, s, t, aC, aD int32
	var aE, l, O, P, Q, R, by, bz, bA, bB, bC, u, S, T, bD, bE int32
	var aF, bF, bG, bH, aG, bI, bJ, bK, aH, bL, bM, bN, aI, bO, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, bP int32
	v = 0
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U&-2 != 2 {
		goto q
	}
	w = l0 + 48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU == 6 {
		goto r
	}
	V = 1
	m.StepsLeft = b - 1
	aW = Fn2829(m, w, d+8, V)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		aJ = w
		aK = V
		goto h
	}
s:
	x = l0 - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 6 {
		goto t
	}
	W = 2
	m.StepsLeft = b - 1
	a0 = Fn2829(m, x, d+12, W)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		aJ = x
		aK = W
		goto h
	}
u:
	if U == 2 {
		goto e
	}
	y = l0 + 80
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a2 == 4 {
		goto v
	}
	X = 3
	m.StepsLeft = b - 1
	a4 = Fn2822(m, y, d+4, X)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto e
	}
	aL = y
	aM = X
	aN = 0
w:
	aO = aL
	aP = aM
	aQ = aN
	aR = 9
x:
	m.StepsLeft = b - 1
	Fn2807(m, aR, aP, 0, aQ, aO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		aO = v
		aP = v
		aQ = 0
		aR = 1
		goto x
	}
a:
	m.StepsLeft = b
	return
h:
	aL = aJ
	aM = aK
	aN = 4
	goto w
r:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	goto s
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	goto u
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if a6 == 1 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn4417(m, bd, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= k {
		goto z
	}
	if k != -2147483648 {
		goto A
	}
B:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bm&64 != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bn - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a3
	goto e
y:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= h {
		goto C
	}
	if h != -2147483648 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	ad = 0
	if ad < h {
		goto F
	}
	ae = ad
G:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(a9)+uint32(_consts[11]))))
	p = A
	B = A + ae - z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if !(uint32(Z) < uint32(h)) {
		aa = o + 16
		z = aa + h
		A = aa + Z - 1
		goto j
	}
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
J:
	ac = o + 16
	z = ac
	A = ab + ac + h
	goto j
D:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(0-h) <= uint32(ab) {
		goto J
	}
	goto E
F:
	ae = h
	goto G
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[11]))))
	if ba != bc {
		af = 1
		p = p - af
		B = B - af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
f:
	m.StepsLeft = b - 1
	e = Fn4417(m, E, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch g {
	case 0:
		T = i
		goto g
	case 1:
		goto K
	default:
	}
	G = i - f
	ar = 0
	if ar < G {
		goto L
	}
	as = ar
M:
	if uint32(as) < uint32(g) {
		goto c
	}
	if base.B2i32(2 < uint32(g))&base.B2i32(1024 <= G) == 0 {
		goto N
	}
	r = 0
	bx = m.G0
	n = bx - 1024
	m.G0 = n
	if uint32(i-f) <= uint32(g-1) {
		u = r
		goto d
	}
	s = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1024 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s+n))) = g + 1
	s = s + 4
	goto O
z:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if !(uint32(ag) < uint32(k)) {
		ai = c + 16
		bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
		i = ai + ag
		f = k + ai
		E = bk
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bg&64 != 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = bh - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
Q:
	C = c + 16
	am = C + aj
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(ak) < uint32(an) {
		i = am
		f = C
		E = D
		goto f
	}
	i = am + k + an
	f = C
	E = D
	goto f
A:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ak = 0 - k
	if uint32(ak) <= uint32(aj) {
		goto Q
	}
	goto B
c:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bJ&64 != 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = bK - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
l:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bM&64 != 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = T - c - 16
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bD&64 != 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = bE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
n:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bG&64 != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
o:
	if S == 0 {
		goto c
	}
	T = S
	goto g
K:
	br = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = i - f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto S
	}
	ao = F - 1
	ap = ao + f
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bs != br&255 {
		F = ao
		goto R
	}
	aq = ap
T:
	S = aq
	goto o
S:
	aq = 0
	goto T
L:
	as = G
	goto M
N:
	at = g - 2
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	au = g - 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(q+au))))
	av = i - g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = av - f + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto W
	}
	aw = H - 1
	ax = aw + f
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bv != bt&255 {
		H = aw
		goto V
	}
	j = ax
X:
	if j == 0 {
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j+au))))
	if bw == bu {
		goto Y
	}
Z:
	if uint32(f) <= uint32(j) {
		av = j - 1
		goto U
	}
	goto c
W:
	j = 0
	goto X
Y:
	I = 0
	if at == I {
		N = I
		goto p
	}
	J = e + 17
	K = j + 1
	ay = at
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if az == aA {
		goto ab
	}
	N = az - aA
p:
	if N == 0 {
		T = j
		goto g
	}
	goto Z
ab:
	L = 1
	aB = ay - L
	if aB != 0 {
		J = J + L
		K = K + L
		ay = aB
		goto aa
	}
	N = I
	goto p
ac:
	S = u
	goto o
d:
	m.G0 = n + 1024
	goto ac
P:
	t = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = t - 1
	if !(aC < 0) {
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+(q-1)))))
		*(*int32)(unsafe.Add(a, uint32(n+bC<<2))) = t
		t = aC
		goto ad
	}
	aD = i
	aE = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = aD - aE
	if uint32(l) < uint32(f) {
		u = r
		goto d
	}
	O = g
	P = l
	Q = q
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto ag
	}
	R = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if by == bz {
		O = O - R
		P = P + R
		Q = Q + R
		goto af
	}
	if f == l {
		u = r
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	bB = *(*int32)(unsafe.Add(a, uint32(n+bA<<2)))
	aD = l
	aE = bB
	goto ae
ag:
	u = l
	goto d
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, l, c, t, n, o, ag, ah, ai, p, u, aj, f, v, q int32
	var w, ak, x, al, y, z, A, B, am, C, h, an, ao, i, ap, D int32
	var aq, E, ar, as, at, au, F, av, aw, ax, G, H, I, ay, az, J int32
	var K, L, aA, aB, aC, aD, aE, aF, aG, aH, r, N, aI, O, P, aJ int32
	var aK, aL, aM, Q, aN, aO, j, R, S, T, U, V, W, s, X, Y int32
	var aP, aQ, Z, aR, aS, k, aT, aU, aa, aV, ab, ac, ad, d int32
	var aW, aX, aY, aZ, ae, af, a0, a1, a2, a3 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	l = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = l
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto i
	default:
		d = l
	case 3:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ax - 2 {
	case 0:
		goto n
	default:
		d = l
		goto a
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8398436, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8507734, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8475152, F, int32(uint32(av&8)>>(uint(F)%32)))
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	d = E
	goto a
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	an = base.B2i32(l2 != h)
	ao = m.G0
	i = ao - 16
	m.G0 = i
	m.StepsLeft = b - 1
	ap = Fn5969(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn5969(m, C, 4, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	if aq == -1 {
		d = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(an)
	d = am
	goto a
m:
	if l2 == -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(l2)
e:
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == n {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if ag&4 != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah != 1 {
		y = o
		goto w
	}
f:
	ai = 12801
	p = g + -48
	u = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	v = -1
	if p == u {
		q = v
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2147482 < uint64(ae) {
		q = v
		goto g
	}
	af = 1000
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a1 = base.I64_div_s(a0, af)
	q = base.I32_wrap_i64(ae*af + a1)
g:
	m.StepsLeft = b - 1
	w = Fn5970(m, f+8, 1, q)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < w {
		goto x
	}
	x = w
y:
	if x <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	y = al
w:
	z = 1
	m.StepsLeft = b - 1
	A = Fn6012(m, y, g+-52, z, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		d = n
		goto a
	}
	if 0 <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	d = 0 - base.B2i32(B != 6)&base.B2i32(B != 35)
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW != -1 {
		t = c + 8
		aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = int64(*(*int32)(unsafe.Add(a, _consts[17])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	goto e
x:
	x = ak
	goto y
t:
	D = h
	goto u
b:
	m.StepsLeft = b
	return 0
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>1)&12)+uint32(_consts[18])))
	if uint32(aa-4) < 4294967293 {
		ac = 28
		goto h
	}
	m.StepsLeft = b - 1
	aV = m.Wasi_snapshot_preview1.Sock_shutdown(m, aT, aa)
	a = m.M
	b = m.StepsLeft
	ab = aV & 65535
	if ab != 0 {
		ac = ab
		goto h
	}
	ad = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ad
	goto c
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Q = 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if j&Q != 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aS = Fn6012(m, aR, aO, aN, base.B2i32(aM&Q != 0))
	a = m.M
	b = m.StepsLeft
	k = aS
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = k
	goto c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aG != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn6013(m, aD, aF, aE, aC&1)
	a = m.M
	b = m.StepsLeft
	r = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = r
	N = 0
	if r != -1 {
		d = N
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	O = 0
	m.StepsLeft = b - 1
	P = Fn1487(m, aI, O, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8572855, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, P)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = N
	goto a
p:
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	L = J - K&1
	m.StepsLeft = b - 1
	aA = Fn1486(m, (l3+56)&(K<<30>>31), L&(l3+48), L&(l3+52))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aA
	d = J
	goto a
o:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	I = G - H&1
	m.StepsLeft = b - 1
	ay = Fn1486(m, (l3+56)&(H<<30>>31), I&(l3+48), I&(l3+52))
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ay
	d = G
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	d = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	r = -1
	goto C
A:
	R = 52
	S = l3 + R
	T = j & 1
	U = 48
	V = l3 + U
	W = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, _consts[16])) = R
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto D
	}
	if j&2 != 0 {
		goto E
	}
F:
	if T == 0 {
		k = s
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	k = s
	goto d
D:
	Y = 0 - T
	m.StepsLeft = b - 1
	Fn1485(m, g+-48, X, j<<30>>31&W, Y&V, Y&S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	k = s
	goto d
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto F
h:
	*(*int32)(unsafe.Add(a, _consts[16])) = ac
	ad = -1
	goto z
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Y, l, n, Z, aa, ab, ac, ad, o, ae, af, r, ag, w, ah int32
	var D, ai, x, E, p, aj, ak, al, am, an, q, ao, F, j, ap, aq int32
	var g, ar, as, at, G, au, H, I, av, aw, ax, ay, h, J, e, az int32
	var aA, aB, K, k, L, aC, N, aD, aE, aF, y, O, z, aG, aH, aI int32
	var aJ, A, aK, aL, aM, aN, P, Q, aO, aP, R, aQ, aR, aS, aT, aU int32
	var S, aV, T, aW, B, aX, aY, aZ, a0, i, a1, U, a2, s, V, f int32
	var t, a3, u, a4, W, v, a5, a6, a7, a8, C, a9, X, ba, c int32
	var bb int64
	d = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	if base.B2i32(l0 == d)|base.B2i32(base.B2i32(l2 == d) == base.B2i32(l3 != d)) != 0 {
		c = 2
		goto b
	}
	n = 0
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	if Z == n {
		o = n
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	if aa == 0 {
		o = n
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	if ab == 0 {
		o = n
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	if ac == 0 {
		o = n
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	o = base.B2i32(ad != 0)
h:
	if o != 1 {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	switch l1 {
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
d:
	if l0 == 0 {
		goto w
	}
	N = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD != 0 {
		y = N
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE != 0 {
		y = N
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = base.B2i32(aF != 0)
j:
	O = y
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z != 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aK != 1 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == aL {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, 9206484, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = 20
A:
	*(*int32)(unsafe.Add(a, uint32(P+l0))) = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q != 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9206484, R)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
l:
	if l2 == 0 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aV == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	B = 3
	m.StepsLeft = b - 1
	aX = Fn1514(m, l0+16, l+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	switch l1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
e:
	c = 0
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return c
q:
	c = 10
	goto b
m:
	c = 1
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae != 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if af == 0 {
		goto d
	}
	c = 15
	goto b
I:
	c = 14
	goto b
t:
	m.StepsLeft = b - 1
	L = Fn1570(m, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto b
	}
	goto d
v:
	J = 0
	if base.B2i32(l2 == J)|base.B2i32(l3 == J) != 0 {
		k = d
		goto f
	}
	e = l2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(e) {
		goto K
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch az - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		K = e
		goto n
	default:
		k = d
	case 4:
		goto L
	}
f:
	if k == 0 {
		goto m
	}
	goto d
u:
	ai = m.G0
	x = ai - 96
	m.G0 = x
	E = 0
	if base.B2i32(l2 == E)|base.B2i32(l3 == E) != 0 {
		h = 2
		goto g
	}
	p = 0
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	if aj == p {
		q = p
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	if ak == 0 {
		q = p
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	if al == 0 {
		q = p
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	if am == 0 {
		q = p
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	q = base.B2i32(an != 0)
i:
	if q != 1 {
		goto M
	}
	if uint32(l3) <= uint32(l2) {
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ao|32 == 118 {
		goto o
	}
	h = 1
g:
	m.G0 = x + 96
	if h == 0 {
		goto d
	}
	c = h
	goto b
s:
	r = 0
	ag = m.G0
	w = ag - 16
	m.G0 = w
	if base.B2i32(l2 == r)|base.B2i32(l3 == r) == r {
		goto N
	}
	D = r
O:
	m.G0 = w + 16
	if D != 0 {
		goto d
	}
	goto m
N:
	m.StepsLeft = b - 1
	ah = Fn1541(m, w+12, l2, l3)
	a = m.M
	b = m.StepsLeft
	D = base.B2i32(ah == 0)
	goto O
M:
	h = 10
	goto g
o:
	F = 3
	j = l3 - l2
	if 4294967290 < uint32(j) {
		h = F
		goto g
	}
	ap = 9206484
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	g = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, ap, j+5)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g == 0 {
		h = F
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(as)
	at = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	G = g + 3
	if j != 0 {
		goto P
	}
Q:
	au = 93
	*(*uint16)(unsafe.Add(a, uint32(G+j))) = uint16(au)
	H = x + 12
	m.StepsLeft = b - 1
	I = Fn1555(m, H, g, g+j+4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if I == 0 {
		goto R
	}
S:
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, 9206484, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		h = I
		goto g
	}
a:
	m.StepsLeft = b
	return 0
P:
	base.MemoryCopy(m, G, l2, j)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1556(m, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto S
K:
	k = 1
	goto f
n:
	e = K + 1
	goto J
L:
	if l3-e < 3 {
		k = d
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch aA - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		k = d
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch aB - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		K = e + 2
		goto n
	default:
		k = d
		goto f
	}
w:
	O = 0
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aG != 1 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z == aH {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, 9206484, z)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	P = 36
	goto A
B:
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32))(m, 9206484, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto l
C:
	if O != 1 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aS != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	aT = Fn1524(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 1 {
		goto V
	}
	S = 0
W:
	c = S
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	goto U
V:
	S = 3
	goto W
D:
	m.StepsLeft = b - 1
	T = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if T != 0 {
		c = T
		goto b
	}
	goto E
H:
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	goto e
G:
	a7 = 9206484
	a8 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	C = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, a7, 16)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	if C == 0 {
		c = B
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn1570(m, C, l2, l3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	c = X
	goto b
F:
	aZ = 9206484
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	i = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, aZ, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 0 {
		c = B
		goto b
	}
	U = 0
	a2 = m.G0
	s = a2 - 16
	m.G0 = s
	if base.B2i32(i == U)|base.B2i32(l2 == U)|base.B2i32(uint32(l3) <= uint32(l2)) != 0 {
		goto c
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(V)
	f = s + 12
	m.StepsLeft = b - 1
	t = Fn1542(m, f, l2, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == V)|base.B2i32(uint32(l3) <= uint32(t)) != 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a3 != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn1542(m, f, t+1, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(u == 0)|base.B2i32(uint32(l3) <= uint32(u)) != 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a4 != 46 {
		goto c
	}
	W = 1
	m.StepsLeft = b - 1
	Fn1539(m, f, i+W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn1542(m, f, u+W, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(v == 0)|base.B2i32(uint32(l3) <= uint32(v)) != 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a5 != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, i+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn1542(m, f, v+1, l3)
	a = m.M
	b = m.StepsLeft
	if a6 != l3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, i+3)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = s + 16
	goto e
	goto e
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, T, U, h, w, V, W, b, i, g, x, j, X, Y, Z, k int32
	var aa, y, ab, ac, z, e, ad, ae, af, ag, A, ah, ai, B, aj, l int32
	var ak, al, am, n, an, ao, ap, aq, o, ar, C, as, at, D, au, av int32
	var p, aw, E, ax, ay, F, d, q, G, az, r, s, aA, H, aB, aC int32
	var I, aD, J, K, aE, L, N, O, aF, P, aG, aH, f, aI, t, Q int32
	var aJ, u, aK, aL, aM, aN, R, S int32
	v = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = T
	w = v
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		S = v
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	b = W
	i = V
	g = w
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch i {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(F) < uint32(d+2) {
		f = d
		goto b
	}
	if b == 8722 {
		goto l
	}
	q = b
m:
	G = q - 65377
	if uint32(G) <= 62 {
		goto n
	}
	r = q
o:
	m.StepsLeft = c - 1
	s = Fn6186(m, r, -127570, 11153936, 65510, 63785, 11112128, 40865, -16416, 11102016, 8207, -334, 11100128, 939, 167, 13261)
	a = m.M
	c = m.StepsLeft
	if s == 65535 {
		goto e
	}
	if i != 2 {
		goto p
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + K
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 94
	N = base.I32_div_u_s(s&65535, L)
	O = 33
	aF = N + O
	*(*uint8)(unsafe.Add(a, uint32(aE+d))) = uint8(aF)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + K
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = s - N*L + O
	*(*uint8)(unsafe.Add(a, uint32(P+aG))) = uint8(aH)
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = aN + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	h = R
	w = g
	goto g
f:
	m.StepsLeft = c
	return S
q:
	S = 15
	goto f
c:
	goto q
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = aI - base.I32_extend8_s(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aJ) < uint32(u+t) {
		goto c
	}
	if u != 0 {
		goto s
	}
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL + aM
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - base.I32_extend8_s(g)
	goto c
k:
	if uint32(b) <= 127 {
		goto u
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(av) < uint32(p+4) {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = aw + p
	if b == 165 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 2118789147
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + 4
	goto a
j:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto w
	}
	z = 0
x:
	if z != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto y
	}
	if b != 8254 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = 126
	*(*uint8)(unsafe.Add(a, uint32(ao+n))) = uint8(ap)
	goto a
i:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto A
	}
	x = 0
B:
	if x != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto C
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Z) < uint32(k+4) {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = aa + k
	if b == 165 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 2118789147
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + 4
	goto a
A:
	x = base.B2i32(uint32(b) <= 27)
	goto B
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == X {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Y+j))) = uint8(b)
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1548363803
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 4
	goto a
w:
	z = base.B2i32(uint32(b) <= 27)
	goto x
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(af) < uint32(e+4) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = ag + e
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ai)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 4
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+aj+3))) = uint8(b)
	goto a
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == ad {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae+e))) = uint8(b)
	goto a
z:
	if b != 165 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == ak {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 92
	*(*uint8)(unsafe.Add(a, uint32(al+l))) = uint8(am)
	goto a
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aq) < uint32(o+4) {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = ar + o
	as = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(as)
	at = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(at)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 4
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(D+au+3))) = uint8(b)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1548363803
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + 4
	goto a
l:
	q = 65293
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[29])))
	r = az
	goto o
p:
	if uint32(F) < uint32(d+3) {
		f = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = aA + d
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aC)
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD + J
	b = r
	i = I
	g = g + J
	goto h
r:
	m.StepsLeft = c
	return 1
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aK+t, Q, u)
	goto t
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, ac, h, s, ad, t, u, v, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, i, j, A, d, al, am, c, B, an, C, ao int32
	var D, ap, E, F, G, aq, ar, as, H, I, f, J, k, l, g, at int32
	var K, au, L, N, O, P, av, aw, ax, e, ay, Q, az, R, S, T int32
	var U, aA, aB, aC, V, aD, n, aE, W, aF, X, Y, Z, aa, aG, aH int32
	var aI, ab, aJ, o int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto g
	}
h:
	y = p
	z = 0
i:
	i = z
	j = y
	A = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = A & 255
	if uint32(J) < 160 {
		goto j
	}
	k = 193
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if uint32(f) < 127 {
		goto l
	}
	l = 65
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	g = base.I32_extend8_s(f)
	if base.B2i32(g < -3)|base.B2i32(192 < uint32((f-127)&255)) == 0 {
		goto n
	}
	e = f - l + (J-k)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if 11104 <= uint32(e) {
		goto o
	}
	if uint32(e-8836) <= 1879 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+ab<<2))) = n
c:
	i = 0
	goto f
e:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 15
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ak
	z = 1
	goto i
g:
	r = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ac != r {
		goto r
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == h {
		o = r
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) < uint32(t+u) {
		goto t
	}
	w = t << 2
	if w != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ag
	goto h
t:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(v)
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+u<<2, s, w)
	goto v
s:
	x = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	o = x
	goto e
w:
	m.StepsLeft = b
	return 1
d:
	goto w
x:
	i = 1
	j = H
	A = c
	goto f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(am) <= uint32(al) {
		o = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) <= 128 {
		goto z
	}
	if uint32((c+95)&255) <= 62 {
		goto A
	}
	if base.B2i32(c == 224)|base.B2i32(uint32(c) < 160)|base.B2i32(c == 252) == 0 {
		goto B
	}
	H = d + 1
	if uint32(H) < uint32(l2) {
		goto x
	}
	I = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	m.StepsLeft = b
	return I
y:
	m.StepsLeft = b
	return 0
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+B<<2))) = c
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+C<<2))) = c + 65216
	goto b
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(E+F) {
		goto C
	}
	G = E << 2
	if G != 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+F<<2, D, G)
	goto E
j:
	k = 129
	goto k
l:
	l = 64
	goto m
n:
	if 0 <= g {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(L+N) {
		goto H
	}
	P = L << 2
	if P != 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto G
H:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(O)
	goto a
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+N<<2, K, P)
	goto J
o:
	if 0 <= g {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(R+S) {
		goto M
	}
	U = R << 2
	if U != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto L
M:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
	goto a
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+S<<2, Q, U)
	goto O
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+V<<2))) = e + 48508
	goto c
q:
	if 0 <= g {
		goto P
	}
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) < uint32(X+Y) {
		goto R
	}
	aa = X << 2
	if aa != 0 {
		goto S
	}
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH + aI
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE - 1
	goto Q
R:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
S:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aG+Y<<2, W, aa)
	goto T
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, ac, ad, w, x, ae, d, g, af, ag, ah, p, ai int32
	var aj, j, ak, E, F, G, H, al, am, an, k, I, J, ao, ap, K int32
	var aq, ar, as, at, y, au, z, av, A, aw, ax, L, v, ay, B, N int32
	var e, h, az, aA, aB, q, aC, aD, l, aE, O, P, Q, R, aF, aG int32
	var r, aH, aI, aJ, aK, S, T, C, D, aL, f, i, aM, aN, aO, s int32
	var aP, aQ, n, aR, U, V, W, X, aS, aT, aU, o, aV, t, u, aW int32
	var Y, aX int32
	_, _, _, _ = ac, as, aI, aK
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch aa {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	}
	if l1 == 2 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	u = Fn4609(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	Y = u + 16
	if t != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(t+Y))) = uint8(aX)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	I = 1
	J = c + 8
	m.StepsLeft = b - 1
	Fn4634(m, J, I)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = 16
	aq = 91
	*(*uint8)(unsafe.Add(a, uint32(ap+K))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1
	m.StepsLeft = b - 1
	as = Fn1862(m, l0+K, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		goto p
	}
	A = I
q:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, A)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = ax
	v = A
r:
	ay = 93
	*(*uint8)(unsafe.Add(a, uint32(L+v+15))) = uint8(ay)
	B = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(N+v)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == B {
		r = B
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(az) <= uint32(h) {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aA&64 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn4611(m, e, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aD & -513
	r = q
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ac = Fn1861(m, ab, c+8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	k = an
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto b
a:
	m.StepsLeft = b
	return 0
t:
	x = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+ae)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == x {
		k = x
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(af) <= uint32(g) {
		goto u
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn4611(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aj & -513
	k = p
	goto c
u:
	k = d
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(E) {
		goto v
	}
	F = E
w:
	G = F + 1
	if G != 0 {
		goto x
	}
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		k = j
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am - 1
	k = j
	goto c
v:
	F = g
	goto w
x:
	H = 16
	base.MemoryCopy(m, j+H, d+H, G)
	goto y
p:
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < uint32(av) {
		L = y
		v = z
		goto r
	}
	A = z
	goto q
s:
	r = e
	goto e
f:
	m.StepsLeft = b - 1
	l = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(h) < uint32(O) {
		goto z
	}
	P = O
A:
	Q = P + 1
	if Q != 0 {
		goto B
	}
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aF&64 != 0 {
		r = l
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG - 1
	r = l
	goto e
z:
	P = h
	goto A
B:
	R = 16
	base.MemoryCopy(m, l+R, e+R, Q)
	goto C
m:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aI = Fn1859(m, 11246988, l0+12, c+8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 11246988
	S = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = S
	*(*uint16)(unsafe.Add(a, _consts[34])) = uint16(S)
	T = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[36])) = T
	*(*int32)(unsafe.Add(a, _consts[37])) = T
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	o = aU
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
D:
	D = 0
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+aL)+16)) = uint8(D)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == D {
		o = D
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aM) <= uint32(i) {
		goto E
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aN&64 != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn4611(m, f, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aQ & -513
	o = s
	goto d
E:
	o = f
	goto d
h:
	m.StepsLeft = b - 1
	n = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) < uint32(U) {
		goto F
	}
	V = U
G:
	W = V + 1
	if W != 0 {
		goto H
	}
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS&64 != 0 {
		o = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aT - 1
	o = n
	goto d
F:
	V = i
	goto G
H:
	X = 16
	base.MemoryCopy(m, n+X, f+X, W)
	goto I
n:
	base.MemoryCopy(m, Y, aV, t)
	goto o
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aH, c, y, O, aI, h, P, Q, R, aJ, S, z, A, B, T int32
	var aK, C, aL, U, V, W, aM, D, X, aN, aO, k, aP, l, aQ, Y int32
	var n, aR, E, g, Z, aa, ab, ac, F, ad, ae, af, G, ag, ah, aS int32
	var i, ai, e, aT, aU, H, aV, aW, o, aj, ak, al, aX, aY, aZ, a0 int32
	var p, d, a1, a2, a3, am, a4, a5, j, a6, an, ao, a7, a8, ap, a9 int32
	var aq, ba, bb, ar, bc, bd, be, bf, bg, bh, bi, I, bj, bk, bl, bm int32
	var as, bn, bo, bp, bq, br, at, bs, bt, bu, bv, bw, bx, au, av, J int32
	var aw, by, bz, bA, ax, q, bB, r, ay, bC, bD, bE, bF, az, bG, bH int32
	var aA, bI, s, bJ, K, aB, bK, bL, bM, aC, t, bN, u, aD, bO, bP int32
	var aE, bQ, bR, bS, aF, L, bT, bU, aG, bV, bW, N, bX, v, bY, bZ int32
	var b0, w, x int32
	_, _, _, _, _, _, _, _, _ = ba, be, bo, bq, bs, bu, bE, bR, bZ
	f = 0
	aH = m.G0
	c = aH - 624
	m.G0 = c
	if l3 == f {
		h = f
		goto f
	}
	m.StepsLeft = a - 1
	y = Fn2419(m, l3, 8446972, 8415514)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		h = f
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if O == 1 {
		h = f
		goto f
	}
	if O != 6 {
		z = f
		goto s
	}
	aI = *(*int32)(unsafe.Add(b, uint32(y)))
	h = aI
f:
	if h == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Q = Fn4428(m, 11247028, h)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto i
	}
	R = Q
u:
	aJ = *(*int32)(unsafe.Add(b, uint32(R)))
	S = aJ
v:
	z = S
s:
	if z == 0 {
		goto w
	}
	if l1&3 == 0 {
		g = l1
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aO == 0 {
		goto x
	}
	k = l1 + 1
	if k&3 == 0 {
		g = k
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aP == 0 {
		i = k
		goto d
	}
	l = l1 + 2
	if l&3 == 0 {
		g = l
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aQ == 0 {
		i = l
		goto d
	}
	Y = 3
	n = l1 + Y
	if n&Y == 0 {
		g = n
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aR == 0 {
		i = n
		goto d
	}
	E = l1 + 4
	if E&3 != 0 {
		i = E
		goto d
	}
	g = E
c:
	Z = g - 5
	aa = g - 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 4
	ac = Z + ab
	F = aa + ab
	ad = *(*int32)(unsafe.Add(b, uint32(F)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = F
		goto y
	}
	af = ac
	G = F
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	ah = af + ag
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aS != 0 {
		af = ah
		G = G + ag
		goto z
	}
	i = ah
d:
	ai = i - l1
A:
	m.StepsLeft = a - 1
	e = Fn1901(m, z, l1, ai)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e == 0 {
		x = f
		goto g
	}
	aU = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if aU == 0 {
		w = f
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	if H == 0 {
		o = f
		goto j
	}
	aV = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if uint32(aV) < 4 {
		o = f
		goto j
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(H)+19)))
	o = base.B2i32(aW == 115)
j:
	aj = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if aj == 0 {
		goto B
	}
	al = aj
C:
	aX = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = al
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = aX + 16
	m.StepsLeft = a - 1
	aY = Fn4526(m, c+108, 8512707, c+96)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+108))
	p = 0
	m.StepsLeft = a - 1
	d = Fn528(m, a0, aY, 8, 2, p, p, l3, p, p)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn4610(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = 0
	if d == am {
		v = am
		goto k
	}
	m.StepsLeft = a - 1
	Fn2416(m, d, l3)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l3 == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if a5 == 0 {
		goto l
	}
	j = 0
	m.StepsLeft = a - 1
	Fn2384(m, l3, 2, j, j, j, j, j)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
l:
	an = c + 112
	m.StepsLeft = a - 1
	ao = Fn1974(m, d, an)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if uint32(ao-300) <= 4294967195 {
		goto D
	}
	aq = 0
	if o != 0 {
		goto E
	}
	au = aq
	av = f
F:
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if J != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	bE = Fn2389(m, d, 8580978, 16)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
H:
	az = c + 112
	m.StepsLeft = a - 1
	bG = Fn1974(m, d, az)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = bG - 300
	if uint32(aA) <= 99 {
		goto I
	}
	if 4294967196 <= uint32(aA) {
		goto e
	}
b:
	v = d
k:
	m.StepsLeft = a - 1
	Fn1902(m, e)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	bZ = Fn2379(m, v, 3)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
m:
	x = 0
g:
	m.G0 = c + 624
	m.StepsLeft = a
	return x
h:
	if l5 == 0 {
		x = w
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = e
	x = w
	goto g
e:
	if l6 != 0 {
		goto J
	}
K:
	if l7 != 0 {
		goto L
	}
M:
	if l4 == 0 {
		w = d
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = au
	w = d
	goto h
i:
	S = 0
	goto v
t:
	m.StepsLeft = a - 1
	P = Fn4426(m, 11247028, 8463123, 9)
	b = m.M
	a = m.StepsLeft
	if P != 0 {
		R = P
		goto u
	}
	goto i
w:
	A = 0
	B = *(*int32)(unsafe.Add(b, _consts[38]))
	if B == A {
		D = A
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(B)+12))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aK == 1 {
		W = T
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn4095(m, B)
	b = m.M
	a = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	switch aL - 1 {
	case 0:
		W = C
		goto o
	case 1:
		goto N
	default:
		D = A
	}
n:
	X = D
O:
	*(*int32)(unsafe.Add(b, uint32(c))) = X
	m.StepsLeft = a - 1
	Fn4555(m, 8451344, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto m
o:
	aM = *(*int32)(unsafe.Add(b, uint32(W)+8))
	D = aM + 16
	goto n
N:
	U = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if U != 0 {
		goto P
	}
	V = 8456567
Q:
	X = V
	goto O
P:
	V = U + 16
	goto Q
a:
	m.StepsLeft = a
	return 0
x:
	ai = 0
	goto A
B:
	ak = 21
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = ak
	al = ak
	goto C
D:
	if l3 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if a8 == 0 {
		goto b
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn2384(m, l3, 9, 2, an, ao, ap, ap)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = a - 1
	ba = Fn2389(m, d, 8581228, 10)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ar = c + 112
	m.StepsLeft = a - 1
	bc = Fn1974(m, d, ar)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 234 {
		I = aq
		goto p
	}
	m.StepsLeft = a - 1
	be = Fn2389(m, d, 8581248, 10)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bg = Fn1974(m, d, ar)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 334 {
		I = d
		goto p
	}
	m.StepsLeft = a - 1
	Fn2375(m, l0, l2, 8557958, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = a - 1
	bj = Fn529(m, d, 57, 0)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 <= bj {
		goto R
	}
S:
	as = 0
	m.StepsLeft = a - 1
	Fn2375(m, l0, l2, 8491947, as)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bo = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	v = as
	goto k
T:
	m.StepsLeft = a - 1
	bq = Fn2389(m, d, 8581301, 8)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = c + 112
	m.StepsLeft = a - 1
	bs = Fn1974(m, d, at)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn2389(m, d, 8581239, 8)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bw = Fn1974(m, d, at)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	au = I
	av = base.B2i32(I != 0) | base.B2i32(uint32(bw-200) < 100)
	goto F
R:
	m.StepsLeft = a - 1
	bl = Fn530(m, d, 1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if 0 <= bl {
		goto T
	}
	goto S
G:
	aw = J + 16
	by = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	bz = Fn203(m, aw, aw, by)
	b = m.M
	a = m.StepsLeft
	bA = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(bA)+12)) = bz
	ax = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = ax + 16
	bB = *(*int32)(unsafe.Add(b, uint32(ax)+12))
	r = q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q+bB) <= uint32(r) {
		goto V
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(ay == 127)|base.B2i32(uint32(ay) < 32) == 0 {
		r = r + 1
		goto U
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = q
	m.StepsLeft = a - 1
	Fn2375(m, l0, l2, 8431208, c - -64)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
V:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = q
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581033, c+80)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto H
I:
	if l3 == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bI == 0 {
		goto q
	}
	s = 0
	m.StepsLeft = a - 1
	Fn2384(m, l3, 3, s, az, s, s, s)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if K != 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(b, _consts[39]))
	if aE != 0 {
		goto X
	}
	m.StepsLeft = a - 1
	bR = Fn2389(m, d, 8580961, 16)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
r:
	aF = c + 112
	m.StepsLeft = a - 1
	L = Fn1974(m, d, aF)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if uint32(L-300) <= 4294967195 {
		goto Y
	}
	if l3 == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bW == 0 {
		goto e
	}
	N = 0
	m.StepsLeft = a - 1
	Fn2384(m, l3, 10, N, c+112, L, N, N)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto e
W:
	aB = K + 16
	bK = *(*int32)(unsafe.Add(b, uint32(K)+12))
	m.StepsLeft = a - 1
	bL = Fn203(m, aB, aB, bK)
	b = m.M
	a = m.StepsLeft
	bM = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(bM)+12)) = bL
	aC = *(*int32)(unsafe.Add(b, uint32(e)+8))
	t = aC + 16
	bN = *(*int32)(unsafe.Add(b, uint32(aC)+12))
	u = t
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(t+bN) <= uint32(u) {
		goto aa
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if base.B2i32(aD == 127)|base.B2i32(uint32(aD) < 32) == 0 {
		u = u + 1
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = t
	m.StepsLeft = a - 1
	Fn2375(m, l0, l2, 8433640, c+32)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = t
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581013, c+48)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto r
X:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aE
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581013, c+16)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto r
Y:
	if l3 == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bU == 0 {
		goto b
	}
	aG = 0
	m.StepsLeft = a - 1
	Fn2384(m, l3, 10, 2, aF, L, aG, aG)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
J:
	*(*int32)(unsafe.Add(b, uint32(l6))) = o
	goto K
L:
	*(*int32)(unsafe.Add(b, uint32(l7))) = av
	goto M
}
func Fn2110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, g8, f, br, g9, cE, ha, hb, bs, hc, hd, he, hf, cF, cG, cH int32
	var cI, bt, cJ, hg, cK, cL, hh, hi, cM, cN, hj, bu, hk, hl, cO, hm int32
	var hn, bv, ho, cP, cQ, hp, hq, V, W, X, Y, hr, cR, v, w, bw int32
	var hs, bx, x, r, B, ht, cS, Z, A, aw, hu, ax, by, ay, hv, az int32
	var bz, aA, hw, cT, aB, bA, aC, hx, cU, C, D, aa, hy, aD, bB, hz int32
	var cV, cW, cX, cY, bC, cZ, bD, L, N, aE, c0, hA, c1, c2, ab, hB int32
	var aF, hC, aG, bE, aH, hD, aI, bF, aJ, hE, c3, aK, bG, aL, hF, c4 int32
	var E, F, ac, hG, aM, bH, hH, c5, c6, c7, c8, bI, c9, bJ, O, P int32
	var aN, da, hI, db, dc, aO, dd, bK, de, bL, aP, bM, df, dg, dh, hJ int32
	var di, dj, dk, dl, dm, bN, dn, do, dp, dq, hK, dr, bO, aQ, e, hL int32
	var g, l, hM, s, ds, bP, dt, hN, du, aR, ad, dv, hO, bQ, dw, dx int32
	var dy, aS, hP, dz, dA, bR, dB, hQ, dC, aT, ae, dD, hR, bS, dE, dF int32
	var dG, aU, hS, dH, dI, bT, dJ, hT, dK, aV, af, dL, hU, bU, dM, dN int32
	var dO, aW, hV, dP, dQ, bV, dR, hW, dS, aX, ag, dT, hX, bW, dU, dV int32
	var dW, hY, dX, hZ, dY, p, y, G, bX, dZ, d0, d1, d2, bY, d3, d4 int32
	var d5, bZ, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, aY, aZ, b0, b1, b2, el, em, h0, Q, R, ah, b3, en, b4, eo int32
	var ep, eq, er, es, et, h, h1, eu, h2, ev, h3, ew, h4, ex, h5, ey int32
	var h6, ez, h7, eA, h8, h9, eB, eC, eD, n, eE, b5, eF, ia, eG, a0 int32
	var ai, eH, ib, b6, eI, eJ, eK, a1, ic, eL, eM, b7, eN, id, eO, a2 int32
	var aj, eP, ie, b8, eQ, eR, eS, a3, ig, eT, eU, b9, eV, ih, eW, a4 int32
	var ak, eX, ii, ca, eY, eZ, e0, a5, ij, e1, e2, cb, e3, ik, e4, a6 int32
	var al, e5, il, cc, e6, e7, e8, im, c, H, in, e9, fa, fb, io, i int32
	var j, ip, t, fc, cd, fd, iq, fe, a7, am, ff, ir, ce, fg, fh, fi int32
	var a8, is, fj, fk, cf, fl, it, fm, a9, an, fn, iu, cg, fo, fp, fq int32
	var ba, iv, fr, fs, ch, ft, iw, fu, bb, ao, fv, ix, ci, fw, fx, fy int32
	var bc, iy, fz, fA, cj, fB, iz, fC, bd, ap, fD, iA, ck, fE, fF, fG int32
	var iB, fH, iC, fI, q, z, I, cl, fJ, fK, fL, fM, cm, fN, fO, fP int32
	var cn, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var be, bf, co, cp, cq, f5, f6, iD, S, T, aq, cr, f7, cs, f8, f9 int32
	var ga, gb, gc, gd, k, iE, ge, iF, gf, iG, gg, iH, gh, iI, gi, iJ int32
	var gj, iK, gk, iL, iM, gl, gm, gn, o, gp, ct, gq, iN, gr, bg, ar int32
	var gs, iO, cu, gt, gu, gv, bh, iP, gw, gx, cv, gy, iQ, gz, bi, as int32
	var gA, iR, cw, gB, gC, gD, bj, iS, gE, gF, cx, gG, iT, gH, bk, at int32
	var gI, iU, cy, gJ, gK, gL, bl, iV, gM, gN, cz, gO, iW, gP, bm, au int32
	var gQ, iX, cA, gR, gS, gT, iY, d, J, iZ, gU, gV, gW, i0, i1, i2 int32
	var bn, U, i3, i4, i5, gX, i6, gY, cB, i7, gZ, g0, g1, i8, g2, i9 int32
	var K, ja, bo, jb, jc, g3, bp, g4, g5, jd, u, je, g6, jf, cC, g7 int32
	var jg, jh, ji, cD int32
	var bq, jj, jk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hO, hR, hU, hX, ib, ie, ii, il, ir, iu, ix, iA, iO, iR, iU, iX
	av = 0
	g8 = m.G0
	f = g8 - 80
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(br-5) <= 4294967292 {
		goto I
	}
	cE = l0 + 48
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ha == 9 {
		goto J
	}
K:
	cF = 1
	cG = *(*int32)(unsafe.Add(a, _consts[15]))
	if cG != 0 {
		goto L
	}
	cH = 9
M:
	if cG != 0 {
		goto N
	}
	cI = 14
O:
	V = cH
	W = cE
	X = cF
	Y = cI
i:
	m.StepsLeft = b - 1
	Fn2807(m, V, X, 0, Y, W)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto c
	}
t:
	m.G0 = f + 80
	m.StepsLeft = b
	return
u:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	jd = m.G0
	u = jd - 80
	m.G0 = u
	if g5&1|bp == 0 {
		goto v
	}
	je = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if je == 0 {
		goto v
	}
	g6 = 0
	m.StepsLeft = b - 1
	Fn5906(m, g6, 2, 8462708, g6)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto c
	}
	cD = -1
w:
	m.G0 = u + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD
	goto t
n:
	g3 = 0
	bp = g3
	g4 = g3
	goto u
x:
	v = *(*int32)(unsafe.Add(a, uint32(cR)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto n
	}
	bw = f + 12
	hs = m.G0
	bx = 16
	x = hs - bx
	m.G0 = x
	r = f + bx
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = bq
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	B = v + bx
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ht == 91 {
		goto P
	}
	aF = 0
	if base.B2i32(B&3 == aF)|base.B2i32(w == aF) == aF {
		goto Q
	}
	E = B
	F = w
	ac = base.B2i32(w != aF)
j:
	if ac == 0 {
		goto y
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(58 == hG)|base.B2i32(uint32(F) < 4) == 0 {
		goto R
	}
	c9 = E
	bJ = F
S:
	if bJ == 0 {
		goto y
	}
	O = c9
	P = bJ
g:
	aN = O
	da = P
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 58 == hI {
		goto U
	}
	db = 1
	dc = da - db
	if dc != 0 {
		aN = aN + db
		da = dc
		goto T
	}
y:
	aO = 0
V:
	if aO == 0 {
		goto W
	}
	dd = aO
	bK = B
	de = aO + 1
X:
	bL = de
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = bL + 1
	bM = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	df = bM & 255
	if base.B2i32(df == 32)|base.B2i32(4294967290 < uint32(bM-14)) != 0 {
		bL = aP
		goto Y
	}
	dg = 1
	switch df - 43 {
	case 0:
		dh = dg
		goto z
	default:
	case 2:
		goto Z
	}
	di = aP - 1
	dj = bM
	dk = dg
aa:
	dl = 0
	dm = dj - 48
	if uint32(dm) <= 9 {
		goto ab
	}
	bO = dl
ac:
	if dk != 0 {
		goto ad
	}
	aQ = bO
ae:
	m.StepsLeft = b - 1
	e = Fn4620(m, bK, dd-bK)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto c
	}
	g = f + 24
	l = 0
	hM = m.G0
	s = hM - 16
	switch int32(1) {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	H = -1
d:
	if 0 < H {
		goto ah
	}
	i = f + 20
	j = 0
	ip = m.G0
	t = ip - 16
	switch j {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	J = -1
e:
	if 0 < J {
		goto ak
	}
	m.StepsLeft = b - 1
	i1 = Fn1481(m, e, x+12, x+8)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto c
	}
	if i1 == 0 {
		goto al
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(gY)))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	if i7 == 1 {
		goto am
	}
	g2 = -1
an:
	m.StepsLeft = b - 1
	Fn1480(m, gY)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto c
	}
	K = g2
f:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto c
	}
	bo = K
o:
	m.G0 = x + 16
	if bo != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8415201, f)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto t
I:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 == 0 {
		V = 1
		W = av
		X = av
		Y = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
A:
	bt = l0 - -64
	cJ = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if hg == 6 {
		goto ap
	}
	cK = 2
	cL = f + 16
	m.StepsLeft = b - 1
	hh = Fn2829(m, bt, cL, cK)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto c
	}
	if hh != 0 {
		cM = cL
		goto B
	}
	V = 9
	W = bt
	X = cK
	Y = 4
	goto i
J:
	hb = *(*int32)(unsafe.Add(a, _consts[40]))
	bs = *(*int32)(unsafe.Add(a, uint32(cE)))
	hc = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if hb == hc {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, _consts[41]))
	he = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if hd == he {
		goto A
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto c
	}
	goto K
L:
	cH = cF
	goto M
N:
	cI = 0
	goto O
B:
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	hj = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if br == 2 {
		goto n
	}
	bu = l0 + 80
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if hk == 4 {
		goto aq
	}
	cO = 3
	m.StepsLeft = b - 1
	hm = Fn2822(m, bu, f+76, cO)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto c
	}
	if hm != 0 {
		goto C
	}
	V = 9
	W = bu
	X = cO
	Y = 0
	goto i
ap:
	cM = bt
	goto B
C:
	if br != 4 {
		goto n
	}
	bv = l0 + 96
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ho == 6 {
		goto ar
	}
	cP = 4
	cQ = f + 16
	m.StepsLeft = b - 1
	hp = Fn2829(m, bv, cQ, cP)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto c
	}
	if hp != 0 {
		cR = cQ
		goto x
	}
	V = 9
	W = bv
	X = cP
	Y = 4
	goto i
aq:
	hl = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = hl
	goto C
ar:
	cR = bv
	goto x
P:
	cS = -1
	Z = v + 17
	A = w - 1
	aw = 0
	if base.B2i32(Z&3 == aw)|base.B2i32(A == aw) == aw {
		goto as
	}
	C = Z
	D = A
	aa = base.B2i32(A != aw)
k:
	if aa == 0 {
		goto D
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(93 == hy)|base.B2i32(uint32(D) < 4) == 0 {
		goto at
	}
	cZ = C
	bD = D
au:
	if bD == 0 {
		goto D
	}
	L = cZ
	N = bD
h:
	aE = L
	c0 = N
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if 93 == hA {
		goto aw
	}
	c1 = 1
	c2 = c0 - c1
	if c2 != 0 {
		aE = aE + c1
		c0 = c2
		goto av
	}
D:
	ab = 0
ax:
	if ab == 0 {
		bo = cS
		goto o
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if hB != 58 {
		bo = cS
		goto o
	}
	dd = ab
	bK = Z
	de = ab + 2
	goto X
as:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hu == 93 {
		goto ay
	}
	ax = A - 1
	by = 0
	ay = v + 18
	if base.B2i32(ay&3 == by)|base.B2i32(ax == by) != 0 {
		C = ay
		D = ax
		aa = base.B2i32(ax != by)
		goto k
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if hv == 93 {
		L = ay
		N = ax
		goto h
	}
	az = A - 2
	bz = 0
	aA = v + 19
	if base.B2i32(aA&3 == bz)|base.B2i32(az == bz) != 0 {
		C = aA
		D = az
		aa = base.B2i32(az != bz)
		goto k
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if hw == 93 {
		L = aA
		N = az
		goto h
	}
	cT = 3
	aB = A - cT
	bA = 0
	aC = v + 20
	if base.B2i32(aC&cT == bA)|base.B2i32(aB == bA) != 0 {
		C = aC
		D = aB
		aa = base.B2i32(aB != bA)
		goto k
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if hx == 93 {
		L = aC
		N = aB
		goto h
	}
	cU = A - 4
	C = v + 21
	D = cU
	aa = base.B2i32(cU != 0)
	goto k
ay:
	L = Z
	N = A
	goto h
at:
	aD = C
	bB = D
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aD)))
	cV = hz ^ 1566399837
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		L = aD
		N = bB
		goto h
	}
	cX = 4
	cY = aD + cX
	bC = bB - cX
	if 3 < uint32(bC) {
		aD = cY
		bB = bC
		goto az
	}
	cZ = cY
	bD = bC
	goto au
aw:
	ab = aE
	goto ax
Q:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hC == 58 {
		goto aA
	}
	aG = w - 1
	bE = 0
	aH = v + 17
	if base.B2i32(aH&3 == bE)|base.B2i32(aG == bE) != 0 {
		E = aH
		F = aG
		ac = base.B2i32(aG != bE)
		goto j
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hD == 58 {
		O = aH
		P = aG
		goto g
	}
	aI = w - 2
	bF = 0
	aJ = v + 18
	if base.B2i32(aJ&3 == bF)|base.B2i32(aI == bF) != 0 {
		E = aJ
		F = aI
		ac = base.B2i32(aI != bF)
		goto j
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if hE == 58 {
		O = aJ
		P = aI
		goto g
	}
	c3 = 3
	aK = w - c3
	bG = 0
	aL = v + 19
	if base.B2i32(aL&c3 == bG)|base.B2i32(aK == bG) != 0 {
		E = aL
		F = aK
		ac = base.B2i32(aK != bG)
		goto j
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if hF == 58 {
		O = aL
		P = aK
		goto g
	}
	c4 = w - 4
	E = v + 20
	F = c4
	ac = base.B2i32(c4 != 0)
	goto j
aA:
	O = B
	P = w
	goto g
R:
	aM = E
	bH = F
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aM)))
	c5 = hH ^ 976894522
	c6 = -2139062144
	if (16843008-c5|c5)&c6 != c6 {
		O = aM
		P = bH
		goto g
	}
	c7 = 4
	c8 = aM + c7
	bI = bH - c7
	if 3 < uint32(bI) {
		aM = c8
		bH = bI
		goto aB
	}
	c9 = c8
	bJ = bI
	goto S
U:
	aO = aN
	goto V
W:
	bo = -1
	goto o
z:
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	di = aP
	dj = hJ
	dk = dh
	goto aa
Z:
	dh = 0
	goto z
ab:
	bN = di + 1
	dn = dm
	do = dl
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 10
	dq = do*dp - dn
	hK = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	dr = hK - 48
	if uint32(dr) < uint32(dp) {
		bN = bN + 1
		dn = dr
		do = dq
		goto aC
	}
	bO = dq
	goto ac
ad:
	aQ = 0 - bO
	goto ae
a:
	H = c
	goto d
ag:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dX == 58 {
		goto aD
	}
	dY = e
aE:
	p = 0
	y = dY
	G = -1
	bX = dX
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	if base.B2i32(bX&255 == 58)&base.B2i32(G < dZ) == dZ {
		goto aG
	}
	bZ = 1
	d6 = 0
	*(*uint16)(unsafe.Add(a, uint32(s|p&7<<(uint(bZ)%32)))) = uint16(d6)
	d7 = y + bZ
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if d8 == d6 {
		goto aH
	}
	if p != 7 {
		eB = d7
		eC = p
		eD = d8
		goto E
	}
aI:
	H = 0
	goto d
af:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bP = ds - 48
	if 9 < uint32(bP) {
		c = l
		goto a
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(dt-48) {
		goto aJ
	}
	if ds == 48 {
		c = l
		goto a
	}
	hN = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	du = 48
	aR = hN - du
	ad = 10
	dv = bP*ad + dt - du
	hO = base.B2i32(uint32(aR) < uint32(ad))
	if uint32(aR) < uint32(ad) {
		goto aK
	}
	bQ = dv
aL:
	if 255 < uint32(bQ) {
		c = l
		goto a
	}
	if uint32(aR) < uint32(ad) {
		goto aM
	}
	dw = 2
aN:
	dx = bQ
	dy = dw
aO:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dx)
	aS = e + dy
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hP != 46 {
		c = l
		goto a
	}
	dz = aS + 1
	dA = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	bR = dA - 48
	if 9 < uint32(bR) {
		c = l
		goto a
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if 9 < uint32(dB-48) {
		goto aP
	}
	if dA == 48 {
		c = l
		goto a
	}
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	dC = 48
	aT = hQ - dC
	ae = 10
	dD = bR*ae + dB - dC
	hR = base.B2i32(uint32(aT) < uint32(ae))
	if uint32(aT) < uint32(ae) {
		goto aQ
	}
	bS = dD
aR:
	if 255 < uint32(bS) {
		c = l
		goto a
	}
	if uint32(aT) < uint32(ae) {
		goto aS
	}
	dE = 2
aT:
	dF = bS
	dG = dE
aU:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dF)
	aU = dG + dz
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hS != 46 {
		c = l
		goto a
	}
	dH = aU + 1
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	bT = dI - 48
	if 9 < uint32(bT) {
		c = l
		goto a
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(aU)+2)))
	if 9 < uint32(dJ-48) {
		goto aV
	}
	if dI == 48 {
		c = l
		goto a
	}
	hT = int32(*(*int8)(unsafe.Add(a, uint32(aU)+3)))
	dK = 48
	aV = hT - dK
	af = 10
	dL = bT*af + dJ - dK
	hU = base.B2i32(uint32(aV) < uint32(af))
	if uint32(aV) < uint32(af) {
		goto aW
	}
	bU = dL
aX:
	if 255 < uint32(bU) {
		c = l
		goto a
	}
	if uint32(aV) < uint32(af) {
		goto aY
	}
	dM = 2
aZ:
	dN = bU
	dO = dM
a0:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dN)
	aW = dO + dH
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hV != 46 {
		c = l
		goto a
	}
	dP = aW + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	bV = dQ - 48
	if 9 < uint32(bV) {
		c = l
		goto a
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(aW)+2)))
	if uint32(dR-48) <= 9 {
		goto a1
	}
	dV = 1
	dW = bV
a2:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dW)
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dV+dP))))
	H = base.B2i32(hY == 0)
	goto d
aJ:
	dx = bP
	dy = 1
	goto aO
aK:
	bQ = aR + dv*ad
	goto aL
aM:
	dw = 3
	goto aN
aP:
	dF = bR
	dG = 1
	goto aU
aQ:
	bS = aT + dD*ae
	goto aR
aS:
	dE = 3
	goto aT
aV:
	dN = bT
	dO = 1
	goto a0
aW:
	bU = aV + dL*af
	goto aX
aY:
	dM = 3
	goto aZ
a1:
	if dQ == 48 {
		c = l
		goto a
	}
	hW = int32(*(*int8)(unsafe.Add(a, uint32(aW)+3)))
	dS = 48
	aX = hW - dS
	ag = 10
	dT = bV*ag + dR - dS
	hX = base.B2i32(uint32(aX) < uint32(ag))
	if uint32(aX) < uint32(ag) {
		goto a3
	}
	bW = dT
a4:
	if 255 < uint32(bW) {
		c = l
		goto a
	}
	if uint32(aX) < uint32(ag) {
		goto a5
	}
	dU = 2
a6:
	dV = dU
	dW = bW
	goto a2
a3:
	bW = aX + dT*ag
	goto a4
a5:
	dU = 3
	goto a6
aD:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hZ == 58 {
		dY = e + 1
		goto aE
	}
	H = 0
	goto d
a7:
	n = 0
	eE = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	b5 = eE - 48
	if 9 < uint32(b5) {
		c = n
		goto a
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if 9 < uint32(eF-48) {
		goto a8
	}
	if eE == 48 {
		c = n
		goto a
	}
	ia = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	eG = 48
	a0 = ia - eG
	ai = 10
	eH = b5*ai + eF - eG
	ib = base.B2i32(uint32(a0) < uint32(ai))
	if uint32(a0) < uint32(ai) {
		goto a9
	}
	b6 = eH
ba:
	if 255 < uint32(b6) {
		c = n
		goto a
	}
	if uint32(a0) < uint32(ai) {
		goto bb
	}
	eI = 2
bc:
	eJ = b6
	eK = eI
bd:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(eJ)
	a1 = R + eK
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ic != 46 {
		c = n
		goto a
	}
	eL = a1 + 1
	eM = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	b7 = eM - 48
	if 9 < uint32(b7) {
		c = n
		goto a
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(a1)+2)))
	if 9 < uint32(eN-48) {
		goto be
	}
	if eM == 48 {
		c = n
		goto a
	}
	id = int32(*(*int8)(unsafe.Add(a, uint32(a1)+3)))
	eO = 48
	a2 = id - eO
	aj = 10
	eP = b7*aj + eN - eO
	ie = base.B2i32(uint32(a2) < uint32(aj))
	if uint32(a2) < uint32(aj) {
		goto bf
	}
	b8 = eP
bg:
	if 255 < uint32(b8) {
		c = n
		goto a
	}
	if uint32(a2) < uint32(aj) {
		goto bh
	}
	eQ = 2
bi:
	eR = b8
	eS = eQ
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(eR)
	a3 = eS + eL
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ig != 46 {
		c = n
		goto a
	}
	eT = a3 + 1
	eU = int32(*(*int8)(unsafe.Add(a, uint32(eT))))
	b9 = eU - 48
	if 9 < uint32(b9) {
		c = n
		goto a
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(a3)+2)))
	if 9 < uint32(eV-48) {
		goto bk
	}
	if eU == 48 {
		c = n
		goto a
	}
	ih = int32(*(*int8)(unsafe.Add(a, uint32(a3)+3)))
	eW = 48
	a4 = ih - eW
	ak = 10
	eX = b9*ak + eV - eW
	ii = base.B2i32(uint32(a4) < uint32(ak))
	if uint32(a4) < uint32(ak) {
		goto bl
	}
	ca = eX
bm:
	if 255 < uint32(ca) {
		c = n
		goto a
	}
	if uint32(a4) < uint32(ak) {
		goto bn
	}
	eY = 2
bo:
	eZ = ca
	e0 = eY
bp:
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(eZ)
	a5 = e0 + eT
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ij != 46 {
		c = n
		goto a
	}
	e1 = a5 + 1
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(e1))))
	cb = e2 - 48
	if 9 < uint32(cb) {
		c = n
		goto a
	}
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(a5)+2)))
	if uint32(e3-48) <= 9 {
		goto bq
	}
	e7 = 1
	e8 = cb
br:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(e8)
	im = int32(*(*uint8)(unsafe.Add(a, uint32(e7+e1))))
	c = base.B2i32(im == 0)
	goto a
E:
	p = p + 1
	y = eB
	G = eC
	bX = eD
	goto aF
bs:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	eB = b0 + 1
	eC = G
	eD = h9
	goto E
p:
	if ah < 0 {
		goto q
	}
	en = 1
	b4 = s + ah<<(uint(en)%32)
	eo = (Q-ah)<<(uint(en)%32) + 2
	if eo != 0 {
		goto bt
	}
bu:
	if 6 < Q {
		goto q
	}
	ep = 1
	eq = 7 - Q
	if eq <= ep {
		goto bv
	}
	er = eq
bw:
	es = er << 1
	if es == 0 {
		goto q
	}
	base.MemoryFill(m, b4, int32(0), es)
q:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	h = 8
	h1 = et<<(uint(h)%32) | int32(uint32(et)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h1)
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	h2 = eu<<(uint(h)%32) | int32(uint32(eu)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(h2)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	h3 = ev<<(uint(h)%32) | int32(uint32(ev)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(h3)
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	h4 = ew<<(uint(h)%32) | int32(uint32(ew)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(h4)
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	h5 = ex<<(uint(h)%32) | int32(uint32(ex)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(h5)
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	h6 = ey<<(uint(h)%32) | int32(uint32(ey)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(h6)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	h7 = ez<<(uint(h)%32) | int32(uint32(ez)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(h7)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	h8 = eA<<(uint(h)%32) | int32(uint32(eA)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(h8)
	if b3 == 0 {
		goto a7
	}
	H = 1
	goto d
l:
	*(*uint16)(unsafe.Add(a, uint32(s|p&7<<1))) = uint16(aY)
	b0 = y + aZ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 == 0 {
		goto bx
	}
	b2 = 0
	if p == 7 {
		c = b2
		goto a
	}
	if b1 == 58 {
		goto bs
	}
	if base.B2i32(G < 0)&base.B2i32(uint32(p) <= 5)|base.B2i32(b1 != 46) != 0 {
		c = b2
		goto a
	}
	el = 1
	em = p + el
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(s|em&7<<(uint(el)%32)))) = uint16(h0)
	Q = em
	R = y
	ah = G
	b3 = b2
	goto p
F:
	ea = 4
	eb = d9 + bY<<(uint(ea)%32)
	ec = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	ed = ec - 48
	if 10 <= uint32(ed) {
		goto by
	}
	ef = ed
bz:
	eg = eb<<(uint(ea)%32) + ef
	eh = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	ei = eh - 48
	if 10 <= uint32(ei) {
		goto bA
	}
	ek = ei
bB:
	aY = eg<<4 + ek
	aZ = 4
	goto l
bC:
	d9 = d5 - 87
	goto F
aG:
	d0 = base.I32_extend8_s(bX)
	d1 = d0 - 48
	if 10 <= uint32(d1) {
		goto bD
	}
	bY = d1
bE:
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	d4 = d3 - 48
	if uint32(d4) < 10 {
		d9 = d4
		goto F
	}
	d5 = d3 | 32
	if uint32(d5-97) <= 5 {
		goto bC
	}
	aY = bY
	aZ = 1
	goto l
bD:
	d2 = d0 | 32
	if 5 < uint32(d2-97) {
		goto aI
	}
	bY = d2 - 87
	goto bE
aH:
	Q = p
	R = d7
	ah = p
	b3 = bZ
	goto p
bF:
	aY = eg
	aZ = 3
	goto l
bG:
	aY = eb
	aZ = 2
	goto l
by:
	ee = ec | 32
	if 5 < uint32(ee-97) {
		goto bG
	}
	ef = ee - 87
	goto bz
bA:
	ej = eh | 32
	if 5 < uint32(ej-97) {
		goto bF
	}
	ek = ej - 87
	goto bB
bx:
	if base.B2i32(p == 7)|base.B2i32(0 <= G) != 0 {
		Q = p
		R = y
		ah = G
		b3 = 1
		goto p
	}
	H = 0
	goto d
bt:
	base.MemoryCopy(m, b4-Q<<1+14, b4, eo)
	goto bu
bv:
	er = ep
	goto bw
a8:
	eJ = b5
	eK = 1
	goto bd
a9:
	b6 = a0 + eH*ai
	goto ba
bb:
	eI = 3
	goto bc
be:
	eR = b7
	eS = 1
	goto bj
bf:
	b8 = a2 + eP*aj
	goto bg
bh:
	eQ = 3
	goto bi
bk:
	eZ = b9
	e0 = 1
	goto bp
bl:
	ca = a4 + eX*ak
	goto bm
bn:
	eY = 3
	goto bo
bq:
	if e2 == 48 {
		c = n
		goto a
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(a5)+3)))
	e4 = 48
	a6 = ik - e4
	al = 10
	e5 = cb*al + e3 - e4
	il = base.B2i32(uint32(a6) < uint32(al))
	if uint32(a6) < uint32(al) {
		goto bH
	}
	cc = e5
bI:
	if 255 < uint32(cc) {
		c = n
		goto a
	}
	if uint32(a6) < uint32(al) {
		goto bJ
	}
	e6 = 2
bK:
	e7 = e6
	e8 = cc
	goto br
bH:
	cc = a6 + e5*al
	goto bI
bJ:
	e6 = 3
	goto bK
ah:
	in = 2
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(in)
	e9 = 65535
	fa = aQ & e9
	fb = 8
	io = (fa<<(uint(fb)%32) | int32(uint32(fa)>>(uint(fb)%32))) & e9
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(io)
	*(*int32)(unsafe.Add(a, uint32(bw))) = 32
	K = 0
	goto f
b:
	J = d
	goto e
aj:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fH == 58 {
		goto bL
	}
	fI = e
bM:
	q = 0
	z = fI
	I = -1
	cl = fH
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = 0
	if base.B2i32(cl&255 == 58)&base.B2i32(I < fJ) == fJ {
		goto bO
	}
	cn = 1
	fQ = 0
	*(*uint16)(unsafe.Add(a, uint32(t|q&7<<(uint(cn)%32)))) = uint16(fQ)
	fR = z + cn
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fS == fQ {
		goto bP
	}
	if q != 7 {
		gl = fR
		gm = q
		gn = fS
		goto G
	}
bQ:
	J = 0
	goto e
ai:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	cd = fc - 48
	if 9 < uint32(cd) {
		d = j
		goto b
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(fd-48) {
		goto bR
	}
	if fc == 48 {
		d = j
		goto b
	}
	iq = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	fe = 48
	a7 = iq - fe
	am = 10
	ff = cd*am + fd - fe
	ir = base.B2i32(uint32(a7) < uint32(am))
	if uint32(a7) < uint32(am) {
		goto bS
	}
	ce = ff
bT:
	if 255 < uint32(ce) {
		d = j
		goto b
	}
	if uint32(a7) < uint32(am) {
		goto bU
	}
	fg = 2
bV:
	fh = ce
	fi = fg
bW:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fh)
	a8 = e + fi
	is = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if is != 46 {
		d = j
		goto b
	}
	fj = a8 + 1
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	cf = fk - 48
	if 9 < uint32(cf) {
		d = j
		goto b
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(a8)+2)))
	if 9 < uint32(fl-48) {
		goto bX
	}
	if fk == 48 {
		d = j
		goto b
	}
	it = int32(*(*int8)(unsafe.Add(a, uint32(a8)+3)))
	fm = 48
	a9 = it - fm
	an = 10
	fn = cf*an + fl - fm
	iu = base.B2i32(uint32(a9) < uint32(an))
	if uint32(a9) < uint32(an) {
		goto bY
	}
	cg = fn
bZ:
	if 255 < uint32(cg) {
		d = j
		goto b
	}
	if uint32(a9) < uint32(an) {
		goto b0
	}
	fo = 2
b1:
	fp = cg
	fq = fo
b2:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fp)
	ba = fq + fj
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if iv != 46 {
		d = j
		goto b
	}
	fr = ba + 1
	fs = int32(*(*int8)(unsafe.Add(a, uint32(fr))))
	ch = fs - 48
	if 9 < uint32(ch) {
		d = j
		goto b
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(ba)+2)))
	if 9 < uint32(ft-48) {
		goto b3
	}
	if fs == 48 {
		d = j
		goto b
	}
	iw = int32(*(*int8)(unsafe.Add(a, uint32(ba)+3)))
	fu = 48
	bb = iw - fu
	ao = 10
	fv = ch*ao + ft - fu
	ix = base.B2i32(uint32(bb) < uint32(ao))
	if uint32(bb) < uint32(ao) {
		goto b4
	}
	ci = fv
b5:
	if 255 < uint32(ci) {
		d = j
		goto b
	}
	if uint32(bb) < uint32(ao) {
		goto b6
	}
	fw = 2
b7:
	fx = ci
	fy = fw
b8:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(fx)
	bc = fy + fr
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if iy != 46 {
		d = j
		goto b
	}
	fz = bc + 1
	fA = int32(*(*int8)(unsafe.Add(a, uint32(fz))))
	cj = fA - 48
	if 9 < uint32(cj) {
		d = j
		goto b
	}
	fB = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	if uint32(fB-48) <= 9 {
		goto b9
	}
	fF = 1
	fG = cj
ca:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fG)
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(fF+fz))))
	J = base.B2i32(iB == 0)
	goto e
bR:
	fh = cd
	fi = 1
	goto bW
bS:
	ce = a7 + ff*am
	goto bT
bU:
	fg = 3
	goto bV
bX:
	fp = cf
	fq = 1
	goto b2
bY:
	cg = a9 + fn*an
	goto bZ
b0:
	fo = 3
	goto b1
b3:
	fx = ch
	fy = 1
	goto b8
b4:
	ci = bb + fv*ao
	goto b5
b6:
	fw = 3
	goto b7
b9:
	if fA == 48 {
		d = j
		goto b
	}
	iz = int32(*(*int8)(unsafe.Add(a, uint32(bc)+3)))
	fC = 48
	bd = iz - fC
	ap = 10
	fD = cj*ap + fB - fC
	iA = base.B2i32(uint32(bd) < uint32(ap))
	if uint32(bd) < uint32(ap) {
		goto cb
	}
	ck = fD
cc:
	if 255 < uint32(ck) {
		d = j
		goto b
	}
	if uint32(bd) < uint32(ap) {
		goto cd
	}
	fE = 2
ce:
	fF = fE
	fG = ck
	goto ca
cb:
	ck = bd + fD*ap
	goto cc
cd:
	fE = 3
	goto ce
bL:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iC == 58 {
		fI = e + 1
		goto bM
	}
	J = 0
	goto e
cf:
	o = 0
	gp = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	ct = gp - 48
	if 9 < uint32(ct) {
		d = o
		goto b
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if 9 < uint32(gq-48) {
		goto cg
	}
	if gp == 48 {
		d = o
		goto b
	}
	iN = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	gr = 48
	bg = iN - gr
	ar = 10
	gs = ct*ar + gq - gr
	iO = base.B2i32(uint32(bg) < uint32(ar))
	if uint32(bg) < uint32(ar) {
		goto ch
	}
	cu = gs
ci:
	if 255 < uint32(cu) {
		d = o
		goto b
	}
	if uint32(bg) < uint32(ar) {
		goto cj
	}
	gt = 2
ck:
	gu = cu
	gv = gt
cl:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gu)
	bh = T + gv
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if iP != 46 {
		d = o
		goto b
	}
	gw = bh + 1
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	cv = gx - 48
	if 9 < uint32(cv) {
		d = o
		goto b
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bh)+2)))
	if 9 < uint32(gy-48) {
		goto cm
	}
	if gx == 48 {
		d = o
		goto b
	}
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(bh)+3)))
	gz = 48
	bi = iQ - gz
	as = 10
	gA = cv*as + gy - gz
	iR = base.B2i32(uint32(bi) < uint32(as))
	if uint32(bi) < uint32(as) {
		goto cn
	}
	cw = gA
co:
	if 255 < uint32(cw) {
		d = o
		goto b
	}
	if uint32(bi) < uint32(as) {
		goto cp
	}
	gB = 2
cq:
	gC = cw
	gD = gB
cr:
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(gC)
	bj = gD + gw
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if iS != 46 {
		d = o
		goto b
	}
	gE = bj + 1
	gF = int32(*(*int8)(unsafe.Add(a, uint32(gE))))
	cx = gF - 48
	if 9 < uint32(cx) {
		d = o
		goto b
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(bj)+2)))
	if 9 < uint32(gG-48) {
		goto cs
	}
	if gF == 48 {
		d = o
		goto b
	}
	iT = int32(*(*int8)(unsafe.Add(a, uint32(bj)+3)))
	gH = 48
	bk = iT - gH
	at = 10
	gI = cx*at + gG - gH
	iU = base.B2i32(uint32(bk) < uint32(at))
	if uint32(bk) < uint32(at) {
		goto ct
	}
	cy = gI
cu:
	if 255 < uint32(cy) {
		d = o
		goto b
	}
	if uint32(bk) < uint32(at) {
		goto cv
	}
	gJ = 2
cw:
	gK = cy
	gL = gJ
cx:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(gK)
	bl = gL + gE
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if iV != 46 {
		d = o
		goto b
	}
	gM = bl + 1
	gN = int32(*(*int8)(unsafe.Add(a, uint32(gM))))
	cz = gN - 48
	if 9 < uint32(cz) {
		d = o
		goto b
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(bl)+2)))
	if uint32(gO-48) <= 9 {
		goto cy
	}
	gS = 1
	gT = cz
cz:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(gT)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(gS+gM))))
	d = base.B2i32(iY == 0)
	goto b
G:
	q = q + 1
	z = gl
	I = gm
	cl = gn
	goto bN
cA:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	gl = co + 1
	gm = I
	gn = iM
	goto G
r:
	if aq < 0 {
		goto s
	}
	f7 = 1
	cs = t + aq<<(uint(f7)%32)
	f8 = (S-aq)<<(uint(f7)%32) + 2
	if f8 != 0 {
		goto cB
	}
cC:
	if 6 < S {
		goto s
	}
	f9 = 1
	ga = 7 - S
	if ga <= f9 {
		goto cD
	}
	gb = ga
cE:
	gc = gb << 1
	if gc == 0 {
		goto s
	}
	base.MemoryFill(m, cs, int32(0), gc)
s:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	k = 8
	iE = gd<<(uint(k)%32) | int32(uint32(gd)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(iE)
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	iF = ge<<(uint(k)%32) | int32(uint32(ge)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(iF)
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	iG = gf<<(uint(k)%32) | int32(uint32(gf)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(iG)
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	iH = gg<<(uint(k)%32) | int32(uint32(gg)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(iH)
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+8)))
	iI = gh<<(uint(k)%32) | int32(uint32(gh)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(iI)
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	iJ = gi<<(uint(k)%32) | int32(uint32(gi)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(iJ)
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(t)+12)))
	iK = gj<<(uint(k)%32) | int32(uint32(gj)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(iK)
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(t)+14)))
	iL = gk<<(uint(k)%32) | int32(uint32(gk)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(iL)
	if cr == 0 {
		goto cf
	}
	J = 1
	goto e
m:
	*(*uint16)(unsafe.Add(a, uint32(t|q&7<<1))) = uint16(be)
	co = z + bf
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if cp == 0 {
		goto cF
	}
	cq = 0
	if q == 7 {
		d = cq
		goto b
	}
	if cp == 58 {
		goto cA
	}
	if base.B2i32(I < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(cp != 46) != 0 {
		d = cq
		goto b
	}
	f5 = 1
	f6 = q + f5
	iD = 0
	*(*uint16)(unsafe.Add(a, uint32(t|f6&7<<(uint(f5)%32)))) = uint16(iD)
	S = f6
	T = z
	aq = I
	cr = cq
	goto r
H:
	fU = 4
	fV = fT + cm<<(uint(fU)%32)
	fW = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	fX = fW - 48
	if 10 <= uint32(fX) {
		goto cG
	}
	fZ = fX
cH:
	f0 = fV<<(uint(fU)%32) + fZ
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	f2 = f1 - 48
	if 10 <= uint32(f2) {
		goto cI
	}
	f4 = f2
cJ:
	be = f0<<4 + f4
	bf = 4
	goto m
cK:
	fT = fP - 87
	goto H
bO:
	fK = base.I32_extend8_s(cl)
	fL = fK - 48
	if 10 <= uint32(fL) {
		goto cL
	}
	cm = fL
cM:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	fO = fN - 48
	if uint32(fO) < 10 {
		fT = fO
		goto H
	}
	fP = fN | 32
	if uint32(fP-97) <= 5 {
		goto cK
	}
	be = cm
	bf = 1
	goto m
cL:
	fM = fK | 32
	if 5 < uint32(fM-97) {
		goto bQ
	}
	cm = fM - 87
	goto cM
bP:
	S = q
	T = fR
	aq = q
	cr = cn
	goto r
cN:
	be = f0
	bf = 3
	goto m
cO:
	be = fV
	bf = 2
	goto m
cG:
	fY = fW | 32
	if 5 < uint32(fY-97) {
		goto cO
	}
	fZ = fY - 87
	goto cH
cI:
	f3 = f1 | 32
	if 5 < uint32(f3-97) {
		goto cN
	}
	f4 = f3 - 87
	goto cJ
cF:
	if base.B2i32(q == 7)|base.B2i32(0 <= I) != 0 {
		S = q
		T = z
		aq = I
		cr = 1
		goto r
	}
	J = 0
	goto e
cB:
	base.MemoryCopy(m, cs-S<<1+14, cs, f8)
	goto cC
cD:
	gb = f9
	goto cE
cg:
	gu = ct
	gv = 1
	goto cl
ch:
	cu = bg + gs*ar
	goto ci
cj:
	gt = 3
	goto ck
cm:
	gC = cv
	gD = 1
	goto cr
cn:
	cw = bi + gA*as
	goto co
cp:
	gB = 3
	goto cq
cs:
	gK = cx
	gL = 1
	goto cx
ct:
	cy = bk + gI*at
	goto cu
cv:
	gJ = 3
	goto cw
cy:
	if gN == 48 {
		d = o
		goto b
	}
	iW = int32(*(*int8)(unsafe.Add(a, uint32(bl)+3)))
	gP = 48
	bm = iW - gP
	au = 10
	gQ = cz*au + gO - gP
	iX = base.B2i32(uint32(bm) < uint32(au))
	if uint32(bm) < uint32(au) {
		goto cP
	}
	cA = gQ
cQ:
	if 255 < uint32(cA) {
		d = o
		goto b
	}
	if uint32(bm) < uint32(au) {
		goto cR
	}
	gR = 2
cS:
	gS = gR
	gT = cA
	goto cz
cP:
	cA = bm + gQ*au
	goto cQ
cR:
	gR = 3
	goto cS
ak:
	iZ = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(iZ)
	gU = 65535
	gV = aQ & gU
	gW = 8
	i0 = (gV<<(uint(gW)%32) | int32(uint32(gV)>>(uint(gW)%32))) & gU
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(i0)
	*(*int32)(unsafe.Add(a, uint32(bw))) = 16
	K = 0
	goto f
al:
	bn = -1
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if U == 0 {
		K = bn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8434922, x)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto c
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if i4&64 != 0 {
		K = bn
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(U)))
	gX = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = gX
	if gX != 0 {
		K = bn
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, U)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto c
	}
	K = bn
	goto f
am:
	jj = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(r))) = jk
	gZ = 65535
	g0 = aQ & gZ
	g1 = 8
	i8 = (g0<<(uint(g1)%32) | int32(uint32(g0)>>(uint(g1)%32))) & gZ
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(bw))) = 16
	g2 = 0
	goto an
ao:
	jb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = r
	g4 = jb
	goto u
v:
	cC = 0
	base.MemoryFill(m, u+12, cC, int32(68))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = g5
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = hj
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cN + 16
	g7 = 8
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = g4
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bp
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(base.B2i32(bp != cC))
	m.StepsLeft = b - 1
	jg = Fn2388(m, cJ, 7, cC, u+g7)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto c
	}
	if jg != 0 {
		cD = -1
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cD = ji
	goto w
}
func Fn2190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aO, c, ah, G, aP, H, ai, aj, aQ, aR, aS, ak, aT, al, am int32
	var aU, aV, I, J, K, L, aW, an, aX, e, aY, ao, aZ, a0, N, O int32
	var a1, ap, P, aq, x, y, a2, ar, a3, a4, as, Q, at, R, S, a5 int32
	var a6, a7, a8, T, a9, ba, au, bb, bc, l, U, bd, av, d, be, bf int32
	var bg, bh, bi, n, bj, bk, bl, o, bm, bn, bo, bp, p, bq, br, bs int32
	var bt, bu, bv, aw, q, V, W, bw, z, ax, r, bx, X, Y, ay, az int32
	var f, A, by, bz, aA, g, bA, bB, bC, bD, bE, s, bF, bG, aB, aC int32
	var t, Z, aa, bH, B, aD, u, bI, ab, ac, aE, aF, h, C, bJ, bK int32
	var aG, i, bL, bM, bN, bO, bP, aH, v, ad, ae, bQ, aI, D, aJ, w int32
	var bR, af, ag, aK, aL, j, E, bS, bT, aM, k, bU, bV, bW, bX, bY int32
	var aN int32
	_, _, _, _, _, _, _, _ = aY, aZ, bB, bD, bM, bO, bV, bX
	F = 0
	aO = m.G0
	c = aO - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ah)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(G) {
		goto q
	}
	if G == 0 {
		goto f
	}
	H = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai != 6 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = aS
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
t:
	if G != 2 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aT - 2 {
	case 0:
		goto u
	case 1:
		an = 1
		goto j
	default:
	}
	al = 2
	am = l0 - -64
	m.StepsLeft = b - 1
	aU = Fn2819(m, am, c+39, al)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto f
	}
	I = 9
	J = am
	K = al
	L = 2
k:
	m.StepsLeft = b - 1
	Fn2807(m, I, K, 0, L, J)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn117(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != 0 {
		goto v
	}
	T = 0
w:
	m.StepsLeft = b - 1
	a9 = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	au = *(*int32)(unsafe.Add(a, _consts[42]))
	bb = *(*int32)(unsafe.Add(a, uint32(au)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(au)+16))
	l = bc
	U = bb * 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto l
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bd == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		goto y
	}
z:
	if av != 0 {
		goto A
	}
B:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if bg == 1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(v)+16)))
	if 57 < ad {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad <= 47 {
		goto E
	}
F:
	aI = 16
	D = v + aI
	aJ = c + aI
	w = 0
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	af = base.B2i32(bR == 45)
	ag = int32(*(*int8)(unsafe.Add(a, uint32(D+af))))
	if base.B2i32(ag == 48)&base.B2i32(2 <= uint32(ae)) != 0 {
		k = w
		goto c
	}
	aK = ae - af
	aL = 10
	if base.B2i32(aL < aK)|base.B2i32(aK == aL)&base.B2i32(51 <= ag) != 0 {
		k = w
		goto c
	}
	j = ag - 48
	E = af + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j
	if ae == E {
		goto H
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	aM = (bT - 48) & 255
	if 9 < uint32(aM) {
		k = w
		goto c
	}
	j = j*10 + aM
	E = E + 1
	goto G
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(an)
	goto f
u:
	an = 0
	goto j
q:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		I = ah
		J = F
		K = F
		L = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	aj = 1
	if ai == aj {
		ak = 0
		goto s
	}
	m.StepsLeft = b - 1
	aQ = Fn2829(m, H, c+40, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto t
	}
	I = 9
	J = H
	K = aj
	L = 5
	goto k
v:
	aY = 11250896
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == 0 {
		goto I
	}
	N = ao
J:
	O = *(*int32)(unsafe.Add(a, _consts[43]))
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
	ap = *(*int32)(unsafe.Add(a, uint32(O+(a1|N)<<2)))
	if ap == -1 {
		goto m
	}
	P = ap + O
	aq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aq == e {
		R = P
		goto n
	}
	x = P
	y = aq
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(a2 != N) != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != a3 {
		goto o
	}
	m.StepsLeft = b - 1
	a4 = Fn6131(m, y+16, e+16, ar)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		R = x
		goto n
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if as == -1 {
		goto m
	}
	Q = as + O
	at = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if at != e {
		x = Q
		y = at
		goto K
	}
	R = Q
n:
	S = R
L:
	if S == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	T = a8
	goto w
I:
	m.StepsLeft = b - 1
	aZ = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = a0
	goto J
m:
	S = 0
	goto L
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8496971, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
b:
	aN = 24
	l = l + aN
	U = U - aN
	goto x
y:
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if be != T {
		goto b
	}
	goto z
A:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if bf == 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	bh = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != 0 {
		goto N
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2850(m, c+16, 8478031, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn2850(m, c+16, 8478019, 11)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	m.StepsLeft = b - 1
	Fn2849(m, c+16, 8415342, 6, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < V {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V <= 47 {
		goto R
	}
S:
	z = q + 16
	ax = c + 44
	r = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = base.B2i32(bx == 45)
	Y = int32(*(*int8)(unsafe.Add(a, uint32(z+X))))
	if base.B2i32(Y == 48)&base.B2i32(2 <= uint32(W)) != 0 {
		g = r
		goto d
	}
	ay = W - X
	az = 10
	if base.B2i32(az < ay)|base.B2i32(ay == az)&base.B2i32(51 <= Y) != 0 {
		g = r
		goto d
	}
	f = Y - 48
	A = X + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f
	if W == A {
		goto U
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aA = (bz - 48) & 255
	if 9 < uint32(aA) {
		g = r
		goto d
	}
	f = f*10 + aA
	A = A + 1
	goto T
N:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bj&64 == 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn2853(m, c+16, 8478031, 12, n)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
V:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
	goto W
O:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bm&64 == 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn2853(m, c+16, 8478031, 12, o)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
	goto Y
P:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bq&64 == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn2853(m, c+16, 8478019, 11, p)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto Q
Z:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
	goto aa
h:
	m.StepsLeft = b - 1
	bD = Fn4453(m, aw, q, c+16)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
R:
	if V != 45 {
		goto h
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((bw-58)&255) < 246 {
		goto h
	}
	goto S
ab:
	if g == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bB = Fn4467(m, aw, bA, c+16)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
d:
	goto ab
U:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if by == 45 {
		goto ac
	}
	if f < 0 {
		g = r
		goto d
	}
ad:
	g = 1
	goto d
ac:
	if f-1 < 0 {
		g = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0 - f
	goto ad
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bF&64 != 0 {
		goto ae
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bG + 1
	aB = 262
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Z <= 47 {
		goto ag
	}
ah:
	B = t + 16
	aD = c + 44
	u = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ab = base.B2i32(bI == 45)
	ac = int32(*(*int8)(unsafe.Add(a, uint32(B+ab))))
	if base.B2i32(ac == 48)&base.B2i32(2 <= uint32(aa)) != 0 {
		i = u
		goto e
	}
	aE = aa - ab
	aF = 10
	if base.B2i32(aF < aE)|base.B2i32(aE == aF)&base.B2i32(51 <= ac) != 0 {
		i = u
		goto e
	}
	h = ac - 48
	C = ab + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = h
	if aa == C {
		goto aj
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	aG = (bK - 48) & 255
	if 9 < uint32(aG) {
		i = u
		goto e
	}
	h = h*10 + aG
	C = C + 1
	goto ai
ae:
	aB = 6
	goto af
i:
	m.StepsLeft = b - 1
	bO = Fn4453(m, aC, t, c+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
ag:
	if Z != 45 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bH-58)&255) < 246 {
		goto i
	}
	goto ah
ak:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bM = Fn4467(m, aC, bL, c+16)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
e:
	goto ak
aj:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bJ == 45 {
		goto al
	}
	if h < 0 {
		i = u
		goto e
	}
am:
	i = 1
	goto e
al:
	if h-1 < 0 {
		i = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0 - h
	goto am
g:
	m.StepsLeft = b - 1
	bX = Fn4453(m, aH, v, 11252440)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
E:
	if ad != 45 {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if uint32((bQ-58)&255) < 246 {
		goto g
	}
	goto F
an:
	if k == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bV = Fn4467(m, aH, bU, 11252440)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
c:
	goto an
H:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bS == 45 {
		goto ao
	}
	if j < 0 {
		k = w
		goto c
	}
ap:
	k = 1
	goto c
ao:
	if j-1 < 0 {
		k = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0 - j
	goto ap
}
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, d9, d, ae, ea, eb, ec, ed, cn, N, bl, bm, co, cp, ee int32
	var af, bn, cq, bo, ef, bp, eg, cr, eh, bq, cs, ct, cu, br, ei, bs int32
	var ej, bt, ek, el, bu, cv, em, ag, cw, en, cx, eo, ep, eq, O, er int32
	var es, cy, et, eu, x, e, f, c, ah, ev, ai, bv, aj, ew, ak, bw int32
	var al, ex, cz, am, bx, an, ey, cA, i, j, P, cB, ez, ao, by, eA int32
	var cC, cD, cE, cF, bz, cG, bA, y, z, ap, cH, eB, cI, cJ, cK, aq int32
	var eC, ar, bB, as, eD, at, bC, au, eE, cL, av, bD, aw, eF, cM, k int32
	var l, Q, cN, eG, ax, bE, eH, cO, cP, cQ, cR, bF, cS, bG, A, B int32
	var ay, cT, eI, cU, cV, cW, az, eJ, aA, bH, aB, eK, aC, bI, aD, eL int32
	var cX, aE, bJ, aF, eM, cY, n, o, R, cZ, eN, aG, bK, eO, c0, c1 int32
	var c2, c3, bL, c4, bM, C, D, aH, c5, eP, c6, c7, c8, aI, eQ, aJ int32
	var bN, aK, eR, aL, bO, aM, eS, c9, aN, bP, aO, eT, da, p, q, S int32
	var eU, aP, bQ, eV, db, dc, dd, de, bR, df, bS, E, F, aQ, dg, eW int32
	var dh, di, dj, aR, eX, aS, bT, aT, eY, aU, bU, aV, eZ, dk, aW, bV int32
	var aX, e0, dl, r, s, T, e1, aY, bW, e2, dm, dn, do, dp, bX, dq int32
	var bY, G, H, aZ, dr, e3, ds, dt, du, a0, e4, a1, bZ, a2, e5, a3 int32
	var b0, a4, e6, dv, a5, b1, a6, e7, dw, t, u, U, e8, a7, b2, e9 int32
	var dx, dy, dz, dA, b3, dB, b4, I, J, a8, dC, fa, dD, dE, dF, a9 int32
	var fb, ba, b5, bb, fc, bc, b6, bd, fd, dG, be, b7, bf, fe, dH, v int32
	var w, V, ff, bg, b8, fg, dI, dJ, dK, dL, b9, dM, ca, K, L, bh int32
	var dN, fh, dO, dP, dQ, cb, fi, cc, fj, cd, fk, fl, bi, dR, dS, W int32
	var X, Y, dT, bj, dU, Z, fm, fn, fo, dV, dW, fp, ce, cf, cg, ch int32
	var aa, fq, fr, fs, dX, dY, bk, ft, fu, fv, dZ, ci, d0, cj, fw, ck int32
	var fx, d1, fy, cl, d2, d3, ab, d4, ac, cm, fz, fA, d5, fB, d6, d7 int32
	var fC, fD, fE, d8, fF, ad int32
	h = l2
	g = l3
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	cn = base.B2i32(l4 == -1)
	N = eb
	bl = ec
	bm = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl != 0 {
		goto E
	}
	if l5 != 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ei + 1
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bs) < uint32(ej) {
		bu = bs
		cv = br
		goto H
	}
	bt = bs
I:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, bt)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = bt
	cv = el
H:
	em = 10
	*(*uint8)(unsafe.Add(a, uint32(bu+cv+15))) = uint8(em)
	ag = bu
t:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+ag)+16)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	ep = Fn2389(m, l0, cx+16, eo)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto r
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if er&64 != 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	cy = es - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4610(m, O)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return ep
c:
	N = N + (ea<<1&8 ^ 24)
	bl = bl - 1
	bm = ad
	goto D
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = ab
	ac = bm + 1
	if ed != ac {
		goto J
	}
K:
	if x == 0 {
		ad = ac
		goto c
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fD&64 != 0 {
		ad = ac
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	d8 = fE - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		ad = ac
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ad = ac
	goto c
L:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci != 0 {
		goto M
	}
	ck = c
N:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, ck)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cl = ck
	d2 = d1
	d3 = fy
O:
	if c == 0 {
		ab = cl
		goto s
	}
	base.MemoryCopy(m, d2+d3+16, f, c)
	ab = cl
	goto s
b:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto P
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fi + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cc) < uint32(fj) {
		bi = cc
		dR = cb
		goto Q
	}
	cd = cc
R:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, cd)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cd
	dR = fl
Q:
	*(*uint8)(unsafe.Add(a, uint32(bi+dR+15))) = uint8(g)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bi
	W = bi
	X = f
	Y = dS
	dT = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < uint32(f+c) {
		goto T
	}
	bk = W + 1
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ft) <= uint32(bk) {
		goto U
	}
	dZ = Y
V:
	*(*uint8)(unsafe.Add(a, uint32(bk+dZ+15))) = uint8(g)
	ab = bk
	goto s
u:
	f = e + 16
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = 0
	if base.B2i32(f&3 == ah)|base.B2i32(c == ah) == ah {
		goto W
	}
	i = f
	j = c
	P = base.B2i32(c != ah)
k:
	if P == 0 {
		goto v
	}
	cB = h & 255
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(cB == ez)|base.B2i32(uint32(j) < 4) == 0 {
		goto X
	}
	cG = i
	bA = j
Y:
	if bA == 0 {
		goto v
	}
	y = cG
	z = bA
d:
	ap = y
	cH = z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if h&255 == eB {
		goto aa
	}
	cI = 1
	cJ = cH - cI
	if cJ != 0 {
		ap = ap + cI
		cH = cJ
		goto Z
	}
v:
	cK = 0
ab:
	if cK != 0 {
		goto b
	}
	aq = 0
	if base.B2i32(f&3 == aq)|base.B2i32(c == aq) == aq {
		goto ac
	}
	k = f
	l = c
	Q = base.B2i32(c != aq)
l:
	if Q == 0 {
		goto w
	}
	cN = g & 255
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(cN == eG)|base.B2i32(uint32(l) < 4) == 0 {
		goto ad
	}
	cS = k
	bG = l
ae:
	if bG == 0 {
		goto w
	}
	A = cS
	B = bG
e:
	ay = A
	cT = B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if g&255 == eI {
		goto ag
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		ay = ay + cU
		cT = cV
		goto af
	}
w:
	cW = 0
ah:
	if cW != 0 {
		goto b
	}
	if cn == 0 {
		goto ai
	}
aj:
	aI = 0
	if base.B2i32(f&3 == aI)|base.B2i32(c == aI) == aI {
		goto ak
	}
	p = f
	q = c
	S = base.B2i32(c != aI)
m:
	if S == 0 {
		goto x
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(10 == eU)|base.B2i32(uint32(q) < 4) == 0 {
		goto al
	}
	df = p
	bS = q
am:
	if bS == 0 {
		goto x
	}
	E = df
	F = bS
f:
	aQ = E
	dg = F
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if 10 == eW {
		goto ao
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aQ = aQ + dh
		dg = di
		goto an
	}
x:
	dj = 0
ap:
	if dj != 0 {
		goto b
	}
	aR = 0
	if base.B2i32(f&3 == aR)|base.B2i32(c == aR) == aR {
		goto aq
	}
	r = f
	s = c
	T = base.B2i32(c != aR)
n:
	if T == 0 {
		goto y
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(13 == e1)|base.B2i32(uint32(s) < 4) == 0 {
		goto ar
	}
	dq = r
	bY = s
as:
	if bY == 0 {
		goto y
	}
	G = dq
	H = bY
g:
	aZ = G
	dr = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 13 == e3 {
		goto au
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		aZ = aZ + ds
		dr = dt
		goto at
	}
y:
	du = 0
av:
	if du != 0 {
		goto b
	}
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(c == a0) == a0 {
		goto aw
	}
	t = f
	u = c
	U = base.B2i32(c != a0)
o:
	if U == 0 {
		goto z
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(9 == e8)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	dB = t
	b4 = u
ay:
	if b4 == 0 {
		goto z
	}
	I = dB
	J = b4
h:
	a8 = I
	dC = J
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if 9 == fa {
		goto aA
	}
	dD = 1
	dE = dC - dD
	if dE != 0 {
		a8 = a8 + dD
		dC = dE
		goto az
	}
z:
	dF = 0
aB:
	if dF != 0 {
		goto b
	}
	a9 = 0
	if base.B2i32(f&3 == a9)|base.B2i32(c == a9) == a9 {
		goto aC
	}
	v = f
	w = c
	V = base.B2i32(c != a9)
p:
	if V == 0 {
		goto A
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(32 == ff)|base.B2i32(uint32(w) < 4) == 0 {
		goto aD
	}
	dM = v
	ca = w
aE:
	if ca == 0 {
		goto A
	}
	K = dM
	L = ca
i:
	bh = K
	dN = L
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if 32 == fh {
		goto aG
	}
	dO = 1
	dP = dN - dO
	if dP != 0 {
		bh = bh + dO
		dN = dP
		goto aF
	}
A:
	dQ = 0
aH:
	if dQ == 0 {
		goto L
	}
	goto b
aI:
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	x = 0
	e = eu
	goto u
E:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if co == 6 {
		goto aI
	}
	if co == 0 {
		ad = bm
		goto c
	}
	m.StepsLeft = b - 1
	cp = Fn4361(m, N)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		x = cp
		e = cp
		goto u
	}
a:
	m.StepsLeft = b
	return 0
F:
	af = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 0 {
		goto aJ
	}
	bp = af
aK:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, bp)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bq = bp
	cs = cr
	ct = eh
aL:
	if af == 0 {
		ag = bq
		goto t
	}
	cu = 16
	base.MemoryCopy(m, cs+ct+cu, l5+cu, af)
	ag = bq
	goto t
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = cq + af
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bo) < uint32(ef) {
		bq = bo
		cs = bn
		ct = cq
		goto aL
	}
	bp = bo
	goto aK
G:
	bt = 1
	goto I
W:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ev == h&255 {
		goto aM
	}
	ai = c - 1
	bv = 0
	aj = e + 17
	if base.B2i32(aj&3 == bv)|base.B2i32(ai == bv) != 0 {
		i = aj
		j = ai
		P = base.B2i32(ai != bv)
		goto k
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ew == h&255 {
		y = aj
		z = ai
		goto d
	}
	ak = c - 2
	bw = 0
	al = e + 18
	if base.B2i32(al&3 == bw)|base.B2i32(ak == bw) != 0 {
		i = al
		j = ak
		P = base.B2i32(ak != bw)
		goto k
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ex == h&255 {
		y = al
		z = ak
		goto d
	}
	cz = 3
	am = c - cz
	bx = 0
	an = e + 19
	if base.B2i32(an&cz == bx)|base.B2i32(am == bx) != 0 {
		i = an
		j = am
		P = base.B2i32(am != bx)
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ey == h&255 {
		y = an
		z = am
		goto d
	}
	cA = c - 4
	i = e + 20
	j = cA
	P = base.B2i32(cA != 0)
	goto k
aM:
	y = f
	z = c
	goto d
X:
	ao = i
	by = j
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = eA ^ cB*16843009
	cD = -2139062144
	if (16843008-cC|cC)&cD != cD {
		y = ao
		z = by
		goto d
	}
	cE = 4
	cF = ao + cE
	bz = by - cE
	if 3 < uint32(bz) {
		ao = cF
		by = bz
		goto aN
	}
	cG = cF
	bA = bz
	goto Y
aa:
	cK = ap
	goto ab
ac:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eC == g&255 {
		goto aO
	}
	ar = c - 1
	bB = 0
	as = e + 17
	if base.B2i32(as&3 == bB)|base.B2i32(ar == bB) != 0 {
		k = as
		l = ar
		Q = base.B2i32(ar != bB)
		goto l
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eD == g&255 {
		A = as
		B = ar
		goto e
	}
	at = c - 2
	bC = 0
	au = e + 18
	if base.B2i32(au&3 == bC)|base.B2i32(at == bC) != 0 {
		k = au
		l = at
		Q = base.B2i32(at != bC)
		goto l
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eE == g&255 {
		A = au
		B = at
		goto e
	}
	cL = 3
	av = c - cL
	bD = 0
	aw = e + 19
	if base.B2i32(aw&cL == bD)|base.B2i32(av == bD) != 0 {
		k = aw
		l = av
		Q = base.B2i32(av != bD)
		goto l
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eF == g&255 {
		A = aw
		B = av
		goto e
	}
	cM = c - 4
	k = e + 20
	l = cM
	Q = base.B2i32(cM != 0)
	goto l
aO:
	A = f
	B = c
	goto e
ad:
	ax = k
	bE = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ax)))
	cO = eH ^ cN*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		A = ax
		B = bE
		goto e
	}
	cQ = 4
	cR = ax + cQ
	bF = bE - cQ
	if 3 < uint32(bF) {
		ax = cR
		bE = bF
		goto aP
	}
	cS = cR
	bG = bF
	goto ae
ag:
	cW = ay
	goto ah
ai:
	az = 0
	if base.B2i32(f&3 == az)|base.B2i32(c == az) == az {
		goto aQ
	}
	n = f
	o = c
	R = base.B2i32(c != az)
q:
	if R == 0 {
		goto B
	}
	cZ = l4 & 255
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(cZ == eN)|base.B2i32(uint32(o) < 4) == 0 {
		goto aR
	}
	c4 = n
	bM = o
aS:
	if bM == 0 {
		goto B
	}
	C = c4
	D = bM
j:
	aH = C
	c5 = D
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if l4&255 == eP {
		goto aU
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aH = aH + c6
		c5 = c7
		goto aT
	}
B:
	c8 = 0
aV:
	if c8 != 0 {
		goto b
	}
	goto aj
aQ:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eJ == l4&255 {
		goto aW
	}
	aA = c - 1
	bH = 0
	aB = e + 17
	if base.B2i32(aB&3 == bH)|base.B2i32(aA == bH) != 0 {
		n = aB
		o = aA
		R = base.B2i32(aA != bH)
		goto q
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eK == l4&255 {
		C = aB
		D = aA
		goto j
	}
	aC = c - 2
	bI = 0
	aD = e + 18
	if base.B2i32(aD&3 == bI)|base.B2i32(aC == bI) != 0 {
		n = aD
		o = aC
		R = base.B2i32(aC != bI)
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eL == l4&255 {
		C = aD
		D = aC
		goto j
	}
	cX = 3
	aE = c - cX
	bJ = 0
	aF = e + 19
	if base.B2i32(aF&cX == bJ)|base.B2i32(aE == bJ) != 0 {
		n = aF
		o = aE
		R = base.B2i32(aE != bJ)
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eM == l4&255 {
		C = aF
		D = aE
		goto j
	}
	cY = c - 4
	n = e + 20
	o = cY
	R = base.B2i32(cY != 0)
	goto q
aW:
	C = f
	D = c
	goto j
aR:
	aG = n
	bK = o
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = eO ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		C = aG
		D = bK
		goto j
	}
	c2 = 4
	c3 = aG + c2
	bL = bK - c2
	if 3 < uint32(bL) {
		aG = c3
		bK = bL
		goto aX
	}
	c4 = c3
	bM = bL
	goto aS
aU:
	c8 = aH
	goto aV
ak:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eQ == 10 {
		goto aY
	}
	aJ = c - 1
	bN = 0
	aK = e + 17
	if base.B2i32(aK&3 == bN)|base.B2i32(aJ == bN) != 0 {
		p = aK
		q = aJ
		S = base.B2i32(aJ != bN)
		goto m
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eR == 10 {
		E = aK
		F = aJ
		goto f
	}
	aL = c - 2
	bO = 0
	aM = e + 18
	if base.B2i32(aM&3 == bO)|base.B2i32(aL == bO) != 0 {
		p = aM
		q = aL
		S = base.B2i32(aL != bO)
		goto m
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eS == 10 {
		E = aM
		F = aL
		goto f
	}
	c9 = 3
	aN = c - c9
	bP = 0
	aO = e + 19
	if base.B2i32(aO&c9 == bP)|base.B2i32(aN == bP) != 0 {
		p = aO
		q = aN
		S = base.B2i32(aN != bP)
		goto m
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eT == 10 {
		E = aO
		F = aN
		goto f
	}
	da = c - 4
	p = e + 20
	q = da
	S = base.B2i32(da != 0)
	goto m
aY:
	E = f
	F = c
	goto f
al:
	aP = p
	bQ = q
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aP)))
	db = eV ^ 168430090
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		E = aP
		F = bQ
		goto f
	}
	dd = 4
	de = aP + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aP = de
		bQ = bR
		goto aZ
	}
	df = de
	bS = bR
	goto am
ao:
	dj = aQ
	goto ap
aq:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eX == 13 {
		goto a0
	}
	aS = c - 1
	bT = 0
	aT = e + 17
	if base.B2i32(aT&3 == bT)|base.B2i32(aS == bT) != 0 {
		r = aT
		s = aS
		T = base.B2i32(aS != bT)
		goto n
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eY == 13 {
		G = aT
		H = aS
		goto g
	}
	aU = c - 2
	bU = 0
	aV = e + 18
	if base.B2i32(aV&3 == bU)|base.B2i32(aU == bU) != 0 {
		r = aV
		s = aU
		T = base.B2i32(aU != bU)
		goto n
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eZ == 13 {
		G = aV
		H = aU
		goto g
	}
	dk = 3
	aW = c - dk
	bV = 0
	aX = e + 19
	if base.B2i32(aX&dk == bV)|base.B2i32(aW == bV) != 0 {
		r = aX
		s = aW
		T = base.B2i32(aW != bV)
		goto n
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if e0 == 13 {
		G = aX
		H = aW
		goto g
	}
	dl = c - 4
	r = e + 20
	s = dl
	T = base.B2i32(dl != 0)
	goto n
a0:
	G = f
	H = c
	goto g
ar:
	aY = r
	bW = s
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	dm = e2 ^ 218959117
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		G = aY
		H = bW
		goto g
	}
	do = 4
	dp = aY + do
	bX = bW - do
	if 3 < uint32(bX) {
		aY = dp
		bW = bX
		goto a1
	}
	dq = dp
	bY = bX
	goto as
au:
	du = aZ
	goto av
aw:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e4 == 9 {
		goto a2
	}
	a1 = c - 1
	bZ = 0
	a2 = e + 17
	if base.B2i32(a2&3 == bZ)|base.B2i32(a1 == bZ) != 0 {
		t = a2
		u = a1
		U = base.B2i32(a1 != bZ)
		goto o
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e5 == 9 {
		I = a2
		J = a1
		goto h
	}
	a3 = c - 2
	b0 = 0
	a4 = e + 18
	if base.B2i32(a4&3 == b0)|base.B2i32(a3 == b0) != 0 {
		t = a4
		u = a3
		U = base.B2i32(a3 != b0)
		goto o
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if e6 == 9 {
		I = a4
		J = a3
		goto h
	}
	dv = 3
	a5 = c - dv
	b1 = 0
	a6 = e + 19
	if base.B2i32(a6&dv == b1)|base.B2i32(a5 == b1) != 0 {
		t = a6
		u = a5
		U = base.B2i32(a5 != b1)
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if e7 == 9 {
		I = a6
		J = a5
		goto h
	}
	dw = c - 4
	t = e + 20
	u = dw
	U = base.B2i32(dw != 0)
	goto o
a2:
	I = f
	J = c
	goto h
ax:
	a7 = t
	b2 = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	dx = e9 ^ 151587081
	dy = -2139062144
	if (16843008-dx|dx)&dy != dy {
		I = a7
		J = b2
		goto h
	}
	dz = 4
	dA = a7 + dz
	b3 = b2 - dz
	if 3 < uint32(b3) {
		a7 = dA
		b2 = b3
		goto a3
	}
	dB = dA
	b4 = b3
	goto ay
aA:
	dF = a8
	goto aB
aC:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fb == 32 {
		goto a4
	}
	ba = c - 1
	b5 = 0
	bb = e + 17
	if base.B2i32(bb&3 == b5)|base.B2i32(ba == b5) != 0 {
		v = bb
		w = ba
		V = base.B2i32(ba != b5)
		goto p
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fc == 32 {
		K = bb
		L = ba
		goto i
	}
	bc = c - 2
	b6 = 0
	bd = e + 18
	if base.B2i32(bd&3 == b6)|base.B2i32(bc == b6) != 0 {
		v = bd
		w = bc
		V = base.B2i32(bc != b6)
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if fd == 32 {
		K = bd
		L = bc
		goto i
	}
	dG = 3
	be = c - dG
	b7 = 0
	bf = e + 19
	if base.B2i32(bf&dG == b7)|base.B2i32(be == b7) != 0 {
		v = bf
		w = be
		V = base.B2i32(be != b7)
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if fe == 32 {
		K = bf
		L = be
		goto i
	}
	dH = c - 4
	v = e + 20
	w = dH
	V = base.B2i32(dH != 0)
	goto p
a4:
	K = f
	L = c
	goto i
aD:
	bg = v
	b8 = w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = fg ^ 538976288
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		K = bg
		L = b8
		goto i
	}
	dK = 4
	dL = bg + dK
	b9 = b8 - dK
	if 3 < uint32(b9) {
		bg = dL
		b8 = b9
		goto a5
	}
	dM = dL
	ca = b9
	goto aE
aG:
	dQ = bh
	goto aH
P:
	cd = 1
	goto R
T:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cn == 0 {
		goto a6
	}
a7:
	dU = 0
	if dT|base.B2i32(g != bj) != 0 {
		ce = W
		cf = bj
		cg = Y
		ch = dU
		goto C
	}
	Z = W + 1
	fm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fm) <= uint32(Z) {
		goto a8
	}
	dV = Y
a9:
	*(*uint8)(unsafe.Add(a, uint32(Z+dV+15))) = uint8(g)
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = Z
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ce = Z
	cf = fp
	cg = dW
	ch = dU
C:
	aa = ce + 1
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fq) <= uint32(aa) {
		goto ba
	}
	dX = cg
bb:
	*(*uint8)(unsafe.Add(a, uint32(aa+dX+15))) = uint8(cf)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = aa
	W = aa
	X = X + 1
	Y = dY
	dT = ch
	goto S
a6:
	if l4 == bj {
		ce = W
		cf = bj
		cg = Y
		ch = 1
		goto C
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, Z)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = fo
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, aa)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = fs
	goto bb
U:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, bk)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = fv
	goto V
M:
	d0 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = d0 + c
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cj) < uint32(fw) {
		cl = cj
		d2 = ci
		d3 = d0
		goto O
	}
	ck = cj
	goto N
J:
	cm = ab + 1
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fz) <= uint32(cm) {
		goto bc
	}
	d6 = d4
	d7 = ab
bd:
	*(*uint8)(unsafe.Add(a, uint32(d7+d6)+16)) = uint8(h)
	fC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = cm
	goto K
bc:
	m.StepsLeft = b - 1
	Fn4634(m, d+8, cm)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = fB
	goto bd
}
func Fn2383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, a3, j, a4, a5, F, ac, o, a6, g, ad, a7, a8, a9, ba, bb int32
	var bc, q, bd, be, bf, bg, ae, k, bh, af, ag, ah, bi, ai, bj, aj int32
	var ak, h, G, al, H, am, I, l, J, r, bk, bl, an, bm, ao, c int32
	var n, s, K, bn, t, ap, bo, bp, bq, aq, ar, as, at, u, v, L int32
	var N, au, br, bs, bt, bu, bv, av, bw, bx, O, w, by, bz, bA, bB int32
	var aw, ax, ay, az, P, aA, x, aB, aC, bC, bD, d, aD, aE, Q, aF int32
	var y, aG, aH, bE, bF, bG, bH, e, aI, aJ, R, aK, z, aL, aM, bI int32
	var bJ, f, aN, aO, S, aP, A, aQ, aR, bK, bL, bM, bN, B, T, C int32
	var U, bO, bP, bQ, bR, V, W, aS, aT, aU, bS, X, aV, bT, bU, bV int32
	var bW, bX, Y, bY, aW, aX, aY, aZ, bZ, b0, a0, b1, b2, Z, b3, p int32
	var a1, aa, D, E, b4, b5, b6, b7, i int32
	var a2 int64
	ab = 0
	a3 = m.G0
	j = a3 - 16
	m.G0 = j
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = B - T
	if l1 <= C {
		i = ab
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if U == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(bO) <= uint32(bP-B) {
		goto d
	}
	if T < B {
		goto p
	}
	V = C
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = V
	W = V
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aT = aS - W
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aU) <= uint32(aT) {
		goto s
	}
	X = aS + aU
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = X
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bT&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bW = Fn4611(m, aV, X)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Y = bW
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = bY - aW
	aY = aW
	aZ = Y
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.StepsLeft = b - 1
	a0 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY+aZ, aX)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto w
	}
x:
	Z = -1
y:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if (b3^a4)&8 == 0 {
		i = Z
		goto b
	}
	p = Z
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a1 == 0 {
		i = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if aa == 0 {
		i = p
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	if D == 0 {
		i = p
		goto b
	}
	E = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, aa, 8, E, E, E, b4, b5, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	i = p
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b2 + a0
	Z = ab
	goto y
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(j))) = a2
	if uint32(l1) < uint32(F) {
		goto A
	}
	ac = F
B:
	m.StepsLeft = b - 1
	o = Fn4609(m, F)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = j + 8
	ad = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a7&8 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac <= a8-a9 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	q = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, ba)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if q < 0 {
		goto D
	}
	if q == 0 {
		goto e
	}
	ae = 0
	m.StepsLeft = b - 1
	k = Fn532(m, l0, o, q, ae, ae)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k != af {
		goto E
	}
F:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ai = 2
	ak = int32(uint32(bi)>>(uint(ai)%32)) & ai
G:
	G = g
	H = 0
	I = l0 + 8
	J = ad
	h = G
	al = H
	am = I
	l = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	if r == 0 {
		ao = al
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.StepsLeft = b - 1
	an = m.T0[bl].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, r, h, l, 0, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if an != 2 {
		ao = an
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	G = l
	H = 2
	I = r + 24
	J = h
	h = G
	al = H
	am = I
	l = J
	goto H
A:
	ac = l1
	goto B
a:
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	p = -1
	goto z
J:
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	i = 0
	goto b
c:
	goto J
e:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bj&8 != 0 {
		goto K
	}
	aj = 1
L:
	ak = aj
	goto G
D:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if be != bf {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto x
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag != 0 {
		goto M
	}
	ah = g
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	goto F
M:
	ah = ag
	goto N
K:
	aj = 2
	goto L
O:
	switch ao {
	case 0:
		goto P
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
i:
	if 0 < q {
		g = h
		ad = l
		goto C
	}
	goto c
f:
	goto O
P:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	bH = bG | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(bH)
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e != 0 {
		goto R
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aN != 0 {
		goto T
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP == 0 {
		A = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = S
	A = S
j:
	if A == 0 {
		goto U
	}
	aR = A
V:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bK
W:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn535(m, f)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD != 0 {
		goto X
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF == 0 {
		y = Q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	y = Q
k:
	if y == 0 {
		goto Y
	}
	aH = y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bE
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn535(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if K == 0 {
		u = s
		v = n
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bn) <= uint32(s-n) {
		u = s
		v = n
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if t < n {
		goto ab
	}
	aq = s
	ar = n
	as = t
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	at = ar - as
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = at
	u = aq
	v = at
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(u-v) < uint32(L) {
		goto ad
	}
	O = v
	w = L
ae:
	if w != 0 {
		goto af
	}
	aw = O
	ax = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ax + aw
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay != 0 {
		goto ah
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == 0 {
		x = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	x = P
m:
	if x == 0 {
		goto ai
	}
	aC = x
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bC
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn535(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto h
ab:
	ap = n - t
	if ap != 0 {
		goto al
	}
am:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aq = bq
	ar = bo
	as = bp
	goto ac
al:
	base.MemoryCopy(m, K, K+t, ap)
	goto am
ad:
	N = u + L
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if br&1 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bu = Fn4611(m, au, N)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	av = bu
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = bx
	w = bw
	goto ae
an:
	m.StepsLeft = b - 1
	bs = Fn4617(m, au, N)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = bs
	goto ao
af:
	if w != 0 {
		goto ap
	}
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bA
	ax = bB
	goto ag
ap:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, by+O, bz, w)
	goto aq
ah:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	x = az
	goto m
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB == 0 {
		goto ak
	}
	aC = aB
	goto aj
X:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	y = aE
	goto k
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 0 {
		goto aa
	}
	aH = aG
	goto Z
R:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aI != 0 {
		goto ar
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK == 0 {
		z = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	z = R
n:
	if z == 0 {
		goto as
	}
	aM = z
at:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bI
au:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn535(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Q
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	z = aJ
	goto n
as:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		goto au
	}
	aM = aL
	goto at
T:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	A = aO
	goto j
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ == 0 {
		goto W
	}
	aR = aQ
	goto V
d:
	W = B
	goto r
p:
	if C != 0 {
		goto av
	}
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = bQ - bR
	goto q
av:
	base.MemoryCopy(m, U, U+T, C)
	goto aw
s:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aX = aT
	aY = W
	aZ = bS
	goto v
t:
	m.StepsLeft = b - 1
	bU = Fn4617(m, aV, X)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Y = bU
	goto u
}
func Fn2400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, Z, u, aa, g, d, ab, A, B, e, ac, ad, C, ae, af, ag int32
	var ah, o, ai, aj, i, ak, I, J, al, am, D, K, an, L, ao, ap int32
	var v, N, O, p, k, aq, w, c, q, x, E, ar, r, h, as, at int32
	var F, P, l, au, av, s, aw, ax, n, ay, Q, az, R, S, aA, aB int32
	var G, t, aC, aD, j, aE, T, U, V, aF, aG, y, aH, H, W, aI int32
	var f int32
	var X, aJ, Y int64
	z = 0
	Z = m.G0
	u = Z - 144
	m.G0 = u
	if l1 == z {
		goto k
	}
	if l1 != -1 {
		goto l
	}
	g = 0
m:
	if uint32(g-1) <= 32766 {
		goto n
	}
	L = 8192
	m.StepsLeft = b - 1
	ao = Fn2392(m, l0, u)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		p = L
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if X <= 0 {
		p = L
		goto c
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+96)))
	Y = X - aJ
	if Y <= 0 {
		goto o
	}
	v = base.I32_wrap_i64(Y) - -8192
p:
	if uint32(g) < uint32(v) {
		goto q
	}
	N = v
r:
	if l1 != -1 {
		goto s
	}
	O = v
t:
	p = O
c:
	m.StepsLeft = b - 1
	k = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	w = k + 16
	c = k
	q = z
	x = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn2385(m, l0, w, x-q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < E {
		goto u
	}
	h = q
v:
	if h == 0 {
		goto w
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4611(m, c, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aD & -513
	y = t
f:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h)+16)) = uint8(aH)
	f = y
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return f
k:
	aa = *(*int32)(unsafe.Add(a, _consts[19]))
	f = aa
	goto b
l:
	g = l1
	goto m
n:
	m.StepsLeft = b - 1
	d = Fn4609(m, g&32760+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	A = d + 16
	B = A
	e = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(e) {
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn2387(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn2385(m, l0, B, g-e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if C <= 0 {
		goto h
	}
	B = B + C
	e = e + C
	goto x
a:
	m.StepsLeft = b
	return 0
y:
	D = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		f = D
		goto b
	}
	if K&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = D
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(A+e))) = uint8(af)
	if uint32(int32(uint32(g)>>1)) <= uint32(e) {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn4611(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aj & -513
	f = o
	goto b
B:
	if e == 0 {
		goto y
	}
	goto g
h:
	goto B
A:
	f = d
	goto b
i:
	m.StepsLeft = b - 1
	i = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	I = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	J = e + I
	if J != 0 {
		goto C
	}
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		f = i
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am - 1
	f = i
	goto b
C:
	base.MemoryCopy(m, i+16, A, J)
	goto D
z:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	f = D
	goto b
o:
	v = 8192
	goto p
q:
	N = l1
	goto r
s:
	O = N
	goto t
w:
	H = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		f = H
		goto b
	}
	if W&128 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = H
	goto b
e:
	m.StepsLeft = b - 1
	j = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 22
	T = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = h + T
	if U != 0 {
		goto F
	}
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		y = j
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG - 1
	y = j
	goto f
H:
	w = w + E
	q = r
	goto d
I:
	F = x - -8192
	if uint32(g) < uint32(F) {
		goto J
	}
	P = F
K:
	if l1 != -1 {
		goto L
	}
	l = F
M:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn4611(m, c, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ax & -513
	G = s
N:
	w = G + r + 16
	c = G
	q = r
	x = l
	goto d
u:
	r = q + E
	if uint32(r+2048) < uint32(x) {
		goto H
	}
	if r != g {
		goto I
	}
	h = g
	goto v
J:
	P = l1
	goto K
L:
	l = P
	goto M
j:
	m.StepsLeft = b - 1
	n = Fn4609(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 22
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = az + Q
	if R != 0 {
		goto O
	}
P:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 == 0 {
		goto Q
	}
R:
	G = n
	goto N
O:
	S = 16
	base.MemoryCopy(m, n+S, c+S, R)
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB - 1
	goto R
F:
	V = 16
	base.MemoryCopy(m, j+V, c+V, U)
	goto G
E:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	f = H
	goto b
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, g, p, c, f, z, aR, aS, aT, aU, ab, ac, aV, aW, A, B int32
	var aX, ad, C, ae, q, r, aY, af, aZ, a0, ag, D, ah, E, F, a1 int32
	var a2, a3, j, k, ai, aj, G, H, ak, a4, al, h, a5, am, s, an int32
	var ao, I, a6, a7, t, ap, aq, a8, a9, J, ar, as, u, at, au, v int32
	var av, K, aw, ax, l, ba, bb, bc, L, bd, w, N, n, d, i, be int32
	var bf, bg, bh, bi, bj, O, bk, bl, bm, bn, bo, bp, ay, bq, br, az int32
	var aA, bs, P, bt, bu, bv, bw, bx, Q, by, aB, aC, bz, R, bA, bB int32
	var bC, bD, bE, S, bF, bG, bH, aD, o, aE, bI, bJ, aF, aG, bK, T int32
	var aH, bL, bM, U, V, bN, aI, W, aJ, x, y, bO, aK, bP, bQ, aL int32
	var X, aM, Y, Z, aN, bR, bS, bT, bU, bV, aa, aO, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, aP, b9, e int32
	_, _, _ = aV, bL, b1
	aQ = m.G0
	g = aQ - 48
	m.G0 = g
	p = l1 + 16
	c = l0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+196))
	if l3 == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != aR {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = aS
	d = aT
k:
	if 16 <= n {
		goto B
	}
	if n < 0 {
		goto e
	}
	if n != 0 {
		goto c
	}
f:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+196))
	if bH != 0 {
		goto C
	}
	aD = 11252456
D:
	e = aD
b:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
E:
	e = 11252456
	goto b
l:
	goto E
m:
	m.StepsLeft = b - 1
	aP = Fn75(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aP != 0 {
		c = aP
		goto A
	}
	goto l
c:
	e = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		goto F
	}
G:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+196))
	if bR != 0 {
		goto H
	}
	aa = aN
I:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if aO&8192 != 0 {
		goto J
	}
	if aO&32768 == 0 {
		goto K
	}
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(bZ) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b0 == 0 {
		goto M
	}
N:
	if l2&-3 == 0 {
		goto O
	}
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	b7 = Fn4452(m, b6, l1, 11252440)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	e = b7
	goto b
h:
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto e
o:
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2543(m, j, f, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto f
j:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if aU != 0 {
		goto P
	}
Q:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a1 != 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a2 == 0 {
		goto h
	}
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2540(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
R:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&14 == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	if ai == 0 {
		goto S
	}
	h = ai
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a5 == h {
		goto i
	}
	if k&8 != 0 {
		goto U
	}
V:
	if k&4 != 0 {
		goto W
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	J = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if h == 0 {
		goto X
	}
	ar = 1
	if J == h {
		K = ar
		goto p
	}
	as = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if h != u {
		goto Z
	}
	at = 0
aa:
	if at != 0 {
		as = u
		goto Y
	}
	if u != 0 {
		K = ar
		goto p
	}
	au = h
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if v != 0 {
		goto ac
	}
	av = 0
ad:
	if av != 0 {
		au = v
		goto ab
	}
	K = base.B2i32(v != 0)
p:
	aw = K
ae:
	if aw == 0 {
		goto o
	}
i:
	ax = k
	l = j
af:
	if ax&16 != 0 {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bc != 0 {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bd&33554431 != 0 {
		goto ai
	}
	w = 0
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 == 0 {
		n = N
		d = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	n = N
	d = w
	goto k
P:
	ab = f + 84
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto ak
	}
	A = ac
al:
	B = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(aX|A)<<2)))
	if ad == -1 {
		goto q
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == l1 {
		E = C
		goto r
	}
	q = C
	r = ae
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aY != A) != 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af != aZ {
		goto s
	}
	m.StepsLeft = b - 1
	a0 = Fn6131(m, r+16, l1+16, af)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		E = q
		goto r
	}
s:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag == -1 {
		goto q
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != l1 {
		q = D
		r = ah
		goto am
	}
	E = D
r:
	F = E
an:
	if F != 0 {
		goto R
	}
	goto Q
ak:
	m.StepsLeft = b - 1
	aV = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aW
	goto al
q:
	F = 0
	goto an
a:
	m.StepsLeft = b
	return 0
S:
	aj = 11252760
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(aj)))
	if G == 0 {
		goto ap
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H != 0 {
		goto aq
	}
ar:
	aj = G + 32
	goto ao
as:
	h = al
	goto T
t:
	goto as
ap:
	al = 0
	goto t
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ak|base.B2i32(a4 != 1) != 0 {
		al = ak
		goto t
	}
	goto ar
U:
	if base.B2i32(h == 0)|base.B2i32(h == f) != 0 {
		goto g
	}
	am = f
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if h != s {
		goto au
	}
	an = 0
av:
	if an != 0 {
		am = s
		goto at
	}
	if s == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn4428(m, h+84, l1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if a6&4 == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if a7 == h {
		t = I
		goto aw
	}
g:
	t = 0
aw:
	if t != 0 {
		goto ax
	}
ay:
	if k&1 != 0 {
		goto i
	}
	goto V
au:
	an = s
	goto av
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq = 16
	if base.B2i32(ap&aq == 0)|k&aq != 0 {
		ax = ap
		l = t
		goto af
	}
	goto ay
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a8 != f {
		goto h
	}
	goto o
X:
	aw = 0
	goto ae
Z:
	at = u
	goto aa
ac:
	av = base.B2i32(J != v)
	goto ad
ag:
	if z != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ba + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8514452, g+32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
ah:
	L = 0
	if l3 == L {
		e = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	e = L
	goto b
ai:
	w = l
	goto aj
d:
	e = i
	goto b
B:
	i = c + n
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if be == 0 {
		goto az
	}
	if d == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB&7296 == 0 {
		goto d
	}
	if aB&128 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	if aC == 0 {
		goto aA
	}
	R = aC
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if R == bA {
		goto aC
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bB&8 == 0 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	m.StepsLeft = b - 1
	bE = Fn2542(m, bD, R)
	a = m.M
	b = m.StepsLeft
	S = bE
u:
	if S == 0 {
		goto c
	}
	e = i
	goto b
az:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+196))
	if bg == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bh = Fn2546(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bj&1 != 0 {
		goto v
	}
	O = 0
	if d == O {
		e = O
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bk&1 == 0 {
		e = O
		goto b
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(bl) {
		goto aE
	}
aF:
	if l2&-3 == 0 {
		goto aG
	}
	if d != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aE:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bm&4 != 0 {
		goto m
	}
	goto aF
aG:
	if d != 0 {
		goto aJ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bp + ay
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8428791, g+ay)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if br != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aJ:
	m.StepsLeft = b - 1
	Fn2553(m, d, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = 11252456
	goto b
aH:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az&7296 != 0 {
		goto aK
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if by&33554431 != 0 {
		goto d
	}
	goto aI
aK:
	if az&128 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
	if aA == 0 {
		goto aL
	}
	P = aA
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P == bt {
		goto aN
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bu&8 == 0 {
		goto aO
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	m.StepsLeft = b - 1
	bx = Fn2542(m, bw, P)
	a = m.M
	b = m.StepsLeft
	Q = bx
w:
	if Q != 0 {
		e = i
		goto b
	}
	goto c
aL:
	m.StepsLeft = b - 1
	bs = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	P = bs
	goto aM
aN:
	Q = 1
	goto w
aO:
	Q = 0
	goto w
aA:
	m.StepsLeft = b - 1
	bz = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	R = bz
	goto aB
aC:
	S = 1
	goto u
aD:
	S = 0
	goto u
C:
	aD = 0
	goto D
F:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 <= uint32(aE) {
		goto aP
	}
	T = o
aQ:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto aR
	}
	U = aH
aS:
	V = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(V+(bN|U)<<2)))
	if aI == -1 {
		goto x
	}
	W = aI + V
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aJ == l1 {
		Y = W
		goto y
	}
	x = W
	y = aJ
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bO != U) != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aK != bP {
		goto z
	}
	m.StepsLeft = b - 1
	bQ = Fn6131(m, y+16, l1+16, aK)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		Y = x
		goto y
	}
z:
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aL == -1 {
		goto x
	}
	X = aL + V
	aM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aM != l1 {
		x = X
		y = aM
		goto aT
	}
	Y = X
y:
	Z = Y
aU:
	if Z != 0 {
		e = Z
		goto b
	}
	goto G
aP:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bI&64 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE - 1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = bJ
aW:
	m.StepsLeft = b - 1
	aG = Fn4449(m, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	T = aG
	goto aQ
aV:
	aF = o
	goto aW
aR:
	m.StepsLeft = b - 1
	bL = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = bM
	goto aS
x:
	Z = 0
	goto aU
H:
	m.StepsLeft = b - 1
	bS = Fn2546(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bU&1 == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = bV
	goto I
J:
	m.StepsLeft = b - 1
	Fn2560(m, aa, l1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = 11252456
	goto b
K:
	m.StepsLeft = b - 1
	bX = Fn2561(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto l
	}
	goto L
M:
	m.StepsLeft = b - 1
	b1 = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto N
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8428791, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2845(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aU, c, aV, aW, W, J, h, y, aX, aY, aZ, z, d, X, Y int32
	var a0, a1, a2, a3, a4, r, f, a5, Z, aa, a6, g, a7, a8, A, a9 int32
	var B, ba, ab, C, bb, K, n, ac, ad, ae, af, L, ag, ah, ai, N int32
	var aj, ak, bc, s, o, i, bd, al, be, bf, bg, bh, bi, am, bj, D int32
	var an, bk, ao, bl, ap, bm, bn, t, E, aq, bo, F, bp, ar, bq, br int32
	var bs, bt, k, bu, bv, as, bw, G, at, bx, au, by, av, bz, bA, u int32
	var H, aw, bB, I, bC, ax, bD, bE, bF, bG, l, j, ay, bH, e, bI int32
	var az, bJ, bK, bL, bM, v, aA, O, bN, aB, bO, aC, aD, aE, bP, bQ int32
	var P, aF, bR, bS, bT, bU, aG, bV, bW, bX, bY, bZ, aH, b0, b1, b2 int32
	var b3, aI, b4, b5, Q, p, b6, b7, b8, w, aJ, R, b9, aK, ca, aL int32
	var aM, S, aN, cb, aO, cc, cd, ce, cf, cg, ch, aP, ci, cj, T, q int32
	var ck, cl, cm, x, aQ, U, cn, aR, co, aS, aT, cp int32
	var cq int64
	_, _, _ = bP, bS, bX
	V = 0
	aU = m.G0
	c = aU - 96
	m.G0 = c
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = V
	J = aV
	h = aW
	y = V
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aX&4 != 0 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	z = aZ
	d = aY
	X = y
	Y = h + 24
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if a0 == 0 {
		goto b
	}
	if d != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if aN&8192 != 0 {
		goto y
	}
	if aN&32768 == 0 {
		goto z
	}
A:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(cf) {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP != 0 {
		T = aP
		goto k
	}
	m.StepsLeft = b - 1
	ci = Fn2533(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	T = ci
k:
	m.StepsLeft = b - 1
	q = Fn4467(m, T, z, h)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if cl == 0 {
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(cm != 10)|base.B2i32(aQ != 1) == 0 {
		goto C
	}
	aS = aQ
	aT = x
D:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
b:
	W = d
	J = J - 1
	h = Y
	y = X
	goto u
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn2927(m, j)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto e
v:
	z = y
	d = W
	X = y + 1
	Y = h + 16
	goto w
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a1 == 0 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = 0
	bx = m.G0
	au = bx - 16
	m.G0 = au
	by = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if by != 0 {
		goto G
	}
H:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bz != 0 {
		l = at
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bA == 0 {
		l = at
		goto c
	}
	l = -1
c:
	m.G0 = au + 16
	j = l
l:
	if 4294967293 < uint32(j-1) {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ay&16 != 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	e = l0 + bH
	if ay&128 == 0 {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bI == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az & -3
n:
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = cq
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bL == 0 {
		goto o
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bM != 10)|base.B2i32(aA != 1) == 0 {
		goto I
	}
	aC = aA
	aD = v
J:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	m.StepsLeft = b - 1
	bP = Fn4453(m, aE, d, c+72)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
F:
	m.StepsLeft = b - 1
	a2 = Fn4173(m, d, c+92, c+88, c+68)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		j = -1
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	r = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	f = Fn4609(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Z = f + 16
	if r != 0 {
		goto K
	}
L:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(r+Z))) = uint8(aa)
	a6 = *(*int32)(unsafe.Add(a, _consts[45]))
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g == aa {
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7 == 42 {
		goto f
	}
	if g&3 == 0 {
		n = g
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a8 == 0 {
		goto M
	}
	A = g + 1
	if A&3 == 0 {
		n = A
		goto g
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a9 == 0 {
		s = A
		goto h
	}
	B = g + 2
	if B&3 == 0 {
		n = B
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ba == 0 {
		s = B
		goto h
	}
	ab = 3
	C = g + ab
	if C&ab == 0 {
		n = C
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bb == 0 {
		s = C
		goto h
	}
	K = g + 4
	if K&3 != 0 {
		s = K
		goto h
	}
	n = K
g:
	ac = n - 5
	ad = n - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	L = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = L
		goto N
	}
	ai = af
	N = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc != 0 {
		ai = ak
		N = N + aj
		goto O
	}
	s = ak
h:
	o = s - g
P:
	m.StepsLeft = b - 1
	i = Fn4609(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	al = i + 16
	if o != 0 {
		goto Q
	}
R:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(o+al))) = uint8(be)
	m.StepsLeft = b - 1
	bf = Fn4116(m, i)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = bf
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bh&64 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	am = bi - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = 0
	bk = m.G0
	ao = bk - 16
	m.G0 = ao
	bl = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if bl != 0 {
		goto S
	}
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bm != 0 {
		k = an
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bn == 0 {
		k = an
		goto d
	}
	k = -1
d:
	m.G0 = ao + 16
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bv - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[45])) = a6
	j = k
	goto l
a:
	m.StepsLeft = b
	return
K:
	base.MemoryCopy(m, Z, a4, r)
	goto L
M:
	o = 0
	goto P
Q:
	base.MemoryCopy(m, al, g, o)
	goto R
U:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if E&14 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[45]))
	if aq == 0 {
		goto V
	}
	F = aq
W:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bp == F {
		goto i
	}
	if E&8 != 0 {
		goto X
	}
Y:
	if E&4 != 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	m.StepsLeft = b - 1
	bt = Fn2542(m, bs, F)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto q
	}
i:
	k = t
	goto d
S:
	m.StepsLeft = b - 1
	ap = Fn4428(m, D+84, f)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto U
	}
	goto T
q:
	k = -1
	goto d
V:
	m.StepsLeft = b - 1
	bo = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	F = bo
	goto W
X:
	m.StepsLeft = b - 1
	ar = Fn2541(m, F, D, f)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto aa
	}
	if E&1 != 0 {
		goto i
	}
	goto Y
aa:
	k = ar
	goto d
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bq != D {
		k = 0
		goto d
	}
	goto q
ab:
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H&14 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	if aw == 0 {
		goto ac
	}
	I = aw
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bC == I {
		goto j
	}
	if H&8 != 0 {
		goto ae
	}
af:
	if H&4 != 0 {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	m.StepsLeft = b - 1
	bG = Fn2542(m, bF, I)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto r
	}
j:
	l = u
	goto c
G:
	m.StepsLeft = b - 1
	av = Fn4428(m, G+84, d)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto ab
	}
	goto H
r:
	l = -1
	goto c
ac:
	m.StepsLeft = b - 1
	bB = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	I = bB
	goto ad
ae:
	m.StepsLeft = b - 1
	ax = Fn2541(m, I, G, d)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto ah
	}
	if H&1 != 0 {
		goto j
	}
	goto af
ah:
	l = ax
	goto c
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bD != G {
		l = 0
		goto c
	}
	goto r
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if aF&8192 != 0 {
		goto ai
	}
	if aF&32768 == 0 {
		goto aj
	}
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(b1) {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI != 0 {
		Q = aI
		goto s
	}
	m.StepsLeft = b - 1
	b4 = Fn2533(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = b4
s:
	m.StepsLeft = b - 1
	p = Fn4453(m, Q, d, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if b7 == 0 {
		goto t
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(b8 != 10)|base.B2i32(aJ != 1) == 0 {
		goto am
	}
	aL = aJ
	aM = w
an:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
t:
	goto b
I:
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if aB&65280 == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	aC = bO
	aD = O
	goto J
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j == -1 {
		goto ao
	}
	m.StepsLeft = b - 1
	bS = Fn4173(m, d, c+92, c+88, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aG = bU
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bR + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8428655, c+48)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto e
ao:
	aG = 8581403
	goto ap
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j == -1 {
		goto aq
	}
	m.StepsLeft = b - 1
	bX = Fn4173(m, d, c+92, c+88, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = bZ
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bW + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503482, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ak
aq:
	aH = 8581403
	goto ar
al:
	m.StepsLeft = b - 1
	b2 = Fn78(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Q = b2
	goto s
am:
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if aK&65280 == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = ca
	aM = R
	goto an
y:
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb + aO
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8512766, c+aO)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto e
z:
	cd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8504226, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	cg = Fn78(m, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	T = cg
	goto k
C:
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if aR&65280 == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = co
	aT = U
	goto D
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bN, bO, c, d, f, g, ar, as, at, h, au, av, i, j, aw, ax int32
	var ay, k, az, aA, bP, l, n, aB, aC, aD, o, aE, aF, bQ, bR, p int32
	var q, aG, aH, aI, r, aJ, aK, bS, bT, bU, bV, s, t, aL, aM, aN int32
	var u, aO, aP, bW, v, w, aQ, aR, aS, x, aT, aU, bX, y, z, aV int32
	var aW, aX, A, aY, aZ, bY, bZ, b0, b1, b2, B, C, a0, a1, a2, D int32
	var a3, a4, b3, b4, E, F, a5, a6, a7, G, a8, a9, b5, b6, H, I int32
	var ba, bb, bc, J, bd, be, b7, b8, b9, ca, K, L, bf, bg, bh, N int32
	var bi, bj, cb, cc, cd, ce, O, P, bk, bl, bm, Q, bn, bo, R, S int32
	var bp, bq, br, T, bs, bt, cf, cg, ch, ci, U, V, bu, bv, bw, W int32
	var bx, by, cj, ck, cl, cm, cn, X, Y, co, Z, aa, ab, bz, bA, bB int32
	var ac, bC, ad, cp, cq, ae, cr, af, ag, ah, bD, bE, bF, ai, bG, aj int32
	var ak, cs, al, am, an, bH, bI, bJ, ao, bK, ap, ct, cu, cv, cw, cx int32
	var cy, e, bL, cz, cA, aq, cB, cC, cD, bM, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP int32
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if bN != 95 {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if bO != 95 {
		goto c
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d - 5 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	}
b:
	X = *(*int32)(unsafe.Add(b, _consts[46]))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+96))
	if Y != l2 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = m.G0
	e = cy - 32
	m.G0 = e
	bL = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if bL&8192 == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cA = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aq = 16
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = cA + aq
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = cz + aq
	m.StepsLeft = a - 1
	Fn4547(m, l3, 8483719, e+aq)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return
x:
	U = c
	V = 8480979
	bu = 11
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bv == bw {
		goto z
	}
	by = bv - bw
A:
	if by != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2880(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 256)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a
	return
t:
	R = c
	S = 8476573
	bp = 13
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bq == br {
		goto C
	}
	bt = bq - br
D:
	if bt != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
E:
	K = c
	L = 8449049
	bf = 11
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bg == bh {
		goto G
	}
	bj = bg - bh
H:
	if bj == 0 {
		goto I
	}
	O = c
	P = 8476601
	bk = 11
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bl == bm {
		goto K
	}
	bo = bl - bm
L:
	if bo != 0 {
		goto x
	}
	goto e
M:
	H = c
	I = 8471418
	ba = 10
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bb == bc {
		goto O
	}
	be = bb - bc
P:
	if be != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a
	return
s:
	E = c
	F = 8514326
	a5 = 12
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if a6 == a7 {
		goto R
	}
	a9 = a6 - a7
S:
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2880(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
o:
	B = c
	C = 8464400
	a0 = 6
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a1 == a2 {
		goto U
	}
	a4 = a1 - a2
V:
	if a4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
W:
	v = c
	w = 8407109
	aQ = 7
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aR == aS {
		goto Y
	}
	aU = aR - aS
Z:
	if aU == 0 {
		goto aa
	}
	y = c
	z = 8406988
	aV = 7
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aW == aX {
		goto ac
	}
	aZ = aW - aX
ad:
	if aZ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 12)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	p = c
	q = 8408094
	aG = 5
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aH == aI {
		goto af
	}
	aK = aH - aI
ag:
	if aK == 0 {
		goto ah
	}
	s = c
	t = 8407474
	aL = 5
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aM == aN {
		goto aj
	}
	aP = aM - aN
ak:
	if aP != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2875(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto g
p:
	l = c
	n = 8485098
	aB = 7
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aC == aD {
		goto am
	}
	aF = aC - aD
an:
	if aF != 0 {
		goto W
	}
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
q:
	i = c
	j = 8408299
	aw = 10
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ax == ay {
		goto ap
	}
	aA = ax - ay
aq:
	if aA != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
r:
	f = c
	g = 8408287
	ar = 11
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if as == at {
		goto as
	}
	av = as - at
at:
	if av != 0 {
		goto E
	}
	goto h
as:
	h = 1
	au = ar - h
	if au != 0 {
		f = f + h
		g = g + h
		ar = au
		goto ar
	}
	av = 0
	goto at
ap:
	k = 1
	az = aw - k
	if az != 0 {
		i = i + k
		j = j + k
		aw = az
		goto ao
	}
	aA = 0
	goto aq
a:
	m.StepsLeft = a
	return
am:
	o = 1
	aE = aB - o
	if aE != 0 {
		l = l + o
		n = n + o
		aB = aE
		goto al
	}
	aF = 0
	goto an
af:
	r = 1
	aJ = aG - r
	if aJ != 0 {
		p = p + r
		q = q + r
		aG = aJ
		goto ae
	}
	aK = 0
	goto ag
ah:
	m.StepsLeft = a - 1
	Fn2875(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2879(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aj:
	u = 1
	aO = aL - u
	if aO != 0 {
		s = s + u
		t = t + u
		aL = aO
		goto ai
	}
	aP = 0
	goto ak
Y:
	x = 1
	aT = aQ - x
	if aT != 0 {
		v = v + x
		w = w + x
		aQ = aT
		goto X
	}
	aU = 0
	goto Z
aa:
	m.StepsLeft = a - 1
	Fn2875(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
ac:
	A = 1
	aY = aV - A
	if aY != 0 {
		y = y + A
		z = z + A
		aV = aY
		goto ab
	}
	aZ = 0
	goto ad
U:
	D = 1
	a3 = a0 - D
	if a3 != 0 {
		B = B + D
		C = C + D
		a0 = a3
		goto T
	}
	a4 = 0
	goto V
R:
	G = 1
	a8 = a5 - G
	if a8 != 0 {
		E = E + G
		F = F + G
		a5 = a8
		goto Q
	}
	a9 = 0
	goto S
O:
	J = 1
	bd = ba - J
	if bd != 0 {
		H = H + J
		I = I + J
		ba = bd
		goto N
	}
	be = 0
	goto P
G:
	N = 1
	bi = bf - N
	if bi != 0 {
		K = K + N
		L = L + N
		bf = bi
		goto F
	}
	bj = 0
	goto H
I:
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 130)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a
	return
K:
	Q = 1
	bn = bk - Q
	if bn != 0 {
		O = O + Q
		P = P + Q
		bk = bn
		goto J
	}
	bo = 0
	goto L
C:
	T = 1
	bs = bp - T
	if bs != 0 {
		R = R + T
		S = S + T
		bp = bs
		goto B
	}
	bt = 0
	goto D
z:
	W = 1
	bx = bu - W
	if bx != 0 {
		U = U + W
		V = V + W
		bu = bx
		goto y
	}
	by = 0
	goto A
i:
	ae = *(*int32)(unsafe.Add(b, uint32(X)+264))
	if ae != l2 {
		goto au
	}
av:
	goto e
u:
	co = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	if d != co {
		goto i
	}
	Z = 0
	if d == Z {
		ad = Z
		goto j
	}
	aa = c
	ab = Y + 16
	bz = d
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bA == bB {
		goto ax
	}
	ad = bA - bB
j:
	if ad != 0 {
		goto i
	}
	goto v
ax:
	ac = 1
	bC = bz - ac
	if bC != 0 {
		aa = aa + ac
		ab = ab + ac
		bz = bC
		goto aw
	}
	ad = Z
	goto j
k:
	ak = *(*int32)(unsafe.Add(b, uint32(X)+268))
	if l2 != ak {
		goto ay
	}
az:
	m.StepsLeft = a - 1
	Fn2875(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2876(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2877(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
au:
	cr = *(*int32)(unsafe.Add(b, uint32(ae)+12))
	if d != cr {
		goto k
	}
	af = 0
	if d == af {
		aj = af
		goto l
	}
	ag = c
	ah = ae + 16
	bD = d
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bE == bF {
		goto aB
	}
	aj = bE - bF
l:
	if aj != 0 {
		goto k
	}
	goto av
aB:
	ai = 1
	bG = bD - ai
	if bG != 0 {
		ag = ag + ai
		ah = ah + ai
		bD = bG
		goto aA
	}
	aj = af
	goto l
ay:
	cs = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	if d != cs {
		goto c
	}
	al = 0
	if d == al {
		ap = al
		goto m
	}
	am = c
	an = ak + 16
	bH = d
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bI == bJ {
		goto aD
	}
	ap = bI - bJ
m:
	if ap != 0 {
		goto c
	}
	goto az
aD:
	ao = 1
	bK = bH - ao
	if bK != 0 {
		am = am + ao
		an = an + ao
		bH = bK
		goto aC
	}
	ap = al
	goto m
aE:
	m.StepsLeft = a
	return
aF:
	cC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cD = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bM = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = cD + bM
	*(*int32)(unsafe.Add(b, uint32(e))) = cC + bM
	m.StepsLeft = a - 1
	Fn4547(m, l3, 8519162, e)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if bL&536870912 != 0 {
		goto aF
	}
	m.G0 = e + 32
	goto aE
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ae, c, t, A, B, af, C, D, g, o, d, l, p, E, ag int32
	var ah, ai, aj, ak, F, al, G, am, an, ao, H, ap, u, aq, ar, as int32
	var at, au, I, av, v, aw, ax, J, ay, az, aA, K, aB, aC, aD, h int32
	var f, i, aE, j, aF, L, N, aG, O, w, aH, aI, aJ, aK, P, q int32
	var aL, aM, aN, Q, R, aO, aP, aQ, aR, aS, aT, aU, aV, r, aW, aX int32
	var S, aY, T, aZ, U, a0, V, a1, a2, a3, e, k, a4, W, X, a5 int32
	var Y, x, a6, a7, a8, a9, Z, s, ba, bb, bc, bd, be, aa, bf, bg int32
	var ab, bh, ac, bi, ad, bj, y, n int32
	var bk, bl, bm, bn, bo int64
	_, _, _ = aO, aU, bd
	z = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == z {
		goto q
	}
	if t&1 != 0 {
		goto r
	}
	C = l0 + 24
	D = l0 + 28
s:
	g = 0
	o = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(D) {
		goto u
	}
	G = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if am == 0 {
		n = G
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bl
	n = G
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return n
q:
	n = 1
	goto c
r:
	A = t & -2
	B = A + 8
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B
	D = B + af<<2
	goto s
d:
	g = y
	o = o + 4
	goto t
b:
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	bo = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bo
	m.StepsLeft = b - 1
	k = Fn4171(m, e+16)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 10 {
		goto v
	}
	Y = l1
	x = W
w:
	switch x {
	case 0:
		Z = 8464064
		goto k
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	a9 = Fn2802(m, x)
	a = m.M
	b = m.StepsLeft
	s = a9
e:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bd = Fn4173(m, bc, e+28, e+24, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	aa = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb + aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k + aa
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	m.StepsLeft = b - 1
	Fn4553(m, 8432381, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ab&64 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = bh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto f
	}
	if ab&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	ad = 32
	m.G0 = e + ad
	m.StepsLeft = b - 1
	Fn4337(m, c+ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = 0
	goto c
g:
	h = m.G0
	f = h + -64
	m.G0 = f
	bm = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bm
	m.StepsLeft = b - 1
	i = Fn4171(m, h+-16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bn
	m.StepsLeft = b - 1
	j = Fn4171(m, h+-24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 10 {
		goto B
	}
	O = l1
	w = L
C:
	switch w {
	case 0:
		P = 8464064
		goto l
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	aK = Fn2802(m, w)
	a = m.M
	b = m.StepsLeft
	q = aK
h:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = h + -4
	R = h + -8
	m.StepsLeft = b - 1
	aO = Fn4173(m, aN, Q, R, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aU = Fn4173(m, aT, Q, R, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	r = 16
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aS + r
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = j + r
	aW = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM + r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i + r
	m.StepsLeft = b - 1
	Fn4553(m, 8455140, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if S&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	T = aY - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	if S&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if U&64 != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	if U&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	m.G0 = f - -64
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	n = 0
	goto c
I:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if au == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if I&65280 != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = c + 16
	m.StepsLeft = b - 1
	ay = Fn2924(m, ax, J)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto L
	}
	K = c + 16
	m.StepsLeft = b - 1
	aB = Fn4398(m, c+32, K)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, K)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aB != 0 {
		y = g
		goto d
	}
	goto g
m:
	y = d
	goto d
n:
	if g != 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if H&65280 != 0 {
		goto M
	}
N:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	as = Fn2924(m, ar, c+32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto m
o:
	if base.B2i32(l&32 == 0)|base.B2i32(p != 4) != 0 {
		goto b
	}
	goto n
u:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(l)>>(uint(p)%32))&1 != 0 {
		goto p
	}
	E = 0
	if base.B2i32(l&29360128 == E)|base.B2i32(p != 8) == E {
		goto O
	}
	if l2 != 0 {
		goto o
	}
	if p == 1 {
		goto b
	}
P:
	F = 12
	if l&112|base.B2i32(l&F == F) != 0 {
		goto n
	}
	goto b
p:
	if g == 0 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if al == 0 {
		y = g
		goto d
	}
	goto g
O:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bk = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	m.StepsLeft = b - 1
	aj = Fn2933(m, ag, c+8, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto p
	}
	if l2 == 0 {
		goto P
	}
	goto o
a:
	m.StepsLeft = b
	return 0
M:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
	goto N
J:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4337(m, J)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	w = aG
	goto C
l:
	q = P
	goto h
E:
	P = 8477836
	goto l
D:
	q = 8481809
	goto h
F:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	q = aJ + 16
	goto h
G:
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
H:
	m.StepsLeft = b - 1
	Fn6156(m, j)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	x = a5
	goto w
k:
	s = Z
	goto e
y:
	Z = 8477836
	goto k
x:
	s = 8481809
	goto e
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	s = a8 + 16
	goto e
A:
	m.StepsLeft = b - 1
	Fn6156(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn2983(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ae, c, d, af, G, w, k, x, f, l, ag, ah, n, ai, g int32
	var y, o, H, aj, ak, I, al, J, z, K, am, an, L, ao, h, ap int32
	var aq, ar, as, A, at, N, au, av, aw, ax, ay, az, aA, p, aB, aC int32
	var aD, O, aE, aF, P, aG, Q, aH, aI, R, B, S, aJ, C, aK, aL int32
	var T, q, i, D, r, aM, aN, aO, aP, U, aQ, aR, aS, s, aT, aU int32
	var aV, V, aW, aX, W, aY, aZ, a0, a1, X, a2, a3, a4, t, a5, a6 int32
	var a7, Y, a8, a9, ba, bb, bc, bd, be, bf, u, bg, bh, bi, Z, bj int32
	var E, bk, bl, aa, bm, bn, j, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var v, bx, by, bz, ab, bA, ac, ad, F int32
	_, _, _, _, _ = av, aO, a0, ba, bs
	e = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if af == 2 {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aL&4 != 0 {
		F = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = e
	i = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == i {
		ac = e
		goto k
	}
	D = l0 + q
	r = D + 56
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM != 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(i) < uint32(aN) {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = aX + q
	m.StepsLeft = b - 1
	aY = Fn2918(m, c, W)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto r
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a9 == 11 {
		goto s
	}
m:
	E = D + 48
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	aa = D + 52
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(W+11))))
	if bn&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 778
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bp
l:
	q = q + 16
	i = i + 1
	goto p
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return F
n:
	F = 0 - ad
	goto d
c:
	ad = base.B2i32(uint32(k) < uint32(G))
	goto n
k:
	F = 0 - ac
	goto d
e:
	ac = base.B2i32(uint32(i) < uint32(T))
	goto k
t:
	bs = 11252760
	bt = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	bv = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn2812(m, bv, k+1, 8504539, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bx = *(*int32)(unsafe.Add(a, _consts[15]))
	if bx == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bz == 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+24)))
	if bA == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = 11253092
f:
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = e
	k = e
	x = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == G {
		ad = e
		goto n
	}
	f = l0 + w
	l = f + 56
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = ah + x
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if ai != 64 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y&255 == 11 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = C
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aJ
	if y&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aK + 1
b:
	w = w + 16
	k = k + 1
	x = x + 28
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	H = o & 1
	if H != 0 {
		goto w
	}
	I = o
x:
	if I != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2975(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	z = J
	K = J & 1
z:
	if K != 0 {
		goto A
	}
	L = z
B:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = L + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ap != 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if N&65280 != 0 {
		goto D
	}
E:
	av = 11252760
	aw = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	az = Fn4107(m, c, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	if aB == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 1 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if aE == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = O
	*(*int32)(unsafe.Add(a, uint32(p))) = 11253092
g:
	if az == -1 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = R
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = S
	if B&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	I = ak
	goto x
y:
	z = o
	K = H
	goto z
a:
	m.StepsLeft = b
	return 0
A:
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	an = *(*int32)(unsafe.Add(a, uint32(am+z)))
	L = an
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = as
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aq
	goto b
D:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	goto E
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aF == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aG - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
q:
	aO = 11252760
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	aR = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn2812(m, aR, i+1, 8504539, U)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	if aT == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV == 1 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+24)))
	if aW == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = V
	*(*int32)(unsafe.Add(a, uint32(s))) = 11253092
h:
	goto e
r:
	a0 = 11252760
	a1 = *(*int32)(unsafe.Add(a, _consts[38]))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	a3 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn2812(m, a3, i+1, 8449692, X)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	a5 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a5 == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7 == 1 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if a8 == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = Y
	*(*int32)(unsafe.Add(a, uint32(t))) = 11253092
i:
	goto e
s:
	ba = 11252760
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	be = Fn4107(m, c, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	if bg == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi == 1 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if bj == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = Z
	*(*int32)(unsafe.Add(a, uint32(u))) = 11253092
j:
	if be == -1 {
		goto e
	}
	goto m
	goto m
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, O, P, i, g, Q, y, R, t, S, T, U, c, V int32
	var W, X, z, Y, Z, aa, A, ab, ac, ad, ae, af, ag, j, B, ah int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, C, ar, as, at, D, au int32
	var av, aw, ax, ay, u, v, az, aA, E, aB, F, aC, aD, k, q, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN, aO, aP, r, w, l int32
	var aQ, aR, n, aS, aT, h, aU, aV, I, J, aW, aX, s, K, aY, aZ int32
	var x, a0, a1, a2, a3, L, a4, e, f int32
	N = m.G0
	o = N - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 1 {
		goto f
	}
	c = p
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + z
	m.StepsLeft = b - 1
	Y = Fn4082(m, l1, z, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	if ae == 0 {
		j = Y
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ag
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = g + 16
	if i != 0 {
		goto n
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto k
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, y, p+16, i)
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - 1
	goto q
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0-B {
		goto r
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak != 6 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = aC
	q = aD
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto h
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8407161, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	if aN == 0 {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aP
	f = 0
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = W
	goto g
m:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ad
	f = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8512934, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aj
	f = 1
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	d = Fn4358(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = u
		q = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = u
	q = v
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn2963(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aw
	f = 1
	goto c
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 0
	goto c
h:
	r = j>>31&B + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(r) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0 & -513
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a1+r+16))) = uint8(k)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = l4 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn4551(m, G, 8407219, G)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aG
	f = 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aM
	f = 1
	goto c
z:
	l = r + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn4611(m, c, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	s = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = r - w
	if K != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+l+16))) = uint8(aZ)
	goto A
i:
	m.StepsLeft = b - 1
	h = Fn4609(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aV + 1
	if I != 0 {
		goto D
	}
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		s = h
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX - 1
	s = h
	goto j
D:
	J = 16
	base.MemoryCopy(m, h+J, c+J, I)
	goto E
B:
	base.MemoryFill(m, s+w+16, int32(32), K)
	goto C
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, B, C, ag, k, n, D, E, F, G, c, H, I int32
	var g, ah, J, K, ai, L, aj, ak, al, q, am, N, an, O, ao, ap int32
	var aq, P, ar, as, at, au, av, r, aw, Q, ax, R, ay, az, S, aA int32
	var aB, aC, aD, s, aE, T, aF, U, aG, aH, aI, aJ, h, aK, aL, aM int32
	var aN, aO, V, aP, aQ, d, i, aR, W, aS, aT, aU, aV, t, aW, e int32
	var aX, aY, u, aZ, a0, v, a1, a2, a3, a4, a5, X, a6, w, a7, l int32
	var a8, o, a9, x, ba, bb, y, Y, bc, j, bd, Z, be, bf, bg, bh int32
	var z, bi, aa, bj, ab, bk, bl, bm, bn, bo, A, bp, ac, bq, ad, br int32
	var bs, bt int32
	var bu int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bt + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ag
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = W
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3166(m, t, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto v
	}
	w = e
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
i:
	bu = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	o = l
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Y&65280 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z == 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ai == J {
		goto z
	}
	L = 0
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, K+L, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	L = 16
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn2960(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aF - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto B
	}
	X = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = X
		goto i
	}
	w = X
	goto w
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn2966(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, am, r, E, F, an, p, n, G, H, I, J, d, K, L int32
	var i, ao, N, O, ap, P, aq, s, ar, as, Q, at, au, t, av, R int32
	var aw, S, ax, ay, az, T, aA, aB, aC, aD, aE, u, aF, U, aG, V int32
	var aH, aI, W, aJ, aK, aL, aM, v, aN, X, aO, Y, aP, aQ, aR, aS int32
	var j, aT, aU, aV, aW, aX, Z, aY, aZ, e, k, a0, aa, a1, a2, a3 int32
	var a4, w, a5, f, a6, a7, q, a8, a9, x, ba, bb, bc, bd, be, ab int32
	var bf, y, bg, c, bh, ac, o, z, bi, bj, ad, bk, bl, ae, bm, g int32
	var bn, A, bo, bp, B, af, bq, l, br, ag, bs, bt, bu, bv, C, bw int32
	var ah, bx, ai, by, bz, bA, bB, bC, D, bD, aj, bE, ak, bF, bG, bH int32
	var bI int64
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + am
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if E == 12 {
		goto n
	}
	p = E
	n = r
o:
	G = p & 255
	if G == 7 {
		goto p
	}
	if G == 10 {
		goto q
	}
	d = n
	K = p
r:
	L = K & 255
	switch L - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(L) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bw == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bB)+8)) = 1
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bD == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	bE = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4336(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
h:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bH + 56
n:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	p = an
	n = F
	goto o
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(a0) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	aa = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		w = aa
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 - 1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a4
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3166(m, w, a5, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 == 0 {
		c = f
		goto j
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a9 == 10 {
		goto w
	}
	y = f
x:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bg
	c = y
j:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bh == 10 {
		goto y
	}
	o = 0
	z = q
z:
	bI = *(*int64)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(c))) = bI
	if o == 0 {
		g = c
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = bj - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad == 0 {
		goto A
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bl == 0 {
		g = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
	g = c
d:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bp
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if af&65280 == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
k:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = br - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag == 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
p:
	e = n
	goto c
q:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = H + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if J == 7 {
		e = I
		goto c
	}
	d = I
	K = J
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, d, aB, l0+aC, l1, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aF == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aG - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ap == N {
		goto C
	}
	P = 0
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ar == 10 {
		goto E
	}
	Q = s
F:
	m.StepsLeft = b - 1
	Fn3163(m, i, O+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aw - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	T = az - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
C:
	P = 16
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = as + 8
	goto F
a:
	m.StepsLeft = b
	return 0
u:
	if p&255 != 10 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aJ == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aK = Fn2960(m, W)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aN == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
m:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR&6 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	j = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aU != 2 {
		e = d
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = aX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, j)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto f
v:
	w = k
	goto i
w:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ba != 0 {
		goto G
	}
	ab = x + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bf == 0 {
		c = ab
		goto j
	}
	y = ab
	goto x
G:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	bd = Fn2966(m, f, q, 4, int32(uint32(bc)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = bd
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	o = ac
	z = ac + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = c
	goto d
B:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, C, D, ag, k, n, E, F, G, H, c, I, J int32
	var g, ah, ai, aj, ak, al, q, am, K, an, L, ao, ap, aq, N, ar int32
	var as, at, au, av, r, aw, O, ax, P, ay, az, Q, aA, aB, aC, aD int32
	var s, aE, R, aF, S, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, T int32
	var aP, aQ, d, i, aR, U, aS, aT, aU, aV, t, aW, e, aX, aY, u int32
	var aZ, a0, v, a1, a2, a3, a4, a5, V, a6, w, a7, l, a8, o, a9 int32
	var x, ba, bb, y, W, bc, j, bd, X, be, bf, bg, bh, z, bi, Y int32
	var bj, Z, bk, bl, bm, bn, bo, A, bp, aa, bq, ab, br, bs, bt, B int32
	var bu, ac, bv, ad, bw, bx, by int32
	var bz int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto n
	}
	k = p
	n = C
o:
	E = n & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	c = k
	I = n
r:
	J = I & 255
	switch J - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(J) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4336(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
	goto o
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = U
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto w
	}
	w = e
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
j:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if W&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
p:
	d = k
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, l0+ai, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	if n&255 != 10 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn2960(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	t = i
	goto i
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto A
	}
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto j
	}
	w = V
	goto x
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn2966(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto y
z:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, ag, p, B, C, ah, k, n, D, E, F, G, c, H, I int32
	var g, ai, aj, J, ak, al, K, am, an, ao, q, ap, L, aq, N, ar int32
	var as, at, O, au, av, aw, ax, ay, r, az, P, aA, Q, aB, aC, R int32
	var aD, aE, aF, S, aG, aH, aI, s, aJ, T, aK, U, aL, aM, aN, aO int32
	var h, aP, aQ, aR, aS, aT, V, aU, aV, W, aW, aX, d, i, aY, X int32
	var aZ, a0, a1, a2, t, a3, e, a4, a5, u, a6, a7, v, a8, a9, ba int32
	var bb, bc, Y, bd, w, be, l, bf, o, bg, x, bh, bi, y, Z, bj int32
	var j, bk, aa, bl, bm, bn, bo, z, bp, ab, bq, ac, br, bs, bt, bu int32
	var bv, A, bw, ad, bx, ae, by, bz, bA int32
	var bB int64
	af = m.G0
	f = af - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aY) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	X = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		t = X
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 == 10 {
		goto v
	}
	w = e
w:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bi
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Z&65280 == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 11252440
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, K, l0+am, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	K = J
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn2960(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG == 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aQ != 2 {
		d = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn2963(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 != 0 {
		goto D
	}
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto i
	}
	w = Y
	goto w
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn2966(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, r, B, C, ae, p, l, D, E, F, G, c, H, I int32
	var h, af, ag, J, ah, ai, K, L, s, N, aj, ak, al, am, O, an int32
	var ao, ap, P, aq, ar, as, at, i, au, av, aw, ax, ay, Q, az, aA int32
	var R, aB, aC, aD, t, aE, aF, S, aG, d, j, aH, T, aI, aJ, aK int32
	var aL, u, aM, e, aN, U, V, aO, aP, n, aQ, aR, v, aS, aT, aU int32
	var aV, aW, W, aX, w, aY, f, aZ, a0, q, x, a1, X, a2, o, a3 int32
	var y, a4, a5, z, Y, a6, k, a7, Z, a8, a9, ba, bb, bc, bd, A int32
	var be, aa, bf, ab, bg, bh, bi int32
	ac = m.G0
	g = ac - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ad
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B == 12 {
		goto l
	}
	p = B
	l = r
m:
	D = p & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	c = l
	H = p
p:
	I = H & 255
	switch I - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(I) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aB != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if be == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bf - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bi + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ae
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	T = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&64 != 0 {
		u = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, u, l0+aM, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aO == 0 {
		goto u
	}
	n = V
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		f = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto w
	}
	w = e
x:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aY
	f = w
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ == 10 {
		goto y
	}
	q = n
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if X&65280 == 0 {
		o = f
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	o = f
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a5
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if Y&65280 == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
n:
	d = l
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto p
e:
	m.StepsLeft = b - 1
	Fn3163(m, h, K, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn2963(m, L, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 11252440
	goto e
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+ak, l0+al, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ah == 0 {
		goto C
	}
	K = J
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N == 0 {
		goto B
	}
	if N != 10 {
		t = s
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto e
C:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		K = 11252440
		goto D
	}
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn2960(m, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aq == 0 {
		goto E
	}
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	i = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if av != 2 {
		d = c
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn2963(m, P, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto F
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn2963(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 11252440
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto G
	}
	W = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		f = W
		goto i
	}
	w = W
	goto x
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn2966(m, e, n, 8, int32(uint32(aU)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto j
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = a0 + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, ae, n, p, D, E, F, r, d, i, af, G, H, ag, I int32
	var ah, s, ai, aj, J, ak, al, t, am, K, an, L, ao, ap, aq, N int32
	var ar, as, at, au, av, u, aw, O, ax, P, ay, az, Q, aA, aB, aC int32
	var aD, v, aE, R, aF, S, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO int32
	var T, aP, aQ, e, k, aR, U, aS, aT, aU, aV, w, aW, f, aX, aY int32
	var q, aZ, a0, x, a1, a2, a3, a4, a5, V, a6, y, a7, c, a8, W int32
	var o, z, a9, ba, X, bb, bc, Y, bd, g, be, A, bf, bg, B, Z int32
	var bh, l, bi, aa, bj, bk, bl, bm, C, bn, ab, bo, ac, bp, bq, br int32
	var bs, bt int32
	var bu int64
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p == 7 {
		goto m
	}
	if p == 10 {
		goto n
	}
	r = p
	d = n
o:
	switch r - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(r) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bn == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = 1
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bt + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aR) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aT&64 != 0 {
		w = U
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3166(m, w, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ == 0 {
		c = f
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a0 == 10 {
		goto t
	}
	y = f
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	c = y
i:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a8 == 10 {
		goto v
	}
	o = 0
	z = q
w:
	bu = *(*int64)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(c))) = bu
	if o == 0 {
		g = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	X = ba - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X == 0 {
		goto x
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bc == 0 {
		g = c
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
	g = c
d:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bg
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if Z&65280 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bh + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = bi - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
m:
	e = n
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		e = E
		goto c
	}
	r = F
	d = E
	goto o
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, d, as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = af + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ag == G {
		goto z
	}
	I = 0
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ai == 10 {
		goto B
	}
	J = s
C:
	m.StepsLeft = b - 1
	Fn3163(m, i, H+I, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	I = 16
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	J = aj + 8
	goto C
a:
	m.StepsLeft = b
	return 0
r:
	if p != 10 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn2960(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aE == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	j = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aL != 2 {
		e = d
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
s:
	w = k
	goto h
t:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a1 != 0 {
		goto D
	}
	V = x + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if a6 == 0 {
		c = V
		goto i
	}
	y = V
	goto u
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn2966(m, f, q, 4, int32(uint32(a3)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
	goto d
v:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	o = W
	z = W + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = c
	goto d
y:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, ae, n, p, E, F, G, r, d, i, af, ag, ah, s, ai int32
	var aj, H, ak, al, t, am, I, an, J, ao, ap, aq, K, ar, as, at int32
	var au, av, u, aw, L, ax, N, ay, az, O, aA, aB, aC, aD, v, aE int32
	var P, aF, Q, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, R, aP, aQ int32
	var e, k, aR, S, aS, aT, aU, aV, w, aW, f, aX, aY, q, aZ, a0 int32
	var x, a1, a2, a3, a4, a5, T, a6, y, a7, c, a8, U, o, z, a9 int32
	var ba, V, bb, bc, W, bd, g, be, A, bf, bg, B, X, bh, l, bi int32
	var Y, bj, bk, bl, bm, C, bn, Z, bo, aa, bp, bq, br, bs, bt, D int32
	var bu, ab, bv, ac, bw, bx, by int32
	var bz int64
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p == 7 {
		goto n
	}
	if p == 10 {
		goto o
	}
	r = p
	d = n
p:
	switch r - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(r) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bn == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bo - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = 1
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bu == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4336(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return by + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aR) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	S = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aT&64 != 0 {
		w = S
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3171(m, w, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ == 0 {
		c = f
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a0 == 10 {
		goto u
	}
	y = f
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	c = y
j:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a8 == 10 {
		goto w
	}
	o = 0
	z = q
x:
	bz = *(*int64)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	if o == 0 {
		g = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V == 0 {
		goto y
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bc == 0 {
		g = c
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
	g = c
d:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bg
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if X&65280 == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bh + 1
k:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = bi - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y == 0 {
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
n:
	e = n
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		e = F
		goto c
	}
	r = G
	d = F
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, d, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aw == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ax - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
r:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ai == 10 {
		goto A
	}
	H = s
B:
	m.StepsLeft = b - 1
	Fn3163(m, i, l0+ag, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
A:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	H = aj + 8
	goto B
a:
	m.StepsLeft = b
	return 0
s:
	if p != 10 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aA == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn2960(m, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aE == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aF - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	j = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aL != 2 {
		e = d
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aO - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
t:
	w = k
	goto i
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a1 != 0 {
		goto C
	}
	T = x + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if a6 == 0 {
		c = T
		goto j
	}
	y = T
	goto v
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn2966(m, f, q, 4, int32(uint32(a3)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
	goto d
w:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	o = U
	z = U + 8
	goto x
y:
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = c
	goto d
z:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, h, af, n, p, D, E, F, r, d, i, ag, ah, G, ai, aj int32
	var H, ak, s, al, am, I, an, ao, t, ap, J, aq, K, ar, as, at int32
	var L, au, av, aw, ax, ay, u, az, N, aA, O, aB, aC, P, aD, aE int32
	var aF, Q, aG, aH, aI, v, aJ, R, aK, S, aL, aM, aN, aO, j, aP int32
	var aQ, aR, aS, aT, T, aU, aV, U, aW, aX, e, k, aY, V, aZ, a0 int32
	var a1, a2, w, a3, f, a4, a5, q, a6, a7, x, a8, a9, ba, bb, bc int32
	var W, bd, y, be, c, bf, X, o, z, bg, bh, Y, bi, bj, Z, bk int32
	var g, bl, A, bm, bn, B, aa, bo, l, bp, ab, bq, br, bs, bt, C int32
	var bu, ac, bv, ad, bw, bx, by, bz, bA int32
	var bB int64
	ae = m.G0
	h = ae - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + af
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p == 7 {
		goto m
	}
	if p == 10 {
		goto n
	}
	r = p
	d = n
o:
	switch r - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(r) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U)+8)))
	if aW != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2963(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bu == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
g:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bz)+8)) = 1
b:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bA + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aY) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	V = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a0&64 != 0 {
		w = V
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3171(m, w, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a6 == 0 {
		c = f
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a7 == 10 {
		goto t
	}
	y = f
u:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = be
	c = y
i:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bf == 10 {
		goto v
	}
	o = 0
	z = q
w:
	bB = *(*int64)(unsafe.Add(a, uint32(z)))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	if o == 0 {
		g = c
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = bh - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y == 0 {
		goto x
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bj == 0 {
		g = c
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
	g = c
d:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bn
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if aa&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if br&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
m:
	e = n
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		e = E
		goto c
	}
	r = F
	d = E
	goto o
p:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, d, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if az == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ai != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = 11252440
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if al == 10 {
		goto B
	}
	I = s
C:
	m.StepsLeft = b - 1
	Fn3163(m, i, H, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ap == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	L = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	H = G
	goto A
a:
	m.StepsLeft = b
	return 0
B:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	I = am + 8
	goto C
r:
	if p != 10 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if aD == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn2960(m, P)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aG == 0 {
		goto D
	}
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aJ == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aK - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	j = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aQ != 2 {
		e = d
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	T = aT - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
D:
	m.StepsLeft = b - 1
	Fn2963(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto E
s:
	w = k
	goto h
t:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a8 != 0 {
		goto F
	}
	W = x + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bd == 0 {
		c = W
		goto i
	}
	y = W
	goto u
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn2966(m, f, q, 4, int32(uint32(ba)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = bb
	goto d
v:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	o = X
	z = X + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = c
	goto d
y:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, c, ay, v, R, S, az, p, T, U, aA, V, e, W, aB int32
	var aC, q, aD, r, aE, aF, j, aG, w, aH, aI, d, x, aJ, aK, aL int32
	var aM, k, X, aN, aO, Y, Z, aP, y, z, aa, aQ, ab, A, ac, s int32
	var t, aR, ad, aS, aT, ae, B, af, C, D, ag, aU, aV, aW, ah, aX int32
	var aY, aZ, a0, a1, E, a2, a3, F, ai, a4, G, a5, aj, a6, a7, a8 int32
	var ak, H, I, a9, ba, bb, g, bc, bd, J, be, bf, bg, bh, bi, al int32
	var bj, K, bk, h, L, bl, am, bm, o, bn, N, bo, bp, O, an, bq int32
	var l, br, bs, bt, bu, bv, bw, bx, by, i, bz, ao, ap, aq, ar, bA int32
	var P, as, bB, u, bC, at, bD, n, bE, au, bF, bG, bH, bI, Q, bJ int32
	var av, bK, aw, bL, bM, bN int32
	var bO int64
	_, _ = aL, aZ
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ay
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R == 12 {
		goto q
	}
	p = v
	T = R
r:
	switch T&255 - 8 {
	case 0:
		V = p
		goto e
	default:
	case 2:
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, p, a7, l1, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	i = 11252440
f:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ao = 0
	if base.B2i32(bz == ao)|base.B2i32(i == ao) != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap&65280 == 0 {
		u = i
		goto g
	}
	if ap&255 == 10 {
		goto v
	}
	P = i
w:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
	u = P
g:
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bC
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(at))) = bO
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	au = bE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bG&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, n)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bJ == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bK - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4336(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bN + 56
c:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bs, c, bt+bu)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = bx
	goto f
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto y
	}
	K = g
z:
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if am&65280 == 0 {
		o = h
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	o = h
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bp
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if an&65280 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	goto b
l:
	I = ak + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if H == 0 {
		g = I
		goto i
	}
	m.StepsLeft = b - 1
	ba = Fn3202(m, H, I, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = ba
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != aD {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto A
	}
	if r < 0 {
		goto B
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a5&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a6
	H = aj
	goto l
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aA != 8 {
		goto t
	}
	V = U + 8
	goto e
q:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	p = S
	T = az
	goto r
A:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = r
	H = aE
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aG) {
		goto E
	}
	d = e
	x = W
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aJ != 0 {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aK&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aL = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	if aU != 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		l = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW != 0 {
		goto I
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aZ = Fn4455(m, aY, j, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a3
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if w == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aI
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(X) {
		goto K
	}
	y = k
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aa|aQ)<<2)))
	if ab == -1 {
		goto n
	}
	A = ab + z
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == j {
		C = A
		goto o
	}
	s = A
	t = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aR != aa) != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn6131(m, t+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = s
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto n
	}
	B = ae + z
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != j {
		s = B
		t = af
		goto M
	}
	C = B
o:
	D = C
N:
	if D != 0 {
		g = D
		goto i
	}
	goto H
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aN&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X - 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aO
P:
	m.StepsLeft = b - 1
	Z = Fn4449(m, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
	goto L
O:
	Y = k
	goto P
n:
	D = 0
	goto N
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	goto J
C:
	aj = G
	goto D
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if be != 0 {
		goto Q
	}
	al = J + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bj == 0 {
		h = al
		goto j
	}
	K = al
	goto z
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn2966(m, g, c, 1, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto k
v:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = aq + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if bA == 0 {
		u = ar
		goto g
	}
	P = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4336(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, ay, az, v, S, T, aA, o, U, V, aB, W, c, e, X int32
	var aC, aD, p, aE, q, aF, aG, i, aH, w, aI, aJ, d, x, aK, aL int32
	var aM, aN, j, Y, aO, aP, Z, aa, aQ, y, z, ab, aR, ac, A, ad int32
	var r, s, aS, ae, aT, aU, af, B, ag, C, D, ah, aV, aW, aX, aY int32
	var aZ, a0, E, a1, a2, F, ai, a3, G, a4, aj, a5, a6, a7, ak, H int32
	var I, a8, a9, ba, g, bb, bc, J, bd, be, bf, bg, bh, al, bi, K int32
	var bj, n, bk, t, bl, L, bm, bn, N, am, bo, k, bp, bq, br, bs int32
	var bt, bu, bv, bw, h, bx, O, an, ao, ap, by, P, aq, bz, u, bA int32
	var ar, bB, bC, Q, bD, as, bE, at, bF, bG, l, bH, au, bI, bJ, bK int32
	var bL, R, bM, av, bN, aw, bO, bP, bQ int32
	var bR, bS int64
	_, _ = aM, aY
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + az
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S == 12 {
		goto p
	}
	o = v
	U = S
q:
	switch U&255 - 8 {
	case 0:
		W = o
		goto e
	default:
	case 2:
		goto r
	}
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, o, a6, l1, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
t:
	h = 11252440
f:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	O = 0
	if base.B2i32(bx == O)|base.B2i32(h == O) == O {
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bD == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bE - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4336(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bH - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bJ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
d:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bM == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bN - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4336(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bQ + 56
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bq, c, br+bs)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = bv
	goto f
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bb == 0 {
		n = g
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bc == 10 {
		goto x
	}
	K = g
y:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bj
	n = K
i:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = bR
	t = n
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bn
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if am&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
	goto b
j:
	I = ak + e
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a8 == 0 {
		k = e
		goto c
	}
	if H == 0 {
		g = I
		goto h
	}
	m.StepsLeft = b - 1
	a9 = Fn3202(m, H, I, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = a9
	goto f
e:
	c = l0 + ay
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aC + aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != aE {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto A
	}
	if q < 0 {
		goto B
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a4&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a5
	H = aj
	goto j
r:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aB != 8 {
		goto s
	}
	W = V + 8
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	o = T
	U = aA
	goto q
A:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = q
	H = aF
	goto j
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aH) {
		goto E
	}
	d = e
	x = X
F:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aK != 0 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aL&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+200))
	if aV != 0 {
		k = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aW&128 == 0 {
		k = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aY = Fn4455(m, aX, i, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a2
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a3 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if w == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aJ
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Y) {
		goto I
	}
	y = j
J:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(z+(ab|aR)<<2)))
	if ac == -1 {
		goto l
	}
	A = ac + z
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ad == i {
		C = A
		goto m
	}
	r = A
	s = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aS != ab) != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != aT {
		goto n
	}
	m.StepsLeft = b - 1
	aU = Fn6131(m, s+16, i+16, ae)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		C = r
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af == -1 {
		goto l
	}
	B = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ag != i {
		r = B
		s = ag
		goto K
	}
	C = B
m:
	D = C
L:
	if D != 0 {
		g = D
		goto h
	}
	goto H
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y - 1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aP
N:
	m.StepsLeft = b - 1
	aa = Fn4449(m, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	y = aa
	goto J
M:
	Z = j
	goto N
l:
	D = 0
	goto L
C:
	aj = G
	goto D
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bd != 0 {
		goto O
	}
	al = J + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bi == 0 {
		n = al
		goto i
	}
	K = al
	goto y
O:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn2966(m, g, c, 2, int32(uint32(bf)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = bg
	goto z
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if an&65280 == 0 {
		u = h
		goto o
	}
	if an&255 == 10 {
		goto P
	}
	P = h
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
	u = P
o:
	bS = *(*int64)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + bA
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(ar))) = bS
	goto v
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = ao + 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if by == 0 {
		u = ap
		goto o
	}
	P = ap
	goto Q
w:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, d, aB, c, g, V, aC, aD, r, aE, s, aF, aG, k, aH, x int32
	var aI, aJ, f, y, aK, aL, aM, aN, l, W, aO, aP, X, Y, aQ, z int32
	var A, Z, aR, aa, B, ab, t, u, aS, ac, aT, aU, ad, C, ae, D int32
	var E, af, aV, aW, aX, F, aY, ag, v, aZ, a0, G, a1, ah, a2, h int32
	var a3, a4, a5, a6, H, a7, a8, I, ai, a9, J, ba, aj, bb, bc, ak int32
	var K, L, bd, be, bf, i, bg, bh, N, bi, bj, bk, bl, bm, al, bn int32
	var O, bo, e, bp, am, P, p, bq, br, an, bs, bt, ao, bu, j, bv int32
	var Q, bw, bx, R, ap, by, n, bz, bA, bB, bC, aq, bD, bE, bF, bG int32
	var bH, bI, S, bJ, ar, q, as, at, au, bK, T, av, bL, w, bM, aw int32
	var bN, bO, U, bP, ax, bQ, ay, bR, bS, o, bT, az, bU, bV, bW, bX int32
	var bY, bZ, b0 int64
	_, _ = aM, a4
	aA = m.G0
	d = aA - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + aB
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aC + aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != aE {
		n = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto o
	}
	if s < 0 {
		goto p
	}
	if s&4 == 0 {
		n = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if ba&33554431 != 0 {
		goto q
	}
	aj = 0
r:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = bb
	K = aj
s:
	L = ak + g
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bd == 0 {
		n = g
		goto c
	}
	if K == 0 {
		i = L
		goto g
	}
	m.StepsLeft = b - 1
	be = Fn3202(m, K, L, c, d+12, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	S = be
t:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ar = 0
	if base.B2i32(bJ == ar)|base.B2i32(S == ar) != 0 {
		goto h
	}
	q = S
u:
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if as&65280 == 0 {
		w = q
		goto i
	}
	if as&255 == 10 {
		goto v
	}
	T = q
w:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bL + 1
	w = T
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = l0 + bM
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(aw))) = b0
h:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if bP == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn4336(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az == 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bV&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, o)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	m.StepsLeft = b
	return bX + 56
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 10 {
		goto y
	}
	aq = c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bA, aq, bD+bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	S = bH
	goto t
g:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bg == 0 {
		e = i
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bh == 10 {
		goto A
	}
	O = i
B:
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	e = O
j:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bp == 10 {
		goto C
	}
	P = c
	p = 0
D:
	bZ = *(*int64)(unsafe.Add(a, uint32(P)))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(e))) = bZ
	if p == 0 {
		j = e
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	an = br - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an == 0 {
		goto E
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bt == 0 {
		j = e
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bu + 1
	j = e
e:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bx
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ap&65280 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = by + 1
	goto b
o:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = s
	K = aF
	goto s
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto h
	}
	q = 11252440
	goto u
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1073741824 <= uint32(aH) {
		goto G
	}
	f = g
	y = V
H:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if aK != 0 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aL&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn2533(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if aV != 0 {
		n = f
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aW&128 == 0 {
		n = f
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 10 {
		h = c
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = aY - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto K
	}
	G = v + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a1 == 0 {
		h = G
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2 + 1
	h = G
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	a4 = Fn4455(m, a3, k, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + a8
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if ai&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
	goto b
G:
	m.StepsLeft = b - 1
	x = Fn75(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if x == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = x
	y = aJ
	goto H
a:
	m.StepsLeft = b
	return 0
I:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(W) {
		goto L
	}
	z = l
M:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(Z|aR)<<2)))
	if aa == -1 {
		goto l
	}
	B = aa + A
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == k {
		D = B
		goto m
	}
	t = B
	u = ab
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(aS != Z) != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac != aT {
		goto n
	}
	m.StepsLeft = b - 1
	aU = Fn6131(m, u+16, k+16, ac)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		D = t
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ad == -1 {
		goto l
	}
	C = ad + A
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != k {
		t = C
		u = ae
		goto N
	}
	D = C
m:
	E = D
O:
	if E != 0 {
		i = E
		goto g
	}
	goto J
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aO&64 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W - 1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	X = aP
Q:
	m.StepsLeft = b - 1
	Y = Fn4449(m, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	z = Y
	goto M
P:
	X = l
	goto Q
l:
	E = 0
	goto O
K:
	bY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	m.StepsLeft = b - 1
	Fn4605(m, F)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = d + 16
	goto f
q:
	aj = J
	goto r
A:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bi != 0 {
		goto R
	}
	al = N + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bn == 0 {
		e = al
		goto j
	}
	O = al
	goto B
R:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	bl = Fn2966(m, i, c, 4, int32(uint32(bk)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	j = bl
	goto e
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	P = am + 8
	p = am
	goto D
E:
	m.StepsLeft = b - 1
	Fn4605(m, p)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	j = e
	goto e
y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bC + 8
	goto z
v:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = at + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(at)+17)))
	if bK == 0 {
		w = au
		goto i
	}
	T = au
	goto w
x:
	m.StepsLeft = b - 1
	Fn4336(m, o)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ax, f, T, U, ay, az, c, e, V, aA, aB, q, aC, r, aD int32
	var aE, i, aF, w, aG, aH, d, x, aI, aJ, aK, aL, j, W, aM, aN int32
	var X, Y, aO, y, z, Z, aP, aa, A, ab, s, t, aQ, ac, aR, aS int32
	var ad, B, ae, C, D, af, aT, aU, aV, ag, ah, aW, aX, E, ai, aY int32
	var k, aZ, a0, a1, a2, F, a3, a4, G, aj, a5, H, a6, ak, a7, a8 int32
	var al, I, J, a9, ba, bb, g, bc, bd, K, be, bf, bg, bh, bi, am int32
	var bj, L, bk, h, bl, bm, u, N, bn, an, bo, o, bp, O, bq, br int32
	var P, ao, bs, l, bt, bu, bv, bw, ap, bx, by, bz, bA, bB, bC, Q int32
	var bD, aq, p, ar, as, at, bE, R, au, bF, v, bG, av, bH, n, bI int32
	var aw, bJ, bK, bL, bM int32
	var bN int64
	_, _ = aK, a0
	S = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if ay == S {
		goto n
	}
	c = U
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != aC {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto p
	}
	if r < 0 {
		goto q
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a6&33554431 != 0 {
		goto r
	}
	ak = 0
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	al = a7
	I = ak
t:
	J = al + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if I == 0 {
		g = J
		goto e
	}
	m.StepsLeft = b - 1
	ba = Fn3202(m, I, J, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Q = ba
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(Q == aq) != 0 {
		goto b
	}
	p = Q
v:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar&65280 == 0 {
		v = p
		goto f
	}
	if ar&255 == 10 {
		goto w
	}
	R = p
x:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
	v = R
f:
	bN = *(*int64)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bG
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = bI - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bK&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bM + 56
n:
	m.StepsLeft = b - 1
	Fn2963(m, T, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		c = 11252440
		goto o
	}
a:
	m.StepsLeft = b
	return 0
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 10 {
		goto z
	}
	ap = c
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bu, ap, bx+by)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = bB
	goto u
e:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto B
	}
	L = g
C:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = L
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bl == 10 {
		goto D
	}
	u = c
E:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if an&65280 == 0 {
		o = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	o = h
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + br
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if ao&65280 == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	goto b
p:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = r
	I = aD
	goto t
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	p = 11252440
	goto v
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aF) {
		goto G
	}
	d = e
	x = V
H:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aI != 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aK = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if aT != 0 {
		l = d
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU&128 == 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV == 10 {
		goto K
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aX == 0 {
		k = c
		goto j
	}
	E = c
L:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	k = E
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a0 = Fn4455(m, aZ, i, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if aj&65280 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	goto b
G:
	m.StepsLeft = b - 1
	w = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(W) {
		goto M
	}
	y = j
N:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aP)<<2)))
	if aa == -1 {
		goto k
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == i {
		C = A
		goto l
	}
	s = A
	t = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aQ != Z) != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn6131(m, t+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		C = s
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ad == -1 {
		goto k
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != i {
		s = B
		t = ae
		goto O
	}
	C = B
l:
	D = C
P:
	if D != 0 {
		g = D
		goto e
	}
	goto J
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aM&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = aN
R:
	m.StepsLeft = b - 1
	Y = Fn4449(m, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto N
Q:
	X = j
	goto R
k:
	D = 0
	goto P
K:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aW != 0 {
		E = ah
		goto L
	}
	k = ah
	goto j
r:
	ak = H
	goto s
B:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if be != 0 {
		goto S
	}
	am = K + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bj == 0 {
		h = am
		goto g
	}
	L = am
	goto C
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn2966(m, g, c, 8, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bm + 8
	goto E
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bw + 8
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = as + 8
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bE == 0 {
		v = at
		goto f
	}
	R = at
	goto x
y:
	m.StepsLeft = b - 1
	Fn4336(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, az, f, aA, q, T, U, aB, aC, c, aD, V, aE, W, e, X int32
	var aF, aG, r, aH, s, aI, aJ, j, aK, x, aL, aM, d, y, aN, aO int32
	var aP, aQ, k, Y, aR, aS, Z, aa, aT, z, A, ab, aU, ac, B, ad int32
	var t, u, aV, ae, aW, aX, af, C, ag, D, E, ah, aY, aZ, a0, ai int32
	var aj, a1, a2, F, ak, a3, l, a4, a5, a6, a7, G, a8, a9, H, al int32
	var ba, I, bb, am, bc, bd, be, an, J, K, bf, bg, bh, g, bi, bj int32
	var L, bk, bl, bm, bn, bo, ao, bp, N, bq, h, br, bs, v, O, bt int32
	var ap, bu, p, bv, P, bw, bx, Q, aq, by, n, bz, bA, bB, bC, ar int32
	var bD, bE, bF, bG, bH, bI, i, bJ, as, at, au, av, bK, R, aw, bL int32
	var w, bM, ax, bN, o, bO, ay, bP, bQ, bR, bS int32
	var bT int64
	_, _ = aP, a5
	S = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aA
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aB == S {
		goto q
	}
	c = U
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aD - 8 {
	case 0:
		W = q
		goto e
	default:
	case 2:
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, q, bd, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
u:
	i = 11252440
f:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	as = 0
	if base.B2i32(bJ == as)|base.B2i32(i == as) != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&65280 == 0 {
		w = i
		goto g
	}
	if at&255 == 10 {
		goto v
	}
	R = i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
	w = R
g:
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bM
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(ax))) = bT
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bO - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, o)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bS + 56
q:
	m.StepsLeft = b - 1
	Fn2963(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = 11252440
		goto r
	}
a:
	m.StepsLeft = b
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 10 {
		goto y
	}
	ar = c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bA, ar, bD+bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = bH
	goto f
h:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bi == 0 {
		h = g
		goto i
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj == 10 {
		goto A
	}
	N = g
B:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bq
	h = N
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if br == 10 {
		goto C
	}
	v = c
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	p = h
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + bx
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = by + 1
	goto b
k:
	K = an + e
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bf == 0 {
		n = e
		goto c
	}
	if J == 0 {
		g = K
		goto h
	}
	m.StepsLeft = b - 1
	bg = Fn3202(m, J, K, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = bg
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aF + aG
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if X != aH {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto E
	}
	if s < 0 {
		goto F
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bb&33554431 != 0 {
		goto G
	}
	am = 0
H:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	an = bc
	J = am
	goto k
s:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aE != 8 {
		goto t
	}
	W = V + 8
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = s
	J = aI
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aK) {
		goto I
	}
	d = e
	y = X
J:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if aN != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aO&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aP = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+200))
	if aY != 0 {
		n = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aZ&128 == 0 {
		n = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0 == 10 {
		goto M
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a2 == 0 {
		l = c
		goto m
	}
	F = c
N:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	l = F
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a5 = Fn4455(m, a4, j, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + a9
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	goto b
I:
	m.StepsLeft = b - 1
	x = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aM
	goto J
K:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto O
	}
	z = k
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A+(ab|aU)<<2)))
	if ac == -1 {
		goto n
	}
	B = ac + A
	ad = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ad == j {
		D = B
		goto o
	}
	t = B
	u = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(aV != ab) != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae != aW {
		goto p
	}
	m.StepsLeft = b - 1
	aX = Fn6131(m, u+16, j+16, ae)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		D = t
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if af == -1 {
		goto n
	}
	C = af + A
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ag != j {
		t = C
		u = ag
		goto Q
	}
	D = C
o:
	E = D
R:
	if E != 0 {
		g = E
		goto h
	}
	goto L
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&64 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y - 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aS
T:
	m.StepsLeft = b - 1
	aa = Fn4449(m, Z)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	z = aa
	goto P
S:
	Z = k
	goto T
n:
	E = 0
	goto R
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ai + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a1 != 0 {
		F = aj
		goto N
	}
	l = aj
	goto m
G:
	am = I
	goto H
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bk != 0 {
		goto U
	}
	ao = L + 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bp == 0 {
		h = ao
		goto i
	}
	N = ao
	goto B
U:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = Fn2966(m, g, c, 8, int32(uint32(bm)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
	goto j
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bs + 8
	goto D
y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bC + 8
	goto z
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = au + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bK == 0 {
		w = av
		goto g
	}
	R = av
	goto w
x:
	m.StepsLeft = b - 1
	Fn4336(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, k, af, l, ag, ah, f, e, p, ai, v, aj, ak, w, al, am int32
	var x, q, an, y, ao, z, A, ap, B, aq, C, h, ar, as, D, at int32
	var E, F, au, G, H, i, av, I, r, aw, J, ax, K, ay, az, L int32
	var aA, n, aB, aC, aD, aE, c, N, aF, aG, aH, o, aI, aJ, d, O int32
	var aK, P, aL, Q, aM, aN, R, S, aO, T, aP, U, aQ, aR, V, W int32
	var j, aS, X, s, aT, Y, aU, aV, aW, Z, aX, aY, aa, aZ, a0, a1 int32
	var ab, t, a2, a3, u, a4, ac, a5, ad, a6, a7, a8, a9, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag != 6 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & ap & 512
	if A&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 1 {
		goto e
	}
	C = p + q
	m.StepsLeft = b - 1
	h = Fn4611(m, e, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = as & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = at + 1
	if E != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | B
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn4361(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		d = o
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	d = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto s
	}
	W = S + O
	m.StepsLeft = b - 1
	j = Fn4609(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto t
	}
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aT + 1
	if Y != 0 {
		goto v
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU&aV&512 | 22
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	t = d
j:
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a4 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
	w = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		g = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
	goto f
x:
	w = 6
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + an
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao&64 != 0 {
		goto z
	}
	z = 262
A:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
z:
	z = 6
	goto A
e:
	H = p + q
	m.StepsLeft = b - 1
	i = Fn4609(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	I = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = aw + 1
	if J != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		g = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	F = 16
	base.MemoryCopy(m, p+h+F, f+F, E)
	goto o
B:
	base.MemoryCopy(m, I, e+16, r)
	goto C
D:
	base.MemoryCopy(m, I+r, f+16, J)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		c = n
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
	c = n
	goto g
q:
	if N == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aG = Fn4361(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto h
F:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto G
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&64 != 0 {
		goto H
	}
	Q = 262
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		t = c
		goto j
	}
	goto c
H:
	Q = 6
	goto I
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP&64 != 0 {
		goto J
	}
	U = 262
K:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		t = d
		goto j
	}
	goto c
J:
	U = 6
	goto K
t:
	base.MemoryCopy(m, X, c+16, s)
	goto u
v:
	base.MemoryCopy(m, X+s, d+16, Y)
	goto w
}
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, l, e, aO, c, A, aP, f, B, aQ, aR, n, aS, aT, C, aU int32
	var W, aV, aW, aX, aY, aZ, a0, X, Y, a1, Z, a2, a3, a4, a5, D int32
	var a6, a7, E, a8, a9, F, aa, o, ab, G, ba, d, H, ac, ad, ae int32
	var I, af, bb, j, bc, bd, be, bf, bg, bh, p, bi, bj, ag, bk, ah int32
	var ai, bl, aj, bm, g, bn, q, bo, ak, al, J, K, am, an, bp, bq int32
	var ao, r, ap, s, aq, t, br, bs, ar, bt, as, at, bu, au, bv, h int32
	var bw, u, bx, av, aw, L, N, ax, ay, by, bz, az, v, aA, w, aB int32
	var O, bA, bB, bC, bD, k, P, bE, bF, Q, bG, bH, bI, R, i, bJ int32
	var x, bK, aC, aD, S, T, aE, aF, bL, bM, aG, y, aH, z, aI, bN int32
	var U, bO, aJ, aK, bP, V, bQ, bR, bS, bT, bU, bV, bW, bX, aL, bY int32
	var aM int32
	var bZ, b0 int64
	aN = m.G0
	l = aN - 16
	m.G0 = l
	e = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = l0 + aO
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) <= uint32(aP) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&255 == 11 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if B&65280 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
a:
	aL = e + 28
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if bY == 64 {
		e = aL
		goto t
	}
	aM = aL
v:
	m.G0 = l + 16
	m.StepsLeft = b
	return aM
l:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = bX
	goto v
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if a8&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = a9 + A<<4
	aa = F - 8
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	if o&33554431 == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab == 10 {
		goto w
	}
	d = c
	H = 0
	ac = ab
x:
	ad = ac & 255
	if int32(uint32(o)>>(uint(ad)%32))&1 != 0 {
		goto a
	}
	if base.B2i32(o&29360128 == 0)|base.B2i32(ad != 8) != 0 {
		goto d
	}
	ae = F - 12
	if o&4194304 != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if br&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	au = Fn4122(m, t, 388)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if au == 0 {
		goto d
	}
	h = au
m:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if u == h {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bx&1 != 0 {
		goto A
	}
	az = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(v == h)
	if v == h {
		w = aA
		goto f
	}
	if v != 0 {
		az = v
		goto B
	}
	w = aA
f:
	aB = w
C:
	if aB != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(aa)))
	if O&4096 != 0 {
		goto D
	}
E:
	if O&32768 == 0 {
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bC != 8 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[38]))
	k = bD
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bE == 8 {
		goto G
	}
	if P != 0 {
		R = P
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Q != 0 {
		goto H
	}
I:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bI
	goto F
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aQ + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if W&65280 != 0 {
		goto K
	}
L:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	aZ = Fn4106(m, c, aY, l+15)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aZ != 0 {
		goto M
	}
	if X != 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if a4&1 != 0 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(n))) = b0
	goto c
J:
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	goto c
K:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aV + 1
	goto L
b:
	m.StepsLeft = b
	return 0
M:
	if X == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto l
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	d = G + 8
	H = G
	ac = ba
	goto x
h:
	m.StepsLeft = b - 1
	Fn2921(m, E, F-16, A, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto l
N:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	m.StepsLeft = b - 1
	bU = Fn2934(m, I, bT)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if bU != 0 {
		goto a
	}
	goto h
y:
	I = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o&524288 != 0 {
		goto N
	}
	af = I + 4
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	j = af
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af+bb<<3) <= uint32(j) {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if bc&8 != 0 {
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bi&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aj = Fn4122(m, p, 388)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj == 0 {
		goto i
	}
	g = aj
p:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if q == g {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bo&1 != 0 {
		goto R
	}
	ao = q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = base.B2i32(r == g)
	if r == g {
		s = ap
		goto j
	}
	if r != 0 {
		ao = r
		goto S
	}
	s = ap
j:
	aq = s
T:
	if aq != 0 {
		goto a
	}
i:
	j = j + 8
	goto O
P:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	m.StepsLeft = b - 1
	bg = Fn2934(m, bd, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto i
Q:
	bj = *(*int32)(unsafe.Add(a, _consts[51]))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ag-1)>>2)) < uint32(bj) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	ai = Fn4115(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if ai != 0 {
		g = ai
		goto p
	}
	goto i
U:
	bk = *(*int32)(unsafe.Add(a, _consts[49]))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+ag)))
	if ah != 0 {
		g = ah
		goto p
	}
	goto V
R:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+268))
	if ak == 0 {
		goto W
	}
	al = ak + 1
	J = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = al - 1
	am = 0
	an = base.B2i32(K != am)
	if K == am {
		s = an
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+284))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+J)))
	if bq != g {
		al = K
		J = J + 4
		goto X
	}
	s = an
	goto j
W:
	aq = 0
	goto T
z:
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ar-1)>>2)) < uint32(bs) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	at = Fn4115(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if at != 0 {
		h = at
		goto m
	}
	goto d
Y:
	bt = *(*int32)(unsafe.Add(a, _consts[49]))
	as = *(*int32)(unsafe.Add(a, uint32(bt+ar)))
	if as != 0 {
		h = as
		goto m
	}
	goto Z
A:
	av = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if av == 0 {
		goto aa
	}
	aw = av + 1
	L = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aw - 1
	ax = 0
	ay = base.B2i32(N != ax)
	if N == ax {
		w = ay
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+284))
	bz = *(*int32)(unsafe.Add(a, uint32(by+L)))
	if bz != h {
		aw = N
		L = L + 4
		goto ab
	}
	w = ay
	goto f
aa:
	aB = 0
	goto C
D:
	m.StepsLeft = b - 1
	bA = Fn2892(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA != 0 {
		goto a
	}
	goto E
e:
	if H != 0 {
		goto ac
	}
q:
	U = 0
	bO = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if aJ == U {
		V = U
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if aK == 0 {
		V = U
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	V = int32(uint32(bP) >> 31)
r:
	m.StepsLeft = b - 1
	bQ = Fn2923(m, O, d, V)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if bQ != 0 {
		goto a
	}
	goto h
s:
	if i == 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if x == i {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bK&1 != 0 {
		goto ad
	}
	aG = x
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = base.B2i32(y == i)
	if y == i {
		z = aH
		goto k
	}
	if y != 0 {
		aG = y
		goto ae
	}
	z = aH
k:
	aI = z
af:
	if aI != 0 {
		goto a
	}
	goto e
n:
	i = 0
	goto s
ag:
	i = R
	goto s
g:
	goto ag
G:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = bF
	goto g
H:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bG != 1 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bH != 0 {
		R = 0
		goto g
	}
	goto I
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+268))
	if aC == 0 {
		goto ah
	}
	aD = aC + 1
	S = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aD - 1
	aE = 0
	aF = base.B2i32(T != aE)
	if T == aE {
		z = aF
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)+284))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+S)))
	if bM != i {
		aD = T
		S = S + 4
		goto ai
	}
	z = aF
	goto k
ah:
	aI = 0
	goto af
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bN != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, c, Q, R, S, g, T, s, U, t, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, h, ag, ah, ai, aj, i, j, ak, al, k int32
	var u, am, an, ao, ap, aq, ar, v, as, at, au, w, av, x, aw, ax int32
	var ay, y, l, az, n, aA, aB, d, z, aC, aD, aE, aF, A, aG, aH int32
	var aI, B, aJ, f, aK, C, e, aL, aM, D, E, aN, o, aO, F, aP int32
	var G, aQ, aR, aS, aT, aU, aV, aW, aX, H, p, aY, aZ, a0, a1, a2 int32
	var a3, a4, I, a5, a6, q, a7, J, a8, K, a9, ba, bb, bc, bd, r int32
	var be, L, bf, N, bg, bh, bi int32
	_ = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3445(m, l0+O, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if R != 0 {
		goto k
	}
	switch c + 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if af != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if ag != 62 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if ah != 1 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai != 1426 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + al
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if u&65280 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
e:
	m.StepsLeft = b - 1
	Fn2442(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2437(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4607(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if be == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bf - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bi
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if T == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	if uint32(c-1) <= 4294967293 {
		goto n
	}
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto d
n:
	m.StepsLeft = b - 1
	Fn2437(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4607(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 2
	goto b
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 3
	goto b
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq != 0 {
		goto p
	}
	v = 0
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = au + 3
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = av & 776
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax != 1 {
		goto r
	}
	y = w
s:
	l = y << 4
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(az-n) < uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = n + l
	d = n
	z = x | 1114112
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aC&16 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aE = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = aE
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aH != 0 {
		goto x
	}
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		e = B
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	f = Fn4609(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if C == 0 {
		e = f
		goto h
	}
	base.MemoryFill(m, f, int32(0), C)
	e = f
h:
	if e&1 != 0 {
		goto z
	}
	D = e
A:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if E == 1426 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU | 131072
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aW&4 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = d
D:
	m.StepsLeft = b - 1
	Fn2442(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2437(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4607(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a4 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	if a5 != 149 {
		goto E
	}
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if a7 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb&6 == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 0
	goto d
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ar
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	y = ay + w
	goto s
t:
	m.StepsLeft = b - 1
	aA = Fn2920(m, l)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	z = x | 1376256
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = aD
	goto w
x:
	m.StepsLeft = b - 1
	Fn4127(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+e)))
	D = aM
	goto A
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aO == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aP - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b
	return aT | 1
C:
	aX = 11252752
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[54])) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = aZ
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[48])) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11253092
	goto F
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, c, y, d, f, Y, Z, q, aa, ab, z, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, r, al, A, am, an, s, ao, ap, aq, ar int32
	var B, as, at, au, av, aw, ax, ay, k, g, C, D, E, az, F, aA int32
	var G, aB, h, aC, aD, aE, H, aF, aG, i, aH, I, J, K, aI, t int32
	var L, aJ, o, aK, aL, l, N, aM, aN, u, v, aO, O, aP, aQ, P int32
	var aR, aS, n, aT, aU, Q, R, aV, S, w, aW, aX, aY, aZ, T, p int32
	var a0, a1 int32
	var j, U, x, V float64
	var a2, a3 int64
	W = m.G0
	e = W - 48
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = l3 + X
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch y - 6 {
	case 0:
		goto m
	case 1:
		n = l0
		goto g
	case 2:
		goto n
	default:
	}
	if y != 0 {
		n = l0
		goto g
	}
	m.StepsLeft = b - 1
	Fn2957(m, l3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = 11252440
g:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT == 0 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Q == 10 {
		goto q
	}
	S = n
	w = Q
r:
	switch w {
	case 0:
		T = 8464064
		goto h
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	aZ = Fn2802(m, w)
	a = m.M
	b = m.StepsLeft
	p = aZ
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430870, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn2955(m, f, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aD != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn2956(m, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 11252440
w:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	m.StepsLeft = b - 1
	i = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 0, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if i != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Y {
	case 0:
		goto z
	case 1, 2, 3, 5:
		goto A
	case 4:
		goto B
	case 6:
		goto C
	default:
	case 10:
		goto D
	}
	m.StepsLeft = b - 1
	Fn2955(m, f, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 0
	if g < D {
		goto E
	}
	E = g + 1
F:
	if uint32(C) < uint32(E) {
		goto G
	}
	if g < 0 {
		goto H
	}
	F = g
I:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+F+16))))
	G = aA<<2 + 11253904
J:
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = k
	g = k
	goto j
B:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ay
	goto d
K:
	m.StepsLeft = b - 1
	aw = Fn4350(m, f, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = aw
	goto d
D:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	f = au + 8
	goto y
f:
	if s&64 == 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8505325, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = an
	goto f
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 == 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn2956(m, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		s = r
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
C:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+43)) = uint8(Z)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = 0
	m.StepsLeft = b - 1
	ac = Fn4343(m, q+16, ab, e+44, z, 1, z, e+43)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 4 {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if ae == 1 {
		goto P
	}
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = ah
	goto j
a:
	m.StepsLeft = b
	return
P:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565367, e+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto Q
N:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
	goto O
L:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	goto M
k:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at != 5 {
		goto K
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		k = 0
		goto d
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto d
	}
	U = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), U)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto R
	}
	V = x
S:
	k = base.I32_trunc_sat_f64_u(V)
	goto d
R:
	V = base.F64_add(base.F64_ceil(x), U)
	goto S
E:
	E = D - g
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8512959, e+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 11253836
	goto J
H:
	F = g + C
	goto I
v:
	H = l1
	goto w
x:
	if i != c {
		goto T
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N - 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if O&65280 == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	goto c
T:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I&65280 == 0 {
		o = i
		goto l
	}
	if I&255 == 10 {
		goto V
	}
	t = i
W:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
	o = t
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(c))) = a2
	goto c
V:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = J + 8
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aI == 0 {
		o = K
		goto l
	}
	t = K
	goto W
U:
	a3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	m.StepsLeft = b - 1
	Fn4605(m, l)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn2956(m, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	w = aV
	goto r
h:
	p = T
	goto e
t:
	T = 8477836
	goto h
s:
	p = 8481809
	goto e
u:
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	p = aY + 16
	goto e
}
func Fn3501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, P, Q, R, S, T, U, V, aJ, aK, aL, aM, W, e, aN int32
	var aO, aP, j, aQ, g, X, aR, h, aS, Y, aT, Z, aU, aV, aa, v int32
	var aW, w, aX, aY, d, ab, ac, aZ, x, a0, a1, ad, ae, af, y, ag int32
	var ah, a2, n, a3, f, ai, a4, a5, o, p, a6, a7, z, a8, aj, A int32
	var B, C, ak, al, am, D, an, E, a9, F, G, ao, ba, ap, H, aq int32
	var q, r, bb, ar, bc, bd, as, I, at, J, s, be, bf, au, av, bg int32
	var i, aw, ax, ay, bh, K, az, bi, t, bj, aA, bk, bl, bm, bn, bo int32
	var bp, c, bq, br, aB, aC, aD, bs, L, aE, bt, u, bu, aF, bv, bw int32
	var k, aG, bx, by, N, O, bz, aH, bA, bB int32
	var bC, bD, bE int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch P - 8 {
	case 0:
		W = l
		goto f
	default:
		U = l
		V = P
	case 2:
		goto n
	}
o:
	if V == 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn2800(m, U, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bB + 28
f:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aO + aP&-2
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aQ {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= g {
		au = g
		goto g
	}
	if 0 < g {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g != -1 {
		goto s
	}
	F = n
t:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G+(ao|ba)<<2)))
	if ap == -1 {
		goto h
	}
	H = ap + G
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq == f {
		J = H
		goto i
	}
	q = H
	r = aq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bb != ao) != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != bc {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn6131(m, r+16, f+16, ar)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		J = q
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == -1 {
		goto h
	}
	I = as + G
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at != f {
		q = I
		r = at
		goto u
	}
	J = I
i:
	s = J
v:
	if s == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf - s - 2
	i = s
e:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw&65280 == 0 {
		t = i
		goto k
	}
	if aw&255 == 10 {
		goto w
	}
	K = i
x:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
	t = K
k:
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(aA))) = bC
	m.StepsLeft = b
	return l1 + 28
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 8
	S = Q + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if T == R {
		W = S
		goto f
	}
	U = S
	V = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto q
	}
c:
	m.StepsLeft = b
	return 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	m.StepsLeft = b - 1
	c = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, bm, 0, j, l0+bn)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+br {
		goto y
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if aH&65280 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	goto a
g:
	av = au + e
	bg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bg == 0 {
		goto b
	}
	i = av
	goto e
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g&2 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(X)))
		au = a2
		goto g
	}
	if g&8 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)+36))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Z = aT + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU != Y {
		goto A
	}
	aa = Z
B:
	v = aa << 4
	aW = *(*int32)(unsafe.Add(a, _consts[53]))
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(aW-w) < uint32(v) {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = w + v
	d = w
	ab = 2097928
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aZ
	x = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if x&1 != 0 {
		goto E
	}
	ad = x
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	ae = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if ae != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b
	return ah | 1
A:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aa = aV + Z
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn2920(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	d = aX
	ab = 2360072
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	ad = a1
	goto F
G:
	af = ae
	y = d + 56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ag = af - 1
	if ag != 0 {
		af = ag
		y = y + 16
		goto I
	}
	goto H
s:
	ai = -2 - g
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(a4*24) <= uint32(ai) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = a5 + ai
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == f {
		i = o
		goto e
	}
	if p == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != a7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != a8 {
		goto d
	}
	aj = 16
	A = 0
	if z == A {
		E = A
		goto l
	}
	B = p + aj
	C = f + aj
	ak = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto K
	}
	E = al - am
l:
	if E == 0 {
		i = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	F = a9
	goto t
K:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto J
	}
	E = A
	goto l
h:
	s = 0
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = ax + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bh == 0 {
		t = ay
		goto k
	}
	K = ay
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB&65280 == 0 {
		u = c
		goto m
	}
	if aB&255 == 10 {
		goto L
	}
	L = c
M:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
	u = L
m:
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(aF))) = bD
	goto a
L:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if bs == 0 {
		u = aD
		goto m
	}
	L = aD
	goto M
z:
	bE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, e, ac, c, Q, k, A, B, ad, ae, af, ag, ah, h, C, ai int32
	var aj, ak, al, f, am, an, ao, ap, R, D, aq, ar, d, as, at, au int32
	var av, E, F, aw, G, ax, ay, v, H, az, aA, S, aB, w, aC, aD int32
	var aE, r, aF, T, aG, l, aH, aI, aJ, aK, aL, U, aM, aN, aO, aP int32
	var i, s, aQ, aR, aS, aT, aU, n, j, V, aV, aW, o, aX, aY, g int32
	var I, J, aZ, x, W, t, a0, K, L, X, Y, p, y, a1, a2, Z int32
	var q, a3, a4, a5, a6, a7, u, a8, a9, ba, N, z, bb, bc, bd, aa int32
	var be, bf, bg, O, P int32
	var bh int64
	_ = aj
	ab = m.G0
	e = ab - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ac
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q - 7 {
	case 0:
		i = l0
		goto i
	default:
		h = l0
		C = Q
	case 3:
		goto s
	}
t:
	switch C - 6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if uint32(C) <= 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	o = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch aX - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	a5 = Fn2959(m, j, o, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch a5 - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aQ) < 2 {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn4449(m, s)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aT&64 != 0 {
		n = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aU - 1
	n = i
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ad == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ae = Fn2960(m, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
F:
	m.StepsLeft = b - 1
	ag = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
		n = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	if l1 == 0 {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 11252440
k:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	m.StepsLeft = b - 1
	d = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 11252440 {
		goto G
	}
	if d == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != 10 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC != 1 {
		r = d
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	m.StepsLeft = b - 1
	Fn4605(m, w)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	r = d
f:
	if r == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
g:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aj = Fn4082(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2939(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
I:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto J
j:
	if l2 != 1 {
		D = l1
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap == 1 {
		goto K
	}
	R = 0
L:
	D = l1 + R
	goto k
K:
	R = 16
	goto L
G:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	if E == 0 {
		goto l
	}
	if d == c {
		v = d
		H = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		v = c
		H = G
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ax + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = c
	H = ay
m:
	if H&255 == 8 {
		r = v
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA + S
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, e+S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = v
	goto f
w:
	m.StepsLeft = b - 1
	l = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aI != 2 {
		n = h
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	U = aL - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, l)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aN != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	m.StepsLeft = b - 1
	V = Fn4465(m, j, 11252440)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if V != 0 {
		P = V
		goto h
	}
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
o:
	if O != 0 {
		P = O
		goto h
	}
	goto E
p:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bb&4 == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bc) <= uint32(z) {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aa = bd + z<<4
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if be != 0 {
		P = aa
		goto h
	}
q:
	m.StepsLeft = b - 1
	bf = Fn4468(m, j, z)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	O = bf
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
C:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = ba
	goto r
e:
	m.StepsLeft = b - 1
	a8 = Fn4457(m, j, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	O = a8
	goto o
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a4 + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		u = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I <= 47 {
		goto M
	}
N:
	x = g + 16
	W = e + 44
	t = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	K = base.B2i32(a0 == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(x+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		q = t
		goto d
	}
	X = J - K
	Y = 10
	if base.B2i32(Y < X)|base.B2i32(X == Y)&base.B2i32(51 <= L) != 0 {
		q = t
		goto d
	}
	p = L - 48
	y = K + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = p
	if J == y {
		goto P
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	Z = (a2 - 48) & 255
	if 9 < uint32(Z) {
		q = t
		goto d
	}
	p = p*10 + Z
	y = y + 1
	goto O
z:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aY
	goto r
M:
	if I != 45 {
		u = g
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aZ-58)&255) < 246 {
		u = g
		goto e
	}
	goto N
Q:
	if q == 0 {
		u = g
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a3
	goto p
d:
	goto Q
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 45 {
		goto R
	}
	if p < 0 {
		q = t
		goto d
	}
S:
	q = 1
	goto d
R:
	if p-1 < 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0 - p
	goto S
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = a7
	goto e
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, d, av, c, aa, l, F, G, aw, ax, ay, az, aA, j, x, aB int32
	var aC, aD, aE, h, aF, aG, aH, aI, ab, H, aJ, aK, e, aL, aM, aN int32
	var aO, I, J, aP, K, aQ, aR, y, L, aS, aT, ac, aU, z, aV, aW int32
	var aX, t, aY, ad, aZ, a0, n, a1, a2, a3, a4, a5, ae, a6, a7, a8 int32
	var a9, k, u, ba, bb, bc, bd, be, o, g, af, bf, bg, p, bh, bi int32
	var i, N, O, bj, A, ag, v, bk, P, Q, ah, ai, q, B, bl, bm int32
	var aj, r, bn, bo, bp, bq, br, f, ak, bs, bt, R, S, bu, al, T int32
	var am, C, D, bv, an, bw, bx, ao, U, ap, V, W, by, bz, s, bA int32
	var bB, bC, aq, bD, ar, bE, as, at, E, bF, bG, X, bH, Y, bI, bJ int32
	var Z, w int32
	var bK int64
	_, _ = aC, bs
	au = m.G0
	d = au - 48
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + av
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aa - 7 {
	case 0:
		k = l0
		goto k
	default:
		j = l0
		x = aa
	case 3:
		goto w
	}
x:
	switch x - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if uint32(x) <= 2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto B
	}
	p = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bh - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	m.StepsLeft = b - 1
	bo = Fn2959(m, g, p, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	switch bo - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ba) < 2 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn4449(m, u)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bd&64 != 0 {
		o = k
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = be - 1
	o = k
	goto c
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if G == 7 {
		k = F
		goto k
	}
	if 2 < uint32(G) {
		j = F
		x = G
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aw == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ax = Fn2960(m, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
J:
	m.StepsLeft = b - 1
	az = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
		o = F
		goto c
	}
a:
	m.StepsLeft = b
	return
z:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
	if l1 == 0 {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 11252440
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	m.StepsLeft = b - 1
	e = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 2, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e == 11252440 {
		goto K
	}
	if e == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV != 1 {
		t = e
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	m.StepsLeft = b - 1
	Fn4605(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	t = e
g:
	if t == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
h:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = aY - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aC = Fn4082(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2939(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto N
l:
	if l2 != 1 {
		H = l1
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aI == 1 {
		goto O
	}
	ab = 0
P:
	H = l1 + ab
	goto m
O:
	ab = 16
	goto P
K:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if I == 0 {
		goto n
	}
	if e == c {
		y = e
		L = I
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if K&65280 == 0 {
		y = c
		L = K
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = c
	L = aR
o:
	if L&255 == 8 {
		t = y
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT + ac
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, d+ac)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = y
	goto g
A:
	if x == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	n = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if a2 != 2 {
		o = j
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		o = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, n)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l1 == 0 {
		goto p
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a7 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
Q:
	m.StepsLeft = b - 1
	Fn2957(m, l4)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto b
B:
	m.StepsLeft = b - 1
	af = Fn4465(m, g, 11252440)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if af != 0 {
		w = af
		goto e
	}
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
q:
	if Z != 0 {
		w = Z
		goto e
	}
	goto I
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bA&4 != 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = ar + (bE|s)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == -1 {
		goto U
	}
	E = at + ar
	bF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if s == bF {
		goto V
	}
r:
	as = E + 12
	goto T
f:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == 0 {
		goto W
	}
	R = ak
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(S+(bu|R)<<2)))
	if al == -1 {
		goto s
	}
	T = al + S
	am = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if am == f {
		V = T
		goto t
	}
	C = T
	D = am
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(bv != R) != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if an != bw {
		goto u
	}
	m.StepsLeft = b - 1
	bx = Fn6131(m, D+16, f+16, an)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		V = C
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ao == -1 {
		goto s
	}
	U = ao + S
	ap = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if ap != f {
		C = U
		D = ap
		goto Y
	}
	V = U
t:
	W = V
Z:
	if W != 0 {
		w = W
		goto e
	}
	m.StepsLeft = b - 1
	by = Fn2948(m, g, f)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Z = by
	goto q
F:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bn + 8
	goto C
E:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < N {
		f = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N <= 47 {
		goto aa
	}
ab:
	A = i + 16
	ag = d + 44
	v = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	P = base.B2i32(bk == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(A+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	ah = O - P
	ai = 10
	if base.B2i32(ai < ah)|base.B2i32(ah == ai)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	B = P + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = q
	if O == B {
		goto ad
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	aj = (bm - 48) & 255
	if 9 < uint32(aj) {
		r = v
		goto d
	}
	q = q*10 + aj
	B = B + 1
	goto ac
D:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bi
	goto i
aa:
	if N != 45 {
		f = i
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bj-58)&255) < 246 {
		f = i
		goto f
	}
	goto ab
ae:
	if r != 0 {
		goto i
	}
	f = i
	goto f
d:
	goto ae
ad:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bl == 45 {
		goto af
	}
	if q < 0 {
		r = v
		goto d
	}
ag:
	r = 1
	goto d
af:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0 - q
	goto ag
G:
	br = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = br
	goto i
H:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bq
	goto f
W:
	m.StepsLeft = b - 1
	bs = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = bt
	goto X
s:
	W = 0
	goto Z
j:
	m.StepsLeft = b - 1
	bI = Fn2946(m, g, Y)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Z = bI
	goto q
S:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bB) <= uint32(s) {
		Y = s
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = bC + s<<4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bD == 0 {
		Y = s
		goto j
	}
	w = aq
	goto e
ah:
	if X != 0 {
		w = X
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = bH
	goto j
v:
	goto ah
U:
	X = 0
	goto v
V:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bG == 0 {
		X = E
		goto v
	}
	goto r
	goto r
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, at, c, U, V, W, B, C, n, au, av, aw, ax, g, ay int32
	var az, aA, aB, X, D, aC, aD, e, aE, aF, aG, aH, E, F, aI, G int32
	var aJ, aK, t, H, aL, aM, Y, aN, u, aO, aP, aQ, o, aR, Z, aS int32
	var aT, aU, aa, aV, aW, aX, ab, aY, p, q, aZ, a0, a1, a2, a3, h int32
	var ac, a4, a5, j, a6, a7, i, I, J, a8, v, ad, r, a9, K, L int32
	var ae, af, k, w, ba, bb, ag, l, bc, bd, be, bf, bg, f, ah, bh int32
	var bi, N, O, bj, ai, P, aj, x, y, bk, ak, bl, bm, al, Q, am int32
	var R, S, an, z, bn, bo, bp, ao, bq, ap, br, aq, ar, A, bs, bt int32
	var T, s int32
	var bu int64
	_, _ = av, bh
	as = m.G0
	d = as - 48
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + at
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U - 7 {
	case 0:
		p = l0
		goto j
	default:
		C = l0
		n = U
	case 3:
		goto w
	}
x:
	switch n - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if 2 < uint32(n) {
		goto A
	}
	if n != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn2957(m, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	aa = aU
C:
	if aa != 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	if l1 == 0 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aW != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aZ) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn4449(m, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a2&64 != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a3 - 1
m:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if l1 == 0 {
		goto D
	}
	j = l1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch a6 - 4 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	m.StepsLeft = b - 1
	bd = Fn2958(m, h, j, d+32, l4)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	switch bd - 4 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
f:
	s = 11252440
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
A:
	ab = 0
	m.StepsLeft = b - 1
	Fn4551(m, ab, 8489875, ab)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if B == 7 {
		p = W
		goto j
	}
	if uint32(B) < 3 {
		goto k
	}
	C = W
	n = B
	goto x
z:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
	if l1 == 0 {
		goto n
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if az != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2956(m, l4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 11252440
o:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	m.StepsLeft = b - 1
	e = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, D, 5, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 11252440 {
		goto K
	}
	if e == 0 {
		goto p
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 10 {
		goto L
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if aO != 1 {
		o = e
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(e))) = bu
	m.StepsLeft = b - 1
	Fn4605(m, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = e
g:
	if o == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = o
h:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aR - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	av = Fn4082(m, l1, 5, l4)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2939(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto N
	}
a:
	m.StepsLeft = b
	return
n:
	if l2 != 1 {
		D = l1
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aB == 1 {
		goto O
	}
	X = 0
P:
	D = l1 + X
	goto o
O:
	X = 16
	goto P
K:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if E == 0 {
		goto p
	}
	if e == c {
		t = e
		H = E
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		t = c
		H = G
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	t = c
	H = aK
q:
	if H&255 == 8 {
		o = t
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM + Y
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409965, d+Y)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = t
	goto g
B:
	aa = n
	goto C
D:
	m.StepsLeft = b - 1
	ac = Fn4465(m, h, 11252440)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto e
	}
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bn&4 != 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = ap + (br|z)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto S
	}
	A = ar + ap
	bs = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if z == bs {
		goto T
	}
r:
	aq = A + 12
	goto R
d:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah == 0 {
		goto U
	}
	N = ah
V:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O+(bj|N)<<2)))
	if ai == -1 {
		goto s
	}
	P = ai + O
	aj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aj == f {
		R = P
		goto t
	}
	x = P
	y = aj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bk != N) != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ak != bl {
		goto u
	}
	m.StepsLeft = b - 1
	bm = Fn6131(m, y+16, f+16, ak)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		R = x
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if al == -1 {
		goto s
	}
	Q = al + O
	am = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if am != f {
		x = Q
		y = am
		goto W
	}
	R = Q
t:
	S = R
X:
	if S != 0 {
		goto Y
	}
	an = 11252440
Z:
	s = an
	goto e
H:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	j = bc + 8
	goto E
G:
	i = *(*int32)(unsafe.Add(a, uint32(j)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < I {
		f = i
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I <= 47 {
		goto aa
	}
ab:
	v = i + 16
	ad = d + 44
	r = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = base.B2i32(a9 == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(v+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		l = r
		goto c
	}
	ae = J - K
	af = 10
	if base.B2i32(af < ae)|base.B2i32(ae == af)&base.B2i32(51 <= L) != 0 {
		l = r
		goto c
	}
	k = L - 48
	w = K + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	if J == w {
		goto ad
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	ag = (bb - 48) & 255
	if 9 < uint32(ag) {
		l = r
		goto c
	}
	k = k*10 + ag
	w = w + 1
	goto ac
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	goto i
aa:
	if I != 45 {
		f = i
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((a8-58)&255) < 246 {
		f = i
		goto d
	}
	goto ab
ae:
	if l != 0 {
		goto i
	}
	f = i
	goto d
c:
	goto ae
ad:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ba == 45 {
		goto af
	}
	if k < 0 {
		l = r
		goto c
	}
ag:
	l = 1
	goto c
af:
	if k-1 < 0 {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - k
	goto ag
I:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bg
	goto i
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bf
	goto d
U:
	m.StepsLeft = b - 1
	bh = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = bi
	goto V
s:
	S = 0
	goto X
Y:
	an = S
	goto Z
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bo) <= uint32(z) {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ao = bp + z<<4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bq == 0 {
		goto f
	}
	s = ao
	goto e
ah:
	if T != 0 {
		s = T
		goto e
	}
	goto f
v:
	goto ah
S:
	T = 0
	goto v
T:
	bt = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bt == 0 {
		T = A
		goto v
	}
	goto r
	goto r
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aG, U, q, i, B, C, V, W, aH, r, aI, j, c, aJ, X int32
	var Y, h, aK, D, aL, aM, Z, aN, l, e, aO, aa, aP, ab, aQ, aR int32
	var aS, aT, f, aU, aV, aW, aX, ac, aY, E, aZ, a0, ad, a1, a2, a3 int32
	var ae, a4, a5, a6, af, a7, a8, a9, s, ba, t, bb, bc, ag, bd, ah int32
	var be, ai, F, bf, bg, aj, bh, ak, n, bi, al, am, an, bj, ao, u int32
	var ap, bk, bl, bm, bn, bo, d, aq, ar, bp, bq, G, H, br, as, I int32
	var at, v, w, bs, au, bt, bu, av, J, aw, K, L, x, bv, bw, bx int32
	var ax, by, bz, bA, ay, bB, o, az, N, bC, bD, aA, O, aB, bE, y int32
	var P, bF, Q, k, R, bG, aC, bH, aD, aE, aF, S, bI, p, T, bJ int32
	var z, g int32
	_ = bp
	A = 0
	aG = m.G0
	U = 16
	q = aG - U
	m.G0 = q
	i = l0 + U
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto p
	}
	V = C - 1
	W = V + i
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aH != 58 {
		C = V
		goto o
	}
	r = W
q:
	if uint32(r) <= uint32(i) {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if aI != 58 {
		goto c
	}
	j = r + (i ^ -1)
	m.StepsLeft = b - 1
	c = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	X = c + 16
	if j != 0 {
		goto r
	}
s:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(j+X))) = uint8(Y)
	m.StepsLeft = b - 1
	h = Fn4125(m, c, Y, 512)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	l = B - j - 2
	m.StepsLeft = b - 1
	e = Fn4609(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aa = e + 16
	if l != 0 {
		goto u
	}
v:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aa))) = uint8(aP)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if ab != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aS = Fn2578(m, h, e, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = aS
x:
	if f == 0 {
		goto y
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a2&64 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
d:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&64 != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&16 == 0 {
		goto z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai != 2 {
		Q = ai
		k = f
		R = h
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if F&1 != 0 {
		goto A
	}
	aj = F
B:
	if aj == 0 {
		O = f
		aB = h
		goto g
	}
	y = f
	P = h
h:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = bF
	k = y
	R = P
f:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aC = l1 + bG + 3
	if Q != 1 {
		goto C
	}
	aF = aC
D:
	S = aF << 4
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(bI-p) < uint32(S) {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = p + S
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 33554432
	z = p
F:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	g = z
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return g
g:
	m.StepsLeft = b - 1
	Fn2975(m, O)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	y = O
	P = aB
	goto h
c:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh == 92 {
		goto G
	}
	m.StepsLeft = b - 1
	bn = Fn4417(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = bn
H:
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto I
	}
	G = ar
J:
	H = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H+(br|G)<<2)))
	if as == -1 {
		goto i
	}
	I = as + H
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at == d {
		K = I
		goto j
	}
	v = I
	w = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bs != G) != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != bt {
		goto k
	}
	m.StepsLeft = b - 1
	bu = Fn6131(m, w+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		K = v
		goto j
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if av == -1 {
		goto i
	}
	J = av + H
	aw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aw != d {
		v = J
		w = aw
		goto K
	}
	K = J
j:
	L = K
L:
	if L == 0 {
		goto M
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bz&64 != 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az != 2 {
		Q = az
		k = o
		R = A
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if N&1 != 0 {
		goto N
	}
	aA = N
O:
	if aA != 0 {
		y = o
		P = A
		goto h
	}
	O = o
	aB = A
	goto g
p:
	r = 0
	goto q
a:
	m.StepsLeft = b
	return 0
r:
	base.MemoryCopy(m, X, i, j)
	goto s
t:
	D = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		g = D
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		g = D
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = D
	goto b
u:
	base.MemoryCopy(m, aa, j+i+2, l)
	goto v
w:
	m.StepsLeft = b - 1
	aQ = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = aQ
	goto x
y:
	aU = *(*int32)(unsafe.Add(a, _consts[15]))
	if aU == 0 {
		goto P
	}
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	E = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		g = E
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		g = E
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = E
	goto b
P:
	m.StepsLeft = b - 1
	Fn2950(m, h, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto Q
z:
	m.StepsLeft = b - 1
	Fn2951(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if ba&4 == s {
		g = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bb&64 != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = bc - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
n:
	if f == 11253396 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = s
	goto b
R:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ah
	*(*int32)(unsafe.Add(a, _consts[58])) = ah
	g = s
	goto b
A:
	bf = *(*int32)(unsafe.Add(a, _consts[49]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+F)))
	aj = bg
	goto B
G:
	ak = B - 1
	m.StepsLeft = b - 1
	n = Fn4609(m, ak&-8+24)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	am = n + 16
	an = l0 + 17
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = bj - 1
	u = al
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = an + u
	if !(uint32(ap) < uint32(an+ao)) {
		bm = 0
		*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(bm)
		d = n
		goto H
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(am+u))) = uint8(bl)
	u = u + 1
	goto S
I:
	m.StepsLeft = b - 1
	bp = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bq
	goto J
i:
	L = 0
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	x = 0
	m.StepsLeft = b - 1
	Fn4551(m, x, 8563291, q)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bw&64 != 0 {
		g = x
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = bx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		g = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = x
	goto b
N:
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+N)))
	aA = bD
	goto O
C:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aD) < uint32(l1) {
		goto T
	}
	aE = l1
U:
	aF = bH + aC - aE
	goto D
T:
	aE = aD
	goto U
E:
	m.StepsLeft = b - 1
	T = Fn2920(m, S)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 33816576
	z = T
	goto F
}
func Fn3753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, f, c, d, aw, r, ax, s, ay, az, D, E, F, aA, aB, t int32
	var G, aC, aD, H, aE, aF, aG, I, J, g, aH, u, l, h, aI, aJ int32
	var K, aK, aL, L, v, N, aM, O, i, P, Q, R, S, T, U, V int32
	var W, X, aN, aO, Y, w, Z, aa, x, aP, aQ, ab, aR, y, aS, n int32
	var aT, aU, ac, aV, ad, aW, ae, aX, aY, aZ, a0, j, z, a1, o, a2 int32
	var a3, af, a4, ag, a5, ah, a6, a7, a8, a9, ba, bb, ai, bc, bd, be int32
	var p, aj, k, ak, bf, al, bg, am, bh, bi, an, A, bj, bk, bl, ao int32
	var B, bm, bn, bo, bp, bq, e, br, ap, bs, aq, bt, ar, bu, as, at int32
	var bv, bw, C, bx, au, q int32
	var by int64
	_ = bl
	av = m.G0
	f = av - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 0 {
		goto l
	}
	s = 536870912
m:
	if r&(s|2048) == 0 {
		goto f
	}
	if r&2048 != 0 {
		goto n
	}
	D = r
o:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	F = 0
	if E|base.B2i32(D&s == F) == F {
		goto p
	}
	t = E
q:
	if t == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 != 0 {
		goto r
	}
	H = G
s:
	if H&255 != 0 {
		p = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	p = f
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj != 0 {
		goto t
	}
u:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A&134479872 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp != 0 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bq == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = br - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == 26 {
		goto x
	}
	as = e
	at = aq
y:
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, as)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	bw = *(*int32)(unsafe.Add(a, _consts[15]))
	if bw != 0 {
		goto z
	}
	q = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return q
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aE == 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ != 0 {
		goto B
	}
	j = f
C:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if a1&260 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if o == 0 {
		goto d
	}
	if o&1 != 0 {
		goto D
	}
	af = o
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a4 == 1 {
		goto F
	}
	ag = 11164416
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = af + a5<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 == 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn284(m, c, ah)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, c, j)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[59]))
	if ba == c {
		goto H
	}
I:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bd == 1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	p = j
	goto g
l:
	s = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn2940(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		az = *(*int32)(unsafe.Add(a, uint32(d)+4))
		D = az
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn2942(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	t = aB
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	H = aD
	goto s
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF != 0 {
		goto L
	}
	I = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	J = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aH) < uint32(g) {
		goto N
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aO&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + g*28
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(g) < uint32(Y) {
		goto O
	}
P:
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x&1 != 0 {
		goto Q
	}
	ab = x
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if aS&260 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if n == 0 {
		goto e
	}
	if n&1 != 0 {
		goto S
	}
	ac = n
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aV == 1 {
		goto U
	}
	ad = 11164416
V:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ac + aW<<2
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn284(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	q = aR | 1
	goto c
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aG
	goto M
N:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aI&1 == 0 {
		goto W
	}
X:
	K = u << 4
	aK = *(*int32)(unsafe.Add(a, uint32(l)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+56))
	L = aK + aL
	if h == L {
		goto Y
	}
	i = c + K
	P = 0
	Q = h - u
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = i + (L-h)<<4
	S = 40
	T = i + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(R+S))) = U
	V = 32
	by = *(*int64)(unsafe.Add(a, uint32(i+V)))
	*(*int64)(unsafe.Add(a, uint32(R+V))) = by
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	W = P | U
	X = Q + 1
	if X != 0 {
		i = i - 16
		P = W
		Q = X
		goto Z
	}
	if W&65280 == 0 {
		goto j
	}
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN | 524288
j:
	goto i
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + h*28
	goto X
Y:
	v = c + K + 41
	N = h - u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aM != 0 {
		goto aa
	}
	O = N + 1
	if O != 0 {
		v = v - 16
		N = O
		goto ab
	}
	goto j
O:
	w = g<<4 + c + 56
	Z = g - Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aa = Z + 1
	if aa != 0 {
		w = w + 16
		Z = aa
		goto ac
	}
	goto P
Q:
	aP = *(*int32)(unsafe.Add(a, _consts[49]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+x)))
	ab = aQ
	goto R
S:
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+n)))
	ac = aU
	goto T
U:
	ad = 11164420
	goto V
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + a0
	goto C
D:
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+o)))
	af = a3
	goto E
F:
	ag = 11164420
	goto G
H:
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if bb != 0 {
		goto ad
	}
	ai = j
ae:
	m.StepsLeft = b - 1
	Fn288(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto I
ad:
	ai = 0
	goto ae
J:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
t:
	k = c + 48
	ak = aj
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if bf == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bg - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
k:
	an = ak - 1
	if an != 0 {
		k = k + 16
		ak = an
		goto af
	}
	goto u
v:
	if A&134217728 != 0 {
		goto ag
	}
ah:
	if A&262144 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	goto h
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto ah
ai:
	bl = 11252752
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	B = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, _consts[54])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = bn
	*(*int32)(unsafe.Add(a, _consts[55])) = B
	m.StepsLeft = b - 1
	Fn4610(m, ao)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
w:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bt&2 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	at = bu
	goto y
z:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if bx == 149 {
		q = C
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = C
	au = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	q = au
	goto c
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, h, f, X, Y, d, Z, aa, ab, u, ac, v, ad, j, ae, w int32
	var af, x, ag, ah, c, i, y, ai, aj, ak, k, al, z, am, A, an int32
	var ao, ap, B, aq, ar, as, at, au, av, C, aw, g, D, E, F, l int32
	var ax, ay, az, n, G, aA, aB, aC, aD, aE, o, aF, aG, p, H, aH int32
	var e, aI, aJ, q, aK, I, aL, J, aM, aN, K, L, aO, aP, aQ, aR int32
	var N, aS, O, aT, aU, aV, P, aW, aX, aY, aZ, a0, a1, Q, a2, a3 int32
	var r, a4, R, a5, S, a6, a7, a8, a9, ba, bb, bc, T, bd, be, s int32
	var bf, U, bg, V, bh, bi, bj, bk, bl, t int32
	var bm int64
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if X&2 == 0 {
		goto m
	}
	T = 0
	m.StepsLeft = b - 1
	Fn4551(m, T, 8438557, T)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if bf == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bg - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
d:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj&6 == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = bl
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + Y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch Z - 7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
r:
	Q = 0
	m.StepsLeft = b - 1
	Fn4551(m, Q, 8423900, Q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a4 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8&6 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = 0
	goto b
c:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 1
	goto e
u:
	m.StepsLeft = b - 1
	Fn2644(m, f, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a1 + 8
	goto n
p:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if y == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	if ai == i {
		goto v
	}
	m.StepsLeft = b - 1
	e = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aK == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aL - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	if K != 0 {
		goto w
	}
	L = e
x:
	if L == 0 {
		goto y
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = N
	aS = *(*int32)(unsafe.Add(a, uint32(e)+64))
	O = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if O == N {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[15]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aV - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ&6 == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	goto b
o:
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = bm
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ab != 0 {
		goto A
	}
B:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
	goto B
a:
	m.StepsLeft = b
	return 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if al == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ap == 0 {
		goto C
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if au == 0 {
		goto D
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aG
	H = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if H&65280 == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
k:
	t = l1 + 28
	goto e
C:
	B = 0
	m.StepsLeft = b - 1
	Fn4551(m, B, 8477891, B)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if av == 0 {
		n = c
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if C == 0 {
		goto E
	}
	l = C
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ax != 0 {
		n = l
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
l:
	if n != f {
		goto u
	}
	G = 0
	m.StepsLeft = b - 1
	Fn4551(m, G, 8449952, G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC&6 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	goto b
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = aw
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if D != 0 {
		g = D
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if E != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	l = g
	goto F
H:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = F
	goto I
w:
	L = 0
	goto x
y:
	if K == 0 {
		goto J
	}
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ&6 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 0
	goto b
J:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8438233, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto K
h:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
z:
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
	goto t
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, b, r, p, B, n, s, e, C, D, t, f, aa, E, F int32
	var ab, ac, ad, ae, o, af, G, H, u, v, I, ag, J, ah, ai, w int32
	var K, L, h, d, g, i, q, N, k, aj, ak, x, al, am, an, ao int32
	var ap, aq, ar, as, at, l, O, P, Q, R, S, T, au, U, av, aw int32
	var ax, V, W, y, X, z, Y, ay, A, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int64
	_, _ = ab, ah
	j = 0
	Z = m.G0
	b = Z - 224
	m.G0 = b
	r = j
	p = j
	B = -1
	n = j
	s = j
	e = j
	C = j
	D = j
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B != 1 {
		goto g
	}
	h = r
	d = p
	g = n
	i = s
	q = C
	N = D
h:
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	x = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn2437(m, d)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4607(m, d)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4536(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 224
	m.StepsLeft = c
	return S
a:
	ax = int32(m.ExcTag)
	aH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = c
	return 0
b:
	goto j
d:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if T&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	U = au - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	if T&128 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	av = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(av)
	m.StepsLeft = c - 1
	Fn4610(m, l)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn2442(m, d)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn2437(m, d)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4607(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = h
	O = d
	P = g
	Q = i
	R = q
	S = 0
	goto d
n:
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4337(m, b+184)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
g:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(t)
	m.StepsLeft = c - 1
	f = Fn4609(m, l1&-8+24)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	E = f + 16
	if l1 != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(F)
	ab = 11252156
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = c - 1
	o = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, 8461200, 2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ac
	if o == 0 {
		l = f
		O = o
		P = n
		Q = f
		R = t
		S = -1
		goto d
	}
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(G)
	H = 11252760
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	if u == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto t
	}
u:
	H = u + 32
	goto r
p:
	base.MemoryCopy(m, E, l0, l1)
	goto q
v:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	ah = 11252696
	ai = *(*int32)(unsafe.Add(a, _consts[62]))
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[62])) = w
	K = b + 12
	L = 0
	if 0|base.B2i32(K == L) == L {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto v
e:
	goto x
s:
	J = 0
	goto e
t:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I|base.B2i32(ag != 1) != 0 {
		J = I
		goto e
	}
	goto u
y:
	h = f
	d = o
	g = ai
	i = f
	q = t
	N = 0
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	goto y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	k = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn2987(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ak != 0 {
		goto n
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, 8)) = 1
	goto c
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, 8)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, 0)) = aG
	goto c
m:
	m.StepsLeft = c - 1
	Fn6156(m, l)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	V = int32(aH)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 12
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(Y == z)|base.B2i32(X == z) == z {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if A != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn5958(m, y, W)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == X {
		goto C
	}
	A = 0
D:
	goto A
C:
	A = Y
	goto D
B:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	r = aC
	p = aD
	B = A
	n = aE
	s = aB
	e = aA
	C = az
	D = W
	goto f
}
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, g, h, i, s, G, H, I, c, J, K, d, t, u, L int32
	var e, j, v, k, l, n, o, w, N, O, P, Q, x, R, S, T int32
	var U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, A, p, q, r, B, aj, ak, al, am, f, an, C int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, D float64
	var aA, aB int64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = E | F<<4&240
	switch g - 68 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch g - 84 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if g != 119 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4363(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(D, base.F64_convert_i32_s(C))
	m.StepsLeft = b
	return 0
j:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = H
	D = ar
	goto e
i:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = G
	D = aq
	goto e
k:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ap, ao)
	m.StepsLeft = b
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = i + h
	if base.B2i32(h < 0) == base.B2i32(s < i) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = s
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(i), base.F64_convert_i32_s(h))
	m.StepsLeft = b
	return 0
l:
	I = m.G0
	c = I - 32
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 10 {
		goto m
	}
	d = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 10 {
		goto o
	}
	e = l2
	j = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = (v<<4 | j) & 255
	switch k - 68 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch k - 84 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if k != 119 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4363(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = K + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	j = L
	goto p
s:
	av = *(*float64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, base.F64_convert_i32_s(O))
	goto b
r:
	au = *(*float64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(au, base.F64_convert_i32_s(N))
	goto b
t:
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(at, as)
	goto b
q:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	w = o + n
	if base.B2i32(n < l) == base.B2i32(w < o) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
	f = l
	goto c
u:
	if v != 8 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X&254 == 4 {
		goto v
	}
	m.StepsLeft = b - 1
	Z = Fn4364(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto w
	}
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ab&254 == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	ad = Fn4364(m, e, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != -1 {
		goto g
	}
w:
	m.StepsLeft = b - 1
	Fn4365(m, 8558109, d, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = -1
	if l0 == d {
		f = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = z
	goto c
f:
	if j&255 != 8 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	y = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if y == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	V = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	if l0 == d {
		goto z
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = ah | ai<<4&240
	switch A - 68 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch A - 84 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn4363(m, l0, c+16, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	goto x
y:
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	goto g
z:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	az = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(az, base.F64_convert_i32_s(ak))
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ay = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ay, base.F64_convert_i32_s(aj))
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aw = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ax = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aw, ax)
	goto b
B:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = r + q
	if base.B2i32(q < p) == base.B2i32(B < r) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	f = p
	goto c
}
func Fn4602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, f, w, x, p, ar, as, i, g, j, l, h, at, q, I, k int32
	var r, n, J, K, au, s, L, N, o, av, O, P, Q, R, aw, t int32
	var S, y, ax, ay, az, aA, aB, aC, aD, T, aE, aF, aG, U, aH, V int32
	var aI, z, W, X, d, Y, Z, aa, aJ, ab, ac, aK, aL, aM, ad, aN int32
	var aO, aP, aQ, c, e, u, ae, aR, af, aS, aT, aU, aV, aW, ag, aX int32
	var aY, ah, ai, aj, ak, v, A, B, al, am, aZ, an, C, D, ao, E int32
	var F, G, ap, aq, a0, a1, a2, a3 int32
	_ = av
	H = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	f = H
	w = H
	x = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(p) < uint32(l1) {
		t = w
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+352))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = ar
	g = 0
	j = -1
	l = f + 356
	h = 512
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -1 {
		goto j
	}
	q = base.I32_ctz(i ^ -1)
	I = q + g
	k = 0
	r = l
	n = (i + 1) & i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto l
	}
	N = base.I32_ctz(n)
	o = N - q + k
	if uint32(l1) <= uint32(o) {
		goto m
	}
	Q = j
	R = h
n:
	i = n - 1 | n
	g = k + g
	j = Q
	l = r
	h = R
	goto d
b:
	if base.B2i32(uint32(x) < 3)|base.B2i32(7 < uint32(l1)) != 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aR != c {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aS != c {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aY
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah - l1
	ai = c + 352
	if l1 == 1 {
		goto s
	}
	aj = e & 31
	ak = 5
	v = int32(uint32(e) >> (uint(ak) % 32))
	A = l1 + e - 1
	B = int32(uint32(A) >> (uint(ak) % 32))
	if v != B {
		goto t
	}
	E = -1
	F = v
	G = E << (uint(aj) % 32) & int32(uint32(E)>>(uint(A^E)%32))
e:
	ap = 2
	aq = ai + F<<(uint(ap)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 | G
	*(*int32)(unsafe.Add(a, uint32(c+e<<(uint(ap)%32))+416)) = l1 | 1073741824
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a1 == e {
		goto u
	}
v:
	m.StepsLeft = b
	return c + e<<12
f:
	c = f
	e = j
	u = p
	goto b
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn4571(m, l0, 8559372, aP, l1<<12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn4571(m, l0, 8559299, aN, l1<<12)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == S {
		goto h
	}
	f = S
	w = t
	x = x + 1
	goto i
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	t = aw
	goto c
j:
	if g != 480 {
		at = *(*int32)(unsafe.Add(a, uint32(l)))
		i = at
		g = g + 32
		l = l + 4
		goto d
	}
	if 0 < j {
		goto f
	}
	t = w
	goto c
l:
	J = k + g
	if J-480 != 0 {
		goto y
	}
	K = 0
z:
	if K != 0 {
		goto A
	}
	s = g + q
	L = 512 - s
	if base.B2i32(uint32(L) < uint32(l1))|base.B2i32(uint32(h) <= uint32(L)) == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	if j <= 0 {
		goto x
	}
	goto f
y:
	K = base.B2i32(uint32(J+32) < uint32(as))
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	k = k + 32
	r = r + 4
	n = au
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1 + s
	c = f
	e = s
	u = p
	goto b
m:
	if N-(l1+q)+k == 0 {
		c = f
		e = I
		u = p
		goto b
	}
	av = base.B2i32(uint32(o) < uint32(h))
	if uint32(o) < uint32(h) {
		goto C
	}
	O = h
D:
	if uint32(o) < uint32(h) {
		goto E
	}
	P = j
F:
	Q = P
	R = O
	goto n
C:
	O = o
	goto D
E:
	P = I
	goto F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if y != 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 2097151 < uint32(az-aA) {
		goto H
	}
	m.StepsLeft = b - 1
	aB = Fn4567(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aD == 0 {
		goto w
	}
H:
	m.StepsLeft = b - 1
	T = Fn4603(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T == 0 {
		goto I
	}
	V = T
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	z = aI + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(z) < uint32(W) {
		goto K
	}
	X = z
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = X
	d = V
M:
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aa = Z + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aJ <= Z {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967807
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = 1073741825
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + ad
	c = d
	e = Y
	u = 511
	goto b
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ax - 1
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ay
	d = y
	goto M
a:
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b - 1
	aF = Fn4567(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn4603(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
	V = U
	goto J
K:
	X = W
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aa
	goto O
q:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ah = u
	goto r
s:
	F = int32(uint32(e) >> 5)
	G = int32(1) << (uint(e) % 32)
	goto e
t:
	al = v << 2
	am = ai + al
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	an = -1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(aZ) | int64(an<<(uint(aj)%32)))
	C = c + al + 356
	D = v ^ an + B
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		ao = -1
		F = B
		G = int32(uint32(ao) >> (uint(A^ao) % 32))
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	C = C + 4
	D = D - 1
	goto P
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + e
	goto v
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aZ, c, e, k, X, l, a0, n, a1, Y, a2, Z, aa, ab, a3 int32
	var a4, d, o, ac, p, a5, q, a6, ad, a7, ae, af, ag, ah, a8, a9 int32
	var ba, ai, r, aj, f, s, ak, al, bb, t, bc, bd, g, am, u, an int32
	var ao, be, v, h, w, ap, x, bf, y, bg, aq, bh, ar, as, at, bi int32
	var z, bj, A, bk, B, bl, bm, C, au, bn, bo, D, av, aw, bp, bq int32
	var E, ax, F, br, G, bs, ay, bt, az, aA, aB, aC, bu, bv, bw, H int32
	var bx, I, by, J, bz, bA, K, aD, bB, bC, aE, bD, aF, bE, aG, i int32
	var L, aH, N, bF, O, bG, aI, bH, aJ, aK, aL, aM, bI, P, aN, Q int32
	var bJ, R, bK, aO, bL, aP, aQ, aR, bM, bN, bO, aS, j, S, aT, T int32
	var bP, U, bQ, aU, bR, aV, aW, aX, aY, bS, V int32
	var bT float64
	_ = a4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(W) <= 6 {
		goto d
	}
	aE = -1
	if W != 8 {
		V = aE
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+19)))
	if bE&16 == 0 {
		V = aE
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	i = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto e
	}
	O = i
f:
	m.StepsLeft = b - 1
	Fn4634(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = O
	aK = bH
	aL = aI
g:
	if i != 0 {
		goto h
	}
i:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = aJ
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aN + 2
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(bJ) {
		aP = P
		aQ = Q
		aR = aN
		goto k
	}
	R = Q
l:
	m.StepsLeft = b - 1
	Fn4634(m, l0, R)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = aO
	aQ = R
	aR = bL
k:
	bM = 14906
	*(*uint16)(unsafe.Add(a, uint32(aP+aR)+16)) = uint16(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aQ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	j = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto m
	}
	U = j
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, U)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = U
	aW = aU
	aX = bR
o:
	if j != 0 {
		goto p
	}
q:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = aV
r:
	V = 0
c:
	m.StepsLeft = b
	return V
d:
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch e - 2 {
	case 0, 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = X + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(a0) {
		Z = k
		aa = X
		ab = l
		goto x
	}
	n = l
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = Y
	aa = a2
	ab = n
x:
	*(*int32)(unsafe.Add(a, uint32(Z+aa)+16)) = 1280070990
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ab
b:
	m.G0 = c + 32
	goto r
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bj + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(bk) {
		C = A
		au = z
		goto A
	}
	B = A
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = B
	au = bm
A:
	bn = 39
	*(*uint8)(unsafe.Add(a, uint32(C+au+15))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(l2) < uint32(av) {
		goto C
	}
	aw = av
D:
	m.StepsLeft = b - 1
	Fn4635(m, l0, D+16, aw)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(l2) < uint32(bq) {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bx + 1
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(by) {
		K = I
		aD = H
		goto H
	}
	J = I
I:
	m.StepsLeft = b - 1
	Fn4634(m, l0, J)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	aD = bA
H:
	bB = 39
	*(*uint8)(unsafe.Add(a, uint32(K+aD+15))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = K
	goto b
t:
	ai = c + 31
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < 0 {
		goto J
	}
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bd)
	g = r
	am = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = am - 1
	an = 10
	ao = base.I32_div_u_s(g, an)
	be = g - ao*an | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(be)
	if 9 < uint32(g) {
		g = ao
		am = u
		goto K
	}
	v = u
L:
	h = ai - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto M
	}
	y = h
N:
	m.StepsLeft = b - 1
	Fn4634(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = bh
	as = y
	at = aq
O:
	if h != 0 {
		goto P
	}
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = as
	goto b
u:
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	Fn4636(m, l0, bT, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
s:
	a4 = base.B2i32(e == 3)
	if e == 3 {
		goto R
	}
	d = 5
S:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto T
	}
	q = d
U:
	m.StepsLeft = b - 1
	Fn4634(m, l0, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad
	af = q
	ag = a7
V:
	if d != 0 {
		goto W
	}
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = af
	goto b
w:
	n = 4
	goto y
a:
	m.StepsLeft = b
	return 0
R:
	d = 4
	goto S
T:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ac + d
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(a5) {
		ae = o
		af = p
		ag = ac
		goto V
	}
	q = p
	goto U
W:
	if e == 3 {
		goto Y
	}
	ah = 8481809
Z:
	base.MemoryCopy(m, ae+ag+16, ah, d)
	goto X
Y:
	ah = 8477836
	goto Z
J:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aj)
	f = aj - r
	s = c + 30
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 10
	al = base.I32_div_u_s(f, ak)
	bb = f - al*ak | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bb)
	t = s - 1
	if 9 < uint32(f) {
		f = al
		s = t
		goto aa
	}
	bc = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bc)
	v = t
	goto L
M:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ap + h
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bf) {
		ar = ap
		as = x
		at = w
		goto O
	}
	y = x
	goto N
P:
	base.MemoryCopy(m, ar+at+16, v, h)
	goto Q
z:
	B = 1
	goto B
C:
	aw = l2
	goto D
E:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto ab
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ax + 3
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(br) {
		az = ax
		aA = E
		aB = F
		goto ac
	}
	G = F
ad:
	m.StepsLeft = b - 1
	Fn4634(m, l0, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = bt
	aA = ay
	aB = G
ac:
	aC = az + aA
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(aC)+18)) = uint8(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(aC)+16)) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = aB
	goto F
ab:
	G = 3
	goto ad
G:
	J = 1
	goto I
e:
	aH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aH + i
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bF) {
		aJ = N
		aK = aH
		aL = L
		goto g
	}
	O = N
	goto f
h:
	aM = 16
	base.MemoryCopy(m, aK+aL+aM, aG+aM, i)
	goto i
j:
	R = 2
	goto l
m:
	aT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = aT + j
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) < uint32(bP) {
		aV = T
		aW = S
		aX = aT
		goto o
	}
	U = T
	goto n
p:
	aY = 16
	base.MemoryCopy(m, aW+aX+aY, aS+aY, j)
	goto q
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, V, C, d, W, q, X, Y, D, Z int32
	var aa, u, E, ab, F, ac, G, ad, h, ae, af, H, I, J, v, K int32
	var ag, e, t, w, g, ah, r, ai, aj, L, ak, N, al, x, O, am int32
	var P, an, Q, ao, i, ap, aq, ar, as, n, at, au, av, f, R, aw int32
	var o, S, p, ax, T, j, k, U int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		c = l
		goto e
	}
	l = l + 1
	goto i
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - V
	C = 0
	if base.B2i32(l2 == C)|base.B2i32(s == 42) == C {
		goto k
	}
	if s == 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
j:
	if s != 42 {
		goto l
	}
	B = 160
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
	goto a
l:
	B = 162
	goto m
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(R+128) < uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s == 42 {
		j = f
		k = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aw == f {
		goto o
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) != 0 {
		p = o
		goto f
	}
	o = o + 1
	goto p
q:
	f = e + 1
	goto d
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = W & 63
	if d&32 == 0 {
		goto r
	}
	if d&16 == 0 {
		goto s
	}
	if d&8 == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = ab & u
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	G = ac & u
	if d&4 == 0 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = ad&63 | (d<<30&1073741824 | q<<24 | G<<18 | F<<12 | E<<6)
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[69]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10226128+h&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[70]))))
	if H != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
r:
	h = d<<6&1984 | q
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = X&63 | (d<<12&61440 | q<<6)
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = 63
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = Y&D | (d<<18&1835008 | q<<12 | Z&D<<6)
	goto b
u:
	h = d<<24&50331648 | q<<18 | G<<12 | F<<6 | E
	goto b
v:
	I = h
	J = H
	v = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J & 255
	if base.B2i32(K == 13)|base.B2i32(I == 95) == 0 {
		goto x
	}
y:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto z
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ah & 63
	if g&32 == 0 {
		i = r | g<<6&1984
		goto c
	}
	if g&16 == 0 {
		goto A
	}
	if g&8 == 0 {
		goto B
	}
	N = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	Q = an & x
	if g&N == 0 {
		i = O | (g<<24&50331648 | r<<18 | P<<12 | Q<<6)
		goto c
	}
	U = 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	i = ao&63 | (g<<30&1073741824 | r<<24 | P<<18 | Q<<12 | O<<(uint(U)%32))
c:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[69]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8+10226128+i&127<<1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[70]))))
	I = i
	J = ar
	v = t
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[71])))
	if ag != 1 {
		f = v
		goto d
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = ai&63 | (g<<12&61440 | r<<6)
	goto c
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = aj&L | (g<<18&1835008 | r<<12 | ak&L<<6)
	goto c
g:
	n = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	if av&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	j = f
	k = 0
	goto a
f:
	if uint32(p) < uint32(l1) {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
E:
	T = 1
	j = p + T
	k = T
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == ax {
		goto E
	}
	goto h
	goto h
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aj, N, p, ak, O, q, r, o, k, P, x, y, s, al, Q, am int32
	var an, ao, ap, z, c, d, aq, A, e, ar, as, t, at, au, R, av int32
	var aw, B, S, ax, T, ay, U, az, V, f, g, W, h, aA, aB, u int32
	var aC, aD, X, aE, aF, C, Y, aG, Z, aH, aa, aI, ab, aJ, i, j int32
	var l, n, aK, aL, ac, aM, aN, D, ad, aO, E, F, v, aP, aQ, aR int32
	var G, aS, H, I, J, ae, af, ag, K, ah, L, w, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(l0) < uint32(aj) {
		goto i
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if ak&2 != 0 {
		ai = 0
		goto g
	}
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = O + p
	r = *(*int32)(unsafe.Add(a, uint32(N+92)))
	o = r - p
	k = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 != 0 {
		goto l
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if aO != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aS-k) < uint32(o) {
		goto d
	}
	H = 0
	if o == H {
		L = H
		goto h
	}
	I = q
	J = k
	ae = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == ag {
		goto o
	}
	L = af - ag
h:
	if L != 0 {
		goto c
	}
	w = k + o
e:
	ai = w - k
	goto g
i:
	N = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if p != -1 {
		goto k
	}
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if P&655360 == 0 {
		goto p
	}
	c = q
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+O) <= uint32(c) {
		w = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	A = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P&524288 != 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = e
	j = aJ
	l = A
	n = c + 1
a:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[69]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8+10226128+j&127<<1))))
	ac = aL * 12
	if i == j {
		c = n
		d = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[72])))
	if i == aM+j {
		c = n
		d = l
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[73]))))
	D = aN<<2 + 10188704
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(i) < uint32(ad) {
		goto c
	}
	if i != ad {
		D = D + 4
		goto r
	}
	c = n
	d = l
	goto f
p:
	x = q
	y = p - r
	s = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		w = k + o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(al) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q+am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ao))))
	if an != ap {
		goto c
	}
	z = 1
	x = x + z
	y = y + z
	s = s + z
	goto s
q:
	if uint32(e) < 192 {
		f = e
		g = A
		goto b
	}
	if e&32 == 0 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t = as & 63
	if e&16 == 0 {
		goto u
	}
	if e&8 == 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = 63
	S = aw & B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	T = ax & B
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	U = ay & B
	if e&4 == 0 {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = 6
	f = az&63 | (e<<30&1073741824 | t<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	g = d + V
b:
	W = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		i = f
		j = h
		l = g
		n = W
		goto a
	}
	if h&32 == 0 {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	u = aB & 63
	if h&16 == 0 {
		goto y
	}
	if h&8 == 0 {
		goto z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = 63
	Y = aF & C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = aG & C
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = aH & C
	if h&4 == 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ab = 6
	i = f
	j = aI&63 | (h<<30&1073741824 | u<<24 | aa<<18 | Z<<12 | Y<<(uint(ab)%32))
	l = g
	n = c + ab
	goto a
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = e<<6&1984 | ar&63
	g = d + 2
	goto b
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = at&63 | (e<<12&61440 | t<<6)
	g = d + 3
	goto b
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	R = 63
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = au&R | (e<<18&1835008 | t<<12 | av&R<<6)
	g = d + 4
	goto b
w:
	f = e<<24&50331648 | t<<18 | U<<12 | T<<6 | S
	g = d + 5
	goto b
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = f
	j = h<<6&1984 | aA&63
	l = g
	n = c + 2
	goto a
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aC&63 | (h<<12&61440 | u<<6)
	l = g
	n = c + 3
	goto a
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 63
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aD&X | (h<<18&1835008 | u<<12 | aE&X<<6)
	l = g
	n = c + 4
	goto a
A:
	i = f
	j = h<<24&50331648 | u<<18 | aa<<12 | Z<<6 | Y
	l = g
	n = c + 5
	goto a
m:
	E = q
	F = p - r
	v = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		w = k + o
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aP) <= uint32(v) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ != aR {
		goto c
	}
	G = 1
	E = E + G
	F = F + G
	v = v + G
	goto B
o:
	K = 1
	ah = ae - K
	if ah != 0 {
		I = I + K
		J = J + K
		ae = ah
		goto n
	}
	L = H
	goto h
}
func Fn4709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aF, c, d, Q, R, S, o, y, z, aG, aH, aI, aJ, T, U, A int32
	var B, V, aK, aL, W, X, i, C, D, p, aM, Y, Z, e, j, aN int32
	var aa, aO, aP, aQ, aR, q, aS, ab, E, ac, aT, aU, aV, aW, ad, ae int32
	var F, G, af, aX, aY, aZ, a0, ag, ah, r, H, a1, a2, a3, ai, aj int32
	var I, ak, al, a4, am, an, s, J, t, a5, ao, ap, f, k, a6, aq int32
	var a7, a8, a9, ba, u, bb, ar, K, bc, bd, as, at, L, be, bf, bg int32
	var v, bh, w, bi, au, x, bj, N, g, av, aw, ax, ay, O, az, aA int32
	var aB, P, aC, aD, bk, l, h, n, bl, aE, bm, bn int32
	_, _, _, _, _ = aV, aX, aZ, bc, be
	aF = m.G0
	c = aF - 16
	m.G0 = c
	d = l7 & 512
	Q = l7 & 256
	if l3 != 0 {
		goto i
	}
	if Q != 0 {
		goto j
	}
	am = 0
	if am < l5 {
		goto k
	}
	an = am
l:
	s = l2
	J = an
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J != 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	as = l4 - l5
	if uint32(as) <= uint32(l4) {
		goto o
	}
	at = 0
p:
	L = at
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	be = Fn4466(m, l0, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = L - 1
	goto q
b:
	if l6 != 0 {
		goto r
	}
s:
	m.G0 = c + 16
	m.StepsLeft = a
	return
i:
	if Q != 0 {
		goto t
	}
	W = 0
	if W < l5 {
		goto u
	}
	X = W
v:
	i = l2
	C = X
	D = l3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C != 0 {
		goto x
	}
	if d == 0 {
		goto b
	}
	ad = l4 - l5
	if uint32(ad) <= uint32(l4) {
		goto y
	}
	ae = 0
z:
	F = ae
	G = l3 + l5<<2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	af = *(*int32)(unsafe.Add(b, uint32(G)))
	if af != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	aZ = Fn4466(m, l0, c)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	F = F - 1
	G = G + 4
	goto A
t:
	R = 0
	if R < l5 {
		goto D
	}
	S = R
E:
	o = l2
	y = S
	z = l3
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != 0 {
		goto G
	}
	if d == 0 {
		goto b
	}
	T = l4 - l5
	if uint32(T) <= uint32(l4) {
		goto H
	}
	U = 0
I:
	A = U
	B = l3 + l5<<2
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto b
	}
	V = -1
	aK = *(*int32)(unsafe.Add(b, uint32(B)))
	m.StepsLeft = a - 1
	Fn4708(m, l0, 0, V, V, aK, 1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = A - 1
	B = B + 4
	goto J
D:
	S = l5
	goto E
G:
	aG = *(*int32)(unsafe.Add(b, uint32(o)))
	aH = *(*int32)(unsafe.Add(b, uint32(o+4)))
	aI = *(*int32)(unsafe.Add(b, uint32(z)))
	m.StepsLeft = a - 1
	Fn4708(m, l0, l1, aG, aH, aI, d)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		o = o + 8
		y = y - 1
		z = z + 4
		goto F
	}
a:
	m.StepsLeft = a
	return
H:
	U = T
	goto I
u:
	X = l5
	goto v
x:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	if p == -1 {
		goto K
	}
	Y = l1 + p
	Z = *(*int32)(unsafe.Add(b, uint32(i+4)))
	e = Z - p
	if 2 <= uint32(e) {
		goto L
	}
	if p == Z {
		goto M
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ<<2)+uint32(_consts[50])))
	q = aR
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(q)+4)))
	if aS&64 != 0 {
		goto N
	}
	ab = 262
O:
	E = ab
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = E
	ac = *(*int32)(unsafe.Add(b, uint32(D)))
	if ac != 0 {
		goto P
	}
Q:
	m.StepsLeft = a - 1
	aV = Fn4466(m, l0, c)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	i = i + 8
	C = C - 1
	D = D + 4
	goto w
K:
	if d != 0 {
		E = 1
		goto f
	}
	aM = *(*int32)(unsafe.Add(b, _consts[19]))
	*(*int32)(unsafe.Add(b, uint32(c))) = aM
	E = 6
	goto f
L:
	m.StepsLeft = a - 1
	j = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	aa = j + 16
	if e != 0 {
		goto R
	}
S:
	aO = 0
	*(*uint8)(unsafe.Add(b, uint32(e+aa))) = uint8(aO)
	q = j
	goto e
R:
	base.MemoryCopy(m, aa, Y, e)
	goto S
M:
	aP = *(*int32)(unsafe.Add(b, _consts[19]))
	q = aP
	goto e
N:
	ab = 6
	goto O
P:
	aT = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn4712(m, l0, ac, c, base.B2i32(aT == -1))
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto Q
y:
	ae = ad
	goto z
B:
	m.StepsLeft = a - 1
	aX = Fn4452(m, l0, af, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto C
j:
	ag = 0
	if ag < l5 {
		goto T
	}
	ah = ag
U:
	r = l2
	H = ah
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H != 0 {
		goto W
	}
	if d == 0 {
		goto b
	}
	ai = l4 - l5
	if uint32(ai) <= uint32(l4) {
		goto X
	}
	aj = 0
Y:
	I = aj
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto b
	}
	ak = 0
	al = -1
	m.StepsLeft = a - 1
	Fn4708(m, l0, ak, al, al, ak, 1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	I = I - 1
	goto Z
T:
	ah = l5
	goto U
W:
	a1 = *(*int32)(unsafe.Add(b, uint32(r)))
	a2 = *(*int32)(unsafe.Add(b, uint32(r+4)))
	m.StepsLeft = a - 1
	Fn4708(m, l0, l1, a1, a2, 0, d)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = r + 8
	H = H - 1
	goto V
X:
	aj = ai
	goto Y
k:
	an = l5
	goto l
n:
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t == -1 {
		goto aa
	}
	ao = l1 + t
	ap = *(*int32)(unsafe.Add(b, uint32(s+4)))
	f = ap - t
	if 2 <= uint32(f) {
		goto ab
	}
	if t == ap {
		goto ac
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	ba = *(*int32)(unsafe.Add(b, uint32(a9<<2)+uint32(_consts[50])))
	u = ba
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(u)+4)))
	if bb&64 != 0 {
		goto ad
	}
	ar = 262
ae:
	K = ar
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = K
	m.StepsLeft = a - 1
	bc = Fn4466(m, l0, c)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	s = s + 8
	J = J - 1
	goto m
aa:
	if d != 0 {
		K = 1
		goto h
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[19]))
	*(*int32)(unsafe.Add(b, uint32(c))) = a5
	K = 6
	goto h
ab:
	m.StepsLeft = a - 1
	k = Fn4609(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	aq = k + 16
	if f != 0 {
		goto af
	}
ag:
	a7 = 0
	*(*uint8)(unsafe.Add(b, uint32(f+aq))) = uint8(a7)
	u = k
	goto g
af:
	base.MemoryCopy(m, aq, ao, f)
	goto ag
ac:
	a8 = *(*int32)(unsafe.Add(b, _consts[19]))
	u = a8
	goto g
ad:
	ar = 6
	goto ae
o:
	at = as
	goto p
r:
	if l6&3 == 0 {
		g = l6
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(l6))))
	if bg == 0 {
		goto ah
	}
	v = l6 + 1
	if v&3 == 0 {
		g = v
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bh == 0 {
		l = v
		goto d
	}
	w = l6 + 2
	if w&3 == 0 {
		g = w
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bi == 0 {
		l = w
		goto d
	}
	au = 3
	x = l6 + au
	if x&au == 0 {
		g = x
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bj == 0 {
		l = x
		goto d
	}
	N = l6 + 4
	if N&3 != 0 {
		l = N
		goto d
	}
	g = N
c:
	av = g - 5
	aw = g - 4
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	O = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(O)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = O
		goto ai
	}
	aB = ay
	P = O
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bk != 0 {
		aB = aD
		P = P + aC
		goto aj
	}
	l = aD
d:
	h = l - l6
ak:
	m.StepsLeft = a - 1
	n = Fn4609(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	aE = n + 16
	if h != 0 {
		goto al
	}
am:
	bm = 0
	*(*uint8)(unsafe.Add(b, uint32(h+aE))) = uint8(bm)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4461(m, l0, 8528768, 4, c)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto s
ah:
	h = 0
	goto ak
al:
	base.MemoryCopy(m, aE, l6, h)
	goto am
}
func Fn4728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, c, p, af, q, ag, r, t, ah, ai, aj, H, I, J, ak int32
	var al, j, u, am, an, K, ao, ap, v, w, aq, ar, L, as, at, x int32
	var y, z, A, B, C, D, au, h, av, N, aw, E, ax, ay, az, O int32
	var e, d, F, k, P, aA, aB, s, Q, aC, aD, i, R, aE, aF, aG int32
	var aH, S, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, T, aR, aS, l, U int32
	var aT, V, aU, aV, G, aW, W, X, n, aX, aY, aZ, a0, a1, Y, a2 int32
	var Z, f, a3, a4, aa, a5, o, ab, a6, ac, a7 int32
	var ad, a8 int64
	g = 0
	ae = m.G0
	c = ae - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967291 {
		goto m
	}
	q = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 7 {
		goto n
	}
	r = l0 - -64
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	J = 2
	m.StepsLeft = b - 1
	ak = Fn2829(m, r, c+92, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		A = r
		B = J
		C = q
		D = 26
		goto f
	}
	j = g
q:
	if p == 2 {
		h = g
		goto c
	}
	u = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto r
	}
	K = 3
	m.StepsLeft = b - 1
	ao = Fn2822(m, u, c+88, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		x = u
		y = K
		z = q
		goto g
	}
s:
	if uint32(p) < 4 {
		h = g
		goto c
	}
	v = l0 + 96
	if p != 5 {
		h = v
		goto c
	}
	w = l0 + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aq == 4 {
		goto t
	}
	L = 5
	m.StepsLeft = b - 1
	as = Fn2822(m, w, c+84, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		h = v
		goto c
	}
	x = w
	y = L
	z = q
g:
	A = x
	B = y
	C = z
	D = 0
f:
	m.StepsLeft = b - 1
	Fn2807(m, C, B, 0, D, A)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	if j != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if aw&64 != 0 {
		goto h
	}
	E = N
v:
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax + 1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+20))
	az = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = 0
	e = az
	d = j
	F = ay
	k = O
	P = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aA&4 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = aB
	Q = e + 24
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aC != 0 {
		goto A
	}
	W = d
	X = k
B:
	e = Q
	d = W
	F = F - 1
	k = X
	P = s
	goto w
m:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		x = g
		y = g
		z = 1
		goto g
	}
a:
	m.StepsLeft = b
	return
n:
	A = l0 + 48
	B = 1
	C = q
	D = 6
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = I
	j = H
	goto q
p:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	H = aj
	I = 0
	goto i
o:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	H = g
	I = ai
	goto i
r:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = an
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ar
	h = v
	goto c
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if av&64 == 0 {
		E = j
		goto v
	}
	goto h
d:
	if f != 0 {
		goto C
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ab&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = d
	goto d
x:
	if h == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aX != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4338(m, n+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
j:
	if d != 0 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a2&64 != 0 {
		goto H
	}
	Z = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
J:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	s = P
	Q = e + 16
	goto z
A:
	if s == 0 {
		goto K
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ad
	R = 48
	base.MemoryFill(m, c+16, i, R)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	a8 = *(*int64)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	m.StepsLeft = b - 1
	aF = Fn2891(m, e, i, i, i, c - -64, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto L
	}
	S = c - -64
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	aL = Fn4726(m, c, s, 0, c+16, S, aI, d, aJ, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2833(m, S)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aO - 2 {
	case 0, 1, 2, 3:
		goto J
	case 4:
		goto M
	case 5:
		goto N
	default:
		goto E
	}
K:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8411210, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = d
	goto d
L:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8420468, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = d
	goto d
k:
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	if aW != 0 {
		f = G
		goto d
	}
	W = G
	X = k + aL
	goto B
M:
	l = *(*int32)(unsafe.Add(a, uint32(c)+92))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	if U&128 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aV
	G = d
	goto k
N:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&64 != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aS
	goto k
O:
	m.StepsLeft = b - 1
	Fn6156(m, l)
	a = m.M
	b = m.StepsLeft
	goto e
F:
	m.StepsLeft = b - 1
	Fn2897(m, n, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 == 0 {
		goto b
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a1)
	goto b
H:
	Z = 6
	goto I
C:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn6156(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, i, ab, ac, f, ad, v, ae, s, w, j, t, af, x, ag, l int32
	var ah, ai, aj, ak, n, al, am, an, ao, e, ap, y, aq, ar, d, as int32
	var o, at, c, au, h, av, aw, ax, ay, az, z, aA, A, aB, B, aC int32
	var C, aD, D, E, aE, aF, aG, aH, aI, aJ, F, k, aK, aL, aM, aN int32
	var aO, aP, p, aQ, G, aR, aS, aT, H, aU, aV, aW, aX, I, aY, aZ int32
	var a0, a1, a2, J, a3, a4, a5, a6, K, a7, L, N, a8, a9, u, ba int32
	var bb, q, bc, bd, be, bf, g, bg, bh, r, bi, O, bj, P, bk, bl int32
	var bm, Q, bn, bo, R, bp, bq, S, br, bs, T, U, bt, V, bu, bv int32
	var W, bw, X, bx, Y, by, bz, Z, bA int32
	aa = m.G0
	i = aa - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if ad == -1 {
		goto n
	}
	s = f - 80
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if w == 0 {
		goto o
	}
	j = f - 88
	t = f - 40
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af&1 != 0 {
		goto p
	}
	switch w - 6 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	an = Fn4361(m, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
d:
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	if ap != 0 {
		goto c
	}
	y = f - 24
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	switch aq {
	case 0, 5:
		goto s
	case 1, 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bw&2 != 0 {
		goto w
	}
x:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if by&64 != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bz - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
c:
	m.G0 = i + 32
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
n:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8507004, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	x = f - 72
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+-64))))
	if ag == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	aj = Fn4361(m, x)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	e = aj
	goto d
y:
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ah&64 != 0 {
		e = l
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	e = l
	goto d
q:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if al&64 != 0 {
		e = n
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	e = n
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = Fn2913(m, a8, a9, 8404983, 11, 1, i+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bb == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	be = Fn4358(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	g = be
k:
	bg = *(*int32)(unsafe.Add(a, uint32(f-32)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	r = Fn4718(m, bg, e, e+16, bh, g, -1, i+28)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if r == 0 {
		goto A
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bo&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4337(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bs&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(s))) = T
E:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	V = bt - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto g
	}
	if U&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bv != 0 {
		goto G
	}
	W = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto f
u:
	m.StepsLeft = b - 1
	Fn4337(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f-32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f-36)))
	m.StepsLeft = b - 1
	Fn4731(m, a4, e, j, -1, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	K = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if uint32(L) < uint32(K) {
		goto I
	}
	N = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	goto f
t:
	m.StepsLeft = b - 1
	Fn4337(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	aY = *(*int32)(unsafe.Add(a, uint32(f-32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f-36)))
	m.StepsLeft = b - 1
	Fn4706(m, aY, e, i+8, j, base.B2i32(aZ == 2), a0, I)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < a2 {
		goto K
	}
	J = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto f
s:
	ar = *(*int32)(unsafe.Add(a, uint32(f-32)))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = m.G0
	o = as - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	at = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if at != 0 {
		goto h
	}
	c = o + 12
	if 0|c == 0 {
		goto M
	}
	if d == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if au != 1346589253 {
		goto O
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if h&1 == 0 {
		goto P
	}
	switch int32(4) {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	case 11:
		goto ab
	case 12:
		goto ac
	case 13:
		goto ad
	case 14:
		goto ae
	case 15:
		goto af
	case 16:
		goto ag
	case 17:
		goto ah
	case 18:
		goto ai
	case 19:
		goto aj
	case 20:
		goto ak
	case 21:
		goto al
	case 22:
		goto am
	case 23:
		goto an
	case 24:
		goto ao
	case 25:
		goto ap
	case 26:
		goto aq
	default:
		F = -34
	}
ar:
	k = F
e:
	if k < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 32 < uint32(aK+1) {
		goto h
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	p = aM
as:
	m.G0 = o + 16
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aS = Fn4699(m, d, e+16, aQ, G, G, p, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if 0 <= aS {
		goto au
	}
	H = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aU = *(*int32)(unsafe.Add(a, _consts[75]))
	if aU != p {
		goto aw
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(aW)
ax:
	goto f
h:
	aN = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	aO = Fn4695(m, d, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	p = aO
	goto as
M:
	k = 4
	goto e
N:
	k = -51
	goto e
O:
	k = -31
	goto e
P:
	k = -32
	goto e
i:
	k = -55
	goto e
a:
	F = 0
	goto ar
am:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto a
ak:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 112
	goto a
ah:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto a
ai:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	goto a
ag:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	goto a
af:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	goto a
ae:
	E = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == -1 {
		goto i
	}
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto a
ab:
	if h&128 != 0 {
		goto ay
	}
	D = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto a
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == -1 {
		goto i
	}
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto a
ao:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC<<3 + 88
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = (d + 20) & (h << 25 >> 31)
	goto a
V:
	if h&16 != 0 {
		goto aA
	}
	B = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
W:
	if h&16 != 0 {
		goto aC
	}
	A = int32(uint32(h)>>8) & 2
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto a
al:
	z = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != -1 {
		goto a
	}
	goto i
U:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto a
T:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	goto a
S:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	goto a
R:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto a
aC:
	A = 1
	goto aD
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	B = aB
	goto aB
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+92))
	D = aD
	goto az
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
au:
	H = 3
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4696(m, p)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto ax
K:
	J = 3
	goto L
I:
	N = K
	goto J
z:
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bc&64 != 0 {
		g = q
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bd + 1
	g = q
	goto k
A:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O&64 != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	P = bj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	if O&128 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
j:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
aE:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto j
B:
	R = f - 72
	m.StepsLeft = b - 1
	Fn4337(m, R)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bq&64 != 0 {
		goto aF
	}
	S = 262
aG:
	*(*int32)(unsafe.Add(a, uint32(f+-64))) = S
	goto E
aF:
	S = 6
	goto aG
C:
	T = 6
	goto D
F:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
G:
	W = 3
	goto H
w:
	X = 3
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bx == X {
		goto aH
	}
	Y = X
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	goto x
aH:
	Y = 2
	goto aI
}
func Fn5864(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, ai, aj, ak, al, c, am, an, d, ao, ap, e, aq, ar, f, as int32
	var at, g, au, av, h, aw, ax, i, ay, az, j, aA, aB, k, aC, aD int32
	var l, aE, aF, n, aG, aH, o, aI, aJ, p, aK, aL, q, aM, aN, r int32
	var aO, aP, s, aQ, aR, t, aS, aT, u, aU, aV, v, aW, aX, w, aY int32
	var aZ, x, a0, a1, y, a2, a3, z, a4, a5, A, a6, a7, B, a8, a9 int32
	var C, ba, bb, D, bc, bd, E, be, bf, F, bg, bh, G, bi, bj, H int32
	var bk, bl, I, bm, bn, J, bo, bp, K, bq, br, L, bs, bt, N, bu int32
	var bv, O, bw, bx, P, by, bz, Q, bA, bB, R, bC, bD, S, bE, bF int32
	var T, bG, bH, U, bI, bJ, V, bK, bL, W, bM, bN, X, bO, bP, Y int32
	var bQ, bR, Z, bS, bT, aa, bU, bV, ab, bW, bX, ac, bY, bZ, ad, b0 int32
	var b1, ae, b2, b3, af, b4, b5, ag, b6 int32
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ah != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aj = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aj
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	al = *(*int32)(unsafe.Add(b, _consts[78]))
	c = 0
	m.StepsLeft = a - 1
	Fn5330(m, al, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[79]))
	d = 0
	m.StepsLeft = a - 1
	Fn5330(m, an, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, _consts[80]))
	e = 0
	m.StepsLeft = a - 1
	Fn5330(m, ap, l1, e, e, e)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, _consts[81]))
	f = 0
	m.StepsLeft = a - 1
	Fn5330(m, ar, l1, f, f, f)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, _consts[82]))
	g = 0
	m.StepsLeft = a - 1
	Fn5330(m, at, l1, g, g, g)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, _consts[83]))
	h = 0
	m.StepsLeft = a - 1
	Fn5330(m, av, l1, h, h, h)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[84]))
	i = 0
	m.StepsLeft = a - 1
	Fn5330(m, ax, l1, i, i, i)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, _consts[85]))
	j = 0
	m.StepsLeft = a - 1
	Fn5330(m, az, l1, j, j, j)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, _consts[86]))
	k = 0
	m.StepsLeft = a - 1
	Fn5330(m, aB, l1, k, k, k)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[87]))
	l = 0
	m.StepsLeft = a - 1
	Fn5330(m, aD, l1, l, l, l)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, _consts[88]))
	n = 0
	m.StepsLeft = a - 1
	Fn5330(m, aF, l1, n, n, n)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, _consts[89]))
	o = 0
	m.StepsLeft = a - 1
	Fn5330(m, aH, l1, o, o, o)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[90]))
	p = 0
	m.StepsLeft = a - 1
	Fn5330(m, aJ, l1, p, p, p)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, _consts[91]))
	q = 0
	m.StepsLeft = a - 1
	Fn5330(m, aL, l1, q, q, q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[92]))
	r = 0
	m.StepsLeft = a - 1
	Fn5330(m, aN, l1, r, r, r)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, _consts[93]))
	s = 0
	m.StepsLeft = a - 1
	Fn5330(m, aP, l1, s, s, s)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, _consts[94]))
	t = 0
	m.StepsLeft = a - 1
	Fn5330(m, aR, l1, t, t, t)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, _consts[95]))
	u = 0
	m.StepsLeft = a - 1
	Fn5330(m, aT, l1, u, u, u)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[96]))
	v = 0
	m.StepsLeft = a - 1
	Fn5330(m, aV, l1, v, v, v)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[97]))
	w = 0
	m.StepsLeft = a - 1
	Fn5330(m, aX, l1, w, w, w)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[98]))
	x = 0
	m.StepsLeft = a - 1
	Fn5330(m, aZ, l1, x, x, x)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[99]))
	y = 0
	m.StepsLeft = a - 1
	Fn5330(m, a1, l1, y, y, y)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[100]))
	z = 0
	m.StepsLeft = a - 1
	Fn5330(m, a3, l1, z, z, z)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[101]))
	A = 0
	m.StepsLeft = a - 1
	Fn5330(m, a5, l1, A, A, A)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[102]))
	B = 0
	m.StepsLeft = a - 1
	Fn5330(m, a7, l1, B, B, B)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[103]))
	C = 0
	m.StepsLeft = a - 1
	Fn5330(m, a9, l1, C, C, C)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, _consts[104]))
	D = 0
	m.StepsLeft = a - 1
	Fn5330(m, bb, l1, D, D, D)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[105]))
	E = 0
	m.StepsLeft = a - 1
	Fn5330(m, bd, l1, E, E, E)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[106]))
	F = 0
	m.StepsLeft = a - 1
	Fn5330(m, bf, l1, F, F, F)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(b, _consts[107]))
	G = 0
	m.StepsLeft = a - 1
	Fn5330(m, bh, l1, G, G, G)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, _consts[108]))
	H = 0
	m.StepsLeft = a - 1
	Fn5330(m, bj, l1, H, H, H)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[109]))
	I = 0
	m.StepsLeft = a - 1
	Fn5330(m, bl, l1, I, I, I)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[110]))
	J = 0
	m.StepsLeft = a - 1
	Fn5330(m, bn, l1, J, J, J)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[111]))
	K = 0
	m.StepsLeft = a - 1
	Fn5330(m, bp, l1, K, K, K)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, _consts[112]))
	L = 0
	m.StepsLeft = a - 1
	Fn5330(m, br, l1, L, L, L)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(b, _consts[113]))
	N = 0
	m.StepsLeft = a - 1
	Fn5330(m, bt, l1, N, N, N)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, _consts[114]))
	O = 0
	m.StepsLeft = a - 1
	Fn5330(m, bv, l1, O, O, O)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, _consts[115]))
	P = 0
	m.StepsLeft = a - 1
	Fn5330(m, bx, l1, P, P, P)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(b, _consts[116]))
	Q = 0
	m.StepsLeft = a - 1
	Fn5330(m, bz, l1, Q, Q, Q)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, _consts[117]))
	R = 0
	m.StepsLeft = a - 1
	Fn5330(m, bB, l1, R, R, R)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, _consts[118]))
	S = 0
	m.StepsLeft = a - 1
	Fn5330(m, bD, l1, S, S, S)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, _consts[119]))
	T = 0
	m.StepsLeft = a - 1
	Fn5330(m, bF, l1, T, T, T)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, _consts[120]))
	U = 0
	m.StepsLeft = a - 1
	Fn5330(m, bH, l1, U, U, U)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[121]))
	V = 0
	m.StepsLeft = a - 1
	Fn5330(m, bJ, l1, V, V, V)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[122]))
	W = 0
	m.StepsLeft = a - 1
	Fn5330(m, bL, l1, W, W, W)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, _consts[123]))
	X = 0
	m.StepsLeft = a - 1
	Fn5330(m, bN, l1, X, X, X)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, _consts[124]))
	Y = 0
	m.StepsLeft = a - 1
	Fn5330(m, bP, l1, Y, Y, Y)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, _consts[125]))
	Z = 0
	m.StepsLeft = a - 1
	Fn5330(m, bR, l1, Z, Z, Z)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, _consts[126]))
	aa = 0
	m.StepsLeft = a - 1
	Fn5330(m, bT, l1, aa, aa, aa)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, _consts[127]))
	ab = 0
	m.StepsLeft = a - 1
	Fn5330(m, bV, l1, ab, ab, ab)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, _consts[128]))
	ac = 0
	m.StepsLeft = a - 1
	Fn5330(m, bX, l1, ac, ac, ac)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[129]))
	ad = 0
	m.StepsLeft = a - 1
	Fn5330(m, bZ, l1, ad, ad, ad)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, _consts[130]))
	ae = 0
	m.StepsLeft = a - 1
	Fn5330(m, b1, l1, ae, ae, ae)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[131]))
	af = 0
	m.StepsLeft = a - 1
	Fn5330(m, b3, l1, af, af, af)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[132]))
	ag = 0
	m.StepsLeft = a - 1
	Fn5330(m, b5, l1, ag, ag, ag)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, en, c, eo, ep, eq, er, es, et, bY, W, bZ, X, b0, b1, Y int32
	var b2, q, a2, b3, a3, b4, b5, b6, a4, a5, b7, a6, b8, Z, b9, C int32
	var D, aa, eu, ev, ca, d, a7, cb, ab, cc, ac, cd, ce, ad, cf, r int32
	var a8, cg, a9, ch, ci, cj, ba, bb, ck, bc, cl, ae, cm, E, F, af int32
	var ew, ex, cn, e, bd, co, ag, cp, ah, cq, cr, ai, cs, s, be, ct int32
	var bf, cu, cv, cw, bg, bh, cx, bi, cy, aj, cz, G, H, ak, ey, ez int32
	var cA, f, bj, cB, al, cC, am, cD, cE, an, cF, t, bk, cG, bl, cH int32
	var cI, cJ, bm, bn, cK, bo, cL, ao, cM, I, J, ap, eA, eB, cN, g int32
	var bp, cO, aq, cP, ar, cQ, cR, as, cS, u, bq, cT, br, cU, cV, cW int32
	var bs, bt, cX, bu, cY, at, cZ, K, L, au, eC, eD, c0, h, bv, c1 int32
	var av, c2, aw, c3, c4, ax, c5, v, bw, c6, bx, c7, c8, c9, by, bz int32
	var da, bA, db, ay, dc, N, bB, az, eE, bC, p, aA, aB, aC, aD, aE int32
	var j, eF, aF, eG, aG, eH, dd, aH, eI, bD, w, de, df, dg, dh, bE int32
	var di, dj, dk, bF, dl, dm, eJ, O, P, eK, dn, k, eL, aI, eM, aJ int32
	var eN, do, aK, eO, bG, x, dp, dq, dr, ds, bH, dt, du, dv, bI, dw int32
	var dx, eP, Q, aL, dy, eQ, dz, l, eR, aM, eS, aN, eT, dA, aO, eU int32
	var bJ, y, dB, dC, dD, dE, bK, dF, dG, dH, bL, dI, dJ, eV, R, aP int32
	var dK, eW, dL, n, eX, aQ, eY, aR, eZ, dM, aS, e0, bM, z, dN, dO int32
	var dP, dQ, bN, dR, dS, dT, bO, dU, dV, e1, S, aT, dW, e2, dX, o int32
	var e3, aU, e4, aV, e5, dY, aW, e6, bP, A, dZ, d0, d1, d2, bQ, d3 int32
	var d4, d5, bR, d6, d7, e7, T, aX, d8, e8, d9, i, e9, aY, fa, aZ int32
	var fb, ea, a0, fc, bS, B, eb, ec, ed, ee, bT, ef, eg, eh, bU, ei int32
	var ej, fd, U, a1, fe, ek, el, bV, ff, bW, em, V int32
	var fg, fh, fi int64
	bX = 0
	en = m.G0
	c = en - 32
	m.G0 = c
	if 6 < uint32(l0) {
		V = bX
		goto n
	}
	if l0 == 6 {
		goto M
	}
	if l1 != 0 {
		goto N
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[133])))
	bW = ff
O:
	if bW != 0 {
		goto P
	}
	em = 8533991
Q:
	V = em
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return V
a:
	V = 0
	goto n
M:
	if l1 == 0 {
		goto R
	}
	fg = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	if l1&3 == 0 {
		q = l1
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bY == 0 {
		goto S
	}
	if bY != 59 {
		goto T
	}
	D = l1
A:
	aa = D - l1
	if aa <= 23 {
		goto U
	}
	d = l1
V:
	m.StepsLeft = b - 1
	a7 = Fn6054(m, 0, c)
	a = m.M
	b = m.StepsLeft
	if a7 == -1 {
		goto a
	}
	if d&3 == 0 {
		r = d
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb == 0 {
		goto W
	}
	if cb != 59 {
		goto X
	}
	F = d
B:
	af = F - d
	if af <= 23 {
		goto Y
	}
	e = d
Z:
	m.StepsLeft = b - 1
	bd = Fn6054(m, 1, c)
	a = m.M
	b = m.StepsLeft
	if bd == -1 {
		goto a
	}
	if e&3 == 0 {
		s = e
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if co == 0 {
		goto aa
	}
	if co != 59 {
		goto ab
	}
	H = e
C:
	ak = H - e
	if ak <= 23 {
		goto ac
	}
	f = e
ad:
	m.StepsLeft = b - 1
	bj = Fn6054(m, 2, c)
	a = m.M
	b = m.StepsLeft
	if bj == -1 {
		goto a
	}
	if f&3 == 0 {
		t = f
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cB == 0 {
		goto ae
	}
	if cB != 59 {
		goto af
	}
	J = f
D:
	ap = J - f
	if ap <= 23 {
		goto ag
	}
	g = f
ah:
	m.StepsLeft = b - 1
	bp = Fn6054(m, 3, c)
	a = m.M
	b = m.StepsLeft
	if bp == -1 {
		goto a
	}
	if g&3 == 0 {
		u = g
		goto f
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cO == 0 {
		goto ai
	}
	if cO != 59 {
		goto aj
	}
	L = g
E:
	au = L - g
	if au <= 23 {
		goto ak
	}
	h = g
al:
	m.StepsLeft = b - 1
	bv = Fn6054(m, 4, c)
	a = m.M
	b = m.StepsLeft
	if bv == -1 {
		goto a
	}
	if h&3 == 0 {
		v = h
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c1 == 0 {
		goto am
	}
	if c1 != 59 {
		goto an
	}
	bB = h
F:
	az = bB - h
	if az <= 23 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	bC = Fn6054(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if bC == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = bC
	*(*int32)(unsafe.Add(a, _consts[138])) = bv
	*(*int32)(unsafe.Add(a, _consts[139])) = bp
	*(*int32)(unsafe.Add(a, _consts[140])) = bj
	*(*int32)(unsafe.Add(a, _consts[141])) = bd
	*(*int32)(unsafe.Add(a, _consts[133])) = a7
	p = a7
	aA = bC
	aB = bv
	aC = bd
	aD = bp
	aE = bj
aq:
	if p != 0 {
		goto ar
	}
	j = 8533991
as:
	if j&3 == 0 {
		w = j
		goto o
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eF == 0 {
		goto at
	}
	aF = j + 1
	if aF&3 == 0 {
		w = aF
		goto o
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eG == 0 {
		O = aF
		goto p
	}
	aG = j + 2
	if aG&3 == 0 {
		w = aG
		goto o
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eH == 0 {
		O = aG
		goto p
	}
	dd = 3
	aH = j + dd
	if aH&dd == 0 {
		w = aH
		goto o
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eI == 0 {
		O = aH
		goto p
	}
	bD = j + 4
	if bD&3 != 0 {
		O = bD
		goto p
	}
	w = bD
o:
	de = w - 5
	df = w - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	dh = de + dg
	bE = df + dg
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	dj = -2139062144
	if (16843008-di|di)&dj == dj {
		de = dh
		df = bE
		goto au
	}
	dk = dh
	bF = bE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 1
	dm = dk + dl
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if eJ != 0 {
		dk = dm
		bF = bF + dl
		goto av
	}
	O = dm
p:
	P = O - j
aw:
	if P != 0 {
		goto ax
	}
ay:
	eK = 59
	*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[142]))) = uint8(eK)
	dn = P + 28034913
	if aC != 0 {
		goto az
	}
	k = 8533991
aA:
	if k&3 == 0 {
		x = k
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eL == 0 {
		goto aB
	}
	aI = k + 1
	if aI&3 == 0 {
		x = aI
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eM == 0 {
		Q = aI
		goto r
	}
	aJ = k + 2
	if aJ&3 == 0 {
		x = aJ
		goto q
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eN == 0 {
		Q = aJ
		goto r
	}
	do = 3
	aK = k + do
	if aK&do == 0 {
		x = aK
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eO == 0 {
		Q = aK
		goto r
	}
	bG = k + 4
	if bG&3 != 0 {
		Q = bG
		goto r
	}
	x = bG
q:
	dp = x - 5
	dq = x - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 4
	ds = dp + dr
	bH = dq + dr
	dt = *(*int32)(unsafe.Add(a, uint32(bH)))
	du = -2139062144
	if (16843008-dt|dt)&du == du {
		dp = ds
		dq = bH
		goto aC
	}
	dv = ds
	bI = bH
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 1
	dx = dv + dw
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if eP != 0 {
		dv = dx
		bI = bI + dw
		goto aD
	}
	Q = dx
r:
	aL = Q - k
aE:
	if aL != 0 {
		goto aF
	}
aG:
	dy = dn + aL
	eQ = 59
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(eQ)
	dz = dy + 1
	if aE != 0 {
		goto aH
	}
	l = 8533991
aI:
	if l&3 == 0 {
		y = l
		goto s
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eR == 0 {
		goto aJ
	}
	aM = l + 1
	if aM&3 == 0 {
		y = aM
		goto s
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eS == 0 {
		R = aM
		goto t
	}
	aN = l + 2
	if aN&3 == 0 {
		y = aN
		goto s
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eT == 0 {
		R = aN
		goto t
	}
	dA = 3
	aO = l + dA
	if aO&dA == 0 {
		y = aO
		goto s
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eU == 0 {
		R = aO
		goto t
	}
	bJ = l + 4
	if bJ&3 != 0 {
		R = bJ
		goto t
	}
	y = bJ
s:
	dB = y - 5
	dC = y - 4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 4
	dE = dB + dD
	bK = dC + dD
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	dG = -2139062144
	if (16843008-dF|dF)&dG == dG {
		dB = dE
		dC = bK
		goto aK
	}
	dH = dE
	bL = bK
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	dJ = dH + dI
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eV != 0 {
		dH = dJ
		bL = bL + dI
		goto aL
	}
	R = dJ
t:
	aP = R - l
aM:
	if aP != 0 {
		goto aN
	}
aO:
	dK = dz + aP
	eW = 59
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(eW)
	dL = dK + 1
	if aD != 0 {
		goto aP
	}
	n = 8533991
aQ:
	if n&3 == 0 {
		z = n
		goto u
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if eX == 0 {
		goto aR
	}
	aQ = n + 1
	if aQ&3 == 0 {
		z = aQ
		goto u
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if eY == 0 {
		S = aQ
		goto v
	}
	aR = n + 2
	if aR&3 == 0 {
		z = aR
		goto u
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eZ == 0 {
		S = aR
		goto v
	}
	dM = 3
	aS = n + dM
	if aS&dM == 0 {
		z = aS
		goto u
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if e0 == 0 {
		S = aS
		goto v
	}
	bM = n + 4
	if bM&3 != 0 {
		S = bM
		goto v
	}
	z = bM
u:
	dN = z - 5
	dO = z - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 4
	dQ = dN + dP
	bN = dO + dP
	dR = *(*int32)(unsafe.Add(a, uint32(bN)))
	dS = -2139062144
	if (16843008-dR|dR)&dS == dS {
		dN = dQ
		dO = bN
		goto aS
	}
	dT = dQ
	bO = bN
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = dT + dU
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e1 != 0 {
		dT = dV
		bO = bO + dU
		goto aT
	}
	S = dV
v:
	aT = S - n
aU:
	if aT != 0 {
		goto aV
	}
aW:
	dW = dL + aT
	e2 = 59
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(e2)
	dX = dW + 1
	if aB != 0 {
		goto aX
	}
	o = 8533991
aY:
	if o&3 == 0 {
		A = o
		goto w
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e3 == 0 {
		goto aZ
	}
	aU = o + 1
	if aU&3 == 0 {
		A = aU
		goto w
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e4 == 0 {
		T = aU
		goto x
	}
	aV = o + 2
	if aV&3 == 0 {
		A = aV
		goto w
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e5 == 0 {
		T = aV
		goto x
	}
	dY = 3
	aW = o + dY
	if aW&dY == 0 {
		A = aW
		goto w
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e6 == 0 {
		T = aW
		goto x
	}
	bP = o + 4
	if bP&3 != 0 {
		T = bP
		goto x
	}
	A = bP
w:
	dZ = A - 5
	d0 = A - 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 4
	d2 = dZ + d1
	bQ = d0 + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = -2139062144
	if (16843008-d3|d3)&d4 == d4 {
		dZ = d2
		d0 = bQ
		goto a0
	}
	d5 = d2
	bR = bQ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	d7 = d5 + d6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if e7 != 0 {
		d5 = d7
		bR = bR + d6
		goto a1
	}
	T = d7
x:
	aX = T - o
a2:
	if aX != 0 {
		goto a3
	}
a4:
	d8 = dX + aX
	e8 = 59
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(e8)
	d9 = d8 + 1
	if aA != 0 {
		goto a5
	}
	i = 8533991
a6:
	if i&3 == 0 {
		B = i
		goto y
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e9 == 0 {
		goto a7
	}
	aY = i + 1
	if aY&3 == 0 {
		B = aY
		goto y
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fa == 0 {
		U = aY
		goto z
	}
	aZ = i + 2
	if aZ&3 == 0 {
		B = aZ
		goto y
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fb == 0 {
		U = aZ
		goto z
	}
	ea = 3
	a0 = i + ea
	if a0&ea == 0 {
		B = a0
		goto y
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fc == 0 {
		U = a0
		goto z
	}
	bS = i + 4
	if bS&3 != 0 {
		U = bS
		goto z
	}
	B = bS
y:
	eb = B - 5
	ec = B - 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 4
	ee = eb + ed
	bT = ec + ed
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	eg = -2139062144
	if (16843008-ef|ef)&eg == eg {
		eb = ee
		ec = bT
		goto a8
	}
	eh = ee
	bU = bT
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 1
	ej = eh + ei
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fd != 0 {
		eh = ej
		bU = bU + ei
		goto a9
	}
	U = ej
z:
	a1 = U - i
ba:
	if a1 != 0 {
		goto bb
	}
bc:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+a1))) = uint8(fe)
	if p == aC {
		goto bd
	}
	ek = 1
be:
	if base.B2i32(p == aE)+ek+base.B2i32(p == aD)+base.B2i32(p == aB)+base.B2i32(p == aA) != 6 {
		goto bf
	}
	el = i
bg:
	V = el
	goto n
R:
	eo = *(*int32)(unsafe.Add(a, _consts[137]))
	ep = *(*int32)(unsafe.Add(a, _consts[138]))
	eq = *(*int32)(unsafe.Add(a, _consts[139]))
	er = *(*int32)(unsafe.Add(a, _consts[140]))
	es = *(*int32)(unsafe.Add(a, _consts[141]))
	et = *(*int32)(unsafe.Add(a, _consts[133]))
	p = et
	aA = eo
	aB = ep
	aC = es
	aD = eq
	aE = er
	goto aq
h:
	D = C
	goto A
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = -2139062144
	if (16843008-a2|a2)&b3 != b3 {
		a6 = q
		goto G
	}
	a3 = q
	b4 = a2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = b4 ^ 993737531
	b6 = -2139062144
	if (16843008-b5|b5)&b6 != b6 {
		a6 = a3
		goto G
	}
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	b7 = -2139062144
	if (16843008-a5|a5)&b7 == b7 {
		a3 = a4
		b4 = a5
		goto bh
	}
	a6 = a4
G:
	b8 = a6 - 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = b8 + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b9 == 0 {
		C = Z
		goto h
	}
	if b9 != 59 {
		b8 = Z
		goto bi
	}
	C = Z
	goto h
T:
	W = l1 + 1
	if W&3 == 0 {
		goto bj
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(bZ == 0)|base.B2i32(bZ == 59) != 0 {
		C = W
		goto h
	}
	X = l1 + 2
	if X&3 == 0 {
		goto bk
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(b0 == 0)|base.B2i32(b0 == 59) != 0 {
		C = X
		goto h
	}
	b1 = 3
	Y = l1 + b1
	if Y&b1 == 0 {
		goto bl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(b2 == 0)|base.B2i32(b2 == 59) != 0 {
		C = Y
		goto h
	}
	q = l1 + 4
	goto b
S:
	D = l1
	goto A
bj:
	q = W
	goto b
bk:
	q = X
	goto b
bl:
	q = Y
	goto b
U:
	if aa != 0 {
		goto bm
	}
bn:
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+c))) = uint8(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ev != 0 {
		goto bo
	}
	ca = l1
bp:
	d = ca
	goto V
bm:
	base.MemoryCopy(m, c, l1, aa)
	goto bn
bo:
	ca = D + 1
	goto bp
i:
	F = E
	goto B
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	cg = -2139062144
	if (16843008-a8|a8)&cg != cg {
		bc = r
		goto H
	}
	a9 = r
	ch = a8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch ^ 993737531
	cj = -2139062144
	if (16843008-ci|ci)&cj != cj {
		bc = a9
		goto H
	}
	ba = a9 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ck = -2139062144
	if (16843008-bb|bb)&ck == ck {
		a9 = ba
		ch = bb
		goto bq
	}
	bc = ba
H:
	cl = bc - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cl + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cm == 0 {
		E = ae
		goto i
	}
	if cm != 59 {
		cl = ae
		goto br
	}
	E = ae
	goto i
X:
	ab = d + 1
	if ab&3 == 0 {
		goto bs
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(cc == 0)|base.B2i32(cc == 59) != 0 {
		E = ab
		goto i
	}
	ac = d + 2
	if ac&3 == 0 {
		goto bt
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(cd == 0)|base.B2i32(cd == 59) != 0 {
		E = ac
		goto i
	}
	ce = 3
	ad = d + ce
	if ad&ce == 0 {
		goto bu
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(cf == 0)|base.B2i32(cf == 59) != 0 {
		E = ad
		goto i
	}
	r = d + 4
	goto c
W:
	F = d
	goto B
bs:
	r = ab
	goto c
bt:
	r = ac
	goto c
bu:
	r = ad
	goto c
Y:
	if af != 0 {
		goto bv
	}
bw:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c+af))) = uint8(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ex != 0 {
		goto bx
	}
	cn = d
by:
	e = cn
	goto Z
bv:
	base.MemoryCopy(m, c, d, af)
	goto bw
bx:
	cn = F + 1
	goto by
j:
	H = G
	goto C
d:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = -2139062144
	if (16843008-be|be)&ct != ct {
		bi = s
		goto I
	}
	bf = s
	cu = be
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = cu ^ 993737531
	cw = -2139062144
	if (16843008-cv|cv)&cw != cw {
		bi = bf
		goto I
	}
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	cx = -2139062144
	if (16843008-bh|bh)&cx == cx {
		bf = bg
		cu = bh
		goto bz
	}
	bi = bg
I:
	cy = bi - 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = cy + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cz == 0 {
		G = aj
		goto j
	}
	if cz != 59 {
		cy = aj
		goto bA
	}
	G = aj
	goto j
ab:
	ag = e + 1
	if ag&3 == 0 {
		goto bB
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(cp == 0)|base.B2i32(cp == 59) != 0 {
		G = ag
		goto j
	}
	ah = e + 2
	if ah&3 == 0 {
		goto bC
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(cq == 0)|base.B2i32(cq == 59) != 0 {
		G = ah
		goto j
	}
	cr = 3
	ai = e + cr
	if ai&cr == 0 {
		goto bD
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if base.B2i32(cs == 0)|base.B2i32(cs == 59) != 0 {
		G = ai
		goto j
	}
	s = e + 4
	goto d
aa:
	H = e
	goto C
bB:
	s = ag
	goto d
bC:
	s = ah
	goto d
bD:
	s = ai
	goto d
ac:
	if ak != 0 {
		goto bE
	}
bF:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ak))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ez != 0 {
		goto bG
	}
	cA = e
bH:
	f = cA
	goto ad
bE:
	base.MemoryCopy(m, c, e, ak)
	goto bF
bG:
	cA = H + 1
	goto bH
k:
	J = I
	goto D
e:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = -2139062144
	if (16843008-bk|bk)&cG != cG {
		bo = t
		goto J
	}
	bl = t
	cH = bk
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH ^ 993737531
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		bo = bl
		goto J
	}
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-bn|bn)&cK == cK {
		bl = bm
		cH = bn
		goto bI
	}
	bo = bm
J:
	cL = bo - 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = cL + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cM == 0 {
		I = ao
		goto k
	}
	if cM != 59 {
		cL = ao
		goto bJ
	}
	I = ao
	goto k
af:
	al = f + 1
	if al&3 == 0 {
		goto bK
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if base.B2i32(cC == 0)|base.B2i32(cC == 59) != 0 {
		I = al
		goto k
	}
	am = f + 2
	if am&3 == 0 {
		goto bL
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(cD == 0)|base.B2i32(cD == 59) != 0 {
		I = am
		goto k
	}
	cE = 3
	an = f + cE
	if an&cE == 0 {
		goto bM
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(cF == 0)|base.B2i32(cF == 59) != 0 {
		I = an
		goto k
	}
	t = f + 4
	goto e
ae:
	J = f
	goto D
bK:
	t = al
	goto e
bL:
	t = am
	goto e
bM:
	t = an
	goto e
ag:
	if ap != 0 {
		goto bN
	}
bO:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ap))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eB != 0 {
		goto bP
	}
	cN = f
bQ:
	g = cN
	goto ah
bN:
	base.MemoryCopy(m, c, f, ap)
	goto bO
bP:
	cN = J + 1
	goto bQ
l:
	L = K
	goto E
f:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	cT = -2139062144
	if (16843008-bq|bq)&cT != cT {
		bu = u
		goto K
	}
	br = u
	cU = bq
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU ^ 993737531
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		bu = br
		goto K
	}
	bs = br + 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	cX = -2139062144
	if (16843008-bt|bt)&cX == cX {
		br = bs
		cU = bt
		goto bR
	}
	bu = bs
K:
	cY = bu - 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = cY + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cZ == 0 {
		K = at
		goto l
	}
	if cZ != 59 {
		cY = at
		goto bS
	}
	K = at
	goto l
aj:
	aq = g + 1
	if aq&3 == 0 {
		goto bT
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(cP == 0)|base.B2i32(cP == 59) != 0 {
		K = aq
		goto l
	}
	ar = g + 2
	if ar&3 == 0 {
		goto bU
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(cQ == 0)|base.B2i32(cQ == 59) != 0 {
		K = ar
		goto l
	}
	cR = 3
	as = g + cR
	if as&cR == 0 {
		goto bV
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(cS == 0)|base.B2i32(cS == 59) != 0 {
		K = as
		goto l
	}
	u = g + 4
	goto f
ai:
	L = g
	goto E
bT:
	u = aq
	goto f
bU:
	u = ar
	goto f
bV:
	u = as
	goto f
ak:
	if au != 0 {
		goto bW
	}
bX:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+au))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if eD != 0 {
		goto bY
	}
	c0 = g
bZ:
	h = c0
	goto al
bW:
	base.MemoryCopy(m, c, g, au)
	goto bX
bY:
	c0 = L + 1
	goto bZ
m:
	bB = N
	goto F
g:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	c6 = -2139062144
	if (16843008-bw|bw)&c6 != c6 {
		bA = v
		goto L
	}
	bx = v
	c7 = bw
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 ^ 993737531
	c9 = -2139062144
	if (16843008-c8|c8)&c9 != c9 {
		bA = bx
		goto L
	}
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	da = -2139062144
	if (16843008-bz|bz)&da == da {
		bx = by
		c7 = bz
		goto b0
	}
	bA = by
L:
	db = bA - 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = db + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dc == 0 {
		N = ay
		goto m
	}
	if dc != 59 {
		db = ay
		goto b1
	}
	N = ay
	goto m
an:
	av = h + 1
	if av&3 == 0 {
		goto b2
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(c2 == 0)|base.B2i32(c2 == 59) != 0 {
		N = av
		goto m
	}
	aw = h + 2
	if aw&3 == 0 {
		goto b3
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(c3 == 0)|base.B2i32(c3 == 59) != 0 {
		N = aw
		goto m
	}
	c4 = 3
	ax = h + c4
	if ax&c4 == 0 {
		goto b4
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(c5 == 0)|base.B2i32(c5 == 59) != 0 {
		N = ax
		goto m
	}
	v = h + 4
	goto g
am:
	bB = h
	goto F
b2:
	v = av
	goto g
b3:
	v = aw
	goto g
b4:
	v = ax
	goto g
ao:
	if az != 0 {
		goto b5
	}
b6:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(az+c))) = uint8(eE)
	goto ap
b5:
	base.MemoryCopy(m, c, h, az)
	goto b6
ar:
	j = p + 8
	goto as
at:
	P = 0
	goto aw
ax:
	base.MemoryCopy(m, int32(28034912), j, P)
	goto ay
az:
	k = aC + 8
	goto aA
aB:
	aL = 0
	goto aE
aF:
	base.MemoryCopy(m, dn, k, aL)
	goto aG
aH:
	l = aE + 8
	goto aI
aJ:
	aP = 0
	goto aM
aN:
	base.MemoryCopy(m, dz, l, aP)
	goto aO
aP:
	n = aD + 8
	goto aQ
aR:
	aT = 0
	goto aU
aV:
	base.MemoryCopy(m, dL, n, aT)
	goto aW
aX:
	o = aB + 8
	goto aY
aZ:
	aX = 0
	goto a2
a3:
	base.MemoryCopy(m, dX, o, aX)
	goto a4
a5:
	i = aA + 8
	goto a6
a7:
	a1 = 0
	goto ba
bb:
	base.MemoryCopy(m, d9, i, a1)
	goto bc
bd:
	ek = 2
	goto be
bf:
	el = 28034912
	goto bg
N:
	m.StepsLeft = b - 1
	bV = Fn6054(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bV == -1 {
		V = bX
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[133]))) = bV
	bW = bV
	goto O
P:
	em = bW + 8
	goto Q
}
func Fn6158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, cA, i, x, y, z, cB, u, j, R, au, N, cC, g, a3, ao int32
	var s, e, cD, A, av, cE, cF, S, a4, a5, a6, a7, a8, aw, T, B int32
	var U, a9, ba, bb, bc, n, bd, be, cG, cH, cI, cJ, ax, ay, c, k int32
	var V, cK, cL, cM, bf, cN, bg, bh, cO, cP, ap, W, C, az, cQ, cR int32
	var X, bi, bj, bk, bl, bm, aA, Y, D, Z, bn, bo, o, bp, bq, cS int32
	var cT, cU, cV, aB, aC, v, aD, br, bs, bt, cW, aE, bu, bv, O, aF int32
	var bw, bx, by, cX, E, aG, cY, bz, bA, bB, cZ, c0, bC, bD, bE, bF int32
	var c1, c2, aa, aq, bG, bH, aH, c3, bI, bJ, c4, bK, bL, ar, ab, ac int32
	var F, aI, c5, c6, ad, bM, bN, bO, bP, bQ, G, ae, aJ, af, bR, bS int32
	var p, bT, bU, c7, c8, c9, da, aK, aL, bV, bW, db, aM, P, bX, dc int32
	var h, bY, as, t, f, dd, H, aN, de, df, ag, bZ, b0, b1, b2, b3 int32
	var aO, ah, I, ai, b4, b5, b6, b7, q, b8, b9, dg, dh, di, dj, aP int32
	var aQ, d, l, aj, dk, dl, dm, ca, dn, cb, cc, do, dp, at, ak, J int32
	var aR, dq, dr, al, cd, ce, cf, cg, ch, aS, am, K, an, ci, cj, r int32
	var ck, cl, ds, dt, du, dv, aT, aU, w, aV, cm, cn, co, dw, aW, cp int32
	var cq, Q, aX, cr, cs, ct, dx, L, aY, dy, cu, cv, cw, aZ, cx, cy int32
	var cz, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, cL, cO, cQ, cT, c5, c8, de, dh, dl, do, dq, dt
	a2 = 0
	if l0 == a2 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	i = (l1 + 19) & -16
y:
	x = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y & -8
	if y&3 == 0 {
		goto z
	}
	u = l0 - 8
	j = u + z
	if uint32(i) <= uint32(z) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[143]))
	if cZ == j {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[144]))
	if c1 == j {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar&2 != 0 {
		goto g
	}
	ab = ar&-8 + z
	if uint32(ab) < uint32(i) {
		goto g
	}
	ac = ab - i
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ar) <= 255 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F != j {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bN != 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bO == 0 {
		goto G
	}
	bP = bO
	bQ = j + 16
H:
	ae = bP
	af = bQ
	G = ae
	aJ = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bR != 0 {
		ae = bR
		af = G + 20
		G = ae
		aJ = af
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bS != 0 {
		ae = bS
		af = G + 16
		G = ae
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	p = G
q:
	if ad == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bU = bT << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[145])))
	if c7 == j {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if j == da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = p
K:
	if p == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = p
h:
	if uint32(ac) <= 15 {
		goto O
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&aM | 2
	P = i + u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac | 3
	bX = u + ab
	dc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dc | aM
	h = P + ac
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bY&aM != 0 {
		d = P
		l = ac
		goto a
	}
	if bY&2 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	t = as + ac
	f = P - as
	dd = *(*int32)(unsafe.Add(a, _consts[144]))
	if f != dd {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = 3
	if b6&b7 != b7 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6 & -2
	*(*int32)(unsafe.Add(a, _consts[146])) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 1
c:
	m.StepsLeft = b
	return l0
v:
	m.StepsLeft = b - 1
	cA = Fn6155(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cA
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 48
	m.StepsLeft = b
	return 0
x:
	i = 16
	goto y
j:
	m.StepsLeft = b
	return a1
g:
	m.StepsLeft = b - 1
	aZ = Fn6155(m, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&3 != 0 {
		goto R
	}
	cy = -8
S:
	cz = cy + cx&-8
	if uint32(cz) < uint32(l1) {
		goto T
	}
	a0 = l1
U:
	if a0 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn6156(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = aZ
	goto j
z:
	if base.B2i32(uint32(i) < 256)|base.B2i32(uint32(z) <= uint32(i)) != 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, _consts[147]))
	if uint32(z-i) <= uint32(cB<<1) {
		a1 = l0
		goto j
	}
	goto g
A:
	R = z - i
	if uint32(R) < 16 {
		a1 = l0
		goto j
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&au | 2
	N = i + u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R | 3
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC | au
	g = N + R
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a3&au != 0 {
		c = N
		k = R
		goto b
	}
	if a3&2 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ao + R
	e = N - ao
	cD = *(*int32)(unsafe.Add(a, _consts[144]))
	if e != cD {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = 3
	if bb&bc != bc {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb & -2
	*(*int32)(unsafe.Add(a, _consts[146])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
d:
	m.StepsLeft = b
	return l0
k:
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
Z:
	if uint32(v) <= 255 {
		goto aa
	}
	if uint32(v) <= 16777215 {
		goto ab
	}
	O = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = O << 2
	bw = *(*int32)(unsafe.Add(a, _consts[148]))
	bx = int32(1) << (uint(O) % 32)
	if bw&bx == 0 {
		goto ad
	}
	if O != 31 {
		goto ae
	}
	by = 0
af:
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[145])))
	E = cX
	aG = v << (uint(by) % 32)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cY&-8 == v {
		goto ah
	}
	bz = E + int32(uint32(aG)>>29)&4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bA != 0 {
		E = bA
		aG = aG << 1
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
l:
	if S == 0 {
		c = e
		k = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = bd << 2
	cG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[145])))
	if cG == e {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == cJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = n
ak:
	if n == 0 {
		c = e
		k = s
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax != 0 {
		goto am
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay == 0 {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = n
	c = e
	k = s
	goto b
ao:
	n = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	c = e
	k = s
	goto b
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ao) <= 255 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != A {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == 0 {
		goto ao
	}
	a7 = a6
	a8 = e + 16
at:
	T = a8
	U = a7
	aw = T
	B = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a9 != 0 {
		T = B + 20
		U = a9
		aw = T
		B = U
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ba != 0 {
		T = B + 16
		U = ba
		aw = T
		B = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	n = B
	goto l
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != av {
		goto ap
	}
	cE = 28037148
	cF = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = cF & base.I32_rotl(int32(-2), int32(uint32(ao)>>3))
	c = e
	k = s
	goto b
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a4
	n = A
	goto l
as:
	a7 = a5
	a8 = e + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[145]))) = n
	if n != 0 {
		goto al
	}
	cH = 28037152
	cI = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = cI & base.I32_rotl(int32(-2), bd)
	c = e
	k = s
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = n
	goto an
e:
	*(*int32)(unsafe.Add(a, uint32(c+W))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W | 1
	if c != bh {
		v = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = W
	goto d
m:
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = bp << 2
	cS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[145])))
	if cS == g {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if g == cV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
aw:
	if o == 0 {
		goto e
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB != 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = o
	goto e
aA:
	o = 0
	goto m
Y:
	cK = *(*int32)(unsafe.Add(a, _consts[143]))
	if cK == g {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, _consts[144]))
	if bh == g {
		goto aC
	}
	W = V&-8 + k
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) <= 255 {
		goto aD
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != g {
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bj != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bk == 0 {
		goto aA
	}
	bl = bk
	bm = g + 16
aG:
	Y = bm
	Z = bl
	aA = Y
	D = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bn != 0 {
		Y = D + 20
		Z = bn
		aA = Y
		D = Z
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bo != 0 {
		Y = D + 16
		Z = bo
		aA = Y
		D = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	o = D
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	cL = 28037160
	cM = *(*int32)(unsafe.Add(a, _consts[150]))
	bf = cM + k
	*(*int32)(unsafe.Add(a, _consts[150])) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf | 1
	cN = *(*int32)(unsafe.Add(a, _consts[144]))
	if c != cN {
		goto k
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = bg
	*(*int32)(unsafe.Add(a, _consts[144])) = bg
	goto d
aC:
	*(*int32)(unsafe.Add(a, _consts[144])) = c
	cO = 28037156
	cP = *(*int32)(unsafe.Add(a, _consts[146]))
	ap = cP + k
	*(*int32)(unsafe.Add(a, _consts[146])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap | 1
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = ap
	goto d
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az != C {
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = C
		goto e
	}
	cQ = 28037148
	cR = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = cR & base.I32_rotl(int32(-2), int32(uint32(V)>>3))
	goto e
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	o = C
	goto m
aF:
	bl = bj
	bm = g + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[145]))) = o
	if o != 0 {
		goto ax
	}
	cT = 28037152
	cU = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = cU & base.I32_rotl(int32(-2), bp)
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = o
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = o
	goto az
aa:
	aD = v & 248
	br = aD + 28037188
	bs = *(*int32)(unsafe.Add(a, _consts[149]))
	bt = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if bs&bt == 0 {
		goto aH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151])))
	aE = cW
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	goto d
aH:
	*(*int32)(unsafe.Add(a, _consts[149])) = int32(int64(bt) | int64(bs))
	aE = br
	goto aI
ab:
	bu = base.I32_clz(int32(uint32(v) >> 8))
	bv = 1
	O = int32(uint32(v)>>(uint(38-bu)%32))&bv | bu<<(uint(bv)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[145]))) = c
	*(*int32)(unsafe.Add(a, _consts[148])) = int32(int64(bw) | int64(bx))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF + 28037452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ae:
	by = 25 - int32(uint32(O)>>1)
	goto af
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	goto k
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[150]))
	bC = c0 + z
	if uint32(bC) <= uint32(i) {
		goto g
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bD | 2
	bE = i + u
	*(*int32)(unsafe.Add(a, _consts[143])) = bE
	bF = bC - i
	*(*int32)(unsafe.Add(a, _consts[150])) = bF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bF | bD
	m.StepsLeft = b
	return l0
C:
	c2 = *(*int32)(unsafe.Add(a, _consts[146]))
	aa = c2 + z
	if uint32(aa) < uint32(i) {
		goto g
	}
	aq = aa - i
	if 16 <= uint32(aq) {
		goto aJ
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bI | aa | 2
	bJ = aa + u
	c4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c4 | bI
	bK = 0
	bL = a2
aK:
	*(*int32)(unsafe.Add(a, _consts[144])) = bL
	*(*int32)(unsafe.Add(a, _consts[146])) = bK
	m.StepsLeft = b
	return l0
aJ:
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bG | 2
	bH = i + u
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aq | bG
	aH = aa + u
	*(*int32)(unsafe.Add(a, uint32(aH))) = aq
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c3 & -2
	bK = aq
	bL = bH
	goto aK
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI != F {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = F
		goto h
	}
	c5 = 28037148
	c6 = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = c6 & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	goto h
E:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bM
	p = F
	goto q
G:
	p = 0
	goto q
F:
	bP = bN
	bQ = j + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[145]))) = p
	if p != 0 {
		goto L
	}
	c8 = 28037152
	c9 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = c9 & base.I32_rotl(int32(-2), bT)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = p
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = p
	goto N
O:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bV | ab | 2
	bW = u + ab
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | bV
	m.StepsLeft = b
	return l0
i:
	goto c
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aM:
	if uint32(w) <= 255 {
		goto aN
	}
	if uint32(w) <= 16777215 {
		goto aO
	}
	Q = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aX = Q << 2
	cr = *(*int32)(unsafe.Add(a, _consts[148]))
	cs = int32(1) << (uint(Q) % 32)
	if cr&cs == 0 {
		goto aQ
	}
	if Q != 31 {
		goto aR
	}
	ct = 0
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	L = dx
	aY = w << (uint(ct) % 32)
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dy&-8 == w {
		goto aU
	}
	cu = L + int32(uint32(aY)>>29)&4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		L = cv
		aY = aY << 1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cu+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto c
n:
	if ag == 0 {
		d = f
		l = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b9 = b8 << 2
	dg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[145])))
	if dg == f {
		goto aV
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if f == dj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
aX:
	if q == 0 {
		d = f
		l = t
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aP != 0 {
		goto aZ
	}
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	d = f
	l = t
	goto a
a1:
	q = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	d = f
	l = t
	goto a
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) <= 255 {
		goto a3
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != H {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto a1
	}
	b2 = b1
	b3 = f + 16
a6:
	ah = b3
	ai = b2
	aO = ah
	I = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if b4 != 0 {
		ah = I + 20
		ai = b4
		aO = ah
		I = ai
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b5 != 0 {
		ah = I + 16
		ai = b5
		aO = ah
		I = ai
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	q = I
	goto n
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aN {
		goto a2
	}
	de = 28037148
	df = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = df & base.I32_rotl(int32(-2), int32(uint32(as)>>3))
	d = f
	l = t
	goto a
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bZ
	q = H
	goto n
a5:
	b2 = b0
	b3 = f + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[145]))) = q
	if q != 0 {
		goto aY
	}
	dh = 28037152
	di = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = di & base.I32_rotl(int32(-2), b8)
	d = f
	l = t
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = q
	goto a0
f:
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak | 1
	if d != cc {
		w = ak
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = ak
	goto c
o:
	if al == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cl = ck << 2
	ds = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[145])))
	if ds == h {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == dv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
a9:
	if r == 0 {
		goto f
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT != 0 {
		goto bb
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aU == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = r
	goto f
bd:
	r = 0
	goto o
aL:
	dk = *(*int32)(unsafe.Add(a, _consts[143]))
	if dk == h {
		goto be
	}
	cc = *(*int32)(unsafe.Add(a, _consts[144]))
	if cc == h {
		goto bf
	}
	ak = aj&-8 + l
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aj) <= 255 {
		goto bg
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if J != h {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ce != 0 {
		goto bi
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cf == 0 {
		goto bd
	}
	cg = cf
	ch = h + 16
bj:
	am = ch
	an = cg
	aS = am
	K = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ci != 0 {
		am = K + 20
		an = ci
		aS = am
		K = an
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 0 {
		am = K + 16
		an = cj
		aS = am
		K = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	r = K
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[143])) = d
	dl = 28037160
	dm = *(*int32)(unsafe.Add(a, _consts[150]))
	ca = dm + l
	*(*int32)(unsafe.Add(a, _consts[150])) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca | 1
	dn = *(*int32)(unsafe.Add(a, _consts[144]))
	if d != dn {
		goto i
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = cb
	*(*int32)(unsafe.Add(a, _consts[144])) = cb
	goto c
bf:
	*(*int32)(unsafe.Add(a, _consts[144])) = d
	do = 28037156
	dp = *(*int32)(unsafe.Add(a, _consts[146]))
	at = dp + l
	*(*int32)(unsafe.Add(a, _consts[146])) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at | 1
	*(*int32)(unsafe.Add(a, uint32(d+at))) = at
	goto c
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aR != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = J
		goto f
	}
	dq = 28037148
	dr = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = dr & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto f
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cd
	r = J
	goto o
bi:
	cg = ce
	ch = h + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[145]))) = r
	if r != 0 {
		goto ba
	}
	dt = 28037152
	du = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = du & base.I32_rotl(int32(-2), ck)
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = r
	goto bc
aN:
	aV = w & 248
	cm = aV + 28037188
	cn = *(*int32)(unsafe.Add(a, _consts[149]))
	co = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cn&co == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151])))
	aW = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	goto c
bk:
	*(*int32)(unsafe.Add(a, _consts[149])) = int32(int64(co) | int64(cn))
	aW = cm
	goto bl
aO:
	cp = base.I32_clz(int32(uint32(w) >> 8))
	cq = 1
	Q = int32(uint32(w)>>(uint(38-cp)%32))&cq | cp<<(uint(cq)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145]))) = d
	*(*int32)(unsafe.Add(a, _consts[148])) = int32(int64(cr) | int64(cs))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 28037452
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto c
aR:
	ct = 25 - int32(uint32(Q)>>1)
	goto aS
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	goto i
Q:
	m.StepsLeft = b
	return 0
R:
	cy = -4
	goto S
T:
	a0 = cz
	goto U
V:
	base.MemoryCopy(m, aZ, l0, a0)
	goto W
}
