package p34

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p28"
	"unsafe"
)

func Fn223(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ah, H, ai, d, I, J, K, s, aj, ak, al, t, c, am, g int32
	var an, u, ao, ap, v, aq, ar, as, j, k, L, N, at, au, av, l int32
	var aw, ax, ay, az, e, aA, O, P, Q, aB, R, aC, aD, aE, S, T int32
	var n, aF, aG, aH, aI, aJ, h, aK, o, w, p, aL, x, aM, aN, aO int32
	var U, y, z, A, aP, q, V, aQ, aR, aS, aT, W, i, B, C, X int32
	var aU, Y, aV, Z, aa, aW, ab, ac, ad, aX, aY, aZ, f, a0, ae, a1 int32
	var a2, a3, D, E, r, F, a4, a5, a6, af, a7, a8, a9, ba, ag, bb int32
	var bc int32
	G = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ah == G {
		t = l0
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto n
	}
	s = H
o:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if aj != 0 {
		t = s
		goto g
	}
	m.StepsLeft = b - 1
	ak = Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = ak
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+196)))
	if am&16 == 0 {
		goto h
	}
	g = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	u = int32(uint32(an&16) >> 4)
	if u != 0 {
		l = u
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+132))
	switch ao {
	case 0:
		l = u
		goto c
	case 1:
		goto q
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+16))
	as = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = as
	k = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	N = base.B2i32(j != L)
	if j == L {
		l = N
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if at != 0 {
		goto s
	}
t:
	j = j - 1
	k = k + (aq<<1&8 ^ 24)
	goto r
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if I != 0 {
		d = I
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if J != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	s = d
	goto o
v:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	goto w
a:
	m.StepsLeft = b
	return
h:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ay != 0 {
		goto x
	}
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if S == 0 {
		goto d
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(S)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = T
d:
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aF&128 == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if aG != 1 {
		goto A
	}
i:
	m.StepsLeft = b - 1
	Fn198(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b
	return
B:
	if l == 0 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	ax = aw | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(ax)
	m.StepsLeft = b
	return
c:
	goto B
q:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+136))
	g = ap
	goto p
s:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	av = Fn226(m, au)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		l = N
		goto c
	}
	goto t
x:
	m.StepsLeft = b - 1
	Fn4647(m, l0+112)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn206(m, e+128, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if O != 0 {
		goto C
	}
D:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Q
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R == Q {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
C:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = P
	goto D
E:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+68))
	h = base.I32_div_s(aI-aJ, int32(28))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	o = -1
	w = 12
	p = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == aK {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+100))
	x = aL + w
	aM = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if uint32(h) < uint32(aM) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if uint32(aN) <= uint32(h) {
		goto G
	}
H:
	U = p
I:
	o = U
	w = w + 16
	p = p + 1
	goto F
J:
	y = o + 1
	z = o<<4 | 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+100))
	q = aP + z
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(h) < uint32(V) {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(Z) <= uint32(h) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(aa+Z*28)+4))
	ab = c + aW
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == -1 {
		goto k
	}
	ad = aa + ac*28
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+26)))
	if aX&6 == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	Fn4647(m, c+aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae == 0 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	y = y - 1
	z = z - 16
	goto K
j:
	goto J
G:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aO) <= uint32(h) {
		U = o
		goto I
	}
	goto H
b:
	m.StepsLeft = b - 1
	Fn198(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	af = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + a6*af - af
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	a8 = a7 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(a8)
	m.StepsLeft = b - 1
	Fn207(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	if F != 0 {
		goto N
	}
O:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	r = E
	F = D
	goto l
Q:
	D = i
	E = B
	goto f
m:
	goto Q
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR*28)+4))
	m.StepsLeft = b - 1
	Fn199(m, l0, c, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = aS + c
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == i {
		r = i
		F = i
		goto l
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X == 0 {
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if aU != 149 {
		D = i
		E = B
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Y
	E = aV
	goto f
M:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
N:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 12716576
	*(*int32)(unsafe.Add(a, _consts[3])) = F
	goto O
P:
	m.StepsLeft = b - 1
	Fn497(m, ag, r)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, aB, d, aC, aD, aE, aF, j, H, k, aG, l, aH, aI int32
	var I, aJ, J, K, L, N, aK, O, aL, n, P, f, o, Q, R, aM int32
	var p, aN, aO, g, S, q, T, U, aP, r, h, s, V, t, aQ, u int32
	var aR, aS, W, aT, X, Y, Z, aU, v, aa, w, aV, x, aW, aX, ab int32
	var aY, ac, ad, ae, af, aZ, a0, a1, ag, a2, a3, e, a4, y, ah, z int32
	var a5, A, a6, a7, ai, a8, aj, ak, al, am, a9, ba, bb, an, i, B int32
	var ao, C, bc, D, bd, be, ap, bf, aq, ar, as, bg, E, at, F, bh int32
	var G, bi, bj, au, bk, av, aw, ax, bl, bm, bn, bo, ay, bp int32
	var bq, br int64
	_, _, _, _, _, _ = aH, aR, aW, a6, bd, bi
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aA == 10 {
		goto c
	}
	d = l0
d:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	aD = Fn5016(m, l1, d, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aF - 7 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aB + 8
	goto d
a:
	m.StepsLeft = b
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	m.StepsLeft = b - 1
	e = m.T0[a3].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = ah + 7
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(z) < uint32(a5) {
		aj = y
		ak = z
		al = ah
		goto i
	}
	A = z
j:
	m.StepsLeft = b - 1
	a6 = Fn5011(m, l1, A, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = A
	al = a8
i:
	am = aj + al
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(am)+19)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ak
	an = e + 16
	m.StepsLeft = b - 1
	i = Fn10596(m, an)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto k
	}
	D = i
l:
	m.StepsLeft = b - 1
	bd = Fn5011(m, l1, D, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bf
	ar = D
	as = ap
m:
	if i != 0 {
		goto n
	}
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = at + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(F) < uint32(bh) {
		av = E
		aw = F
		ax = at
		goto q
	}
	G = F
r:
	m.StepsLeft = b - 1
	bi = Fn5011(m, l1, G, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = G
	ax = bk
q:
	bl = 41
	*(*uint8)(unsafe.Add(a, uint32(av+ax)+16)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = aw
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bn&64 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bo - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = aa + 5
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(w) < uint32(aV) {
		ac = v
		ad = w
		ae = aa
		goto t
	}
	x = w
u:
	m.StepsLeft = b - 1
	aW = Fn5011(m, l1, x, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = x
	ae = aY
t:
	af = ac + ae
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(af)+20)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ad
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = H + 13
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(aG) {
		J = j
		K = k
		L = H
		goto w
	}
	l = k
x:
	m.StepsLeft = b - 1
	aH = Fn5011(m, l1, l, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = I
	K = l
	L = aJ
w:
	N = J + L
	bq = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(N)+21)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = br
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = K
	O = c + 31
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if n < 0 {
		goto y
	}
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aO)
	g = n
	S = O
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = S - 1
	T = 10
	U = base.I32_div_u_s(g, T)
	aP = g - U*T | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aP)
	if 9 < uint32(g) {
		g = U
		S = q
		goto z
	}
	r = q
A:
	h = O - r
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto B
	}
	u = h
C:
	m.StepsLeft = b - 1
	aR = Fn5011(m, l1, u, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = aT
	Y = u
	Z = W
D:
	if h != 0 {
		goto E
	}
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = Y
	goto b
v:
	l = 13
	goto x
y:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(P)
	f = P - n
	o = c + 30
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 10
	R = base.I32_div_u_s(f, Q)
	aM = f - R*Q | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aM)
	p = o - 1
	if 9 < uint32(f) {
		f = R
		o = p
		goto G
	}
	aN = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aN)
	r = p
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = V + h
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(t) < uint32(aQ) {
		X = V
		Y = t
		Z = s
		goto D
	}
	u = t
	goto C
E:
	base.MemoryCopy(m, X+Z+16, r, h)
	goto F
s:
	x = 5
	goto u
h:
	A = 7
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = ao + i
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(C) < uint32(bc) {
		aq = ao
		ar = C
		as = B
		goto m
	}
	D = C
	goto l
n:
	base.MemoryCopy(m, aq+as+16, an, i)
	goto o
p:
	G = 1
	goto r
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, k, v, aL, L, bB, bC, aM, e, aN, aO, w, N, x, aP, bD int32
	var bE, bF, bG, O, P, g, bH, Q, R, S, aQ, aR, aS, T, aT, U int32
	var V, bI, bJ, bK, l, W, bL, bM, X, bN, bO, bP, Y, h, bQ, aU int32
	var aV, Z, aa, aW, aX, bR, bS, aY, y, aZ, z, a0, a1, bT, ab, n int32
	var bU, bV, ac, bW, bX, bY, A, ad, bZ, ae, af, ag, a2, a3, a4, ah int32
	var a5, ai, aj, b0, b1, b2, ak, b3, b4, b5, o, al, b6, b7, am, b8 int32
	var b9, ca, an, i, p, cb, a6, a7, ao, ap, a8, a9, cc, cd, ba, B int32
	var bb, C, bc, ce, bd, aq, cf, ar, q, cg, ch, as, ci, cj, ck, D int32
	var at, cl, au, av, aw, be, bf, bg, ax, bh, ay, r, az, cm, cn, aA int32
	var co, cp, cq, aB, E, aC, cr, cs, ct, cu, aD, s, cv, cw, aE, cx int32
	var cy, cz, F, d, cA, bi, f, cB, aF, t, cC, cD, aG, cE, cF, cG int32
	var j, G, cH, bj, bk, aH, aI, bl, bm, cI, cJ, bn, H, bo, I, bp int32
	var cK, bq, br, aJ, aK, bs, bt, cL, cM, bu, J, bv, K, bw, cN, bx int32
	var cO, cP, by, cQ, u, bz, c, cR, cS int32
	_ = cO
	bA = m.G0
	k = bA - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = v & -8
	L = aL + 24
	if 32769 <= uint32(L) {
		goto G
	}
	aM = k - (aL+39)&-16
	m.G0 = aM
	e = aM
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aO = 16
	w = e + aO
	N = l0 + aO
	x = aN
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = N + x
	if uint32(aP) < uint32(N+v) {
		goto J
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(bF)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bG)
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+260))
	if P != e {
		goto K
	}
L:
	if l1 == 0 {
		goto M
	}
	if l6 == 0 {
		goto N
	}
O:
	l = l2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bL == 8 {
		goto Q
	}
	if W != 0 {
		Y = W
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X != 0 {
		goto R
	}
S:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+32))
	l = bP
	goto P
G:
	m.StepsLeft = b - 1
	bB = Fn4978(m, L)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		e = bB
		goto H
	}
b:
	m.StepsLeft = b
	return 0
J:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(bE)
	x = x + 1
	goto I
a:
	if 32769 <= uint32(L) {
		goto T
	}
r:
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	m.G0 = k + 16
	m.StepsLeft = b
	return c & base.B2i32(cS == 0)
s:
	ad = *(*int32)(unsafe.Add(a, uint32(O)+264))
	if ad != e {
		goto U
	}
V:
	if l1 == 0 {
		goto W
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 0 {
		goto X
	}
	if l6 == 0 {
		goto Y
	}
Z:
	o = l2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if b6 == 8 {
		goto ab
	}
	if al != 0 {
		an = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if am != 0 {
		goto ac
	}
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(o)+32))
	o = ca
	goto aa
K:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if g != bH {
		goto s
	}
	Q = 0
	if g == Q {
		U = Q
		goto u
	}
	R = w
	S = P + 16
	aQ = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aR == aS {
		goto af
	}
	U = aR - aS
u:
	if U != 0 {
		goto s
	}
	goto L
af:
	T = 1
	aT = aQ - T
	if aT != 0 {
		R = R + T
		S = S + T
		aQ = aT
		goto ae
	}
	U = Q
	goto u
M:
	V = 0
	if l5 == V {
		c = V
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn4987(m, 8533591)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bI
	c = V
	goto a
N:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584288, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	if h != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l1
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	a1 = 1
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bT != 0 {
		c = a1
		goto a
	}
	ab = 0
	n = l2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		A = ab
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if bU == 8 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ac != 0 {
		goto ak
	}
al:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+32))
	n = bY
	goto ai
q:
	h = 0
	goto v
am:
	h = Y
	goto v
i:
	goto am
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = bM
	goto i
R:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bN != 1 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bO != 0 {
		Y = 0
		goto i
	}
	goto S
ag:
	if h == l1 {
		goto w
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bQ&1 != 0 {
		goto an
	}
	aY = h
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = base.B2i32(y == l1)
	if y == l1 {
		z = aZ
		goto k
	}
	if y != 0 {
		aY = y
		goto ao
	}
	z = aZ
k:
	a0 = z
ap:
	if a0 != 0 {
		goto w
	}
	goto ah
an:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if aU == 0 {
		goto aq
	}
	aV = aU + 1
	Z = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aV - 1
	aW = 0
	aX = base.B2i32(aa != aW)
	if aa == aW {
		z = aX
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+288))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+Z)))
	if bS != l1 {
		aV = aa
		Z = Z + 4
		goto ar
	}
	z = aX
	goto k
aq:
	a0 = 0
	goto ap
as:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = A
	c = a1
	goto a
e:
	goto as
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = bV
	goto e
ak:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bW != 1 {
		A = ab
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bX != 0 {
		A = ab
		goto e
	}
	goto al
d:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bz)
	c = bz
	goto a
x:
	at = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if at != e {
		goto at
	}
au:
	r = l2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cm == 8 {
		goto aw
	}
	if az != 0 {
		aB = az
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aA != 0 {
		goto ax
	}
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(r)+32))
	r = cq
	goto av
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if g != bZ {
		goto x
	}
	ae = 0
	if g == ae {
		ai = ae
		goto z
	}
	af = w
	ag = ad + 16
	a2 = g
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a3 == a4 {
		goto aA
	}
	ai = a3 - a4
z:
	if ai != 0 {
		goto x
	}
	goto V
aA:
	ah = 1
	a5 = a2 - ah
	if a5 != 0 {
		af = af + ah
		ag = ag + ah
		a2 = a5
		goto az
	}
	ai = ae
	goto z
W:
	aj = 0
	if l5 == aj {
		c = aj
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn4987(m, 8533389)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b0
	c = aj
	goto a
X:
	ak = 0
	if l5 == ak {
		c = ak
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn4987(m, 8414478)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b3
	c = ak
	goto a
Y:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584245, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	goto Z
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	if i == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == p {
		aq = p
		goto C
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cb&1 != 0 {
		goto aB
	}
	ba = i
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bb = base.B2i32(B == p)
	if B == p {
		C = bb
		goto m
	}
	if B != 0 {
		ba = B
		goto aC
	}
	C = bb
m:
	bc = C
aD:
	if bc == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = ce
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aq
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cf != 0 {
		goto d
	}
	ar = 0
	q = l2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		D = ar
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if cg == 8 {
		goto aF
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as != 0 {
		goto aG
	}
aH:
	ck = *(*int32)(unsafe.Add(a, uint32(q)+32))
	q = ck
	goto aE
t:
	i = 0
	goto A
aI:
	i = an
	goto A
j:
	goto aI
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = b7
	goto j
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if b8 != 1 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if b9 != 0 {
		an = 0
		goto j
	}
	goto ad
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bd
	aq = bd
	goto C
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if a6 == 0 {
		goto aJ
	}
	a7 = a6 + 1
	ao = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = a7 - 1
	a8 = 0
	a9 = base.B2i32(ap != a8)
	if ap == a8 {
		C = a9
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+288))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+ao)))
	if cd != p {
		a7 = ap
		ao = ao + 4
		goto aK
	}
	C = a9
	goto m
aJ:
	bc = 0
	goto aD
aL:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = D
	goto d
f:
	goto aL
aF:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = ch
	goto f
aG:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ci != 1 {
		D = ar
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if cj != 0 {
		D = ar
		goto f
	}
	goto aH
D:
	m.StepsLeft = b - 1
	d = Fn3210(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if d != 0 {
		goto aM
	}
	if l5 == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bx = 0
	m.StepsLeft = b - 1
	cO = Fn4445(m, l5, bx, 8572108, k)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	c = bx
	goto a
at:
	cl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if g != cl {
		goto D
	}
	au = 0
	if g == au {
		ay = au
		goto E
	}
	av = w
	aw = at + 16
	be = g
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bf == bg {
		goto aP
	}
	ay = bf - bg
E:
	if ay != 0 {
		goto D
	}
	goto au
aP:
	ax = 1
	bh = be - ax
	if bh != 0 {
		av = av + ax
		aw = aw + ax
		be = bh
		goto aO
	}
	ay = au
	goto E
F:
	if E == 0 {
		goto aQ
	}
	if l6 == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cu != 0 {
		goto d
	}
	aD = 0
	s = l2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		F = aD
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if cv == 8 {
		goto aU
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aE != 0 {
		goto aV
	}
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+32))
	s = cz
	goto aT
y:
	E = 0
	goto F
aX:
	E = aB
	goto F
l:
	goto aX
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = cn
	goto l
ax:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if co != 1 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if cp != 0 {
		aB = 0
		goto l
	}
	goto ay
aQ:
	aC = 0
	if l5 == aC {
		c = aC
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn4987(m, 8533741)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = cr
	c = aC
	goto a
aR:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584329, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	goto aS
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = F
	goto d
g:
	goto aY
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	F = cw
	goto g
aV:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cx != 1 {
		F = aD
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cy != 0 {
		F = aD
		goto g
	}
	goto aW
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	goto d
n:
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if by == 0 {
		u = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	u = cQ
	goto c
aM:
	if l2 != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto n
a1:
	f = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	if f == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cB != 0 {
		goto n
	}
	aF = 0
	t = l2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		j = aF
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if cC == 8 {
		goto a3
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aG != 0 {
		goto a4
	}
a5:
	cG = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = cG
	goto a2
aZ:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bi != 0 {
		goto a1
	}
	goto a0
a6:
	if j == 0 {
		u = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f != G {
		goto a7
	}
a8:
	if d != f {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = cN
	goto c
h:
	goto a6
a3:
	cD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	j = cD
	goto h
a4:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cE != 1 {
		j = aF
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if cF != 0 {
		j = aF
		goto h
	}
	goto a5
a7:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cH&1 != 0 {
		goto bb
	}
	bn = G
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(H == f)
	if H == f {
		I = bo
		goto o
	}
	if H != 0 {
		bn = H
		goto bc
	}
	I = bo
o:
	bp = I
bd:
	if bp == 0 {
		u = d
		goto c
	}
	goto a8
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(G)+272))
	if bj == 0 {
		goto be
	}
	bk = bj + 1
	aH = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bk - 1
	bl = 0
	bm = base.B2i32(aI != bl)
	if aI == bl {
		I = bm
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)+288))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+aH)))
	if cJ != f {
		bk = aI
		aH = aH + 4
		goto bf
	}
	I = bm
	goto o
be:
	bp = 0
	goto bd
a9:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cK&1 != 0 {
		goto bg
	}
	bu = f
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = base.B2i32(J == d)
	if J == d {
		K = bv
		goto p
	}
	if J != 0 {
		bu = J
		goto bh
	}
	K = bv
p:
	bw = K
bi:
	if bw == 0 {
		u = d
		goto c
	}
	goto ba
bg:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if bq == 0 {
		goto bj
	}
	br = bq + 1
	aJ = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = br - 1
	bs = 0
	bt = base.B2i32(aK != bs)
	if aK == bs {
		K = bt
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+288))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+aJ)))
	if cM != d {
		br = aK
		aJ = aJ + 4
		goto bk
	}
	K = bt
	goto p
bj:
	bw = 0
	goto bi
aN:
	c = 0
	goto a
T:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	goto r
	goto r
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aD, d, f, K, aE, x, aF, aG, L, aH, aI, e, y, aJ, aK int32
	var N, O, P, aL, aM, k, z, Q, aN, aO, R, S, T, aP, aQ, g int32
	var U, A, V, aR, aS, W, X, Y, aT, aU, h, Z, aa, B, ab, aV int32
	var aW, ac, ad, ae, aX, aY, l, af, ag, ah, C, ai, aZ, a0, aj, ak int32
	var al, a1, a2, n, o, p, q, r, c, a3, a4, s, a5, D, am, an int32
	var a6, a7, a8, E, a9, ba, t, bb, bc, ao, u, ap, aq, ar, bd, v int32
	var as, at, au, be, bf, av, bg, i, j, F, G, H, I, bh int32
	var bi, bj, w, aw, ax, ay, az, bk, bl, aA, bm, bn, bo, bp, bq, aB int64
	var br, aC int64
	J = 0
	aD = m.G0
	d = aD - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-7) <= 4294967289 {
		goto l
	}
	x = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 4 {
		goto m
	}
	L = 1
	m.StepsLeft = b - 1
	aH = Fn696(m, x, d+28, L)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto e
	}
	F = 9
	G = x
	H = L
	I = 0
f:
	m.StepsLeft = b - 1
	Fn672(m, F, H, 0, I, G)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return
l:
	K = 1
	m.StepsLeft = b - 1
	Fn671(m, K, 6)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		F = K
		G = J
		H = J
		I = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	e = 1
	if f == e {
		n = e
		o = e
		p = e
		q = e
		r = e
		goto d
	}
	y = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aJ - 1 {
	case 0:
		N = 0
		O = e
		goto g
	default:
	case 3:
		goto n
	}
	P = 2
	m.StepsLeft = b - 1
	aL = Fn696(m, y, d+24, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		i = y
		j = P
		goto b
	}
	k = 0
o:
	if uint32(f) < 3 {
		goto p
	}
	z = l0 + 80
	Q = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aN - Q {
	case 0:
		R = Q
		S = 0
		goto h
	default:
	case 3:
		goto q
	}
	T = 3
	m.StepsLeft = b - 1
	aP = Fn696(m, z, d+20, T)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		i = z
		j = T
		goto b
	}
	g = 0
r:
	if f != 3 {
		goto s
	}
	U = g
t:
	Z = U
	aa = 1
u:
	af = Z
	ag = aa
	ah = 1
v:
	n = 1
	o = af
	p = ag
	q = ah
	r = k
d:
	m.StepsLeft = b - 1
	c = Fn972(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	E = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	ba = m.G0
	t = ba - 16
	m.G0 = t
	m.StepsLeft = b - 1
	bb = Fn10417(m, t)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto x
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)))
	aA = bl
y:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	Fn954(m, c, aA)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = E
z:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	if r == 0 {
		goto A
	}
B:
	if o == 0 {
		goto C
	}
D:
	if p == 0 {
		goto E
	}
F:
	if q == 0 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn970(m, c, ao)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = d + 4
	aB = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if uint64(aB-2147483648) <= 18446744069414584319 {
		goto K
	}
	if v != 0 {
		goto L
	}
	aC = aB
M:
	at = base.I32_wrap_i64(aC)
N:
	au = at
O:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	goto c
m:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	goto e
b:
	F = 9
	G = i
	H = j
	I = 1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = O
	goto o
n:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	N = aK
	O = 0
	goto g
Q:
	C = l0 + 128
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aZ - ai {
	case 0:
		aj = ai
		ak = 0
		goto i
	default:
	case 3:
		goto R
	}
	al = 6
	m.StepsLeft = b - 1
	a1 = Fn696(m, C, d+8, al)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		i = C
		j = al
		goto b
	}
	n = 0
	o = g
	p = h
	q = l
	r = k
	goto d
S:
	B = l0 + 112
	ab = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aV - ab {
	case 0:
		ac = 0
		ad = ab
		goto j
	default:
	case 3:
		goto T
	}
	ae = 5
	m.StepsLeft = b - 1
	aX = Fn696(m, B, d+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		i = B
		j = ae
		goto b
	}
	l = 0
U:
	if f == 6 {
		goto Q
	}
	af = g
	ag = h
	ah = l
	goto v
s:
	A = l0 + 96
	V = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aR - V {
	case 0:
		W = V
		X = 0
		goto k
	default:
	case 3:
		goto V
	}
	Y = 4
	m.StepsLeft = b - 1
	aT = Fn696(m, A, d+16, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		i = A
		j = Y
		goto b
	}
	h = 0
W:
	if 5 <= uint32(f) {
		goto S
	}
	Z = g
	aa = h
	goto u
p:
	U = 1
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	g = R
	goto r
q:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	R = 0
	S = aO
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	h = W
	goto W
V:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	W = 0
	X = aS
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	l = ad
	goto U
T:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = aW
	ad = 0
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	n = aj
	o = g
	p = h
	q = l
	r = k
	goto d
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = 0
	ak = a0
	goto i
w:
	a4 = m.G0
	s = a4 - 16
	m.G0 = s
	m.StepsLeft = b - 1
	a5 = Fn10417(m, s)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto X
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)))
	w = bj
Y:
	m.G0 = s + 16
	D = 0
	m.StepsLeft = b - 1
	Fn951(m, w, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	aw = 86400
	ax = base.I64_rem_s(w, aw)
	ay = ax>>63&aw + ax
	am = base.I32_wrap_i64(ay)
	an = 60
	a6 = base.I32_rem_u_s(am, an)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(a6)
	a7 = base.I32_div_u_s(am, int32(3600))
	az = base.I64_extend_i32_u(a7)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	a8 = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), an)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(a8)
	ao = 0
	goto z
X:
	m.StepsLeft = b - 1
	bi = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	w = bi
	goto Y
x:
	m.StepsLeft = b - 1
	bk = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	aA = bk
	goto y
A:
	bn = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bn
	goto B
C:
	bo = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bo
	goto D
E:
	bp = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	goto F
G:
	bq = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq
	goto H
I:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(u) < 70 {
		goto Z
	}
	if 100 < uint32(u) {
		ar = u
		goto aa
	}
	ap = 1900
ab:
	aq = ap + u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = aq
aa:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(ar)
	goto J
Z:
	ap = 2000
	goto ab
K:
	as = 0
	if v == as {
		at = as
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	au = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	br = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aC = br
	goto M
P:
	av = 0
	m.StepsLeft = b - 1
	Fn10345(m, av, 2, 8472932, av)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, R, c, k, S, p, T, U, A, V, W, q, X, Y, B, Z int32
	var aa, r, ab, ac, C, D, ad, E, l, s, d, ae, af, ag, t, ah int32
	var ai, aj, u, ak, e, al, am, F, an, G, v, ao, ap, H, aq, ar int32
	var I, g, n, as, at, au, av, aw, J, K, h, L, i, N, ax, o int32
	var j, ay, O, az, aA, aB, aC, P, Q, w, x, y, z, aD int32
	_ = aw
	f = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 11
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 4 <= uint32(k) {
		goto o
	}
	if k == 0 {
		l = f
		goto b
	}
	p = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T == 4 {
		goto p
	}
	A = 1
	m.StepsLeft = a - 1
	V = Fn696(m, p, c+12, A)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		P = p
		Q = A
		goto g
	}
q:
	if k == 1 {
		l = f
		goto b
	}
	q = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if X == 4 {
		goto r
	}
	B = 2
	m.StepsLeft = a - 1
	Z = Fn696(m, q, c+8, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		P = q
		Q = B
		goto g
	}
s:
	if k != 3 {
		l = f
		goto b
	}
	r = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ab == 6 {
		goto t
	}
	C = 3
	m.StepsLeft = a - 1
	D = Fn689(m, r, C)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D != 0 {
		E = D
		goto h
	}
	w = 4
	x = r
	y = C
	z = 9
i:
	m.StepsLeft = a - 1
	Fn672(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn671(m, 0, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		w = 0
		x = f
		y = f
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
g:
	w = 0
	x = P
	y = Q
	z = 9
	goto i
b:
	s = 0
	m.StepsLeft = a - 1
	d = Fn1268(m, l, s)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = ag & 48
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.B2i32(af != 0) & base.B2i32(t != 16) & base.B2i32(uint32(d) < 9)
	m.StepsLeft = a - 1
	ah = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ah
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aj != 0 {
		goto u
	}
	if t != 0 {
		goto v
	}
	I = 9377616
w:
	g = s
	n = I
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 64 {
		goto d
	}
	as = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if as == 0 {
		goto e
	}
	if g != 34 {
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if au&2 == 0 {
		goto e
	}
j:
	m.StepsLeft = a - 1
	Fn1282(m, n, g, 1, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	g = g + 1
	n = n + 12
	goto x
p:
	U = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	goto q
r:
	Y = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = Y
	goto s
h:
	l = E + 16
	goto b
t:
	ac = *(*int32)(unsafe.Add(b, uint32(r)))
	E = ac
	goto h
z:
	aw = base.B2i32(d == 1)
	if d == 1 {
		goto A
	}
	J = 64
B:
	if d == 1 {
		goto C
	}
	K = 30
D:
	h = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == K {
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(u+h<<2)))
	if L == 9224064 {
		goto k
	}
	i = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == J {
		goto k
	}
	N = L + i<<2
	ax = *(*int32)(unsafe.Add(b, uint32(N)))
	if ax == 9224320 {
		goto l
	}
	o = 4
	j = i<<6 | h<<12
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 772 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(b, uint32(N)))
	O = ay + o
	az = *(*int32)(unsafe.Add(b, uint32(O)))
	if az == 0 {
		goto c
	}
	if j != 34 {
		goto H
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aB&2 == 0 {
		goto c
	}
m:
	m.StepsLeft = a - 1
	Fn1282(m, O-4, j, d, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	o = o + 12
	j = j + 1
	goto G
u:
	if t == 48 {
		goto I
	}
	u = 9315536
J:
	if uint32(d) < 2 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[13])))
	e = s
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 256 {
		goto d
	}
	if e != 34 {
		goto L
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if am&2 == 0 {
		goto f
	}
n:
	F = 4
	an = *(*int32)(unsafe.Add(b, uint32(ak+int32(uint32(e)>>(uint(F)%32))&268435452)))
	G = 63
	v = int32(*(*uint16)(unsafe.Add(b, uint32(an+e&G<<1))))
	ao = *(*int32)(unsafe.Add(b, uint32(u+int32(uint32(v)>>10)&60)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+int32(uint32(v)>>(uint(F)%32))&252)))
	H = ap + v&G*12
	aq = *(*int32)(unsafe.Add(b, uint32(H)+4))
	if aq == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1282(m, H, e, d, l1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	e = e + 1
	goto K
I:
	u = 9315408
	goto J
L:
	if e != 39 {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if al&1 != 0 {
		goto n
	}
	goto f
v:
	I = 9312368
	goto w
y:
	if g != 39 {
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if at&1 != 0 {
		goto j
	}
	goto e
A:
	J = 4
	goto B
C:
	K = 1
	goto D
k:
	h = h + 1
	goto E
l:
	i = i + 1
	goto F
H:
	if j != 39 {
		goto m
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aA&1 != 0 {
		goto m
	}
	goto c
	goto c
}
func Fn1420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aa, c, o, ab, ac, ad, C, D, ae, E, af, p, ag, i, ah int32
	var F, G, ai, q, aj, H, ak, al, am, j, an, ao, I, ap, aq, ar int32
	var k, as, at, J, K, au, r, L, s, av, aw, ax, ay, N, az, O int32
	var l, t, P, v, aA, w, aB, aC, Q, aD, R, S, T, aE, aF, x int32
	var aG, y, d, e, aH, aI, aJ, n, aK, aL, h, aM, U, V, W, X int32
	var aN, aO, z, A, aP, g, aQ, aR, aS, aT, aU, aV, u, Y, aW, Z int32
	var aX, f int32
	_, _ = aw, aB
	B = 0
	aa = m.G0
	c = aa - 4112
	m.G0 = c
	o = l2 + l3
	if base.B2i32(l5&15 == B)|base.B2i32(base.I32_popcnt(l5) != 1) == B {
		goto i
	}
	E = -1
	if l1 == 0 {
		f = E
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af == 0 {
		f = E
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 0
	m.StepsLeft = b - 1
	p = Fn4987(m, l1+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		goto d
	}
	F = 58
	m.StepsLeft = b - 1
	G = Fn10588(m, i, F)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == F {
		goto k
	}
	q = 0
l:
	if q != 0 {
		goto m
	}
	H = 0
n:
	m.StepsLeft = b - 1
	ak = Fn1421(m, i, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ap = Fn1422(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if k == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if as&64 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	J = at - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto c
	}
	K = k
q:
	m.StepsLeft = b - 1
	Fn4930(m, K)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	f = -1
b:
	m.G0 = c + 4112
	m.StepsLeft = b
	return f
i:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ab == 1 {
		goto r
	}
s:
	C = 0
	if l1 != 0 {
		goto t
	}
	D = C
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(ae)
	f = C
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return 0
t:
	D = l1 + 16
	goto u
v:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if x != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	g = aP
x:
	m.StepsLeft = b - 1
	aQ = Fn4987(m, g+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if aS == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	aV = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(aV)
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y&64 != 0 {
		f = u
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		f = u
		goto b
	}
	if Y&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = u
	goto b
d:
	goto v
k:
	q = G
	goto l
m:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aj)
	H = q + 1
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if r == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if L == 0 {
		l = r
		goto e
	}
	s = L + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if uint32(av) <= uint32(s) {
		goto C
	}
	N = r
D:
	az = 58
	*(*uint8)(unsafe.Add(a, uint32(N+s+15))) = uint8(az)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	l = O
e:
	m.StepsLeft = b - 1
	t = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto E
	}
	w = t
F:
	m.StepsLeft = b - 1
	aB = Fn5011(m, c+4104, w, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = w
	T = aD
G:
	if t != 0 {
		goto H
	}
I:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = S
	i = H
	goto j
o:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if j == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I == 0 {
		K = j
		goto q
	}
	goto c
B:
	l = 0
	goto e
C:
	m.StepsLeft = b - 1
	aw = Fn5011(m, c+4104, s, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	N = ay
	goto D
E:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = P + t
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if uint32(v) < uint32(aA) {
		R = l
		S = v
		T = P
		goto G
	}
	w = v
	goto F
H:
	base.MemoryCopy(m, R+T+16, c, t)
	goto I
w:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(x+aG)+16)) = uint8(y)
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if d == y {
		A = y
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if uint32(aH) <= uint32(e) {
		goto J
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4983(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aL & -513
	z = n
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
	A = z
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 0
	g = A
	goto x
J:
	A = d
	goto f
g:
	m.StepsLeft = b - 1
	h = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(U) {
		goto K
	}
	V = U
L:
	W = V + 1
	if W != 0 {
		goto M
	}
N:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		z = h
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO - 1
	z = h
	goto h
K:
	V = e
	goto L
M:
	X = 16
	base.MemoryCopy(m, h+X, d+X, W)
	goto N
y:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4930(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	f = u
	goto b
}
func Fn1655(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, V, c, F, u, W, l, X, Y, G, Z, aa, ab, v, w, x int32
	var H, ac, n, o, ad, ae, I, p, J, h, f, g, y, af, ag, ah int32
	var z, ai, A, B, aj, ak, K, al, L, am, i, N, O, C, an, ao int32
	var ap, j, D, P, aq, ar, E, as, d, q, at, au, k, av, aw, ax int32
	var Q, r, ay, az, aA, R, S, aB, e, aC, aD, T, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, s, aM, aN, U, aO int32
	t = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	F = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u) <= uint32(F) {
		goto i
	}
	l = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 4 {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	Z = Fn696(m, l, c+12, G)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto e
	}
	v = l
	w = 9
	x = G
f:
	H = 0
	m.StepsLeft = b - 1
	Fn672(m, w, x, H, H, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	n = u - 1
	o = n << 2
	if 32769 <= uint32(o) {
		goto l
	}
	I = c - (o+15)&-16
	m.G0 = I
	p = I
m:
	J = l0 - -64
	h = p
	f = J
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != n {
		goto o
	}
p:
	i = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == n {
		goto r
	}
	N = J + i<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if O != 1 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	aG = Fn1656(m, aE, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = aG
t:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM != 0 {
		goto b
	}
	if s != 0 {
		goto u
	}
v:
	i = i + 1
	goto q
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		v = t
		w = F
		x = t
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ab&8 == 0 {
		goto k
	}
	v = l
	w = 10
	x = u
	goto f
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	goto e
l:
	m.StepsLeft = b - 1
	ad = Fn4978(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = ad
	goto m
d:
	h = h + 4
	f = f + 16
	g = g + 1
	goto n
b:
	if uint32(o) < 32769 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
w:
	if y != 6 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A == 0 {
		goto d
	}
	B = A
y:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	ak = Fn10596(m, B+16)
	a = m.M
	b = m.StepsLeft
	if aj == ak {
		goto d
	}
z:
	if g != 0 {
		goto A
	}
	K = 27
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if al == 6 {
		goto C
	}
	L = K
D:
	m.StepsLeft = b - 1
	Fn677(m, g+2, L, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	m.StepsLeft = b - 1
	Fn4473(m, 8499927, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y != 7 {
		goto w
	}
	if g != 0 {
		goto F
	}
	if 1 < uint32(n) {
		goto E
	}
	goto p
F:
	m.StepsLeft = b - 1
	Fn677(m, g+2, 5, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
x:
	if y == 1 {
		goto G
	}
	m.StepsLeft = b - 1
	z = Fn689(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		B = z
		goto y
	}
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto d
A:
	K = 5
	goto B
C:
	L = 16
	goto D
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aN&64 != 0 {
		goto H
	}
	U = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto b
J:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	m.StepsLeft = b - 1
	aK = Fn1656(m, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = aK
	goto t
s:
	if O != 7 {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(N)))
	an = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+20))
	j = ao
	D = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto v
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if P == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 6 {
		goto L
	}
	m.StepsLeft = b - 1
	E = Fn4668(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if E == 0 {
		e = 0
		goto c
	}
	d = E
	q = E
M:
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	au = Fn10596(m, q+16)
	a = m.M
	b = m.StepsLeft
	if at != au {
		goto N
	}
	m.StepsLeft = b - 1
	r = Fn1656(m, aq, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		e = r
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		e = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		e = r
		goto c
	}
	S = r
O:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = S
c:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if aC != 0 {
		goto b
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD&64 != 0 {
		goto P
	}
	T = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto b
h:
	j = j + (an<<1&8 ^ 24)
	D = D - 1
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	d = 0
	q = ar
	goto M
N:
	k = 0
	m.StepsLeft = b - 1
	Fn679(m, 2, 8447528, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		e = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q == 0 {
		S = k
		goto O
	}
	e = k
	goto c
P:
	T = 6
	goto Q
H:
	U = 6
	goto I
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, ao, n, L, N, ap, d, p, aq, q, O, ar int32
	var r, P, as, at, au, Q, e, s, av, t, R, aw, S, T, ax, ay int32
	var U, f, u, v, az, g, w, aA, aB, aC, aD, aE, aF, V, c, x int32
	var aG, o, aH, aI, h, i, aJ, aK, y, aL, W, z, A, B, X, Y int32
	var Z, C, aa, D, aM, aN, aO, aP, aQ, aR, aS, ab, j, E, aT, ac int32
	var aU, aV, k, l, aW, aX, F, aY, ad, G, H, I, ae, af, ag, J int32
	var ah, K, aZ, a0, ai int32
	var a1, a2, a3, a4 float64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 7 {
		goto p
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch al - 2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	am = Fn694(m, l3, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch am {
	case 0:
		goto i
	default:
	case 2:
		goto r
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	N = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap != 4 {
		goto s
	}
	e = N
	s = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 0 {
		goto j
	}
	if t == 10 {
		goto u
	}
	S = e
	T = t
v:
	if T != 4 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == ay {
		goto e
	}
j:
	if av&4 != 0 {
		goto w
	}
	U = 24
x:
	e = e + U
	s = s - 1
	goto t
p:
	m.StepsLeft = b - 1
	Fn677(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch az - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	c = v
	x = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aH - 4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
h:
	m.StepsLeft = b - 1
	aO = Fn4702(m, l1, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		goto a
	}
c:
	goto e
r:
	m.StepsLeft = b - 1
	Fn677(m, 3, 2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	goto e
s:
	d = N
	p = L
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 0 {
		goto l
	}
	if q == 10 {
		goto F
	}
	r = q
	P = d
G:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as != r {
		goto l
	}
	if uint32(r) < 4 {
		goto k
	}
	m.StepsLeft = b - 1
	at = Fn4708(m, l1, P)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto k
	}
l:
	if aq&4 != 0 {
		goto H
	}
	Q = 24
I:
	d = d + Q
	p = p - 1
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	r = ar
	P = O + 8
	goto G
H:
	Q = 16
	goto I
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	T = aw
	goto v
w:
	U = 16
	goto x
z:
	j = v
	E = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ac != 6 {
		goto K
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == l {
		goto g
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if aW <= 57 {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if F != aY {
		goto f
	}
	ad = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = k + ad
	I = l + ad
	ae = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if af == ag {
		goto O
	}
	K = af - ag
m:
	if K != 0 {
		goto f
	}
	goto g
y:
	g = v
	w = u
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch aB {
	case 0:
		goto n
	default:
	case 4:
		goto Q
	}
	m.StepsLeft = b - 1
	aC = Fn4702(m, l1, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto e
	}
n:
	if aA&4 != 0 {
		goto R
	}
	V = 24
S:
	g = g + V
	w = w - 1
	goto P
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE != aF {
		goto n
	}
	goto e
R:
	V = 16
	goto S
a:
	if aG&4 != 0 {
		goto T
	}
	ab = 24
U:
	c = c + ab
	x = x - 1
	goto A
V:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != aS {
		goto a
	}
	goto c
W:
	a4 = *(*float64)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(a4, base.F64_convert_i32_s(aQ)) != 0 {
		goto c
	}
	goto a
D:
	if o != 6 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == i {
		goto c
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if aJ <= 57 {
		goto X
	}
Y:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y != aL {
		goto a
	}
	W = 16
	z = 0
	if y == z {
		D = z
		goto o
	}
	A = h + W
	B = i + W
	X = y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Y == Z {
		goto aa
	}
	D = Y - Z
o:
	if D != 0 {
		goto a
	}
	goto c
C:
	switch o - 4 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		goto h
	}
B:
	switch o - 4 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		goto h
	}
ab:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(a3, base.F64_convert_i32_s(aI)) != 0 {
		goto a
	}
	goto c
ac:
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(a1, a2) != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	aM = Fn4733(m, h, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto a
	}
	goto c
X:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if aK < 58 {
		goto ad
	}
	goto Y
aa:
	C = 1
	aa = X - C
	if aa != 0 {
		A = A + C
		B = B + C
		X = aa
		goto Z
	}
	D = z
	goto o
T:
	ab = 16
	goto U
f:
	if aT&4 != 0 {
		goto ae
	}
	ai = 24
af:
	j = j + ai
	E = E - 1
	goto J
K:
	if ac == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aU = Fn4702(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		goto g
	}
	goto f
ag:
	m.StepsLeft = b - 1
	aZ = Fn4733(m, k, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto g
	}
	goto f
L:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if aX < 58 {
		goto ag
	}
	goto M
O:
	J = 1
	ah = ae - J
	if ah != 0 {
		H = H + J
		I = I + J
		ae = ah
		goto N
	}
	K = G
	goto m
ae:
	ai = 16
	goto af
}
func Fn2029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aw, e, Q, ax, B, f, ay, az, l, aA, R, S, C, D, T int32
	var U, aB, aC, V, n, W, o, X, aD, E, Y, F, aE, aF, p, q int32
	var r, s, t, aG, G, H, aH, I, aI, aJ, aK, i, J, u, Z, aa int32
	var ab, ac, ad, aL, aM, ae, aN, af, v, j, d, aO, aP, aQ, aR, w int32
	var ag, k, aS, aT, aU, ah, aV, ai, aW, aj, ak, x, aX, aY, y, aZ int32
	var al, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, c, am, z, ba, K int32
	var bb, an, bc, bd, be, bf, ao, bg, L, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, N, ap, aq, O, ar, as, at, bt, bu, A, bv int32
	var bw, bx, by, g, bz, au, bA, bB, bC, bD, bE, P, bF, bG, bH, av int32
	var bI, bJ, bK int32
	_, _, _, _, _, _, _ = aQ, a4, a8, bi, bl, bp, bI
	h = 0
	aw = m.G0
	e = aw - 32
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q&-2 != 2 {
		goto l
	}
	B = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 8 {
		goto m
	}
	E = f
n:
	Y = 1
	if E != 0 {
		goto o
	}
	p = Y
	q = 18
	r = h
	s = B
	t = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, t, p, r, q, s)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aH != 7 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	i = aJ
	J = aK
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto r
	}
	Z = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+Z))))
	if aa != Z {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	if ac != ad {
		goto t
	}
	ae = ab
u:
	aN = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	af = int32(int64(u) | int64(int32(1)<<(uint(aN-1)%32)))
v:
	i = i + (aI<<1&8 ^ 24)
	J = J - 1
	u = af
	goto q
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		p = 0
		q = h
		r = h
		s = h
		t = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = Y
	q = 0
	r = aF + 16
	s = B
	t = 3
	goto c
e:
	F = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 7 {
		goto p
	}
	p = 2
	q = 6
	r = h
	s = F
	t = 9
	goto c
m:
	if f == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if l == f {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aA&1 != 0 {
		goto w
	}
	V = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(n == f)
	if n == f {
		o = W
		goto f
	}
	if n != 0 {
		V = n
		goto x
	}
	o = W
f:
	X = o
y:
	if X != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	E = aD
	goto n
w:
	R = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if R == 0 {
		goto z
	}
	S = R + 1
	C = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = S - 1
	T = 0
	U = base.B2i32(D != T)
	if D == T {
		o = U
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+288))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+C)))
	if aC != f {
		S = D
		C = C + 4
		goto A
	}
	o = U
	goto f
z:
	X = 0
	goto y
j:
	if v != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 8443300, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
d:
	v = 0
	goto j
r:
	v = u
	goto j
s:
	if aa == 0 {
		af = u
		goto v
	}
	goto d
t:
	m.StepsLeft = b - 1
	aL = Fn4717(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = aM
	goto u
B:
	j = G - 8
	m.StepsLeft = b - 1
	d = Fn2001(m, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == -1 {
		goto C
	}
	w = H - 16
	ag = H - 12
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS&4 != 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = ai + (aW|d)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto g
	}
	x = ak + ai
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if d == aX {
		goto F
	}
G:
	aj = x + 12
	goto E
C:
	aP = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aQ = Fn506(m, aP, 8527480, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
H:
	if y != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	a8 = Fn718(m, l1, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 0
	am = c - 52
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	z = c - 56
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	if Q != 2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = 1
k:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	be = Fn1996(m, bd, d, v, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	bp = Fn4550(m, bo, d, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-12))) = d
	*(*int32)(unsafe.Add(a, uint32(c-16))) = w
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	N = 0
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if N < ap {
		goto M
	}
	aq = N
N:
	O = 12640028
	ar = aq + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ar - 1
	if as == 0 {
		A = N
		goto P
	}
	at = O + 8
	bt = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if bt != bs {
		O = at
		ar = as
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	A = bu
P:
	*(*int32)(unsafe.Add(a, uint32(c-20))) = A
	if A == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if bv == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if bw&65 != 1 {
		goto h
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(H-8))) = uint8(bx)
h:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if by != 11760596 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn2030(m, j)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if au == 0 {
		goto Q
	}
	av = au
R:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	m.StepsLeft = b - 1
	bI = Fn4550(m, av, base.I32_rotl(z, int32(29)), e+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = g
	goto b
i:
	goto H
g:
	y = 0
	goto i
D:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aT) <= uint32(d) {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ah = aU + d<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if aV != 0 {
		y = ah
		goto i
	}
	goto g
F:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aY == 0 {
		y = x
		goto i
	}
	goto G
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	al = aZ - 56
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	a1 = Fn2001(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == d {
		goto S
	}
	m.StepsLeft = b - 1
	Fn2004(m, w, al)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto J
S:
	a3 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	a4 = Fn506(m, a3, 8596737, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
K:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c-32))) = an
	*(*int32)(unsafe.Add(a, uint32(c-36))) = bb
	*(*int32)(unsafe.Add(a, uint32(c-40))) = K
	if an&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
	goto k
L:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	L = bg
U:
	if L == 4 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	bl = Fn506(m, bk, 8556433, L)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
T:
	L = 3
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	bi = Fn506(m, bh, 8596737, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
M:
	aq = ap
	goto N
Q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	if bA&1 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bD = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	P = bD
X:
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = P
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	m.StepsLeft = b - 1
	Fn4504(m, P, 4, 0, bF&1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+136))
	av = bH
	goto R
W:
	m.StepsLeft = b - 1
	bB = Fn4928(m, 44)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	P = bB
	goto X
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, b, c, g, l, n, o, P, p, q, Q, R, r, s, t, S int32
	var u, T, U, v, w, x, y, V, z, A, W, X, B, Y, Z, C int32
	var D, aa, E, F, ab, ac, f, h, G, ad, i, j, ae, af, ag, H int32
	var I, J, K, L, N, ah, O, ai, aj, ak, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = l3
	c = 0
	g = k
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	switch g {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		goto b
	}
	if b == 8722 {
		goto i
	}
	h = b
j:
	G = h - 65377
	if uint32(G) <= 62 {
		goto k
	}
	i = h
l:
	m.StepsLeft = e - 1
	j = Fn10694(m, i, -127570, 12481152, 65510, 63785, 12439344, 40865, -16416, 12429232, 8207, -334, 12427344, 939, 167, 13261)
	a = m.M
	e = m.StepsLeft
	if j == 65535 {
		goto d
	}
	if g != 2 {
		goto m
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + J
	K = 94
	L = base.I32_div_u_s(j&65535, K)
	N = 33
	ah = L + N
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + J
	ai = j - L*K + N
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ai)
	d = c + 2
a:
	m.StepsLeft = e
	return base.I32_extend8_s(d)
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak - base.I32_extend8_s(c)
	d = 255
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj - base.I32_extend8_s(c)
	d = 254
	goto a
h:
	if uint32(b) <= 127 {
		goto n
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(aa+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	E = c + 4
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 2118789147
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 4
	d = E
	goto a
g:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto p
	}
	r = 0
q:
	if r != 0 {
		goto d
	}
	if uint32(b) <= 127 {
		goto r
	}
	if b != 8254 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + A
	W = 126
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(W)
	d = c + A
	goto a
f:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto t
	}
	l = 0
u:
	if l != 0 {
		goto d
	}
	if uint32(b) <= 127 {
		goto v
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(P+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	p = c + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 165 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2118789147
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 4
	d = p
	goto a
t:
	l = base.B2i32(uint32(b) <= 27)
	goto u
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + o
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	d = c + o
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1548363803
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + 4
	d = p
	goto a
p:
	r = base.B2i32(uint32(b) <= 27)
	goto q
r:
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(S+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(U)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + w
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(b)
	d = c + w
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + t
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	d = c + t
	goto a
s:
	if b != 165 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + y
	V = 92
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(V)
	d = c + y
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(X+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Z)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + D
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(b)
	d = c + D
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = 1548363803
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 4
	d = E
	goto a
i:
	h = 65293
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[27])))
	i = ad
	goto l
m:
	if uint32(l2) < uint32(f+3) {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ae)
	af = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + H
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	b = i
	c = c + H
	g = I
	goto e
}
func Fn2855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, N, O, aq, P, Q, R, S, T, U, V, W, ar, i, as int32
	var at, au, X, c, k, av, aw, f, Y, ax, ay, g, az, d, j, Z int32
	var l, n, o, p, aA, aB, aa, ab, q, aC, aD, ac, r, s, t, u int32
	var aE, aF, ad, ae, v, aG, w, af, x, y, z, A, aH, aI, ag, ah int32
	var B, aJ, aK, aL, ai, aj, C, D, E, F, aM, aN, ak, al, G, am int32
	var H, I, J, K, aO, aP, an, ao, L, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, ap int32
	var bk, bl, bm, bn int64
	_, _, _ = bc, be, bf
	h = m.G0
	e = h + -64
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(N) {
		goto n
	}
	if N == 0 {
		goto f
	}
	Q = l0 + 48
	R = 7
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == R {
		goto o
	}
	if S == 1 {
		goto f
	}
	T = 9
	U = Q
	V = R
	W = 1
p:
	m.StepsLeft = b - 1
	Fn672(m, T, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
q:
	m.G0 = e - -64
	m.StepsLeft = b
	return
b:
	ap = 0
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(ap)
	base.MemoryFill(m, int32(12624220), ap, int32(40))
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	m.StepsLeft = b - 1
	Fn4474(m, 8415099, h+-48)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
e:
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	if aX == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1351(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a1 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	bk = *(*int64)(unsafe.Add(a, _consts[34]))
	bl = *(*int64)(unsafe.Add(a, _consts[35]))
	a6 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	a7 = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 775
	*(*int32)(unsafe.Add(a, _consts[33])) = a7
	m.StepsLeft = b - 1
	a9 = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 775
	*(*int32)(unsafe.Add(a, _consts[35])) = a9
	m.StepsLeft = b - 1
	Fn1350(m, 12725952)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 12726040
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = a6
	be = 12726032
	bm = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = bl
	bf = 12725952
	bn = *(*int64)(unsafe.Add(a, _consts[33]))
	bg = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[34])) = bk
	*(*int32)(unsafe.Add(a, _consts[33])) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bg
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bm
	m.StepsLeft = b - 1
	bh = Fn4510(m, h+-16, h+-32)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	goto b
f:
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(aW)
	goto e
o:
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(as)
	if i == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+20))
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	X = 0
	c = au
	k = at
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if av&4 != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aw
	Y = c + 24
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ax == 0 {
		goto d
	}
	if f == 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto x
	}
	d = f + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch j - 77 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	switch j - 109 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	if base.B2i32(j != 85)&base.B2i32(j != 117)|base.B2i32(g != 19) != 0 {
		goto c
	}
	Z = 8532216
	if d == Z {
		goto y
	}
	l = d
	n = Z
	o = 19
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto A
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[12]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[12]))))
	if aa == ab {
		l = l + p
		n = n + p
		o = o - p
		goto z
	}
	q = aa - ab
i:
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn2856(m, c, 4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != -1 {
		goto d
	}
	goto b
n:
	O = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		P = 0
		T = O
		U = P
		V = 0
		W = P
		goto p
	}
a:
	m.StepsLeft = b
	return
u:
	f = X
	Y = c + 16
	goto v
d:
	X = f
	c = Y
	k = k - 1
	goto t
w:
	m.StepsLeft = b - 1
	Fn4474(m, 8414974, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn4474(m, 8415015, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	aU = Fn2856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto b
	}
	goto d
C:
	m.StepsLeft = b - 1
	aS = Fn2856(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	goto d
h:
	if g != 13 {
		goto c
	}
	am = 8532249
	if d == am {
		goto D
	}
	H = d
	I = am
	J = 13
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto F
	}
	K = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[12]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[12]))))
	if an == ao {
		H = H + K
		I = I + K
		J = J - K
		goto E
	}
	L = an - ao
j:
	if L != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn2856(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto d
	}
	goto b
g:
	if g == 16 {
		goto G
	}
	w = g
H:
	if w == 14 {
		goto I
	}
	ai = w
J:
	if ai != 24 {
		goto c
	}
	aj = 8431232
	if d == aj {
		goto K
	}
	C = d
	D = aj
	E = 24
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto M
	}
	F = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[12]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[12]))))
	if ak == al {
		C = C + F
		D = D + F
		E = E - F
		goto L
	}
	G = ak - al
k:
	if G == 0 {
		goto C
	}
	goto c
y:
	q = 0
	goto i
A:
	q = 0
	goto i
G:
	ac = 8452775
	if d == ac {
		goto N
	}
	r = d
	s = ac
	t = 16
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto P
	}
	u = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[12]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[12]))))
	if ad == ae {
		r = r + u
		s = s + u
		t = t - u
		goto O
	}
	v = ad - ae
l:
	if v == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = aG
	goto H
N:
	v = 0
	goto l
P:
	v = 0
	goto l
I:
	af = 8440200
	if d == af {
		goto Q
	}
	x = d
	y = af
	z = 14
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto S
	}
	A = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[12]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[12]))))
	if ag == ah {
		x = x + A
		y = y + A
		z = z - A
		goto R
	}
	B = ag - ah
m:
	if B == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = aL
	goto J
Q:
	B = 0
	goto m
S:
	B = 0
	goto m
T:
	m.StepsLeft = b - 1
	aJ = Fn2856(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto d
	}
	goto b
K:
	G = 0
	goto k
M:
	G = 0
	goto k
D:
	L = 0
	goto j
F:
	L = 0
	goto j
r:
	aY = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn4470(m, aY, 8546063, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
s:
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn4470(m, a3, 8579843, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, c, i, A, aa, B, ab, ac, l, ad, ae, af, ag, C, D int32
	var E, F, n, o, ah, G, ai, p, q, r, s, aj, H, I, ak, J int32
	var t, u, al, am, d, v, j, K, w, L, an, N, ao, ap, aq, ar int32
	var as, O, e, at, g, au, av, aw, P, ax, Q, x, ay, az, aA, R int32
	var aB, S, aC, T, U, aD, aE, h, aF, aG, V, aH, aI int32
	var y, aJ, z, k float64
	var W, X, Y int64
	f = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto l
	}
	B = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 9 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != 0 {
		goto o
	}
	D = 14
p:
	E = 1
	if C != 0 {
		goto q
	}
	F = 9
r:
	p = F
	q = B
	r = D
	s = E
d:
	m.StepsLeft = b - 1
	Fn672(m, p, s, 0, r, q)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8537160, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
e:
	if base.F64_lt(k, float64(0)) != 0 {
		u = 0
		goto f
	}
	if base.F64_ge(k, float64(1.844674407370955e+13)) != 0 {
		u = 0
		goto f
	}
	W = base.I64_trunc_sat_f64_u(base.F64_mul(k, float64(1e+06)))
	X = 1000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W - Y*X
	u = c + 24
f:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = m.G0
	d = am - 80
	m.G0 = d
	v = 0
	base.MemoryFill(m, d+12, v, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	if t != 0 {
		goto t
	}
	j = v
u:
	if j != 0 {
		goto v
	}
	K = v
w:
	w = c + 16
	if w != 0 {
		goto x
	}
	L = 0
y:
	an = K | L
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
	m.StepsLeft = b - 1
	N = Fn3129(m, n, 7, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if N == 0 {
		goto z
	}
	O = N
A:
	m.G0 = d + 80
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if at == 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if au != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4648(m, g+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax&64 != 0 {
		goto C
	}
	Q = 262
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x)+64)))
	aA = az | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+64)) = uint16(aA)
E:
	m.StepsLeft = b - 1
	Fn3053(m, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		goto s
	}
	if i == 3 {
		goto F
	}
	J = 0
G:
	t = J
	k = z
	goto e
H:
	aJ = *(*float64)(unsafe.Add(a, uint32(o)))
	z = aJ
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	t = I
	k = base.F64_convert_i32_s(ak)
	goto e
I:
	if i == 3 {
		goto J
	}
	H = 0
K:
	I = H
	goto j
l:
	A = 1
	m.StepsLeft = b - 1
	Fn671(m, A, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		p = A
		q = f
		r = f
		s = f
		goto d
	}
a:
	m.StepsLeft = b
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if i == 1 {
		I = 0
		goto j
	}
	o = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 1 {
	case 0:
		goto I
	default:
	case 4:
		goto H
	}
	G = 2
	m.StepsLeft = b - 1
	y = Fn699(m, o, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.F64_eq(y, y) != 0 {
		z = y
		goto i
	}
	p = 9
	q = o
	r = 21
	s = G
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ac == ad {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[41]))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ae == af {
		goto k
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	D = 0
	goto p
q:
	F = E
	goto r
J:
	H = l0 + 80
	goto K
F:
	J = l0 + 80
	goto G
t:
	j = c + 44
	goto u
v:
	K = 2
	goto w
x:
	L = 4
	goto y
z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ap
	if j != 0 {
		goto L
	}
M:
	if w != 0 {
		goto N
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)+72))
	O = as
	goto A
L:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	goto O
g:
	if e == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	S = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto c
	}
	if R&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != 0 {
		goto Q
	}
	U = 8465799
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	m.StepsLeft = b - 1
	Fn3058(m, n, 0, 2, 1, 12, 8459270, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto E
B:
	m.StepsLeft = b - 1
	Fn777(m, g, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
C:
	Q = 6
	goto D
P:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
Q:
	U = T + 16
	goto R
}
func Fn2928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, aq, C, ar, s, as, at, D, E, au, F, G, H, I, av int32
	var t, J, K, L, d, aw, k, u, f, c, g, N, p, ax, v, h int32
	var O, i, e, w, ay, P, Q, az, R, S, aA, T, U, aB, V, W int32
	var aC, X, Y, aD, Z, aa, aE, x, ab, aF, j, ac, aG, ad, ae, aH int32
	var af, aI, ag, ah, aJ, aK, aL, ai, aj, aM, ak, al, y, q, am, aN int32
	var r, aO, aP, l, aQ, aR, n, aS, aT, o, aU, an, aV, aW, z, aX int32
	var ao int32
	var ap float64
	A = 0
	B = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != B {
		goto g
	}
	s = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 6 {
		goto h
	}
	D = 1
	m.StepsLeft = b - 1
	E = Fn689(m, s, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E != 0 {
		t = E
		goto b
	}
	F = s
	G = 9
	H = D
	I = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, G, H, 0, I, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	J = t + 16
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = int32(uint32(K) >> 1)
	m.StepsLeft = b - 1
	d = Fn4981(m, L, 3, 64)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L*3 + 46
	k = K + J
	u = d + 16
	f = u
	c = J
	g = 45
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c+3) < uint32(k) {
		goto j
	}
	if uint32(c) < uint32(k) {
		goto k
	}
	q = f
	am = g
l:
	if uint32(am) <= 44 {
		goto m
	}
	r = q
n:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aO)
	aP = 2656
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aP)
	l = r + 2 - u
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn4983(m, d, 1, l, 24)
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
	z = n
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aX&64 != 0 {
		goto p
	}
	ao = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	m.StepsLeft = b
	return
g:
	C = 1
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		F = A
		G = B
		H = A
		I = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	t = at
	goto b
j:
	N = c + g
	if uint32(N) <= uint32(k) {
		v = N
		h = g
		goto e
	}
	p = k - c
	ax = base.I32_rem_u_s(p, int32(3))
	if ax == 0 {
		goto r
	}
	ap = float64(3)
	v = c + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(p), ap)), ap))
	h = p
e:
	if h != 0 {
		goto s
	}
	O = 96
t:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
	i = f + 2
	e = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i - 1
	if uint32(e) < uint32(v) {
		goto v
	}
	if h != 45 {
		f = w
		c = e
		g = h
		goto c
	}
	aE = 10
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aE)
	f = i
	c = e
	g = h
	goto c
r:
	v = k
	h = p
	goto e
s:
	O = h&63 + 32
	goto t
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = int32(uint32(ay) >> 2)
	if P != 0 {
		goto w
	}
	Q = 96
x:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = 4
	S = e + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = az<<(uint(R)%32)&48 | int32(uint32(aA)>>(uint(R)%32))
	if T != 0 {
		goto y
	}
	U = 96
z:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = 2
	W = e + V
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = aB<<(uint(V)%32)&60 | int32(uint32(aC)>>6)
	if X != 0 {
		goto A
	}
	Y = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(Y)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Z = aD & 63
	if Z != 0 {
		goto C
	}
	aa = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(aa)
	i = i + 4
	e = e + 3
	goto u
w:
	Q = P + 32
	goto x
y:
	U = T + 32
	goto z
A:
	Y = X + 32
	goto B
C:
	aa = Z + 32
	goto D
k:
	x = k - c
	ab = 96
	if g == 45 {
		goto E
	}
	j = f
	ac = g
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ad = int32(uint32(aG) >> 2)
	if ad != 0 {
		goto G
	}
	ae = 96
H:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	af = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ag = aH<<(uint(af)%32)&48 | int32(uint32(aI)>>(uint(af)%32))
	if ag != 0 {
		goto I
	}
	ah = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ah)
	if x <= 1 {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ai = aK<<2&60 | int32(uint32(aL)>>6)
	if ai != 0 {
		goto L
	}
	aj = 96
M:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aj)
	if x == 2 {
		y = ab
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ak = aM & 63
	if ak != 0 {
		goto N
	}
	al = 96
O:
	y = al
f:
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(y)
	q = j + 4
	am = ac
	goto l
E:
	aF = x&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aF)
	j = f + 1
	ac = 0
	goto F
G:
	ae = ad + 32
	goto H
I:
	ah = ag + 32
	goto J
K:
	aJ = 96
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aJ)
	y = ab
	goto f
L:
	aj = ai + 32
	goto M
N:
	al = ak + 32
	goto O
m:
	aN = 10
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aN)
	r = q + 1
	goto n
d:
	m.StepsLeft = b - 1
	o = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	an = l + 1
	if an != 0 {
		goto P
	}
Q:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 == 0 {
		goto R
	}
S:
	z = o
	goto o
P:
	base.MemoryCopy(m, o+16, u, an)
	goto Q
R:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW - 1
	goto S
p:
	ao = 6
	goto q
}
func Fn3051(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, s, g, aN, aO, k, aP, aQ, W, X, aR, e, Y, Z, aa int32
	var aS, aT, ab, aU, aV, aW, l, aX, ac, t, n, aY, ad, ae, H, I int32
	var af, ag, aZ, a0, ah, u, ai, v, aj, a1, ak, al, am, an, a2, d int32
	var ao, ap, a3, a4, aq, a5, a6, a7, o, a8, ar, w, p, a9, as, at int32
	var J, K, au, av, ba, bb, aw, x, ax, y, ay, bc, az, L, bd, be int32
	var z, f, h, i, j, bf, bg, aA, bh, aB, bi, aC, bj, bk, A, bl int32
	var aD, aE, bm, bn, N, bo, aF, bp, bq, B, br, aG, aH, C, bs, aI int32
	var aJ, aK, D, aL, E, O, P, Q, q, R, F, S, c, r, T, bt int32
	var bu, G, bv, bw, bx, by, bz, bA, aM int32
	_, _, _, _, _ = aN, bi, bo, bw, by
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[42]))
	if V != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if s == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aN = 12712332
	aO = *(*int32)(unsafe.Add(a, _consts[44]))
	k = aO - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = k
	aP = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(aP) < uint32(k) {
		goto o
	}
	W = 0
p:
	X = W
q:
	*(*int32)(unsafe.Add(a, _consts[43])) = X
	if g == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[46]))
	if l0 != 0 {
		goto r
	}
	e = aR
s:
	if e == 0 {
		goto t
	}
	Z = 8508221
	aa = 8562399
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aT = Fn10596(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn4501(m, aS, Z, aT)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	aV = Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn4501(m, aU, aa, aV)
	a = m.M
	b = m.StepsLeft
	l = aW
v:
	if l == 0 {
		d = U
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aX != 8 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if t != n {
		goto w
	}
	ak = ac
x:
	al = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	if al == 3 {
		goto y
	}
	am = base.B2i32(al == 2)
z:
	d = am
h:
	ao = 8508221
	ap = 8544309
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	a4 = Fn10596(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn4501(m, a3, ao, a4)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	a6 = Fn10596(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn4501(m, a5, ap, a6)
	a = m.M
	b = m.StepsLeft
	o = a7
B:
	if o != 0 {
		goto C
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
d:
	f = d
	h = z
	i = base.B2i32(d == 0)
b:
	j = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if bf != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bg
	goto D
n:
	*(*int32)(unsafe.Add(a, _consts[42])) = V - 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
o:
	if !(uint32(k) <= 8) {
		aQ = *(*int32)(unsafe.Add(a, _consts[48]))
		W = aQ + k*12 - 108
		goto p
	}
	X = k*12 + 12712340
	goto q
r:
	e = l0
	goto s
t:
	Y = 1
	f = U
	h = Y
	i = Y
	goto b
u:
	l = 0
	goto v
i:
	an = 0
	m.StepsLeft = b - 1
	Fn4472(m, 8564815, an)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = an
	goto h
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if aY&1 != 0 {
		goto E
	}
	ah = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(u == n)
	if u == n {
		v = ai
		goto e
	}
	if u != 0 {
		ah = u
		goto F
	}
	v = ai
e:
	aj = v
G:
	if aj == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a1
	goto x
E:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ad == 0 {
		goto H
	}
	ae = ad + 1
	H = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ae - 1
	af = 0
	ag = base.B2i32(I != af)
	if I == af {
		v = ag
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+288))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+H)))
	if a0 != n {
		ae = I
		H = H + 4
		goto I
	}
	v = ag
	goto e
H:
	aj = 0
	goto G
y:
	am = 2
	goto z
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn4472(m, 8544321, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
J:
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
K:
	z = int32(base.Ui32(int32(262657)) >> (uint(d<<3) % 32))
	goto d
A:
	o = 0
	goto B
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a8 != 8 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if w != p {
		goto L
	}
	az = ar
M:
	L = 1
	bd = *(*int32)(unsafe.Add(a, uint32(az-8)))
	switch bd - L {
	case 0:
		goto K
	case 1:
		f = d
		h = L
		i = L
		goto b
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	default:
		goto J
	}
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if a9&1 != 0 {
		goto Q
	}
	aw = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(x == p)
	if x == p {
		y = ax
		goto f
	}
	if x != 0 {
		aw = x
		goto R
	}
	y = ax
f:
	ay = y
S:
	if ay == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bc
	goto M
Q:
	as = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if as == 0 {
		goto T
	}
	at = as + 1
	J = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = at - 1
	au = 0
	av = base.B2i32(K != au)
	if K == au {
		y = av
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+288))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+J)))
	if bb != p {
		at = K
		J = J + 4
		goto U
	}
	y = av
	goto f
T:
	ay = 0
	goto S
P:
	f = d
	h = 4
	i = 0
	goto b
O:
	f = d
	h = 3
	i = 0
	goto b
N:
	f = d
	h = 2
	i = 0
	goto b
V:
	if e != 0 {
		goto W
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = N
	bo = 12712336
	aF = *(*int32)(unsafe.Add(a, _consts[45]))
	bp = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bp
	m.StepsLeft = b - 1
	Fn3052(m, N, g, f, base.B2i32(j != N))
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = aF
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(aF) < uint32(B) {
		goto X
	}
	aG = 0
Y:
	aH = aG
Z:
	*(*int32)(unsafe.Add(a, _consts[43])) = aH
aa:
	if i == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn3048(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bh + 1
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aB
	bi = 12712336
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	bj = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bj
	m.StepsLeft = b - 1
	Fn3052(m, e, g, f, base.B2i32(j != aB))
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = aC
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(aC) < uint32(A) {
		goto ac
	}
	aD = 0
ad:
	aE = aD
ae:
	*(*int32)(unsafe.Add(a, _consts[43])) = aE
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn78(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aa
ac:
	if !(uint32(A) <= 8) {
		bl = *(*int32)(unsafe.Add(a, _consts[48]))
		aD = bl + A*12 - 108
		goto ad
	}
	aE = A*12 + 12712340
	goto ae
X:
	if !(uint32(B) <= 8) {
		br = *(*int32)(unsafe.Add(a, _consts[48]))
		aG = br + B*12 - 108
		goto Y
	}
	aH = B*12 + 12712340
	goto Z
af:
	aI = C
	aJ = C
	aK = C
	D = C
	aL = g
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aI
	Q = D
	R = aJ
	S = aK
	r = aL
	E = O
	P = Q
	q = R
	F = S
	c = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto ah
	}
	if q != 0 {
		goto ai
	}
aj:
	if D == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3048(m, D)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
ab:
	C = 0
	goto af
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if E != 0 {
		goto ak
	}
	aM = c
al:
	O = c
	R = aM
	S = F + 1
	r = T
	E = O
	q = R
	F = S
	c = r
	goto l
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch h&255 - 2 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto g
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if P != 0 {
		goto ao
	}
	aI = E
	aJ = q
	aK = F
	D = c
	aL = T
	goto ag
am:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bu == 0 {
		goto g
	}
	goto m
an:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bt != 1 {
		goto m
	}
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c
	Q = c
	r = T
	P = Q
	c = r
	goto l
ai:
	m.StepsLeft = b - 1
	G = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	bw = 12712344
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	by = 12712348
	bz = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bz + 1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = c
	aM = q
	goto al
}
func Fn3120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, T, x, U, l, n, y, i, j, V, d, W, z, A int32
	var X, B, Y, Z, aa, o, C, ab, ac, ad, D, ae, af, E, ag, F int32
	var ah, ai, aj, ak, G, al, k, am, H, an, ao, ap, aq, f, ar, as int32
	var p, q, I, at, au, J, av, K, aw, ax, L, ay, r, N, O, az int32
	var aA, aB, aC, P, aD, Q, aE, aF, R, s, aG, aH, t, u, aI, aJ int32
	var v, w, aK, aL, S, aM, aN, aO, g int32
	_, _ = an, az
	c = l0
	e = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	if e&40 == 0 {
		goto n
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if x != 0 {
		goto p
	}
	l = 0
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if n&32 == 0 {
		goto r
	}
s:
	i = 1
t:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	switch int32(uint32(j)>>1) & 3 {
	case 0:
		d = e
		goto g
	case 1:
		goto u
	default:
		g = h
	}
b:
	m.StepsLeft = b
	return g
v:
	A = 0
	if base.B2i32(i == A)|base.B2i32(j&96 != 64) == A {
		goto w
	}
	B = 0
	if B <= n {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Z = Fn3121(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
z:
	if d&8 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn80(m, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn78(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
d:
	if d&1 == 0 {
		f = h
		goto c
	}
	if i != 0 {
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if D&96 != 64 {
		goto h
	}
	ae = D & 65497
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	E = Fn10545(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E != 0 {
		goto A
	}
	F = o
B:
	m.StepsLeft = b
	return F
n:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if T&4 != 0 {
		g = h
		goto b
	}
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(x)+16))
	l = U
	goto q
r:
	y = 0
	if base.B2i32(e&8 == y)|base.B2i32(n&512 == y) != 0 {
		i = int32(uint32(e)>>2) & 1
		goto t
	}
	goto s
g:
	W = (j+2)&6 | j&65529
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(W)
	if base.B2i32(d&3 == 0)|base.B2i32(d&40 != 8) != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	c = z
	e = d&-106 | 65
	goto m
u:
	if e&32 == 0 {
		g = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if V != 0 {
		g = h
		goto b
	}
	d = e | 8
	goto g
i:
	goto v
w:
	X = j | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(X)
	m.StepsLeft = b
	return 0
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == 0 {
		o = B
		goto z
	}
	goto y
a:
	m.StepsLeft = b
	return 0
c:
	if d&2 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ar != 0 {
		goto C
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if K != 0 {
		goto D
	}
	L = p
E:
	m.StepsLeft = b - 1
	Fn1389(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ah != 0 {
		goto F
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	m.StepsLeft = b - 1
	G = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, base.B2i32(i == 0))
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if G != 0 {
		goto H
	}
	k = o
I:
	if i != 0 {
		f = k
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if am&96 != 32 {
		f = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H == 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	an = Fn10545(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	aq = ap & 65439
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(aq)
	f = k
	goto c
A:
	F = E
	goto B
F:
	m.StepsLeft = b - 1
	Fn2003(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto G
H:
	k = G
	goto I
e:
	if l == 0 {
		g = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	Fn78(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = f
	goto b
C:
	m.StepsLeft = b - 1
	Fn2003(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
J:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, r, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aB != 0 {
		goto K
	}
L:
	P = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if P == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn72(m, P)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if s != 0 {
		goto N
	}
	t = R
O:
	u = 0
	if base.B2i32(d&16 == u)|base.B2i32(t&1 == u) == u {
		goto P
	}
	v = t
Q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if w != 0 {
		goto R
	}
	S = v
S:
	if S&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q == 0 {
		goto J
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if I != 0 {
		goto U
	}
	J = q
V:
	m.StepsLeft = b - 1
	Fn1389(m, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
U:
	m.StepsLeft = b - 1
	Fn80(m, I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = au
	goto V
D:
	m.StepsLeft = b - 1
	Fn80(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = ax
	goto E
K:
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn10608(m, Q)
	a = m.M
	b = m.StepsLeft
	goto l
N:
	if R&1 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	t = aH
	goto O
W:
	m.StepsLeft = b - 1
	Fn10608(m, s)
	a = m.M
	b = m.StepsLeft
	goto X
P:
	m.StepsLeft = b - 1
	Fn4569(m, 12716348, 1715, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	v = aJ
	goto Q
R:
	if v&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4930(m, w)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	S = aL
	goto S
Y:
	m.StepsLeft = b - 1
	Fn10608(m, w)
	a = m.M
	b = m.StepsLeft
	goto Z
T:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn3464(m *base.Module, l0 int32, l1 int32) int32 {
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
	if z == 12 {
		goto l
	}
	l = q
	o = z
m:
	B = o & 255
	if B == 7 {
		goto n
	}
	if B == 10 {
		goto o
	}
	c = l
	F = o
p:
	G = F & 255
	switch G - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(G) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 1
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aW - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a0 == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4646(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	l = A
	o = W
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(as) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	K = Fn4533(m, j)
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
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av - 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, r, l0+ax, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if az == 0 {
		f = e
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA == 10 {
		goto u
	}
	t = e
v:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if N&65280 == 0 {
		n = f
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto k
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
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	P = aO - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
n:
	d = l
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = C + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if E == 7 {
		d = D
		goto c
	}
	c = D
	F = E
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, l0+Y, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ab - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if o&255 != 10 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ag == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ah = Fn3267(m, I)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
t:
	r = j
	goto h
u:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB != 0 {
		goto x
	}
	L = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = L
		goto i
	}
	t = L
	goto v
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	aE = Fn3273(m, e, p, 1, int32(uint32(aD)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto j
w:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 7 {
		goto k
	}
	if p == 10 {
		goto l
	}
	c = l
	r = p
m:
	switch r - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(r) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn4533(m, j)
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
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3461(m, u, aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ay == 0 {
		goto r
	}
	n = O
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB == 10 {
		goto t
	}
	w = e
u:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ == 10 {
		goto v
	}
	q = n
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if Q&65280 == 0 {
		o = f
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
i:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto j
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
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	r = C
	goto m
d:
	m.StepsLeft = b - 1
	Fn3458(m, h, E+F, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	K = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn3270(m, G, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 12715888
	goto d
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if W == D {
		goto z
	}
	F = 0
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if H == 0 {
		goto y
	}
	if H != 10 {
		t = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto d
z:
	F = 16
	goto A
a:
	m.StepsLeft = b
	return 0
p:
	if p != 10 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ab == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn3267(m, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ak - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
q:
	u = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn3270(m, N, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 12715888
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC != 0 {
		goto B
	}
	P = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = P
		goto h
	}
	w = P
	goto u
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn3273(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
	goto i
v:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, f, ai, g, aj, d, s, j, F, G, H, ak, t int32
	var al, am, an, ao, ap, u, aq, I, v, ar, J, as, at, au, av, k int32
	var K, aw, ax, L, N, ay, w, n, x, O, az, P, y, Q, o, p int32
	var aA, R, aB, aC, S, z, T, A, B, U, aD, aE, C, aF, V, aG int32
	var aH, l, aI, aJ, q, aK, aL, aM, aN, aO, W, aP, e, X, aQ, r int32
	var aR, aS, aT, aU, aV, aW, aX, aY, Y, aZ, a0, i, a1, D, a2, a3 int32
	var E, Z, a4, h, a5, aa, a6, ab, a7, ac, a8, ad, ae, a9 int32
	var ba int64
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ag + ah&-2
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	C = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, U, 1, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aO != 15 {
		W = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
c:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aP
b:
	X = 12715888
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aQ - 12 {
	case 0:
		goto q
	default:
	case 3:
		i = X
		goto e
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn4470(m, Y, 8425892, Y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = X
e:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a1 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = l4 + a3
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if Z&65280 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab == 26 {
		goto s
	}
	ad = h
	ae = ab
t:
	if ae&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
o:
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= s {
		goto u
	}
	if 0 < s {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(K) {
		goto v
	}
	w = k
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x+(O|az)<<2)))
	if P == -1 {
		goto i
	}
	y = P + x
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
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(aA != O) != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != aB {
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn10583(m, p+16, n+16, R)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		A = o
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S == -1 {
		goto i
	}
	z = S + x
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
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	e = d
	goto b
u:
	j = s + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if d == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G&7296 == 0 {
		e = d
		goto b
	}
	if G&128 != 0 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	if H == 0 {
		goto B
	}
	t = H
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == al {
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if am&8 == 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	m.StepsLeft = b - 1
	ap = Fn4392(m, ao, t)
	a = m.M
	b = m.StepsLeft
	u = ap
l:
	if u != 0 {
		e = d
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	I = aq
F:
	if I == 8 {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = d
	goto b
z:
	e = 0
	goto b
A:
	I = F
	goto F
B:
	m.StepsLeft = b - 1
	ak = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	t = ak
	goto C
D:
	u = 1
	goto l
E:
	u = 0
	goto l
G:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if J&65280 == 0 {
		e = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	e = d
	goto b
H:
	m.StepsLeft = b - 1
	Fn3234(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	L = ax
K:
	m.StepsLeft = b - 1
	N = Fn4533(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	w = N
	goto w
J:
	L = k
	goto K
i:
	B = 0
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	goto c
p:
	V = c + 16
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.StepsLeft = b - 1
	l = m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, U, 1, g, V)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l == V {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if aN == 0 {
		W = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aJ != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK != 1 {
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l))) = ba
	m.StepsLeft = b - 1
	Fn4974(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aR&1 == 0 {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aS == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	aT = Fn3551(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = aT
	goto e
m:
	if e == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aV&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aW = Fn3584(m, e, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = aW
	goto e
n:
	m.StepsLeft = b - 1
	Fn3552(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = r
	goto e
r:
	m.StepsLeft = b - 1
	Fn4646(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if a7&2 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ac
	ae = a8
	goto t
}
func Fn3628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, q, r, L, N, d, c, k, O, P, Q, R, s, S, T, U int32
	var g, V, W, X, Y, i, Z, t, u, v, aa, j, e, l, ab, w int32
	var ac, ad, h, ae, af, ag, x, ah, ai, aj, ak, al, n, f, am, y int32
	var an, ao, ap, aq, o, ar, as, at, au, z, av, aw, ax, ay, az, aA int32
	var p, aB, aC, aD, aE, A, aF, aG, B, aH, aI, aJ, aK, C, aL, aM int32
	var D, aN, E, aO, F, aP, aQ, G, aR, aS int32
	var aT, aU, H, I, J float64
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if L == 0 {
		goto h
	}
	d = r
i:
	c = l0 + K
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch k - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 10 {
		goto m
	}
	j = u
	e = d
n:
	if j == k {
		goto o
	}
	if k == 7 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ax = Fn4362(m, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch az - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto q
	case 6:
		goto r
	}
e:
	m.StepsLeft = b - 1
	B = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = B
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	m.StepsLeft = b - 1
	C = Fn4539(m, B, aK, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aM == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aN + 1
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS + 28
h:
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		d = 12715888
		goto i
	}
a:
	m.StepsLeft = b
	return 0
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z&64 != 0 {
		goto t
	}
	t = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	goto b
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if S == 5 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn4670(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	H = aU
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = H
	goto b
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	Q = Fn4660(m, d, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
x:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P
	goto y
v:
	aT = *(*float64)(unsafe.Add(a, uint32(d)))
	H = aT
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		i = g
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	i = g
	goto f
t:
	t = 6
	goto u
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	j = aa
	e = v + 8
	goto n
o:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if w&65280 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto b
c:
	m.StepsLeft = b - 1
	E = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	F = Fn4550(m, E, 0, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aQ == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
	goto b
p:
	switch j - 5 {
	case 0:
		goto z
	case 1, 2:
		goto c
	case 3:
		goto A
	default:
	}
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
	goto b
A:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = *(*int32)(unsafe.Add(a, _consts[55]))
	if ae == af {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ag != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if ai != 253 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn4384(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
z:
	I = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(I, I) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4663(m, 7)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
d:
	n = 1
	m.StepsLeft = b - 1
	f = Fn4440(m, e, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if ao != 0 {
		o = n
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ap != 10388308 {
		o = n
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	o = int32(uint32(aq&32) >> 5)
g:
	m.StepsLeft = b - 1
	ar = Fn4594(m, f, o)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	z = au - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
q:
	J = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(J, J) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4663(m, 8)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	p = Fn4593(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aC&64 != 0 {
		goto B
	}
	A = p
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = A
	goto b
B:
	m.StepsLeft = b - 1
	aD = Fn4533(m, p)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = aD
	goto C
}
func Fn3635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, k, U, e, c, n, V, s, W, X, t, Y, Z, u, v int32
	var aa, w, ab, ac, x, g, ad, ae, y, af, z, A, ag, B, ah, C int32
	var i, ai, D, p, aj, E, ak, F, al, am, G, an, l, ao, ap, aq int32
	var ar, d, f, H, as, at, au, I, av, J, aw, ax, K, ay, L, j int32
	var az, N, q, aA, O, aB, aC, aD, P, aE, aF, Q, aG, aH, r, aI int32
	var R, aJ, S, aK, aL, aM, aN, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn4671(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = ay + H
	m.StepsLeft = b - 1
	j = Fn4978(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	N = j + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto k
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = aA + 1
	if O != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aD
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aB&aC&512 | 22
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aM
b:
	m.StepsLeft = b
	return h + 28
f:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = l1
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = v & aa & 512
	if v&64 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = ac + n
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, x, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = ae & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = af + 1
	if z != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | w
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	h = l1
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + V
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	t = 262
t:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		h = l1
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		h = l1
		goto b
	}
	goto f
s:
	t = 6
	goto t
g:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = ah + n
	m.StepsLeft = b - 1
	i = Fn4978(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	D = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = aj + 1
	if E != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		h = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto f
	}
	h = l1
	goto b
a:
	m.StepsLeft = b
	return 0
q:
	A = 16
	base.MemoryCopy(m, g+n+A, e+A, z)
	goto r
u:
	base.MemoryCopy(m, D, c+16, p)
	goto v
w:
	base.MemoryCopy(m, D+p, e+16, E)
	goto x
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 != 0 {
		d = l
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	d = l
	goto d
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if as != 0 {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + au
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if av&64 != 0 {
		goto A
	}
	J = 262
B:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto o
	}
	goto c
y:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	goto z
A:
	J = 6
	goto B
k:
	base.MemoryCopy(m, N, d+16, q)
	goto l
m:
	base.MemoryCopy(m, q+N, f+16, O)
	goto n
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, f, av, n, aw, ax, o, ay, az, aA, p, aB, P, aC, Q, aD int32
	var aE, aF, aG, c, e, aH, aI, aJ, aK, aL, g, R, aM, aN, q, r int32
	var aO, S, s, T, i, j, aP, U, aQ, aR, V, t, W, u, h, aS int32
	var v, w, aT, X, x, y, z, Y, Z, aa, A, ab, B, C, aU, aV int32
	var aW, ac, aX, aY, aZ, a0, a1, k, a2, a3, D, E, a4, ad, F, G int32
	var H, ae, af, ag, I, ah, J, K, a5, ai, a6, a7, d, a8, a9, L int32
	var ba, aj, bb, ak, bc, bd, be, bf, al, bg, am, an, ao, bh, N, ap int32
	var bi, l, bj, aq, bk, bl, ar, as, bm, bn, bo, bp, at, bq, br, O int32
	var bs int64
	_, _ = aJ, aM
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aw == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	o = Fn4668(m, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o != 0 {
		c = o
		e = o
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&8 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aG
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return O
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aH&10 != 0 {
		goto r
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aI&16 == 0 {
		goto s
	}
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = aL
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto v
	}
	q = R
w:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(r+(aO|q)<<2)))
	if S == -1 {
		goto j
	}
	s = S + r
	T = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if T == c {
		u = s
		goto k
	}
	i = s
	j = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aP != q) != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aQ {
		goto l
	}
	m.StepsLeft = b - 1
	aR = Fn10583(m, j+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		u = i
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V == -1 {
		goto j
	}
	t = V + r
	W = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if W != c {
		i = t
		j = W
		goto x
	}
	u = t
k:
	h = u
y:
	if h == 0 {
		goto z
	}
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
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	if c == D {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == a4 {
		goto A
	}
B:
	K = 12715888
	switch l2 - 1 {
	case 0:
		goto C
	default:
	case 2, 4:
		d = K
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a5&2 != 0 {
		goto D
	}
	ai = 8762000
E:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, f+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l2 != 2 {
		d = K
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a7 != 0 {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
m:
	d = k
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a8&8 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if ba == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bb - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4646(m, bc)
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
	al = bf - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	switch l2 {
	case 0, 3:
		goto F
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = d
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = bl
	as = 12
G:
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = as
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = bm + 28
	goto i
q:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ax
	e = 0
	goto h
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4355(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bo&64 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	at = bp - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = br + 28
	goto i
r:
	g = 12716056
	goto u
s:
	m.StepsLeft = b - 1
	aJ = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto t
v:
	m.StepsLeft = b - 1
	aM = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aN
	goto w
j:
	h = 0
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == aT {
		goto H
	}
I:
	C = 12715888
	switch l2 - 1 {
	case 0:
		goto J
	default:
	case 2, 4:
		d = C
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aW&2 != 0 {
		goto K
	}
	ac = 8762000
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l2 != 2 {
		d = C
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	if aY != 0 {
		d = C
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn4537(m, g, c, 12715888)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
	goto b
H:
	X = 16
	x = 0
	if w == x {
		B = x
		goto n
	}
	y = c + X
	z = v + X
	Y = w
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto N
	}
	B = Z - aa
n:
	if B == 0 {
		goto c
	}
	goto I
N:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto M
	}
	B = x
	goto n
J:
	m.StepsLeft = b - 1
	aU = Fn4539(m, g, c, 12715888)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
K:
	ac = 8721191
	goto L
A:
	ad = 16
	F = 0
	if E == F {
		J = F
		goto o
	}
	G = c + ad
	H = D + ad
	ae = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af == ag {
		goto P
	}
	J = af - ag
o:
	if J == 0 {
		goto c
	}
	goto B
P:
	I = 1
	ah = ae - I
	if ah != 0 {
		G = G + I
		H = H + I
		ae = ah
		goto O
	}
	J = F
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto m
D:
	ai = 8721191
	goto E
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&65280 == 0 {
		l = d
		goto p
	}
	if am&255 == 10 {
		goto Q
	}
	N = d
R:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi + 1
	l = N
p:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0+aq))) = bs
	ar = aq
	as = bj
	goto G
Q:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if bh == 0 {
		l = ao
		goto p
	}
	N = ao
	goto R
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, t, au, av, aw, ax, f, ay, az, aA, i, aB, h, O, aC, j int32
	var aD, aE, u, aF, v, aG, aH, c, P, Q, aI, w, aJ, aK, R, S int32
	var x, T, U, V, aL, l, aM, e, W, aN, aO, n, o, aP, aQ, y int32
	var aR, X, z, A, B, Y, Z, aa, C, ab, D, aS, E, F, ac, aT int32
	var ad, G, ae, p, q, aU, af, aV, aW, ag, H, ah, I, r, aX, aY int32
	var ai, aj, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7, k, ak, a8, a9 int32
	var g, al, am, an, ba, J, ao, bb, s, bc, ap, bd, K, L, be, aq int32
	var bf, bg, N, bh, ar, bi, as, bj, bk, bl int32
	var bm, bn int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if au != 8 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = az + aA&-2
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay != aB {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= h {
		ai = h
		goto f
	}
	if 0 < h {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	if h != -1 {
		goto o
	}
	E = l
p:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F+(ac|aT)<<2)))
	if ad == -1 {
		goto g
	}
	G = ad + F
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae == e {
		I = G
		goto h
	}
	p = G
	q = ae
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aU != ac) != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != aV {
		goto i
	}
	m.StepsLeft = b - 1
	aW = Fn10583(m, q+16, e+16, af)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		I = p
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto g
	}
	H = ag + F
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah != e {
		p = H
		q = ah
		goto q
	}
	I = H
h:
	r = I
r:
	if r == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY - r - 2
	g = r
c:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if al&65280 == 0 {
		s = g
		goto j
	}
	if al&255 == 10 {
		goto s
	}
	J = g
t:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
	s = J
j:
	bn = *(*int64)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = l0 + bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(ap))) = bn
b:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bh == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4646(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bl + 28
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn665(m, t, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 1
		goto b
	}
d:
	m.StepsLeft = b
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = ak - 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if aq&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
	goto b
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	m.StepsLeft = b - 1
	d = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a1, 0, i, l0+a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+a6 {
		g = d
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a7 != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak != 1 {
		goto u
	}
	bm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(d))) = bm
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	goto b
f:
	aj = ai + f
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aZ != 0 {
		g = aj
		goto c
	}
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&2 != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(O)))
		ai = aL
		goto f
	}
	if h&8 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = (aD+aE)<<4 + 48
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aF-v) < uint32(u) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = v + u
	c = v
	P = 2097928
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aI
	w = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if w&1 != 0 {
		goto x
	}
	R = w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	S = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if S != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b
	return V | 1
v:
	m.StepsLeft = b - 1
	aG = Fn3225(m, u)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	c = aG
	P = 2360072
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, _consts[58]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+w)))
	R = aK
	goto y
z:
	x = c + 56
	T = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = T - 1
	if U != 0 {
		x = x + 16
		T = U
		goto B
	}
	goto A
o:
	W = -2 - h
	aN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aN*24) <= uint32(W) {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = aO + W
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == e {
		g = n
		goto c
	}
	if o == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != aQ {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != aR {
		goto e
	}
	X = 16
	z = 0
	if y == z {
		D = z
		goto l
	}
	A = o + X
	B = e + X
	Y = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == aa {
		goto D
	}
	D = Z - aa
l:
	if D == 0 {
		g = n
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aS
	goto p
D:
	C = 1
	ab = Y - C
	if ab != 0 {
		A = A + C
		B = B + C
		Y = ab
		goto C
	}
	D = z
	goto l
g:
	r = 0
	goto r
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = am + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if ba == 0 {
		s = an
		goto j
	}
	J = an
	goto t
}
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, d, aF, c, V, W, X, Y, B, C, aG, p, aH, aI, aJ, Z int32
	var aa, aK, ab, s, aL, aM, aN, aO, D, aP, h, aQ, aR, aS, t, aT int32
	var ac, ad, aU, aV, i, aW, ae, af, ag, aX, E, ah, aY, u, aZ, a0 int32
	var q, ai, a1, a2, F, G, a3, aj, a4, a5, ak, a6, al, f, k, a7 int32
	var a8, g, H, I, a9, v, am, r, ba, J, K, an, ao, l, w, bb int32
	var bc, ap, n, bd, be, bf, bg, bh, e, aq, bi, bj, L, N, bk, ar int32
	var O, as, x, y, bl, at, bm, bn, au, P, av, Q, R, bo, o, bp int32
	var bq, br, aw, bs, ax, bt, ay, az, z, bu, bv, S, bw, T, bx, j int32
	var aA, aB, aC, by, U, aD, bz, A, bA int32
	var bB, bC, bD int64
	_ = bi
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aF
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch V - 7 {
	case 0:
		al = l0
		goto i
	default:
		B = l0
		C = V
	case 3:
		goto r
	}
s:
	if C != 8 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 0 {
		goto u
	}
	t = l1
v:
	if l2 == 1 {
		goto w
	}
	ad = t
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	m.StepsLeft = b - 1
	i = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, ad, 0, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if i != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	k = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch a7 - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	m.StepsLeft = b - 1
	be = Fn3265(m, f, k, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
j:
	j = 12715888
f:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA&65280 == 0 {
		A = j
		goto k
	}
	if aA&255 == 10 {
		goto F
	}
	U = j
G:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
	A = U
k:
	bD = *(*int64)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
	goto e
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if Y == 7 {
		al = X
		goto i
	}
	B = X
	C = Y
	goto s
t:
	if C == 0 {
		goto H
	}
	p = B
I:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH == 0 {
		goto J
	}
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if 2 <= uint32(aJ) {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto e
H:
	m.StepsLeft = b - 1
	Fn3264(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		p = 12715888
		goto I
	}
a:
	m.StepsLeft = b
	return
J:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
L:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z == 10 {
		goto N
	}
	ab = p
	s = Z
O:
	if s == 0 {
		goto P
	}
	if s == 8 {
		goto Q
	}
	m.StepsLeft = b - 1
	aO = Fn667(m, s)
	a = m.M
	b = m.StepsLeft
	D = aO
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8397390, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto M
N:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	s = aK
	goto O
P:
	D = 8510066
	goto l
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	D = aN + 16
	goto l
u:
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = 12715888
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aT == 1 {
		goto R
	}
	ac = 0
S:
	ad = t + ac
	goto x
R:
	ac = 16
	goto S
y:
	if i != c {
		goto T
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a0 != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai - 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if aj&65280 == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	goto c
T:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ae&65280 == 0 {
		u = i
		goto m
	}
	if ae&255 == 10 {
		goto V
	}
	E = i
W:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
	u = E
m:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	goto c
V:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = af + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aX == 0 {
		u = ag
		goto m
	}
	E = ag
	goto W
U:
	bC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	m.StepsLeft = b - 1
	Fn4974(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bp&4 != 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = ax + (bt|o)<<2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto Z
	}
	z = az + ax
	bu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if o == bu {
		goto aa
	}
ab:
	ay = z + 12
	goto Y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq == 0 {
		goto ac
	}
	L = aq
ad:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(N+(bk|L)<<2)))
	if ar == -1 {
		goto n
	}
	O = ar + N
	as = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if as == e {
		Q = O
		goto o
	}
	x = O
	y = as
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bl != L) != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at != bm {
		goto p
	}
	m.StepsLeft = b - 1
	bn = Fn10583(m, y+16, e+16, at)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		Q = x
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if au == -1 {
		goto n
	}
	P = au + N
	av = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if av != e {
		x = P
		y = av
		goto ae
	}
	Q = P
o:
	R = Q
af:
	if R != 0 {
		j = R
		goto f
	}
	m.StepsLeft = b - 1
	Fn3256(m, e)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
C:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	k = bd + 8
	goto z
B:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < H {
		e = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H <= 47 {
		goto ag
	}
ah:
	v = g + 16
	am = d + 28
	r = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	J = base.B2i32(ba == 45)
	K = int32(*(*int8)(unsafe.Add(a, uint32(v+J))))
	if base.B2i32(K == 48)&base.B2i32(2 <= uint32(I)) != 0 {
		n = r
		goto b
	}
	an = I - J
	ao = 10
	if base.B2i32(ao < an)|base.B2i32(an == ao)&base.B2i32(51 <= K) != 0 {
		n = r
		goto b
	}
	l = K - 48
	w = J + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	if I == w {
		goto aj
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	ap = (bc - 48) & 255
	if 9 < uint32(ap) {
		n = r
		goto b
	}
	l = l*10 + ap
	w = w + 1
	goto ai
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8
	goto g
ag:
	if H != 45 {
		e = g
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((a9-58)&255) < 246 {
		e = g
		goto d
	}
	goto ah
ak:
	if n != 0 {
		goto g
	}
	e = g
	goto d
b:
	goto ak
aj:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bb == 45 {
		goto al
	}
	if l < 0 {
		n = r
		goto b
	}
am:
	n = 1
	goto b
al:
	if l-1 < 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0 - l
	goto am
D:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bh
	goto g
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bg
	goto d
ac:
	m.StepsLeft = b - 1
	bi = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = bj
	goto ad
n:
	R = 0
	goto af
h:
	m.StepsLeft = b - 1
	Fn3254(m, T)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
X:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bq) <= uint32(o) {
		T = o
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = br + o<<4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bs == 0 {
		T = o
		goto h
	}
	j = aw
	goto f
an:
	if S != 0 {
		j = S
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = bw
	goto h
q:
	goto an
Z:
	S = 0
	goto q
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bv == 0 {
		S = z
		goto q
	}
	goto ab
F:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = aB + 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	if by == 0 {
		A = aC
		goto k
	}
	U = aC
	goto G
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, o, av, y, aw, r, ax, O, P, ay, z, az, aA, aB, aC, aD int32
	var Q, f, i, aE, d, A, B, aF, s, R, p, aG, C, D, S, T int32
	var j, t, aH, aI, U, k, aJ, V, aK, aL, E, F, aM, W, G, X int32
	var u, v, aN, Y, aO, aP, Z, H, aa, I, ab, ac, q, aQ, aR, aS int32
	var ad, aT, ae, aU, af, ag, w, aV, aW, J, aX, aY, aZ, a0, h, ah int32
	var a1, K, ai, a2, a3, l, aj, a4, ak, al, a5, am, a6, e, a7, a8 int32
	var a9, an, ao, L, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, g int32
	var n, bl, bm, ap, bn, aq, ar, bo, as, bp, x, bq, br, c int32
	var N, bs, at float64
	_ = aK
	au = m.G0
	o = au - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ax - 7 {
	case 0:
		Q = r
		goto l
	default:
		z = r
	case 3:
		goto r
	}
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aC = Fn3968(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	n = aC
h:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	if bl == 0 {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bm
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	bq = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	c = bq
	goto a
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap != 18 {
		goto w
	}
	if n != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bo == 1 {
		x = ar
		goto f
	}
	c = ar
	goto a
l:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aE - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	aY = Fn3966(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 != 0 {
		goto v
	}
	h = aY
m:
	ah = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1&ah == 0 {
		goto C
	}
	if h == 0 {
		n = ah
		goto h
	}
	e = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a7 - 3 {
	case 0:
		goto e
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	default:
	}
L:
	g = 0
b:
	n = g ^ 1
	goto h
r:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = O + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if ay == 7 {
		Q = P
		goto l
	}
	z = P
	goto s
t:
	m.StepsLeft = b - 1
	aA = Fn3967(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		n = aA
		goto h
	}
d:
	m.StepsLeft = b
	return 0
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aX + 8
	goto y
n:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aQ&4 != 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = ae + (aU|q)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == -1 {
		goto i
	}
	w = ag + ae
	aV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if q == aV {
		goto O
	}
P:
	af = w + 12
	goto N
z:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	q = ac
	goto n
A:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 47 {
		goto Q
	}
R:
	s = d + 16
	R = o + 12
	p = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = base.B2i32(aG == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(s+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		k = p
		goto c
	}
	S = B - C
	T = 10
	if base.B2i32(T < S)|base.B2i32(S == T)&base.B2i32(51 <= D) != 0 {
		k = p
		goto c
	}
	j = D - 48
	t = C + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	if B == t {
		goto T
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	U = (aI - 48) & 255
	if 9 < uint32(U) {
		k = p
		goto c
	}
	j = j*10 + U
	t = t + 1
	goto S
g:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		goto U
	}
	E = V
V:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F+(aM|E)<<2)))
	if W == -1 {
		goto o
	}
	G = W + F
	X = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if X == d {
		I = G
		goto p
	}
	u = G
	v = X
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aN != E) != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != aO {
		goto q
	}
	m.StepsLeft = b - 1
	aP = Fn10583(m, v+16, d+16, Y)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		I = u
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto o
	}
	H = Z + F
	aa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aa != d {
		u = H
		v = aa
		goto W
	}
	I = H
p:
	ab = I
X:
	h = ab
	goto m
Q:
	if A != 45 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aF-58)&255) < 246 {
		goto g
	}
	goto R
Y:
	if k == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aJ
	goto n
c:
	goto Y
T:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH == 45 {
		goto Z
	}
	if j < 0 {
		k = p
		goto c
	}
aa:
	k = 1
	goto c
Z:
	if j-1 < 0 {
		k = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - j
	goto aa
U:
	m.StepsLeft = b - 1
	aK = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aL
	goto V
o:
	ab = 0
	goto X
ab:
	h = J
	goto m
j:
	goto ab
i:
	J = 0
	goto j
M:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aR) <= uint32(q) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = aS + q<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if aT != 0 {
		J = ad
		goto j
	}
	goto i
O:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aW == 0 {
		J = w
		goto j
	}
	goto P
C:
	K = 0
	if h == K {
		l = K
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ai) < 2 {
		l = K
		goto k
	}
	if ai != 10 {
		l = 1
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	l = base.B2i32(a3 != 1)
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj != 18 {
		goto ac
	}
	if l != 0 {
		goto ad
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if a5 != 1 {
		c = al
		goto a
	}
	x = al
	goto f
ae:
	if l == 0 {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if a6 == 1 {
		x = am
		goto f
	}
	c = am
	goto a
ac:
	if aj == 34 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto ag
	}
	ak = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = ak
	c = l1 + 28
	goto a
ag:
	ak = 3
	goto ah
ad:
	c = l1 + 56
	goto a
af:
	c = l1 + 56
	goto a
ai:
	g = 1
	goto b
e:
	goto ai
K:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bk + 8
	goto D
J:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	g = base.B2i32(bj != 0)
	goto b
I:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if bf == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	bg = Fn4686(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	g = bg
	goto b
H:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	g = base.B2i32(bc != 0)
	goto b
G:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 1 < uint32(ao) {
		goto e
	}
	L = 0
	if ao == L {
		g = L
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ba == 48 {
		g = L
		goto b
	}
	goto e
F:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(N, N) != 0 {
		goto aj
	}
	at = N
ak:
	if base.F64_ne(at, float64(0)) != 0 {
		goto e
	}
	goto L
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a8 != 0)
	goto b
aj:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	bs = *(*float64)(unsafe.Add(a, uint32(e)))
	at = bs
	goto ak
al:
	if n == 0 {
		goto am
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bp != 1 {
		c = as
		goto a
	}
	x = as
	goto f
w:
	if ap == 34 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto an
	}
	aq = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = aq
	c = l1 + 28
	goto a
an:
	aq = 3
	goto ao
x:
	c = l1 + 56
	goto a
am:
	c = l1 + 56
	goto a
}
func Fn4220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, z, f, i, l, R, S, n, A, T, U, c, g, j, o int32
	var V, W, p, B, X, Y, d, h, k, q, Z, aa, r, C, ab, ac int32
	var e, ad, ae, af, s, ag, D, ah, E, ai, aj, ak, al, t, am, F int32
	var an, G, ao, ap, aq, ar, u, as, H, at, I, au, av, aw, ax, ay int32
	var az, aA, aB, aC, v, aD, J, aE, K, aF, aG, aH, aI, aJ, aK, w int32
	var aL, L, aM, N, aN, aO, aP, aQ, aR, aS, x, aT, O, aU, P, aV int32
	var aW, aX, aY, aZ int32
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto l
	}
	if i != 8 {
		goto m
	}
	n = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if A != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3722(m, f, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = 12715888
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto o
	}
	if j != 8 {
		goto p
	}
	p = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3722(m, g, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = 12715888
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto r
	}
	if k != 8 {
		goto s
	}
	r = l0 + h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3270(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = 12715888
d:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad != 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32, int32, int32))(m, z, c, d, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aB&6 == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aD == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aE - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aH&6 != 0 {
		goto v
	}
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aJ&6 == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aL == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aM - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aP&6 != 0 {
		goto x
	}
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aR&6 == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aT == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aU - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if aX == 1 {
		goto z
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 56
l:
	if i == 2 {
		goto A
	}
	l = l0 + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 10 {
		c = l
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	c = S + 8
	goto b
A:
	c = l0 + f
	goto b
m:
	if i != 1 {
		c = y
		goto b
	}
	c = f
	goto b
n:
	if A != 10 {
		c = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	c = T + 8
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	if j == 2 {
		goto B
	}
	o = l0 + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 10 {
		d = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	d = W + 8
	goto c
B:
	d = l0 + g
	goto c
p:
	if j != 1 {
		d = y
		goto c
	}
	d = g
	goto c
q:
	if B != 10 {
		d = p
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	d = X + 8
	goto c
r:
	if k == 2 {
		goto C
	}
	q = l0 + h
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Z != 10 {
		e = q
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	e = aa + 8
	goto d
C:
	e = l0 + h
	goto d
s:
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
t:
	if C != 10 {
		e = r
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ab + 8
	goto d
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ag == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ah - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ak&6 == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aq&6 == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if as == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw
v:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 0
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4570(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, v, ad, o, w, j, k, ae, c, af, x, ag, y, ah, ai int32
	var z, A, B, C, p, g, D, aj, E, ak, F, al, am, an, ao, G int32
	var H, I, ap, q, e, aq, ar, J, K, as, at, au, l, r, av, L int32
	var N, O, P, aw, ax, ay, az, s, Q, aA, i, h, aB, R, aC, aD int32
	var S, T, U, V, aE, t, f, aF, aG, W, X, aH, aI, aJ, n, u int32
	var aK, Y, Z, aa, ab, aL, aM, aN, aO int32
	var aP, aQ int64
	ac = m.G0
	d = ac - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad&4 == 0 {
		goto h
	}
	s = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto a
	}
	Q = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Q - 1
	h = aA + i<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aB == 0 {
		s = i
		goto i
	}
	m.StepsLeft = b - 1
	R = m.T0[l1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if R&1 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD - S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = T - S
	V = 24
	aE = base.I32_div_u_s(i*V, V)
	if U != aE {
		goto d
	}
	t = T<<4 - 24
	f = U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+t))))
	if aG == 0 {
		t = t - 16
		f = f - 1
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(W) < uint32(f) {
		goto m
	}
	X = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aH == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[61]))
	aJ = *(*int32)(unsafe.Add(a, _consts[62]))
	n = aJ
	u = aI * 12
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 == aK {
		goto p
	}
q:
	ab = 12
	n = n + ab
	u = u - ab
	goto o
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	o = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	w = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = w - 1
	k = j * 24
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = k + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 0 {
		o = j
		goto r
	}
	m.StepsLeft = b - 1
	x = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if x&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y+(ah|ai)<<2)))
	if k != z {
		goto t
	}
	p = 0
u:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(al+(am|an)<<2))) = F
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H - G
	ap = base.I32_div_u_s(k, int32(24))
	if I != ap {
		goto f
	}
	q = H*24 - 40
	e = I
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+q))))
	if ar == 0 {
		q = q - 24
		e = e - 1
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(e) {
		goto B
	}
	K = e
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[61]))
	au = *(*int32)(unsafe.Add(a, _consts[62]))
	l = au
	r = at * 12
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == av {
		goto E
	}
F:
	P = 12
	l = l + P
	r = r - P
	goto D
e:
	if j == 0 {
		goto a
	}
	if x&2 == 0 {
		w = j
		goto s
	}
	goto a
b:
	m.StepsLeft = b
	return
t:
	A = z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + y
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != k {
		A = C
		goto G
	}
	p = B
	goto u
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	if D&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto w
H:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	goto y
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aw != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
B:
	K = J
	goto C
E:
	L = l + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(e) {
		goto J
	}
	O = e
K:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto F
J:
	O = N
	goto K
I:
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto e
c:
	if i == 0 {
		goto a
	}
	if R&2 == 0 {
		Q = i
		goto j
	}
	goto a
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto c
m:
	X = W
	goto n
p:
	Y = n + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) < uint32(f) {
		goto M
	}
	aa = f
N:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	goto q
M:
	aa = Z
	goto N
L:
	aQ = *(*int64)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bC, f, k, bD, bE, J, bF, bG, aE, af, aF, aG, l, g, j int32
	var K, bH, aH, L, ag, N, bI, aI, O, ah, P, bJ, ai, Q, aj, R int32
	var bK, aJ, aK, n, o, A, bL, S, ak, bM, aL, aM, aN, aO, al, aP int32
	var am, s, t, T, aQ, bN, aR, aS, U, aT, an, aU, bO, bP, bQ, bR int32
	var bS, u, ao, ap, aq, aV, aW, bT, aX, aY, d, h, v, ar, B, e int32
	var V, bU, aZ, W, as, X, bV, a0, Y, at, Z, bW, au, aa, av, ab int32
	var bX, a1, a2, p, q, C, bY, ac, aw, bZ, a3, a4, a5, a6, ax, a7 int32
	var ay, w, x, ad, a8, b0, a9, ba, y, bb, bc, az, b1, D, E, b2 int32
	var bd, be, b3, b4, bf, b5, b6, b7, F, aA, bg, aB, G, b8, b9, ca int32
	var cb, cc, bh, cd, ce, cf, cg, bi, ch, ci, bj, bk, bl, bm, cj, H int32
	var ck, bn, bo, cl, cm, bp, cn, co, ae, c, bq, cp, cq, r, br, cr int32
	var cs, ct, cu, cv, bs, bt, cw, cx, cy, cz, bu, bv, cA, cB, cC, cD int32
	var cE, bw, I, bx, aC, z, by, cF, bz, cG, bA, cH, cI, bB, cJ, cK int32
	var cL, cM, cN, cO, i int32
	var cP int64
	_, _ = cs, cE
	aD = 0
	bC = m.G0
	f = bC - 32
	m.G0 = f
	k = -1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bD == aD {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4785(m, l1+12)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bF != 64 {
		i = k
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bG != 6 {
		i = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if 255 < uint32(af) {
		i = k
		goto b
	}
	aF = aE + 16
	aG = aF + af
	l = 0
	g = aF
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = aG - g
	K = 0
	if base.B2i32(g&3 == K)|base.B2i32(j == K) == K {
		goto n
	}
	n = g
	o = j
	A = base.B2i32(j != K)
e:
	if A == 0 {
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(37 == bL)|base.B2i32(uint32(o) < 4) == 0 {
		goto o
	}
	aP = n
	am = o
p:
	if am == 0 {
		goto j
	}
	s = aP
	t = am
c:
	T = s
	aQ = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 37 == bN {
		goto r
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		T = T + aR
		aQ = aS
		goto q
	}
j:
	U = 0
s:
	if U != 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != bO-1 {
		i = k
		goto b
	}
	if af == 0 {
		goto u
	}
	if l != 0 {
		goto v
	}
	u = 0
w:
	ao = l1 + 16
	ap = l
	aq = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 0 {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn4814(m, aq, cN)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ao = ao + 4
	ap = ap - 1
	aq = aq + 24
	goto x
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
n:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bH == 37 {
		goto z
	}
	aH = 1
	L = j - aH
	ag = 0
	N = g + aH
	if base.B2i32(N&3 == ag)|base.B2i32(L == ag) != 0 {
		n = N
		o = L
		A = base.B2i32(L != ag)
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bI == 37 {
		s = N
		t = L
		goto c
	}
	aI = 2
	O = j - aI
	ah = 0
	P = g + aI
	if base.B2i32(P&3 == ah)|base.B2i32(O == ah) != 0 {
		n = P
		o = O
		A = base.B2i32(O != ah)
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bJ == 37 {
		s = P
		t = O
		goto c
	}
	ai = 3
	Q = j - ai
	aj = 0
	R = g + ai
	if base.B2i32(R&ai == aj)|base.B2i32(Q == aj) != 0 {
		n = R
		o = Q
		A = base.B2i32(Q != aj)
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bK == 37 {
		s = R
		t = Q
		goto c
	}
	aJ = 4
	aK = j - aJ
	n = g + aJ
	o = aK
	A = base.B2i32(aK != 0)
	goto e
z:
	s = g
	t = j
	goto c
o:
	S = n
	ak = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	aL = bM ^ 623191333
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		s = S
		t = ak
		goto c
	}
	aN = 4
	aO = S + aN
	al = ak - aN
	if 3 < uint32(al) {
		S = aO
		ak = al
		goto A
	}
	aP = aO
	am = al
	goto p
r:
	U = T
	goto s
t:
	aT = U + 1
	if aT == aG {
		i = k
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if an != 37 {
		goto B
	}
	aU = l
C:
	l = aU
	g = U + 2
	goto m
B:
	if base.B2i32(an != 115)&base.B2i32(an != 100) != 0 {
		i = k
		goto b
	}
	aU = l + 1
	goto C
u:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	i = 0
	goto b
v:
	m.StepsLeft = b - 1
	bR = Fn4981(m, 24, l, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	u = bR
	goto w
y:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aW = aV + 16
	bT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = aW + bT
	aY = 0
	d = aW
	h = aY
	v = aY
	ar = aD
	B = -1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aX - d
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(e == V) == V {
		goto E
	}
	p = d
	q = e
	C = base.B2i32(e != V)
f:
	if C == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(37 == bY)|base.B2i32(uint32(q) < 4) == 0 {
		goto F
	}
	a7 = p
	ay = q
G:
	if ay == 0 {
		goto k
	}
	w = a7
	x = ay
d:
	ad = w
	a8 = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 37 == b0 {
		goto I
	}
	a9 = 1
	ba = a8 - a9
	if ba != 0 {
		ad = ad + a9
		a8 = ba
		goto H
	}
k:
	y = 0
J:
	if y != 0 {
		goto K
	}
	if d == aX {
		goto L
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cj)
	m.StepsLeft = b - 1
	H = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	bn = H + 16
	if e != 0 {
		goto M
	}
N:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+e))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	if h == bo {
		goto O
	}
	bp = B
P:
	m.StepsLeft = b - 1
	cn = Fn4921(m, l0, h, f+8)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ae = h + 1
	c = cn
	bq = bp
Q:
	cp = *(*int32)(unsafe.Add(a, _consts[63]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	r = cq + bq*28
	switch ae - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	cD = 56
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cD)
	m.StepsLeft = b - 1
	Fn4849(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cE = 12715476
	bw = *(*int32)(unsafe.Add(a, _consts[63]))
	I = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	*(*int32)(unsafe.Add(a, uint32(bw)+44)) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	bx = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = int32(uint32(ae<<2+15) >> 4)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) <= 1 {
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(bx)+44)) = cI + bB
	aC = aC - bB
	goto T
E:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bU == 37 {
		goto V
	}
	aZ = 1
	W = e - aZ
	as = 0
	X = d + aZ
	if base.B2i32(X&3 == as)|base.B2i32(W == as) != 0 {
		p = X
		q = W
		C = base.B2i32(W != as)
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bV == 37 {
		w = X
		x = W
		goto d
	}
	a0 = 2
	Y = e - a0
	at = 0
	Z = d + a0
	if base.B2i32(Z&3 == at)|base.B2i32(Y == at) != 0 {
		p = Z
		q = Y
		C = base.B2i32(Y != at)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bW == 37 {
		w = Z
		x = Y
		goto d
	}
	au = 3
	aa = e - au
	av = 0
	ab = d + au
	if base.B2i32(ab&au == av)|base.B2i32(aa == av) != 0 {
		p = ab
		q = aa
		C = base.B2i32(aa != av)
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bX == 37 {
		w = ab
		x = aa
		goto d
	}
	a1 = 4
	a2 = e - a1
	p = d + a1
	q = a2
	C = base.B2i32(a2 != 0)
	goto f
V:
	w = d
	x = e
	goto d
F:
	ac = p
	aw = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = bZ ^ 623191333
	a4 = -2139062144
	if (16843008-a3|a3)&a4 != a4 {
		w = ac
		x = aw
		goto d
	}
	a5 = 4
	a6 = ac + a5
	ax = aw - a5
	if 3 < uint32(ax) {
		ac = a6
		aw = ax
		goto W
	}
	a7 = a6
	ay = ax
	goto G
I:
	y = ad
	goto J
K:
	bb = y + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if bc == 37 {
		goto X
	}
	az = y
Y:
	if d == az {
		goto Z
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b1)
	D = az - d
	m.StepsLeft = b - 1
	E = Fn4978(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	bd = E + 16
	if D != 0 {
		goto aa
	}
ab:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+D))) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	if h == be {
		goto ac
	}
	bf = B
ad:
	m.StepsLeft = b - 1
	b5 = Fn4921(m, l0, h, f+8)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	F = h + 1
	aA = b7
	bg = b5
	aB = bf
ae:
	if aA == 37 {
		goto af
	}
	if aA != 100 {
		goto ag
	}
	bh = u + v*24
	m.StepsLeft = b - 1
	cd = Fn4831(m, bh, 51, bh, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 4
g:
	if F == 0 {
		goto ah
	}
	bi = aB
ai:
	m.StepsLeft = b - 1
	ch = Fn4921(m, l0, F, u+v*24)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bj = F + 1
	bk = v + 1
	bl = ch
	bm = bi
aj:
	d = y + 2
	h = bj
	v = bk
	ar = bl
	B = bm
	goto D
X:
	az = bb
	goto Y
Z:
	F = h
	aA = bc
	bg = ar
	aB = B
	goto ae
aa:
	base.MemoryCopy(m, bd, d, D)
	goto ab
ac:
	b3 = *(*int32)(unsafe.Add(a, _consts[63]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	bf = b4
	goto ad
af:
	bj = F
	bk = v
	bl = bg
	bm = aB
	goto aj
ag:
	G = u + v*24
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b8 != 1 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	switch b9 - 6 {
	case 0:
		goto g
	case 1:
		goto ak
	default:
	}
	m.StepsLeft = b - 1
	Fn4664(m, G+8)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto g
ak:
	m.StepsLeft = b - 1
	ca = Fn4831(m, G, 51, G, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 6
	goto g
ah:
	cf = *(*int32)(unsafe.Add(a, _consts[63]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	bi = cg
	goto ai
L:
	ae = h
	c = ar
	bq = B
	goto Q
M:
	base.MemoryCopy(m, bn, d, e)
	goto N
O:
	cl = *(*int32)(unsafe.Add(a, _consts[63]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	bp = cm
	goto P
i:
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	i = 0
	goto b
l:
	goto i
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	cJ = 51
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cJ)
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL
	m.StepsLeft = b - 1
	Fn4849(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto l
S:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	cA = 53
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cC
	m.StepsLeft = b - 1
	Fn4849(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = -1
	goto i
R:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if br != 1 {
		goto al
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cr)
	cs = 12715476
	ct = *(*int32)(unsafe.Add(a, _consts[63]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = 4
	bt = cu + cv<<(uint(bs)%32)
	cP = *(*int64)(unsafe.Add(a, uint32(bt)))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+124))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(cy+cz<<(uint(bs)%32))+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	goto i
U:
	z = c - 24
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = z + 24
	if by == r {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(by-4))))
	switch cF - 54 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
h:
	z = z - 28
	goto am
an:
	bA = z + 8
	cH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cH != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = I
	goto h
ao:
	bz = z + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cG != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(bz))) = I
	goto h
}
func Fn5091(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, am, e, f, y, K, L, z, N, O, P, g, h, A, l, an int32
	var Q, n, ao, B, R, C, S, T, U, o, V, W, X, c, ap, aq int32
	var p, ar, q, Y, i, Z, aa, D, ab, E, j, ac, k, r, as, s int32
	var at, F, ad, G, H, ae, au, af, av, t, u, I, ag, ah, ai, aj int32
	var ak, d, aw, ax, v, ay, J, w, al int32
	_, _ = ao, at
	x = 0
	am = m.G0
	e = am - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = y - 42
	if base.B2i32(21 < uint32(K))|base.B2i32(int32(1)<<(uint(K)%32)&2097155 == x) == x {
		goto i
	}
	if y != 123 {
		goto b
	}
	N = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((O-58)&255) < 246 {
		o = N
		goto c
	}
	P = 0
	g = f + 2
	h = O
	A = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748365 <= A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	n = A * 10
	ao = base.B2i32(-2147483601-h < n)
	if -2147483601-h < n {
		goto l
	}
	B = P
m:
	if -2147483601-h < n {
		goto n
	}
	R = h - 48
o:
	C = R + n
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = g + 1
	if uint32((S-48)&255) < 10 {
		P = B
		g = T
		h = S
		A = C
		goto j
	}
	U = T - 1
	if B != 0 {
		o = U
		goto c
	}
	if 0 <= C {
		q = C
		goto f
	}
	o = U
c:
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 8472264
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	c = 0
	m.StepsLeft = b - 1
	ap = Fn5494(m, c, c, c, c, c, 14, V, 3, c, X, W, c, o-W, 8735765, e+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		q = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	m.StepsLeft = b - 1
	Fn5484(m, p, p, p, 14, p)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = c
f:
	Y = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z != 44 {
		t = i
		u = Y
		I = Z
		goto g
	}
	aa = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if D == 125 {
		ag = aa
		ah = 2147483647
		goto p
	}
	if uint32((D-58)&255) < 246 {
		goto d
	}
	ab = 0
	E = ab
	j = i + 2
	ac = ab
	k = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748365 <= E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = E * 10
	at = base.B2i32(-2147483601-k < s)
	if -2147483601-k < s {
		goto s
	}
	F = ac
t:
	if -2147483601-k < s {
		goto u
	}
	ad = k - 48
v:
	G = ad + s
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ae = j + 1
	if uint32((H-48)&255) < 10 {
		E = G
		j = ae
		ac = F
		k = H
		goto q
	}
	if F|base.B2i32(G < 0) != 0 {
		goto d
	}
	t = ae - 1
	u = G
	I = H
g:
	if I != 125 {
		goto w
	}
	ag = t
	ah = u
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag + 1
	J = ah
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 8
	if J != 0 {
		goto y
	}
	al = q
z:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = al
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L == 0 {
		goto h
	}
	switch y - 42 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	case 21:
		z = 3
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = z
	goto h
B:
	z = 5
	goto e
A:
	z = 4
	goto e
k:
	l = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = l + 1
	if uint32((an-48)&255) < 10 {
		l = Q
		goto C
	}
	o = Q - 1
	goto c
l:
	B = 1
	goto m
n:
	R = 0
	goto o
a:
	m.StepsLeft = b
	return
w:
	ai = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 8472284
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	d = 0
	m.StepsLeft = b - 1
	aw = Fn5494(m, d, d, d, d, d, 14, ai, 3, d, ak, aj, d, t-aj, 8735765, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto D
	}
E:
	J = u
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8472264)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	t = af
	u = Y
	I = av
	goto g
r:
	r = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((as-48)&255) < 10 {
		r = r + 1
		goto F
	}
	goto d
s:
	F = 1
	goto t
u:
	ad = 0
	goto v
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	m.StepsLeft = b - 1
	Fn5484(m, v, v, v, 14, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto E
y:
	al = J
	goto z
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, ay, b, L, N, O, q, P, Q, R, S, T, U, V, W, e int32
	var l, r, s, d, t, u, X, Y, Z, az, aA, n, aB, aC, aD, aE int32
	var aF, v, k, o, p, aG, aH, aI, aa, aJ, w, aK, ab, aL, aM, ac int32
	var aN, ad, aO, x, h, aP, aQ, ae, af, aR, f, y, ag, z, A, ah int32
	var ai, g, B, aj, aS, ak, al, C, am, an, D, ao, ap, E, aq, ar int32
	var F, as, at, G, au, av, H, aw, I, ax, i, j, aT, aU, aV, J int32
	_, _, _, _, _ = az, aB, aE, aR, aU
	K = 0
	ay = m.G0
	b = ay - 16
	m.G0 = b
	if base.B2i32(l1 == K)|base.B2i32(l2 == K) != 0 {
		goto c
	}
	L = l3 & 1
	if L != 0 {
		goto i
	}
	N = 10464480
j:
	if l3&4 != 0 {
		q = N
		goto f
	}
	if l3&8 != 0 {
		q = 10464608
		goto f
	}
	if L != 0 {
		goto k
	}
	O = 10464864
l:
	q = O
f:
	P = l1 + l2
	Q = b + 14
	R = b + 13
	S = b + 12
	T = b + 11
	U = b + 10
	V = b + 9
	W = b + 8
	e = l1
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = 0
	r = -1
	s = e
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = l + e
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= t {
		goto o
	}
	if l3&2 != 0 {
		n = r
		goto g
	}
	X = r
p:
	Y = 1
	Z = l + Y
	if uint32(e+(0-l1)+Z) < uint32(l2) {
		l = Z
		r = X
		s = s + Y
		goto n
	}
	if uint32(e+P-e) <= uint32(e) {
		goto c
	}
	m.StepsLeft = c - 1
	az = Fn5260(m, l0, P-e, e)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
i:
	N = 10464352
	goto j
k:
	O = 10464736
	goto l
g:
	if uint32(e) < uint32(d) {
		goto q
	}
r:
	if 0 <= n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	v = 0
	if base.B2i32(d == v)|base.B2i32(b == v) == v {
		goto t
	}
	if b == 0 {
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
u:
	x = -1
h:
	h = x
e:
	aP = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aP)
	aQ = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
	ae = 65533
	if h&2147483646 == 65534 {
		goto v
	}
	af = h
w:
	aR = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	f = af
y:
	y = f & 65280
	if y != 0 {
		goto z
	}
	ag = 0
A:
	z = f & 16711680
	if z != 0 {
		goto B
	}
	A = ag
C:
	if y != 0 {
		goto D
	}
	ah = f
E:
	if z != 0 {
		goto F
	}
	ai = ah
G:
	if ai&15790320 != 0 {
		goto H
	}
	g = A
I:
	B = int32(uint32(f)>>(uint(g)%32)) & 15
	if uint32(B) < 10 {
		goto J
	}
	aj = B + 55
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aj)
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 0 {
		goto L
	}
	ak = aS
M:
	if g == 0 {
		i = W
		j = b + 7
		goto b
	}
	al = g - 4
	C = int32(uint32(f)>>(uint(al)%32)) & 15
	if uint32(C) < 10 {
		goto N
	}
	am = C + 55
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(am)
	if al == 0 {
		i = V
		j = W
		goto b
	}
	an = g - 8
	D = int32(uint32(f)>>(uint(an)%32)) & 15
	if uint32(D) < 10 {
		goto P
	}
	ao = D + 55
Q:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ao)
	if an == 0 {
		i = U
		j = V
		goto b
	}
	ap = g - 12
	E = int32(uint32(f)>>(uint(ap)%32)) & 15
	if uint32(E) < 10 {
		goto R
	}
	aq = E + 55
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aq)
	if ap == 0 {
		i = T
		j = U
		goto b
	}
	ar = g - 16
	F = int32(uint32(f)>>(uint(ar)%32)) & 15
	if uint32(F) < 10 {
		goto T
	}
	as = F + 55
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(as)
	if ar == 0 {
		i = S
		j = T
		goto b
	}
	at = g - 20
	G = int32(uint32(f)>>(uint(at)%32)) & 15
	if uint32(G) < 10 {
		goto V
	}
	au = G + 55
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(au)
	if at == 0 {
		i = R
		j = S
		goto b
	}
	av = g - 24
	H = int32(uint32(f)>>(uint(av)%32)) & 15
	if uint32(H) < 10 {
		goto X
	}
	aw = H + 55
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aw)
	if av == 0 {
		i = Q
		j = R
		goto b
	}
	I = int32(uint32(f)>>(uint(g-28)%32)) & 15
	if uint32(I) < 10 {
		goto Z
	}
	ax = I + 55
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ax)
	i = b + 15
	j = Q
b:
	aT = 59
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aT)
	m.StepsLeft = c - 1
	aU = Fn5260(m, l0, j-b-2, b+4)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	J = l + (e + ak)
ab:
	if uint32(J-l1) < uint32(l2) {
		e = J
		goto m
	}
	goto c
o:
	u = int32(*(*int8)(unsafe.Add(a, uint32(t+q))))
	if u < 0 {
		X = u
		goto p
	}
	n = u
	goto g
d:
	m.StepsLeft = c
	return
q:
	m.StepsLeft = c - 1
	aB = Fn5260(m, l0, s-e, e)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	goto r
s:
	if t == 0 {
		goto c
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))))
	m.StepsLeft = c - 1
	aE = Fn5260(m, l0, aD, n+10464993)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	J = d + 1
	goto ab
t:
	k = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	o = k & 255
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= k {
		goto ac
	}
	if p < 2 {
		goto a
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -65 < aG {
		goto a
	}
	if uint32(k) <= 4294967263 {
		goto ad
	}
	if p == 2 {
		goto a
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -65 < aI {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto ae
	}
	if uint32(p) < 4 {
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < aL {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ac = o<<18&1835008 | aM&63<<12
	if uint32(ac-1114112) < 4293918720 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ad = 63
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = aN&ad | aO&ad<<6 | ac
	goto e
ac:
	if p <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = o
	goto e
ad:
	if uint32(k) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = o<<6&1984 | aH&63
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	aa = o << 12 & 61440
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	w = aa | aJ&63<<6
	if uint32(w) < 2048 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ab = w | aK&63
	if uint32(w) < 55296 {
		x = ab
		goto h
	}
	if uint32(aa) < 57344 {
		goto a
	}
	x = ab
	goto h
v:
	af = ae
	goto w
x:
	f = ae
	goto y
z:
	ag = 8
	goto A
B:
	A = 16
	goto C
D:
	ah = y
	goto E
F:
	ai = z
	goto G
H:
	g = A | 4
	goto I
J:
	aj = B | 48
	goto K
L:
	ak = 1
	goto M
N:
	am = C | 48
	goto O
P:
	ao = D | 48
	goto Q
R:
	aq = E | 48
	goto S
T:
	as = F | 48
	goto U
V:
	au = G | 48
	goto W
X:
	aw = H | 48
	goto Y
Z:
	ax = I | 48
	goto aa
}
func Fn5553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, z, A, k, g, O, P, Q, R, c, S, T, r, U, V int32
	var W, X, y, Y, s, Z, aa, ab, B, l, h, ac, ad, C, ae, d int32
	var af, t, ag, ah, ai, u, aj, ak, al, am, v, an, D, E, F, ao int32
	var G, H, w, ap, aq, ar, as, I, n, i, at, au, J, av, e, aw int32
	var x, ax, ay, az, o, aA int32
	var j, p, q int64
	var K, L float64
	N = m.G0
	f = N - 32
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v <= 0 {
		goto k
	}
	D = 1
	E = v - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != D {
		goto l
	}
	G = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = F + E<<2
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 3 {
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn5527(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, ar, w)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)+200))
	if n == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if i == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	at = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = au - 1
	o = i
c:
	m.StepsLeft = b - 1
	Fn5525(m, l0, o)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn5441(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn5484(m, Z, 0, aa, 12, s+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	K = Fn5528(m, y)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(B)+200))
	if l == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if h == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ac = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ad - 1
	u = h
f:
	m.StepsLeft = b - 1
	Fn5525(m, l0, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if k == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if g == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	O = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P - 1
	m.StepsLeft = b - 1
	Fn5525(m, l0, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5525(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	m.StepsLeft = b - 1
	Fn5525(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(r)+132))
	V = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5484(m, U, 0, V, 12, r+136)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
e:
	C = 0
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	d = m.T0[ae].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		u = C
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+132))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ag, 0, ah, 12, t+136)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = C
	goto f
r:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	u = d
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, f+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(F+v<<2-8)))
	G = ao
	goto m
d:
	J = 0
	av = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	e = m.T0[av].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		o = J
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ax, 0, ay, 12, x+136)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = J
	goto c
s:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	o = e
	goto c
}
func Fn5587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, c, am, an, B, ao, ap, C, aq, ar, l, D, E, F, as, G int32
	var H, at, q, au, av, I, aw, ax, J, ay, az, n, K, L, N, aA int32
	var O, P, aB, r, aC, aD, Q, aE, aF, R, aG, aH, s, o, S, T int32
	var U, aI, V, W, aJ, g, X, e, h, t, Y, Z, f, i, aa, ab int32
	var p, aK, ac, ad, aL, ae, aM, j, u, af, ag, ah, k, v, aN, ai int32
	var w, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, x, d, y, aj, z, ak, A float64
	al = m.G0
	c = al - 80
	m.G0 = c
	if l1 <= 1 {
		goto q
	}
	if 4 <= uint32(l1) {
		goto r
	}
	if l1 == 3 {
		goto s
	}
	x = float64(0)
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if aw == 3 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay == 3 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+48)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
q:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
r:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao == 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if aq == 3 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto u
	}
	D = 1
	E = l - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != D {
		goto v
	}
	G = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = F + E<<2
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	q = at
x:
	a0 = *(*float64)(unsafe.Add(a, uint32(q)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, au, q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = a0
	goto t
u:
	q = 0
	goto x
v:
	as = *(*int32)(unsafe.Add(a, uint32(F+l<<2-8)))
	G = as
	goto w
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		goto y
	}
	K = 1
	L = n - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != K {
		goto z
	}
	O = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	r = aB
B:
	d = *(*float64)(unsafe.Add(a, uint32(r)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aC, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aE == 4 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if aG == 4 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c - -64)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	r = 0
	goto B
z:
	aA = *(*int32)(unsafe.Add(a, uint32(N+n<<2-8)))
	O = aA
	goto A
l:
	s = 0
	if l0 == s {
		g = s
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		g = s
		goto m
	}
	S = 1
	T = o - S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != S {
		goto C
	}
	V = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	W = U + T<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	g = aJ
m:
	if base.F64_lt(d, float64(2.147483647e+09)) == 0 {
		e = 2147483647
		goto d
	}
	if base.F64_ge(d, float64(1)) == 0 {
		e = 1
		goto d
	}
	X = base.I32_trunc_sat_f64_s(d)
	if base.F64_ge(base.F64_sub(d, base.F64_floor(d)), float64(0.5)) == 0 {
		e = X
		goto d
	}
	e = X + 1
d:
	if l1 != 3 {
		h = 2147483646
		goto e
	}
	y = base.F64_floor(x)
	if base.F64_ge(base.F64_sub(x, y), float64(0.5)) != 0 {
		goto E
	}
	aj = y
F:
	z = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, z), float64(0.5)) != 0 {
		goto G
	}
	ak = z
H:
	A = base.F64_add(aj, ak)
	if base.F64_ge(A, float64(1)) == 0 {
		h = 0
		goto e
	}
	if base.F64_lt(A, float64(2.147483647e+09)) == 0 {
		h = 2147483646
		goto e
	}
	h = base.I32_trunc_sat_f64_s(A) - 1
e:
	if h < e {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Y = 0
	if t == Y {
		goto I
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z == 0 {
		goto J
	}
	f = t
	i = Z
	aa = Y
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = f + 1
	if 0 <= base.I32_extend8_s(i) {
		j = ab
		goto f
	}
	p = -1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if -65 < aK {
		k = p
		goto c
	}
	ac = f + 2
	ad = 224
	if i&ad != ad {
		j = ac
		goto f
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if -65 < aL {
		k = p
		goto c
	}
	ae = 240
	if i&ae == ae {
		goto L
	}
	j = f + 3
f:
	u = aa + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af != 0 {
		f = j
		i = af
		aa = u
		goto K
	}
	ag = 0
	if ag < u {
		goto M
	}
	ah = ag
N:
	k = ah
c:
	v = k
o:
	if v < e {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ai = e - 1
	m.StepsLeft = b - 1
	w = Fn5041(m, aN, ai, h-ai)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if w == 0 {
		goto O
	}
p:
	m.StepsLeft = b - 1
	aQ = Fn5552(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aY, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(U+o<<2-8)))
	V = aI
	goto D
n:
	m.StepsLeft = b - 1
	aV = Fn5552(m, l0, 8762000)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto P
E:
	aj = base.F64_add(y, float64(1))
	goto F
G:
	ak = base.F64_add(z, float64(1))
	goto H
I:
	v = -1
	goto o
J:
	v = 0
	goto o
L:
	if i&248 != 240 {
		k = p
		goto c
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < aM {
		k = p
		goto c
	}
	j = f + 4
	goto f
M:
	ah = u
	goto N
O:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn5701(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aM, aN, aO, R, w, aP, aQ, aR, S, x, T, U, V, y, W int32
	var X, r, aS, Y, Z, aT, aa, ab, c, ac, ad, ae, af, ag, g, aU int32
	var d, aV, ah, ai, aW, aj, aX, aY, aZ, a0, a1, z, e, ak, h, A int32
	var B, s, a2, C, al, t, D, a3, a4, a5, k, E, a6, a7, a8, am int32
	var a9, ba, bb, an, ao, bc, bd, o, ap, aq, l, ar, as, p, F, at int32
	var be, G, H, n, u, I, bf, J, au, av, i, K, q, L, bg, aw int32
	var N, bh, bi, bj, O, ax, ay, az, aA, aB, aC, aD, j, aE, P, aF int32
	var bk, bl, aG, v, aH, aI, bm, bn, aJ, bo, bp, Q, aK, aL, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA int32
	f = 0
	if l1 == f {
		goto d
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aM != 17 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	if aN&32 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aO != 0 {
		goto d
	}
	if l1 == 0 {
		c = -1
		goto b
	}
	R = 1
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	if w&R != 0 {
		c = R
		goto b
	}
	if w&2 != 0 {
		c = 0
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch aP + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto p
	case 1, 4:
		Y = w
		goto i
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto e
	default:
		c = -1
	case 18:
		goto q
	case 19, 20, 21:
		goto r
	}
b:
	ac = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if ac != 0 {
		goto s
	}
	g = f
t:
	aU = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	d = m.T0[aU].(func(*base.Module, int32) int32)(m, g<<2)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	if c == 0 {
		goto v
	}
	z = f
	e = f
w:
	ak = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if ak != 0 {
		goto x
	}
	as = z
y:
	if g != 0 {
		goto z
	}
	bk = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
j:
	if as == 1 {
		goto A
	}
	if e == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5102(m, e, 0)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
k:
	bz = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	bA = bz | 32
	*(*uint16)(unsafe.Add(b, uint32(l1)+50)) = uint16(bA)
d:
	m.StepsLeft = a
	return
l:
	*(*uint16)(unsafe.Add(b, uint32(l1)+50)) = uint16(ab)
	c = aa
	goto b
e:
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	aa = 0
	ab = aT | 2
	goto l
i:
	Z = 1
	aa = Z
	ab = Y | Z
	goto l
h:
	switch r {
	case 0:
		goto e
	case 1:
		goto B
	default:
		c = r
		goto b
	}
r:
	V = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if V == 0 {
		c = 1
		goto b
	}
	y = V
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn5740(m, y)
	b = m.M
	a = m.StepsLeft
	if W != 1 {
		r = W
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(y)+32))
	if X != 0 {
		y = X
		goto C
	}
	c = 1
	goto b
q:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == 0 {
		goto e
	}
	x = S
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn5740(m, x)
	b = m.M
	a = m.StepsLeft
	if T != 0 {
		r = T
		goto h
	}
	U = *(*int32)(unsafe.Add(b, uint32(x)+32))
	if U != 0 {
		x = U
		goto D
	}
	goto e
p:
	aQ = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	aR = Fn5740(m, aQ)
	b = m.M
	a = m.StepsLeft
	r = aR
	goto h
B:
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	Y = aS
	goto i
s:
	ad = ac
	ae = f
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = ae + 1
	ag = *(*int32)(unsafe.Add(b, uint32(ad)+32))
	if ag != 0 {
		ad = ag
		ae = af
		goto E
	}
	g = af
	goto t
a:
	m.StepsLeft = a
	return
u:
	ah = 0
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ai == ah {
		goto F
	}
	aj = ah
G:
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = aX + 1
	aY = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5484(m, ai, aj, aY, 18, 0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
F:
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aj = aW
	goto G
v:
	m.StepsLeft = a - 1
	a0 = Fn5100(m, 10)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = 1
	e = a0
	goto w
x:
	h = ak
	A = z
	B = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn5702(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d+B<<2))) = s
	C = 0
	if s == C {
		l = C
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(s)))
	if al == 0 {
		l = C
		goto f
	}
	if A != 1 {
		l = A
		goto f
	}
	t = al
	D = s + 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(t)))
	switch a3 - 3 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	l = -1
f:
	ar = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if ar != 0 {
		h = ar
		A = l
		B = B + 1
		goto H
	}
	as = l
	goto y
L:
	if o != 0 {
		goto M
	}
	aq = 1
N:
	l = aq
	goto f
g:
	if o == 0 {
		goto O
	}
P:
	goto L
K:
	k = *(*int32)(unsafe.Add(b, uint32(t)+12))
	E = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if E != 0 {
		goto Q
	}
	if k != 0 {
		goto R
	}
	ao = 0
S:
	m.StepsLeft = a - 1
	bc = Fn5110(m, e, 8394162, ao, h)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = bc
	goto g
J:
	m.StepsLeft = a - 1
	a4 = Fn5110(m, e, 8403940, 0, h)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto g
Q:
	if k == 0 {
		goto T
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if a8 != 0 {
		goto U
	}
	am = 0
V:
	m.StepsLeft = a - 1
	a9 = Fn5110(m, e, E, am, h)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = a9
	goto g
T:
	m.StepsLeft = a - 1
	a6 = Fn5110(m, e, E, 0, h)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = a6
	goto g
U:
	am = k
	goto V
R:
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bb != 0 {
		goto W
	}
	an = 0
X:
	ao = an
	goto S
W:
	an = k
	goto X
O:
	ap = *(*int32)(unsafe.Add(b, uint32(D)))
	if ap != 0 {
		t = ap
		D = D + 4
		goto I
	}
	goto P
M:
	aq = -1
	goto N
Y:
	aG = 0
	if g != 1 {
		goto Z
	}
	aK = aG
aa:
	aL = *(*int32)(unsafe.Add(b, uint32(d+aK<<2)))
	if aL == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bq].(func(*base.Module, int32))(m, aL)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bs].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	bv = bu | 4
	*(*uint16)(unsafe.Add(b, uint32(l1)+50)) = uint16(bv)
	goto j
z:
	p = 0
	F = f
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = d + p<<2
	be = *(*int32)(unsafe.Add(b, uint32(at)))
	G = 0
	if base.B2i32(be == G)|base.B2i32(p == G) == G {
		goto ac
	}
	P = F
ad:
	aF = p + 1
	if g != aF {
		p = aF
		F = P
		goto ab
	}
	goto Y
ac:
	H = 0
	n = F
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+H<<2)))
	if u == 0 {
		j = n
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(at)))
	if I == 0 {
		j = n
		goto c
	}
	bf = *(*int32)(unsafe.Add(b, uint32(I)))
	if bf == 0 {
		j = n
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(u)))
	if J == 0 {
		j = n
		goto c
	}
	au = u + 4
	av = 0
	i = I
	K = J
	q = au
	L = base.B2i32(base.B2i32(J == av) == av)
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	bi = Fn5703(m, bh, K)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto ag
	}
	O = *(*int32)(unsafe.Add(b, uint32(q)))
	ax = q + 4
	if O == 0 {
		aB = i
		aC = O
		aD = ax
		goto o
	}
	ay = i
	az = O
	aA = ax
ah:
	i = ay
	K = az
	q = aA
	L = 1
	goto n
ai:
	P = j
	goto ad
c:
	aE = H + 1
	if aE != p {
		H = aE
		n = j
		goto ae
	}
	goto ai
o:
	i = aB
	K = aC
	q = aD
	L = 0
	goto n
ag:
	j = 1
	goto c
af:
	bg = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if bg == 0 {
		j = n
		goto c
	}
	aw = i + 4
	N = *(*int32)(unsafe.Add(b, uint32(u)))
	if N == 0 {
		aB = aw
		aC = N
		aD = q
		goto o
	}
	ay = aw
	az = N
	aA = au
	goto ah
Z:
	v = d
	aH = aG
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(v)))
	if aI != 0 {
		goto ak
	}
al:
	aJ = *(*int32)(unsafe.Add(b, uint32(v+4)))
	if aJ != 0 {
		goto am
	}
an:
	Q = aH + 2
	if g&-2 != Q {
		v = v + 8
		aH = Q
		goto aj
	}
	if g&1 == 0 {
		goto m
	}
	aK = Q
	goto aa
ak:
	bm = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, aI)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto al
am:
	bo = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bo].(func(*base.Module, int32))(m, aJ)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto an
A:
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = e
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	bx = bw | 16
	*(*uint16)(unsafe.Add(b, uint32(l1)+50)) = uint16(bx)
	goto k
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, ad, ae, o, x, af, y, c, z, A, ag, ah, ai, aj, B, ak int32
	var al, am, C, an, ao, ap, aq, ar, as, at, au, av, D, p, aw, d int32
	var E, F, ax, ay, az, aA, aB, G, aC, aD, aE, aF, aG, aH, aI, H int32
	var aJ, aK, e, I, aL, aM, aN, aO, q, J, aP, aQ, aR, f, K, g int32
	var L, N, aS, aT, aU, aV, aW, O, aX, aY, aZ, P, a0, a1, h, Q int32
	var a2, a3, a4, a5, r, a6, a7, R, a8, a9, i, s, j, S, ba, bb int32
	var bc, bd, T, U, be, bf, bg, t, V, k, W, X, bh, bi, bj, bk int32
	var Y, bl, bm, bn, Z, bo, bp, aa, bq, br, l, u, n, ab, bs, bt int32
	var bu, bv, ac, bw, bx, v, by, bz int32
	_ = by
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if l2 != 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch ar - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
s:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	m.StepsLeft = a - 1
	by = Fn5042(m, l0)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto s
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	V = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if V != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if Z != 0 {
		u = Z
		n = 0
		goto g
	}
	m.StepsLeft = a - 1
	bo = Fn5036(m, 0, 8695286)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = bo
h:
	u = l
	n = l
g:
	m.StepsLeft = a - 1
	ab = Fn5036(m, t, u)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ab
	if n != 0 {
		goto u
	}
	ac = ab
v:
	m.StepsLeft = a - 1
	bw = Fn5036(m, ac, 8723667)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	v = bw
	goto b
c:
	m.StepsLeft = a - 1
	S = Fn5036(m, x, s)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = S
	if j != 0 {
		goto w
	}
	T = S
x:
	m.StepsLeft = a - 1
	U = Fn5036(m, T, 8723882)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = U
	m.StepsLeft = a - 1
	bf = Fn5036(m, U, 8707858)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = bf
	goto f
d:
	s = i
	j = i
	goto c
i:
	m.StepsLeft = a - 1
	a8 = Fn5036(m, R, 8695286)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = a8
	goto d
p:
	w = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if 2 <= uint32(w-1) {
		goto y
	}
	if w == 2 {
		goto z
	}
	m.StepsLeft = a - 1
	ap = Fn5022(m, 8707770)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = ap
	goto f
y:
	m.StepsLeft = a - 1
	ad = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = ad
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
z:
	o = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	m.StepsLeft = a - 1
	x = Fn5022(m, 8707770)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	y = *(*int32)(unsafe.Add(b, uint32(o)+36))
	if y != 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if C != 0 {
		s = C
		j = 0
		goto c
	}
	m.StepsLeft = a - 1
	an = Fn5036(m, 0, 8695286)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	i = an
	goto d
A:
	c = *(*int32)(unsafe.Add(b, uint32(o)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if z == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	ag = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn5036(m, ag, z)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5036(m, ai, 8388869)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		R = B
		goto i
	}
	m.StepsLeft = a - 1
	al = Fn5036(m, B, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = al
	goto d
B:
	A = 0
	if c != 0 {
		s = c
		j = A
		goto c
	}
	R = A
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	K = *(*int32)(unsafe.Add(b, uint32(l1)+108))
	g = *(*int32)(unsafe.Add(b, uint32(K)+12))
	L = *(*int32)(unsafe.Add(b, uint32(K)+16))
	if L == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aT = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn5036(m, aT, L)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5036(m, aV, 8388869)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		P = O
		goto k
	}
	m.StepsLeft = a - 1
	aY = Fn5036(m, O, g)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
D:
	m.StepsLeft = a - 1
	Q = Fn5036(m, f, h)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = Q
	if h == 0 {
		r = Q
		goto l
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[a3].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = a5
l:
	m.StepsLeft = a - 1
	a6 = Fn5036(m, r, 8723667)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	v = a6
	goto b
e:
	m.StepsLeft = a - 1
	J = Fn5036(m, q, 8723882)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	m.StepsLeft = a - 1
	aQ = Fn5036(m, J, 8707858)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = aQ
	goto j
m:
	m.StepsLeft = a - 1
	I = Fn5036(m, p, e)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = I
	if e == 0 {
		q = I
		goto e
	}
	aM = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = aO
	goto e
n:
	m.StepsLeft = a - 1
	aJ = Fn5036(m, H, 8695286)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
	goto m
q:
	m.StepsLeft = a - 1
	aH = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = aH
	goto b
r:
	as = *(*int32)(unsafe.Add(b, uint32(l1)+108))
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	if at == 2 {
		goto E
	}
	m.StepsLeft = a - 1
	aF = Fn5022(m, 8707770)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = aF
	goto j
E:
	au = *(*int32)(unsafe.Add(b, uint32(l1)+100))
	av = *(*int32)(unsafe.Add(b, uint32(l1)+96))
	D = *(*int32)(unsafe.Add(b, uint32(au+av<<2)))
	m.StepsLeft = a - 1
	p = Fn5022(m, 8707770)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	d = *(*int32)(unsafe.Add(b, uint32(D)+12))
	E = *(*int32)(unsafe.Add(b, uint32(D)+16))
	if E == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	ay = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn5036(m, ay, E)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5036(m, aA, 8388869)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		H = G
		goto n
	}
	m.StepsLeft = a - 1
	aD = Fn5036(m, G, d)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
	goto m
F:
	if d == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	F = Fn5036(m, p, d)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = F
	q = F
	goto e
G:
	H = 0
	goto n
k:
	m.StepsLeft = a - 1
	a0 = Fn5036(m, P, 8695286)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = a0
	goto D
C:
	if g == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	N = Fn5036(m, f, g)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = N
	r = N
	goto l
H:
	P = 0
	goto k
w:
	bb = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = bd
	goto x
o:
	m.StepsLeft = a - 1
	bq = Fn5036(m, aa, 8695286)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	l = bq
	goto h
t:
	k = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	W = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if W == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	bh = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn5036(m, bh, W)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn5036(m, bj, 8388869)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if k == 0 {
		aa = Y
		goto o
	}
	m.StepsLeft = a - 1
	bm = Fn5036(m, Y, k)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	l = bm
	goto h
I:
	X = 0
	if k != 0 {
		u = k
		n = X
		goto g
	}
	aa = X
	goto o
u:
	bt = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bt].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = bv
	goto v
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, bS, d, bT, o, bU, bV, bW, bX, bY, bZ, p, aG, h, aH, H int32
	var aI, I, J, aJ, b0, aK, q, aL, aM, K, aN, L, N, aO, b1, aP int32
	var r, b2, aQ, aR, l, b3, O, aS, P, Q, aT, b4, aU, s, aV, b5 int32
	var b6, aW, c, e, b7, R, aX, S, T, aY, b8, aZ, t, b9, U, a0 int32
	var V, W, a1, ca, a2, u, a3, i, a4, X, a5, Y, Z, a6, cb, a7 int32
	var v, a8, a9, aa, ba, ab, ac, bb, cc, bc, w, cd, bd, x, ce, cf int32
	var be, ad, cg, bf, n, ch, ae, bg, af, ag, bh, ci, bi, y, bj, cj int32
	var ck, cl, ah, bk, ai, aj, bl, cm, bm, z, cn, ak, bn, al, am, bo int32
	var co, bp, A, bq, g, br, an, bs, ao, ap, bt, cp, bu, B, aq, bv int32
	var ar, as, bw, cq, bx, C, at, by, au, av, bz, cr, bA, D, cs, aw int32
	var bB, ax, ay, bC, ct, bD, E, cu, bE, bF, j, cv, az, bG, aA, aB int32
	var bH, cw, bI, F, cx, aC, bJ, aD, aE, bK, cy, bL, G, bM, cz, cA int32
	var cB, cC, bN, cD, cE, bO, bP, cF, bQ, cG, cH, f, bR, aF int32
	_, _, _, _ = b5, cj, cB, cD
	k = 0
	bS = m.G0
	d = bS - 32
	m.G0 = d
	if l1 == k {
		aF = k
		goto v
	}
	if l2 == 0 {
		p = k
		goto w
	}
	bT = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	o = m.T0[bT].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if o == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(o))) = 0
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = l1
	p = o
w:
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if aG == 0 {
		goto d
	}
	h = aG
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if aH == 0 {
		goto F
	}
	aM = aH
G:
	K = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	aN = 8611803
	if K == aN {
		goto H
	}
	if K == 0 {
		goto I
	}
	L = K
	N = aN
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aO != b1 {
		goto K
	}
	aP = 1
	if aO != 0 {
		L = L + aP
		N = N + aP
		goto J
	}
	r = 1
e:
	if r == 0 {
		goto x
	}
L:
	m.StepsLeft = a - 1
	Fn5846(m, l0, h)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
x:
	aQ = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if aQ != 0 {
		h = aQ
		goto E
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if aR == 0 {
		goto d
	}
	l = aR
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(l)+36))
	if b3 == 0 {
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if aV != 0 {
		l = aV
		goto M
	}
d:
	aW = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aW == 0 {
		aF = p
		goto v
	}
	c = aW
	e = k
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if b7 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aX = 8482357
	if R == aX {
		goto Q
	}
	if R == 0 {
		goto R
	}
	S = R
	T = aX
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aY != b8 {
		goto T
	}
	aZ = 1
	if aY != 0 {
		S = S + aZ
		T = T + aZ
		goto S
	}
	t = 1
f:
	if t == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	U = *(*int32)(unsafe.Add(b, uint32(b9)+8))
	a0 = 8611803
	if U == a0 {
		goto U
	}
	if U == 0 {
		goto V
	}
	V = U
	W = a0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if a1 != ca {
		goto X
	}
	a2 = 1
	if a1 != 0 {
		V = V + a2
		W = W + a2
		goto W
	}
	u = 1
g:
	if u == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if a3 != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	x = Fn5983(m, 29)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if x == 0 {
		f = e
		goto b
	}
	cf = *(*int32)(unsafe.Add(b, uint32(x)))
	if cf != 1 {
		goto aa
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if bf == 0 {
		f = e
		goto b
	}
	n = bf
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if ch == 0 {
		goto ac
	}
ad:
	bj = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if bj != 0 {
		n = bj
		goto ab
	}
	f = e
b:
	bR = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bR != 0 {
		c = bR
		e = f
		goto P
	}
	aF = p
v:
	m.G0 = d + 32
	m.StepsLeft = a
	return aF
a:
	m.StepsLeft = a
	return 0
D:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	bV = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = bV + 1
	bW = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, bW, bX, bY, 16, 0)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	p = k
	goto w
F:
	H = *(*int32)(unsafe.Add(b, uint32(h)+8))
	aI = 8576377
	if H == aI {
		goto ae
	}
	if H == 0 {
		goto af
	}
	I = H
	J = aI
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aJ != b0 {
		goto ah
	}
	aK = 1
	if aJ != 0 {
		I = I + aK
		J = J + aK
		goto ag
	}
	q = 1
h:
	if q == 0 {
		goto L
	}
	aL = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if aL == 0 {
		goto x
	}
	aM = aL
	goto G
ae:
	q = 1
	goto h
af:
	q = 0
	goto h
ah:
	q = 0
	goto h
H:
	r = 1
	goto e
I:
	r = 0
	goto e
K:
	r = 0
	goto e
ai:
	m.StepsLeft = a - 1
	b5 = Fn5841(m, l0, l)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto d
N:
	O = *(*int32)(unsafe.Add(b, uint32(l)+8))
	aS = 8576377
	if O == aS {
		goto aj
	}
	if O == 0 {
		goto ak
	}
	P = O
	Q = aS
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aT != b4 {
		goto am
	}
	aU = 1
	if aT != 0 {
		P = P + aU
		Q = Q + aU
		goto al
	}
	s = 1
i:
	if s != 0 {
		goto ai
	}
	goto O
aj:
	s = 1
	goto i
ak:
	s = 0
	goto i
am:
	s = 0
	goto i
c:
	if e != 0 {
		goto z
	}
	bN = 0
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bN
	m.StepsLeft = a - 1
	cD = Fn5831(m, d+28, bN, l1)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bO = 8686552
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bO
	bP = *(*int32)(unsafe.Add(b, uint32(d)+28))
	*(*int32)(unsafe.Add(b, uint32(d))) = bP
	m.StepsLeft = a - 1
	Fn5839(m, l0, c, 3033, 2, bP, bO, 0, 8754587, d)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if bQ == 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[cG].(func(*base.Module, int32))(m, bQ)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
z:
	f = 1
	goto b
y:
	cl = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if cl == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	bk = 8490591
	if ah == bk {
		goto an
	}
	if ah == 0 {
		goto ao
	}
	ai = ah
	aj = bk
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bl != cm {
		goto aq
	}
	bm = 1
	if bl != 0 {
		ai = ai + bm
		aj = aj + bm
		goto ap
	}
	z = 1
j:
	if z == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ak = *(*int32)(unsafe.Add(b, uint32(cn)+8))
	bn = 8611803
	if ak == bn {
		goto ar
	}
	if ak == 0 {
		goto as
	}
	al = ak
	am = bn
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bo != co {
		goto au
	}
	bp = 1
	if bo != 0 {
		al = al + bp
		am = am + bp
		goto at
	}
	A = 1
k:
	if A == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if bq == 0 {
		f = e
		goto b
	}
	g = bq
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if br == 0 {
		goto aw
	}
	aq = *(*int32)(unsafe.Add(b, uint32(br)+8))
	bv = 8611803
	if aq == bv {
		goto ax
	}
	if aq == 0 {
		goto ay
	}
	ar = aq
	as = bv
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bw != cq {
		goto aA
	}
	bx = 1
	if bw != 0 {
		ar = ar + bx
		as = as + bx
		goto az
	}
	C = 1
l:
	if C != 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(b, uint32(g)+8))
	by = 8529696
	if at == by {
		goto aB
	}
	if at == 0 {
		goto aC
	}
	au = at
	av = by
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bz != cr {
		goto aE
	}
	bA = 1
	if bz != 0 {
		au = au + bA
		av = av + bA
		goto aD
	}
	D = 1
m:
	if D == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(b, uint32(g)+36))
	aw = *(*int32)(unsafe.Add(b, uint32(cs)+8))
	bB = 8568525
	if aw == bB {
		goto aF
	}
	if aw == 0 {
		goto aG
	}
	ax = aw
	ay = bB
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bC != ct {
		goto aI
	}
	bD = 1
	if bC != 0 {
		ax = ax + bD
		ay = ay + bD
		goto aH
	}
	E = 1
o:
	if E != 0 {
		goto n
	}
A:
	m.StepsLeft = a - 1
	Fn5846(m, l0, g)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
n:
	bE = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if bE != 0 {
		g = bE
		goto av
	}
	bF = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if bF == 0 {
		f = e
		goto b
	}
	j = bF
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = *(*int32)(unsafe.Add(b, uint32(j)+36))
	if cv == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(b, uint32(j)+8))
	bG = 8529696
	if az == bG {
		goto aK
	}
	if az == 0 {
		goto aL
	}
	aA = az
	aB = bG
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if bH != cw {
		goto aN
	}
	bI = 1
	if bH != 0 {
		aA = aA + bI
		aB = aB + bI
		goto aM
	}
	F = 1
p:
	if F == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(b, uint32(j)+36))
	aC = *(*int32)(unsafe.Add(b, uint32(cx)+8))
	bJ = 8568525
	if aC == bJ {
		goto aO
	}
	if aC == 0 {
		goto aP
	}
	aD = aC
	aE = bJ
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bK != cy {
		goto aR
	}
	bL = 1
	if bK != 0 {
		aD = aD + bL
		aE = aE + bL
		goto aQ
	}
	G = 1
q:
	if G != 0 {
		goto aS
	}
B:
	bM = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if bM != 0 {
		j = bM
		goto aJ
	}
	f = e
	goto b
Q:
	t = 1
	goto f
R:
	t = 0
	goto f
T:
	t = 0
	goto f
U:
	u = 1
	goto g
V:
	u = 0
	goto g
X:
	u = 0
	goto g
Y:
	i = a3
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if a4 == 0 {
		goto aU
	}
	a9 = a4
aV:
	aa = *(*int32)(unsafe.Add(b, uint32(a9)+8))
	ba = 8611803
	if aa == ba {
		goto aW
	}
	if aa == 0 {
		goto aX
	}
	ab = aa
	ac = ba
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bb != cc {
		goto aZ
	}
	bc = 1
	if bb != 0 {
		ab = ab + bc
		ac = ac + bc
		goto aY
	}
	w = 1
r:
	if w == 0 {
		goto C
	}
a0:
	m.StepsLeft = a - 1
	Fn5846(m, l0, i)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
C:
	bd = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if bd != 0 {
		i = bd
		goto aT
	}
	goto Z
aU:
	X = *(*int32)(unsafe.Add(b, uint32(i)+8))
	a5 = 8565864
	if X == a5 {
		goto a1
	}
	if X == 0 {
		goto a2
	}
	Y = X
	Z = a5
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if a6 != cb {
		goto a4
	}
	a7 = 1
	if a6 != 0 {
		Y = Y + a7
		Z = Z + a7
		goto a3
	}
	v = 1
s:
	if v == 0 {
		goto a0
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if a8 == 0 {
		goto C
	}
	a9 = a8
	goto aV
a1:
	v = 1
	goto s
a2:
	v = 0
	goto s
a4:
	v = 0
	goto s
aW:
	w = 1
	goto r
aX:
	w = 0
	goto r
aZ:
	w = 0
	goto r
aa:
	be = *(*int32)(unsafe.Add(b, uint32(x)+8))
	ad = 0
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = be
	m.StepsLeft = a - 1
	Fn5839(m, l0, c, 3069, 2, be, ad, ad, 8755338, d+16)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f = e
	goto b
a5:
	m.StepsLeft = a - 1
	cj = Fn5842(m, l0, n, x, 0)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	f = e
	goto b
ac:
	ae = *(*int32)(unsafe.Add(b, uint32(n)+8))
	bg = 8565864
	if ae == bg {
		goto a6
	}
	if ae == 0 {
		goto a7
	}
	af = ae
	ag = bg
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bh != ci {
		goto a9
	}
	bi = 1
	if bh != 0 {
		af = af + bi
		ag = ag + bi
		goto a8
	}
	y = 1
t:
	if y != 0 {
		goto a5
	}
	goto ad
a6:
	y = 1
	goto t
a7:
	y = 0
	goto t
a9:
	y = 0
	goto t
an:
	z = 1
	goto j
ao:
	z = 0
	goto j
aq:
	z = 0
	goto j
ar:
	A = 1
	goto k
as:
	A = 0
	goto k
au:
	A = 0
	goto k
aw:
	an = *(*int32)(unsafe.Add(b, uint32(g)+8))
	bs = 8565864
	if an == bs {
		goto ba
	}
	if an == 0 {
		goto bb
	}
	ao = an
	ap = bs
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bt != cp {
		goto bd
	}
	bu = 1
	if bt != 0 {
		ao = ao + bu
		ap = ap + bu
		goto bc
	}
	B = 1
u:
	if B == 0 {
		goto A
	}
	goto n
ba:
	B = 1
	goto u
bb:
	B = 0
	goto u
bd:
	B = 0
	goto u
ax:
	C = 1
	goto l
ay:
	C = 0
	goto l
aA:
	C = 0
	goto l
aB:
	D = 1
	goto m
aC:
	D = 0
	goto m
aE:
	D = 0
	goto m
aF:
	E = 1
	goto o
aG:
	E = 0
	goto o
aI:
	E = 0
	goto o
aS:
	m.StepsLeft = a - 1
	cz = Fn5983(m, 17)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cB = Fn5842(m, l0, j, cz, 0)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	f = e
	goto b
aK:
	F = 1
	goto p
aL:
	F = 0
	goto p
aN:
	F = 0
	goto p
aO:
	G = 1
	goto q
aP:
	G = 0
	goto q
aR:
	G = 0
	goto q
}
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ae, h, w, x, af, y, n, z, ag, c, ah, ai, A, B, aj int32
	var C, D, ak, al, E, F, am, an, ao, G, H, ap, aq, ar, I, J int32
	var as, at, K, L, au, av, N, O, aw, ax, ay, az, aA, aB, o, aC int32
	var aD, P, i, aE, aF, aG, aH, f, e, Q, aI, p, aJ, aK, aL, aM int32
	var aN, q, aO, R, aP, S, j, aQ, aR, aS, T, aT, aU, r, U, g int32
	var aV, s, t, aW, V, W, d, X, aX, aY, Y, aZ, Z, a0, a1, aa int32
	var ab, a2, ac, u, v, a3, a4, a5, ad, k int32
	l = 0
	ae = m.G0
	h = ae - 16
	m.G0 = h
	if l1 == l {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w&2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w | 2
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 0 < af {
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ac == 0 {
		goto g
	}
	u = ac
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a3&2 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a4 = Fn5865(m, l0, v)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == -1 {
		k = -1
		goto f
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad != 0 {
		u = ad
		goto p
	}
g:
	k = 0
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
m:
	k = -1
	goto f
n:
	y = x
	n = l
	z = l
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(ag+n)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ah - 4 {
	case 0, 1:
		goto r
	default:
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 18, 19, 20:
		goto x
	}
	m.StepsLeft = b - 1
	ay = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aA = Fn5036(m, ay, 8546103)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn5036(m, aA, 8756649)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aD - 1 {
	case 0:
		goto y
	case 1:
		P = 1818
		goto i
	default:
	}
z:
	if o == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
d:
	aa = z + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aa < a2 {
		y = ab
		n = n + 4
		z = aa
		goto q
	}
	goto o
j:
	m.StepsLeft = b - 1
	aT = Fn5109(m, T, f, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	switch U - 2 {
	case 0, 19, 20, 21, 22:
		goto A
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		s = r
		goto k
	case 2, 3, 12:
		g = 36
		goto e
	case 4, 5, 6:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15, 23:
		goto E
	case 24:
		goto F
	default:
	}
	if U != 2000 {
		s = r
		goto k
	}
F:
	g = 20
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c+g)))
	s = aV
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 1 {
		goto G
	}
	switch t - 1 {
	case 0, 3:
		W = 8487532
		goto H
	case 1:
		goto I
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	case 15:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	case 21:
		goto T
	case 22:
		goto U
	case 23:
		goto V
	case 24:
		goto W
	case 25:
		goto X
	default:
	}
	switch t - 2000 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
J:
	W = 8414850
H:
	d = W
a:
	X = d
aa:
	m.StepsLeft = b - 1
	aX = Fn5874(m, h+12, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1761, s, c, 8405193, X, aX, Y, Y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Z == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto d
c:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		T = Q
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	p = Fn5101(m, 10, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		T = p
		goto j
	}
	m.StepsLeft = b - 1
	aK = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn5036(m, aK, 8557379)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn5036(m, aM, 8756649)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	R = -1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aP - 1 {
	case 0:
		goto ab
	case 1:
		S = 1818
		goto l
	default:
	}
ac:
	if q == 0 {
		k = R
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	k = R
	goto f
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+52))
	f = B
	e = aH + 28
	goto c
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aw) <= 1 {
		f = N
		e = O + 44
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O)+52))
	f = N
	e = ax + 44
	goto c
x:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(au) <= 1 {
		f = K
		e = L + 76
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+52))
	f = K
	e = av + 76
	goto c
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if ar&8 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(as) <= 1 {
		f = I
		e = J + 36
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)+52))
	f = I
	e = at + 36
	goto c
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ao&2 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ap) <= 1 {
		f = G
		e = H + 56
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)+52))
	f = G
	e = aq + 56
	goto c
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(am) <= 1 {
		f = E
		e = F + 32
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+52))
	f = E
	e = an + 32
	goto c
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ak) <= 1 {
		f = C
		e = D + 40
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(D)+52))
	f = C
	e = al + 40
	goto c
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if ai&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(aj) {
		goto ad
	}
	f = B
	e = A + 28
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	i = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, P, i, i, o, 8431833, i, i, i)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto z
y:
	P = 3069
	goto i
l:
	j = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, S, j, j, q, 8431833, j, j, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto ac
ab:
	S = 3069
	goto l
D:
	g = 32
	goto e
B:
	g = 16
	goto e
E:
	g = 24
	goto e
A:
	g = 12
	goto e
C:
	g = 52
	goto e
G:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aW == 45 {
		goto ae
	}
	V = 8487532
af:
	X = V
	goto aa
ae:
	V = 8487246
	goto af
Z:
	d = 8488396
	goto a
Y:
	d = 8567403
	goto a
I:
	d = 8687351
	goto a
V:
	d = 8412006
	goto a
U:
	d = 8411982
	goto a
T:
	d = 8412033
	goto a
W:
	d = 8556792
	goto a
N:
	d = 8691244
	goto a
M:
	d = 8692077
	goto a
L:
	d = 8692054
	goto a
S:
	d = 8491537
	goto a
Q:
	d = 8487219
	goto a
R:
	d = 8487196
	goto a
P:
	d = 8491558
	goto a
X:
	d = 8541725
	goto a
O:
	d = 8491517
	goto a
K:
	d = 8487246
	goto a
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, E, aZ, a0, d, a1, a2, a3, af, F, G, ag, a4, ah, q int32
	var ai, H, I, aj, a5, ak, r, al, J, K, am, a6, an, s, ao, ap int32
	var a7, i, e, aq, n, a8, L, ar, N, O, as, a9, at, t, au, j int32
	var av, ba, bb, bc, P, bd, f, be, bf, bg, bh, bi, bj, bk, bl, aw int32
	var Q, R, ax, bm, ay, u, az, S, T, aA, bn, aB, v, U, h, o int32
	var w, aC, aD, aE, aF, k, aG, bo, c, bp, aH, V, W, aI, bq, aJ int32
	var x, aK, X, Y, aL, br, aM, y, aN, aO, bs, aP, Z, aa, aQ, bt int32
	var aR, z, bu, aS, ab, ac, aT, bv, aU, A, bw, bx, by, bz, bA, bB int32
	var bC, B, aV, ad, bD, bE, l, bF, bG, bH, bI, bJ, bK, bL, bM, aW int32
	var bN, ae, C, bO, bP, aX, bQ, aY, bR, D, bS, bT, bU, bV, bW, bX int32
	var bY int32
	_ = by
	g = 0
	p = 3
	m.StepsLeft = a - 1
	E = Fn5471(m, l2, 8431803)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if E == 0 {
		i = p
		e = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	d = Fn5506(m, a0, E, -1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, E)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		i = p
		e = g
		goto b
	}
	af = 8424118
	if d == af {
		goto s
	}
	if d == 0 {
		goto t
	}
	F = d
	G = af
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ag != a4 {
		goto v
	}
	ah = 1
	if ag != 0 {
		F = F + ah
		G = G + ah
		goto u
	}
	q = 1
c:
	if q != 0 {
		i = p
		e = g
		goto b
	}
	ai = 8480106
	if d == ai {
		goto w
	}
	if d == 0 {
		goto x
	}
	H = d
	I = ai
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aj != a5 {
		goto z
	}
	ak = 1
	if aj != 0 {
		H = H + ak
		I = I + ak
		goto y
	}
	r = 1
d:
	if r != 0 {
		goto A
	}
	al = 8399421
	if d == al {
		goto B
	}
	if d == 0 {
		goto C
	}
	J = d
	K = al
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if am != a6 {
		goto E
	}
	an = 1
	if am != 0 {
		J = J + an
		K = K + an
		goto D
	}
	s = 1
e:
	if s != 0 {
		goto F
	}
	ao = 3037
	ap = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, ao, l2, ap, 8687890, d, ap)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	i = p
	e = ao
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = i
	aq = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if aq == 0 {
		j = g
		goto m
	}
	n = aq
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if a8 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(b, uint32(n)+8))
	ar = 8568822
	if L == ar {
		goto H
	}
	if L == 0 {
		goto I
	}
	N = L
	O = ar
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if as != a9 {
		goto K
	}
	at = 1
	if as != 0 {
		N = N + at
		O = O + at
		goto J
	}
	t = 1
f:
	if t == 0 {
		goto n
	}
	j = n
m:
	m.StepsLeft = a - 1
	av = Fn5441(m, j)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if av == 0 {
		goto L
	}
	P = av
M:
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	f = Fn5506(m, bd, P, -1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bf].(func(*base.Module, int32))(m, P)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if f == 0 {
		goto N
	}
	if j != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = 1
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
s:
	q = 1
	goto c
t:
	q = 0
	goto c
v:
	q = 0
	goto c
w:
	r = 1
	goto d
x:
	r = 0
	goto d
z:
	r = 0
	goto d
A:
	i = 1
	e = g
	goto b
B:
	s = 1
	goto e
C:
	s = 0
	goto e
E:
	s = 0
	goto e
F:
	i = 2
	e = g
	goto b
Q:
	j = g
	goto m
n:
	au = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if au != 0 {
		n = au
		goto G
	}
	goto Q
H:
	t = 1
	goto f
I:
	t = 0
	goto f
K:
	t = 0
	goto f
L:
	m.StepsLeft = a - 1
	bb = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = bb
	goto M
N:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = bh + 1
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, bi, bj, bk, 16, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
R:
	az = 8472503
	if f == az {
		goto S
	}
	if f == 0 {
		goto T
	}
	S = f
	T = az
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aA != bn {
		goto V
	}
	aB = 1
	if aA != 0 {
		S = S + aB
		T = T + aB
		goto U
	}
	v = 1
g:
	if v == 0 {
		goto W
	}
	bR = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	D = m.T0[bR].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if D == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = D
	*(*int32)(unsafe.Add(b, uint32(D))) = 0
	bY = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = bY
	m.StepsLeft = a
	return e
O:
	aw = 8394161
	if f == aw {
		goto Y
	}
	if f == 0 {
		goto Z
	}
	Q = f
	R = aw
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ax != bm {
		goto ab
	}
	ay = 1
	if ax != 0 {
		Q = Q + ay
		R = R + ay
		goto aa
	}
	u = 1
h:
	if u == 0 {
		goto R
	}
	goto P
Y:
	u = 1
	goto h
Z:
	u = 0
	goto h
ab:
	u = 0
	goto h
S:
	v = 1
	goto g
T:
	v = 0
	goto g
V:
	v = 0
	goto g
W:
	U = l1 + 32
	h = f
	o = 0
	w = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aD = aC - 9
	if int32(1)<<(uint(aD)%32)&8388627 != 0 {
		goto ac
	}
	aE = 0
ad:
	if aE != 0 {
		goto ae
	}
	aF = aC
	k = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aF & 255 {
	case 0, 9, 10, 13, 32:
		goto ag
	default:
	}
	aG = 1
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(h+k+aG))))
	aF = bo
	k = k + aG
	goto af
ac:
	aE = base.B2i32(uint32(aD) <= 23)
	goto ad
ae:
	h = h + 1
	goto o
ag:
	if k != 0 {
		goto ah
	}
	aY = w
ai:
	m.StepsLeft = a
	return aY
ah:
	m.StepsLeft = a - 1
	c = Fn5021(m, h, k)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aH = 8472503
	if c == aH {
		goto aj
	}
	if c == 0 {
		goto ak
	}
	V = c
	W = aH
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aI != bq {
		goto am
	}
	aJ = 1
	if aI != 0 {
		V = V + aJ
		W = W + aJ
		goto al
	}
	x = 1
i:
	if x == 0 {
		goto an
	}
ao:
	aN = 1792
	aO = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, aN, j, aO, 8697401, c, aO)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ae = o
	C = aN
p:
	bO = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bO].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = h + k
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if bQ != 0 {
		h = aX
		o = ae
		w = C
		goto o
	}
	aY = C
	goto ai
ap:
	aP = 8568851
	if c == aP {
		goto aq
	}
	if c == 0 {
		goto ar
	}
	Z = c
	aa = aP
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aQ != bt {
		goto at
	}
	aR = 1
	if aQ != 0 {
		Z = Z + aR
		aa = aa + aR
		goto as
	}
	z = 1
j:
	if z != 0 {
		goto au
	}
	aS = 8513239
	if c == aS {
		goto av
	}
	if c == 0 {
		goto aw
	}
	ab = c
	ac = aS
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aT != bv {
		goto ay
	}
	aU = 1
	if aT != 0 {
		ab = ab + aU
		ac = ac + aU
		goto ax
	}
	A = 1
k:
	if A != 0 {
		B = 0
		goto q
	}
	m.StepsLeft = a - 1
	bw = Fn5983(m, 29)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	by = Fn5924(m, l0, j, c, bw)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	bB = Fn5506(m, bA, c, -1)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	B = bB
q:
	aV = U
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(b, uint32(aV)))
	if ad != 0 {
		goto aA
	}
	bE = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	l = m.T0[bE].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l == 0 {
		goto aB
	}
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = aW
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = B
	bN = *(*int32)(unsafe.Add(b, uint32(U)))
	if bN == aW {
		goto aC
	}
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = l
r:
	ae = l
	C = w
	goto p
aj:
	x = 1
	goto i
ak:
	x = 0
	goto i
am:
	x = 0
	goto i
an:
	aK = 8394161
	if c == aK {
		goto aD
	}
	if c == 0 {
		goto aE
	}
	X = c
	Y = aK
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aL != br {
		goto aG
	}
	aM = 1
	if aL != 0 {
		X = X + aM
		Y = Y + aM
		goto aF
	}
	y = 1
l:
	if y == 0 {
		goto ap
	}
	goto ao
aD:
	y = 1
	goto l
aE:
	y = 0
	goto l
aG:
	y = 0
	goto l
aq:
	z = 1
	goto j
ar:
	z = 0
	goto j
at:
	z = 0
	goto j
au:
	bu = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	B = bu
	goto q
av:
	A = 1
	goto k
aw:
	A = 0
	goto k
ay:
	A = 0
	goto k
aA:
	bD = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	if B != bD {
		aV = ad
		goto az
	}
	ae = o
	C = w
	goto p
aB:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = bG + 1
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bJ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, bH, bI, bJ, 16, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[bL].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
aC:
	*(*int32)(unsafe.Add(b, uint32(U))) = l
	goto r
X:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	bT = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = bT + 1
	bU = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bV = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, bU, bV, bW, 16, 0)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = 0
	m.StepsLeft = a
	return -1
}
func Fn6064(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, h, e, V, W, X, Y, Z, aa, D, E, u, ab, ac, ad int32
	var F, j, d, v, G, ae, af, H, ag, k, w, i, l, I, ah, ai int32
	var aj, ak, al, n, am, x, an, J, ao, ap, aq, ar, o, as, y, at int32
	var au, K, c, L, p, z, q, r, N, av, aw, ax, ay, az, aA, f int32
	var s, aB, aC, O, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, P, aN int32
	var aO, Q, A, R, B, aP, aQ, aR, aS, S, C, T, t, aT int32
	_, _, _, _, _ = ae, ak, ay, aF, aQ
	U = m.G0
	g = U - 32
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 60 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if W != 63 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if X != 120 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if Y != 109 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z != 108 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	D = aa - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		goto c
	}
	E = 5
	u = e + E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	ab = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab + E
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		goto j
	}
	F = 0
k:
	j = u
	d = h
	v = F
	G = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto l
	}
	k = j
	w = j
	i = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == 32 {
		goto e
	}
	if 2 <= uint32((l-9)&255) {
		goto n
	}
	if l != 10 {
		goto e
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah + I
o:
	S = i + 1
	if S < i {
		goto p
	}
	C = S
q:
	T = 1
	t = k + T
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT != 0 {
		k = t
		w = w + T
		i = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	j = t
	v = 0
	G = C
	goto h
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return
j:
	F = 1
	goto k
c:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 56, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	ae = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = ag
	d = H
	v = 1
	goto h
e:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aS + 1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	if 5 <= i {
		goto s
	}
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8758063
	n = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, n, n, n, n, 8461360, g+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	x = Fn6090(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if x == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aq = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		y = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 8741162
	o = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, o, o, o, o, 8461360, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = x
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(at)+48)) = y
	m.StepsLeft = b - 1
	Fn6091(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = L
	z = L
	q = K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if r == 32 {
		goto f
	}
	if 2 <= uint32((r-9)&255) {
		goto w
	}
	if r != 10 {
		goto f
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av + N
x:
	Q = q + 1
	if Q < q {
		goto y
	}
	A = Q
z:
	R = 1
	B = p + R
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aP != 0 {
		p = B
		z = z + R
		q = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	m.StepsLeft = b - 1
	aQ = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = A
	goto u
n:
	if l != 13 {
		goto r
	}
	goto e
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if ai&64 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < aj-w {
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
t:
	m.StepsLeft = b - 1
	J = Fn5023(m, 8679787)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if J != 0 {
		y = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO + 1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if q < 5 {
		f = c
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if aw&64 != 0 {
		f = c
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < ax-z {
		f = c
		goto g
	}
	m.StepsLeft = b - 1
	ay = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = aA
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch aB - 62 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
D:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < aK {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if P == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if P != 62 {
		goto E
	}
	goto b
w:
	if r != 13 {
		goto A
	}
	goto f
B:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
C:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if aC != 62 {
		goto D
	}
	O = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s + O
	aD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD + O
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if aE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
y:
	A = 2147483647
	goto z
p:
	C = 2147483647
	goto q
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ax, a3, c, a4, d, T, O, ay, a5, az, P, F, G, e, Q, r int32
	var U, R, a6, aA, V, S, W, aB, X, aC, i, s, a7, Y, aD, aE int32
	var aF, Z, H, aa, ab, a8, f, j, aG, aH, ac, ad, aI, t, u, v int32
	var ae, a9, k, af, ba, bb, I, aJ, aK, ag, aL, l, w, bc, ah, aM int32
	var aN, aO, ai, J, aj, ak, bd, g, n, aP, aQ, al, am, aR, x, y int32
	var z, an, be, bf, aS, K, aT, aU, ao, aV, o, A, bg, ap, aW, aX int32
	var aY, aq, L, ar, as, bh, h, p, aZ, a0, at, au, a1, B, C, D int32
	var av, bi, bj, bk, bl, bm, N, a2, aw, bn, bo, E, bp, q int32
	ax = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 65536
	d = a4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(d) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(T != 32)&base.B2i32(T != 9) == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if 9 < uint32((T-48)&255) {
		P = d
		F = 1
		goto g
	}
	O = d + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	if uint32(l1) <= uint32(O) {
		goto A
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	az = O + 1
	if uint32((a5-48)&255) < 10 {
		O = az
		goto z
	}
	P = az - 1
	F = ay
g:
	G = P
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	if uint32(l1) <= uint32(G) {
		q = e
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(Q == 9)|base.B2i32(Q == 32) == 0 {
		goto C
	}
	G = G + 1
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	P = d
	F = 1
	goto g
y:
	d = d + 1
	goto w
A:
	P = l1
	F = ay
	goto g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
i:
	aB = c + 12
	X = -1
	aC = 65535
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	if 1|base.B2i32(uint32(l1) <= uint32(s)) == i {
		goto D
	}
	aE = s
	aF = 0
E:
	Z = aC
	H = aE
	aa = aF
	ab = i
j:
	if uint32(l1) <= uint32(H) {
		ae = i
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 9 < uint32((a8-48)&255) {
		ae = i
		goto k
	}
	f = H
	j = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(f) {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((aG-48)&255) {
		goto l
	}
	aH = f + 1
	ac = j*10 + aG - 48
	if uint32(ac) <= uint32(Z) {
		f = aH
		j = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	t = aH
	u = ac
	v = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	*(*int32)(unsafe.Add(a, uint32(aB))) = t
	ae = v
k:
	if ae != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ba != 0 {
		E = e
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bb + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(I) {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(aJ != 32)&base.B2i32(aJ != 9) != 0 {
		goto m
	}
	I = I + 1
	goto H
h:
	S = V
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(S) {
		q = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(W == 9)|base.B2i32(W == 32) != 0 {
		goto J
	}
	if W == 125 {
		goto i
	}
	q = e
	goto a
K:
	if F != 0 {
		q = e
		goto a
	}
	V = r
	goto h
L:
	if F != 0 {
		q = e
		goto a
	}
	goto i
M:
	if 9 < uint32((U-48)&255) {
		goto K
	}
	R = r + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(R) {
		goto O
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aA = R + 1
	if uint32((a6-48)&255) < 10 {
		R = aA
		goto N
	}
	V = aA - 1
	goto h
C:
	if Q == 125 {
		goto L
	}
	if Q != 44 {
		q = e
		goto a
	}
	r = G + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		q = e
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(U != 32)&base.B2i32(U != 9) != 0 {
		goto M
	}
	r = r + 1
	goto P
O:
	V = l1
	goto h
J:
	S = S + 1
	goto I
b:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	q = E
	goto a
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bm
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(N) {
		goto n
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(a2 != 32)&base.B2i32(a2 != 9) != 0 {
		goto n
	}
	N = N + 1
	goto Q
o:
	if aS != 125 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	aS = af
	goto o
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aS = bf
	goto o
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch a7 - 43 {
	case 0:
		goto U
	default:
		Z = aC
		H = s
		aa = i
		ab = i
		goto j
	case 2:
	}
	aD = 1
	aE = s + aD
	aF = aD
	goto E
U:
	Y = 1
	Z = 65536
	H = s + Y
	aa = Y
	ab = Y
	goto j
l:
	ad = 1
	if base.B2i32(aa == 0)|1 != 0 {
		t = f
		u = j
		v = ad
		goto c
	}
	if j == 0 {
		goto V
	}
	if ab != 0 {
		goto W
	}
	if X < j {
		goto X
	}
	t = f
	u = X - j + 1
	v = ad
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	aI = 0
	t = f
	u = aI
	v = aI
	goto c
W:
	t = f
	u = X + j
	v = ad
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	t = f
	u = j
	v = 0
	goto c
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = a9
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(k) {
		goto T
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(af != 32)&base.B2i32(af != 9) != 0 {
		goto S
	}
	k = k + 1
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	aK = c + 12
	ag = -1
	aL = 65535
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	if 1|base.B2i32(uint32(l1) <= uint32(w)) == l {
		goto aa
	}
	aN = w
	aO = 0
ab:
	ai = aL
	J = aN
	aj = aO
	ak = l
p:
	if uint32(l1) <= uint32(J) {
		an = l
		goto q
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 9 < uint32((bd-48)&255) {
		an = l
		goto q
	}
	g = J
	n = l
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(g) {
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((aP-48)&255) {
		goto r
	}
	aQ = g + 1
	al = n*10 + aP - 48
	if uint32(al) <= uint32(ai) {
		g = aQ
		n = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	x = aQ
	y = al
	z = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	an = z
q:
	if an != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if be == 0 {
		goto f
	}
	E = e
	goto b
m:
	goto Z
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch bc - 43 {
	case 0:
		goto ad
	default:
		ai = aL
		J = w
		aj = l
		ak = l
		goto p
	case 2:
	}
	aM = 1
	aN = w + aM
	aO = aM
	goto ab
ad:
	ah = 1
	ai = 65536
	J = w + ah
	aj = ah
	ak = ah
	goto p
r:
	am = 1
	if base.B2i32(aj == 0)|1 != 0 {
		x = g
		y = n
		z = am
		goto d
	}
	if n == 0 {
		goto ae
	}
	if ak != 0 {
		goto af
	}
	if ag < n {
		goto ag
	}
	x = g
	y = ag - n + 1
	z = am
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	aR = 0
	x = g
	y = aR
	z = aR
	goto d
af:
	x = g
	y = ag + n
	z = am
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	x = g
	y = n
	z = 0
	goto d
R:
	K = k + 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if uint32(l1) <= uint32(K) {
		goto s
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(aT != 32)&base.B2i32(aT != 9) != 0 {
		goto s
	}
	K = K + 1
	goto ah
ai:
	aU = c + 12
	ao = -1
	aV = 65535
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	if 1|base.B2i32(uint32(l1) <= uint32(A)) == o {
		goto aj
	}
	aX = A
	aY = 0
ak:
	aq = aV
	L = aX
	ar = aY
	as = o
t:
	if uint32(l1) <= uint32(L) {
		av = o
		goto u
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 9 < uint32((bh-48)&255) {
		av = o
		goto u
	}
	h = L
	p = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(h) {
		goto v
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32((aZ-48)&255) {
		goto v
	}
	a0 = h + 1
	at = p*10 + aZ - 48
	if uint32(at) <= uint32(aq) {
		h = a0
		p = at
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	B = a0
	C = at
	D = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	av = D
u:
	if av == 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= bj {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 104
	E = 0
	goto b
s:
	goto ai
aj:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bg - 43 {
	case 0:
		goto ao
	default:
		aq = aV
		L = A
		ar = o
		as = o
		goto t
	case 2:
	}
	aW = 1
	aX = A + aW
	aY = aW
	goto ak
ao:
	ap = 1
	aq = 65536
	L = A + ap
	ar = ap
	as = ap
	goto t
v:
	au = 1
	if base.B2i32(ar == 0)|1 != 0 {
		B = h
		C = p
		D = au
		goto e
	}
	if p == 0 {
		goto ap
	}
	if as != 0 {
		goto aq
	}
	if ao < p {
		goto ar
	}
	B = h
	C = ao - p + 1
	D = au
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	a1 = 0
	B = h
	C = a1
	D = a1
	goto e
aq:
	B = h
	C = ao + p
	D = au
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	B = h
	C = p
	D = 0
	goto e
am:
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bi != 0 {
		E = 0
		goto b
	}
	goto an
as:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N + aw
	if l2 != 0 {
		goto at
	}
au:
	if l3 == 0 {
		E = aw
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo
	E = aw
	goto b
n:
	goto as
at:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bn
	goto au
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, Z, k, l, aM, aa, ab, aN, ac, aO, H, ad, ae, r, af, ag int32
	var ah, e, ai, n, c, o, aj, ak, aP, aQ, al, I, aR, am, f, g int32
	var J, d, s, an, aS, ao, aT, ap, aU, aq, aV, aW, aX, ar, as, at int32
	var t, u, v, K, au, aY, av, L, aZ, a0, aw, ax, a1, ay, az, aA int32
	var aB, aC, aD, h, p, N, aE, aF, aG, O, a2, a3, q, w, aH, a4 int32
	var P, a5, aI, i, j, a6, Q, R, aJ, S, x, T, a7, y, z, A int32
	var a8, a9, ba, aK, B, U, aL, V, C, W, bb, D, E, F, bc, bd int32
	var be, X, Y int32
	G = 0
	Z = 255
	if uint32(Z) <= uint32(l6) {
		goto h
	}
	k = l6
i:
	if l2&8 == 0 {
		aC = G
		goto b
	}
	if l2&655360 == 0 {
		goto j
	}
	H = l2 & -9
	ad = l5
	ae = l6
	r = l5
	af = G
	ag = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = ad
	e = ae
	ai = af
	n = ag
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = ah
	o = ai
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(e) {
		goto m
	}
	aA = 255
	if uint32(aA) <= uint32(e) {
		goto n
	}
	aB = e
o:
	aD = H
	h = e
	p = r
	N = o
	aE = n
	aF = aB
p:
	aG = aD & 524288
	if aG != 0 {
		goto q
	}
	O = aF
r:
	a2 = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(a2) < uint32(p) {
		goto s
	}
t:
	q = p
	w = N
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) <= uint32(aE) {
		goto v
	}
	aI = 256
	if uint32(p) <= uint32(aI) {
		goto w
	}
	i = p
x:
	if uint32(O) < uint32(i) {
		Y = w
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aG == 0 {
		X = j
		goto d
	}
	if uint32(i) < uint32(h) {
		goto y
	}
	if i != h {
		X = j
		goto d
	}
	aK = 1
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aK)
	B = j + aK
z:
	U = 0
	aL = *(*int32)(unsafe.Add(b, _consts[67]))
	if U < aL {
		goto A
	}
	V = U
B:
	C = U
	W = 10469120
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C != V {
		goto D
	}
	D = V
E:
	E = h
	F = D
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < F {
		goto G
	}
	bd = *(*int32)(unsafe.Add(b, uint32(D<<2)+uint32(_consts[68])))
	be = bd | E
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(be)
	X = D + 1 + B
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = X
	Y = w
c:
	m.StepsLeft = a
	return Y
h:
	k = Z
	goto i
b:
	aD = l2
	h = l6
	p = l5
	N = aC
	aE = k
	aF = k
	goto p
j:
	l = G
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(l5+l) {
		aC = l
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(aM+l5+l))))
	ab = l0 + int32(uint32(aa)>>3)
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	ac = 1
	aO = int32(int64(aN) | int64(ac<<(uint(aa&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(ab))) = uint8(aO)
	l = l + ac
	goto H
I:
	ad = g + 1
	ae = e
	r = f
	af = o
	ag = n
	goto k
m:
	aj = base.I32_div_s(c, int32(128))
	ak = 1
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(aj<<(uint(ak)%32))+uint32(_consts[69]))))
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(aP<<8+10513408+(c-aj<<7)<<(uint(ak)%32)))))
	al = aQ * 12
	I = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[70]))))
	if I != 0 {
		goto J
	}
K:
	am = *(*int32)(unsafe.Add(b, uint32(al)+uint32(_consts[71])))
	if am == 0 {
		goto L
	}
	f = c + am
	g = c
	J = c<<1 + 10513410
	d = f
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 1
	if uint32(e) < uint32(s) {
		goto e
	}
	an = base.I32_div_s(s, int32(128))
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[69]))))
	ao = 8
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(J+(aS<<(uint(ao)%32)-an<<(uint(ao)%32))))))
	ap = aT * 12
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[70]))))
	if aU != 0 {
		goto e
	}
	aq = d + 1
	aV = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[71])))
	if aq == aV+s {
		g = s
		J = J + 2
		d = aq
		goto M
	}
e:
	aW = *(*int32)(unsafe.Add(b, uint32(l4)+148))
	if uint32(aW) <= uint32(f) {
		goto N
	}
O:
	if base.B2i32(uint32(f) < uint32(r))&base.B2i32(uint32(r-1) <= uint32(d)) != 0 {
		goto I
	}
	if base.B2i32(uint32(e+1) < uint32(f))|base.B2i32(uint32(d) <= uint32(e)) != 0 {
		goto P
	}
	ar = 255
	if uint32(ar) <= uint32(d) {
		goto Q
	}
	as = d
R:
	if uint32(n) < uint32(d) {
		goto S
	}
	at = n
T:
	ah = g + 1
	e = d
	ai = o
	n = at
	goto l
f:
	c = ay
	o = az + o
	goto a
P:
	m.StepsLeft = a - 1
	a1 = Fn6245(m, l0, l1, H, l3, l4, f, d)
	b = m.M
	a = m.StepsLeft
	ay = g + 1
	az = a1
	goto f
g:
	t = I<<2 + 10475984
	u = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(t)))
	if v != -1 {
		goto V
	}
	ay = c + 1
	az = u
	goto f
J:
	if l3&128 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(b, uint32(I<<2)+uint32(_consts[72])))
	if 127 < uint32(aR) {
		goto g
	}
	goto K
L:
	c = c + 1
	goto a
N:
	aX = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(d) <= uint32(aX) {
		c = g + 1
		goto a
	}
	goto O
Q:
	as = ar
	goto R
S:
	at = as
	goto T
V:
	if c != v {
		goto W
	}
	aw = u
	ax = 1
X:
	t = t + ax<<2
	u = aw
	goto U
W:
	K = t + 4
	au = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = *(*int32)(unsafe.Add(b, uint32(K)))
	av = K + 4
	L = au + 1
	if aY == v+L {
		K = av
		au = L
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(av-8)))
	m.StepsLeft = a - 1
	a0 = Fn6245(m, l0, l1, H, l3, l4, v, aZ)
	b = m.M
	a = m.StepsLeft
	aw = a0 + u
	ax = L
	goto X
n:
	aB = aA
	goto o
q:
	O = h
	goto r
s:
	a3 = *(*int32)(unsafe.Add(b, uint32(l4)+152))
	if uint32(O) < uint32(a3) {
		Y = N
		goto c
	}
	goto t
v:
	aH = l0 + int32(uint32(q)>>3)
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	P = 1
	a5 = int32(int64(a4) | int64(P<<(uint(q&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(aH))) = uint8(a5)
	q = q + P
	w = w + P
	goto u
w:
	i = aI
	goto x
y:
	a6 = 2
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a6)
	Q = j + 1
	R = 0
	aJ = *(*int32)(unsafe.Add(b, _consts[67]))
	if R < aJ {
		goto Z
	}
	S = R
aa:
	x = R
	T = 10469120
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != S {
		goto ac
	}
	y = S
ad:
	z = i
	A = y
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < A {
		goto af
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(y<<2)+uint32(_consts[68])))
	ba = a9 | z
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(ba)
	B = y + 1 + Q
	goto z
Z:
	S = aJ
	goto aa
ag:
	x = x + 1
	T = T + 4
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(b, uint32(T)))
	if a7 < i {
		goto ag
	}
	y = x
	goto ad
af:
	a8 = z&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(Q+A))) = uint8(a8)
	z = int32(uint32(z) >> 6)
	A = A - 1
	goto ae
A:
	V = aL
	goto B
ah:
	C = C + 1
	W = W + 4
	goto C
D:
	bb = *(*int32)(unsafe.Add(b, uint32(W)))
	if bb < h {
		goto ah
	}
	D = C
	goto E
G:
	bc = E&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(B+F))) = uint8(bc)
	E = int32(uint32(E) >> 6)
	F = F - 1
	goto F
}
func Fn6290(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, g, y, W, s, X, Y, z, A, Z, B, C, D, aa, t int32
	var ab, ac, E, ad, ae, k, l, n, o, af, e, ag, ah, ai, aj, i int32
	var ak, F, G, al, am, an, ao, H, ap, p, I, aq, u, ar, as, c int32
	var q, J, v, at, au, av, K, w, h, L, N, O, aw, ax, d, x int32
	var ay, az, aA, f, aB, P, aC, aD, Q, aE, aF, aG, aH, R, aI, aJ int32
	var aK, aL, aM, S, r, aN, aO, T, aP, aQ, aR, aS, aT, U, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_, _, _, _ = aF, aJ, aL, aQ
	j = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y&-2 != 2 {
		goto k
	}
	s = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto l
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, s, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A != 0 {
		B = A
		goto h
	}
	k = z
	l = s
	n = 9
	o = 4
e:
	m.StepsLeft = b - 1
	Fn672(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	e = Fn6257(m, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	F = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if G|base.B2i32(uint32(aj-32) < 4294967263) == F {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	H = Fn6249(m, an, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if H != 0 {
		p = H
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a0 - 1
	goto i
k:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		k = j
		l = j
		n = 1
		o = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	C = l0 - -64
	D = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 7 {
		goto p
	}
	if y == 2 {
		goto f
	}
	t = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	ad = Fn696(m, t, g+12, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	k = E
	l = t
	n = D
	o = 0
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	B = Y
	goto h
p:
	k = 2
	l = C
	n = D
	o = 6
	goto e
q:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
j:
	I = ai & 1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+20))
	as = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c = as
	q = 0
	J = j
	v = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if at&4 != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = q
	w = av
	h = au
	L = c + 24
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N != 6 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	x = ax
v:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	f = Fn6253(m, ay, x+16, az, 0, (aq^-1)<<11&1073741824, p, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= f {
		goto w
	}
	if f == -1 {
		goto x
	}
	if f != -36 {
		goto y
	}
	r = 5
g:
	*(*int32)(unsafe.Add(a, _consts[73])) = r
	if d == 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	if aV != p {
		goto z
	}
A:
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(G)
	aX = *(*int32)(unsafe.Add(a, _consts[73]))
	if aX != 0 {
		goto B
	}
C:
	goto o
n:
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(al)
	am = *(*int32)(unsafe.Add(a, _consts[77]))
	p = am
	goto j
s:
	K = q + 1
	w = q
	h = J
	L = c + 16
	goto t
c:
	c = L
	q = K
	J = h
	v = v - 1
	goto r
u:
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = O
	x = O
	goto v
b:
	if d == 0 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = b - 1
	aQ = Fn4553(m, i, w, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	if f == 0 {
		goto E
	}
F:
	if I != 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aD != 0 {
		goto G
	}
H:
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aF = Fn4537(m, i, h, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
E:
	P = 0
	m.StepsLeft = b - 1
	Fn10345(m, P, 8, 8445609, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE + 1
	goto H
x:
	if I == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aH != 0 {
		goto I
	}
J:
	if h != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aL = Fn4553(m, i, w, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
	goto J
K:
	m.StepsLeft = b - 1
	aJ = Fn4537(m, i, h, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
L:
	if uint32(f+23) < 21 {
		goto M
	}
	S = 1
N:
	r = S
	goto g
y:
	if f == -47 {
		r = 2
		goto g
	}
	if f != -53 {
		goto L
	}
	r = 3
	goto g
M:
	S = 4
	goto N
z:
	m.StepsLeft = b - 1
	Fn6250(m, p)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4565(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto C
}
func Fn6375(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, I, J, K, L, t, N, O, g, i, o, P, Q, R, S int32
	var u, p, T, v, q, h, U, V, W, w, X, r, c, Y, n, Z int32
	var aa, s, f, ab, ac, ad, ae, af, x, ag, ah, ai, aj, ak, y, al int32
	var am, z, an, A, ao, ap, aq, B, ar, C, as, at, au, D, av, E int32
	var aw, ax, ay, az, l, aA, aB, j, aC, F, G, aD, aE, k, aF, aG int32
	var H, aH int32
	_ = Q
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -20
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + -16
	m.StepsLeft = b - 1
	K = Fn709(m, I, 8508344, e+-48)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 6 <= uint32(t) {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	i = g - 88
	o = g - 28
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P == 1 {
		goto k
	}
	u = t
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if p|base.B2i32(u == 4) == 0 {
		goto m
	}
	v = 8192
	if uint32(p) <= uint32(v) {
		goto n
	}
	q = p
o:
	m.StepsLeft = b - 1
	h = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(g-76))) = h + 16
	W = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(g-84))) = W
	w = g - 72
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = h
	r = g - 32
	c = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	n = Fn2093(m, i, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	s = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aa - s
	switch n + 5 {
	case 0:
		goto q
	default:
	case 5:
		goto r
	case 6:
		goto c
	case 7:
		goto s
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if at&64 != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	D = au - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	if uint32(n-3) < 4294967287 {
		goto t
	}
	E = 2 - n
u:
	aw = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8638394, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	m.StepsLeft = b - 1
	Q = Fn2091(m, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	u = S
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	T = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto b
n:
	q = v
	goto o
d:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c = aH
	goto p
c:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn4983(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aB & -513
	k = l
g:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f)+16)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG&64 != 0 {
		goto v
	}
	H = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = k
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if x != 0 {
		goto x
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	C = 0
	m.StepsLeft = b - 1
	Fn10345(m, C, 2, 8697893, C)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(ad != 4)|s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn6376(m, e+-4, f, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	goto d
r:
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn6376(m, e+-4, f, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(g-24)))
	m.StepsLeft = b - 1
	ah = Fn2096(m, i, x, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4930(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	if ah == y {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	A = 0
	m.StepsLeft = b - 1
	Fn10345(m, A, 2, 8691408, A)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	E = 9
	goto u
f:
	m.StepsLeft = b - 1
	j = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	F = f + 1
	if F != 0 {
		goto y
	}
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		k = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE - 1
	k = j
	goto g
y:
	G = 16
	base.MemoryCopy(m, j+G, c+G, F)
	goto z
v:
	H = 6
	goto w
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, as, x, at, au, av, aw, ax, ay, az, aA, g, y, aB, N int32
	var k, aC, aD, aE, O, aF, P, aG, Q, R, l, aH, aI, n, aJ, S int32
	var aK, aL, z, aM, aN, aO, aP, aQ, T, aR, U, V, e, A, aS, aT int32
	var h, o, aU, aV, aW, W, aX, X, aY, Y, Z, p, aZ, a0, q, a1 int32
	var aa, a2, a3, B, a4, a5, a6, a7, a8, ab, a9, C, ba, d, bb, D int32
	var bc, bd, i, r, be, bf, bg, ac, bh, ad, bi, ae, af, s, bj, bk int32
	var t, bl, ag, bm, bn, E, bo, bp, bq, br, bs, ah, bt, F, ai, f int32
	var G, bu, bv, j, u, bw, bx, by, aj, bz, ak, bA, al, am, v, bB int32
	var bC, w, bD, an, bE, bF, H, bG, bH, bI, bJ, bK, ao, bL, I, bM int32
	var ap, J, aq, K, L, bN, bO int32
	_, _, _, _ = aO, a6, bq, bI
	ar = m.G0
	c = ar - 80
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch as - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax != 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ay != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if az == aA {
		goto b
	}
t:
	g = c + 8
	y = 0
	m.StepsLeft = b - 1
	Fn4504(m, g, y, y, y)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N == 0 {
		goto d
	}
	k = base.I32_rotl(N, int32(29))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC&4 != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = P + (aG|k)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto e
	}
	l = R + P
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if k == aH {
		goto z
	}
A:
	Q = l + 12
	goto y
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	au = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	av = Fn6521(m, l0, at, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = av
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	V = l1 + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	if e != 0 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = ba
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4563(m, c+8)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = U
	goto d
E:
	if n == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if T == aR {
		goto d
	}
	U = T
	goto u
f:
	goto E
e:
	n = 0
	goto f
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aD) <= uint32(k) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = aE + k<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aF != 0 {
		n = O
		goto f
	}
	goto e
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aI == 0 {
		n = l
		goto f
	}
	goto A
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	z = Fn6521(m, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	m.StepsLeft = b - 1
	aO = Fn4550(m, g, base.I32_rotl(aN, int32(29)), c - -64)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	U = z
	goto u
C:
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aS == A {
		goto G
	}
	h = c + 8
	o = base.I32_rotl(A, int32(29))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aU&4 != 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = X + (aY|o)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto h
	}
	p = Z + X
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aZ {
		goto J
	}
K:
	Y = p + 12
	goto I
g:
	V = e + 24
	goto B
i:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	goto g
G:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = aT
	goto i
L:
	if q == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ab == a9 {
		goto g
	}
	C = ab
	goto i
j:
	goto L
h:
	q = 0
	goto j
H:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aV) <= uint32(o) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = aW + o<<4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aX != 0 {
		q = W
		goto j
	}
	goto h
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if a0 == 0 {
		q = p
		goto j
	}
	goto K
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	B = Fn6521(m, a1, a2, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	m.StepsLeft = b - 1
	a6 = Fn4550(m, h, base.I32_rotl(a5, int32(29)), c - -64)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	C = B
	goto i
D:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb != 1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if D == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bc == D {
		goto N
	}
	i = c + 8
	r = base.I32_rotl(D, int32(29))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if be&4 != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = ad + (bi|r)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == -1 {
		goto m
	}
	s = af + ad
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if r == bj {
		goto Q
	}
R:
	ae = s + 12
	goto P
k:
	J = d
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aq != 0 {
		d = aq
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if l1 == K {
		goto T
	}
	if K != 0 {
		J = K
		goto S
	}
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8686027, L)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = L
	goto c
l:
	ai = d + 44
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f != 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bM != 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap != 0 {
		d = ap
		goto c
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	goto l
N:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = bd
	goto n
W:
	if t == 0 {
		goto X
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ah == bt {
		goto l
	}
	F = ah
	goto n
o:
	goto W
m:
	t = 0
	goto o
O:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bf) <= uint32(r) {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = bg + r<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if bh != 0 {
		t = ac
		goto o
	}
	goto m
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bk == 0 {
		t = s
		goto o
	}
	goto R
X:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	E = Fn6521(m, bl, bm, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	m.StepsLeft = b - 1
	bq = Fn4550(m, i, base.I32_rotl(bp, int32(29)), c - -64)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bs
	F = E
	goto n
V:
	G = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if G == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bu == G {
		goto Y
	}
	j = c + 8
	u = base.I32_rotl(G, int32(29))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bw&4 != 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = ak + (bA|u)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto q
	}
	v = am + ak
	bB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == bB {
		goto ab
	}
ac:
	al = v + 12
	goto aa
p:
	ai = f + 24
	goto U
r:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	goto p
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = bv
	goto r
ad:
	if w == 0 {
		goto ae
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ao == bL {
		goto p
	}
	I = ao
	goto r
s:
	goto ad
q:
	w = 0
	goto s
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bx) <= uint32(u) {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aj = by + u<<4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bz != 0 {
		w = aj
		goto s
	}
	goto q
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bC == 0 {
		w = v
		goto s
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	an = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	H = Fn6521(m, bD, bE, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	m.StepsLeft = b - 1
	bI = Fn4550(m, j, base.I32_rotl(bH, int32(29)), c - -64)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bK
	I = H
	goto r
T:
	d = 0
	goto c
}
func Fn6774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, i, w, x, y, z, A, B, C, D, j, E, F, G, k int32
	var H, I, e, J, K, L, l, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, n, ab, ac, ad, o, ae, af, f, ag, ah, p int32
	var ai, aj, ak, al, am, an, ao, ap, q, aq, ar, as, r, at, au, g int32
	var av, aw, ax, s, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, aT, aU, aV, u, aW, aX int32
	var h, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[80])))
	if v != 255 {
		goto f
	}
	if d != 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aF != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	aG = Fn6743(m, l0, 8664608, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = l2
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aK != aL {
		goto h
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	Fn6730(m, a0, a2, 11)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return c
d:
	c = l1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3450
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != w {
		goto j
	}
	l = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if C&16 == 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if E&1 != 0 {
		goto n
	}
	k = j
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = L
	goto k
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = G
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if K != 0 {
		c = l2
		goto b
	}
	goto c
e:
	m.StepsLeft = b - 1
	a4 = Fn6743(m, l0, 8664608, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		c = l2
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, a6, l1, 20)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3447
	goto d
g:
	if d != 33 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3452
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if S != T {
		goto r
	}
s:
	m.StepsLeft = b
	return l1 + 1
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3453
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != ai {
		goto u
	}
	s = p
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = l1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, aD, l1, 46)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
q:
	if d == 63 {
		goto t
	}
	if d != 47 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3451
	m.StepsLeft = b
	return l1 + 1
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Z&16 == 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if ab&1 != 0 {
		goto y
	}
	o = n
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto A
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	goto s
w:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = ad
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ah != 0 {
		c = l2
		goto b
	}
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao&16 == 0 {
		goto B
	}
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if aq&1 != 0 {
		goto D
	}
	r = q
E:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g == 0 {
		goto F
	}
	base.MemoryFill(m, g, int32(0), int32(48))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = ax
	goto v
B:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = as
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aw != 0 {
		c = l2
		goto b
	}
	goto c
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aR&16 == 0 {
		goto G
	}
H:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if aT&1 != 0 {
		goto I
	}
	u = t
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	if h == 0 {
		goto K
	}
	base.MemoryFill(m, h, int32(0), int32(48))
	goto i
G:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aV
	goto J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aZ != 0 {
		c = l2
		goto b
	}
	goto c
	goto c
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, O, u, v, w, x, y, p, z, i, k, A, B, P, j int32
	var Q, R, C, S, q, r, T, U, s, d, g, D, E, V, W, X int32
	var e, n, F, Y, G, Z, H, aa, I, ab, ac, ad, ae, af, ag, ah int32
	var J, ai, aj, f, K, o, ak, al, am, an, t, l, L, ao, N, ap int32
	h = l1 + l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if O&8 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if u == 0 {
		s = l1
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	w = v & 240
	if w != 224 {
		goto i
	}
	x = 3
j:
	y = v & 224
	if y == 192 {
		goto k
	}
	p = x
l:
	z = c + 129
	i = l1
	k = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(p) <= uint32(k))|base.B2i32(uint32(h) <= uint32(i)) == 0 {
		goto n
	}
	if k != p {
		goto o
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if j&224 == 192 {
		goto p
	}
	if y == 192 {
		goto d
	}
	if j&240 == 224 {
		goto q
	}
	if base.B2i32(w == 224)|base.B2i32(j&248 != 240) != 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+130)))
	C = 63
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+131)))
	q = j<<18&1835008 | R&C<<12 | S&C<<6
	r = 132
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r+c))))
	m.StepsLeft = b - 1
	Fn6843(m, c, T&63|q, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	s = i
e:
	d = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(d) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = base.I32_extend8_s(g)
	if 0 <= D {
		goto s
	}
	if g&224 == 192 {
		e = 2
		goto g
	}
	if g&240 == 224 {
		e = 3
		goto g
	}
	if g&248 != 240 {
		f = 1
		goto a
	}
	e = 4
g:
	n = h - d
	if uint32(n) < uint32(e) {
		goto t
	}
	switch g - 237 {
	case 0:
		goto u
	case 1:
		goto h
	case 2:
		goto v
	default:
	}
	if g != 194 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 159 < uint32(F) {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn6843(m, c, (F|128)&191, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = e
a:
	d = d + f
	goto r
c:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	o = l1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(h) {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b
	return ap
i:
	x = 4
	goto j
k:
	p = 2
	goto l
o:
	if uint32(h) <= uint32(i) {
		goto c
	}
	s = i
	goto e
n:
	A = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -65 < A {
		goto d
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = k + B
	*(*uint8)(unsafe.Add(a, uint32(k+z))) = uint8(A)
	P = *(*int32)(unsafe.Add(a, uint32(c)+136))
	i = i + B
	k = P
	goto m
p:
	q = j << 6 & 1984
	r = 130
	goto f
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+130)))
	q = j<<12&61440 | Q&63<<6
	r = 131
	goto f
b:
	m.StepsLeft = b
	return 0
s:
	E = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	if V == 0 {
		f = E
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn6730(m, W, d, 6)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	f = E
	goto a
t:
	if n != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = n
	goto c
y:
	base.MemoryCopy(m, c+129, d, n)
	goto z
h:
	if 4 < uint32((D+16)&255) {
		f = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ah != 191 {
		f = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if J&254 != 190 {
		f = e
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.StepsLeft = b - 1
	Fn6843(m, c, g<<18&1835008|ai&63<<12|J|4032, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	f = e
	goto a
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if I != 191 {
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ae&254 != 190 {
		f = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn6730(m, af, d, 36)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	f = e
	goto a
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(G) < 160 {
		f = e
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	H = 63
	m.StepsLeft = b - 1
	Fn6843(m, c, Z&H|G&H<<6|53248, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = e
	goto a
A:
	if I != 183 {
		f = e
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 31 < uint32((ab+112)&255) {
		f = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ac, d, 36)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = e
	goto a
x:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, o, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	t = ak
	l = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(l) < uint32(am)) {
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
		o = l
		goto w
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if L == 10 {
		goto C
	}
	N = t + base.B2i32(-65 < L)
D:
	t = N
	l = l + 1
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ao + 1
	N = 0
	goto D
}
func Fn6947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, ai, aj, G, H, I, J, ak, al, d, u, r, am int32
	var an, ao, ap, K, aq, ar, v, as, at, au, n, av, aw, w, ax, ay int32
	var az, aA, aB, L, aC, e, N, aD, x, O, P, aE, s, aF, Q, aG int32
	var aH, y, z, aI, g, i, aJ, aK, aL, o, aM, aN, k, aO, R, S int32
	var T, U, aP, aQ, aR, V, A, aS, W, aT, t, aU, aV, aW, B, X int32
	var C, Y, aX, aY, aZ, a0, a1, a2, Z, a3, a4, a5, p, a6, a7, aa int32
	var a8, D, a9, ba, E, F, bb, h, j, bc, bd, be, q, bf, bg, l int32
	var bh, ab, ac, ad, ae, bi, bj, bk, f int32
	var bl int64
	_ = aG
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 13 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	V = c + 8
	m.StepsLeft = b - 1
	A = Fn5297(m, 3545, V, 8666661, 32)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if A != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto n
	}
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a9 != 0 {
		f = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn6547(m, 12, 8591427, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = D
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3543
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3544
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	G = c + 8
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	J = base.I32_rotl(H-I, int32(31))
	if base.B2i32(6 < uint32(J))|base.B2i32(I<<(uint(J)%32)&113 == 0) != 0 {
		goto f
	}
	if H == 1 {
		goto p
	}
q:
	aD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	x = 0
	O = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if O == x {
		s = x
		goto g
	}
	m.StepsLeft = b - 1
	P = Fn4575(m, O, base.I32_rotl(l1, int32(29)))
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		s = x
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	s = aE
g:
	if s != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = aF
s:
	m.StepsLeft = b - 1
	aG = Fn6633(m, G, Q, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y != 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	f = aR
	goto c
p:
	ak = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	al = Fn6526(m, l1, ak)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	u = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	switch u - 2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	default:
	}
d:
	e = 0
b:
	N = e
B:
	if N != 0 {
		goto f
	}
	goto q
e:
	N = 1
	goto B
C:
	L = 1
	m.StepsLeft = b - 1
	aC = Fn10583(m, d, 8502467, u+L)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		e = L
		goto b
	}
	goto d
z:
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	if bl == 28268948331128674 {
		goto e
	}
	goto d
A:
	m.StepsLeft = b - 1
	aB = Fn10583(m, d, 8411516, 9)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto e
	}
	goto d
y:
	m.StepsLeft = b - 1
	aA = Fn10583(m, d, 8565864, 7)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto C
	}
	goto e
x:
	n = 1
	m.StepsLeft = b - 1
	av = Fn10583(m, d, 8597037, 6)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn10583(m, d, 8404315, 6)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		e = n
		goto b
	}
	w = u + 1
	m.StepsLeft = b - 1
	ax = Fn10583(m, d, 8515311, w)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn10583(m, d, 8551950, w)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, d, 8507108, w)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto d
	}
	e = n
	goto b
v:
	v = 1
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 7106403 {
		e = v
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at == 6778217 {
		e = v
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au != 7496311 {
		goto d
	}
	e = v
	goto b
u:
	K = 1
	m.StepsLeft = b - 1
	aq = Fn10583(m, d, 8475739, 3)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		e = K
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn10583(m, d, 8468117, 3)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto d
	}
	e = K
	goto b
w:
	r = 1
	m.StepsLeft = b - 1
	am = Fn10583(m, d, 8612940, 5)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		e = r
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn10583(m, d, 8543029, 5)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		e = r
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn10583(m, d, 8514534, 5)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		e = r
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, d, 8609020, 5)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto d
	}
	e = r
	goto b
r:
	Q = s
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	z = 0
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(y+aI)+16)) = uint8(z)
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == z {
		f = z
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aJ) <= uint32(i) {
		goto D
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aK&64 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	o = Fn4983(m, g, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aN & -513
	f = o
	goto c
D:
	f = g
	goto c
h:
	m.StepsLeft = b - 1
	k = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(i) < uint32(R) {
		goto E
	}
	S = R
F:
	T = S + 1
	if T != 0 {
		goto G
	}
H:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aP&64 != 0 {
		f = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ - 1
	f = k
	goto c
E:
	S = i
	goto F
G:
	U = 16
	base.MemoryCopy(m, k+U, g+U, T)
	goto H
I:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	f = bk
	goto c
l:
	m.StepsLeft = b - 1
	W = Fn5241(m, 8666661)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5277(m, 3545, 0, V, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if t != 0 {
		goto K
	}
	Z = -1
L:
	m.StepsLeft = b - 1
	a3 = Fn5312(m, A)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, W)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 <= a3|Z {
		goto I
	}
	goto m
K:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	B = 0
	X = l1 + 12
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 0
	if base.B2i32(C == Y)|B == Y {
		goto N
	}
	m.StepsLeft = b - 1
	aZ = Fn5268(m, t)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn5267(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Z = aZ | a1 | B
	goto L
N:
	m.StepsLeft = b - 1
	aX = Fn6637(m, A, t, C, 0, 1, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	B = aX
	X = C + 24
	goto M
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a6&64 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto o
J:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+bb)+16)) = uint8(F)
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == F {
		f = F
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bc) <= uint32(j) {
		goto O
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bd&64 != 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	q = Fn4983(m, h, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bg & -513
	f = q
	goto c
O:
	f = h
	goto c
j:
	m.StepsLeft = b - 1
	l = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(j) < uint32(ab) {
		goto P
	}
	ac = ab
Q:
	ad = ac + 1
	if ad != 0 {
		goto R
	}
S:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bi&64 != 0 {
		f = l
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bj - 1
	f = l
	goto c
P:
	ac = j
	goto Q
R:
	ae = 16
	base.MemoryCopy(m, l+ae, h+ae, ad)
	goto S
}
func Fn7692(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, c, w, ag, x, ah, ai, H, aj, ak, y, al, am, I, J int32
	var an, e, z, ao, ap, K, aq, ar, i, as, at, L, au, av, aw, f int32
	var j, ax, ay, N, az, aA, O, P, aB, aC, A, B, aD, Q, C, R int32
	var k, l, aE, S, aF, aG, T, D, U, E, h, aH, V, n, aI, aJ int32
	var aK, aL, g, W, aM, aN, aO, aP, o, X, Y, aQ, Z, aa, aR, p int32
	var aS, aT, q, F, aU, ab, aV, r, G, aW, aX, aY, aZ, ac, a0, a1 int32
	var a2, ad, ae, s, t, u, v, a3 int32
	_, _ = aB, aO
	d = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 516
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967292 {
		goto l
	}
	x = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 4 {
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	aj = Fn696(m, x, c+28, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		ad = x
		ae = H
		goto g
	}
n:
	y = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 6 {
		goto o
	}
	I = 2
	m.StepsLeft = b - 1
	J = Fn689(m, y, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if J != 0 {
		e = J
		goto h
	}
	s = y
	t = 4
	u = I
	v = 9
e:
	m.StepsLeft = b - 1
	Fn672(m, v, u, 0, t, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		s = d
		t = d
		u = d
		v = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	s = ad
	t = d
	u = ae
	v = 9
	goto e
m:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	goto n
h:
	if w == 2 {
		f = d
		goto c
	}
	z = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto p
	}
	K = 3
	m.StepsLeft = b - 1
	aq = Fn696(m, z, c+24, K)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		ad = z
		ae = K
		goto g
	}
q:
	if w != 4 {
		f = d
		goto c
	}
	i = l0 + 96
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch as - 4 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
	L = 4
	m.StepsLeft = b - 1
	au = Fn696(m, i, c+20, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		f = d
		goto c
	}
	s = i
	t = 8
	u = L
	v = 9
	goto e
o:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	e = am
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(uint32(j-512) < 12)|base.B2i32(j == 1024)|base.B2i32(uint32(j-256) < 22) == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	N = Fn7691(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if aA != 0 {
		goto b
	}
	if N != 0 {
		goto u
	}
v:
	if f == 0 {
		goto w
	}
	V = 0
	m.StepsLeft = b - 1
	n = Fn4501(m, f, 8446207, 5)
	a = m.M
	b = m.StepsLeft
	if n == V {
		g = V
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aI == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	aK = Fn4660(m, n, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = aK
f:
	W = 402653184
	if g&W == W {
		goto y
	}
	if g&268435456 != 0 {
		goto z
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4501(m, f, 8441718, 7)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if X == 10 {
		goto A
	}
	Z = o
	aa = X
B:
	if aa != 7 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	p = Fn4501(m, aR, 8419624, 7)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aS == 10 {
		goto C
	}
	q = p
D:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if ab&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aV + 1
	goto b
p:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	goto q
s:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	f = aw
	goto c
r:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at
	f = d
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8604387, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G&255 == 7 {
		goto F
	}
	if G&65280 != 0 {
		goto G
	}
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ac = G
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn7693(m, l1, a0, f, a1, 33554432, 4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto J
	}
	A = P
K:
	B = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B+(aD|A)<<2)))
	if Q == -1 {
		goto i
	}
	C = Q + B
	R = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if R == e {
		E = C
		goto j
	}
	k = C
	l = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aE != A) != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != aF {
		goto k
	}
	m.StepsLeft = b - 1
	aG = Fn10583(m, l+16, e+16, S)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		E = k
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if T == -1 {
		goto i
	}
	D = T + B
	U = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if U != e {
		k = D
		l = U
		goto L
	}
	E = D
j:
	h = E
M:
	if h != 0 {
		goto E
	}
	goto v
J:
	m.StepsLeft = b - 1
	aB = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = aC
	goto K
i:
	h = 0
	goto M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = aH
	goto f
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aJ
	goto f
y:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8641941, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	aO = Fn527(m, aN, 0, 8572023, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
d:
	if g&134217728 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	aa = aQ
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aT + 8
	goto D
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	m.StepsLeft = b - 1
	aW = Fn4533(m, r)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	ac = 775
	goto I
G:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	goto H
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, am, c, E, R, S, T, t, u, U, V, W, X, an, l, Y int32
	var Z, aa, ao, y, ap, ab, ac, w, F, ad, G, ae, af, z, A, B int32
	var n, d, k, f, g, H, I, J, h, i, K, L, aq, ag, ar, ah int32
	var as, j, at, au, e, N, ai, aj, o, p, q, r, s, O, av, aw int32
	var ax, C, P, ak, v, D, ay, az, x, al, aA int32
	var aB int64
	_ = ap
	Q = 0
	am = m.G0
	c = am - 2912
	m.G0 = c
	E = 360
	R = base.I32_rem_s(l5, E)
	S = base.I32_rem_s(l6, E)
	if R != S {
		goto f
	}
	w = Q
	F = E
g:
	ad = 2
	G = l8 & ad
	ae = 1
	af = l8 & ae
	z = 0
	A = -1
	B = z
	n = z
	d = ae
	k = Q
	f = z
	g = z
	H = A
	I = w << (uint(ad) % 32)
	J = w
	h = A
	i = A
	K = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = B + w
	if F < L {
		goto i
	}
	aq = base.I32_div_u_s(J, int32(360))
	ag = I - aq*1440
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[84])))
	ah = 2048
	as = base.I32_div_s(ar*l4, ah)
	j = as + l2
	at = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	au = base.I32_div_s(at*l3, ah)
	e = au + l1
	if B != 0 {
		goto j
	}
	if l8&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	aj = c + d<<3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e
	o = d
	p = j
	q = e
	r = e
	s = j
a:
	O = 1
	B = B + O
	n = j
	d = o + O
	k = e
	f = p
	g = q
	H = j
	I = I + 4
	J = J + O
	h = r
	i = s
	K = e
	goto h
f:
	T = 360
	if T < l6 {
		goto l
	}
	t = l6
m:
	if 360 < l5 {
		goto n
	}
	u = l5
o:
	U = int32(uint32(u) >> 31)
	V = 0
	if V < u {
		goto p
	}
	W = V
q:
	X = 360
	an = base.I32_div_u_s(W-(U+u), X)
	l = u + (U+an)*X
	if l < t {
		goto r
	}
	Y = l
s:
	Z = base.B2i32(t < l)
	aa = 360
	ao = base.I32_div_u_s(Y-(t+Z), aa)
	y = t + (ao+Z)*aa
	ap = base.B2i32(y == l)
	if y == l {
		goto t
	}
	ab = y
u:
	if y == l {
		goto v
	}
	ac = l
w:
	w = ac
	F = ab
	goto g
l:
	t = S
	goto m
n:
	u = R
	goto o
p:
	W = u
	goto q
r:
	Y = t
	goto s
t:
	ab = T
	goto u
v:
	ac = 0
	goto w
i:
	if af != 0 {
		goto x
	}
	if G != 0 {
		goto y
	}
	if 359 < F-w {
		x = d
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == h {
		v = d
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != i {
		v = d
		goto d
	}
	C = c + d<<3 - 8
	P = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = d + 1
d:
	D = c + v<<3
	ay = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if ay == K {
		x = v
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if az != H {
		x = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(D))) = K
	x = v + 1
c:
	al = c + x<<3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(al))) = l1
	m.StepsLeft = b - 1
	Fn7739(m, l0, c, x+1, l7)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
b:
	m.G0 = c + 2912
	m.StepsLeft = b
	return
j:
	if af != 0 {
		o = d
		p = f
		q = g
		r = h
		s = i
		goto a
	}
	if G != 0 {
		goto B
	}
	if j == n {
		goto C
	}
	ai = c + d<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	o = d
	p = f
	q = g
	r = h
	s = i
	goto a
B:
	m.StepsLeft = b - 1
	Fn7730(m, l0, k, n, e, j, l7)
	a = m.M
	b = m.StepsLeft
	o = d
	p = f
	q = g
	r = h
	s = i
	goto a
C:
	N = d - 1
	if base.B2i32(base.B2i32(uint32(L-271) <= 4294967114)&base.B2i32(k < e) == 0)&(base.B2i32(178 < uint32(L-91))|base.B2i32(k <= e)) != 0 {
		o = N
		p = f
		q = g
		r = h
		s = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+N<<3))) = e
	o = N
	p = f
	q = g
	r = h
	s = i
	goto a
k:
	o = d
	p = j
	q = e
	r = h
	s = i
	goto a
x:
	if G != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn7739(m, l0, c, 3, l7)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	goto b
D:
	if l8&4 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn7730(m, l0, g, f, k, n, l7)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	m.StepsLeft = b - 1
	Fn7730(m, l0, l1, l2, k, n, l7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7730(m, l0, l1, l2, g, f, l7)
	a = m.M
	b = m.StepsLeft
	goto F
e:
	m.StepsLeft = b
	return
y:
	if l8&4 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7730(m, l0, l1, l2, k, n, l7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7730(m, l0, l1, l2, g, f, l7)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	ak = 8
	aB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C+ak))) = aB
	C = C - ak
	P = P - 1
	goto z
}
func Fn7739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, H, u, as, at, I, au, n, J, av, aw, ax, ay, K, az, L int32
	var v, N, w, d, x, f, o, O, P, Q, g, i, y, z, h, R int32
	var aA, S, T, U, V, W, X, c, Y, j, k, e, A, Z, B, l int32
	var C, D, aB, aa, aC, aD, ab, ac, p, E, F, ad, ae, aE, af, ag int32
	var ah, ai, aj, q, r, ak, al, s, t, am, an, ao, aF, G, ap, aG int32
	var aH, aq, aI, aJ int32
	_ = aA
	if l2 <= 0 {
		goto a
	}
	if l3 == -7 {
		goto f
	}
	H = l3
g:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[86])))
	if u == 0 {
		goto h
	}
	if l2 <= u {
		goto c
	}
	n = u
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n < l2 {
		goto j
	}
	m.StepsLeft = a - 1
	av = Fn7704(m, 4, n)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87])))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[86])))
	m.StepsLeft = a - 1
	K = Fn7707(m, ax, ay<<2)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87]))) = K
	if K == 0 {
		goto a
	}
c:
	L = 1
	if l2 <= L {
		goto k
	}
	v = l2
l:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	w = l1 + 12
	d = N
	x = v - 1
	f = N
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto n
	}
	if base.B2i32(l2 == 1)|base.B2i32(d != f) == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[88])))
	if f < U {
		goto p
	}
	V = U
q:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[89])))
	if W < d {
		goto r
	}
	X = W
s:
	c = X
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= V {
		goto u
	}
	if l3 != -7 {
		goto a
	}
	ap = -7
	if 0 < l2 {
		goto v
	}
a:
	m.StepsLeft = a
	return
f:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[90])))
	H = ar
	goto g
h:
	m.StepsLeft = a - 1
	as = Fn7704(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn4990(m, l2<<2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87]))) = I
	if I == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[86]))) = l2
	goto c
b:
	m.StepsLeft = a
	return
j:
	J = n << 1
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[86]))) = J
	n = J
	goto i
k:
	v = L
	goto l
n:
	o = *(*int32)(unsafe.Add(b, uint32(w)))
	if f < o {
		goto w
	}
	O = f
x:
	if o < d {
		goto y
	}
	P = d
z:
	w = w + 8
	d = P
	x = x - 1
	f = O
	goto m
w:
	O = o
	goto x
y:
	P = o
	goto z
o:
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = Q
	i = Q
	y = v - 1
	z = l1 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		m.StepsLeft = a - 1
		Fn7730(m, l0, g, d, i, d, l3)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	h = *(*int32)(unsafe.Add(b, uint32(z)))
	if i < h {
		goto B
	}
	R = i
C:
	aA = base.B2i32(h < g)
	if h < g {
		goto D
	}
	S = R
E:
	if h < g {
		goto F
	}
	T = g
G:
	g = T
	i = S
	y = y - 1
	z = z + 8
	goto A
B:
	R = h
	goto C
D:
	S = i
	goto E
F:
	T = h
	goto G
p:
	V = f
	goto q
r:
	X = d
	goto s
u:
	Y = 0
	j = Y
	k = l1
	e = Y
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == j {
		goto I
	}
	if j != 0 {
		goto J
	}
	ag = l2
K:
	ah = l1 + ag<<3
	ai = ah - 8
	aj = 4
	q = *(*int32)(unsafe.Add(b, uint32(ah-aj)))
	r = *(*int32)(unsafe.Add(b, uint32(k+aj)))
	if q < r {
		goto L
	}
	if q <= r {
		G = e
		goto d
	}
	ak = ai
	al = k
	s = q
	t = r
M:
	am = *(*int32)(unsafe.Add(b, uint32(ak)))
	if base.B2i32(s <= c)|base.B2i32(c < t) == 0 {
		goto N
	}
	if base.B2i32(c != f)|base.B2i32(s != c) != 0 {
		G = e
		goto d
	}
	ao = am
O:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(b, uint32(aF+e<<2))) = ao
	G = e + 1
d:
	j = j + 1
	k = k + 8
	e = G
	goto H
I:
	A = 1
	if e <= A {
		goto P
	}
	Z = e
Q:
	B = 4
	l = A
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == Z {
		goto S
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87])))
	ac = *(*int32)(unsafe.Add(b, uint32(ab+l<<2)))
	p = l
	E = B
	F = ab
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p <= 0 {
		goto U
	}
	ad = E + F
	ae = *(*int32)(unsafe.Add(b, uint32(ad-4)))
	if ae <= ac {
		af = p
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(ad))) = ae
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87])))
	p = p - 1
	E = E - 4
	F = aE
	goto T
P:
	Z = A
	goto Q
e:
	*(*int32)(unsafe.Add(b, uint32(F+af<<2))) = ac
	B = B + 4
	l = l + 1
	goto R
V:
	c = c + 1
	goto t
S:
	C = 0
	D = 4
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e-1 <= C {
		goto V
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[87])))
	aa = aB + D
	aC = *(*int32)(unsafe.Add(b, uint32(aa-4)))
	aD = *(*int32)(unsafe.Add(b, uint32(aa)))
	m.StepsLeft = a - 1
	Fn7730(m, l0, aC, c, aD, c, H)
	b = m.M
	a = m.StepsLeft
	C = C + 2
	D = D + 8
	goto W
U:
	af = 0
	goto e
J:
	ag = j
	goto K
L:
	ak = k
	al = ai
	s = r
	t = q
	goto M
N:
	an = *(*int32)(unsafe.Add(b, uint32(al)))
	ao = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((am-an)*(c-t)), base.F32_convert_i32_s(s-t))), float64(0.5)), base.F64_convert_i32_s(an)))
	goto O
v:
	aG = *(*int32)(unsafe.Add(b, uint32(l1)))
	aH = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	aq = l1 + l2<<3
	aI = *(*int32)(unsafe.Add(b, uint32(aq-8)))
	aJ = *(*int32)(unsafe.Add(b, uint32(aq-4)))
	m.StepsLeft = a - 1
	Fn7730(m, l0, aG, aH, aI, aJ, ap)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7750(m, l0, l1, l2, ap)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bE, c, Y, Z, aG, aH, o, t, aa, ab, g, e, aI, bF, aJ int32
	var bG, bH, bI, aK, aL, bJ, bK, bL, ac, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, bM, aU, aV, p, bN, H, aW, aX, aY, aZ, I, J, bO, a0, a1 int32
	var a2, a3, u, ad, ae, af, K, bP, bQ, bR, a4, ag, a5, bS, bT, bU int32
	var ah, bV, ai, a6, a7, a8, a9, v, L, q, aj, ak, N, bW, bX, bY int32
	var bZ, b0, b1, ba, b2, b3, b4, b5, b6, w, al, b7, O, b8, b9, ca int32
	var cb, am, P, cc, bb, bc, Q, cd, bd, be, ce, cf, h, an, i, ao int32
	var cg, R, ch, ci, cj, ck, cl, cm, bf, cn, co, cp, cq, cr, x, f int32
	var cs, ap, aq, ar, as, at, bg, ct, y, bh, bi, bj, bk, j, k, r int32
	var z, A, cu, cv, cw, bl, cx, bm, cy, bn, cz, bo, au, av, B, bp int32
	var S, T, U, aw, C, bq, br, ax, ay, az, aA, bs, cA, D, bt, bu int32
	var bv, bw, l, n, s, E, F, cB, cC, cD, bx, cE, by, cF, bz, cG int32
	var bA, aB, aC, G, bB, V, W, X, aD, aE, aF, bC, bD int32
	d = 0
	bE = m.G0
	c = bE - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+1040)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = l7
	Y = c + 1052
	Z = c + 1048
	aG = c + 1044
	aH = c + 1040
	o = c + 1036
	t = c + 1032
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa <= d {
		p = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab <= 0 {
		p = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < e {
		goto j
	}
k:
	aI = base.B2i32(e+aa <= 0)
l:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bF <= e {
		p = d
		goto a
	}
	if 0 < g {
		goto m
	}
n:
	aJ = base.B2i32(g+ab <= 0)
o:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ|(base.B2i32(bG <= g)|aI) != 0 {
		p = d
		goto a
	}
	if e < 0 {
		goto p
	}
	aL = e
q:
	if g < 0 {
		goto r
	}
	ac = aL
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM < aN+ac {
		goto t
	}
	aP = aN
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aQ < aR+aS {
		goto v
	}
	aU = aR
	aV = aP
w:
	if aV <= 0 {
		p = d
		goto a
	}
	p = base.B2i32(0 < aU)
a:
	if p == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if bN == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+1040))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	I = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	J = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if bO != 0 {
		goto y
	}
	a6 = 0
	if a6 < J {
		goto z
	}
	a7 = a6
A:
	a8 = 0
	if a8 < I {
		goto B
	}
	a9 = a8
C:
	v = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == a7 {
		goto b
	}
	L = v + aY
	q = aZ
	aj = a9
	ak = aX
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto F
	}
	v = v + 1
	goto D
b:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
j:
	if uint32(e^2147483647) < uint32(aa) {
		aI = 0
		goto l
	}
	goto k
m:
	if uint32(g^2147483647) < uint32(ab) {
		aJ = 0
		goto o
	}
	goto n
p:
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH - e
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bI + e
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	aL = aK
	goto q
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ - g
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bK + g
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	ac = bL
	goto s
t:
	aO = aM - ac
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	aP = aO
	goto u
v:
	aT = aQ - aS
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = aT
	aV = bM
	goto w
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)+1040))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	bb = P + cc
	if bb < P {
		goto H
	}
	bc = bb
I:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	bd = Q + cd
	if bd < Q {
		goto J
	}
	be = bd
K:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	h = P
	an = cf
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == bc {
		goto b
	}
	i = Q
	ao = ce
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != be {
		goto N
	}
	bD = 1
	h = h + bD
	an = an + bD
	goto L
x:
	H = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 1024 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H+c))) = -1
	H = H + 4
	goto O
y:
	a0 = 0
	if a0 < J {
		goto P
	}
	a1 = a0
Q:
	a2 = 0
	if a2 < I {
		goto R
	}
	a3 = a2
S:
	u = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == a1 {
		goto b
	}
	ad = aZ
	ae = a3
	af = aX
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto V
	}
	u = u + 1
	goto T
P:
	a1 = J
	goto Q
R:
	a3 = I
	goto S
V:
	m.StepsLeft = b - 1
	K = Fn7727(m, l1, ad, u+aY)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if bP != 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if K != bQ {
		goto X
	}
	a4 = 2130706432
Y:
	ag = l1 + K<<2
	a5 = 16
	bS = *(*int32)(unsafe.Add(a, uint32(ag+a5)))
	bT = *(*int32)(unsafe.Add(a, uint32(ag+1040)))
	bU = *(*int32)(unsafe.Add(a, uint32(ag+2064)))
	ah = a4 + bS<<(uint(a5)%32) + bT<<8 + bU
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if ah != bV {
		goto aa
	}
ab:
	ai = 1
	ad = ad + ai
	ae = ae - ai
	af = af + ai
	goto U
W:
	ah = K
	goto Z
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l1+K<<2)+uint32(_consts[93])))
	a4 = bR << 24
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn7725(m, l0, af, u+aW, ah)
	a = m.M
	b = m.StepsLeft
	goto ab
z:
	a7 = J
	goto A
B:
	a9 = I
	goto C
F:
	N = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	if L < bW {
		w = N
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[88])))
	if bX < L {
		w = N
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[94])))
	if q < bY {
		w = N
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	if bZ < q {
		w = N
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if b0 != 0 {
		goto ac
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+L<<2)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+q))))
	w = b6
c:
	al = w
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if al != b7 {
		goto ae
	}
af:
	am = 1
	q = q + am
	aj = aj - am
	ak = ak + am
	goto E
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	ba = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+L<<(uint(ba)%32))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+q<<(uint(ba)%32))))
	al = b3
	goto ad
ae:
	O = al << 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+16+O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(O+(l1+6200))))
	ca = *(*int32)(unsafe.Add(a, uint32(O+(l1+1040))))
	cb = *(*int32)(unsafe.Add(a, uint32(O+(l1+2064))))
	m.StepsLeft = b - 1
	Fn7725(m, l0, ak, v+aW, b8<<16+b9<<24+ca<<8+cb)
	a = m.M
	b = m.StepsLeft
	goto af
H:
	bc = P
	goto I
J:
	be = Q
	goto K
N:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	R = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	if h < ch {
		x = R
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[88])))
	if ci < h {
		x = R
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[94])))
	if i < cj {
		x = R
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	if ck < i {
		x = R
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cl != 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+h<<2)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+i))))
	x = cr
d:
	f = x
ah:
	if cg != f {
		goto ai
	}
aj:
	bC = 1
	i = i + bC
	ao = ao + bC
	goto M
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	bf = 2
	cn = *(*int32)(unsafe.Add(a, uint32(cm+h<<(uint(bf)%32))))
	co = *(*int32)(unsafe.Add(a, uint32(cn+i<<(uint(bf)%32))))
	f = co
	goto ah
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cs != 0 {
		goto ak
	}
	C = f << 2
	bq = c + C
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != -1 {
		aF = br
		goto g
	}
	if l0 != l1 {
		goto al
	}
	aE = f
am:
	*(*int32)(unsafe.Add(a, uint32(bq))) = aE
	aF = aE
g:
	m.StepsLeft = b - 1
	Fn7725(m, l0, ao, an, aF)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	ap = 255
	aq = int32(uint32(f)>>16) & ap
	ar = int32(uint32(f)>>8) & ap
	as = f & ap
	at = int32(uint32(f)>>24) & 127
	bg = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if ct == bg {
		goto an
	}
	aw = ar<<8 + aq<<16 + as + at<<24
h:
	aF = aw
	goto g
an:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = 0
	if bh < y {
		goto ao
	}
	bi = bh
ap:
	bj = -1
	bk = l0 + 6200
	j = bk
	k = bg
	r = bj
	z = bj
	A = 260100
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != bi {
		goto ar
	}
	if r == -1 {
		goto as
	}
	av = r
at:
	B = av << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+B))) = ar
	*(*int32)(unsafe.Add(a, uint32(B+(l0+16)))) = aq
	*(*int32)(unsafe.Add(a, uint32(B+(l0+2064)))) = as
	*(*int32)(unsafe.Add(a, uint32(B+bk))) = at
	*(*int32)(unsafe.Add(a, uint32(B+(l0+3088)))) = 0
	bp = av
au:
	aw = bp
	goto h
ao:
	bi = y
	goto ap
e:
	j = j + 4
	k = k + 1
	r = S
	z = T
	A = U
	goto aq
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(j-3112)))
	if cu != 0 {
		goto av
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if k == cv {
		S = r
		T = z
		U = A
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j-5160)))
	bl = cw - ar
	cx = *(*int32)(unsafe.Add(a, uint32(j-6184)))
	bm = cx - aq
	cy = *(*int32)(unsafe.Add(a, uint32(j-4136)))
	bn = cy - as
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = cz - at
	au = bl*bl + bm*bm + bn*bn + bo*bo
	if A <= au {
		S = r
		T = z
		U = A
		goto e
	}
	if au != 0 {
		S = r
		T = k
		U = au
		goto e
	}
	aw = k
	goto h
av:
	S = k
	T = z
	U = A
	goto e
as:
	if y == 256 {
		bp = z
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + 1
	av = y
	goto at
al:
	ax = *(*int32)(unsafe.Add(a, uint32(C+(l1+16))))
	ay = *(*int32)(unsafe.Add(a, uint32(C+(l1+1040))))
	az = *(*int32)(unsafe.Add(a, uint32(C+(l1+2064))))
	aA = *(*int32)(unsafe.Add(a, uint32(C+(l1+6200))))
	bs = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if cA == bs {
		goto aw
	}
	aD = ay<<8 + ax<<16 + az + aA<<24
i:
	aE = aD
	goto am
aw:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = 0
	if bt < D {
		goto ax
	}
	bu = bt
ay:
	bv = -1
	bw = l0 + 6200
	l = bw
	n = bs
	s = bv
	E = bv
	F = 260100
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != bu {
		goto aA
	}
	if s == -1 {
		goto aB
	}
	aC = s
aC:
	G = aC << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+G))) = ay
	*(*int32)(unsafe.Add(a, uint32(G+(l0+16)))) = ax
	*(*int32)(unsafe.Add(a, uint32(G+(l0+2064)))) = az
	*(*int32)(unsafe.Add(a, uint32(G+bw))) = aA
	*(*int32)(unsafe.Add(a, uint32(G+(l0+3088)))) = 0
	bB = aC
aD:
	aD = bB
	goto i
ax:
	bu = D
	goto ay
f:
	l = l + 4
	n = n + 1
	s = V
	E = W
	F = X
	goto az
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cB != 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if n == cC {
		V = s
		W = E
		X = F
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bx = cD - ay
	cE = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	by = cE - ax
	cF = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bz = cF - az
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = cG - aA
	aB = bx*bx + by*by + bz*bz + bA*bA
	if F <= aB {
		V = s
		W = E
		X = F
		goto f
	}
	if aB != 0 {
		V = s
		W = n
		X = aB
		goto f
	}
	aD = n
	goto i
aE:
	V = n
	W = E
	X = F
	goto f
aB:
	if D == 256 {
		bB = E
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aC = D
	goto aC
}
func Fn7748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bS, c, bT, bU, bV, bW, o, i, p, v, aN, aO, w, q, f, x int32
	var y, aP, bX, z, bY, aQ, ai, bZ, b0, Q, b1, aR, b2, b3, b4, b5 int32
	var b6, aS, R, b7, S, b8, b9, aT, ca, cb, cc, cd, ce, aU, aV, aW int32
	var aX, aY, aZ, cf, cg, ch, a0, ci, a1, a2, a3, a4, a5, a6, cj, ck int32
	var cl, a7, cm, a8, a9, g, r, A, cn, s, T, co, aj, ba, cp, ak int32
	var al, am, cq, bb, cr, an, bc, cs, ao, ap, aq, ct, bd, cu, U, B int32
	var be, bf, C, bg, bh, cv, cw, d, bi, cx, V, ar, W, e, bj, as int32
	var cy, cz, X, cA, cB, cC, cD, cE, cF, bk, cG, cH, cI, cJ, cK, D int32
	var bl, Y, cL, cM, cN, bm, at, bn, cO, cP, cQ, bo, cR, cS, Z, cT int32
	var cU, cV, bp, au, bq, cW, cX, cY, av, cZ, aa, c0, c1, c2, c3, c4 int32
	var c5, br, c6, c7, c8, c9, da, E, h, db, aw, ax, ay, az, aA, bs int32
	var dc, F, bt, bu, bv, bw, j, k, t, G, H, dd, de, df, bx, dg int32
	var by, dh, bz, di, bA, aB, aC, I, bB, ab, ac, ad, aD, J, bC, bD int32
	var aE, aF, aG, aH, bE, dj, K, bF, bG, bH, bI, l, n, u, L, N int32
	var dk, dl, dm, bJ, dn, bK, do, bL, dp, bM, aI, aJ, O, bN, ae, af int32
	var ag, aK, aL, P, ah, bO, bP, dq, bQ, aM, dr, bR, ds int32
	bS = m.G0
	c = bS - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+1040)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = l9
	m.StepsLeft = b - 1
	bT = Fn7704(m, 4, l8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bV = Fn7704(m, 4, l9)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto c
	}
	o = c + 1052
	i = c + 1048
	p = c + 1036
	v = c + 1032
	aN = c + 1044
	aO = c + 1040
	w = c + 1028
	q = c + 1024
	f = 0
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x <= f {
		g = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y <= 0 {
		g = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if aP <= 0 {
		g = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if bX <= 0 {
		g = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bY <= z {
		g = f
		goto a
	}
	aQ = 0
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(z+x <= aQ)|base.B2i32(bZ <= ai)|base.B2i32(ai+y <= aQ) != 0 {
		g = f
		goto a
	}
	if z < 0 {
		goto n
	}
	aS = z
	R = ai
o:
	if R < 0 {
		goto p
	}
	aU = R
	aV = aS
q:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = aV + aW
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY < aX {
		goto r
	}
	a1 = aW
	a2 = aU
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	a4 = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 < a4 {
		goto t
	}
	a8 = a3
	a9 = a1
u:
	if a9 <= 0 {
		g = f
		goto a
	}
	g = base.B2i32(0 < a8)
a:
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	m.StepsLeft = b - 1
	A = Fn4990(m, r<<2)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if A == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	m.StepsLeft = b - 1
	T = Fn4990(m, s<<2)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if T == 0 {
		goto v
	}
	aj = 0
	if aj < r {
		goto w
	}
	ba = aj
x:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	ak = A
	al = ba
	am = aj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al != 0 {
		goto z
	}
	an = 0
	if an < s {
		goto A
	}
	bc = an
B:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	ao = T
	ap = bc
	aq = an
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 0 {
		goto D
	}
	U = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 1024 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+1040))
	be = s + B
	if be < B {
		goto G
	}
	bf = be
H:
	C = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	bg = r + C
	if bg < C {
		goto I
	}
	bh = bg
J:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	d = B
	bi = cw
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != bf {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	bR = T
M:
	m.StepsLeft = b - 1
	Fn4930(m, bR)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
c:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	Q = 0
	b1 = base.I32_div_u_s(Q-z*aP, x)
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0 + b1
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	b3 = base.I32_div_s(Q-aR*b2, x)
	*(*int32)(unsafe.Add(a, uint32(w))) = aR - b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b4 + b5
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = Q
	R = b6
	goto o
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	b9 = base.I32_div_s(S-R*b8, y)
	*(*int32)(unsafe.Add(a, uint32(aO))) = b7 + b9
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	cb = base.I32_div_s(S-aT*ca, y)
	*(*int32)(unsafe.Add(a, uint32(q))) = aT - cb
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cc + cd
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = S
	aV = ce
	goto q
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = base.I32_div_s(aZ*(aX-aY), x)
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ - cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = cg - ch
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = a0
	a2 = ci
	goto s
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = base.I32_div_s(a6*(a4-a5), y)
	*(*int32)(unsafe.Add(a, uint32(q))) = a6 - cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = ck - cl
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = a7
	a9 = cm
	goto u
v:
	bR = A
	goto M
w:
	ba = r
	goto x
z:
	cq = base.I32_div_s(am, r)
	bb = cp + am
	cr = base.I32_div_s(bb, r)
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr - cq
	ak = ak + 4
	al = al - 1
	am = bb
	goto y
A:
	bc = s
	goto B
D:
	ct = base.I32_div_s(aq, s)
	bd = cs + aq
	cu = base.I32_div_s(bd, s)
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu - ct
	ao = ao + 4
	ap = ap - 1
	aq = bd
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(U+c))) = -1
	U = U + 4
	goto E
G:
	bf = B
	goto H
I:
	bh = C
	goto J
N:
	d = d + 1
	bi = V
	goto K
L:
	cx = *(*int32)(unsafe.Add(a, uint32(T+(d-B)<<2)))
	V = bi
	ar = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx <= ar {
		goto N
	}
	W = cv
	e = C
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != bh {
		goto Q
	}
	bQ = 1
	V = V + bQ
	ar = ar + bQ
	goto O
i:
	W = aM
	e = e + 1
	goto P
j:
	aM = W + as
	goto i
Q:
	bj = A + (e-C)<<2
	as = *(*int32)(unsafe.Add(a, uint32(bj)))
	if as == 0 {
		aM = W
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if cy != 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	aa = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	if d < c0 {
		E = aa
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[88])))
	if c1 < d {
		E = aa
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[94])))
	if e < c2 {
		E = aa
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	if c3 < e {
		E = aa
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if c4 != 0 {
		goto S
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+d<<2)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+e))))
	E = da
d:
	h = E
T:
	if cZ == h {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if db != 0 {
		goto U
	}
	J = h << 2
	bC = c + J
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != -1 {
		P = bD
		goto e
	}
	if l0 != l1 {
		goto V
	}
	aL = h
W:
	*(*int32)(unsafe.Add(a, uint32(bC))) = aL
	P = aL
e:
	ah = 0
	bO = as
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = W + ah
	if bO <= ah {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, bP, V, P)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	ah = ah + 1
	bO = dq
	goto X
R:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cz == 0 {
		goto Y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	m.StepsLeft = b - 1
	Z = Fn7727(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cT != 0 {
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if Z != cU {
		goto aa
	}
	bp = 2130706432
ab:
	au = l1 + Z<<2
	bq = 16
	cW = *(*int32)(unsafe.Add(a, uint32(au+bq)))
	cX = *(*int32)(unsafe.Add(a, uint32(au+1040)))
	cY = *(*int32)(unsafe.Add(a, uint32(au+2064)))
	av = bp + cW<<(uint(bq)%32) + cX<<8 + cY
ac:
	if cS == av {
		goto j
	}
	P = av
	goto e
Y:
	X = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	if d < cA {
		D = X
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[88])))
	if cB < d {
		D = X
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[94])))
	if e < cC {
		D = X
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	if cD < e {
		D = X
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cE != 0 {
		goto ad
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+d<<2)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+e))))
	D = cK
f:
	bl = D
ae:
	m.StepsLeft = b - 1
	Y = Fn7727(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	if cL != 0 {
		goto af
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if Y != cM {
		goto ag
	}
	bm = 2130706432
ah:
	at = l1 + Y<<2
	bn = 16
	cO = *(*int32)(unsafe.Add(a, uint32(at+bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(at+1040)))
	cQ = *(*int32)(unsafe.Add(a, uint32(at+2064)))
	bo = bm + cO<<(uint(bn)%32) + cP<<8 + cQ
ai:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	if bl != cR {
		P = bo
		goto e
	}
	goto j
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	bk = 2
	cG = *(*int32)(unsafe.Add(a, uint32(cF+d<<(uint(bk)%32))))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+e<<(uint(bk)%32))))
	bl = cH
	goto ae
af:
	bo = Y
	goto ai
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(l1+Y<<2)+uint32(_consts[93])))
	bm = cN << 24
	goto ah
Z:
	av = Z
	goto ac
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(l1+Z<<2)+uint32(_consts[93])))
	bp = cV << 24
	goto ab
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	br = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+d<<(uint(br)%32))))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+e<<(uint(br)%32))))
	h = c7
	goto T
U:
	aw = 255
	ax = int32(uint32(h)>>16) & aw
	ay = int32(uint32(h)>>8) & aw
	az = h & aw
	aA = int32(uint32(h)>>24) & 127
	bs = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if dc == bs {
		goto aj
	}
	aD = ay<<8 + ax<<16 + az + aA<<24
l:
	P = aD
	goto e
aj:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = 0
	if bt < F {
		goto ak
	}
	bu = bt
al:
	bv = -1
	bw = l0 + 6200
	j = bw
	k = bs
	t = bv
	G = bv
	H = 260100
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != bu {
		goto an
	}
	if t == -1 {
		goto ao
	}
	aC = t
ap:
	I = aC << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+I))) = ay
	*(*int32)(unsafe.Add(a, uint32(I+(l0+16)))) = ax
	*(*int32)(unsafe.Add(a, uint32(I+(l0+2064)))) = az
	*(*int32)(unsafe.Add(a, uint32(I+bw))) = aA
	*(*int32)(unsafe.Add(a, uint32(I+(l0+3088)))) = 0
	bB = aC
aq:
	aD = bB
	goto l
ak:
	bu = F
	goto al
g:
	j = j + 4
	k = k + 1
	t = ab
	G = ac
	H = ad
	goto am
an:
	dd = *(*int32)(unsafe.Add(a, uint32(j-3112)))
	if dd != 0 {
		goto ar
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if k == de {
		ab = t
		ac = G
		ad = H
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(j-5160)))
	bx = df - ay
	dg = *(*int32)(unsafe.Add(a, uint32(j-6184)))
	by = dg - ax
	dh = *(*int32)(unsafe.Add(a, uint32(j-4136)))
	bz = dh - az
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = di - aA
	aB = bx*bx + by*by + bz*bz + bA*bA
	if H <= aB {
		ab = t
		ac = G
		ad = H
		goto g
	}
	if aB != 0 {
		ab = t
		ac = k
		ad = aB
		goto g
	}
	aD = k
	goto l
ar:
	ab = k
	ac = G
	ad = H
	goto g
ao:
	if F == 256 {
		bB = G
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	aC = F
	goto ap
V:
	aE = *(*int32)(unsafe.Add(a, uint32(J+(l1+16))))
	aF = *(*int32)(unsafe.Add(a, uint32(J+(l1+1040))))
	aG = *(*int32)(unsafe.Add(a, uint32(J+(l1+2064))))
	aH = *(*int32)(unsafe.Add(a, uint32(J+(l1+6200))))
	bE = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if dj == bE {
		goto as
	}
	aK = aF<<8 + aE<<16 + aG + aH<<24
m:
	aL = aK
	goto W
as:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = 0
	if bF < K {
		goto at
	}
	bG = bF
au:
	bH = -1
	bI = l0 + 6200
	l = bI
	n = bE
	u = bH
	L = bH
	N = 260100
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != bG {
		goto aw
	}
	if u == -1 {
		goto ax
	}
	aJ = u
ay:
	O = aJ << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+O))) = aF
	*(*int32)(unsafe.Add(a, uint32(O+(l0+16)))) = aE
	*(*int32)(unsafe.Add(a, uint32(O+(l0+2064)))) = aG
	*(*int32)(unsafe.Add(a, uint32(O+bI))) = aH
	*(*int32)(unsafe.Add(a, uint32(O+(l0+3088)))) = 0
	bN = aJ
az:
	aK = bN
	goto m
at:
	bG = K
	goto au
h:
	l = l + 4
	n = n + 1
	u = ae
	L = af
	N = ag
	goto av
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if dk != 0 {
		goto aA
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if n == dl {
		ae = u
		af = L
		ag = N
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bJ = dm - aF
	dn = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	bK = dn - aE
	do = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bL = do - aG
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	bM = dp - aH
	aI = bJ*bJ + bK*bK + bL*bL + bM*bM
	if N <= aI {
		ae = u
		af = L
		ag = N
		goto h
	}
	if aI != 0 {
		ae = u
		af = n
		ag = aI
		goto h
	}
	aK = n
	goto m
aA:
	ae = n
	af = L
	ag = N
	goto h
ax:
	if K == 256 {
		bN = L
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + 1
	aJ = K
	goto ay
k:
	aM = bP
	goto i
	goto k
}
func Fn7837(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var o, D, b, p, q, E, k, f, F, G, H, r, av, I, J, aw int32
	var K, L, N, s, n, O, ax, P, Q, h, g, R, ay, t, u, az int32
	var S, aA, aB, aC, aD, T, v, U, w, V, i, d, W, aE, x, X int32
	var Y, Z, aa, aF, ab, aG, ac, ad, aH, ae, af, ag, y, l, aI, ah int32
	var ai, aj, aJ, ak, al, j, e, am, aK, z, aL, an, A, aM, ao, B int32
	var aN, ap, aO, aP, aQ, aR, aq, aS, ar, as, aT, aU, aV, at, C, au int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32(o) < 8 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&2 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch D {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
a:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	ar = 2
	as = aS + ar
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(as)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aU = aT | ar
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	at = aV * as
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(at)
	C = at & 255
	if 8 <= uint32(C) {
		goto e
	}
	au = int32(uint32(C*b+7) >> 3)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
b:
	m.StepsLeft = c
	return
d:
	if o == 8 {
		goto g
	}
	if b == 0 {
		goto a
	}
	ak = b << 2
	al = l1 + ak - 1
	j = al
	e = al + ak
	am = b
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aK)
	z = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j-z))))
	*(*uint8)(unsafe.Add(a, uint32(e-z))) = uint8(aL)
	an = 2
	A = j - an
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(e-an))) = uint8(aM)
	ao = 3
	B = j - ao
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(e-ao))) = uint8(aN)
	ap = 4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(e-ap))) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(e-5))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(e-6))) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(e-7))) = uint8(aR)
	aq = am - z
	if aq != 0 {
		j = j - ap
		e = e - 8
		am = aq
		goto h
	}
	goto a
c:
	if o == 8 {
		goto i
	}
	if b == 0 {
		goto a
	}
	P = 1
	Q = l1 + b<<(uint(P)%32) - P
	h = Q
	g = Q + b<<2
	R = b
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ay)
	t = 1
	u = h - t
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(g-t))) = uint8(az)
	S = 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(g-S))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(g-3))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(g-4))) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(g-5))) = uint8(aD)
	T = R - t
	if T != 0 {
		h = h - S
		g = g - 6
		R = T
		goto j
	}
	goto a
i:
	if b == 0 {
		goto a
	}
	p = 1
	q = l1 + b - p
	E = q + b<<(uint(p)%32)
	if b != p {
		goto k
	}
	s = q
	n = E
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(n-1))) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(n-2))) = uint8(ax)
	goto a
k:
	k = q
	f = E
	F = b & -2
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(f-G))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	r = 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(f-r))) = uint8(av)
	I = k - G
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(f-4))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(f-3))) = uint8(J)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(f-5))) = uint8(aw)
	K = f - 6
	L = k - r
	N = F - r
	if N != 0 {
		k = L
		f = K
		F = N
		goto m
	}
	if b&1 == 0 {
		goto a
	}
	s = L
	n = K
	goto l
g:
	if b == 0 {
		goto a
	}
	v = 1
	U = b << (uint(v) % 32)
	w = l1 + U - v
	V = w + U
	if b != v {
		goto n
	}
	y = w
	l = V
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aI)
	ah = 1
	ai = y - ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(l-2))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(l-ah))) = uint8(aj)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(l-3))) = uint8(aJ)
	goto a
n:
	i = w
	d = V
	W = b & -2
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aE)
	x = 2
	X = 1
	Y = i - X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(d-x))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d-X))) = uint8(Z)
	aa = 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(d-aa))) = uint8(aF)
	ab = 4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i-x))))
	*(*uint8)(unsafe.Add(a, uint32(d-ab))) = uint8(aG)
	ac = i - aa
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(d-6))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d-5))) = uint8(ad)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(d-7))) = uint8(aH)
	ae = d - 8
	af = i - ab
	ag = W - x
	if ag != 0 {
		i = af
		d = ae
		W = ag
		goto p
	}
	if b&1 == 0 {
		goto a
	}
	y = af
	l = ae
	goto o
e:
	au = int32(uint32(C)>>3) * b
	goto f
}
func Fn8111(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ac, L, ad, t, f, ae, af, u, ag, N, O, A, B, P, Q int32
	var ah, ai, R, v, S, w, T, aj, C, U, ak, D, al, V, am, E int32
	var an, W, ao, l, n, o, p, q, ap, aq, ar, as, at, au, c, av int32
	var d, aw, e, ax, x, ay, az, aA, aB, aC, aD, X, aE, aF, aG, aH int32
	var aI, r, s, F, Y, Z, aJ, h, G, aK, aa, aL, ab, aM int32
	var aN, H, y, aO, I, z, i, j, aP, J, aQ, aR, k, aS, K, aT float64
	var aU float64
	g = 0
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ac != 3 {
		goto h
	}
	t = l0 + 48
	f = *(*int32)(unsafe.Add(b, _consts[97]))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ae == 8 {
		goto i
	}
	C = f
j:
	U = 1
	if C == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(b, uint32(C)+4))
	l = 0
	n = U
	o = t
	p = ak + 16
	q = 3
b:
	m.StepsLeft = a - 1
	Fn672(m, q, n, p, l, o)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	if base.F64_le(y, float64(0)) != 0 {
		goto l
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(y)&9223372036854775807) {
		goto m
	}
	if base.F64_le(z, float64(0)) != 0 {
		goto n
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		goto o
	}
	i = base.F64_div(y, z)
	au = *(*int32)(unsafe.Add(b, uint32(t)))
	c = *(*int32)(unsafe.Add(b, uint32(au-40)))
	av = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[91])))
	if av != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + 2064
	G = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aJ <= G {
		goto r
	}
	aK = *(*int32)(unsafe.Add(b, uint32(h)))
	k = float64(255)
	m.StepsLeft = a - 1
	aS = Fn10526(m, base.F64_div(base.F64_convert_i32_s(aK), k), i)
	b = m.M
	a = m.StepsLeft
	K = float64(0.5)
	*(*int32)(unsafe.Add(b, uint32(h))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aS, k), K))
	aa = h - 2048
	aL = *(*int32)(unsafe.Add(b, uint32(aa)))
	m.StepsLeft = a - 1
	aT = Fn10526(m, base.F64_div(base.F64_convert_i32_s(aL), k), i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(aa))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aT, k), K))
	ab = h - 1024
	aM = *(*int32)(unsafe.Add(b, uint32(ab)))
	m.StepsLeft = a - 1
	aU = Fn10526(m, base.F64_div(base.F64_convert_i32_s(aM), k), i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(ab))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aU, k), K))
	h = h + 4
	G = G + 1
	goto q
h:
	L = 3
	m.StepsLeft = a - 1
	Fn671(m, L, L)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		l = 0
		n = g
		o = g
		p = g
		q = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	D = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if al == 5 {
		goto s
	}
	V = 2
	m.StepsLeft = a - 1
	H = Fn699(m, D, V)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if base.F64_eq(H, H) != 0 {
		y = H
		goto g
	}
	l = 20
	n = V
	o = D
	p = g
	q = 9
	goto b
i:
	if f == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(t)))
	u = *(*int32)(unsafe.Add(b, uint32(af)+16))
	if u == f {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if ag&1 != 0 {
		goto t
	}
	R = u
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(R)+8))
	S = base.B2i32(v == f)
	if v == f {
		w = S
		goto e
	}
	if v != 0 {
		R = v
		goto u
	}
	w = S
e:
	T = w
v:
	if T != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, _consts[97]))
	C = aj
	goto j
t:
	N = *(*int32)(unsafe.Add(b, uint32(u)+272))
	if N == 0 {
		goto w
	}
	O = N + 1
	A = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = O - 1
	P = 0
	Q = base.B2i32(B != P)
	if B == P {
		w = Q
		goto e
	}
	ah = *(*int32)(unsafe.Add(b, uint32(u)+288))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+A)))
	if ai != f {
		O = B
		A = A + 4
		goto x
	}
	w = Q
	goto e
w:
	T = 0
	goto v
k:
	l = 18
	n = U
	o = t
	p = g
	q = 9
	goto b
g:
	E = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if an == 5 {
		goto y
	}
	W = 3
	m.StepsLeft = a - 1
	I = Fn699(m, E, W)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_eq(I, I) != 0 {
		z = I
		goto f
	}
	l = 20
	n = W
	o = E
	p = g
	q = 9
	goto b
s:
	aN = *(*float64)(unsafe.Add(b, uint32(D)))
	y = aN
	goto g
y:
	aO = *(*float64)(unsafe.Add(b, uint32(E)))
	z = aO
	goto f
l:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8680676, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8539651, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8680676, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8539651, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
p:
	d = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aw <= d {
		goto z
	}
	e = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if ax <= e {
		goto C
	}
	x = 0
	ay = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[89])))
	if d < ay {
		r = x
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[88])))
	if az < d {
		r = x
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	if e < aA {
		r = x
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[95])))
	if aB < e {
		r = x
		goto c
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[91])))
	if aC != 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)))
	aH = *(*int32)(unsafe.Add(b, uint32(aG+d<<2)))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH+e))))
	r = aI
c:
	s = r
E:
	F = 255
	j = float64(255)
	m.StepsLeft = a - 1
	aP = Fn10526(m, base.F64_div(base.F64_convert_i32_u(s&F), j), i)
	b = m.M
	a = m.StepsLeft
	J = float64(0.5)
	Y = 16
	m.StepsLeft = a - 1
	aQ = Fn10526(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(s)>>(uint(Y)%32))&F), j), i)
	b = m.M
	a = m.StepsLeft
	Z = 8
	m.StepsLeft = a - 1
	aR = Fn10526(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(s)>>(uint(Z)%32))&F), j), i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7725(m, c, e, d, s&2130706432+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aP, j), J))+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aQ, j), J))<<(uint(Y)%32)+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aR, j), J))<<(uint(Z)%32))
	b = m.M
	a = m.StepsLeft
	e = e + 1
	goto B
C:
	d = d + 1
	goto A
D:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[96])))
	X = 2
	aE = *(*int32)(unsafe.Add(b, uint32(aD+d<<(uint(X)%32))))
	aF = *(*int32)(unsafe.Add(b, uint32(aE+e<<(uint(X)%32))))
	s = aF
	goto E
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn8149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aY, e, aZ, X, a0, s, f, a1, a2, t, a3, Y, Z, F, G int32
	var aa, ab, a4, a5, ac, u, ad, v, ae, a6, H, af, I, a7, a8, ag int32
	var a9, ba, bb, J, bc, ah, ai, bd, be, h, i, j, k, l, bf, bg int32
	var aj, ak, bh, c, bi, al, n, bj, o, bk, p, bl, bm, K, w, bn int32
	var bo, bp, bq, q, am, an, ao, x, y, z, ap, br, r, aq, ar, as int32
	var A, L, bs, N, at, B, au, O, P, bt, av, aw, ax, g, C, Q int32
	var D, E, bu, bv, ay, bw, az, bx, aA, by, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM int32
	var aN, aO, R, aP, S, aQ, aR, T, aS, U, aT, aU, V, aV, W, aW float64
	var aX float64
	d = 0
	aY = m.G0
	e = aY - 16
	m.G0 = e
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 3 {
		goto h
	}
	s = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 == 8 {
		goto i
	}
	H = f
j:
	af = 1
	if H != 0 {
		goto k
	}
	h = 18
	i = s
	j = af
	k = d
	l = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, l, j, k, h, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	ak = 0
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, uint32(bh-40)))
	if c == ak {
		aL = d
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if bi != 0 {
		goto m
	}
	al = 4102
n:
	aN = float64(100)
	aO = base.F64_div(base.F64_sub(aN, base.F64_convert_i32_s(aj)), aN)
	R = base.F64_mul(aO, aO)
	n = ak
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj <= n {
		aL = 1
		goto f
	}
	o = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < bk {
		goto q
	}
	n = n + 1
	goto o
r:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = bg
	goto e
h:
	X = 3
	m.StepsLeft = b - 1
	Fn671(m, X, X)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		h = 0
		i = d
		j = d
		k = d
		l = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	J = l0 + 80
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bc == 4 {
		goto s
	}
	ai = 3
	m.StepsLeft = b - 1
	bd = Fn696(m, J, e+12, ai)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto r
	}
	h = 0
	i = J
	j = ai
	k = d
	l = 9
	goto a
k:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = 0
	i = s
	j = af
	k = bb + 16
	l = 3
	goto a
c:
	I = l0 - -64
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a7 == 4 {
		goto t
	}
	ag = 2
	m.StepsLeft = b - 1
	a9 = Fn696(m, I, e+8, ag)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto g
	}
	h = 0
	i = I
	j = ag
	k = d
	l = 9
	goto a
i:
	if f == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if t == f {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a3&1 != 0 {
		goto u
	}
	ac = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(u == f)
	if u == f {
		v = ad
		goto d
	}
	if u != 0 {
		ac = u
		goto v
	}
	v = ad
d:
	ae = v
w:
	if ae != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[97]))
	H = a6
	goto j
u:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if Y == 0 {
		goto x
	}
	Z = Y + 1
	F = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Z - 1
	aa = 0
	ab = base.B2i32(G != aa)
	if G == aa {
		v = ab
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+F)))
	if a5 != f {
		Z = G
		F = F + 4
		goto y
	}
	v = ab
	goto d
x:
	ae = 0
	goto w
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	aj = ah
	goto e
f:
	if aL == 1 {
		goto z
	}
	aM = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	goto l
m:
	al = 4101
	goto n
q:
	m.StepsLeft = b - 1
	p = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, o, n)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if bm != 0 {
		goto B
	}
	w = p << 2
	bn = *(*int32)(unsafe.Add(a, uint32(c+6200+w)))
	bo = *(*int32)(unsafe.Add(a, uint32(w+(c+2064))))
	bp = *(*int32)(unsafe.Add(a, uint32(w+(c+1040))))
	bq = *(*int32)(unsafe.Add(a, uint32(w+(c+16))))
	q = bn
	am = bo
	an = bp
	ao = bq
C:
	aP = float64(255)
	S = base.F64_mul(base.F64_add(base.F64_mul(R, base.F64_add(base.F64_div(base.F64_convert_i32_s(ao), aP), float64(-0.5))), float64(0.5)), aP)
	if base.F64_lt(S, float64(0)) != 0 {
		goto D
	}
	aQ = S
E:
	if base.F64_gt(S, float64(255)) != 0 {
		goto F
	}
	aR = aQ
G:
	x = base.I32_trunc_sat_f64_s(aR)
	T = float64(255)
	aS = float64(0)
	U = base.F64_mul(base.F64_add(base.F64_mul(R, base.F64_add(base.F64_div(base.F64_convert_i32_s(an), T), float64(-0.5))), float64(0.5)), T)
	if base.F64_lt(U, aS) != 0 {
		goto H
	}
	aT = U
I:
	if base.F64_gt(U, float64(255)) != 0 {
		goto J
	}
	aU = aT
K:
	y = base.I32_trunc_sat_f64_s(aU)
	V = float64(255)
	aV = float64(0)
	W = base.F64_mul(base.F64_add(base.F64_mul(R, base.F64_add(base.F64_div(base.F64_convert_i32_s(am), V), float64(-0.5))), float64(0.5)), V)
	if base.F64_lt(W, aV) != 0 {
		goto L
	}
	aW = W
M:
	if base.F64_gt(W, float64(255)) != 0 {
		goto N
	}
	aX = aW
O:
	z = base.I32_trunc_sat_f64_s(aX)
	ap = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if br == ap {
		goto P
	}
	O = y<<8 + x<<16 + z + q<<24
Q:
	if O == -1 {
		goto R
	}
	aK = O
S:
	m.StepsLeft = b - 1
	Fn7725(m, c, o, n, aK)
	a = m.M
	b = m.StepsLeft
	o = o + 1
	goto p
B:
	K = 255
	q = int32(uint32(p)>>24) & 127
	am = p & K
	an = int32(uint32(p)>>8) & K
	ao = int32(uint32(p)>>16) & K
	goto C
D:
	aQ = float64(0)
	goto E
F:
	aR = float64(255)
	goto G
H:
	aT = aS
	goto I
J:
	aU = T
	goto K
L:
	aW = aV
	goto M
N:
	aX = V
	goto O
P:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = 0
	if aq < r {
		goto T
	}
	ar = aq
U:
	as = c + 3088
	A = ap
	L = as
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != ar {
		goto W
	}
	if r == 256 {
		au = -1
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 1
	N = r
Y:
	at = N << 2
	*(*int32)(unsafe.Add(a, uint32(as+at))) = 0
	B = c + at
	*(*int32)(unsafe.Add(a, uint32(B+1040))) = y
	*(*int32)(unsafe.Add(a, uint32(B+16))) = x
	*(*int32)(unsafe.Add(a, uint32(B+2064))) = z
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))) = q
	au = N
X:
	O = au
	goto Q
T:
	ar = r
	goto U
W:
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if bs != 0 {
		N = A
		goto Y
	}
	A = A + 1
	L = L + 4
	goto V
R:
	P = 0
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if bt == P {
		goto Z
	}
	aJ = y<<8 + x<<16 + z + q<<24
aa:
	aK = aJ
	goto S
Z:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	if aw < av {
		goto ab
	}
	ax = aw
ac:
	g = c + 6200
	C = -1
	Q = 1
	D = P
	E = P
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == ax {
		aJ = C
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if bu == 0 {
		goto ae
	}
	aG = C
	aH = Q
	aI = E
af:
	g = g + 4
	C = aG
	Q = aH
	D = D + 1
	E = aI
	goto ad
ab:
	ax = av
	goto ac
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	ay = bv - y
	bw = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	az = bw - x
	bx = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aA = bx - z
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = by - q
	aC = ay*ay + az*az + aA*aA + aB*aB
	aD = Q | base.B2i32(aC < E)
	if aD != 0 {
		goto ag
	}
	aE = E
ah:
	if aD != 0 {
		goto ai
	}
	aF = C
aj:
	aG = aF
	aH = 0
	aI = aE
	goto af
ag:
	aE = aC
	goto ah
ai:
	aF = D
	goto aj
z:
	aM = 3
	goto A
}
func Fn8158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aH, c, ad, aI, z, g, aJ, aK, A, aL, ae, af, L, N, ag int32
	var ah, aM, aN, ai, B, aj, C, ak, aO, O, al, aP, P, aQ, aR, am int32
	var aS, aT, Q, aU, aV, an, aW, aX, R, ao, aY, aZ, a0, a1, ap, a2 int32
	var h, i, j, k, l, a3, D, S, a4, T, a5, a6, d, a7, U, aq int32
	var a8, ar, n, a9, as, v, ba, V, bb, bc, bd, w, W, E, at, be int32
	var bf, x, au, bg, bh, bi, av, aw, bj, ax, F, bk, bl, bm, bn, X int32
	var bo, bp, bq, ay, br, bs, bt, f, bu, y, bv, q, Y, Z, o, bw int32
	var G, bx, r, by, s, bz, bA, bB, bC, bD, H, bE, bF, I, bG, bH int32
	var bI, bJ, t, bK, u, bL, bM, bN, bO, bP, J, bQ, bR, K, bS, bT int32
	var az, aA, bU, aa, ab, bV, bW, bX, ac, aB, aC, bY, aD, bZ, aE, p int32
	var b0, aF int32
	var b1, aG, b2, b3, b4 int64
	_ = bv
	e = 0
	aH = m.G0
	c = aH - 80
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ad-6) <= 4294967293 {
		goto o
	}
	z = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 8 {
		goto p
	}
	O = g
q:
	al = 1
	if O == 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = 0
	i = z
	j = al
	k = aP + 16
	l = 3
c:
	m.StepsLeft = b - 1
	Fn672(m, l, j, k, h, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if S < 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T < 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	d = *(*int32)(unsafe.Add(a, uint32(a6-40)))
	if D != 0 {
		goto u
	}
	aD = 0
	bZ = m.G0
	aE = 32
	p = bZ - aE
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = S
	m.StepsLeft = b - 1
	b4 = Fn10421(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(p)+28)) = uint32(b4)
	m.StepsLeft = b - 1
	b0 = Fn8033(m, d, p+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + aE
	if b0 != 0 {
		goto v
	}
	aF = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	goto b
o:
	m.StepsLeft = b - 1
	Fn671(m, 4, 5)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		h = 0
		i = e
		j = e
		k = e
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	P = l0 - -64
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ == 4 {
		goto x
	}
	am = 2
	m.StepsLeft = b - 1
	aS = Fn696(m, P, c+76, am)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto j
	}
	h = 0
	i = P
	j = am
	k = e
	l = 9
	goto c
p:
	if g == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if A == g {
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aL&1 != 0 {
		goto y
	}
	ai = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(B == g)
	if B == g {
		C = aj
		goto g
	}
	if B != 0 {
		ai = B
		goto z
	}
	C = aj
g:
	ak = C
A:
	if ak != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, _consts[97]))
	O = aO
	goto q
y:
	ae = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if ae == 0 {
		goto B
	}
	af = ae + 1
	L = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = af - 1
	ag = 0
	ah = base.B2i32(N != ag)
	if N == ag {
		C = ah
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)+288))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+L)))
	if aN != g {
		af = N
		L = L + 4
		goto C
	}
	C = ah
	goto g
B:
	ak = 0
	goto A
r:
	h = 18
	i = z
	j = al
	k = e
	l = 9
	goto c
j:
	Q = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 4 {
		goto D
	}
	an = 3
	m.StepsLeft = b - 1
	aW = Fn696(m, Q, c+72, an)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto k
	}
	h = 0
	i = Q
	j = an
	k = e
	l = 9
	goto c
x:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	goto j
k:
	R = l0 + 96
	ao = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == ao {
		goto E
	}
	m.StepsLeft = b - 1
	a0 = Fn696(m, R, c+68, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto l
	}
	h = 0
	i = R
	j = ao
	k = e
	l = 9
	goto c
D:
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aV
	goto k
l:
	if ad == 4 {
		goto F
	}
	ap = l0 + 112
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2 == 7 {
		D = ap
		goto i
	}
	h = 6
	i = ap
	j = 5
	k = e
	l = 9
	goto c
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aZ
	goto l
F:
	D = 0
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 4, 8604362, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	U = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if U == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	v = Fn4981(m, U, 4, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(V)+20))
	w = bc
	W = bd
	E = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bt = m.G0
	f = bt - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	bu = m.G0
	y = bu - 16
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	aG = 1000000000
	m.StepsLeft = b - 1
	bv = Fn10427(m, 0, aG, y+8)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b3 = base.I64_div_u_s(b2, aG)
	m.G0 = y + 16
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(b3)
	q = f + 12
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z|o == Y {
		goto J
	}
	if Z <= o {
		ac = Y
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, _consts[98])) = base.I64_extend_i32_u(bw - 1)
	G = Z - o
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bx == 0 {
		goto K
	}
	t = Y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK <= t {
		ac = 1
		goto h
	}
	u = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < bL {
		goto N
	}
	t = t + 1
	goto L
G:
	aq = 0
	a8 = m.G0
	ar = 32
	n = a8 - ar
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	m.StepsLeft = b - 1
	b1 = Fn10421(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(n)+28)) = uint32(b1)
	m.StepsLeft = b - 1
	a9 = Fn8033(m, d, n+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + ar
	if a9 != 0 {
		goto O
	}
	as = 2
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	goto b
O:
	as = 3
	goto P
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if at != 0 {
		goto Q
	}
	ay = E
R:
	w = w + (bb<<1&8 ^ 24)
	W = W - 1
	E = ay
	goto H
Q:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(be)
	if at == 10 {
		goto S
	}
	x = w
T:
	m.StepsLeft = b - 1
	au = Fn4654(m, x, c+67)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if bh == 1 {
		goto U
	}
	if au < 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v+E<<2))) = au
	ay = E + 1
	goto R
S:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	x = bf + 8
	goto T
U:
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if av == 10 {
		goto W
	}
	ax = x
	F = av
X:
	if F == 0 {
		goto Y
	}
	if F == 8 {
		goto Z
	}
	m.StepsLeft = b - 1
	bn = Fn667(m, F)
	a = m.M
	b = m.StepsLeft
	X = bn
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	Fn678(m, 5, 8497847, c+32)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
W:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	F = bj
	goto X
Y:
	X = 8510066
	goto m
Z:
	bk = *(*int32)(unsafe.Add(a, uint32(ax)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	X = bm + 16
	goto m
V:
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 5, 8604276, c+48)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
n:
	m.G0 = f + 32
	if aB != 0 {
		goto aa
	}
	aC = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
J:
	aB = 1
	goto n
h:
	aB = ac
	goto n
K:
	r = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by <= r {
		ac = 1
		goto h
	}
	s = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(s < bz) {
		r = r + 1
		goto ac
	}
	m.StepsLeft = b - 1
	bA = Fn10535(m)
	a = m.M
	b = m.StepsLeft
	bB = base.I32_rem_s(bA, G)
	m.StepsLeft = b - 1
	bC = Fn10535(m)
	a = m.M
	b = m.StepsLeft
	bD = base.I32_rem_s(bC, G)
	H = r + o + bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if H < bE {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if bF < H {
		goto e
	}
	I = s + o + bB
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	if I < bG {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if bH < I {
		goto e
	}
	m.StepsLeft = b - 1
	bI = Fn7727(m, d, s, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bJ = Fn7727(m, d, I, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, d, I, H, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, d, s, r, bJ)
	a = m.M
	b = m.StepsLeft
e:
	s = s + 1
	goto ad
N:
	m.StepsLeft = b - 1
	bM = Fn10535(m)
	a = m.M
	b = m.StepsLeft
	bN = base.I32_rem_s(bM, G)
	m.StepsLeft = b - 1
	bO = Fn10535(m)
	a = m.M
	b = m.StepsLeft
	bP = base.I32_rem_s(bO, G)
	J = t + o + bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if J < bQ {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if bR < J {
		goto d
	}
	K = u + o + bN
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	if K < bS {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if bT < K {
		goto d
	}
	az = 0
	m.StepsLeft = b - 1
	aA = Fn7727(m, d, u, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bU = Fn7727(m, d, K, J)
	a = m.M
	b = m.StepsLeft
	aa = az
	ab = az
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bV) <= uint32(aa) {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+ab)))
	if bX == aA {
		goto af
	}
ag:
	aa = aa + 1
	ab = ab + 4
	goto ae
d:
	u = u + 1
	goto M
af:
	m.StepsLeft = b - 1
	Fn7725(m, d, K, J, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, d, u, t, bU)
	a = m.M
	b = m.StepsLeft
	goto ag
aa:
	aC = 3
	goto ab
v:
	aF = 3
	goto w
}
func Fn8225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, aC, aD, aE, aF, aG, aH, aI, aJ, l, G, n, H, g, I int32
	var o, J, p, K, q, L, h, N, O, P, Q, R, aP, aK, aQ, aR int32
	var aS, aT, aU, i, S, d, T, r, U, s, V, t, W, u, X, v int32
	var Y, Z, aa, ab, ac, w, ad, e, ae, x, af, y, ag, j, ah, z int32
	var ai, A, aj, ak, al, am, an, B, ao, f, ap, C, aq, k, ar, D int32
	var as, E, at, F, au, av, aw, ax, ay, az, aL, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, aA, aM, a3, a4, a5, a6, a7, a8, a9, ba, aB, aN, bb int32
	var bc, bd, be, bf, bg, bh, bi int32
	aO = m.G0
	c = aO + -64
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn10630(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	G = aG
	H = aE
	I = -16
	J = aH
	K = aC
	L = aI
	N = aD
	P = aJ
	R = aF
	l = G
	n = H
	g = I
	o = J
	p = K
	q = L
	h = N
	O = P
	Q = R
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))))
			aK = 2
			aQ = *(*int32)(unsafe.Add(a, uint32(c+aP<<(uint(aK)%32))))
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aK)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))))
			G = o
			H = base.I32_rotl(aT+(Q+((n^h)&p^h))+1352829926, aU)
			I = g + 1
			J = q
			K = h
			L = base.I32_rotl(aQ+(q^o^l+O), aR)
			N = n
			P = l
			R = p
			l = G
			n = H
			g = I
			o = J
			p = K
			q = L
			h = N
			O = P
			Q = R
			continue
		}
		break
		break
	}
	S = l
	T = 16
	U = h
	V = q
	W = p
	X = o
	Y = n
	aa = O
	ac = Q
	i = S
	d = T
	r = U
	s = V
	t = W
	u = X
	v = Y
	Z = aa
	ab = ac
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		aB = 2
		aN = int32(uint32(d)>>(uint(aB)%32)) & 1073741820
		bb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aB)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
		bf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
		bh = *(*int32)(unsafe.Add(a, uint32(c+bg<<(uint(aB)%32))))
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))))
		S = u
		T = d + 1
		U = v
		V = base.I32_rotl(bf+(bh+((i^u)&s^i+ab)), bi)
		W = r
		X = s
		Y = base.I32_rotl(bb+(bd+(v|(r^-1)^t+Z)), be)
		aa = t
		ac = i
		i = S
		d = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		Z = aa
		ab = ac
		continue
		break
	}
	ad = i
	ae = 32
	af = v
	ag = r
	ah = t
	ai = u
	aj = s
	al = Z
	an = ab
	w = ad
	e = ae
	x = af
	y = ag
	j = ah
	z = ai
	A = aj
	ak = al
	am = an
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		aA = 2
		aM = int32(uint32(e)>>(uint(aA)%32)) & 1073741820
		a3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[103])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aA)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
		a7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[106])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aA)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))))
		ad = z
		ae = e + 1
		af = base.I32_rotl(a7+(a9+(x|(z^-1)^w+am)), ba)
		ag = A
		ah = y
		ai = x
		aj = base.I32_rotl(a3+(a5+((y^j)&A^j+ak)), a6)
		al = j
		an = w
		w = ad
		e = ae
		x = af
		y = ag
		j = ah
		z = ai
		A = aj
		ak = al
		am = an
		continue
		break
	}
	ao = w
	ap = 48
	aq = A
	ar = y
	as = j
	at = x
	au = z
	aw = ak
	ay = am
	B = ao
	f = ap
	C = aq
	k = ar
	D = as
	E = at
	F = au
	av = aw
	ax = ay
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			az = 2
			aL = int32(uint32(f)>>(uint(az)%32)) & 1073741820
			aV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(az)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
			aZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[106])))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))))
			a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(az)%32))))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))))
			ao = k
			ap = f + 1
			aq = base.I32_rotl(aV+(aX+(C^F^D+av)), aY)
			ar = E
			as = F
			at = base.I32_rotl(aZ+(a1+((k^E)&B^k+ax)), a2)
			au = C
			aw = D
			ay = B
			B = ao
			f = ap
			C = aq
			k = ar
			D = as
			E = at
			F = au
			av = aw
			ax = ay
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F + aD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + aE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + aG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + aJ
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	b := m.M
	var l, r, D, d, a, c, e, f, o, E, F, p, s, t, u, q int32
	var G, h, i, v, w, g, j, x, y, z, A, B, C, n int32
	l = l2 + l3<<2
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = r + D
	a = l2
	c = r
a:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	if base.B2i32(uint32(d) <= uint32(c))|base.B2i32(uint32(l) <= uint32(a)) != 0 {
		g = c
		j = a
		goto b
	}
	e = c + 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch f - 14 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if f != 27 {
		goto j
	}
	if d-e <= 1 {
		goto k
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch F - 36 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
c:
	a = a + 4
	c = e
	goto a
f:
	a = a + 8
	c = c + 2
	goto a
o:
	if 0 <= h {
		goto p
	}
	if 62 < uint32((h+95)&255) {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 65216
	goto c
q:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if 93 < uint32((x-33)&255) {
		n = -1
		goto d
	}
	y = f*94 + x
	z = y - 3135
	A = y - 3102
	if i == 3 {
		goto r
	}
	if 7243 < uint32(A) {
		goto e
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1)+uint32(_consts[109]))))
	if C != 0 {
		n = C
		goto d
	}
e:
	n = -1
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = n
	a = a + 4
	c = c + 2
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d - g
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = k
	return (j - l2) >> 2
g:
	g = d
	j = w
	goto b
j:
	h = base.I32_extend8_s(f)
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	if base.B2i32(h != 92)|base.B2i32(i != 1) == 0 {
		goto s
	}
	if base.B2i32(h != 126)|base.B2i32(i != 1) == 0 {
		goto t
	}
	v = (h - 33) & 255
	if base.B2i32(i != 2)|base.B2i32(62 < uint32(v)) == 0 {
		goto u
	}
	if base.B2i32(uint32(i) < 3)|base.B2i32(93 < uint32(v)) != 0 {
		goto o
	}
	if e != d {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = a + 4
	goto g
i:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = e
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 2
	c = e
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	o = a + 4
	if e == d {
		a = o
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch E - 36 {
	case 0, 4:
	default:
		a = o
		c = e
		goto a
	}
	a = o
	c = c + 2
	goto a
m:
	q = c + 3
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch G - 66 {
	case 0, 6:
		goto v
	default:
	case 7:
		goto w
	case 8:
		goto x
	}
	if l-a < 5 {
		g = c
		j = a
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a))) = 176093659135
	goto f
l:
	p = c + 3
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if s&253 == 64 {
		goto y
	}
	if s == 40 {
		goto z
	}
	if l-a < 5 {
		g = c
		j = a
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a))) = 158913789951
	goto f
y:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 3
	c = p
	goto a
z:
	if p == d {
		goto A
	}
	t = c + 4
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if u&253 == 64 {
		goto B
	}
	if u == 68 {
		goto C
	}
	if l-a < 9 {
		g = c
		j = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 40
	*(*int64)(unsafe.Add(b, uint32(a))) = 158913789951
	a = a + 12
	c = p
	goto a
A:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = a + 4
	goto g
B:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 3
	c = t
	goto a
C:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 4
	c = t
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 2
	c = q
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	c = q
	goto a
v:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = q
	goto a
s:
	*(*int32)(unsafe.Add(b, uint32(a))) = 165
	goto c
t:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8254
	goto c
u:
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 65344
	goto c
r:
	if 7840 < uint32(A) {
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1)+uint32(_consts[110]))))
	if B == 0 {
		goto e
	}
	n = B
	goto d
p:
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	goto c
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	r := m.StepsLeft
	a := m.M
	var R, n, x, S, j, b, c, u, k, o, s, T, y, U, z, t int32
	var v, A, w, B, C, D, i, d, h, E, V, F, W, p, G, H int32
	var q, I, J, K, e, L, l, N, O, P, f, g, Q int32
	R = m.G0
	n = R - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = x + S
	b = l2
	c = x
b:
	r--
	if r < 0 {
		r = base.StepsOut(m, r)
	}
	if base.B2i32(uint32(j) <= uint32(c))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(b)) == 0 {
		goto i
	}
	A = b
	w = c
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - w
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = n + 16
	m.StepsLeft = r
	return (A - l2) >> 2
d:
	b = b + 4
	c = u
	goto b
k:
	if 0 <= t {
		goto l
	}
	if uint32((t+95)&255) <= 62 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto d
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((B-33)&255) <= 93 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Q = b
p:
	b = Q + 4
	c = c + 2
	goto b
i:
	u = c + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 27 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	t = base.I32_extend8_s(k)
	if base.B2i32(z != 32)|base.B2i32(62 < uint32((t-33)&255)) == 0 {
		goto r
	}
	if base.B2i32(z != 128)|base.B2i32(t < 33) != 0 {
		goto k
	}
	if u != j {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	v = b + 4
f:
	A = v
	w = j
	goto j
q:
	if j-u <= 1 {
		goto s
	}
	o = c + 3
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch T - 36 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	b = b + 4
	c = c + 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	v = b + 4
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	v = b + 4
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	b = b + 4
	c = o
	goto b
u:
	if s&247 == 66 {
		goto w
	}
	if s != 73 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	c = o
	goto b
t:
	if s&253 == 64 {
		goto x
	}
	if s != 40 {
		goto g
	}
	if o == j {
		goto v
	}
	y = c + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if U&253 == 64 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	b = b + 4
	c = y
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	c = o
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	c = y
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = o
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65344
	goto d
o:
	C = k*94 + B
	D = C - 3135
	i = C - 3102
	if uint32(i) <= 170 {
		goto z
	}
	if 657 < uint32(i-7929) {
		l = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	d = i + 2035
	h = n + 12
	if uint32(d-9400) <= 270 {
		goto A
	}
	if uint32(d-9964) <= 375 {
		goto B
	}
	K = 0
C:
	e = K
c:
	if e == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	f = b + 4
	g = e
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Q = f
	goto p
e:
	if uint32(l-1128) <= 93 {
		goto D
	}
	if 7807 < uint32(l) {
		goto E
	}
	N = l<<1 + 10889328
F:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if O != 0 {
		goto G
	}
	P = -1
H:
	f = b
	g = P
	goto a
z:
	switch i + -64 {
	case 0:
		f = b
		g = 65340
		goto a
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	switch i - 113 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if i == 93 {
		goto M
	}
	if i != 170 {
		l = D
		goto e
	}
	f = b
	g = 65506
	goto a
L:
	f = b
	g = 65505
	goto a
K:
	f = b
	g = 65504
	goto a
M:
	f = b
	g = 65293
	goto a
J:
	f = b
	g = 8741
	goto a
I:
	f = b
	g = 65374
	goto a
h:
	if e != 0 {
		f = b
		g = e
		goto a
	}
	l = d
	goto e
A:
	switch d - 9408 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	if uint32(d-9541) <= 5 {
		goto P
	}
	if d == 9660 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[111]))))
	if 57344 < uint32(p) {
		goto R
	}
	G = p
S:
	if 61440 < uint32(p) {
		goto T
	}
	H = G
U:
	e = H
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = 127479
	e = 127482
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(h))) = 127466
	e = 127480
	goto c
P:
	E = d << 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(E)+uint32(_consts[112]))))
	F = 127397
	*(*int32)(unsafe.Add(a, uint32(h))) = V + F
	W = int32(*(*int8)(unsafe.Add(a, uint32(E)+uint32(_consts[113]))))
	e = W + F
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 35
	e = 8419
	goto c
R:
	G = p | 983040
	goto S
T:
	H = p | 65536
	goto U
B:
	if d == 10064 {
		goto V
	}
	if uint32(d-10150) <= 8 {
		goto W
	}
	if d != 10288 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 48
	e = 8419
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = 127471
	e = 127477
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(h))) = d - 10101
	e = 8419
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[114]))))
	if 57344 < uint32(q) {
		goto Z
	}
	I = q
aa:
	if 61440 < uint32(q) {
		goto ab
	}
	J = I
ac:
	K = J
	goto C
X:
	if d != 10231 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 127482
	e = 127480
	goto c
Z:
	I = q | 983040
	goto aa
ab:
	J = q | 65536
	goto ac
D:
	N = l<<1 + 10970512
	goto F
E:
	f = b
	g = -1
	goto a
G:
	P = O
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65216
	goto d
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var R, an, b, ao, ap, aq, ar, y, S, T, U, o, z, g, j, A int32
	var k, e, B, C, D, V, as, at, au, av, aw, E, ax, ay, az, aA int32
	var aB, aC, h, l, p, F, W, X, Y, q, aD, aE, aF, aG, aH, aI int32
	var G, aJ, aK, aL, aM, aN, Z, aO, aP, c, aQ, aR, i, aa, ab, ac int32
	var aS, r, ad, H, aT, I, ae, af, ag, s, t, J, n, K, aU, aV int32
	var ah, ai, aj, L, f, ak, aW, aX, aY, aZ, a0, a1, a2, u, a3, a4 int32
	var a5, N, a6, a7, v, a8, a9, ba, O, bb, bc, bd, w, be, bf, bg int32
	var al, P, am, bh, bi, bj, x, bk, bl, bm, Q, bn, bo, bp, bq, br int32
	var bs int32
	R = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	m.StepsLeft = d - 1
	aq = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	d = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y&16776960 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y & 255
	S = int32(uint32(y) >> 8)
	T = R
	U = 1
p:
	z = l0
	j = l1
	k = U
	B = S
	D = T
	o = z
	g = j
	A = k
	e = B
	C = D
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if A == 0 {
		goto q
	}
	if g|l3|base.B2i32(uint32(e-65440) < 4294967233) != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at | e<<8
s:
	if l3 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto j
	}
	m.StepsLeft = d - 1
	av = Fn8421(m, l2, b+12, b+8, 3)
	a = m.M
	d = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = 66
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(ax)
	ay = 10267
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 3
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aA
d:
	m.G0 = b + 16
	m.StepsLeft = d
	return
b:
	m.StepsLeft = d
	return
o:
	S = R
	T = l0
	U = 0
	goto p
r:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aB)
	if g != 0 {
		goto t
	}
	h = 0
u:
	l = b + 7
	p = 0
	F = 1
	W = 92
	if base.B2i32(F|(base.B2i32(e == W)|base.B2i32(e == 39)|(base.B2i32(e == 34)|base.B2i32(uint32(W) < uint32(e-33)))) == p)|(base.B2i32(F|base.B2i32(25 < uint32(e&-33-65)) == p)|base.B2i32(F|base.B2i32(9 < uint32(e-48)) == p)) == p {
		goto v
	}
	c = e + 65248
a:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aQ != 1 {
		goto w
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aR)
	i = g - 1
	aa = o + 4
x:
	if uint32(c) <= 1119 {
		r = c<<1 + 10919376
		goto g
	}
	if c == 8254 {
		goto y
	}
	ab = c << 1
	if uint32(c+-8192) <= 4351 {
		r = ab + 10905232
		goto g
	}
	if uint32(c-19968) <= 20991 {
		r = ab + 10890384
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(c) < uint32(ac) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(aS) <= uint32(c) {
		goto k
	}
	r = (c-ac)<<1 + 10972304
g:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ad != 0 {
		I = ad
		goto l
	}
z:
	switch c - 65504 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	if c == 0 {
		goto D
	}
	if c == 165 {
		goto E
	}
	if c == 65340 {
		goto F
	}
	if c != 65293 {
		goto G
	}
	f = 8541
c:
	ak = 0
	if f|base.B2i32(c == ak) == ak {
		goto H
	}
	if uint32(f) <= 127 {
		goto I
	}
	if uint32(f-160) <= 63 {
		goto J
	}
	if uint32(f) <= 37502 {
		goto K
	}
	if 65536 <= uint32(f) {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bp
	m.StepsLeft = d - 1
	Fn8668(m, c, 4533, l2)
	a = m.M
	d = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
e:
	j = i
	k = 0
	D = aa
	g = j
	A = k
	C = D
	goto i
q:
	if g == 0 {
		goto s
	}
	V = 1
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	z = C + 4
	j = g - V
	k = V
	B = as
	o = z
	g = j
	A = k
	e = B
	goto i
t:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	h = aC
	goto u
v:
	if 1|base.B2i32(e != 32) == 0 {
		goto M
	}
	X = e - 65377
	Y = base.B2i32(62 < uint32(X))
	if Y|0 == 0 {
		goto N
	}
	if Y|1 == 0 {
		goto O
	}
	Z = base.B2i32(62 < uint32(X))
	if Z|0 == 0 {
		goto P
	}
	if Z|1 != 0 {
		goto Q
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	c = aP | 12288
	goto a
M:
	c = 12288
	goto a
Q:
	c = e
	goto a
N:
	q = e - 65376
	if 62 < uint32(h-65377) {
		goto m
	}
	if h == 65438 {
		goto R
	}
	if base.B2i32(h != 65439)|base.B2i32(4 < uint32(e-65418)) == 0 {
		aG = 1
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aG)
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))))
		c = aH + 12290
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))))
	c = aI | 12288
	goto a
R:
	if base.B2i32(4 < uint32(e-65418))&base.B2i32(15 <= uint32(e-65398)) == 0 {
		goto S
	}
	if q != 19 {
		goto m
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aF)
	c = 12532
	goto a
S:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))))
	c = aE + 12289
	goto a
O:
	G = e - 65376
	if 62 < uint32(h-65377) {
		goto n
	}
	if h == 65438 {
		goto T
	}
	if base.B2i32(h != 65439)|base.B2i32(4 < uint32(e-65418)) == 0 {
		aL = 1
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aL)
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[119]))))
		c = aM + 12290
		goto a
	}
n:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[119]))))
	c = aN | 12288
	goto a
T:
	if base.B2i32(4 < uint32(e-65418))&base.B2i32(15 <= uint32(e-65398)) != 0 {
		goto n
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[119]))))
	c = aK + 12289
	goto a
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))))
	c = aO | 12288
	goto a
w:
	i = g
	aa = o
	goto x
h:
	f = L
	goto c
f:
	t = 11553
	J = 10972768
U:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if t == 11647 {
		goto V
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aV != c {
		goto W
	}
	f = t
	goto c
l:
	ae = 65535
	af = I & ae
	ag = 32640
	if uint32(ag) < uint32((I+ag)&ae) {
		L = af
		goto h
	}
	s = af
	goto f
k:
	H = c - 57344
	if 1879 < uint32(H) {
		goto z
	}
	aT = base.I32_div_u_s(H&65535, int32(94))
	I = aT*162 + H + 32545
	goto l
y:
	s = 65662
	goto f
F:
	f = 8512
	goto c
C:
	f = 8780
	goto c
B:
	f = 8562
	goto c
A:
	f = 8561
	goto c
D:
	f = c
	goto c
E:
	s = 65628
	goto f
G:
	if c != 8741 {
		s = 0
		goto f
	}
	f = 8514
	goto c
X:
	ah = 65535
	ai = 94
	aj = base.I32_div_u_s(n&ah, ai)
	L = (n - aj*ai + aj<<8 + 31009) & ah
	goto h
V:
	n = 0
	K = 10973296
Y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if n == 376 {
		L = s
		goto h
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if c == aU {
		goto X
	}
	n = n + 1
	K = K + 2
	goto Y
W:
	t = t + 1
	J = J + 2
	goto U
H:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	m.StepsLeft = d - 1
	Fn8668(m, c, 4533, l2)
	a = m.M
	d = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	goto e
I:
	m.StepsLeft = d - 1
	a1 = Fn8421(m, l2, b+12, b+8, i+4)
	a = m.M
	d = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 != 0 {
		goto Z
	}
	N = u
aa:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 1
	goto e
Z:
	a4 = 66
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(a4)
	a5 = 10267
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	N = u + 3
	goto aa
J:
	m.StepsLeft = d - 1
	a6 = Fn8421(m, l2, b+12, b+8, i+4)
	a = m.M
	d = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 != 2 {
		goto ab
	}
	O = v
ac:
	bb = f & 127
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	goto e
ab:
	a9 = 73
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(a9)
	ba = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	O = v + 3
	goto ac
K:
	m.StepsLeft = d - 1
	bc = Fn8421(m, l2, b+12, b+8, i+5)
	a = m.M
	d = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 3 {
		goto ad
	}
	P = w
ae:
	am = 8
	bh = f<<(uint(am)%32) | int32(uint32(f&65280)>>(uint(am)%32))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 2
	goto e
ad:
	bf = 66
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bf)
	bg = 9243
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bg)
	al = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = al
	P = w + al
	goto ae
L:
	m.StepsLeft = d - 1
	bi = Fn8421(m, l2, b+12, b+8, i+4)
	a = m.M
	d = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk != 1 {
		goto af
	}
	Q = x
ag:
	bn = f & 127
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 1
	goto e
af:
	bl = 74
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bl)
	bm = 10267
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	Q = x + 3
	goto ag
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var J, aj, e, c, d, i, j, k, K, r, L, N, O, P, Q, g int32
	var s, R, l, S, t, T, u, U, ak, al, v, V, w, W, n, X int32
	var x, Y, y, am, z, Z, aa, o, f, h, ab, ac, A, p, B, ad int32
	var C, D, E, ae, af, F, ag, q, ah, G, ai, H, an, I int32
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = J + aj
	c = l2
	d = J
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(e) <= uint32(d))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(c)) == 0 {
		goto m
	}
	K = c
	r = d
n:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e - r
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	m.StepsLeft = a
	return (K - l2) >> 2
e:
	c = c + 4
	d = i
	goto a
f:
	c = c + 4
	d = L
	goto a
o:
	if base.B2i32(k != -114)|base.B2i32(uint32(e) <= uint32(i)) == 0 {
		goto p
	}
	if base.B2i32(k != -113)|base.B2i32(uint32(e) <= uint32(i)) == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	goto e
r:
	L = d + 2
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if uint32((N+1)&255) <= 161 {
		goto s
	}
	O = N - 128
	P = 8
	Q = O + j<<(uint(P)%32)
	g = Q - 32768
	if base.B2i32(base.B2i32(uint32(Q-42103) < 5)|base.B2i32(uint32(g-9591) < uint32(P))|(base.B2i32(g == 9848)|base.B2i32(g == 11076))|base.B2i32(g&32632 == 11080) == 0)&base.B2i32(1 < uint32(g-11109)) != 0 {
		goto g
	}
	s = 25
	R = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = R
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s <= l {
		goto v
	}
	S = l + (s - 1)
	t = int32(uint32(S) >> 1)
	T = int32(*(*uint16)(unsafe.Add(b, uint32(S&-2)+uint32(_consts[121]))))
	if g < T {
		goto w
	}
	if uint32(g) <= uint32(T) {
		u = t
		goto h
	}
	l = t + 1
	goto u
m:
	i = d + 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = base.I32_extend8_s(j)
	if 0 <= k {
		goto x
	}
	if 93 < uint32((k+95)&255) {
		goto o
	}
	if i != e {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	K = c + 4
	r = e
	goto n
x:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	goto e
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	goto f
g:
	v = j*94 + O - 15167
	V = int32(*(*uint16)(unsafe.Add(b, uint32(v<<1)+uint32(_consts[122]))))
	if V != 0 {
		z = V
		goto b
	}
	w = 303
	W = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = W
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w <= n {
		goto A
	}
	X = n + (w - 1)
	x = int32(uint32(X) >> 1)
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(X&-2)+uint32(_consts[123]))))
	if v < Y {
		goto B
	}
	if uint32(v) <= uint32(Y) {
		y = x
		goto i
	}
	n = x + 1
	goto z
C:
	if u < 0 {
		goto g
	}
	U = u << 2
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(U)+uint32(_consts[124]))))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ak
	al = int32(*(*uint16)(unsafe.Add(b, uint32(U)+uint32(_consts[125]))))
	*(*int32)(unsafe.Add(b, uint32(c))) = al
	c = c + 8
	d = L
	goto a
h:
	goto C
v:
	u = -1
	goto h
w:
	s = t
	R = l
	goto t
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	goto f
D:
	if y < 0 {
		goto E
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(y<<1)+uint32(_consts[126]))))
	z = am | 131072
	goto b
i:
	goto D
A:
	y = -1
	goto i
B:
	w = x
	W = n
	goto y
E:
	z = -1
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 63 <= uint32((Z+95)&255) {
		goto F
	}
	aa = Z + 65216
G:
	*(*int32)(unsafe.Add(b, uint32(c))) = aa
	c = c + 4
	d = d + 2
	goto a
F:
	aa = -1
	goto G
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	c = c + 4
	d = o
	goto a
j:
	c = c + 4
	d = d + 3
	goto a
k:
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(C+E*-188))))
	if ae != 0 {
		I = ae
		goto d
	}
	af = E*-94 - B
	F = 303
	ag = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = ag
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F <= q {
		goto J
	}
	ah = q + (F - 1)
	G = int32(uint32(ah) >> 1)
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(ah&-2)+uint32(_consts[123]))))
	if af < ai {
		goto K
	}
	if uint32(af) <= uint32(ai) {
		H = G
		goto l
	}
	q = G + 1
	goto I
L:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	goto j
q:
	o = d + 2
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	h = f - 161
	if int32(1)<<(uint(h)%32)&157 != 0 {
		goto M
	}
	ab = 0
N:
	if ab == 0 {
		goto O
	}
	if uint32(e) <= uint32(o) {
		goto c
	}
P:
	ac = 255
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(base.B2i32(h != 1)&base.B2i32(uint32(f) < 166)|(base.B2i32(f&252 == 172)|base.B2i32(uint32((f+18)&ac) < 17)|base.B2i32(h == 7)) == 0)|base.B2i32(93 < uint32((A+95)&ac)) != 0 {
		goto L
	}
	p = -52
	B = 6459 - (A + f*94)
	ad = o
	C = f*188 + A<<1 + 11231866
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		E = ad
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(b, uint32(p)+uint32(_consts[127]))))
	if h == D {
		E = D
		goto k
	}
	p = p + 2
	B = B - 94
	ad = D
	C = C + 188
	goto Q
M:
	ab = base.B2i32(uint32(h) <= 7)
	goto N
O:
	if base.B2i32(f&252 != 172)&base.B2i32(16 < uint32((f+18)&255)) != 0 {
		goto c
	}
	if uint32(o) < uint32(e) {
		goto P
	}
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	goto j
R:
	if H < 0 {
		goto S
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(H<<1)+uint32(_consts[126]))))
	I = an | 131072
	goto d
l:
	goto R
J:
	H = -1
	goto l
K:
	F = G
	ag = q
	goto H
S:
	I = -1
	goto d
}
func Fn8550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, K, l, e, q, L, N, O, P, Q, R, S, T, r, U, V int32
	var W, s, X, Y, Z, aa, t, u, j, c, g, v, ab, w, ac, n int32
	var x, y, o, z, A, B, d, C, ad, ae, af, ag, k, D, E, f int32
	var ah, ai, aj, ak, F, al, am, an, ao, G, ap, aq, ar, as, H, at int32
	var au, av, aw, I, ax, ay, az, aA, J, aB, aC, aD, aE, h, i int32
	_ = af
	p = 0
	K = m.G0
	l = K - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch e & 15 {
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
	default:
	}
a:
	i = 0
f:
	m.G0 = l + 16
	m.StepsLeft = b
	return i
g:
	i = -1
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	goto a
i:
	h = 128
	goto e
q:
	h = e + 1
	goto e
p:
	if l0&-9 == 66 {
		h = p
		goto e
	}
	if l0 == 73 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e & -16
	J = -1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, J, aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if 0 <= aD {
		goto a
	}
	i = J
	goto f
o:
	if l0&-3 == 64 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e & -16
	I = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if 0 <= az {
		goto a
	}
	i = I
	goto f
n:
	if l0&-3 == 64 {
		goto i
	}
	if l0 == 40 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e & -16
	H = -1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, H, at)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if 0 <= av {
		goto a
	}
	i = H
	goto f
m:
	switch l0 - 36 {
	case 0:
		goto q
	default:
	case 4:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e & -16
	G = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, G, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if 0 <= ar {
		goto a
	}
	i = G
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e & -16
	if uint32(l0-33) <= 93 {
		goto u
	}
	F = -1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, F, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if 0 <= an {
		goto a
	}
	i = F
	goto f
k:
	if l0 == 27 {
		goto v
	}
	q = l0 - 33
	if base.B2i32(e != 32)|base.B2i32(62 < uint32(q)) == 0 {
		goto w
	}
	if base.B2i32(e != 128)|base.B2i32(94 < uint32(q)) == 0 {
		goto x
	}
	if uint32(l0) <= 127 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto z
	}
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Y = m.T0[r].(func(*base.Module, int32, int32) int32)(m, s, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto a
	}
	i = s
	goto f
v:
	h = e + 2
	goto e
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0+65344, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if 0 <= O {
		goto a
	}
	goto g
b:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	h = 129
	goto e
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S < 0 {
		goto g
	}
	goto a
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	V = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0+65216, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		goto g
	}
	goto a
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aa*94
	u = t - 3135
	j = t - 3102
	if j <= 170 {
		goto A
	}
	if 657 < uint32(j-7929) {
		k = u
		goto h
	}
	c = j + 2035
	g = l + 12
	if uint32(c-9400) <= 270 {
		goto B
	}
	if uint32(c-9964) <= 375 {
		goto C
	}
	B = 0
D:
	d = B
d:
	if d == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C <= 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, C, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	f = d
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj < 0 {
		goto g
	}
	goto a
h:
	if uint32(k-1128) <= 93 {
		goto E
	}
	if 7807 < uint32(k) {
		goto F
	}
	D = k<<1 + 10889328
G:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if E != 0 {
		f = E
		goto c
	}
F:
	f = -1
	goto c
A:
	switch j + -64 {
	case 0:
		f = 65340
		goto c
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	switch j - 113 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if j == 93 {
		goto L
	}
	if j != 170 {
		k = u
		goto h
	}
	f = 65506
	goto c
K:
	f = 65505
	goto c
J:
	f = 65504
	goto c
L:
	f = 65293
	goto c
I:
	f = 8741
	goto c
H:
	f = 65374
	goto c
j:
	if d != 0 {
		f = d
		goto c
	}
	k = c
	goto h
B:
	switch c - 9408 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	if uint32(c-9541) <= 5 {
		goto O
	}
	if c == 9660 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[111]))))
	if 57344 < uint32(n) {
		goto Q
	}
	x = n
R:
	if 61440 < uint32(n) {
		goto S
	}
	y = x
T:
	d = y
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127479
	d = 127482
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127466
	d = 127480
	goto d
O:
	v = c << 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[112]))))
	w = 127397
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + w
	ac = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[113]))))
	d = ac + w
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = 35
	d = 8419
	goto d
Q:
	x = n | 983040
	goto R
S:
	y = n | 65536
	goto T
C:
	if c == 10064 {
		goto U
	}
	if uint32(c-10150) <= 8 {
		goto V
	}
	if c != 10288 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 48
	d = 8419
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127471
	d = 127477
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(g))) = c - 10101
	d = 8419
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[114]))))
	if 57344 < uint32(o) {
		goto Y
	}
	z = o
Z:
	if 61440 < uint32(o) {
		goto aa
	}
	A = z
ab:
	B = A
	goto D
W:
	if c != 10231 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 127482
	d = 127480
	goto d
Y:
	z = o | 983040
	goto Z
aa:
	A = o | 65536
	goto ab
E:
	D = k<<1 + 10970512
	goto G
t:
	h = e + 3
	goto e
s:
	h = e + 1
	goto e
r:
	h = 32
	goto e
}
func Fn8578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var N, o, z, O, h, b, c, e, i, f, A, v, w, P, B, r int32
	var C, D, E, k, Q, s, F, G, H, j, x, I, p, t, y, R int32
	var J, K, S, L, u, q, g, l, n int32
	N = m.G0
	o = N - 16
	m.G0 = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = z + O
	b = z
	c = l2
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(l2+l3<<2-4) <= uint32(c))|base.B2i32(uint32(h) <= uint32(b)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = o + 16
	m.StepsLeft = d
	return (c - l2) >> 2
b:
	b = l
	c = n + 4
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	l = b + 2
	n = c
	goto b
a:
	l = g
	n = c
	goto b
i:
	e = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = base.I32_extend8_s(i)
	if 0 <= f {
		goto j
	}
	if base.B2i32(29 < uint32((f+62)&255))|base.B2i32(uint32(h) <= uint32(e)) == 0 {
		goto k
	}
	if f&-16 == -32 {
		goto l
	}
	if 4 < uint32((f+16)&255) {
		goto c
	}
	if h-e <= 2 {
		goto m
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&192 != 128 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	H = 144
	if base.B2i32(f == -16)&base.B2i32(uint32(s) < uint32(H))|base.B2i32(f == -12)&base.B2i32(uint32(H) <= uint32(s)) != 0 {
		goto c
	}
	if G&192 != 128 {
		goto e
	}
	if F&192 != 128 {
		goto n
	}
	j = F&63 | (G<<6&4032 | (s<<12&258048 | i<<18&1835008))
	x = b + 4
f:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	p = l4
	t = I
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l6 == t {
		u = j
		q = c
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if uint32(y) <= uint32(j) {
		goto p
	}
q:
	p = p + 6
	t = t + 1
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	g = e
	goto a
r:
	j = C&63 | (r<<6&4032 | i<<12&61440)
	x = b + 3
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	g = e
	goto a
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A&192 != 128 {
		goto c
	}
	j = A&63 | i<<6&1984
	x = b + 2
	goto f
l:
	if h-e <= 1 {
		goto s
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r&192 != 128 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	D = 160
	if base.B2i32(f == -32)&base.B2i32(uint32(r) < uint32(D))|base.B2i32(f == -19)&base.B2i32(uint32(D) <= uint32(r)) != 0 {
		goto c
	}
	if C&192 == 128 {
		goto r
	}
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	if uint32(h) <= uint32(e) {
		g = e
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if i != 237 {
		goto t
	}
	if !(v < -96) {
		g = e
		goto a
	}
g:
	w = b + 2
	if uint32(h) <= uint32(w) {
		goto u
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if P < -64 {
		goto v
	}
	B = w
w:
	l = B
	n = c
	goto b
x:
	if -65 < v {
		g = e
		goto a
	}
	goto g
t:
	if i != 224 {
		goto x
	}
	if v&-32 == -96 {
		goto g
	}
	g = e
	goto a
u:
	l = w
	n = c
	goto b
v:
	B = b + 3
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	if uint32(h) <= uint32(e) {
		g = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(base.B2i32(f == -16)&base.B2i32(143 < uint32(E))|base.B2i32(f == -12)&base.B2i32(uint32(E) < 144) == 0)&base.B2i32(2 < uint32((f+15)&255)) != 0 {
		g = e
		goto a
	}
	k = e
y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(h) <= uint32(k) {
		g = k
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if -65 < Q {
		g = k
		goto a
	}
	k = k + 1
	goto y
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	l = b + 3
	n = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	l = x
	n = q
	goto b
z:
	if uint32(l6) <= uint32(t) {
		u = j
		q = c
		goto d
	}
	m.StepsLeft = d - 1
	K = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, j-y+J, o+12)
	a = m.M
	d = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == 0 {
		u = K
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	u = K
	q = c + 4
	goto d
p:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if j <= R+(y-J) {
		goto z
	}
	goto q
A:
	m.StepsLeft = d
	return 0
}
func Fn8598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, p, q, r, s, t, u, v, w, f, d, x, n, o, y, z int32
	var A, B, g, j, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, e, h, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, i, k, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, c int32
	l = 0
	if uint32(l0) <= 127 {
		goto g
	}
	if uint32(l0) < 65536 {
		goto h
	}
	if uint32(l0) <= 1114111 {
		goto i
	}
	m.StepsLeft = b - 1
	v = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v >> 31
d:
	m.StepsLeft = b
	return -1
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch x - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	A = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 43, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	c = 0
b:
	m.StepsLeft = b
	return c
g:
	if base.B2i32(uint32(l0&95-65) < 26)|base.B2i32(uint32(l0-47) < 11)|(base.B2i32(l0 == 0)|base.B2i32(l0 == 45)) != 0 {
		f = 1
		d = l
		goto e
	}
	f = 0
	d = base.B2i32(l0 != 32) & base.B2i32(l0&123 != 9) & base.B2i32(l0 != 10) & base.B2i32(uint32(l0-42) < 4294967293) & base.B2i32(l0&125 != 44) & base.B2i32(l0 != 58) & base.B2i32(l0 != 63)
	goto e
h:
	f = l
	d = 1
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return t >> 31
	}
a:
	m.StepsLeft = b
	return 0
l:
	i = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12)&63)+uint32(_consts[128]))))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		c = i
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&63)+uint32(_consts[128]))))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		c = i
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k&63)+uint32(_consts[128]))))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, aM, aN)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		c = i
		goto b
	}
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
k:
	e = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&63)+uint32(_consts[128]))))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		c = e
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8)&63)+uint32(_consts[128]))))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		c = e
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>2)&63)+uint32(_consts[128]))))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		c = e
		goto b
	}
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h<<16&196608 | l0
	goto c
j:
	g = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&63)+uint32(_consts[128]))))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, C, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		c = g
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&63)+uint32(_consts[128]))))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, H, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = g
		goto b
	}
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&983040 | l0
	goto c
m:
	m.StepsLeft = b - 1
	y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto d
	}
	goto c
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j<<2&60)+uint32(_consts[128]))))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		c = g
		goto b
	}
	if f != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, 45, S)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		c = g
		goto b
	}
	goto r
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h<<4&48)+uint32(_consts[128]))))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		c = e
		goto b
	}
	if f != 0 {
		goto s
	}
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, 45, au)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		c = e
		goto b
	}
	goto t
n:
	if f != 0 {
		goto u
	}
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l0, aV)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, 45, aR)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		c = i
		goto b
	}
	goto f
	goto f
}
func Fn8608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, q, r, s, t, u, v, w, g, x, l, n, o, y, z int32
	var A, B, C, D, E, F, e, i, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, d, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, f, j, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, c int32
	k = 0
	if base.B2i32(l0 == k)|base.B2i32(l0 == 38)|base.B2i32(uint32(l0-32) < 95) != 0 {
		g = k
		goto d
	}
	if uint32(l0) < 65536 {
		g = 1
		goto d
	}
	if uint32(l0) <= 2097151 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v >> 31
e:
	m.StepsLeft = b
	return -1
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch x - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 38, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	c = 0
b:
	m.StepsLeft = b
	return c
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return t >> 31
	}
a:
	m.StepsLeft = b
	return 0
j:
	f = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>12)&63)+uint32(_consts[129]))))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		c = f
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&63)+uint32(_consts[129]))))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = f
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j&63)+uint32(_consts[129]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		c = f
		goto b
	}
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
i:
	d = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&63)+uint32(_consts[129]))))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 0 {
		c = d
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8)&63)+uint32(_consts[129]))))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		c = d
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>2)&63)+uint32(_consts[129]))))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, as, at)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		c = d
		goto b
	}
	if g == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h<<16&196608 | l0
	goto c
h:
	e = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&63)+uint32(_consts[129]))))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		c = e
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&63)+uint32(_consts[129]))))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		c = e
		goto b
	}
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i<<16&983040 | l0
	goto c
k:
	o = -1
	m.StepsLeft = b - 1
	y = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		c = o
		goto b
	}
	if l0 != 38 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 45, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto c
	}
	c = o
	goto b
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2&60)+uint32(_consts[129]))))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, R, S)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		c = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 45, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		c = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = e
		goto b
	}
	if l0 == 38 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 45, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = e
		goto b
	}
	goto p
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h<<4&48)+uint32(_consts[129]))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 0 {
		c = d
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, 45, aC)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 0 {
		c = d
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		c = d
		goto b
	}
	if l0 == 38 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, 45, aK)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 0 {
		c = d
		goto b
	}
	goto r
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, 45, a3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		c = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, a7)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 < 0 {
		c = f
		goto b
	}
	if l0 == 38 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
s:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 45, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd < 0 {
		c = f
		goto b
	}
	goto f
	goto f
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cI, S, cJ, bm, cK, bn, cL, cM, cN, cO, cP, g, o, f, bo, e int32
	var T, ax, bp, cQ, cR, z, ay, cS, cT, bq, br, d, h, c, K, A int32
	var l, U, cU, bs, V, az, W, cV, bt, X, aA, Y, cW, aB, Z, aC int32
	var aa, cX, bu, bv, p, q, L, bw, cY, ab, aD, cZ, bx, by, bz, bA int32
	var aE, bB, aF, B, C, ac, bC, c0, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var c1, i, D, n, ad, c2, bL, ae, aG, af, c3, bM, ag, aH, ah, c4 int32
	var aI, ai, aJ, aj, c5, bN, bO, r, s, N, bP, c6, ak, aK, c7, bQ int32
	var bR, bS, bT, aL, bU, aM, E, F, al, bV, c8, bW, bX, G, c9, aN int32
	var aO, aP, bY, bZ, b0, aQ, b1, aR, da, O, am, an, aS, db, b2, b3 int32
	var t, P, dc, dd, de, df, b4, j, dg, aT, b5, b6, dh, b7, aU, b8 int32
	var b9, ca, di, cb, dj, cc, aV, cd, ce, dk, u, dl, aW, aX, aY, cf int32
	var cg, ch, aZ, ci, a0, ao, dm, Q, ap, aq, cj, ck, cl, H, a1, a2 int32
	var a3, a4, dn, do, dp, dq, dr, ar, a5, as, a6, cm, ds, dt, I, a7 int32
	var du, dv, cn, co, a8, v, dw, a9, cp, cq, dx, cr, ba, cs, ct, cu int32
	var dy, cv, dz, cw, bb, cx, cy, dA, w, dB, bc, bd, be, cz, cA, cB int32
	var bf, cC, bg, at, dC, R, au, av, cD, cE, cF, J, bh, bi, bj, bk int32
	var dD, dE, dF, dG, dH, aw, x, y, dI, bl, k, cG, dJ, cH, dK int32
	cI = m.G0
	S = cI - 16
	m.G0 = S
	cJ = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 5 <= uint32(cJ-21) {
		goto w
	}
	g = l1
	o = l0
x:
	f = o + 16
	bo = *(*int32)(unsafe.Add(b, uint32(o)+12))
	e = f + bo
	if l3 < 0 {
		goto y
	}
	cR = *(*int32)(unsafe.Add(b, _consts[130]))
	z = f
	ay = l3
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < ay {
		goto A
	}
	if uint32(e) < uint32(z) {
		goto B
	}
	bq = z
C:
	br = bq
D:
	d = br
E:
	if d == 0 {
		goto F
	}
	h = -1
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if uint32(bo) < uint32(c) {
		k = h
		goto a
	}
	if l4 == 0 {
		goto G
	}
	j = g + 16
	if 0 <= l3 {
		goto H
	}
	m.StepsLeft = a - 1
	a5 = Fn8725(m, j, j+c-j)
	b = m.M
	a = m.StepsLeft
	if a5 < 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(b, _consts[130]))
	I = d
	a7 = a5
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < a7 {
		goto K
	}
	if uint32(e) < uint32(I) {
		goto L
	}
	cn = I
M:
	co = cn
N:
	a8 = co
O:
	if a8 != 0 {
		goto P
	}
	v = e
Q:
	switch c {
	case 0:
		y = v
		goto b
	case 1:
		goto R
	default:
	}
	ba = v - f
	cs = 0
	if cs < ba {
		goto S
	}
	ct = cs
T:
	if uint32(ct) < uint32(c) {
		k = h
		goto a
	}
	if base.B2i32(1023 < ba)&base.B2i32(3 <= uint32(c)) == 0 {
		goto U
	}
	at = 0
	dC = m.G0
	R = dC - 1024
	m.G0 = R
	if uint32(v-f) <= uint32(c-1) {
		aw = at
		goto f
	}
	au = at
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au == 1024 {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(au+R))) = c + 1
	au = au + 4
	goto V
w:
	bm = 0
	*(*int32)(unsafe.Add(b, uint32(S)+12)) = bm
	cK = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bn = S + 12
	m.StepsLeft = a - 1
	cL = Fn8667(m, l0+16, cK, l2, 11556944, bm, 4, bn)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	cO = Fn8667(m, l1+16, cN, l2, 11556944, 0, 4, bn)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP == 0 {
		g = cO
		o = cL
		goto x
	}
j:
	m.StepsLeft = a
	return 0
a:
	if l0 == o {
		goto k
	}
	cG = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if cG&64 != 0 {
		goto k
	}
	if cG&128 != 0 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto j
	}
k:
	if l1 == g {
		goto l
	}
	cH = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if cH&64 != 0 {
		goto l
	}
	if cH&128 != 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto j
	}
l:
	m.G0 = S + 16
	m.StepsLeft = a
	return k
o:
	d = 0
	goto E
y:
	T = e
	ax = l3
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= ax {
		br = T
		goto D
	}
	if uint32(T) <= uint32(f) {
		goto o
	}
	bp = T - 1
	cQ = int32(*(*int8)(unsafe.Add(b, uint32(bp))))
	T = bp
	ax = ax + base.B2i32(-65 < cQ)
	goto Z
A:
	if uint32(e) <= uint32(z) {
		goto o
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(cR+cS))))
	z = z + cT
	ay = ay - 1
	goto z
B:
	bq = e
	goto C
F:
	k = -16
	goto a
m:
	k = bl
	goto a
b:
	m.StepsLeft = a - 1
	dI = Fn8725(m, f, y-f)
	b = m.M
	a = m.StepsLeft
	bl = dI
	goto m
c:
	if x == 0 {
		k = h
		goto a
	}
	y = x
	goto b
G:
	K = g + 16
	switch c {
	case 0:
		y = d
		goto b
	case 1:
		goto aa
	default:
	}
	bG = e - d
	if uint32(bG) < uint32(c) {
		k = h
		goto a
	}
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(bG)) == 0 {
		goto ab
	}
	da = m.G0
	O = da - 1024
	m.G0 = O
	if uint32(e-d) <= uint32(c-1) {
		goto n
	}
	am = 0
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am == 1024 {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(am+O))) = c + 1
	am = am + 4
	goto ac
aa:
	A = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	l = e - d
	U = 0
	if base.B2i32(d&3 == U)|base.B2i32(l == U) == U {
		goto ae
	}
	p = d
	q = l
	L = base.B2i32(l != U)
g:
	if L == 0 {
		goto p
	}
	bw = A & 255
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(bw == cY)|base.B2i32(uint32(q) < 4) == 0 {
		goto af
	}
	bB = p
	aF = q
ag:
	if aF == 0 {
		goto p
	}
	B = bB
	C = aF
d:
	ac = B
	bC = C
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if A&255 == c0 {
		goto ai
	}
	bD = 1
	bE = bC - bD
	if bE != 0 {
		ac = ac + bD
		bC = bE
		goto ah
	}
p:
	bF = 0
aj:
	x = bF
	goto c
ae:
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cU == A&255 {
		goto ak
	}
	bs = 1
	V = l - bs
	az = 0
	W = d + bs
	if base.B2i32(W&3 == az)|base.B2i32(V == az) != 0 {
		p = W
		q = V
		L = base.B2i32(V != az)
		goto g
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if cV == A&255 {
		B = W
		C = V
		goto d
	}
	bt = 2
	X = l - bt
	aA = 0
	Y = d + bt
	if base.B2i32(Y&3 == aA)|base.B2i32(X == aA) != 0 {
		p = Y
		q = X
		L = base.B2i32(X != aA)
		goto g
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if cW == A&255 {
		B = Y
		C = X
		goto d
	}
	aB = 3
	Z = l - aB
	aC = 0
	aa = d + aB
	if base.B2i32(aa&aB == aC)|base.B2i32(Z == aC) != 0 {
		p = aa
		q = Z
		L = base.B2i32(Z != aC)
		goto g
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if cX == A&255 {
		B = aa
		C = Z
		goto d
	}
	bu = 4
	bv = l - bu
	p = d + bu
	q = bv
	L = base.B2i32(bv != 0)
	goto g
ak:
	B = d
	C = l
	goto d
af:
	ab = p
	aD = q
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(ab)))
	bx = cZ ^ bw*16843009
	by = -2139062144
	if (16843008-bx|bx)&by != by {
		B = ab
		C = aD
		goto d
	}
	bz = 4
	bA = ab + bz
	aE = aD - bz
	if 3 < uint32(aE) {
		ab = bA
		aD = aE
		goto al
	}
	bB = bA
	aF = aE
	goto ag
ai:
	bF = ac
	goto aj
ab:
	bH = c - 2
	bI = e - c
	bJ = 1
	bK = c - bJ
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(K+bK))))
	i = d
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bI) < uint32(i) {
		k = h
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	n = bI + bJ - i
	ad = 0
	if base.B2i32(i&3 == ad)|base.B2i32(n == ad) == ad {
		goto an
	}
	r = i
	s = n
	N = base.B2i32(n != ad)
h:
	if N == 0 {
		goto q
	}
	bP = D & 255
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(bP == c6)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	bU = r
	aM = s
ap:
	if aM == 0 {
		goto q
	}
	E = bU
	F = aM
e:
	al = E
	bV = F
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if D&255 == c8 {
		goto ar
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		al = al + bW
		bV = bX
		goto aq
	}
q:
	G = 0
as:
	if G == 0 {
		k = h
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(G+bK))))
	if c9 == c1 {
		goto at
	}
au:
	i = G + 1
	goto am
an:
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if c2 == D&255 {
		goto av
	}
	bL = 1
	ae = n - bL
	aG = 0
	af = i + bL
	if base.B2i32(af&3 == aG)|base.B2i32(ae == aG) != 0 {
		r = af
		s = ae
		N = base.B2i32(ae != aG)
		goto h
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if c3 == D&255 {
		E = af
		F = ae
		goto e
	}
	bM = 2
	ag = n - bM
	aH = 0
	ah = i + bM
	if base.B2i32(ah&3 == aH)|base.B2i32(ag == aH) != 0 {
		r = ah
		s = ag
		N = base.B2i32(ag != aH)
		goto h
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if c4 == D&255 {
		E = ah
		F = ag
		goto e
	}
	aI = 3
	ai = n - aI
	aJ = 0
	aj = i + aI
	if base.B2i32(aj&aI == aJ)|base.B2i32(ai == aJ) != 0 {
		r = aj
		s = ai
		N = base.B2i32(ai != aJ)
		goto h
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if c5 == D&255 {
		E = aj
		F = ai
		goto e
	}
	bN = 4
	bO = n - bN
	r = i + bN
	s = bO
	N = base.B2i32(bO != 0)
	goto h
av:
	E = i
	F = n
	goto e
ao:
	ak = r
	aK = s
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(ak)))
	bQ = c7 ^ bP*16843009
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		E = ak
		F = aK
		goto e
	}
	bS = 4
	bT = ak + bS
	aL = aK - bS
	if 3 < uint32(aL) {
		ak = bT
		aK = aL
		goto aw
	}
	bU = bT
	aM = aL
	goto ap
ar:
	G = al
	goto as
at:
	aN = 0
	if bH == aN {
		aR = aN
		goto r
	}
	aO = g + 17
	aP = G + 1
	bY = bH
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if bZ == b0 {
		goto ay
	}
	aR = bZ - b0
r:
	if aR == 0 {
		y = G
		goto b
	}
	goto au
ay:
	aQ = 1
	b1 = bY - aQ
	if b1 != 0 {
		aO = aO + aQ
		aP = aP + aQ
		bY = b1
		goto ax
	}
	aR = aN
	goto r
az:
	x = b4
	goto c
s:
	m.G0 = O + 1024
	goto az
n:
	b4 = 0
	goto s
ad:
	an = c
	aS = K
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if an != 0 {
		goto aB
	}
	b3 = e - c
	t = d
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b3) < uint32(t) {
		goto n
	}
	P = 0
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == P {
		b4 = t
		goto s
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(K+P))))
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(t+P))))
	if dc == dd {
		P = P + 1
		goto aD
	}
	if t == b3 {
		goto n
	}
	de = int32(*(*uint8)(unsafe.Add(b, uint32(t+c))))
	df = *(*int32)(unsafe.Add(b, uint32(O+de<<2)))
	t = t + df
	goto aC
aB:
	db = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	*(*int32)(unsafe.Add(b, uint32(O+db<<2))) = an
	b2 = 1
	an = an - b2
	aS = aS + b2
	goto aA
H:
	switch c {
	case 0:
		y = e
		goto b
	case 1:
		goto aE
	default:
	}
	aU = e - d
	b8 = 0
	if b8 < aU {
		goto aF
	}
	b9 = b8
aG:
	if uint32(b9) < uint32(c) {
		k = h
		goto a
	}
	if base.B2i32(2 < uint32(c))&base.B2i32(1024 <= aU) == 0 {
		goto aH
	}
	ao = 0
	dm = m.G0
	Q = dm - 1024
	m.G0 = Q
	if uint32(e-d) <= uint32(c-1) {
		ar = ao
		goto i
	}
	ap = ao
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ap == 1024 {
		goto aJ
	}
	*(*int32)(unsafe.Add(b, uint32(ap+Q))) = c + 1
	ap = ap + 4
	goto aI
aE:
	dg = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	aT = e - d
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aT == 0 {
		goto aL
	}
	b5 = aT - 1
	b6 = b5 + d
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if dh != dg&255 {
		aT = b5
		goto aK
	}
	b7 = b6
aM:
	x = b7
	goto c
aL:
	b7 = 0
	goto aM
aF:
	b9 = aU
	goto aG
aH:
	ca = c - 2
	di = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	cb = c - 1
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(j+cb))))
	cc = e - c
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = cc - d + 1
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aV == 0 {
		goto aP
	}
	cd = aV - 1
	ce = cd + d
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(ce))))
	if dk != di&255 {
		aV = cd
		goto aO
	}
	u = ce
aQ:
	if u == 0 {
		bl = h
		goto m
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(u+cb))))
	if dl == dj {
		goto aR
	}
aS:
	if uint32(d) <= uint32(u) {
		cc = u - 1
		goto aN
	}
	k = h
	goto a
aP:
	u = 0
	goto aQ
aR:
	aW = 0
	if ca == aW {
		a0 = aW
		goto t
	}
	aX = g + 17
	aY = u + 1
	cf = ca
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cg == ch {
		goto aU
	}
	a0 = cg - ch
t:
	if a0 == 0 {
		y = u
		goto b
	}
	goto aS
aU:
	aZ = 1
	ci = cf - aZ
	if ci != 0 {
		aX = aX + aZ
		aY = aY + aZ
		cf = ci
		goto aT
	}
	a0 = aW
	goto t
aV:
	x = ar
	goto c
i:
	m.G0 = Q + 1024
	goto aV
aJ:
	aq = c
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = aq - 1
	if !(cj < 0) {
		dr = int32(*(*uint8)(unsafe.Add(b, uint32(aq+(j-1)))))
		*(*int32)(unsafe.Add(b, uint32(Q+dr<<2))) = aq
		aq = cj
		goto aW
	}
	ck = e
	cl = c
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ck - cl
	if uint32(H) < uint32(d) {
		ar = ao
		goto i
	}
	a1 = c
	a2 = H
	a3 = j
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1 == 0 {
		goto aZ
	}
	a4 = 1
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	do = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if dn == do {
		a1 = a1 - a4
		a2 = a2 + a4
		a3 = a3 + a4
		goto aY
	}
	if d == H {
		ar = ao
		goto i
	}
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(H-1))))
	dq = *(*int32)(unsafe.Add(b, uint32(Q+dp<<2)))
	ck = H
	cl = dq
	goto aX
aZ:
	ar = H
	goto i
u:
	a8 = 0
	goto O
I:
	as = e
	a6 = a5
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= a6 {
		co = as
		goto N
	}
	if uint32(as) <= uint32(d) {
		goto u
	}
	cm = as - 1
	ds = int32(*(*int8)(unsafe.Add(b, uint32(cm))))
	as = cm
	a6 = a6 + base.B2i32(-65 < ds)
	goto a0
K:
	if uint32(e) <= uint32(I) {
		goto u
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(dt+du))))
	I = I + dv
	a7 = a7 - 1
	goto J
L:
	cn = e
	goto M
P:
	v = a8
	goto Q
R:
	dw = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	a9 = v - f
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a9 == 0 {
		goto a2
	}
	cp = a9 - 1
	cq = cp + f
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if dx != dw&255 {
		a9 = cp
		goto a1
	}
	cr = cq
a3:
	x = cr
	goto c
a2:
	cr = 0
	goto a3
S:
	ct = ba
	goto T
U:
	cu = c - 2
	dy = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	cv = c - 1
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(j+cv))))
	cw = v - c
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = cw - f + 1
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bb == 0 {
		goto a6
	}
	cx = bb - 1
	cy = cx + f
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(cy))))
	if dA != dy&255 {
		bb = cx
		goto a5
	}
	w = cy
a7:
	if w == 0 {
		bl = h
		goto m
	}
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(w+cv))))
	if dB == dz {
		goto a8
	}
a9:
	if uint32(f) <= uint32(w) {
		cw = w - 1
		goto a4
	}
	k = h
	goto a
a6:
	w = 0
	goto a7
a8:
	bc = 0
	if cu == bc {
		bg = bc
		goto v
	}
	bd = g + 17
	be = w + 1
	cz = cu
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	if cA == cB {
		goto bb
	}
	bg = cA - cB
v:
	if bg == 0 {
		y = w
		goto b
	}
	goto a9
bb:
	bf = 1
	cC = cz - bf
	if cC != 0 {
		bd = bd + bf
		be = be + bf
		cz = cC
		goto ba
	}
	bg = bc
	goto v
bc:
	x = aw
	goto c
f:
	m.G0 = R + 1024
	goto bc
W:
	av = c
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = av - 1
	if !(cD < 0) {
		dH = int32(*(*uint8)(unsafe.Add(b, uint32(av+(j-1)))))
		*(*int32)(unsafe.Add(b, uint32(R+dH<<2))) = av
		av = cD
		goto bd
	}
	cE = v
	cF = c
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = cE - cF
	if uint32(J) < uint32(f) {
		aw = at
		goto f
	}
	bh = c
	bi = J
	bj = j
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh == 0 {
		goto bg
	}
	bk = 1
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if dD == dE {
		bh = bh - bk
		bi = bi + bk
		bj = bj + bk
		goto bf
	}
	if f == J {
		aw = at
		goto f
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(J-1))))
	dG = *(*int32)(unsafe.Add(b, uint32(R+dF<<2)))
	cE = J
	cF = dG
	goto be
bg:
	aw = J
	goto f
X:
	m.StepsLeft = a - 1
	Fn10608(m, o)
	b = m.M
	a = m.StepsLeft
	goto k
Y:
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	goto l
}
func Fn8774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, ac, c, i, ad, s, ae, af, B, C, ag, D, d, ah, ai, E int32
	var F, aj, G, ak, t, j, al, k, l, n, o, am, H, an, ao, ap int32
	var aq, ar, as, at, I, J, K, L, au, av, aw, N, ax, u, v, ay int32
	var az, O, aA, w, p, aB, q, aC, P, Q, R, S, aD, aE, aF, aG int32
	var aH, aI, aJ, T, aK, x, aL, U, aM, aN, aO, V, aP, aQ, aR, y int32
	var W, aS, e, z, A, aT, aU, X, Y, aV, aW, aX, Z, aY, aa, f int32
	var g, aZ, ab, a0 int32
	var r, a1 int64
	h = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i) <= 2 {
		goto g
	}
	s = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ae == 6 {
		goto h
	}
	B = 1
	m.StepsLeft = a - 1
	C = Fn689(m, s, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto e
	}
	k = s
	l = 4
	n = B
	o = 9
c:
	m.StepsLeft = a - 1
	Fn672(m, o, n, 0, l, k)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	H = Fn8721(m, D, 1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	if j != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	as = Fn8715(m, t+16, ar, c+8, c+12, 0, 2)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto b
	}
	I = 1
k:
	J = l0 + 80
	K = i - 2
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch L {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	u = K
	v = J
	r = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	a1 = Fn8776(m, v)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = u - 1
	v = v + 16
	r = a1 + r
	goto n
g:
	m.StepsLeft = a - 1
	Fn671(m, 3, -1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		k = h
		l = h
		n = h
		o = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	d = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch ah - 6 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	E = 2
	m.StepsLeft = a - 1
	F = Fn689(m, d, E)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if F == 0 {
		goto r
	}
	G = F
s:
	t = G
	j = 0
t:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if al&8 == 0 {
		goto i
	}
	k = d
	l = 0
	n = i
	o = 10
	goto c
h:
	af = *(*int32)(unsafe.Add(b, uint32(s)))
	D = af
	goto e
q:
	ak = *(*int32)(unsafe.Add(b, uint32(d)))
	t = h
	j = ak
	goto t
r:
	k = d
	l = 26
	n = E
	o = 9
	goto c
p:
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	G = ai
	goto s
j:
	ao = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	ap = Fn8714(m, j, c+8, c+12, 2)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	I = base.B2i32(ao != j)
	goto k
f:
	m.StepsLeft = a - 1
	Fn4930(m, W)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = J
	z = 0
	A = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto v
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if aT == 10 {
		goto w
	}
	X = e
x:
	Y = 1
	m.StepsLeft = a - 1
	aV = Fn8777(m, z+3, X, y, H)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		e = e + 16
		z = z + Y
		A = A - Y
		goto u
	}
	aX = *(*int32)(unsafe.Add(b, _consts[1]))
	if aX == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	N = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(b, uint32(N)))
	y = ax
	W = N
	goto f
l:
	au = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4930(m, au)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8528882, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
d:
	goto A
o:
	if 1073741823 < uint64(r) {
		goto B
	}
	w = base.I32_wrap_i64(r)
	m.StepsLeft = a - 1
	p = Fn4986(m, w, 4)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4986(m, w, 4)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	P = i - 1
	Q = l0 - -64
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = P - 1
	if R == 0 {
		goto D
	}
	S = Q + 16
	m.StepsLeft = a - 1
	aD = Fn8775(m, S, p, q, c+4)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		P = R
		Q = S
		goto C
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4930(m, aF)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, q)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[1]))
	if aJ != 0 {
		goto d
	}
	T = 0
	m.StepsLeft = a - 1
	Fn10345(m, T, 2, 8452058, T)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
B:
	ay = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4930(m, ay)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn10345(m, O, 2, 8445673, O)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
D:
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aL = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	m.StepsLeft = a - 1
	U = Fn8752(m, p, q, w, x, L, aL, I)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, q)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if U != 0 {
		y = U
		W = x
		goto f
	}
	V = 0
	m.StepsLeft = a - 1
	Fn10345(m, V, 2, 8528671, V)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, x)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
v:
	aa = *(*int32)(unsafe.Add(b, uint32(y)+4))
	m.StepsLeft = a - 1
	f = Fn10596(m, aa)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4978(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	ab = g + 16
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	a0 = 0
	*(*uint8)(unsafe.Add(b, uint32(f+ab))) = uint8(a0)
	goto b
w:
	aU = *(*int32)(unsafe.Add(b, uint32(e)))
	X = aU + 8
	goto x
y:
	Z = 0
	m.StepsLeft = a - 1
	Fn10345(m, Z, 2, 8452058, Z)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
E:
	base.MemoryCopy(m, ab, aa, f)
	goto F
}
func Fn9079(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, d, v, P, Q, R, w, S, T, r, e, U, h int32
	var V, W, X, Y, s, Z, aa, t, ab, f, ac, ad, l, n, x, i int32
	var j, ae, y, af, g, ag, ah, z, ai, aj, A, ak, al, am, B, C int32
	var D, E, an, o, ao, ap, p, aq, ar, k, as, at, au, u, av, aw int32
	var ax, F, q, ay, az, G, aA, aB, aC, H, aD, I, aE, aF, aG, J int32
	var aH, K, aI, aJ int32
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = d - 4168
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(P) {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		r = w
		goto e
	}
	m.StepsLeft = b - 1
	S = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = S
e:
	m.StepsLeft = b - 1
	e = Fn4533(m, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn9047(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	s = 6
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Z = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	Fn8813(m, Z, 8553999, 8, e, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = d - 4152
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab != 0 {
		goto k
	}
l:
	B = d - 4148
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 1 {
		goto m
	}
	F = C
n:
	if F == 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Q = Fn4381(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		s = 6
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	s = 262
	goto f
k:
	m.StepsLeft = b - 1
	f = Fn9027(m, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		g = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(x) <= uint32(n) {
		g = l
		goto b
	}
	i = x + (n ^ -1)
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	y = j + 16
	if i != 0 {
		goto s
	}
t:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	Fn8813(m, al, 8554063, 8, e, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	z = 262
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if f == 0 {
		goto c
	}
	goto u
r:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	g = ad
	goto b
s:
	base.MemoryCopy(m, y, l+n+17, i)
	goto t
v:
	z = 6
	goto w
m:
	D = 2
	E = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if E == 0 {
		p = D
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if an != 9406272 {
		p = D
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-4160)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ao&64 != 0 {
		p = 6
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	p = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aq = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	Fn8813(m, aq, 8608299, 4, e, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4124)))
	if k != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	u = 6
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	av = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn8813(m, av, 8554008, 11, e, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	F = ax
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if as&64 != 0 {
		u = 6
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
	u = 262
	goto g
o:
	q = *(*int32)(unsafe.Add(a, uint32(d-4116)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ay&64 != 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	G = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aA = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn8813(m, aA, 8564919, 8, e, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d-4060))))
	H = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aD&64 != 0 {
		goto A
	}
	I = 262
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	aE = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn8813(m, aE, 8469383, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d-4059))))
	J = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aH&64 != 0 {
		goto C
	}
	K = 262
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	aI = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Fn8813(m, aI, 8543927, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto p
y:
	G = 6
	goto z
A:
	I = 6
	goto B
C:
	K = 6
	goto D
}
func Fn9174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, J, K, L, N, e, O, P, h, Q, R, v, l, S int32
	var T, U, V, W, X, w, i, n, o, j, Y, p, Z, q, x, aa int32
	var ab, ac, y, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, z, A int32
	var an, B, C, ao, f, ap, aq, ar, as, at, au, D, av, E, F, aw int32
	var ax, ay, az, aA, aB, G, aC, g, aD, k, s, aE, aF, aG, d, aH int32
	var aI, aJ, H, t, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_ = aZ
	I = m.G0
	c = I - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 76
	m.StepsLeft = b - 1
	K = Fn709(m, J, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if N == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	m.StepsLeft = b - 1
	O = Fn1887(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if R != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h + 2
	v = c - -64
	m.StepsLeft = b - 1
	l = Fn1893(m, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	U = Fn1894(m, l, c+68, e+T, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W != 4 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = X - 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w < 0 {
		goto b
	}
	i = u + -64
	n = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < n {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aH != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aI != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aJ != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 3
	H = c - -64
	m.StepsLeft = b - 1
	t = Fn1893(m, H)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aM = Fn1894(m, t, c+68, e+aL, H)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aO != 7 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn717(m, u, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1888(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1888(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW - aX
	aY = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	aZ = Fn527(m, aY, 0, 8447704, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
g:
	o = c - -64
	m.StepsLeft = b - 1
	j = Fn1893(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if base.B2i32(base.B2i32(q == 67)|base.B2i32(q == 114) == 0)&base.B2i32(q != 79) != 0 {
		goto b
	}
	x = c + 68
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	ab = Fn1894(m, j, x, e+aa, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ad == 44 {
		goto h
	}
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ah != 8 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aj = Fn9151(m, c+56, i, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto j
	}
	r = c + 56
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if z != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	B = Fn4575(m, i, an)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	C = B
l:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	f = ao
m:
	m.StepsLeft = b - 1
	Fn9153(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	D = c + 40
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if av != 0 {
		goto p
	}
	E = 0
q:
	m.StepsLeft = b - 1
	F = Fn9149(m, i, au, E)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if F != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4647(m, D)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay == 0 {
		goto b
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1888(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	G = c + 40
	aC = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = aC + 32
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4647(m, G)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = n - 1
	goto f
d:
	m.StepsLeft = b - 1
	Fn4647(m, c+40)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	af = Fn1894(m, c+40, x, e+ae, o)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4647(m, c+40)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != 0 {
		goto s
	}
	goto b
e:
	f = 0
	goto m
k:
	m.StepsLeft = b - 1
	A = Fn4503(m, i, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		C = A
		goto l
	}
	goto e
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aq != 0 {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	m.StepsLeft = b - 1
	Fn1892(m, c - -64, c+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto o
v:
	m.StepsLeft = b - 1
	Fn1892(m, c - -64, f+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
p:
	E = D
	goto q
u:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	k = g + 8
	s = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(s < aD) {
		aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
		g = aF
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == aE {
		goto y
	}
z:
	k = k + 4
	s = s + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 8
	goto z
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, ap, b, aq, J, K, ar, L, A, as, at, au, N, s, t, i int32
	var O, av, aw, ax, d, f, ay, P, Q, R, az, S, T, aA, aB, U int32
	var aC, V, aD, u, v, w, aE, W, X, p, B, aF, aG, aH, aI, aJ int32
	var Y, Z, x, aa, ab, ac, aK, ad, ae, aL, o, g, h, aM, aN, af int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, l, aW, C, y, aX, aY, aZ, a0 int32
	var D, ag, ah, j, a1, a2, a3, q, n, a4, E, ai, F, aj, a5, a6 int32
	var G, ak, a7, al, a8, a9, ba, bb, bc, bd, be, am, an, bf, bg, bh int32
	var bi, bj, bk, bl, e, H, bm, ao, bn, bo, k int32
	var r, I, bp, bq, br, bs, bt int64
	_, _, _, _, _, _ = aE, aO, aU, a6, bc, bf
	z = 0
	ap = m.G0
	b = ap - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	if l2 != 0 {
		goto m
	}
	J = z
n:
	K = l0 + 16
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = 0
	m.StepsLeft = c - 1
	A = Fn9375(m, K, ar, L, L, l5)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	if A == 0 {
		k = z
		goto d
	}
	m.StepsLeft = c - 1
	at = Fn9377(m, b+60, l0, l1, l2, l3, l4, l5, 1)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		k = z
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		k = N
		goto d
	}
	s = b + 124
	t = b + 120
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	switch O - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
g:
	d = i
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 91 {
		goto q
	}
	if uint32(f) <= 236 {
		goto r
	}
	if uint32(f) <= 240 {
		goto s
	}
	if uint32(f) < 244 {
		goto t
	}
	S = 7
	T = 8470250
	if f != 244 {
		g = S
		h = T
		goto b
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= aA {
		g = S
		h = T
		goto b
	}
i:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= aK {
		goto c
	}
	ad = 2
u:
	ae = ad + d
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	if -64 <= aL {
		goto c
	}
	o = ae + 1
f:
	d = o + 1
	goto e
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	J = base.B2i32(aq == 47)
	goto n
a:
	m.StepsLeft = c
	return 0
d:
	m.G0 = b + 144
	m.StepsLeft = c
	return k
v:
	if 2 <= uint32(g) {
		goto w
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+237)))
	if aQ&1 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	aR = Fn9380(m, b+52)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != -1 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	m.StepsLeft = c - 1
	aU = Fn4445(m, l5, 4096, 8559120, b+32)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = 0
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = h
	goto v
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aw != 46 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ax != 46 {
		goto g
	}
	g = 3
	h = 8566752
	goto b
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av != 46 {
		goto g
	}
	g = 4
	h = 8566724
	goto b
x:
	g = 7
	h = 8470250
	goto b
c:
	goto x
h:
	ad = 1
	goto u
y:
	Y = 4
	Z = 8566724
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if x == 0 {
		g = Y
		h = Z
		goto b
	}
	if uint32(x) < 46 {
		d = p
		goto e
	}
	if x != 46 {
		goto z
	}
	aa = 3
	ab = 8566752
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ac == 47 {
		g = aa
		h = ab
		goto b
	}
	if ac != 0 {
		d = p
		goto e
	}
	g = aa
	h = ab
	goto b
t:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aJ {
		goto c
	}
	goto i
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((aI+112)&255) {
		goto c
	}
	goto i
B:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= aH {
		goto c
	}
	goto h
k:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aG {
		goto c
	}
	goto h
C:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aF {
		goto c
	}
	o = d + 1
	goto f
D:
	p = d + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(B) < 46 {
		d = p
		goto e
	}
	if B == 46 {
		goto y
	}
	if 48 <= uint32(B) {
		d = p
		goto e
	}
	g = 2
	h = 8519996
	goto b
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aB == 47 {
		goto F
	}
	u = i
	v = O
G:
	w = 1
	aE = base.B2i32(d+w+(u^-1) == v)
	if d+w+(u^-1) == v {
		goto H
	}
	W = 7
I:
	if d+w+(u^-1) == v {
		goto J
	}
	X = 8470250
K:
	g = W
	h = X
	goto b
q:
	if uint32(f) <= 41 {
		goto L
	}
	if uint32(f) <= 47 {
		goto M
	}
	if f != 63 {
		o = d
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ay == 47 {
		goto N
	}
	Q = i
O:
	*(*int32)(unsafe.Add(a, uint32(t))) = d + 1 + (Q ^ -1)
	R = 0
	g = R
	h = R
	goto b
L:
	if uint32(f) <= 12 {
		goto P
	}
	if uint32(f) < 26 {
		goto c
	}
	o = d
	goto f
P:
	if f == 0 {
		goto E
	}
	goto c
M:
	if f == 47 {
		goto D
	}
	if f != 42 {
		o = d
		goto f
	}
	g = 6
	h = 8475931
	goto b
N:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	Q = P
	goto O
r:
	if uint32(f) <= 193 {
		goto Q
	}
	if uint32(f) < 224 {
		goto C
	}
	if f != 224 {
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if az&224 != 160 {
		goto c
	}
	goto h
Q:
	if f == 92 {
		goto R
	}
	if base.I32_extend8_s(f) < 0 {
		goto c
	}
	o = d
	goto f
R:
	g = 5
	h = 8519985
	goto b
s:
	switch f - 237 {
	case 0:
		goto B
	default:
		goto k
	case 3:
		goto A
	}
F:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = i + U
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	V = aC - U
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	u = aD
	v = V
	goto G
H:
	W = w
	goto I
J:
	X = 0
	goto K
z:
	if 48 <= uint32(x) {
		d = p
		goto e
	}
	g = Y
	h = Z
	goto b
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	af = 0
	m.StepsLeft = c - 1
	aO = Fn4445(m, l5, af, 8455842, b)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = af
	goto d
j:
	m.StepsLeft = c - 1
	l = Fn4953(m)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(C)
	m.StepsLeft = c - 1
	y = Fn3022(m, C)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if y == 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if base.B2i32(D != 0)&J != 0 {
		goto T
	}
	ah = D
U:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.StepsLeft = c - 1
	Fn9387(m, j, a1, ah)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.StepsLeft = c - 1
	n = Fn4978(m, q&-8+24)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	E = n + 16
	if q != 0 {
		goto V
	}
W:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(q+E))) = uint8(ai)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+236)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	m.StepsLeft = c - 1
	aj = Fn4536(m, j+36, n, b+128)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if aj != 0 {
		goto X
	}
	m.StepsLeft = c - 1
	bc = Fn3120(m, y, 3)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + am
	an = 0
	m.StepsLeft = c - 1
	bf = Fn4445(m, l5, an, 8709846, b+am)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	Fn4930(m, bh)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4930(m, n)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	k = an
	goto d
S:
	m.StepsLeft = c - 1
	aY = Fn4987(m, 8555487)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aY
	m.StepsLeft = c - 1
	Fn4930(m, l)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	k = 0
	goto d
T:
	ag = D - 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = ag
	goto U
V:
	base.MemoryCopy(m, E, a3, q)
	goto W
l:
	*(*int32)(unsafe.Add(a, uint32(aj))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l6
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = n
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bs
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bm
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = I
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y
	*(*uint16)(unsafe.Add(a, uint32(e)+106)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = H
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(e)+105)) = uint8(bn)
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+97)) = bt
	bo = *(*int32)(unsafe.Add(a, uint32(j)+176))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = bo + ao
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = I
	k = l
	goto d
Y:
	m.StepsLeft = c - 1
	bk = Fn4961(m)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = bk
	goto l
X:
	a6 = base.B2i32(l4 == 2)
	if l4 == 2 {
		goto Z
	}
	G = 438
aa:
	if l4 == 2 {
		goto ab
	}
	ak = 48
ac:
	a7 = F << 25 >> 31 & ak
	if l4 == 2 {
		goto ad
	}
	al = 3
ae:
	a8 = F&64 | (F<<2&128 | al)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if a9&128 == 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	ba = Fn4928(m, 112)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	goto l
Z:
	G = 511
	goto aa
ab:
	ak = 53
	goto ac
ad:
	al = 11
	goto ae
}
func Fn9496(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, U, V, q, W, X, r, Y, Z, s, aa, ab, k, t int32
	var l, n, u, v, w, o, x, y, ac, ad, ae, z, d, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, A, ap, aq, ar, B, C, D, as, at int32
	var au, av, aw, ax, ay, E, az, F, e, aA, aB, p, G, H, aC, aD int32
	var aE, h, aF, aG, I, aH, aI, aJ, J, aK, i, aL, aM, K, aN, aO int32
	var aP, L, aQ, aR, aS, N, O, aT, aU, f, g, aV, P, j, aW, aX int32
	var Q, aY, R, aZ, a0 int32
	_, _, _, _, _, _ = aa, ad, ai, as, aw, aD
	S = m.G0
	c = S - 128
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 124
	m.StepsLeft = b - 1
	U = Fn709(m, T, 8480821, c+80)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	r = q - X
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+124))
	t = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 7 <= uint32(t) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	ac = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	ad = Fn527(m, ac, 0, 8690426, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	Z = *(*int32)(unsafe.Add(a, _consts[140]))
	s = 0
	m.StepsLeft = b - 1
	aa = Fn527(m, Z, s, 8567953, s)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
	m.StepsLeft = b - 1
	d = Fn9564(m, k, t, c+92, 2, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	al = Fn9537(m, d+16, ak, 0, 8, c+112, c+120)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+112))
	E = *(*int32)(unsafe.Add(a, uint32(c)+92))
	az = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = 1
	m.StepsLeft = b - 1
	e = Fn9378(m, ay, E+16, az, F, c+120, F)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aL&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	L = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if aR&288 == 0 {
		goto n
	}
o:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	P = g + 16
	if f != 0 {
		goto p
	}
q:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	aW = *(*int32)(unsafe.Add(a, _consts[133]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+188))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = c + 96
	m.StepsLeft = b - 1
	Fn3205(m, aX, Q, aY, j, 1, R, j, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, R)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
h:
	l = k
	n = 8682340
	u = 7
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v == w {
		goto s
	}
	y = v - w
t:
	if y == 0 {
		goto j
	}
	goto i
s:
	o = 1
	x = u - o
	if x != 0 {
		l = l + o
		n = n + o
		u = x
		goto r
	}
	y = 0
	goto t
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, 0, 8690426, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4930(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[139]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+124))
	D = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if D != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	m.StepsLeft = b - 1
	aw = Fn527(m, B, 0, 8704778, c+32)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	m.StepsLeft = b - 1
	as = Fn527(m, B, 0, 8460330, c+48)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4930(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
m:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if p != 0 {
		goto v
	}
	G = 8762000
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	if p != 0 {
		goto x
	}
	H = 8762000
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	aC = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	aD = Fn527(m, aC, 0, 8454572, c - -64)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF&64 != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	G = 8723887
	goto w
x:
	H = p
	goto y
n:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+80))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aS + N
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(O)+176))
	*(*int32)(unsafe.Add(a, uint32(O)+176)) = aT + N
	goto o
p:
	base.MemoryCopy(m, P, aU, f)
	goto q
}
func Fn9977(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, ac, j, h, ad, z, p, q, A, r, B, C, D int32
	var E, ae, af, ag, F, ah, G, ai, aj, ak, s, al, am, e, an, ao int32
	var H, ap, aq, ar, as, at, au, I, av, J, aw, f, o, t, K, u int32
	var ax, v, ay, az, L, aA, N, O, P, Q, aB, aC, aD, R, aE, w int32
	var x, aF, d, g, aG, aH, aI, k, aJ, aK, i, aL, S, T, U, V int32
	var aM, aN, y, aO, l, aP, W, n, aQ, aR, X, aS, aT, Y, aU int32
	_, _ = af, ay
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	ab = Fn709(m, aa, 8631358, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h == 0 {
		goto d
	}
	if 257 <= uint32(h) {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(z-257) < 4294967040 {
		goto g
	}
	p = z
	q = j + 16
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if p == A {
		D = A
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = 255
	if base.B2i32(base.B2i32(uint32((r&223-65)&B) < 26)|base.B2i32(uint32((r-48)&B) < 10) == 0)&base.B2i32(r&254 != 44) != 0 {
		goto g
	}
	C = 1
	p = p - C
	q = q + C
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if aj != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[142]))
	if ak != 2 {
		goto i
	}
	s = -3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[143]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+28))
	m.StepsLeft = b - 1
	e = m.T0[am].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[143]))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if H == 0 {
		f = e
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if ap == 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 12724756, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		f = e
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	I = au - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	s = s + 1
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	m.StepsLeft = b - 1
	Fn679(m, 1, 8438802, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	if D == -1 {
		goto u
	}
	m.StepsLeft = b - 1
	af = Fn5011(m, c+32, h, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = h
	goto d
h:
	goto t
g:
	D = -1
	goto h
u:
	E = 0
	m.StepsLeft = b - 1
	Fn10345(m, E, 2, 8578134, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 16
	base.MemoryCopy(m, F+ah+G, j+G, h)
	goto w
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if n != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT != 0 {
		goto b
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn10345(m, Y, 2, 8645576, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t != 0 {
		goto z
	}
	v = o
A:
	m.StepsLeft = b - 1
	ay = Fn5011(m, c+32, v, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = v
	O = L
	P = aA
B:
	if o != 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = N
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aC&64 != 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if w != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	l = aO
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aP&64 != 0 {
		goto F
	}
	W = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
i:
	m.StepsLeft = b - 1
	J = Fn9940(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if J == 0 {
		goto e
	}
	f = J
	goto c
r:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if aq == 0 {
		f = e
		goto c
	}
	goto s
z:
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = K + o
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(u) < uint32(ax) {
		N = u
		O = t
		P = K
		goto B
	}
	v = u
	goto A
C:
	Q = 16
	base.MemoryCopy(m, O+P+Q, f+Q, o)
	goto D
E:
	x = 0
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+aF)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == x {
		l = x
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aG) <= uint32(g) {
		goto H
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	k = Fn4983(m, d, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aK & -513
	y = k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	l = y
	goto f
H:
	l = d
	goto f
l:
	m.StepsLeft = b - 1
	i = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(S) {
		goto I
	}
	T = S
J:
	U = T + 1
	if U != 0 {
		goto K
	}
L:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aM&64 != 0 {
		y = i
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aN - 1
	y = i
	goto m
I:
	T = g
	goto J
K:
	V = 16
	base.MemoryCopy(m, i+V, d+V, U)
	goto L
F:
	W = 6
	goto G
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aQ&64 != 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	X = aR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto y
}
func Fn10236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, K, L, N, O, P, p, Q, R, S, l, T, U int32
	var V, W, X, Y, Z, q, j, c, aa, ab, r, ac, s, ad, ae, t int32
	var af, e, ag, ah, ai, f, g, u, v, aj, ak, al, am, w, n, an int32
	var ao, ap, x, y, aq, ar, as, at, au, z, A, B, av, o, aw, ax int32
	var h, C, k, i, D, E, F, ay, G, az int32
	_, _, _, _, _ = R, T, V, X, Z
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	m.StepsLeft = b - 1
	J = Fn709(m, I, 8718453, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = P - 16
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q != 0 {
		goto h
	}
	G = 0
	m.StepsLeft = b - 1
	Fn4470(m, G, 8529571, G)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
h:
	R = 12717888
	S = *(*int32)(unsafe.Add(a, _consts[146]))
	l = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = l
	T = 12717876
	U = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = l
	V = 12717892
	W = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = l
	X = 12717896
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = 0
	Z = 12717884
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab != 0 {
		goto g
	}
b:
	E = -1
i:
	*(*int32)(unsafe.Add(a, _consts[146])) = S
	*(*int32)(unsafe.Add(a, _consts[147])) = U
	*(*int32)(unsafe.Add(a, _consts[148])) = W
	*(*int32)(unsafe.Add(a, _consts[149])) = Y
	*(*int32)(unsafe.Add(a, _consts[150])) = q
	if q == 0 {
		goto j
	}
k:
	if E == 0 {
		goto l
	}
	F = 0
	m.StepsLeft = b - 1
	Fn10345(m, F, 2, 8438164, F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if r != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if s != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if t != 0 {
		goto q
	}
r:
	if j != 0 {
		goto s
	}
t:
	E = 0
	goto i
m:
	m.StepsLeft = b - 1
	Fn5921(m, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ad == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	goto p
u:
	m.StepsLeft = b - 1
	Fn5815(m, s)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
q:
	m.StepsLeft = b - 1
	Fn5809(m, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	goto r
s:
	if j != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	B = Fn5891(m, z, A, A+4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = B
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
		goto b
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if o != 0 {
		goto y
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aw == 0 {
		goto A
	}
B:
	h = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2971
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	C = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if C == 0 {
		goto d
	}
	k = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 2971
	i = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2971
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	D = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if D != 0 {
		k = D
		goto C
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto t
w:
	m.StepsLeft = b - 1
	e = Fn5813(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ah == 0 {
		goto D
	}
E:
	f = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 2971
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if g == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2971
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	u = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if u != 0 {
		f = u
		goto F
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if v != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	ak = Fn5833(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ak
	m.StepsLeft = b - 1
	Fn5814(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn5881(m, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	if n == 0 {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	y = Fn5891(m, n, x, x+4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = y
	if y != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn5809(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn5815(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	goto b
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ai == 0 {
		goto e
	}
	goto E
G:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if e != 0 {
		goto J
	}
K:
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = v
	goto K
I:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn5809(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(o)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 2978
	goto z
A:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ax == 0 {
		goto d
	}
	goto B
j:
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn10259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, z, n, i, o, A, B, j, C, e, D, p, E, F, q int32
	var G, H, I, d, r, J, s, K, t, L, N, f, O, g, P, u int32
	var Q, v, R, c, S, T, U, V, W, X, Y, Z, k, w, x, aa int32
	var y int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = base.B2i32(z == l)
e:
	if n != 0 {
		goto f
	}
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = B
i:
	if j == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = C
k:
	if e != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5322(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = i
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = base.B2i32(aa == x)
o:
	if y == 0 {
		i = k
		goto g
	}
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
d:
	n = -1
	goto e
f:
	m.StepsLeft = b
	return 0
h:
	j = 0
	goto i
j:
	e = 0
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	p = Fn5022(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	q = Fn5022(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5322(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = -1
	m.StepsLeft = b - 1
	r = Fn10265(m, l0, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r < 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn10266(m, l0, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s < 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
q:
	if f == 0 {
		c = d
		goto b
	}
	if f == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = O
s:
	if g == 0 {
		c = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P != 2 {
		c = d
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn5260(m, Q, u, l0+28)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v < 0 {
		c = d
		goto b
	}
	c = r + s + v
b:
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c < 0 {
		goto t
	}
	k = c + i
	goto m
a:
	m.StepsLeft = b
	return 0
p:
	f = 0
	goto q
r:
	g = 0
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5318(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
n:
	y = -1
	goto o
}
func Fn10266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, r, s, d, t, f, u, v, j, w, k, x, y, z, g int32
	var c, l, n, o, p, q, A, B, C, e int32
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		e = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	d = s
e:
	if d == 0 {
		c = l1
		goto c
	}
	if d == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = t
g:
	if f == 0 {
		c = l1
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch u - 1 {
	case 0, 2:
		goto h
	case 1:
		goto i
	default:
		c = l1
	}
c:
	if c == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	l = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	n = 0
	if n < l {
		goto k
	}
	o = n
l:
	p = o
m:
	m.StepsLeft = a - 1
	q = Fn10268(m, l0, c, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l1 == c {
		e = q
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = q
b:
	m.StepsLeft = a
	return e
d:
	d = 0
	goto e
f:
	f = 0
	goto g
h:
	if l1 != 0 {
		goto n
	}
	g = 0
o:
	if g == 0 {
		e = 0
		goto b
	}
	c = g
	goto c
i:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto p
	}
q:
	k = 3
r:
	m.StepsLeft = a - 1
	Fn5259(m, v, l1, -1, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
p:
	w = *(*int32)(unsafe.Add(b, uint32(j)+60))
	if w != 0 {
		k = 1
		goto r
	}
	goto q
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	y = Fn5258(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto o
j:
	p = 0
	goto m
k:
	o = l
	goto l
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, f, d, y, z, n, o, A, e, B, C, p, D, E, k int32
	var F, l, G, c, H, I, q, J, K, L, N, O, P, Q, R, g int32
	var h, S, r, T, s, i, t, U, V, u, W, v, w int32
	_, _ = y, B
	j = 0
	x = m.G0
	f = x - 32
	m.G0 = f
	if l0 == j {
		goto f
	}
	n = 0
	if n <= l2 {
		goto g
	}
	o = n
h:
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
k:
	if k == 0 {
		t = j
		goto d
	}
	if k == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = F
m:
	G = m.G0
	c = G - 16
	m.G0 = c
	if l == 0 {
		i = j
		goto c
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch I - 1 {
	case 0:
		goto n
	default:
		i = j
	case 3:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12, 14:
		goto s
	}
c:
	m.G0 = c + 16
	if 0 <= i {
		t = i
		goto d
	}
e:
	w = -1
t:
	m.G0 = f + 32
	m.StepsLeft = b
	return w
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U != 0 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn5260(m, V, l2, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if u < 0 {
		goto w
	}
	v = u + t
x:
	w = v
	goto t
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8760859
	d = 0
	m.StepsLeft = b - 1
	y = Fn5494(m, d, d, d, d, d, 25, 1, 3, d, d, d, d, d, 8461360, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return 0
g:
	o = l1
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8760544
	e = 0
	m.StepsLeft = b - 1
	B = Fn5494(m, e, e, e, A, e, 25, 1, 3, e, e, e, e, e, 8461360, f+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
j:
	k = 0
	goto k
l:
	l = 0
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn5291(m, S, c+13)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if r < 0 {
		goto y
	}
	s = g + r
z:
	i = s
	goto c
s:
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	g = 0
	h = 14
	goto a
r:
	P = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
	g = 0
	h = 12
	goto a
q:
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(O)
	g = 0
	h = 10
	goto a
p:
	N = 23328
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(N)
	g = 0
	h = 8
	goto a
o:
	L = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
	g = 0
	h = 5
	goto a
n:
	m.StepsLeft = b - 1
	q = Fn10259(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if q < 0 {
		i = -1
		goto c
	}
	K = 62
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(K)
	g = q
	h = 3
	goto a
y:
	s = -1
	goto z
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto v
w:
	v = -1
	goto x
}
func Fn10554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn5043(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
