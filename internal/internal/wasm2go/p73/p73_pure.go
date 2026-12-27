package p73

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p67"
	"unsafe"
)

func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, d, D, E, e, F, G, H, I, J, j, K, L, N, k int32
	var l, O, n, P, Q, R, S, T, U, V, o, g, W, X, p, q int32
	var f, h, Y, r, Z, aa, ab, ac, s, t, c, ad, i, ae, af, u int32
	var v, ag, w, x, ah, ai, y, z, aj, A, ak int32
	var al int64
	_, _, _ = I, R, U
	m.StepsLeft = b - 1
	B = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	d = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, B, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	e = E - 16
	m.G0 = e
	if l2 != 0 {
		goto f
	}
	o = 104
g:
	g = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	p = X<<(uint(g)%32)&8 ^ 24
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	f = W + p*(q-g)
	h = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		s = g
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Y != 0 {
		goto i
	}
j:
	f = f + (0 - p)
	h = h - 1
	goto h
a:
	m.StepsLeft = b
	return
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if F != 6 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if H&64 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn4787(m, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 2 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L+j)))
	k = N + 12
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto l
	}
	n = 262
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 4 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	U = Fn4574(m, l, T, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	o = 128
	goto g
d:
	k = l0 + 312
	goto k
l:
	n = 6
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	R = Fn4585(m, l, Q, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 11
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4964(m, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	i = 64
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1028
	*(*int64)(unsafe.Add(a, uint32(c))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af&i != 0 {
		goto q
	}
	u = 262
r:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = u
	if ae&64 != 0 {
		goto s
	}
	v = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	if l2 != 0 {
		goto u
	}
	w = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	x = Fn788(m, l0, d, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 64
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ai | y
	m.G0 = e + 16
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&y != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	if z&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	goto p
x:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	s = ac + 1
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if Z&64 != 0 {
		goto x
	}
	goto j
q:
	u = 6
	goto r
s:
	v = 6
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ag
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = al
	w = c + 104
	goto v
w:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn973(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var aU, S, f, x, aV, T, U, aW, V, y, aX, aY, aZ, a0, a1, W int64
	var g, z, a2, X, Y, a3, Z, A, a4, a5, a6, a7, a8, aa, h, B int64
	var a9, ab, ac, ba, ad, C, bb, bc, bd, be, bf, ae, i, D, bg, af int64
	var ag, bh, ah, E, bi, bj, bk, bl, ai, q, F, bm, aj, ak, bn, al int64
	var G, bo, bp, bq, br, am, bs, bt, an, H, ao, ap, j, bu, bv, aq int64
	var bw, I, ar, bx, by, as, at, au, av, aw, ax, bz, ay, az, bA, bB int64
	var r, aA, aB, aC, aD, s, J, bC, aE, aF, bD, aG, K, bE, bF, bG int64
	var bH, k, bI, bJ, bK, t, l, L, N, bL, aH, bM, bN, aI, n, O int64
	var aJ, aK, aL, u, P, bO, aM, aN, bP, aO, Q, bQ, bR, bS, bT int64
	var o, v, p, d, e, w, b, aP, R, aQ, bU, aR, aS, aT int32
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aU != -9999999 {
		goto f
	}
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a1 == -9999999 {
		goto a
	}
	W = 0
	g = 60
	p = l0 + 40
	d = l0 + 32
	z = *(*int64)(unsafe.Add(a, uint32(p)))
	if z < W {
		goto h
	}
	A = z
i:
	if g <= A {
		goto j
	}
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a8 == -9999999 {
		goto a
	}
	aa = 0
	h = 60
	e = l0 + 24
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	if B < aa {
		goto l
	}
	C = B
m:
	if h <= C {
		goto n
	}
o:
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if bf == -9999999 {
		goto a
	}
	ae = 0
	i = 24
	w = l0 + 16
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if D < ae {
		goto p
	}
	E = D
q:
	if i <= E {
		goto r
	}
a:
	ai = 1
	q = 12
	b = l0 + 8
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if F < ai {
		goto s
	}
	G = F
t:
	if 13 <= G {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	if am != 1970 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	if bs != 1 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	an = bt - 1
	H = an + 719468
	if H < 0 {
		goto w
	}
	ao = H
x:
	ap = base.I64_div_s(ao, int64(146097))
	j = ap*-146097 + H
	bu = base.I64_div_u_s(j, int64(36524))
	bv = base.I64_div_u_s(j, int64(146096))
	aq = 1460
	bw = base.I64_div_u_s(j, aq)
	I = bu + j - (bv + bw)
	ar = base.I64_div_u_s(I, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar + ap*400
	bx = base.I64_div_u_s(I, aq)
	by = base.I64_div_u_s(I, int64(36500))
	as = j - bx + by + ar*-365
	at = 5
	au = 2
	av = as*at + au
	aw = 153
	ax = base.I64_div_u_s(av, aw)
	bz = base.I64_div_u_s(ax*aw+au, at)
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = as - bz + 1
	if uint64(av) < 1530 {
		goto y
	}
	ay = -9
z:
	az = ay + ax
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + base.I64_extend_i32_u(base.B2i32(az < 3))
	m.StepsLeft = c
	return
f:
	S = 0
	f = 1000000
	o = l0 + 48
	v = l0 + 40
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x < S {
		goto A
	}
	y = x
B:
	if f <= y {
		goto C
	}
D:
	goto g
A:
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	T = -1
	U = base.I64_div_s(S+(x^T), f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aV + (U ^ T)
	aW = *(*int64)(unsafe.Add(a, uint32(o)))
	V = aW + (U+1)*f
	*(*int64)(unsafe.Add(a, uint32(o))) = V
	y = V
	goto B
C:
	aX = *(*int64)(unsafe.Add(a, uint32(v)))
	aY = base.I64_div_u_s(y, f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(o)))
	a0 = base.I64_rem_s(aZ, f)
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	goto D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	X = -1
	Y = base.I64_div_s(W+(z^X), g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a2 + (Y ^ X)
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	Z = a3 + (Y+1)*g
	*(*int64)(unsafe.Add(a, uint32(p))) = Z
	A = Z
	goto i
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	a5 = base.I64_div_u_s(A, g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a4 + a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)))
	a7 = base.I64_rem_s(a6, g)
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	goto k
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = -1
	ac = base.I64_div_s(aa+(B^ab), h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a9 + (ac ^ ab)
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = ba + (ac+1)*h
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	C = ad
	goto m
n:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	bc = base.I64_div_u_s(C, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = bb + bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	be = base.I64_rem_s(bd, h)
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	goto o
p:
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	af = -1
	ag = base.I64_div_s(ae+(D^af), i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bg + (ag ^ af)
	bh = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = bh + (ag+1)*i
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	E = ah
	goto q
r:
	bi = *(*int64)(unsafe.Add(a, uint32(w)))
	bj = base.I64_div_u_s(E, i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bi + bj
	bk = *(*int64)(unsafe.Add(a, uint32(e)))
	bl = base.I64_rem_s(bk, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	goto a
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	aj = -1
	ak = base.I64_div_s(ai+(F^aj), q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm + (ak ^ aj)
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	al = bn + (ak+1)*q
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	G = al
	goto t
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	bp = base.I64_div_u_s(G, q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	br = base.I64_rem_s(bq, q)
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	goto v
c:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = bB
	aA = am
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(r-146097) <= 18446744073709259422 {
		goto F
	}
G:
	aD = 1
	s = 12
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	if J < aD {
		goto H
	}
	K = J
I:
	if 13 <= K {
		goto J
	}
K:
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(k&3 == 0) == 0 {
		R = 9423968
		goto d
	}
	bI = base.I64_rem_s(k, int64(100))
	if base.B2i32(bI == 0) == 0 {
		R = 9423904
		goto d
	}
	bJ = base.I64_rem_s(k, int64(400))
	if bJ == 0 {
		goto L
	}
	aP = 9423968
M:
	R = aP
d:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = bK
	aQ = 1
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l <= 0 {
		goto e
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l - L
	bU = base.B2i32(l == L)
	if l == L {
		goto O
	}
	aR = base.I32_wrap_i64(l) - 1
P:
	N = k - base.I64_extend_i32_u(bU)
	if N&3 == 0 {
		goto Q
	}
R:
	aS = 9423968
S:
	bN = int64(*(*int32)(unsafe.Add(a, uint32(aR<<2+aS))))
	aI = t + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	t = aI
	aQ = 0
	goto N
w:
	ao = an + 573372
	goto x
y:
	ay = 3
	goto z
T:
	aL = 1
	u = 12
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	if P < aL {
		goto U
	}
	Q = P
V:
	if 13 <= Q {
		goto W
	}
X:
	m.StepsLeft = c
	return
F:
	aB = 146097
	aC = base.I64_div_s(r, aB)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r - aC*aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA + aC*400
	goto G
H:
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = -1
	aF = base.I64_div_s(aD+(J^aE), s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC + (aF ^ aE)
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = bD + (aF+1)*s
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	K = aG
	goto I
J:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	bF = base.I64_div_u_s(K, s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE + bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	bH = base.I64_rem_s(bG, s)
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	goto K
L:
	aP = 9423904
	goto M
Y:
	n = t
	aT = aQ
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if 12 < O {
		goto b
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(R+base.I32_wrap_i64(O)<<2))))
	if n <= aJ {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O + 1
	aK = n - aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	n = aK
	aT = 0
	goto Z
e:
	goto Y
O:
	aR = 12
	goto P
Q:
	bL = base.I64_rem_s(N, int64(400))
	aH = 0
	bM = base.I64_rem_s(N, int64(100))
	if base.B2i32(bL == aH)|base.B2i32(bM != aH) != 0 {
		aS = 9423904
		goto S
	}
	goto R
aa:
	if aT == 0 {
		r = n
		aA = k
		goto E
	}
	goto T
b:
	goto aa
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = -1
	aN = base.I64_div_s(aL+(P^aM), u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO + (aN ^ aM)
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	aO = bP + (aN+1)*u
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Q = aO
	goto V
W:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bR = base.I64_div_u_s(Q, u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ + bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	bT = base.I64_rem_s(bS, u)
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	goto X
}
func Fn1032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, K, g, L, N, k, l, O, n, h, P, Q, o, p, R int32
	var q, i, r, s, t, S, T, d, u, e, U, V, W, X, v, c int32
	var Y, Z, w, aa, x, ab, ac, y, ad, ae, z, af, ag, ah, A, ai int32
	var B, C, D, E, F, G, H, I, J, aj int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto k
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, g, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = k
		goto d
	}
	n = l
m:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, h, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p == 0 {
		B = h
		C = o
		goto d
	}
	q = p
o:
	if j == 2 {
		d = f
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	d = T
b:
	u = 16
	m.StepsLeft = b - 1
	e = Fn1030(m, n+u, q+u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8520781, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn673(m, J, I, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		G = f
		H = f
		I = f
		J = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	G = D
	H = F
	I = E
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	n = N
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q
	goto o
p:
	if r == 1 {
		d = f
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn690(m, i, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	D = i
	E = s
	F = 5
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 15649 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag == 15932 {
		goto h
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25966 {
		goto e
	}
h:
	if e != 0 {
		goto u
	}
	A = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto w
	}
	z = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
y:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ab != 15678 {
		goto z
	}
A:
	if e == -1 {
		goto B
	}
	y = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
i:
	if e == 1 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
F:
	c = d + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Y != 15676 {
		goto G
	}
H:
	if e == 1 {
		goto I
	}
	w = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
j:
	if e == -1 {
		goto K
	}
	v = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if X != 29804 {
		goto F
	}
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch W - 60 {
	case 0:
		goto j
	case 1:
		goto c
	case 2:
		goto i
	default:
		goto e
	}
K:
	v = 3
	goto L
M:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa != 29799 {
		goto y
	}
	goto i
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 25964 {
		goto M
	}
	goto H
I:
	w = 2
	goto J
D:
	x = 3
	goto E
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad == 15677 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29029 {
		goto t
	}
	goto c
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 25959 {
		goto N
	}
	goto A
B:
	y = 2
	goto C
w:
	z = 2
	goto x
u:
	A = 3
	goto v
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, b, d, F, g, s, k, t, G, l, H, u, I, n, o int32
	var v, e, h, w, J, p, K, x, q, L, y, N, f, z, O, P int32
	var i, A, Q, R, B, S, T, C, j int32
	var D int64
	r = 0
	E = m.G0
	b = E - 4112
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn18585(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if uint32(d-4095) <= 4294963201 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 47 {
		goto g
	}
	o = 1
	v = d + o
	if v == 0 {
		e = d
		h = o
		goto a
	}
	base.MemoryCopy(m, b+16, l1, v)
	e = d
	h = o
a:
	if l2 == 2 {
		p = 0
		goto c
	}
	w = 0
	if e == w {
		p = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+15))))
	p = base.B2i32(J == 47)
c:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K != 0 {
		goto h
	}
	D = -1
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	x = 0
	m.StepsLeft = c - 1
	q = Fn1423(m, b+16, h, e, b+12, b, l2, x, x)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if q == -1 {
		goto j
	}
	y = 0
	if h|base.B2i32(q != y) == y {
		goto k
	}
	f = q
l:
	if base.B2i32(f == 0)|(p^1) != 0 {
		i = f
		goto e
	}
	z = b + 16 + f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	if O == 47 {
		i = f
		goto e
	}
	if 4094 < uint32(f) {
		j = -1
		goto b
	}
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	i = f + 1
e:
	A = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	B = Fn5015(m, R, i+1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = T + 1
	if C != 0 {
		goto m
	}
n:
	j = 0
b:
	m.G0 = b + 4112
	m.StepsLeft = c
	return j
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	j = 1
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto o
	}
	k = 1
	t = d + g
	if uint32(t+k) <= 4094 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 37
	j = k
	goto b
o:
	s = d + 1
	if s != 0 {
		goto q
	}
r:
	e = d
	h = r
	goto a
q:
	base.MemoryCopy(m, b+16, l1, s)
	goto r
p:
	if g != 0 {
		goto s
	}
t:
	l = b + 16 + g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if H == 47 {
		goto u
	}
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	n = d + 1
	if n != 0 {
		goto v
	}
w:
	e = n + g
	h = k
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b+16, G, g)
	goto t
u:
	u = d + 1
	if u != 0 {
		goto x
	}
y:
	e = t
	h = k
	goto a
x:
	base.MemoryCopy(m, l, l1, u)
	goto y
v:
	base.MemoryCopy(m, l+1, l1, n)
	goto w
h:
	D = 0
	goto i
d:
	m.StepsLeft = c
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	j = 1
	goto b
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	f = 1
	goto l
m:
	base.MemoryCopy(m, B, A, C)
	goto n
}
func Fn1594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, p, K, q, L, r, j, N, O, s, t, P, u, v, w int32
	var x, Q, d, R, S, k, y, g, T, l, U, f, V, W, c, X int32
	var z, Y, Z, n, A, B, h, C, D, E, aa, ab, ac, ad, F, G int32
	var H, i, ae, I, af, o, ag, ah int32
	J = m.G0
	e = J - 32
	m.G0 = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn690(m, j, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	u = s
	v = j
	w = 9
	x = 4
j:
	m.StepsLeft = b - 1
	Fn673(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto k
	}
	k = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = base.B2i32(uint32(k+y) <= uint32(g))
	if uint32(k+y) <= uint32(g) {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((l-123)&255) < 181)|base.B2i32(uint32(l-58) < 7) != 0 {
		goto d
	}
	if 5 < uint32(l-91) {
		g = g + 1
		goto l
	}
d:
	if T == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if V != 48 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	m.StepsLeft = b - 1
	Fn680(m, 1, 8684021, e+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	q = 1
	m.StepsLeft = b - 1
	Fn672(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
	goto c
k:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8476023, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn5014(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = c + 16
	if f != 0 {
		goto n
	}
o:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + n
	B = A + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h == 48 {
		goto q
	}
	if base.B2i32(h != 97)&base.B2i32(h != 65) != 0 {
		goto r
	}
	C = h + 25
s:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = n - 1
	if D != 0 {
		n = D
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 1 {
		G = E
		goto f
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn680(m, 1, 8684021, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, z, d+16, f)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	H = G - 1
	m.StepsLeft = b - 1
	i = Fn5014(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = af - 1
	if o != 0 {
		goto t
	}
u:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(I+o))) = uint8(ag)
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
r:
	ac = h - 1
	*(*uint8)(unsafe.Add(a, uint32(A+15))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad != 48 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= 1 {
		goto g
	}
	G = F
	goto f
q:
	C = 57
	goto s
t:
	base.MemoryCopy(m, I, c+17, o)
	goto u
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, D, bk, ac, bl, bm, bn, aB, bo, E, aC, bp, bq, F, h int32
	var G, br, ad, bs, bt, bu, aD, bv, aE, bw, bx, ae, w, aF, x, g int32
	var e, d, p, H, by, I, af, J, bz, K, ag, L, bA, aG, N, ah int32
	var O, bB, aH, j, k, y, aI, bC, P, ai, bD, aJ, aK, aL, aM, aj int32
	var aN, ak, q, r, Q, aO, bE, aP, aQ, aR, al, aS, aT, aU, aV, bF int32
	var f, s, i, R, bG, aW, S, am, T, bH, aX, U, an, V, bI, ao int32
	var W, ap, X, bJ, aY, aZ, l, n, z, a0, bK, Y, aq, bL, a1, a2 int32
	var a3, a4, ar, a5, as, t, u, Z, a6, bM, a7, a8, v, bN, at, au int32
	var av, a9, ba, bb, aw, bc, ax, bO, A, aa, ab, ay, bP, bd, be, o int32
	var B, bQ, bR, bS, bT, bf, C, bg, az, bh, bi, bU, aA, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		F = l1
		h = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ac&65280 != 0 {
		goto p
	}
	aB = ac
q:
	if aB&255 == 6 {
		goto r
	}
	E = c + 16
	m.StepsLeft = b - 1
	aC = Fn703(m, E, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aC != 0 {
		F = E
		h = aC
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = E
	bi = l2
s:
	m.StepsLeft = b - 1
	Fn4682(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = bi
t:
	if aA == c {
		goto u
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		ae = l2
		w = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ad&65280 != 0 {
		goto v
	}
	aD = ad
w:
	if aD&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn703(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE != 0 {
		ae = c
		w = aE
		goto h
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = c
y:
	if F != c+16 {
		aA = az
		goto t
	}
	bh = F
	bi = az
	goto s
p:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aB = bn
	goto q
r:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aF = 16
	x = w + aF
	g = h + aF
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		C = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto B
v:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aD = bu
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = c
	w = bv
	goto h
b:
	if C != 0 {
		goto D
	}
	bg = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	az = ae
	goto y
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto F
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto l
	}
	aI = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aI == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto G
	}
	aN = j
	ak = k
H:
	if ak == 0 {
		goto l
	}
	q = aN
	r = ak
c:
	Q = q
	aO = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto J
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
l:
	aR = 0
K:
	C = aR
	goto b
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto L
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto c
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto c
	}
	aG = 3
	N = e - aG
	ah = 0
	O = h + 19
	if base.B2i32(O&aG == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto c
	}
	aH = e - 4
	j = h + 20
	k = aH
	y = base.B2i32(aH != 0)
	goto e
L:
	q = g
	r = e
	goto c
G:
	P = j
	ai = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = bD ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		q = P
		r = ai
		goto c
	}
	aL = 4
	aM = P + aL
	aj = ai - aL
	if 3 < uint32(aj) {
		P = aM
		ai = aj
		goto M
	}
	aN = aM
	ak = aj
	goto H
J:
	aR = Q
	goto K
i:
	C = 0
	goto b
A:
	aS = d - 2
	aT = al - d
	aU = 1
	aV = d - aU
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aV))))
	f = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(f) {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aT + aU - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto O
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto m
	}
	a0 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a0 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto P
	}
	a5 = l
	as = n
Q:
	if as == 0 {
		goto m
	}
	t = a5
	u = as
d:
	Z = t
	a6 = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Z = Z + a7
		a6 = a8
		goto R
	}
m:
	v = 0
T:
	if v == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aV))))
	if bN == bF {
		goto U
	}
V:
	f = v + 1
	goto N
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto W
	}
	aW = 1
	S = i - aW
	am = 0
	T = f + aW
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto d
	}
	aX = 2
	U = i - aX
	an = 0
	V = f + aX
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto d
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto d
	}
	aY = 4
	aZ = i - aY
	l = f + aY
	n = aZ
	z = base.B2i32(aZ != 0)
	goto f
W:
	t = f
	u = i
	goto d
P:
	Y = l
	aq = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = bL ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		t = Y
		u = aq
		goto d
	}
	a3 = 4
	a4 = Y + a3
	ar = aq - a3
	if 3 < uint32(ar) {
		Y = a4
		aq = ar
		goto X
	}
	a5 = a4
	as = ar
	goto Q
S:
	v = Z
	goto T
U:
	at = 0
	if aS == at {
		ax = at
		goto n
	}
	au = w + 17
	av = v + 1
	a9 = aS
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ba == bb {
		goto Z
	}
	ax = ba - bb
n:
	if ax == 0 {
		C = v
		goto b
	}
	goto V
Z:
	aw = 1
	bc = a9 - aw
	if bc != 0 {
		au = au + aw
		av = av + aw
		a9 = bc
		goto Y
	}
	ax = at
	goto n
aa:
	C = bf
	goto b
o:
	m.G0 = A + 1024
	goto aa
j:
	bf = 0
	goto o
C:
	ab = d
	ay = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ac
	}
	be = al - d
	o = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(o) {
		goto j
	}
	B = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bf = o
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ae
	}
	if o == be {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ad
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	bd = 1
	ab = ab - bd
	ay = ay + bd
	goto ab
D:
	bg = 3
	goto E
u:
	m.StepsLeft = b - 1
	Fn4682(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, at, bb, d, W, e, t, bc, au, u, X, v, bd, av, w, Y int32
	var x, be, Z, y, aa, z, bf, aw, ax, g, h, q, ay, bg, A, ab int32
	var bh, az, aA, aB, aC, ac, aD, ad, l, n, B, aE, bi, aF, aG, ae int32
	var aH, aI, bj, aJ, C, af, bk, bl, i, aK, bm, bn, bo, aL, aM, D int32
	var bp, bq, aN, ag, br, E, aO, aP, aQ, ah, bs, F, G, r, aR, bt int32
	var ai, c, H, aS, f, I, bu, aT, J, aj, K, bv, aU, L, ak, N int32
	var bw, al, O, am, P, bx, aV, aW, j, k, s, aX, by, Q, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, R, a3, bA, a4, a5, S, aq int32
	var a6, a7, a8, a9, ba, T, U, ar, as, bB int32
	V = 0
	if l4 != 0 {
		goto l
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[4]))))
	C = aI
	af = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = af
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[4]))))
	C = C + 1
	af = af + base.B2i32(bl == aJ)
	goto m
e:
	if i == 0 {
		goto n
	}
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn5014(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	E = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = aO
	aP = 16
	aQ = E + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	H = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = F - c
	I = 0
	if base.B2i32(c&3 == I)|base.B2i32(f == I) == I {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != I)
c:
	if s == 0 {
		goto g
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto g
	}
	o = a2
	p = ap
a:
	R = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		R = R + a4
		a3 = a5
		goto x
	}
g:
	S = 0
z:
	if S != 0 {
		goto A
	}
	T = c
	U = H
B:
	if uint32(F) <= uint32(T) {
		as = U
		goto h
	}
	ar = F - T
	if ar != 0 {
		goto C
	}
D:
	as = ar + U
h:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return E
l:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto i
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ad = h
H:
	if ad == 0 {
		goto i
	}
	l = aD
	n = ad
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
i:
	ae = 0
K:
	if ae == 0 {
		i = W
		aK = V
		goto e
	}
	aH = 1
	d = ae + aH
	W = W + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	X = 0
	v = d + au
	if base.B2i32(v&3 == X)|base.B2i32(u == X) != 0 {
		g = v
		h = u
		q = base.B2i32(u != X)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	Y = 0
	x = d + av
	if base.B2i32(x&3 == Y)|base.B2i32(w == Y) != 0 {
		g = x
		h = w
		q = base.B2i32(w != Y)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Z = 3
	y = e - Z
	aa = 0
	z = d + Z
	if base.B2i32(z&Z == aa)|base.B2i32(y == aa) != 0 {
		g = z
		h = y
		q = base.B2i32(y != aa)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	ab = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = ab
		goto b
	}
	aB = 4
	aC = A + aB
	ac = ab - aB
	if 3 < uint32(ac) {
		A = aC
		ab = ac
		goto M
	}
	aD = aC
	ad = ac
	goto H
J:
	ae = B
	goto K
j:
	m.StepsLeft = a
	return l0
n:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto j
o:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto p
q:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	D = Fn5028(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	E = D
	aO = aM + aL*i
	goto r
f:
	m.StepsLeft = a
	return 0
N:
	m.StepsLeft = a
	return 0
s:
	G = ah
	r = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= uint32(G) {
		as = r
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[4]))))
	if bt == aK {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
k:
	G = G + 1
	r = r + ai
	goto O
P:
	if l3 == 0 {
		ai = l3
		goto k
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto k
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto Q
	}
	aT = 1
	J = f - aT
	aj = 0
	K = c + aT
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		j = K
		k = J
		s = base.B2i32(J != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv == l1&255 {
		o = K
		p = J
		goto a
	}
	aU = 2
	L = f - aU
	ak = 0
	N = c + aU
	if base.B2i32(N&3 == ak)|base.B2i32(L == ak) != 0 {
		j = N
		k = L
		s = base.B2i32(L != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bw == l1&255 {
		o = N
		p = L
		goto a
	}
	al = 3
	O = f - al
	am = 0
	P = c + al
	if base.B2i32(P&al == am)|base.B2i32(O == am) != 0 {
		j = P
		k = O
		s = base.B2i32(O != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bx == l1&255 {
		o = P
		p = O
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
Q:
	o = c
	p = f
	goto a
v:
	Q = j
	an = k
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(Q)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = Q
		p = an
		goto a
	}
	a0 = 4
	a1 = Q + a0
	ao = an - a0
	if 3 < uint32(ao) {
		Q = a1
		an = ao
		goto R
	}
	a2 = a1
	ap = ao
	goto w
y:
	S = R
	goto z
A:
	aq = S - c
	if aq != 0 {
		goto S
	}
T:
	a6 = H + aq
	if l3 != 0 {
		goto U
	}
V:
	a7 = 1
	a8 = S + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		H = a9
		aS = ba
		goto t
	}
	T = a8
	U = a9
	goto B
S:
	base.MemoryCopy(m, H, c, aq)
	goto T
U:
	base.MemoryCopy(m, a6, l2, l3)
	goto V
C:
	base.MemoryCopy(m, U, T, ar)
	goto D
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, g, N, r, O, P, Q, w, R, h, x, S, T, i, j int32
	var k, U, s, V, W, X, y, Y, l, z, Z, aa, d, n, o, ab int32
	var t, ac, ad, ae, A, af, B, ag, ah, p, q, ai, aj, C, D, E int32
	var F, G, ak, al, H, e, f, I, J, K, am, u, v, an, ao int32
	L = m.G0
	b = L - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		i = l1
		j = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	if r&65280 != 0 {
		goto g
	}
	w = r
h:
	if w&255 == 6 {
		goto i
	}
	h = b + 32
	m.StepsLeft = c - 1
	x = Fn703(m, h, 1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = h
		j = x
		goto b
	}
	m.StepsLeft = c - 1
	Fn678(m, 1, 4, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = h
	J = l2
	K = l3
j:
	m.StepsLeft = c - 1
	Fn4682(m, I)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = J
	v = K
k:
	if b+16 == u {
		goto l
	}
m:
	if v == b {
		goto n
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 6 {
		d = l2
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if s&65280 != 0 {
		goto o
	}
	y = s
p:
	if y&255 == 6 {
		goto q
	}
	l = b + 16
	m.StepsLeft = c - 1
	z = Fn703(m, l, 2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		d = l
		n = z
		goto c
	}
	m.StepsLeft = c - 1
	Fn678(m, 2, 4, l)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = l
	f = l3
d:
	if i != b+32 {
		u = e
		v = f
		goto k
	}
	I = i
	J = e
	K = f
	goto j
g:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	w = Q
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = b + 32
	j = R
	goto b
a:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ab == 6 {
		p = l3
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if t&65280 != 0 {
		goto r
	}
	A = t
s:
	if A&255 == 6 {
		goto t
	}
	m.StepsLeft = c - 1
	B = Fn703(m, b, 3)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		goto e
	}
	m.StepsLeft = c - 1
	Fn678(m, 3, 4, b)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	f = b
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	y = X
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	n = Y
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ai == 0 {
		goto u
	}
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(D) < uint32(E) {
		goto v
	}
	F = E
w:
	m.StepsLeft = c - 1
	G = Fn1634(m, j, n+C, q+C, F)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&64 != 0 {
		goto x
	}
	H = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	e = d
	f = p
	goto d
r:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = ae
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	p = b
	q = af
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	e = d
	f = p
	goto d
v:
	F = D
	goto w
x:
	H = 6
	goto y
l:
	m.StepsLeft = c - 1
	Fn4682(m, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn4682(m, v)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, j, d, u, q, v, n, k, b, f, w, x, o, y, z, A int32
	var B, C, D, E, r, p, F, G, H, e, I, g, J, K, i, L int32
	var N, h, O, s, P, Q, l int32
	t = m.G0
	j = t - 256
	m.G0 = j
	m.StepsLeft = c - 1
	d = Fn5017(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1572(m, l2, l3, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	i = Fn5019(m, d, 1, g, 24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N & -513
	l = i
c:
	m.G0 = j + 256
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if w != 0 {
		goto h
	}
	o = b
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	e = o + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch f - 7 {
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
		goto q
	default:
	}
	r = 7
	p = 48
	F = f&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(F)
	G = int32(uint32(f)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	H = int32(uint32(f)>>3)&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	e = b + 4
	goto a
h:
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if uint32((f-127)&255) <= 160 {
		goto j
	}
	o = b + 1
	goto i
p:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
l:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
o:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
k:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
q:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
m:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
n:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn5014(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, s)
	goto s
}
func Fn1877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, n, H, o, I, p, q, J, r, s, t, u, K, e, L int32
	var v, N, O, P, d, h, w, x, Q, i, j, y, z, R, S, T int32
	var U, V, A, B, W, C, f, X, Y, Z, aa, k, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, g, ap, aq int32
	var ar, as, l, at int32
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto h
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
j:
	m.StepsLeft = b - 1
	Fn673(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	w = d + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch x - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4708(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto p
	}
	F = d
	g = D
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8561999
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8509839, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	o = 1
	m.StepsLeft = b - 1
	Fn672(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = 0
		r = p
		s = n
		t = 0
		u = p
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, z, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto v
	}
	C = d
	f = A
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	k = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8561999
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8509839, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = j + i
	if base.B2i32(i < 0) == base.B2i32(y < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4708(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = W
	goto w
x:
	k = 8599186
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4708(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4708(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	g = ao
	goto q
r:
	l = 8599186
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
}
func Fn1878(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, k, H, l, I, n, o, J, p, q, r, s, K, e, L int32
	var N, O, P, d, h, t, u, Q, v, w, x, y, R, S, T, U int32
	var V, z, A, W, B, f, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, C, D, ao, E, g, ap, aq, ar int32
	var as, j, at int32
	var F int64
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto h
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	p = 6
	q = o
	r = 9
	s = 1
j:
	m.StepsLeft = b - 1
	Fn673(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	t = d + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch u - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4713(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto p
	}
	E = d
	g = C
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	j = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8570938
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8509839, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	l = 1
	m.StepsLeft = b - 1
	Fn672(m, l, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, y, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto v
	}
	B = d
	f = z
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	i = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8570938
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8509839, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(v) * base.I64_extend_i32_s(w)
	x = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) == x>>31 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(v), base.F64_convert_i32_s(w))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4713(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	f = W
	goto w
x:
	i = 8599186
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4713(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4713(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	g = ao
	goto q
r:
	j = 8599186
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = ar + 16
	goto f
}
func Fn2145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, i, Z, aa, r, s, ab, t, ac, ad, j, ae, af, ag, ah int32
	var u, v, w, x, k, ai, y, aj, ak, z, d, l, e, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, f int32
	var X, n, o, aw, q, p, ax, ay, g int32
	h = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Z = Fn3161(m, l0, i+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		g = h
		goto b
	}
	if l1 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ab
h:
	m.StepsLeft = b - 1
	ac = Fn3174(m, l0, t-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn4987(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn3161(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 == u)))))
	x = (v | w<<8) * 12
	m.StepsLeft = b - 1
	k = Fn5015(m, j, x+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x + 4
	m.StepsLeft = b - 1
	aj = Fn3161(m, l0, k+2, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == y {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 16711935
	t = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	goto h
i:
	m.StepsLeft = b - 1
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = h
	goto b
j:
	z = 0
	d = z
	l = h
	e = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != w*3072+v*12 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(e == q) != 0 {
		g = q
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn5022(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	g = p
	goto b
l:
	c = l + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch an<<8 | ao - 1 {
	case 0, 5:
		goto u
	default:
		n = d
		o = e
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	d = n
	l = l + 12
	e = o
	goto k
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = am | al<<8
	switch X - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		n = d
		o = e
		goto d
	}
y:
	T = c + 10
	if l1 != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
A:
	f = W
	goto c
w:
	P = c + 10
	if l1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
C:
	f = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	f = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	f = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	goto C
z:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	goto A
f:
	n = d
	o = f
	goto d
e:
	n = f
	o = e
	goto d
}
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn2154(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn2154(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn2153(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, v, w, x, y, c, k, e, f, z, A, l, B, C, D int32
	var E, F, G, H, I, J, g, n, o, d, p, K, L, N, h, q int32
	var O, P, Q, R, S, T, i, r, s, U, V, t, W, X int32
	var Y, Z, aa, ab, ac, ad int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u - 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, S, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = l1
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	m.StepsLeft = b
	return k
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return w
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto m
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aa
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, I, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l1
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	m.StepsLeft = b
	return k
m:
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l1 == z {
		goto s
	}
	l = f
t:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = A
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, F, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = H
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, W, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = h
	if h == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = V
	goto e
h:
	d = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		d = p
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h != 0 {
		t = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2381(m, P, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = R
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	goto l
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d := m.M
	var h, f, i, j, k, l, n, o, c, g, a, b, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _ = j, A
	h = m.G0
	f = h - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(d, _consts[6]))
	m.StepsLeft = e - 1
	j = Fn719(m, f+16, i)
	d = m.M
	e = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, _consts[6]))
	n = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn796(m, l, n, 8419494, 7, l2)
	d = m.M
	e = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	default:
		a = 8611277
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	p = *(*int32)(unsafe.Add(d, _consts[7]))
	m.StepsLeft = e - 1
	q = Fn270(m, p, a)
	d = m.M
	e = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(f))) = q
	s = *(*int32)(unsafe.Add(d, _consts[6]))
	t = *(*int32)(unsafe.Add(d, uint32(f)+16))
	u = *(*int32)(unsafe.Add(d, _consts[8]))
	v = *(*int32)(unsafe.Add(d, uint32(u)+20))
	m.StepsLeft = e - 1
	Fn789(m, s, t, v, f)
	d = m.M
	e = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(d, _consts[6]))
	y = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn793(m, x, y, 8658485, 7, b)
	d = m.M
	e = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = e - 1
	A = Fn4586(m, l0, f+16)
	d = m.M
	e = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = f + 32
		m.StepsLeft = e
		return b
	}
c:
	m.StepsLeft = e
	return 0
b:
	a = g
	b = 0
	goto a
E:
	g = 8421941
	goto b
D:
	g = 8528701
	goto b
C:
	a = 8718562
	b = c
	goto a
B:
	a = 8685281
	b = c
	goto a
A:
	a = 8624256
	b = c
	goto a
z:
	g = 8486531
	goto b
y:
	g = 8461335
	goto b
x:
	a = 8597168
	b = c
	goto a
w:
	g = 8461441
	goto b
v:
	g = 8446269
	goto b
u:
	a = 8463518
	b = c
	goto a
t:
	a = 8430549
	b = c
	goto a
s:
	a = 8434207
	b = c
	goto a
r:
	a = 8500290
	b = c
	goto a
q:
	a = 8500314
	b = c
	goto a
p:
	a = 8434213
	b = c
	goto a
o:
	a = 8573983
	b = c
	goto a
n:
	a = 8500296
	b = c
	goto a
m:
	a = 8574007
	b = c
	goto a
l:
	a = 8734875
	b = c
	goto a
k:
	a = 8430574
	b = c
	goto a
j:
	g = 8430514
	goto b
i:
	a = 8430593
	b = c
	goto a
h:
	a = 8463501
	b = c
	goto a
g:
	g = 8430486
	goto b
f:
	a = 8434163
	b = c
	goto a
e:
	a = 8434184
	b = c
	goto a
d:
	g = 8699534
	goto b
}
func Fn2841(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, q, r, F, s, k, G, t, u, H, I, v, w, x int32
	var y, J, K, e, l, z, L, N, O, A, h, f, c, n, i, B int32
	var o, j, P, Q, R, S, g, T, U, C, D, V, W, X, Y, Z int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	if q == 1 {
		e = p
		goto d
	}
	k = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn697(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn673(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+16))))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255))|base.B2i32(c == f) == 0 {
		goto k
	}
	if uint32(f-c) < 3 {
		goto c
	}
	o = base.B2i32((i-43)&253 == 0)
	j = h + o + c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if P != 48 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if Q|32 != 98 {
		goto c
	}
	if i != 45 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn5014(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	C = f - o - c - 2
	if C != 0 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(D)
	m.StepsLeft = b - 1
	V = Fn18569(m, g, D, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = K
	goto d
e:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		s = 0
		v = r
		w = s
		x = s
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto d
i:
	if z == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4695(m, l, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	A = L
	goto p
c:
	m.StepsLeft = b - 1
	Y = Fn18569(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
k:
	B = 1
	c = c + B
	n = n - B
	goto j
l:
	m.StepsLeft = b - 1
	R = Fn18569(m, j+18, 0, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
m:
	base.MemoryCopy(m, g+o, j+18, C)
	goto n
}
func Fn2900(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, V, c, n, W, X, Y, o, p, g, q, r, h, s, F, d int32
	var Z, i, aa, ab, G, ac, t, H, u, v, w, I, e, x, f, y int32
	var J, z, j, A, ad, K, L, k, N, O, l, P, Q, R, S, ae int32
	var af, T, U, B, C, ag, ah, ai, aj, D int32
	E = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	X = Fn710(m, W, 8599389, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = base.B2i32(g == s) & base.B2i32(h == s) & base.B2i32(uint32(r) < uint32(p))
	if F != 0 {
		goto f
	}
	d = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = Fn5028(m, Z+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	G = Fn5028(m, ab+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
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
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
d:
	D = p * g
	goto c
e:
	D = r * h
	goto c
f:
	d = q
	goto g
h:
	if F != 0 {
		goto i
	}
	t = q
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	v = i
	w = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	u = u + 1
	v = v + 4
	w = w + g
	goto k
i:
	t = o
	goto j
l:
	I = 16
	x = i
	y = G
	z = H
	A = E
	e = x
	f = y
	J = z
	j = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(j) < uint32(ad) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+J<<2)))
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = ag
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K + h
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	k = 0
	N = K
	O = L
	l = 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(k) < uint32(P)) {
		x = f
		y = e
		z = P
		A = j + 1
		e = x
		f = y
		J = z
		j = A
		goto m
	}
	Q = O + g
	R = *(*int32)(unsafe.Add(a, uint32(e+l)))
	S = R + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t+I)))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+(d+I)))))
	if ae != af {
		goto p
	}
	T = 0
q:
	U = T + N
	if S < U {
		goto r
	}
	B = U
s:
	if Q < B {
		goto t
	}
	C = B
u:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = C
	k = k + 1
	N = R
	O = C
	l = l + 4
	goto o
p:
	T = s
	goto q
r:
	B = S
	goto s
t:
	C = Q
	goto u
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, E, af, F, i, u, v, ag, o, j, ah, w, x, G int32
	var H, f, p, ai, aj, I, g, ak, al, am, an, ao, h, J, ap, K int32
	var L, k, aq, ar, N, O, l, as, n, at, au, av, P, aw, Q, ax int32
	var R, S, q, ay, az, r, aA, aB, aC, aD, aE, e, T, U, aF, aG int32
	var y, z, aH, V, A, W, s, t, aI, X, aJ, aK, Y, B, Z, C int32
	var D, aL, aM, aN, aO, aP, aQ, d, aR, aS, aa, aT, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ac, a2, a3, a4, a5, a6, a7, a8 int32
	_, _, _, _, _ = al, an, aF, a4, a7
	ad = m.G0
	c = ad - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) <= 1 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K == 48 {
		e = h
		goto f
	}
	L = K
q:
	if 57 < base.I32_extend8_s(L) {
		e = h
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	aq = Fn4688(m, h+16, J, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 4 {
		e = N
		goto f
	}
	O = 0
	m.StepsLeft = b - 1
	l = Fn18568(m, N+16, O, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if at&4 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (ax|l)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	q = S + Q
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == ay {
		goto t
	}
u:
	R = q + 12
	goto s
n:
	if l1 == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u <= 47 {
		goto x
	}
y:
	o = i + 16
	j = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ah == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		g = j
		goto c
	}
	G = v - w
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= x) != 0 {
		g = j
		goto c
	}
	f = x - 48
	p = w + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if v == p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	I = (aj - 48) & 255
	if 9 < uint32(I) {
		g = j
		goto c
	}
	f = f*10 + I
	p = p + 1
	goto z
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	goto w
d:
	m.StepsLeft = b - 1
	an = Fn4572(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	if u != 45 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ag-58)&255) < 246 {
		goto d
	}
	goto y
B:
	if g == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4588(m, F, ak, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	goto B
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 45 {
		goto C
	}
	if f < 0 {
		g = j
		goto c
	}
D:
	g = 1
	goto c
C:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto D
a:
	m.StepsLeft = b
	return
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR != 7 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a1 != 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a4 = Fn4586(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto K
	}
	y = U
L:
	z = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if V == -1 {
		goto i
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == e {
		C = A
		goto j
	}
	s = A
	t = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aI != y) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn18572(m, t+16, e+16, X)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = s
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto i
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != e {
		s = B
		t = Z
		goto M
	}
	C = B
j:
	D = C
N:
	if D != 0 {
		d = D
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn4574(m, aN, aO, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	L = ap
	goto q
O:
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aD = Fn4585(m, aC, l, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto e
h:
	goto O
g:
	r = 0
	goto h
r:
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(au) <= uint32(l) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = av + l<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aw != 0 {
		r = P
		goto h
	}
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if az == 0 {
		r = q
		goto h
	}
	goto u
K:
	m.StepsLeft = b - 1
	aF = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto L
i:
	D = 0
	goto N
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aS == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4681(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	aW = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	goto F
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a7 = Fn740(m, a6, l2, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 != 0 {
		goto m
	}
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto J
}
func Fn3529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3523(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 13689280
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4681(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4681(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn3305(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 13689280
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4704(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3305(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 13689280
l:
	m.StepsLeft = b - 1
	Fn3523(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 13689280
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4681(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4704(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4681(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3305(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = 13689280
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, r, i, s, D, E, c, t, u, F, v, j, w, G int32
	var H, k, I, J, h, K, x, l, y, L, N, O, P, Q, R, d int32
	var n, S, T, U, V, W, X, e, Y, o, Z, aa, p, z, ab, ac int32
	var ad, ae, q, af, A, ag, B, ah, ai, aj int32
	_ = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto j
	}
	if i != 8 {
		goto k
	}
	s = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if D != 0 {
		c = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 13689280
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t - 8 {
	case 0:
		v = f
		goto g
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3523(m, f, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4681(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
j:
	c = l0 + g
	goto c
k:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3575(m, j, w, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aa
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if S&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3574(m, n, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, w, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto n
	}
	if x != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3555(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = y
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if F != 8 {
		goto d
	}
	v = u + 8
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, G, ak, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 2, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if y == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= o {
		goto k
	}
	if 0 < o {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(D) {
		goto l
	}
	s = h
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|ak)<<2)))
	if H == -1 {
		goto e
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto f
	}
	k = u
	l = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != G) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto g
	}
	m.StepsLeft = b - 1
	an = Fn18572(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto e
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto n
	}
	w = v
f:
	x = w
o:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
k:
	g = o + d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 8 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3271(m, e, 8400959)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if B == 0 {
		goto u
	}
	p = B
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == W {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn4427(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
h:
	if q != 0 {
		goto a
	}
	goto q
u:
	m.StepsLeft = b - 1
	V = Fn3234(m)
	a = m.M
	b = m.StepsLeft
	p = V
	goto v
w:
	q = 1
	goto h
x:
	q = 0
	goto h
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn3269(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return 0
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
z:
	m.StepsLeft = b - 1
	F = Fn4568(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
	goto m
y:
	E = h
	goto z
e:
	x = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == i {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if ay == 0 {
		O = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn5010(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4704(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3305(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	h = 13689280
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3298(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn5010(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, c, x, j, H, I, g, J, K, L, k, h, e, l, n, o int32
	var N, p, q, r, y, z, A, s, B, t, O, P, Q, R, u, S int32
	var T, C, b, D, U, v, V, f, i, E, W, F, X, G, Y, Z int32
	var aa, ab int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = x | 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H + I
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == J {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 0
	l = x
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e != h {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&16384 == 0 {
		v = w
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	b = h
a:
	D = b + 1
	if D != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = U
k:
	V = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = V & 2147483647
b:
	m.StepsLeft = d
	return l1 + 28
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(D) <= 12 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(F) <= uint32(b) {
		goto p
	}
	G = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+G*20)+11)))
	if Z&6 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa | -2147483648
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = K
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != k {
		goto r
	}
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		b = e
		goto a
	}
f:
	e = e + 1
	l = l + 20
	goto i
r:
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != N {
		goto f
	}
	p = 0
	if o == p {
		t = p
		goto g
	}
	q = k + 16
	r = n + 16
	y = o
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z == A {
		goto w
	}
	t = z - A
g:
	if t != 0 {
		goto f
	}
	goto s
w:
	s = 1
	B = y - s
	if B != 0 {
		q = q + s
		r = r + s
		y = B
		goto v
	}
	t = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	b = e
	goto a
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R&8 != 0 {
		b = e
		goto a
	}
	goto c
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q&64 == 0 {
		goto c
	}
	b = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	b = C
	goto a
l:
	if u&524288 != 0 {
		b = h
		goto a
	}
	goto d
m:
	if u&4194304 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if T == 0 {
		goto d
	}
	b = h
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if int32(uint32(W)>>(uint(b<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = E & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E | -2147483648
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab & 2147483647
	goto b
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if X&64 == 0 {
		goto e
	}
	G = F
	goto q
}
func Fn3980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, H, h, I, q, J, K, i, L, r, N, s, O, P, f int32
	var t, Q, R, S, c, T, U, V, W, X, Y, j, Z, u, aa, v int32
	var ab, ac, ad, k, ae, af, w, ag, ah, l, ai, x, aj, y, ak, al int32
	var am, an, z, n, g, ao, A, ap, aq, B, C, D, o, ar, p, as int32
	var at, d, E, au, av, F int32
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Q, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto g
	}
	w = k
h:
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3317(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4681(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&16 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	z = t
	n = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = g + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto k
	}
	D = A
l:
	o = D << 4
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(ar-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = p + o
	d = p
	E = n
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	F = l1 + 28
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return F
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto o
e:
	q = 0
	m.StepsLeft = b - 1
	Fn4505(m, q, 8626726, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4681(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	if U == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4681(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3292(m, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
g:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	w = af
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = an
	n = 776
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) < uint32(g) {
		goto r
	}
	C = g
s:
	D = aq + A - C
	goto l
r:
	C = B
	goto s
m:
	m.StepsLeft = b - 1
	as = Fn3260(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	E = n | 262144
	goto n
}
func Fn3988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u == 0 {
		goto j
	}
	d = u
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w - 6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto l
	default:
	}
	if w == 0 {
		goto m
	}
c:
	Q = 0
	m.StepsLeft = b - 1
	Fn4505(m, Q, 8626726, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn3254(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3298(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	if aA != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto o
	}
	A = o
p:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3317(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == f {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto r
	}
	H = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto d
	}
	if g != 0 {
		H = g
		goto s
	}
	h = I
d:
	J = h
t:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 1 {
		goto u
	}
	O = K
v:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = t + s
	e = t
	P = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
y:
	m.StepsLeft = b - 1
	ac = Fn4464(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto c
	}
	n = x + 8
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3292(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn3293(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	r = C
	i = B
	goto h
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if D == 0 {
		goto z
	}
	E = D + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto A
	}
	h = G
	goto d
z:
	J = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto B
	}
	N = j
C:
	O = at + K - N
	goto v
B:
	N = L
	goto C
w:
	m.StepsLeft = b - 1
	av = Fn3260(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
	goto x
}
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, u, U, V, n, v, w, W, X, Y, Z, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, x, ai, o, aj, ak, y, al, e int32
	var am, an, z, A, i, ao, B, C, p, q, D, E, ap, aq, F, j int32
	var G, k, H, ar, as, r, at, I, J, au, av, h, g, l, aw, K int32
	var ax, ay, L, N, O, s, az, t, aA, aB, f, P, aC, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn3251(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = S + T
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == U {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn4464(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
i:
	if d == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ad&12 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if af&2 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ag + ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai != 2 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto k
	}
	y = o
l:
	if y != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3317(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&16 == 0 {
		goto m
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(at&15-I) {
		h = c
		g = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 8 {
		h = J
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+16))
	h = av
	g = r
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = l + aw + 3
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 1 {
		goto n
	}
	O = K
o:
	s = O << 4
	az = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(az-t) < uint32(s) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = s + t
	f = t
	P = g
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD
a:
	m.StepsLeft = b
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = V
	goto d
h:
	m.StepsLeft = b - 1
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3292(m, c, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	y = ak
	goto l
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		goto r
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if c == i {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao&1 != 0 {
		goto t
	}
	F = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto u
	}
	k = G
e:
	H = k
v:
	if H != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = ar
		g = z
		goto c
	}
r:
	m.StepsLeft = b - 1
	Fn3293(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	h = A
	g = z
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto w
	}
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	if aq != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto e
w:
	H = 0
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) < uint32(l) {
		goto y
	}
	N = l
z:
	O = ay + K - N
	goto o
y:
	N = L
	goto z
p:
	m.StepsLeft = b - 1
	aA = Fn3260(m, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	P = g | 262144
	goto q
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3251(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4505(m, Q, 8626726, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3298(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3317(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn4464(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3292(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn3293(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn3260(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn4136(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn4990(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn3305(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f = 13689280
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn4192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn3303(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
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
		goto q
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4722(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4698(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn4529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, h, d, y, S, T, U, V, W, X, Y, Z, e, z int32
	var g, aa, j, A, ab, B, k, ac, l, C, ad, D, n, ae, o, E int32
	var af, F, G, ag, p, H, I, ah, J, K, q, ai, r, aj, s, t int32
	var u, L, N, O, v, P, w, f, ak, Q, al, R int32
	x = 0
	i = x
	c = 5381
	h = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	y = l1 + h
	if 8 <= uint32(y) {
		goto j
	}
	g = l0 - h
	switch y - 1 {
	case 0:
		goto k
	case 1:
		o = g
		E = c
		goto a
	case 2:
		goto l
	case 3:
		l = g
		C = c
		goto b
	case 4:
		goto m
	case 5:
		j = g
		A = c
		goto c
	case 6:
		goto n
	default:
		p = c
	}
o:
	H = p | -2147483648
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	J = I + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn5018(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = f + 16
	if l1 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Q))) = uint8(al)
	R = f
v:
	m.StepsLeft = b
	return R
j:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	i = i + z
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - z
	goto i
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	p = ag + F*33
	goto o
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = af + E*33
	G = o + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	E = ae + D*33
	goto a
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = ad + C*33
	n = l + 1
	goto e
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	C = ac + B*33
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = ab + A*33
	k = j + 1
	goto f
n:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = l0 - h + 1
	A = aa + c*33
	goto c
k:
	F = c
	G = g
	goto d
l:
	D = c
	n = g
	goto e
m:
	B = c
	k = g
	goto f
q:
	q = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto g
	}
	s = 0
	if l1 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l0
	L = l1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto x
	}
	w = N - O
h:
	if w == 0 {
		R = r
		goto v
	}
g:
	J = q + 12
	goto p
x:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto w
	}
	w = s
	goto h
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, Q, l0, l1)
	goto u
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, A, B, c, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, g, P, Q, l, R, S, T, U, V, W, n, o, p, f int32
	var X, q, Y, Z, aa, r, s, ab, t, u, v, w, h, i, x, y int32
	var z, ac, d, ad, ae, af int32
	_, _, _, _, _ = A, D, F, R, V
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto g
	}
	if j&8 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(U) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4575(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	f = o + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+q))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa <= l1 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b
	return d
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l1 << 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(v) {
		goto d
	}
	w = v << 4
	h = u - w
	i = t + w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = 16
	h = h - x
	i = i + x
	goto l
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4546(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn4553(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if uint32(c) <= uint32(k) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	F = Fn4553(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn4552(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 != 0 {
		goto q
	}
	if e == 8 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn5014(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4964(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
r:
	m.StepsLeft = b - 1
	K = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
i:
	r = l1 + 1
	if r < l1 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto j
s:
	s = 2147483647
	goto t
d:
	y = 1
	z = l1 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + y
	d = t + u
	goto k
}
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	var G, H, g, I, J, l, K, L, N, O, P, Q, n, o, p, e int32
	var R, q, S, T, U, r, s, V, W, h, t, u, X, Y, i, Z int32
	var aa, ab int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != -2147483648 {
		goto g
	}
	c = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto i
	}
	if k&8 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N) < uint32(O) {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4575(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		h = -1
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	e = o + p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (R | c) << 2
	S = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T+q))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U <= c {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = e
c:
	m.StepsLeft = b
	return h
g:
	c = j
	goto h
d:
	t = 1
	u = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + t
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Y + c<<4
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.StepsLeft = b
	return i
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto d
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(v) <= uint32(int32(uint32(d)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4546(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	h = -1
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(y) {
		goto m
	}
n:
	m.StepsLeft = b - 1
	z = Fn4553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto n
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn4552(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto b
	}
	h = -1
	goto c
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto p
	}
	if f == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	G = Fn5026(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
f:
	if g == 0 {
		goto r
	}
	I = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - J<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto d
p:
	m.StepsLeft = b - 1
	C = Fn4964(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto f
q:
	m.StepsLeft = b - 1
	E = Fn5026(m, 136)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto f
r:
	m.StepsLeft = b
	return -1
k:
	r = c + 1
	if r < c {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto l
s:
	s = 2147483647
	goto t
}
func Fn4594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, f, v, U, w, h, x, V, y, i, z, j, c, d, W int32
	var k, X, l, n, o, A, B, C, p, D, q, E, Y, F, Z, G int32
	var aa, ab, ac, ad, H, I, J, ae, e, r, af, ag, K, L, ah, ai int32
	var aj, s, g, ak, N, O, P, Q, al, am, R, an, ao, S, t int32
	var ap int64
	u = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	h = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = x + (V|h)<<2
	i = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = -1
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == z {
		t = z
		goto b
	}
	c = x + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != d {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	if E&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+(ab|ac)<<2))) = G
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = I - H
	ae = base.I32_div_u_s(j, int32(24))
	if J != ae {
		goto d
	}
	e = J
	r = I*24 - 40
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag == 0 {
		e = e - 1
		r = r - 24
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(K) < uint32(e) {
		goto q
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	s = ai * 12
	g = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ak {
		goto t
	}
u:
	Q = 12
	s = s - Q
	g = g + Q
	goto s
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4521(m, l1+16, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	h = w
	goto h
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
v:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	t = S
	goto b
a:
	y = c + 12
	i = c
	goto i
j:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != X {
		goto a
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = d + 16
	o = l1 + 16
	A = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto x
	}
	q = B - C
f:
	if q != 0 {
		goto a
	}
	goto k
x:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto w
	}
	q = l
	goto f
l:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if al == 0 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	t = R
	goto b
q:
	L = K
	goto r
t:
	N = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) < uint32(e) {
		goto y
	}
	P = e
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	goto u
y:
	P = O
	goto z
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4706(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4706(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4688(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4688(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4818(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4818(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4818(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4818(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4695(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4706(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4695(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[20]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+124))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, e, f, B, k, C, D, l, E, n, s, F, t, G int32
	var g, u, H, I, j, J, o, K, L, v, N, O, h, P, w, Q int32
	var R, x, S, T, U, V, W, X, Y, y, Z, aa, d, ab, ac, p int32
	var q, r, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = Q, S, Z, ag, al, ap
	i = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B != 256 {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if C != 64 {
		g = i
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 6 {
		g = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l == n {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s != F {
		g = i
		goto b
	}
	t = 16
	m.StepsLeft = b - 1
	G = Fn18572(m, l+t, n+t, s)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(G == 0)
b:
	u = g
i:
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8487766, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8419053, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8797316, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4857(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4864(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J != 256 {
		h = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if K != 64 {
		h = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L != 6 {
		h = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != 7 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn18572(m, v+16, 8797371, 7)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	w = 1
	m.StepsLeft = b - 1
	Q = Fn4919(m, c+56, f, w, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	S = Fn4865(m, c+32, e, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == 256 {
		goto m
	}
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == 67 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Y == 8 {
		goto d
	}
	y = c + 32
	m.StepsLeft = b - 1
	Z = Fn4812(m, y, 140, y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	d = Fn4920(m, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ac != 4 {
		goto o
	}
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(uint32(q-768) < 3) | base.B2i32(q == 516) | base.B2i32(q == 550)
	if d == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if z != 174 {
		goto q
	}
	ai = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj&-2 | r
	if l0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
s:
	m.StepsLeft = b - 1
	al = Fn4890(m, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	if l0 == 0 {
		goto e
	}
	switch l2 {
	case 0, 3:
		goto t
	default:
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 64 {
		goto d
	}
	goto n
o:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(p-768) < 3)|base.B2i32(p == 516)|base.B2i32(p == 550) != 0 {
		goto k
	}
	goto p
f:
	m.StepsLeft = b - 1
	an = Fn4812(m, l0, 30, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	goto g
q:
	if z != 85 {
		goto f
	}
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae&-2 | r
	if l0 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(af)
v:
	m.StepsLeft = b - 1
	ag = Fn4890(m, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto s
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	ap = Fn4867(m, l0, 31, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, L, c, e, d, N, j, O, P, k, Q, l, p, R, q, S int32
	var f, r, T, U, V, W, s, t, X, u, Y, Z, aa, ab, ac, ad int32
	var v, ae, af, ag, ah, ai, aj, ak, w, al, x, am, an, ao, ap, aq int32
	var ar, as, y, at, z, au, av, aw, ax, ay, az, aA, A, aB, B, aC int32
	var aD, aE, C, n, h, o, aF, i, D, aG, aH, E, F, G, aI, aJ int32
	var H, aK, I, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV, aW int32
	var K, aX, aY, aZ, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, af, ai, an, aq, av, ay, aD, aL, aN, aS, aU
	g = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if N != 256 {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	O = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if O != 64 {
		f = g
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	if P != 6 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, _consts[8]))
	l = *(*int32)(unsafe.Add(b, uint32(Q)+88))
	if k == l {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)+12))
	R = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != R {
		f = g
		goto c
	}
	q = 16
	m.StepsLeft = a - 1
	S = Fn18572(m, k+q, l+q, p)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(S == 0)
c:
	r = f
f:
	if r == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4501(m, 64, 8487766, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = a - 1
	Fn4501(m, 64, 8644008, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 1
	goto f
g:
	m.StepsLeft = a - 1
	Fn4857(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if U == 512 {
		goto i
	}
	s = 0
j:
	if s == 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(b, _consts[21]))
	u = c + 24
	m.StepsLeft = a - 1
	Y = Fn4919(m, u, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4850(m, c, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn4920(m, X)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if ad&65534 == 64 {
		goto m
	}
	v = 4
n:
	ae = *(*int32)(unsafe.Add(b, uint32(d+v)))
	*(*int32)(unsafe.Add(b, _consts[22])) = ae
	m.StepsLeft = a - 1
	af = Fn4867(m, l0, 22, u, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
o:
	C = 0
	n = d + 12
	h = C
	o = C
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(o) < uint32(aF) {
		goto q
	}
	if h != 0 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aP == 256 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn4850(m, c, e)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto t
	}
	K = l0
u:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4883(m, K, d, c, aX, l3)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aZ)
	goto b
v:
	ax = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	ay = Fn4923(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4850(m, c, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn4920(m, ax)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 2
	*(*uint8)(unsafe.Add(b, uint32(A)+27)) = uint8(B)
	aC = 24
	*(*uint8)(unsafe.Add(b, uint32(A)+24)) = uint8(aC)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(B)
	m.StepsLeft = a - 1
	aD = Fn4890(m, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	ap = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	aq = Fn4921(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4922(m, c, e, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4920(m, ap)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 2
	*(*uint8)(unsafe.Add(b, uint32(y)+27)) = uint8(z)
	au = 23
	*(*uint8)(unsafe.Add(b, uint32(y)+24)) = uint8(au)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	m.StepsLeft = a - 1
	av = Fn4890(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	ah = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	ai = Fn4919(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4850(m, c, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4920(m, ah)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 2
	*(*uint8)(unsafe.Add(b, uint32(w)+27)) = uint8(x)
	am = 25
	*(*uint8)(unsafe.Add(b, uint32(w)+24)) = uint8(am)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(x)
	m.StepsLeft = a - 1
	an = Fn4890(m, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	W = Fn4924(m, V)
	b = m.M
	a = m.StepsLeft
	s = W
	goto j
k:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch t - 512 {
	case 0:
		goto w
	case 1, 2:
		goto v
	case 3:
		goto x
	default:
	}
	if t == 129 {
		goto o
	}
	goto l
m:
	v = 20
	goto n
q:
	i = *(*int32)(unsafe.Add(b, uint32(n)))
	if i != 0 {
		goto y
	}
	G = h
z:
	n = n + 4
	h = G
	o = o + 1
	goto p
y:
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aG != 129 {
		goto A
	}
	m.StepsLeft = a - 1
	E = Fn4881(m, D)
	b = m.M
	a = m.StepsLeft
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(E)
	F = E
B:
	G = base.B2i32((F|h)&65535 != 0)
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	F = aH
	goto B
r:
	m.StepsLeft = a - 1
	aI = Fn4870(m, e)
	b = m.M
	a = m.StepsLeft
	if aI != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aJ = Fn4869(m, e)
	b = m.M
	a = m.StepsLeft
	H = aJ
D:
	if H == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4864(m, e)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 1
	m.StepsLeft = a - 1
	aL = Fn4865(m, c, e, I, I)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn4812(m, c, 140, c, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
C:
	H = 1
	goto D
s:
	m.StepsLeft = a - 1
	aQ = Fn4852(m, c+24, e, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto E
	}
	m.StepsLeft = a - 1
	aU = Fn4867(m, c, 31, c+24, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
E:
	J = 0
	m.StepsLeft = a - 1
	aS = Fn4859(m, c, e, J, J)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
t:
	K = 0
	goto u
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, d, ae, b, e, af, ag, p, w, ah, ai, x, i, j, q int32
	var C, D, y, aj, ak, al, r, E, F, G, k, am, H, z, A, an int32
	var ao, ap, s, t, aq, ar, as, at, au, av, I, J, aw, B, K, L int32
	var h, l, u, ax, ay, N, O, az, aA, v, P, f, Q, R, S, aB int32
	var aC, T, U, V, W, X, aD, Y, aE, aF, aG, Z, aa, n, aH, aI int32
	var ab, ac, aJ, aK, o int32
	g = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == g {
		p = g
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if af&3 != 0 {
		p = g
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = ag
e:
	if p|l2 == 0 {
		o = g
		goto a
	}
	w = 0
	if e == w {
		x = w
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&3 != 0 {
		x = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ai
f:
	i = ae
	j = p
	q = x
	C = g
	D = g
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = 0
	if b == y {
		r = y
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aj&3 != 0 {
		r = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = ak - al
g:
	E = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto p
	}
	F = 1073741823
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = 1073741823
	if uint32(G) <= uint32(r) {
		goto r
	}
	k = r
s:
	am = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		goto t
	}
	H = i
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if b == A {
		s = A
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if an&3 != 0 {
		s = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ao + ap
h:
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aq&2 != 0 {
		goto v
	}
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = base.B2i32(l2 != 0) & E
	m.StepsLeft = c - 1
	J = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, av, s, d+12, q, d+8, I)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	if I&base.B2i32(J == K) == K {
		h = J
		l = B
		goto k
	}
	if B != au {
		goto w
	}
	L = 0
x:
	h = L
	l = B
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ax&7 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ay-N) < uint32(u) {
		goto b
	}
	O = u + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aA+O))) = uint8(az)
b:
	v = h >> 31 & h
	switch v + 4 {
	case 0:
		T = v
		goto l
	case 1, 4:
		goto y
	case 2:
		goto z
	default:
		U = v
		V = 1
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	o = U
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 81
	o = v
	goto a
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if b == n {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aH&7 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aI-ab) < uint32(n) {
		goto c
	}
	ac = n + ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aK+ac))) = uint8(aJ)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	o = -1
	goto a
B:
	X = 0
	if base.B2i32(e == X)|base.B2i32(f == X) != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD&3 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Y) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y - f
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + f
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF - f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = f + aG
	if uint32(Z) < uint32(f) {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	o = 0
	goto a
p:
	F = j
	goto q
r:
	k = G
	goto s
t:
	H = k
	goto u
v:
	if t == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	ar = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, q, d+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(d)+8))
		h = ar
		l = at
		goto k
	}
j:
	m.StepsLeft = c
	return 0
w:
	L = -2
	goto x
m:
	goto B
n:
	if W == 0 {
		i = i - u
		j = j - l
		q = l + q
		C = f
		D = P
		goto o
	}
	goto m
l:
	U = T
	V = 2
	goto A
y:
	P = u + D
	f = l + C
	if base.B2i32(am == 0)&base.B2i32(uint32(j) <= 1073741823) != 0 {
		goto m
	}
	Q = 0
	R = base.B2i32(h == -3)&base.B2i32(uint32(i) <= uint32(k)) | E&base.B2i32(Q <= h)
	if R != 0 {
		goto E
	}
	S = Q
F:
	if R|base.B2i32(h != -3) != 0 {
		W = S
		goto n
	}
	m.StepsLeft = c - 1
	aB = Fn5164(m, b, 4096)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	if 0 <= aB {
		W = 0
		goto n
	}
	T = -4
	goto l
E:
	S = 3
	goto F
C:
	aa = -1
	goto D
}
func Fn5340(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, h, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, e, I, J, c, i, j, K, L, N, O, P, Q, R, k, S int32
	var T, U, V, W, X, Y, d, f, l, Z, aa, ab, ac, ad, n, o int32
	var ae, af, ag, ah, ai, p, aj, ak, al, g, am, an, ao, q, r, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, u, w, z, B, E, G, I, K, N, Q, U, X, ab, af, aj
	_, _, _ = am, aq, as
	m.StepsLeft = a - 1
	s = Fn5296(m, l0, 10, 8948432)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn5327(m, l0, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5296(m, l0, 1, 8952340)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	switch D - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	as = Fn5296(m, l0, 2, 8983601)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	u = Fn5327(m, l0, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5296(m, l0, 1, 8853619)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
l:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn5296(m, l0, 1, 8924624)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	switch i - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	d = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(l-3) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Z == l {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ab = Fn5296(m, l0, 1, 8924471)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = 2
	o = ad - n
	if uint32(o) <= uint32(n) {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != ah {
		d = f
		goto q
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ai - 3 {
	case 0:
		p = 8951941
		goto g
	case 1:
		goto v
	default:
	}
w:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = al
e:
	if g != e {
		c = g
		goto m
	}
	m.StepsLeft = a - 1
	am = Fn5296(m, l0, 1, 8924471)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = 2
	r = ao - q
	if uint32(q) < uint32(r) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[23])))
	m.StepsLeft = a - 1
	aq = Fn5296(m, l0, 1, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	G = Fn5296(m, l0, 3, 8779324)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	E = Fn5296(m, l0, 5, 8778752)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	X = Fn5296(m, l0, 7, 8832096)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	if c == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	if S == i {
		goto x
	}
y:
	m.StepsLeft = a - 1
	U = Fn5296(m, l0, 1, 8924624)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = W
	goto e
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Q = Fn5327(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = a - 1
	K = Fn5327(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5296(m, l0, 1, 8853619)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto A
x:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if T == 1 {
		goto c
	}
	goto y
r:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aa == 1 {
		goto f
	}
	goto s
t:
	ae = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[23])))
	m.StepsLeft = a - 1
	af = Fn5296(m, l0, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
g:
	m.StepsLeft = a - 1
	aj = Fn5296(m, l0, 3, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	p = 8945297
	goto g
}
func Fn5594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, l, F, p, q, r, G, s, t, e, i, H, I, u int32
	var J, o, v, w, x, y, f, K, L, z, j, g, N, O, A, P int32
	var c, Q, n, R, S, T, k, U int32
	var B, C float64
	var h int64
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	p = 1
	q = l - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != p {
		goto h
	}
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = r + q<<2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	if e == i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	switch I - 1 {
	case 0, 8:
		goto k
	case 1:
		k = e
		goto d
	case 2:
		goto l
	case 3:
		goto m
	default:
		f = i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, K, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O - 1
	k = g
d:
	m.StepsLeft = b - 1
	Fn5561(m, l0, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, d+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8524777
	m.StepsLeft = b - 1
	Fn5557(m, l0, 23, 8965463, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(r+l<<2-8)))
	s = G
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8713522
	m.StepsLeft = b - 1
	Fn5557(m, l0, 10, 8965463, d+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
l:
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		f = i
		goto b
	}
	if o == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn18585(m, o)
	a = m.M
	b = m.StepsLeft
	w = 0
	if w < v {
		goto o
	}
	x = w
p:
	y = x
q:
	f = base.B2i32(y != 0)
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		f = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(J != 0)
	goto b
n:
	y = 0
	goto q
o:
	x = v
	goto p
e:
	A = 0
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		k = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+132))
	S = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5520(m, R, 0, S, 12, n+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = A
	goto d
r:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	k = c
	goto d
}
func Fn5619(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, n, o, p, I, q, r, c, s, J int32
	var i, K, L, t, u, N, O, h, v, w, x, P, y, z, e, A int32
	var Q, j, R, S, T, U, V, W, X, B, Y, f, C, Z, aa, ab int32
	var ac, k, ad, ae, D, af int32
	E = m.G0
	d = E - 32
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto i
	}
	n = 1
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != n {
		goto j
	}
	q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = p + o<<2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if c == s {
		i = 0
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 4 {
		goto l
	}
	i = c
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, K, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	t = l1 + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto n
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if e == A {
		j = 0
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 4 {
		goto q
	}
	j = e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, R, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, T, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, d+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	i = 0
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(p+g<<2-8)))
	q = I
	goto k
r:
	m.StepsLeft = b - 1
	Fn5561(m, l0, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	B = Fn5072(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = 0
	if f == C {
		k = C
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5520(m, Z, 0, aa, 12, f+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = ac
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	m.StepsLeft = b - 1
	Fn5562(m, k, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = t - 1
	if 2 < uint32(D) {
		t = D
		goto m
	}
	goto r
n:
	j = 0
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = P
	goto p
}
func Fn5620(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, d, W, t, X, w, Y, x, Z, aa, y, ab, ac, l, z int32
	var A, B, C, D, u, ad, E, F, n, G, f, o, H, ae, af, ag int32
	var e, I, J, K, ah, L, N, g, O, ai, p, q, aj, ak, al, am int32
	var an, r, h, P, v, Q, R, S, ao, c, T, i, U, ap, V, j int32
	var aq, ar, as, at, au, av, aw int32
	s = 0
	k = m.G0
	d = k + -64
	m.G0 = d
	if l0 == s {
		goto b
	}
	if l1 != 2 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t <= 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if Y == 4 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab == 4 {
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, k+-48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, k+-16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8524777
	m.StepsLeft = b - 1
	Fn5557(m, l0, 23, 8965463, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = 0
	if base.B2i32(r == P)|base.B2i32(h == P) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	if v <= 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == 0 {
		goto e
	}
	R = 0
	if R < v {
		goto q
	}
	S = R
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = r
	T = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&255 != ao {
		goto g
	}
	if c == h {
		goto t
	}
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	if U != ap {
		goto g
	}
	if i == S-1 {
		goto v
	}
	if U != 0 {
		i = i + 1
		goto u
	}
	j = c
c:
	m.StepsLeft = b - 1
	aq = Fn5621(m, l0, base.B2i32(j != 0))
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, at, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, av, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, aj, p)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, al, q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, k+-32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	G = F + n<<2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == o {
		e = n
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae == 4 {
		e = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ag
i:
	if e <= 0 {
		p = o
		q = f
		goto d
	}
	I = 1
	J = e - I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != I {
		goto w
	}
	L = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = K + J<<2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if g == O {
		p = o
		q = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 4 {
		goto o
	}
	p = g
	q = f
	goto d
j:
	ad = *(*int32)(unsafe.Add(a, uint32(u+C<<2-8)))
	E = ad
	F = u
	n = D
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto y
	}
	z = 1
	A = l - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == z {
		E = s
		F = B
		n = 0
		goto h
	}
	C = l
	D = A
	u = B
	goto j
m:
	x = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = t
	D = x
	u = Z
	goto j
y:
	p = 0
	q = s
	goto d
w:
	ah = *(*int32)(unsafe.Add(a, uint32(K+e<<2-8)))
	L = ah
	goto x
e:
	j = 0
	goto c
p:
	j = r
	goto c
q:
	S = v
	goto r
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V != 0 {
		c = c + 1
		T = V
		goto s
	}
	goto e
t:
	j = c
	goto c
v:
	j = c
	goto c
}
func Fn5622(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, Y, o, Z, y, aa, z, ab, ac, A, ad, ae, h, B int32
	var C, D, E, F, p, af, G, H, i, I, d, j, J, ag, ah, ai int32
	var e, K, L, N, aj, O, P, f, Q, ak, k, l, al, am, an, ao int32
	var ap, R, S, T, U, q, r, s, t, u, v, aq, V, W, w, X int32
	var x, ar, as, at, au, av, aw, ax int32
	n = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if l0 == n {
		goto b
	}
	if l1 != 2 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 1 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa == 4 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad == 4 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, g+-48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, g+-16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8524777
	m.StepsLeft = b - 1
	Fn5557(m, l0, 23, 8965463, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn18585(m, R)
	a = m.M
	b = m.StepsLeft
	T = 0
	if T < S {
		goto p
	}
	U = T
q:
	q = U
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if base.B2i32(r == s)|base.B2i32(q <= 0) != 0 {
		goto e
	}
	if r == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = r
	u = s
	v = q - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = aq - V
	if W != 0 {
		X = W
		goto v
	}
	if v == 0 {
		goto e
	}
	w = 1
	if V != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
e:
	X = 0
v:
	x = X
f:
	m.StepsLeft = b - 1
	ar = Fn5621(m, l0, base.B2i32(x == 0))
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, au, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, aw, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, al, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, an, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, g+-32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	I = H + i<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == j {
		e = i
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag == 4 {
		e = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn5616(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ai
h:
	if e <= 0 {
		k = j
		l = d
		goto c
	}
	K = 1
	L = e - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != K {
		goto w
	}
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		k = j
		l = d
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == 4 {
		goto n
	}
	k = f
	l = d
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(p+E<<2-8)))
	G = af
	H = p
	i = F
	goto g
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto y
	}
	B = 1
	C = h - B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == B {
		G = n
		H = D
		i = 0
		goto g
	}
	E = h
	F = C
	p = D
	goto i
l:
	z = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = o
	F = z
	p = ab
	goto i
y:
	k = 0
	l = n
	goto c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(N+e<<2-8)))
	O = aj
	goto x
o:
	q = 0
	goto r
p:
	U = S
	goto q
s:
	x = -1
	goto f
t:
	x = 1
	goto f
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, c, s, y, e, t, z, A, l, B, d, n, f, C, g int32
	var D, E, o, F, G, H, u, I, q, J, i, K, L, N, O, P int32
	var Q, R, S, h, T, U, p, V, j, W, X, Y, Z, aa, ab, v int32
	var w, ac, ad, r int32
	k = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	if l3 == k {
		d = k
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5506(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s != 0 {
		d = s
		n = k
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l2
	t = 1
	m.StepsLeft = a - 1
	z = Fn5530(m, e, e, e, e, l0, 20, 1650, 2, e, l2, l3, e, e, 8988483, c - -64)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		d = e
		n = t
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5520(m, l, l, l, 20, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
	n = t
b:
	m.StepsLeft = a - 1
	f = Fn5506(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	if n == 0 {
		goto i
	}
d:
	if d != 0 {
		goto j
	}
k:
	u = 0
	if f != 0 {
		v = f
		w = u
		goto e
	}
	r = u
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
e:
	ac = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = w
	goto f
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	q = Fn5493(m, I, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5206(m, f, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	h = 0
	m.StepsLeft = a - 1
	T = Fn5530(m, h, h, h, h, l0, 20, 1651, 2, h, l2, l4, f, h, 8964991, c+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		j = h
		goto c
	}
	p = 0
	m.StepsLeft = a - 1
	Fn5520(m, p, p, p, 20, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = h
c:
	if d != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
g:
	if i == 0 {
		r = j
		goto f
	}
	v = i
	w = j
	goto e
h:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	D = Fn5530(m, g, g, g, g, l0, 20, 1650, 2, g, l2, l4, g, g, 8988483, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto d
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5520(m, o, o, o, 20, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
j:
	G = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	L = *(*int32)(unsafe.Add(b, _consts[26]))
	if 2 <= L {
		goto p
	}
q:
	m.StepsLeft = a - 1
	R = Fn5671(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto c
p:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a - 1
	Fn5669(m, 8988890, c+32)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	Fn5669(m, 8988938, c+48)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5671(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
	goto c
m:
	W = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5761(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, d, s, h, i, t, u, Y, j, v, Z int32
	var aa, ab, ac, w, ad, k, l, x, n, ae, af, ag, ah, ai, y, z int32
	var A, o, B, C, aj, p, ak, al, am, an, ao, ap, q, D, aq, E int32
	var ar, as, F, at, au, c, e, G, H, I, J, av, K, L, aw, f int32
	var N, O, P, Q, R, ax, S, ay, r, az, aA, aB, aC int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < s {
		goto o
	}
	n = d
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
o:
	h = 0
	i = d
	t = s
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(Y+h)))
	if j != 0 {
		goto r
	}
	k = i
	l = t
s:
	x = u + 1
	if x < l {
		h = h + 4
		i = k
		t = l
		u = x
		goto q
	}
	n = k
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if v != 0 {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	k = w
	l = ad
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < z {
		goto v
	}
	E = y
w:
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
v:
	A = 0
	o = A
	B = z
	C = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if p != 0 {
		goto y
	}
	q = B
z:
	D = C + 1
	if D < q {
		o = o + 4
		B = q
		C = D
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = aq
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = ap
	goto z
k:
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		r = c
		goto b
	}
	G = 1
	H = e - G
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	I = c + H<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if e != G {
		goto A
	}
	K = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if J == 0 {
		r = c
		goto b
	}
	L = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5085(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto D
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = P + O<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if f != N {
		goto E
	}
	S = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	if R != 0 {
		L = R
		goto C
	}
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = ay
b:
	az = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+e<<2-8)))
	K = av
	goto B
E:
	ax = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	S = ax
	goto F
}
func Fn6091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aI, j, n, aa, k, aJ, p, ab, ac, ad, y, aK, aL, ae, aM int32
	var aN, aO, af, ag, d, aP, c, z, ah, ai, A, aj, ak, B, al, am int32
	var C, an, ao, D, ap, E, F, aq, ar, G, as, at, e, h, f, o int32
	var aQ, H, q, r, I, au, J, av, aw, K, s, L, t, ax, ay, az int32
	var N, O, u, aA, P, aB, aC, Q, g, i, aR, aD, aE, v, aS, R int32
	var S, aT, T, aU, aV, aF, aW, aX, aY, U, aZ, V, aG, w, a0, a1 int32
	var W, a2, a3, a4, a5, a6, X, Y, aH, x, a7, l int32
	Z = 0
	aI = m.G0
	j = aI - 32
	m.G0 = j
	n = -1
	if base.B2i32(l0 == Z)|base.B2i32(l1 == Z) != 0 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k <= aa {
		goto h
	}
	af = aa
i:
	ag = 0
	if af != 0 {
		V = ag
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		V = ag
		goto e
	}
	aP = m.G0
	c = aP - 1024
	m.G0 = c
	if d != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = c + 1024
	if U != 0 {
		V = U
		goto e
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = n
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8748614
	x = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 114, 3, x, x, x, x, 8515931, j+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = n
	goto c
h:
	if k <= 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aJ&8 != 0 {
		goto n
	}
	p = 20
o:
	if uint32(p) <= uint32(k) {
		goto l
	}
	ab = 1
	ac = int32(uint32(k+ab) >> (uint(ab) % 32))
	if uint32(p-ac) < uint32(k) {
		goto p
	}
	ad = ac + k
q:
	y = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	ae = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, y<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = aO
	goto i
m:
	y = 5
	goto r
n:
	p = 40
	goto o
p:
	ad = p
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = n
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aG == 2147483647 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a1+W<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if W == 0 {
		goto u
	}
	X = aG
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = X + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aH
	l = Y
	goto c
j:
	z = 1023
	if (c^d)&3 != 0 {
		goto w
	}
	if d&3 == 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if ah == 0 {
		goto y
	}
	ai = 1
	A = c + ai
	aj = 1022
	ak = 0
	B = d + ai
	if base.B2i32(B&3 == ak)|0 == ak {
		goto z
	}
	e = aj
	h = B
	f = A
	o = 1
d:
	if o == 0 {
		Q = f
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto A
	}
	if uint32(e) < 4 {
		s = e
		L = h
		t = f
		goto g
	}
	H = e
	q = h
	r = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	au = -2139062144
	if (16843008-I|I)&au != au {
		ax = H
		ay = q
		az = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	J = 4
	av = r + J
	aw = q + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = aw
		r = av
		goto B
	}
	s = K
	L = aw
	t = av
g:
	if s == 0 {
		Q = t
		goto f
	}
	ax = s
	ay = L
	az = t
C:
	N = ax
	O = ay
	u = az
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aA)
	if aA == 0 {
		goto E
	}
	P = 1
	aB = u + P
	aC = N - P
	if aC != 0 {
		N = aC
		O = O + P
		u = aB
		goto D
	}
	Q = aB
f:
	g = 0
	i = Q
b:
	if g != 0 {
		goto F
	}
G:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1023)) = uint8(aR)
	m.StepsLeft = b - 1
	aD = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	aE = c + aD
	if aD != 0 {
		goto H
	}
	S = aE
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 47 {
		aF = 8903129
		goto J
	}
	T = S
K:
	if T == c {
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aV)
M:
	aF = c
J:
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = aX
	goto k
w:
	s = z
	L = d
	t = c
	goto g
x:
	e = z
	h = d
	f = c
	o = 1
	goto d
y:
	g = z
	i = c
	goto b
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		g = aj
		i = A
		goto b
	}
	am = 2
	C = c + am
	an = 1021
	ao = 0
	D = d + am
	if base.B2i32(D&3 == ao)|0 != ao {
		e = an
		h = D
		f = C
		o = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ap)
	if ap == 0 {
		g = an
		i = C
		goto b
	}
	E = 3
	F = c + E
	aq = 1020
	ar = 0
	G = d + E
	if base.B2i32(G&E == ar)|0 != ar {
		e = aq
		h = G
		f = F
		o = 1
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	if as == 0 {
		g = aq
		i = F
		goto b
	}
	at = 4
	e = 1019
	h = d + at
	f = c + at
	o = 1
	goto d
A:
	g = e
	i = f
	goto b
E:
	g = N
	i = u
	goto b
F:
	base.MemoryFill(m, i, int32(0), g)
	goto G
H:
	v = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		T = v
		goto K
	}
	R = v - 1
	if uint32(c) < uint32(R) {
		v = R
		goto N
	}
	S = R
	goto I
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aU)
	goto M
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8955832
	w = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 114, 3, w, w, w, w, 8515931, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = n
	goto c
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	X = a6
	Y = a5
	goto v
}
func Fn6122(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, ab, c, u, v, ac, e, n, ad, ae, i, af, o, w, x int32
	var y, z, ag, ah, ai, A, B, p, C, aj, ak, D, q, E, F, al int32
	var G, H, I, am, j, J, K, L, an, N, O, ao, P, ap, aq, d int32
	var k, ar, as, Q, r, R, S, T, s, U, g, V, at, W, au, av int32
	var X, t, Y, Z, l, aw, ax, f, ay, az, aA, aB, aC int32
	_ = aB
	aa = m.G0
	h = aa - 16
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u & -9
	if u&2 == 0 {
		goto c
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		goto g
	}
	J = 1
	K = j - J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != J {
		goto h
	}
	N = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = L + K<<2
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = ao
j:
	m.StepsLeft = b - 1
	Fn6068(m, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if k != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto m
	}
	r = l0 + 468
n:
	R = -1
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = S + aq
	if uint32(T) < uint32(S) {
		goto o
	}
	s = T
p:
	U = s + 20
	if uint32(U) < uint32(s) {
		goto q
	}
	g = U
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(V == 0)|base.B2i32(uint32(g) < 1000001) != 0 {
		f = d
		goto b
	}
	if g != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8985647
	l = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 114, 3, l, l, l, l, 8515931, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = ax
b:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < az-aA {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = ad - ae
	if uint32(i) < 81 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	o = Fn5163(m, af, i-80)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto u
	}
	z = i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn5175(m, ag, e, z)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	ah = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto c
	}
	A = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = C + (aj - ak)
	if uint32(D) < uint32(C) {
		goto w
	}
	q = D
x:
	E = B + q
	if uint32(E) < uint32(B) {
		goto y
	}
	F = E
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == 5 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am | 2
	goto f
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	x = w + o
	if uint32(x) < uint32(w) {
		goto C
	}
	y = x
D:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	z = i - o
	goto v
C:
	y = -1
	goto D
a:
	m.StepsLeft = b
	return
w:
	q = A
	goto x
y:
	F = A
	goto z
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = q + G
	if uint32(H) < uint32(G) {
		goto E
	}
	I = H
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = I
	goto B
E:
	I = -1
	goto F
g:
	P = 0
	goto j
h:
	an = *(*int32)(unsafe.Add(a, uint32(L+j<<2-8)))
	N = an
	goto i
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if ar&2 != 0 {
		f = d
		goto b
	}
	goto l
m:
	r = k + 76
	goto n
o:
	s = R
	goto p
q:
	g = R
	goto r
s:
	at = base.I32_div_u_s(g, V)
	W = -1
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = Q + (au - av)
	if uint32(X) < uint32(Q) {
		goto G
	}
	t = X
H:
	Y = t + as
	if uint32(Y) < uint32(t) {
		goto I
	}
	Z = Y
J:
	if uint32(at) <= uint32(Z) {
		f = d
		goto b
	}
	goto t
G:
	t = W
	goto H
I:
	Z = W
	goto J
}
func Fn6127(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, i, g, h, p, w, x, y, z, A, B, e, d int32
	var C, D, E, F, G, H, I, J, q, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, al, j, am, an, ao, t, k, u, l, ap, aq int32
	var ar, v, as, at, au int32
	_, _, _, _, _ = z, N, P, W, aq
	n = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = o
	i = o
	g = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 32 {
		goto c
	}
	if 2 <= uint32((h-9)&255) {
		goto i
	}
	if h != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + p
j:
	t = g + 1
	if t < g {
		goto k
	}
	k = t
l:
	u = 1
	l = f + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap != 0 {
		f = l
		i = i + u
		g = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	aq = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = k
	goto g
m:
	m.StepsLeft = b - 1
	Fn6054(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	goto m
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + 1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if g < 5 {
		e = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		e = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < y-i {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 101 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D != 110 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 99 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if F != 111 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G != 100 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H != 105 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if I != 110 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if J != 103 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	P = Fn6095(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 61 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn6095(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aa - 34 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	}
	m.StepsLeft = b - 1
	Fn6054(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	if h != 13 {
		goto n
	}
	goto c
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	N = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn6054(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6067(m, l0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6129(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 39 {
		j = s
		goto f
	}
	v = s
	goto e
r:
	m.StepsLeft = b - 1
	Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6129(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 34 {
		j = r
		goto f
	}
	v = r
	goto e
k:
	k = 2147483647
	goto l
}
func Fn6237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, t, P, e, h, u, v, w, Q, i, R, j, S, x, y int32
	var T, z, k, l, A, B, c, n, U, V, W, X, o, C, D, E int32
	var Y, Z, aa, ab, f, ac, F, ad, ae, af, G, ag, p, H, d, q int32
	var ah, I, ai, aj, ak, al, am, an, ao, ap, J, K, r, aq, s, g int32
	var ar, L, as, at int32
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = base.I32_div_u_s(O<<8, t)
	if uint32(P) < uint32(N) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) <= uint32(u) {
		goto f
	}
	x = t
	y = u
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 2
	k = T + h<<(uint(z)%32)
	l = k + v<<(uint(z)%32)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == A {
		goto c
	}
	c = B
	n = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = base.I32_rem_u_s(U, e)
	if h == V {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	o = n
j:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		c = C
		n = o
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aa = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = base.I32_rem_u_s(f, ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(F) < uint32(ad) {
		goto m
	}
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ag + G<<2
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		s = p
		goto d
	}
	d = H
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != f {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, am, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
e:
	J = d + 4
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 0 {
		d = K
		q = J
		goto o
	}
	s = J
d:
	m.StepsLeft = b - 1
	g = Fn11736(m, 12, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(g))) = l1
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(s))) = g
		as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as + 1
		m.StepsLeft = b
		return L
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at + 1
	m.StepsLeft = b
	return 0
f:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn11739(m, Q, e<<3, 8993003, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = e << 2
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = S
	y = w
	goto g
a:
	m.StepsLeft = b
	return 0
r:
	base.MemoryFill(m, i+j, int32(0), j)
	goto s
i:
	o = c + 4
	goto j
k:
	m.StepsLeft = b - 1
	Y = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = base.I32_rem_u_s(f, ae)
	G = af
	goto n
b:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		s = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	m.StepsLeft = b
	return aq
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ak = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, H, I, q, r, J, K, s, L, t, k, d, N, u, O int32
	var P, v, Q, w, x, y, z, A, e, l, B, C, R, S, f, D int32
	var T, U, h, n, g, E, F, V, W, i, o, X, Y, G, Z, p int32
	var aa int32
	c = l2
	j = 0
	if l1 == j {
		goto d
	}
	if c != 0 {
		goto e
	}
	q = 0
f:
	if base.B2i32(0 <= l1)|c != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	t = 1
	if c != 0 {
		goto j
	}
	k = l1<<(uint(t)%32) | t
k:
	m.StepsLeft = a - 1
	d = Fn11736(m, k, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	H = Fn11737(m, 1, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = a
		return H
	}
a:
	m.StepsLeft = a
	return 0
e:
	q = base.B2i32(1431655766 <= uint32(l1))
	goto f
g:
	r = q
	goto h
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8547127)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 113, s, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	k = l1 * 3
	goto k
l:
	if c != 0 {
		goto n
	}
	u = 2147483647
o:
	if uint32(u) < uint32(l1) {
		goto p
	}
	w = 1
	x = l1 * 3
	if uint32(x) <= uint32(w) {
		goto q
	}
	y = x
r:
	z = 1
	if c != 0 {
		goto s
	}
	A = l1<<(uint(z)%32) | z
t:
	if d != 0 {
		goto u
	}
v:
	p = 1
c:
	if p != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	u = 1431655765
	goto o
p:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8547132)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 113, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	goto c
q:
	y = w
	goto r
s:
	A = y
	goto t
x:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8547132)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 116, G, G)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = 0
	goto c
u:
	if uint32(k) < uint32(A) {
		goto x
	}
	if l1 == 0 {
		i = d
		goto b
	}
	if l1 != 1 {
		goto y
	}
	g = d
	E = j
z:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+E))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(F&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(g)+1)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(W)
	if c == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+2)) = uint8(c)
	i = g + 3
b:
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(i-base.B2i32(l1 != o)&base.B2i32(c != o)))) = uint8(o)
	goto v
y:
	e = d
	l = j
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = l0 + l
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(C&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(C)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(S)
	if c != 0 {
		goto C
	}
	f = e + 2
D:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(B+1))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(D&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(D)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(U)
	if c != 0 {
		goto E
	}
	h = f + 2
F:
	n = l + 2
	if l1&-2 != n {
		e = h
		l = n
		goto B
	}
	if l1&1 == 0 {
		i = h
		goto b
	}
	g = h
	E = n
	goto z
C:
	*(*uint8)(unsafe.Add(b, uint32(e)+2)) = uint8(c)
	f = e + 3
	goto D
E:
	*(*uint8)(unsafe.Add(b, uint32(f)+2)) = uint8(c)
	h = f + 3
	goto F
A:
	i = g + 2
	goto b
w:
	m.StepsLeft = a
	return d
}
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, r, aF, aG, aH, aI, aJ, aK, aL, s, t, aM, B, ae, af int32
	var C, u, aN, d, aO, aP, aQ, h, aR, ag, aS, L, N, aT, aU, ah int32
	var aV, ai, v, O, P, aW, aX, aY, k, Q, aZ, aj, ak, a0, al, am int32
	var w, l, a1, an, a2, ao, x, f, D, E, R, S, a3, a4, a5, i int32
	var a6, ap, F, G, aq, ar, H, T, U, g, c, y, I, as, a7, at int32
	var au, a8, a9, av, ba, bb, bc, bd, be, bf, J, aw, ax, V, W, X int32
	var e, Y, bg, Z, aa, K, z, A, ay, az, bh, aA, j, n, bi, bj int32
	var bk, bl, bm, aB, bn, o, p, bo, aC int32
	var ab, bp, aD, ac, ad, bq, br int64
	_ = bg
	q = 0
	if l3 != 0 {
		goto t
	}
	r = q
u:
	if l0 == 0 {
		goto v
	}
	if l1 <= 0 {
		goto w
	}
	if l4 == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aG = Fn11544(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aL == 1) == 0 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = base.I64_extend_i32_u(l1)
	t = 0
	if s == t {
		d = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aM == 0 {
		d = t
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if uint64(bp) < uint64(ab) {
		d = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if B == 0 {
		u = B
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae < 2 {
		u = B
		goto g
	}
	aD = base.I64_extend_i32_u(ae)
	af = B
	ac = aD
	ad = aD<<2 - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(af+base.I32_wrap_i64(int64(uint64(ab)>>(uint(ad)%64)))&15<<2)))
	if C == 0 {
		u = C
		goto g
	}
	if 2 < uint64(ac) {
		af = C
		ac = ac - 1
		ad = ad - 4
		goto B
	}
	u = C
g:
	if u == 0 {
		d = t
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(ab)&15<<2)))
	d = aN
c:
	if d == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	h = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ag = Fn11546(m, aR, 14)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ag == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(ag)))
	if L == 0 {
		goto l
	}
	if h == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	N = Fn6358(m, h, L)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6271(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if N != 0 {
		w = N
		l = N
		goto h
	}
m:
	am = 0
	o = am
	p = am
b:
	m.StepsLeft = b - 1
	Fn6271(m, p)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aC = o
G:
	m.StepsLeft = b
	return aC
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = aE
	goto u
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	aI = Fn11696(m, 64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		aC = q
		goto G
	}
	goto z
A:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b
	return 0
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn6356(m, aO, l2, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = aP
	goto E
H:
	o = 0
	p = l
	goto b
d:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	aB = 1
	if l3 == 0 {
		o = aB
		p = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bn
	o = aB
	p = n
	goto b
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a2
K:
	if ao <= 0 {
		goto L
	}
	x = 0
	f = -1
	D = q
	E = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 0
	if base.B2i32(R == S)|base.B2i32(x < S) != 0 {
		i = S
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a3 <= x {
		i = 0
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+x<<2)))
	i = a5
n:
	if i == 0 {
		K = f
		z = D
		A = E
		goto i
	}
	if r != 0 {
		goto N
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G <= F {
		goto P
	}
	aq = F
	ar = F
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = ap + 8 + H*24
	U = aq
	g = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = w + U*24
	y = U
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I == 2 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a7 <= H {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if au < at {
		V = y
		W = g
		goto p
	}
	if at != au {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a8 == a9 {
		goto U
	}
	av = 1
V:
	if av == I {
		goto W
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if ba&1 != 0 {
		ax = g
		goto q
	}
	e = -1
e:
	if f < e {
		goto X
	}
	Y = f
Y:
	bg = base.B2i32(e <= f)
	if e <= f {
		goto Z
	}
	Z = i
aa:
	if e <= f {
		goto ab
	}
	aa = 1
ac:
	if e <= f {
		goto ad
	}
	if a1&1 == 0 {
		j = i
		n = l
		goto d
	}
	K = Y
	z = Z
	A = aa
i:
	ay = x + 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az == 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bh
af:
	if ay < aA {
		x = ay
		f = K
		D = z
		E = A
		goto M
	}
	if A == 0 {
		goto H
	}
	j = z
	n = l
	goto d
l:
	if h != 0 {
		w = h
		l = h
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah == 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aV
ah:
	if ai <= 0 {
		goto m
	}
	v = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = 0
	if base.B2i32(O == P)|base.B2i32(v < P) != 0 {
		k = P
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if aW <= v {
		k = 0
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<2)))
	k = aY
r:
	if k != 0 {
		goto aj
	}
ak:
	aj = v + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a0
am:
	if aj < al {
		v = aj
		goto ai
	}
	goto m
F:
	w = L
	l = q
	goto h
ag:
	ai = -1
	goto ah
aj:
	Q = 0
	if r == Q {
		j = k
		n = Q
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ == r {
		j = k
		n = Q
		goto d
	}
	goto ak
al:
	al = -1
	goto am
J:
	ao = -1
	goto K
L:
	o = 0
	p = l
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 != r {
		K = f
		z = D
		A = E
		goto i
	}
	goto O
P:
	e = 0
	goto e
an:
	e = X
	goto e
j:
	goto an
p:
	if V < G {
		aq = V
		ar = W
		H = H + 1
		goto Q
	}
	X = W
	goto j
ao:
	V = y + 1
	W = ax
	goto p
T:
	as = y + 1
	if as < G {
		c = c + 24
		y = as
		goto S
	}
	X = g
	goto j
q:
	goto ao
o:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	switch bb {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
s:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bf&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
U:
	bq = *(*int64)(unsafe.Add(a, uint32(c+24)))
	br = *(*int64)(unsafe.Add(a, uint32(T)+16))
	av = base.B2i32(bq != br)
	goto V
W:
	ax = g + 1
	goto q
k:
	aw = y + 1
	if aw < G {
		U = aw
		g = J
		goto R
	}
	X = J
	goto j
f:
	J = g + 1
	goto k
ap:
	switch I {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto f
	}
aq:
	if I == 1 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bc&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
ar:
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if be != 2 {
		goto s
	}
	goto f
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bd != 2 {
		goto f
	}
	goto s
X:
	Y = e
	goto Y
Z:
	Z = D
	goto aa
ab:
	aa = E
	goto ac
ad:
	K = Y
	z = Z
	A = aa
	goto i
ae:
	aA = -1
	goto af
I:
	o = 0
	p = n
	goto b
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var f, w, x, g, U, V, y, z, e, A, n, W, B, C, D, o int32
	var p, X, q, E, F, h, i, j, k, Y, G, Z, aa, H, ab, I int32
	var c, ac, J, r, K, L, d, N, ad, O, s, t, P, u, Q, R int32
	var v, l, S, T int32
	f = l2
	if l1 != 0 {
		w = 32
	} else {
		w = 0
	}
	x = l4&192 | w
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l3 <= 30 {
		U = x | l3&31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(U)
		c = g + 1
	} else {
		V = x | 31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(V)
		y = -1
		z = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = y + 1
			A = int32(uint32(z) >> 7)
			if A != 0 {
				y = e
				z = A
				continue
			}
			break
			break
		}
		n = e + g
		W = l3 & 127
		*(*uint8)(unsafe.Add(b, uint32(n+1))) = uint8(W)
		if e == 0 {
		} else {
			B = e & 3
			if B != 0 {
				C = 0
				D = l3
				o = C
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					p = int32(uint32(D) >> 7)
					X = p | 128
					*(*uint8)(unsafe.Add(b, uint32(o+n))) = uint8(X)
					q = o - 1
					if C-B != q {
						D = p
						o = q
						continue
					}
					break
					break
				}
				E = p
				F = e + q
			} else {
				E = l3
				F = e
			}
			if uint32(e) < 4 {
			} else {
				h = E
				i = F - 3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					j = i + g
					k = 128
					Y = int32(uint32(h)>>14) | k
					*(*uint8)(unsafe.Add(b, uint32(j+2))) = uint8(Y)
					G = 3
					Z = int32(uint32(h)>>7) | k
					*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(Z)
					aa = int32(uint32(h)>>21) | k
					*(*uint8)(unsafe.Add(b, uint32(j+1))) = uint8(aa)
					H = int32(uint32(h) >> 28)
					ab = H | k
					*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ab)
					I = 4
					if I < i+G {
						h = H
						i = i - I
						continue
					}
					break
					break
				}
			}
		}
		c = n + 2
	}
	if l1 == 2 {
		ac = 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ac)
		*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
		m.StepsLeft = a
		return
	}
	if 128 <= f {
		J = 0
		r = 1
		K = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			L = 1
			d = J + L
			N = int32(uint32(K) >> 8)
			if N != 0 {
				J = d
				r = r + L
				K = N
				continue
			}
			break
			break
		}
		ad = d | 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ad)
		if d&3 != 0 {
			O = 0
			s = f
			t = O
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*uint8)(unsafe.Add(b, uint32(t+(d+c)))) = uint8(s)
				P = int32(uint32(s) >> 8)
				u = t - 1
				if O-r&3 != u {
					s = P
					t = u
					continue
				}
				break
				break
			}
			Q = P
			R = d + u
		} else {
			Q = f
			R = d
		}
		if 3 <= uint32(d-1) {
			v = Q
			l = R - 3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				S = 16711935
				*(*int32)(unsafe.Add(b, uint32(l+c))) = base.I32_rotr(v, int32(24))&S | base.I32_rotr(v&S, int32(8))
				T = 4
				if T < l+3 {
					v = 0
					l = l - T
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(l0))) = d + c + 1
		m.StepsLeft = a
		return
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
	m.StepsLeft = a
	return
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b8, r, c, b9, ca, aB, cb, d, aC, aD, aE, aF, s, cc, cd int32
	var aG, ce, cf, O, P, Q, R, e, S, aH, T, U, V, aI, cg, t int32
	var aJ, ch, aK, aL, aM, aN, aO, u, aP, W, f, g, h, aQ, X, aR int32
	var aS, aT, aU, aV, aW, Y, Z, aX, aa, aY, ab, aZ, ac, a0, ad, a1 int32
	var ae, af, a2, a3, a4, v, w, x, y, l, z, a5, a6, a7, ag, a8 int32
	var a9, ba, ah, bb, A, B, C, ai, bc, bd, be, bf, aj, bg, bh, bi int32
	var bj, bk, ak, bl, al, bm, D, am, bn, bo, n, o, ci, cj, bp, bq int32
	var br, ck, bs, cl, bt, an, bu, bv, bw, cm, bx, cn, by, bz, ao, i int32
	var j, k, bA, ap, bB, bC, bD, bE, bF, bG, aq, ar, bH, as, bI, at int32
	var bJ, au, bK, av, bL, bM, aw, bN, bO, bP, E, F, G, H, p, I int32
	var bQ, bR, bS, ax, bT, bU, bV, bW, bX, J, K, L, ay, bY, bZ, b0 int32
	var b1, az, b2, b3, b4, b5, aA, b6, b7, co, N int32
	q = 0
	b8 = m.G0
	r = b8 - 128
	m.G0 = r
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	b9 = Fn6502(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if b9 == 0 {
		N = q
		goto c
	}
	if 33 <= uint32(c) {
		goto e
	}
	d = r
f:
	if c != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = 0
	if c <= ao {
		goto a
	}
	if 4 <= uint32(c) {
		goto h
	}
	F = by
	G = d
	H = bz
	p = c
	I = ao
i:
	if p&1 != 0 {
		goto j
	}
	bT = F
	bU = G
	bV = H
	bW = I
	bX = p
k:
	if p == 1 {
		goto a
	}
	J = bT
	K = bU
	L = bV
	ay = bW
	bY = bX
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = bZ - ay
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b0 - b1
	az = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(K+az)))
	b3 = base.B2i32(uint32(b0) < uint32(b1)) + base.B2i32(uint32(bZ) < uint32(ay))
	b4 = b2 - b3
	b5 = *(*int32)(unsafe.Add(a, uint32(L+az)))
	*(*int32)(unsafe.Add(a, uint32(J+az))) = b4 - b5
	aA = 8
	b6 = bY - 2
	if b6 != 0 {
		J = J + aA
		K = K + aA
		L = L + aA
		ay = base.B2i32(uint32(b4) < uint32(b5)) + base.B2i32(uint32(b2) < uint32(b3))
		bY = b6
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	b7 = 1
	if d == r {
		N = b7
		goto c
	}
	m.StepsLeft = b - 1
	Fn11740(m, d, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	N = b7
c:
	m.G0 = r + 128
	m.StepsLeft = b
	return N
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	aB = Fn11736(m, c<<2, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if aB == 0 {
		N = q
		goto c
	}
	d = aB
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != 0 {
		goto m
	}
	aD = d
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 0 {
		goto o
	}
	aF = d
p:
	s = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = 1
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = s
	R = d
	S = s
	T = q
	V = q
	O = P
	Q = R
	e = S
	aH = T
	U = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 2
	cg = *(*int32)(unsafe.Add(a, uint32(aD+U<<(uint(aI)%32))))
	t = 31
	aJ = cg & ((e + (s - cd)) >> (uint(t) % 32))
	ch = *(*int32)(unsafe.Add(a, uint32(aF+O<<(uint(aI)%32))))
	aK = ch & ((e + (s - cc)) >> (uint(t) % 32))
	aL = aH + aK
	aM = aJ + aL
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	aN = base.B2i32(uint32(aL) < uint32(aK)) + base.B2i32(uint32(aM) < uint32(aJ))
	aO = e + 1
	if c != aO {
		P = int32(uint32(e+(aG-ce))>>(uint(t)%32)) + O
		R = Q + 4
		S = aO
		T = aN
		V = int32(uint32(e+(aG-cf))>>(uint(t)%32)) + U
		O = P
		Q = R
		e = S
		aH = T
		U = V
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = 0
	if c <= W {
		goto r
	}
	if 4 <= uint32(c) {
		goto s
	}
	w = u
	x = d
	y = aP
	l = c
	z = W
t:
	if l&1 != 0 {
		goto u
	}
	a8 = w
	a9 = x
	ba = y
	ah = z
	bb = l
v:
	if l == 1 {
		al = ah
		goto d
	}
	A = a8
	B = a9
	C = ba
	ai = ah
	bc = bb
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	be = bd - ai
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = be - bf
	aj = 4
	bg = *(*int32)(unsafe.Add(a, uint32(B+aj)))
	bh = base.B2i32(uint32(be) < uint32(bf)) + base.B2i32(uint32(bd) < uint32(ai))
	bi = bg - bh
	bj = *(*int32)(unsafe.Add(a, uint32(C+aj)))
	*(*int32)(unsafe.Add(a, uint32(A+aj))) = bi - bj
	bk = base.B2i32(uint32(bi) < uint32(bj)) + base.B2i32(uint32(bg) < uint32(bh))
	ak = 8
	bl = bc - 2
	if bl != 0 {
		A = A + ak
		B = B + ak
		C = C + ak
		ai = bk
		bc = bl
		goto w
	}
	al = bk
d:
	bm = al
x:
	D = aN - bm
	am = D ^ -1
	bn = 0
	if c != 1 {
		goto y
	}
	bu = bn
z:
	bv = bu << 2
	bw = u + bv
	cm = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bv + d
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cm&am | cn&D
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	goto a
m:
	aD = aC
	goto n
o:
	aF = aE
	goto p
r:
	bm = 0
	goto x
s:
	f = u
	g = d
	h = aP
	aQ = c
	X = W
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = aR - X
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS - aT
	aU = 4
	aV = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	if uint32(aR) < uint32(X) {
		goto B
	}
	aW = 0
C:
	Y = aV + (aW - base.B2i32(uint32(aS) < uint32(aT)))
	Z = 4
	aX = *(*int32)(unsafe.Add(a, uint32(h+Z)))
	*(*int32)(unsafe.Add(a, uint32(f+aU))) = Y - aX
	aa = 8
	aY = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	ab = aY - base.B2i32(uint32(Y) < uint32(aX)) - base.B2i32(uint32(aV) < uint32(Y))
	aZ = *(*int32)(unsafe.Add(a, uint32(h+aa)))
	*(*int32)(unsafe.Add(a, uint32(f+aa))) = ab - aZ
	ac = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(g+ac)))
	ad = a0 - base.B2i32(uint32(ab) < uint32(aZ)) - base.B2i32(uint32(aY) < uint32(ab))
	a1 = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	*(*int32)(unsafe.Add(a, uint32(f+ac))) = ad - a1
	ae = base.B2i32(uint32(a0) < uint32(ad)) + base.B2i32(uint32(ad) < uint32(a1))
	af = 16
	a2 = f + af
	a3 = h + af
	a4 = g + af
	v = aQ - Z
	if uint32(Z) <= uint32(v) {
		f = a2
		g = a4
		h = a3
		aQ = v
		X = ae
		goto A
	}
	if v == 0 {
		al = ae
		goto d
	}
	w = a2
	x = a4
	y = a3
	l = v
	z = ae
	goto t
B:
	aW = -1
	goto C
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = a5 - z
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 - a7
	ag = 4
	a8 = w + ag
	a9 = x + ag
	ba = y + ag
	ah = base.B2i32(uint32(a6) < uint32(a7)) + base.B2i32(uint32(a5) < uint32(z))
	bb = l - 1
	goto v
y:
	bo = bn
	n = d
	o = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ci&am | cj&D
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	bq = 4
	br = o + bq
	ck = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = n + bq
	cl = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ck&am | cl&D
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	bt = 8
	an = bo + 2
	if c&-2 != an {
		bo = an
		n = n + bt
		o = o + bt
		goto D
	}
	if c&1 == 0 {
		goto a
	}
	bu = an
	goto z
h:
	i = by
	j = d
	k = bz
	bA = c
	ap = ao
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = bB - ap
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bC - bD
	bE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(j+bE)))
	if uint32(bB) < uint32(ap) {
		goto F
	}
	bG = 0
G:
	aq = bF + (bG - base.B2i32(uint32(bC) < uint32(bD)))
	ar = 4
	bH = *(*int32)(unsafe.Add(a, uint32(k+ar)))
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = aq - bH
	as = 8
	bI = *(*int32)(unsafe.Add(a, uint32(j+as)))
	at = bI - base.B2i32(uint32(aq) < uint32(bH)) - base.B2i32(uint32(bF) < uint32(aq))
	bJ = *(*int32)(unsafe.Add(a, uint32(k+as)))
	*(*int32)(unsafe.Add(a, uint32(i+as))) = at - bJ
	au = 12
	bK = *(*int32)(unsafe.Add(a, uint32(j+au)))
	av = bK - base.B2i32(uint32(at) < uint32(bJ)) - base.B2i32(uint32(bI) < uint32(at))
	bL = *(*int32)(unsafe.Add(a, uint32(k+au)))
	*(*int32)(unsafe.Add(a, uint32(i+au))) = av - bL
	bM = base.B2i32(uint32(bK) < uint32(av)) + base.B2i32(uint32(av) < uint32(bL))
	aw = 16
	bN = i + aw
	bO = k + aw
	bP = j + aw
	E = bA - ar
	if uint32(ar) <= uint32(E) {
		i = bN
		j = bP
		k = bO
		bA = E
		ap = bM
		goto E
	}
	if E == 0 {
		goto a
	}
	F = bN
	G = bP
	H = bO
	p = E
	I = bM
	goto i
F:
	bG = -1
	goto G
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	bR = bQ - I
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bR - bS
	ax = 4
	bT = F + ax
	bU = G + ax
	bV = H + ax
	bW = base.B2i32(uint32(bR) < uint32(bS)) + base.B2i32(uint32(bQ) < uint32(I))
	bX = p - 1
	goto k
}
func Fn6632(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ai, e, l, v, h, w, c, x, n, y, z, A, B, f, C, o int32
	var aj, ak, al, am, p, D, E, F, G, H, q, I, an, J, K, L int32
	var N, r, d, g, s, O, P, Q, ao, R, S, ap, T, U, V, W int32
	var X, Y, Z, i, aa, j, ab, aq, ac, ad, ar, ae, af, t, ag, k int32
	var u, ah int64
	ai = m.G0
	e = ai - 16
	u = l1
	l = 7
	v = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(b, uint32(e+8+l))) = uint8(h)
	w = 1
	c = v + w
	ah = int64(uint64(u) >> 8)
	if ah != 0 {
		u = ah
		l = l - w
		v = c
		goto d
	}
	if c != 0 {
		goto e
	}
	if l0 == 0 {
		k = 1
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(ao)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return k
c:
	if c == 1 {
		k = s
		goto a
	}
	Y = 2
	Z = U
	i = X - Y
	aa = V
	j = W - Y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	ac = 255
	ad = aa + (aq^d)&ac
	*(*uint8)(unsafe.Add(b, uint32(j+ab))) = uint8(ad)
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ae = 8
	af = (ar^d)&ac + int32(uint32(ad)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(af)
	t = 2
	ag = Z - t
	if ag != 0 {
		Z = ag
		i = i - t
		aa = int32(uint32(af) >> (uint(ae) % 32))
		j = j - t
		goto f
	}
	k = s
	goto a
g:
	R = c - 1
	S = Q + R
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	T = P + (ap ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(T)
	U = R
	V = int32(uint32(T) >> 8)
	W = S
	X = e + 15
	goto c
e:
	if l2 == 0 {
		goto h
	}
	n = 255
	if 128 < uint32(h&n) {
		goto i
	}
	if h&255 != 128 {
		goto j
	}
	if 2 <= uint32(c) {
		goto k
	}
	r = 0
l:
	d = 0 - r
	g = r
b:
	s = g + c
	if l0 == 0 {
		k = s
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(d)
	O = 1
	P = d & O
	Q = l0 + g
	if c&O != 0 {
		goto g
	}
	U = c
	V = P
	W = Q + c
	X = e + 16
	goto c
h:
	x = 0
	d = x
	g = base.B2i32(base.I32_extend8_s(h) < x)
	goto b
i:
	d = n
	g = 1
	goto b
j:
	d = n
	g = 0
	goto b
k:
	y = c - 1
	z = 3
	A = y & z
	B = 0
	if uint32(z) <= uint32(c-2) {
		goto m
	}
	F = B
	G = 1
n:
	H = A
	q = G + e - c + 16
	I = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	J = I | an
	K = 1
	L = H - K
	if L != 0 {
		H = L
		q = q + K
		I = J
		goto o
	}
	N = J
p:
	r = base.B2i32(N != 0)
	goto l
m:
	f = e - c + 20
	C = B
	o = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	p = aj | (ak | (al | (C | am)))
	D = 4
	E = o + D
	if y&-4 != E {
		f = f + D
		C = p
		o = E
		goto q
	}
	if A == 0 {
		N = p
		goto p
	}
	F = p
	G = o + 5
	goto n
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, p, ar, as, G, at, au, av, H, aw, I, J, K, h, c int32
	var q, ax, L, ay, N, az, O, aA, aB, P, aC, aD, Q, j, R, S int32
	var T, U, V, w, x, W, X, Y, Z, aa, r, s, l, g, t, n int32
	var ab, y, ac, z, ad, e, d, k, A, aE, ae, aF, aG, B, aH, af int32
	var ag, ah, aI, aJ, aK, C, aL, ai, D, E, aM, aN, aO, aP, u, i int32
	var F, aj, ak, aQ, al, aR, am, an, ao, aS, ap, aT, v, o int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	p = l2 & 7
	switch p - 2 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
j:
	if l1 == 0 {
		o = 0
		goto f
	}
	if base.B2i32(p == 3)|base.B2i32(4 < uint32(p)) != 0 {
		o = -1
		goto f
	}
	I = l0 + l1
	J = 1
	K = l3 & J
	h = l1
	c = l0
	q = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch p - J {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	if h <= 0 {
		goto s
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Q & 255
	if 0 <= Q {
		r = j
		s = 1
		goto g
	}
	if j&224 == 192 {
		goto t
	}
	if j&240 == 224 {
		goto u
	}
	if j&248 != 240 {
		goto v
	}
	if uint32(h) < 4 {
		goto w
	}
	x = -3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if W&192 != 128 {
		l = x
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < X {
		l = x
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < Y {
		l = x
		goto d
	}
	Z = W<<12&258048 | j<<18&1835008
	if uint32(Z-1114112) < 4293918720 {
		goto x
	}
	aa = 63
	r = Y&aa | X&aa<<6 | Z
	s = 4
g:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = r
	l = s
d:
	g = l
a:
	if g < 0 {
		goto e
	}
	t = h - g
	n = c + g
h:
	if l0 == c {
		goto y
	}
	ab = 0
z:
	if K != 0 {
		goto A
	}
	y = 0
B:
	if n == I {
		goto C
	}
	ac = y
D:
	if K != 0 {
		goto E
	}
	z = y
F:
	if l2&8 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ap = Fn6852(m, aS, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ap < 0 {
		goto e
	}
	v = ap + q
k:
	if n != I {
		h = t
		c = n
		q = v
		goto o
	}
	o = v
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return o
e:
	o = -1
	goto f
m:
	if l1&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8633268)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 129, H, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
n:
	if l1&3 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8633268)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 133, G, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		o = -1
		goto f
	}
b:
	m.StepsLeft = b
	return 0
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	t = h
	n = c + 1
	goto h
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = aB << 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P | aC
	t = h
	n = c + 2
	goto h
r:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = ax << 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = ay<<16 | L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = az<<8 | N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | aA
	t = h
	n = c + 4
	goto h
s:
	g = 0
	goto a
t:
	if h == 1 {
		goto H
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R&192 != 128 {
		goto I
	}
	S = j << 6 & 1984
	if uint32(S) < 128 {
		goto J
	}
	r = R&63 | S
	s = 2
	goto g
H:
	g = -1
	goto a
I:
	g = -3
	goto a
J:
	g = -4
	goto a
u:
	if uint32(h) < 3 {
		goto K
	}
	T = -3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if U&192 != 128 {
		l = T
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < V {
		l = T
		goto d
	}
	w = U<<6&4032 | j<<12&61440
	if uint32(w) < 2048 {
		goto L
	}
	if w&63488 != 55296 {
		goto M
	}
	g = -2
	goto a
K:
	g = -1
	goto a
L:
	g = -4
	goto a
M:
	r = w | V&63
	s = 3
	goto g
v:
	g = -2
	goto a
w:
	g = -1
	goto a
x:
	g = -4
	goto a
y:
	ab = 32
	goto z
A:
	y = ab
	goto B
C:
	ac = 64
	goto D
E:
	z = ac
	goto F
G:
	ad = 6
	e = f + ad
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != 0 {
		goto N
	}
	if 128 <= uint32(d) {
		k = 4
		goto l
	}
	i = 1
c:
	if i < 0 {
		goto e
	}
	if i == 0 {
		v = q
		goto k
	}
	F = e
	aj = q
	ak = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	m.StepsLeft = b - 1
	al = Fn6852(m, aQ, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if al < 0 {
		goto e
	}
	am = 1
	an = aj + al
	ao = ak - am
	if ao != 0 {
		F = F + am
		aj = an
		ak = ao
		goto O
	}
	v = an
	goto k
l:
	if uint32(d) <= 2047 {
		goto P
	}
	if uint32(d) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(d) {
		goto R
	}
	C = 4
	aL = base.B2i32(uint32(k) < uint32(C))
	if uint32(k) < uint32(C) {
		goto S
	}
	ai = C
T:
	if base.B2i32(e == 0)|aL != 0 {
		u = ai
		goto i
	}
	D = 63
	E = 128
	aM = d&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aM)
	aN = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aN)
	aO = int32(uint32(d)>>6)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aO)
	aP = int32(uint32(d)>>12)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aP)
	u = 4
i:
	i = u
	goto c
N:
	if 127 < uint32(d) {
		k = ad
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	i = 1
	goto c
P:
	A = 2
	aE = base.B2i32(uint32(k) < uint32(A))
	if uint32(k) < uint32(A) {
		goto U
	}
	ae = A
V:
	if base.B2i32(e == 0)|aE != 0 {
		u = ae
		goto i
	}
	aF = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	i = 2
	goto c
U:
	ae = -1
	goto V
Q:
	if d&63488 == 55296 {
		goto W
	}
	B = 3
	aH = base.B2i32(uint32(k) < uint32(B))
	if uint32(k) < uint32(B) {
		goto X
	}
	af = B
Y:
	if base.B2i32(e == 0)|aH != 0 {
		u = af
		goto i
	}
	ag = 63
	ah = 128
	aI = d&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aI)
	aJ = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	aK = int32(uint32(d)>>6)&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aK)
	i = 3
	goto c
W:
	i = -2
	goto c
X:
	af = -1
	goto Y
R:
	i = -2
	goto c
S:
	ai = -1
	goto T
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, c, i, l, J, K, t, L, u, v, n, w, N, O, o int32
	var f, P, Q, R, S, T, U, V, W, X, e, Y, Z, aa, ab, ac int32
	var x, ad, ae, y, af, z, g, p, q, ag, ah, ai, d, aj, A, h int32
	var r, ak, al, am, j, an, ao, ap, aq, ar, B, as, C, D, E, at int32
	var F, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, H, aE, s int32
	_ = aq
	k = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = c + 8
	if l == k {
		goto h
	}
	u = 1048576
	if u <= l2 {
		goto i
	}
	v = l2
j:
	n = 0
	m.StepsLeft = b - 1
	w = Fn6658(m, l, c+12, v, 13225576, l4, l5, l6, l7, n, n, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w <= 0 {
		goto k
	}
l:
	o = w
m:
	if o <= 0 {
		s = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	W = Fn6861(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aa = Fn6646(m, Y, Z-i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac - i
	if x != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af
s:
	if 0 < z {
		goto t
	}
u:
	m.StepsLeft = b - 1
	au = Fn6864(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6264(m, aw, 3208)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	s = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8556248)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 786690, t, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		o = 0
		goto m
	}
a:
	m.StepsLeft = b
	return 0
i:
	v = u
	goto j
k:
	m.StepsLeft = b - 1
	Fn6643(m, l, 13225576)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn6645(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6264(m, R, 3207)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn11740(m, T, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, f, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6264(m, aA, 3209)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, G, 8611637)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524554, H, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = G
	goto c
b:
	m.StepsLeft = b - 1
	Fn6639(m, e, 13225512)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
d:
	if e == 0 {
		goto e
	}
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ae, i, x)
	goto q
r:
	z = -1
	goto s
t:
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		d = q
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag <= g {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	d = ai
f:
	if d == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj
x:
	if 0 < A {
		goto y
	}
z:
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
B:
	if D < F {
		g = D
		goto v
	}
	goto u
w:
	A = -1
	goto x
y:
	h = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(h < r) != 0 {
		j = r
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= h {
		j = 0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	j = am
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ao = Fn6261(m, an, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn6267(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = h + 1
	if d == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	C = as
E:
	if B < C {
		h = B
		goto C
	}
	goto z
D:
	C = -1
	goto E
A:
	F = -1
	goto B
}
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, f, bT, bU, bV, k, bW, bX, bY, s, bZ, b0, af, b1, ag int32
	var ah, J, t, K, ai, b2, g, aj, h, i, b3, b4, ak, al, u, L int32
	var am, p, b5, o, an, b6, c, v, ao, w, ap, N, aq, l, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, O, b7, aE, aF, aG int32
	var aH, x, b8, aI, aJ, aK, b9, d, y, aL, z, aM, P, aN, n, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, ca, a1, a2 int32
	var a3, a4, A, cb, a5, a6, j, a7, q, a8, cc, e, B, a9, C, ba int32
	var R, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, S int32
	var cd, bp, bq, br, bs, D, ce, bt, bu, bv, bw, bx, cf, by, bz, cg int32
	var bA, r, ch, bB, ci, bC, bD, cj, bE, ck, bF, bG, cl, T, bH, E int32
	var cm, F, U, cn, bI, V, bJ, co, cp, W, bK, cq, bL, X, cr, G int32
	var Y, H, Z, bM, aa, bN, cs, ct, ab, ac, bO, ad, cu, cv, ae, cw int32
	var cx, bP, bQ, bR int32
	_, _, _ = b8, cb, ce
	I = 0
	bS = m.G0
	f = bS - 32
	m.G0 = f
	if l1 == l2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k == 0 {
		W = I
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = bX + bY + 4
	m.StepsLeft = b - 1
	bZ = Fn6502(m, k, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		W = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	if s <= 0 {
		goto c
	}
	af = s << 2
	if af == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryFill(m, b1, int32(0), af)
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 < ag {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < E {
		goto j
	}
	bJ = E
k:
	if bJ == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	co = Fn6920(m, l0, k, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	W = co
b:
	if l4 != 0 {
		goto n
	}
d:
	bR = W
o:
	m.G0 = f + 32
	m.StepsLeft = b
	return bR
g:
	m.StepsLeft = b - 1
	bT = Fn6922(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		bR = bT
		goto o
	}
a:
	m.StepsLeft = b
	return 0
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ag
	t = 0
	K = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = t | 1
	if J != ai {
		goto q
	}
	g = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < aj {
		goto s
	}
	T = J
t:
	bH = t + 2
	if bH < T {
		J = T
		t = bH
		K = K + 8
		goto p
	}
	goto i
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	g = b2
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(ah+t<<2)))
	i = g ^ h
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = 0
	al = aj
	u = ak
	L = ak
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = u + b4
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if al != L+1 {
		goto v
	}
	o = 0
w:
	an = 0
	b6 = m.G0
	c = b6 - 32
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	v = o & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	ao = 2
	w = o << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v ^ w
	ap = 1
	N = v << (uint(ap) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w ^ N
	aq = v ^ N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq ^ w
	l = 28
	ar = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>4)&l)))
	as = int32(uint32(g) >> (uint(ap) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(c+as&l)))
	au = 7
	av = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>(uint(au)%32))&l)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>10)&l)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>13)&l)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>16)&l)))
	az = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>19)&l)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>22)&l)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>25)&l)))
	aC = int32(uint32(ar)>>26) ^ int32(uint32(at)>>29) ^ int32(uint32(av)>>23) ^ int32(uint32(aw)>>20) ^ int32(uint32(ax)>>17) ^ int32(uint32(ay)>>14) ^ int32(uint32(az)>>11) ^ int32(uint32(aA)>>8) ^ int32(uint32(aB)>>5)
	aD = 12
	O = *(*int32)(unsafe.Add(a, uint32(c|int32(uint32(g)>>(uint(l)%32))&aD)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+g&au<<(uint(ao)%32))))
	aE = b7 ^ at<<3 ^ ar<<6 ^ av<<9 ^ aw<<(uint(aD)%32) ^ ax<<15 ^ ay<<18 ^ az<<21 ^ aA<<24 ^ aB<<27
	if o&1073741824 == an {
		goto x
	}
	aF = g ^ O
	aG = int32(uint32(aF)>>2) ^ aC
	aH = aF<<30 ^ aE
y:
	x = 0
	b8 = base.B2i32(x <= o)
	if x <= o {
		goto z
	}
	aI = as
A:
	*(*int32)(unsafe.Add(a, uint32(f|12))) = aG ^ aI
	if x <= o {
		goto B
	}
	aJ = g << 31
C:
	*(*int32)(unsafe.Add(a, uint32(f|8))) = aH ^ aJ
	aK = 0
	b9 = m.G0
	d = b9 - 32
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	y = p & 1073741823
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	aL = 2
	z = p << (uint(aL) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y ^ z
	aM = 1
	P = y << (uint(aM) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z ^ P
	aN = y ^ P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN ^ z
	n = 28
	aO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>4)&n)))
	aP = int32(uint32(h) >> (uint(aM) % 32))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+aP&n)))
	aR = 7
	aS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>(uint(aR)%32))&n)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>10)&n)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>13)&n)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>16)&n)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>19)&n)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>22)&n)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>25)&n)))
	aZ = int32(uint32(aO)>>26) ^ int32(uint32(aQ)>>29) ^ int32(uint32(aS)>>23) ^ int32(uint32(aT)>>20) ^ int32(uint32(aU)>>17) ^ int32(uint32(aV)>>14) ^ int32(uint32(aW)>>11) ^ int32(uint32(aX)>>8) ^ int32(uint32(aY)>>5)
	a0 = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d|int32(uint32(h)>>(uint(n)%32))&a0)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+h&aR<<(uint(aL)%32))))
	a1 = ca ^ aQ<<3 ^ aO<<6 ^ aS<<9 ^ aT<<(uint(a0)%32) ^ aU<<15 ^ aV<<18 ^ aW<<21 ^ aX<<24 ^ aY<<27
	if p&1073741824 == aK {
		goto D
	}
	a2 = h ^ Q
	a3 = int32(uint32(a2)>>2) ^ aZ
	a4 = a2<<30 ^ a1
E:
	A = 0
	cb = base.B2i32(A <= p)
	if A <= p {
		goto F
	}
	a5 = aP
G:
	*(*int32)(unsafe.Add(a, uint32(f|4))) = a3 ^ a5
	if A <= p {
		goto H
	}
	a6 = h << 31
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 ^ a6
	j = 28
	a7 = 24
	q = o ^ p
	a8 = 0
	cc = m.G0
	e = cc - 32
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	B = q & 1073741823
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	a9 = 2
	C = q << (uint(a9) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B ^ C
	ba = 1
	R = B << (uint(ba) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C ^ R
	bb = B ^ R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bb ^ C
	bc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>4)&j)))
	bd = int32(uint32(i) >> (uint(ba) % 32))
	be = *(*int32)(unsafe.Add(a, uint32(e+bd&j)))
	bf = 7
	bg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>(uint(bf)%32))&j)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>10)&j)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>13)&j)))
	bj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>16)&j)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>19)&j)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>22)&j)))
	bm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>25)&j)))
	bn = int32(uint32(bc)>>26) ^ int32(uint32(be)>>29) ^ int32(uint32(bg)>>23) ^ int32(uint32(bh)>>20) ^ int32(uint32(bi)>>17) ^ int32(uint32(bj)>>14) ^ int32(uint32(bk)>>11) ^ int32(uint32(bl)>>8) ^ int32(uint32(bm)>>5)
	bo = 12
	S = *(*int32)(unsafe.Add(a, uint32(e|int32(uint32(i)>>(uint(j)%32))&bo)))
	cd = *(*int32)(unsafe.Add(a, uint32(e+i&bf<<(uint(a9)%32))))
	bp = cd ^ be<<3 ^ bc<<6 ^ bg<<9 ^ bh<<(uint(bo)%32) ^ bi<<15 ^ bj<<18 ^ bk<<21 ^ bl<<(uint(a7)%32) ^ bm<<27
	if q&1073741824 == a8 {
		goto J
	}
	bq = i ^ S
	br = int32(uint32(bq)>>2) ^ bn
	bs = bq<<30 ^ bp
K:
	D = 0
	ce = base.B2i32(D <= q)
	if D <= q {
		goto L
	}
	bt = bd
M:
	*(*int32)(unsafe.Add(a, uint32(f+j))) = br ^ bt
	if D <= q {
		goto N
	}
	bu = i << 31
O:
	*(*int32)(unsafe.Add(a, uint32(f+a7))) = bs ^ bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	by = bv ^ (bw ^ (bx ^ cf))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = bv ^ (bw ^ (bz ^ cg))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	r = u + (b3 + K)
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bz ^ ch
	bB = r + 4
	ci = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ci ^ bA
	bC = 8
	bD = r + bC
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj ^ by
	bE = r + 12
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bx ^ ck
	bF = L + 2
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bF < bG {
		al = bG
		u = u + bC
		L = bF
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = cl
	goto t
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	o = b5
	goto w
x:
	aG = aC ^ int32(uint32(O)>>2)
	aH = aE ^ O<<30
	goto y
z:
	aI = x
	goto A
B:
	aJ = 0
	goto C
D:
	a3 = aZ ^ int32(uint32(Q)>>2)
	a4 = a1 ^ Q<<30
	goto E
F:
	a5 = A
	goto G
H:
	a6 = 0
	goto I
J:
	br = bn ^ int32(uint32(S)>>2)
	bs = bp ^ S<<30
	goto K
L:
	bt = D
	goto M
N:
	bu = 0
	goto O
j:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E
	U = cm + E<<2 - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if cn != 0 {
		V = F
		goto Q
	}
	bI = 1
	if bI < F {
		F = F - bI
		U = U - 4
		goto P
	}
	V = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	bJ = V
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto m
n:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if bK != 0 {
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bL = cq - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cr+bL<<2)))
	if uint32(X) <= uint32(G) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	H = X - G
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = Y - H
	Z = 1
	bM = (Y - Z) & 15
	if H&Z == 0 {
		ab = H
		ac = bM
		goto f
	}
	aa = 1
	bN = H - aa
	if Y&15 != aa {
		ab = bN
		ac = bM - aa
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ct
	ab = bN
	ac = 15
f:
	if X == G+Z {
		goto e
	}
	bO = ab
	ad = ac
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto T
	}
	ae = ad - 1
U:
	if ae != 0 {
		goto V
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cx
	bP = 15
W:
	bQ = bO - 2
	if bQ != 0 {
		bO = bQ
		ad = bP
		goto S
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = G
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = bK - 1
	goto d
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cv
	ae = 15
	goto U
V:
	bP = ae - 1
	goto W
}
func Fn7194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, A, B, o, C, i, D, E, e, F, G, p, H, j, I int32
	var J, k, f, K, L, q, N, l, O, P, g, Q, R, r, S, n int32
	var T, U, V, W, s, t, u, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var v, ag, ah, w, ai, aj, ak, al, x, y, z int32
	var am, c, an int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == h {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&1 != 0 {
		goto d
	}
	i = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6496(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		j = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&1 != 0 {
		goto f
	}
	j = e
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6496(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == k {
		l = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L&1 != 0 {
		goto h
	}
	l = f
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6496(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		n = k
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q&2 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R&1 != 0 {
		goto j
	}
	n = g
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6496(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	am = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = am
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11740(m, V, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	u = Fn6298(m, t, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if u != 0 {
		goto k
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6498(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6498(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6498(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6498(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11740(m, ag, 8993003, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	w = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	x = v
	y = 3
	z = 40
m:
	*(*int32)(unsafe.Add(a, uint32(z+l0))) = y
	m.StepsLeft = b
	return x
k:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = 1
	y = al
	z = 52
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto k
d:
	m.StepsLeft = b - 1
	o = Fn6500(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	i = o
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn6500(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	j = p
	goto e
h:
	m.StepsLeft = b - 1
	q = Fn6500(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	l = q
	goto g
j:
	m.StepsLeft = b - 1
	r = Fn6500(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		n = r
		goto i
	}
	goto b
	goto b
}
func Fn7654(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, aa, aI, o, ab, aJ, k, D, E, aK, aL, aM, h, aN int32
	var p, aO, ac, aP, aQ, ad, ae, F, af, G, H, aR, aS, aT, I, ag int32
	var aU, aV, aW, c, q, ah, aX, J, e, r, aY, ai, s, K, t, aZ int32
	var aj, u, L, v, a0, N, w, O, x, a1, ak, al, f, g, l, am int32
	var a2, y, P, a3, an, ao, ap, aq, Q, ar, R, i, j, z, as, a4 int32
	var at, au, av, n, a5, aw, ax, a6, a7, S, ay, az, T, U, a8, a9 int32
	var ba, V, aA, aB, bb, bc, bd, W, be, aC, bf, bg, aD, aE, aF, X int32
	var Y, bh, bi, bj, Z, aG, aH, bk, bl, bm, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if C == 0 {
		goto d
	}
	aa = d + 52
	if C == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	o = aI
o:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ab != 0 {
		goto p
	}
q:
	if 0 < o {
		goto r
	}
	if o == 0 {
		goto d
	}
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = F
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == F {
		goto t
	}
	ag = af
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 62
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ag
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		A = F
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ah = -2
	if c == 0 {
		S = ah
		goto g
	}
	if q == 0 {
		goto v
	}
	J = 1
	if q == J {
		goto w
	}
	e = q - J
x:
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(e == r) == r {
		goto y
	}
	f = c
	g = e
	l = base.B2i32(e != r)
c:
	if l == 0 {
		goto h
	}
	am = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(am == a2)|base.B2i32(uint32(g) < 4) == am {
		goto z
	}
	ar = f
	R = g
A:
	if R == 0 {
		goto h
	}
	i = ar
	j = R
b:
	z = i
	as = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 0 == a4 {
		goto C
	}
	at = 1
	au = as - at
	if au != 0 {
		z = z + at
		as = au
		goto B
	}
h:
	av = 0
D:
	if av != 0 {
		S = ah
		goto g
	}
	n = q
E:
	if 2 <= uint32(n) {
		goto F
	}
	aw = n
G:
	ax = 0
	m.StepsLeft = b - 1
	a6 = Fn8487(m, B, c, aw, ax, 1, ax)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = a6
g:
	if 0 < S {
		goto f
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az == ay {
		goto H
	}
	aA = az
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 63
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aA
	aB = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aB, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		A = aB
		goto e
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if W == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W == 0 {
		aD = -2
		goto J
	}
	aC = 0
	m.StepsLeft = b - 1
	bf = Fn8487(m, B, W, be, aC, 7, aC)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aD = bf
J:
	if 0 < aD {
		goto i
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == aE {
		goto K
	}
	aG = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aG
	aH = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, aH, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		A = aH
		goto e
	}
i:
	A = 1
e:
	m.StepsLeft = b
	return A
n:
	o = -1
	goto o
p:
	m.StepsLeft = b - 1
	Fn11740(m, ab, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	k = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = 0
	if base.B2i32(D == E)|base.B2i32(k < E) != 0 {
		h = E
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK <= k {
		h = 0
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+k<<2)))
	h = aM
j:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h != 0 {
		goto N
	}
	ad = -2
O:
	if 0 < ad {
		goto d
	}
	ae = k + 1
	if ae != o {
		k = ae
		goto M
	}
	goto s
N:
	m.StepsLeft = b - 1
	p = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(p) {
		goto P
	}
	ac = p
Q:
	m.StepsLeft = b - 1
	aP = Fn8487(m, B, h, ac, aN, 2, aa)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ad = aP
	goto O
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+p-1))))
	ac = p - base.B2i32(aO == 0)
	goto Q
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = 0
	if base.B2i32(G == H)|0 != 0 {
		I = H
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR <= H {
		I = 0
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+0)))
	I = aT
k:
	ag = I
	goto u
v:
	m.StepsLeft = b - 1
	aX = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	n = aX
	goto E
w:
	e = J
	goto x
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto R
	}
	ai = 1
	s = e - ai
	K = 0
	t = c + ai
	if base.B2i32(t&3 == K)|base.B2i32(s == K) != 0 {
		f = t
		g = s
		l = base.B2i32(s != K)
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aZ == 0 {
		i = t
		j = s
		goto b
	}
	aj = 2
	u = e - aj
	L = 0
	v = c + aj
	if base.B2i32(v&3 == L)|base.B2i32(u == L) != 0 {
		f = v
		g = u
		l = base.B2i32(u != L)
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a0 == 0 {
		i = v
		j = u
		goto b
	}
	N = 3
	w = e - N
	O = 0
	x = c + N
	if base.B2i32(x&N == O)|base.B2i32(w == O) != 0 {
		f = x
		g = w
		l = base.B2i32(w != O)
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 0 {
		i = x
		j = w
		goto b
	}
	ak = 4
	al = e - ak
	f = c + ak
	g = al
	l = base.B2i32(al != 0)
	goto c
R:
	i = c
	j = e
	goto b
z:
	y = f
	P = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a3 ^ 0
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		i = y
		j = P
		goto b
	}
	ap = 4
	aq = y + ap
	Q = P - ap
	if 3 < uint32(Q) {
		y = aq
		P = Q
		goto S
	}
	ar = aq
	R = Q
	goto A
C:
	av = z
	goto D
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+c-1))))
	aw = n - base.B2i32(a5 == 0)
	goto G
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	U = 0
	if base.B2i32(T == U)|0 != 0 {
		V = U
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a8 <= U {
		V = 0
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	V = ba
l:
	aA = V
	goto I
K:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = 0
	if base.B2i32(X == Y)|0 != 0 {
		Z = Y
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if bh <= Y {
		Z = 0
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+0)))
	Z = bj
m:
	aG = Z
	goto L
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, c, G, q, r, s, h, H, I, k, J, K, L, f, t int32
	var N, u, e, i, O, P, l, n, Q, R, S, j, T, U, V, W int32
	var X, Y, Z, aa, g, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, w, o, am, an, ao, ap, aq, ar, x, as, at, y, z, A, au int32
	var B, av, aw, ax, ay, az, aA, aB, C, D, aC, E, d int32
	p = 0
	F = m.G0
	c = F - 80
	m.G0 = c
	if l1 == p {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = G
g:
	if q <= 0 {
		d = 1
		goto b
	}
	r = l3 + 8
	s = l3 + 4
	h = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8993003
	m.StepsLeft = a - 1
	H = Fn6342(m, l2, 8984070, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto i
	}
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(h < k) != 0 {
		f = k
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J <= h {
		f = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+h<<2)))
	f = L
d:
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)))
	u = N
k:
	if 0 < u {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8993003
	m.StepsLeft = a - 1
	av = Fn6342(m, l2, 8950655, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	ay = Fn7482(m, l2, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aA = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = 0
		goto b
	}
	C = 1
	D = h + C
	if l1 == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = aC
q:
	if D < E {
		h = D
		goto h
	}
	d = C
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
f:
	q = -1
	goto g
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
j:
	u = -1
	goto k
l:
	e = 0
	i = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8993003
	m.StepsLeft = a - 1
	O = Fn6342(m, l2, 8984016, c+48)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(i < n) != 0 {
		j = n
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	if Q <= i {
		j = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(b, uint32(l)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	j = S
e:
	T = *(*int32)(unsafe.Add(b, uint32(j)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	default:
		d = e
		goto b
	}
u:
	goto m
c:
	z = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(A)))
	B = au
w:
	if z < B {
		i = z
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	v = Fn7470(m, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn6568(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8993003
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = r
	m.StepsLeft = a - 1
	ae = Fn6342(m, l2, 8950167, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn6545(m, l2, v)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		d = e
		goto b
	}
	if g == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	al = Fn6265(m, ak)
	b = m.M
	a = m.StepsLeft
	w = al
y:
	if w <= 0 {
		goto c
	}
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn7471(m, g, o)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6883(m, l2, ac, am, l3+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	aq = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto A
	}
	d = e
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8993003
	m.StepsLeft = a - 1
	U = Fn6342(m, l2, 8951143, c+16)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	X = Fn6545(m, l2, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Z = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = e
		goto b
	}
	goto c
x:
	w = 0
	goto y
A:
	x = o + 1
	if g == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	at = Fn6265(m, as)
	b = m.M
	a = m.StepsLeft
	y = at
C:
	if y <= x {
		goto c
	}
	o = x
	goto z
B:
	y = 0
	goto C
v:
	B = -1
	goto w
n:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	E = -1
	goto q
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, x, U, y, V, W, n, X, o, p, Y, Z, aa, f, z int32
	var ab, A, d, B, C, q, D, E, ac, ad, ae, af, F, ag, ah, e int32
	var G, ai, r, g, H, aj, h, ak, al, am, an, s, ao, ap, aq, I int32
	var ar, as, at, au, J, av, aw, ax, ay, K, az, aA, i, t, L, aB int32
	var aC, aD, aE, u, aF, aG, aH, N, aI, aJ, aK, aL, O, aM, P, aN int32
	var Q, aO, aP, v, w, aQ, aR, aS, aT, R, S, j, k, l, aU, aV int32
	_, _, _, _, _, _, _ = ad, ak, as, az, aB, aJ, aO
	T = m.G0
	c = T - 96
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn6568(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6544(m, c+16, 80, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, F, 8410958)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	Fn11734(m, 6, 121, 8504866, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = F
m:
	S = 0
	j = R
	k = S
	l = S
b:
	m.StepsLeft = a - 1
	Fn8529(m, j)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8425(m, k)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return l
c:
	G = *(*int32)(unsafe.Add(b, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(b, uint32(e)+16))
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = *(*int32)(unsafe.Add(b, uint32(e)+8))
	H = 0
	if l1 == H {
		h = H
		goto d
	}
	if l2 != -1 {
		h = l2
		goto d
	}
	m.StepsLeft = a - 1
	aj = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	h = aj
d:
	if g != -1 {
		goto n
	}
	i = 0
	t = 0
o:
	if r == -1 {
		goto p
	}
	m.StepsLeft = a - 1
	aB = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn6560(m, r)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn8447(m, l6, aD, l7)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u != 0 {
		Q = u
		goto e
	}
	m.StepsLeft = a - 1
	aG = Fn6560(m, r)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn8018(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N != 0 {
		Q = N
		goto e
	}
	m.StepsLeft = a - 1
	aJ = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, O, 8410958)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 161, P, P)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		j = i
		k = O
		l = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(b, _consts[30]))
	if y != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	z = Fn6570(m, c+16, 13250992, 34, 24, 3790)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	goto j
q:
	m.StepsLeft = a - 1
	Fn6268(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	n = Fn6258(m, W, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[30]))
	p = 0
	if base.B2i32(o == p)|base.B2i32(n < p) != 0 {
		f = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if Y <= n {
		f = 0
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+n<<2)))
	f = aa
f:
	if f != 0 {
		e = f
		goto c
	}
	goto r
k:
	A = c + 16
	d = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + d
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[31]))))
	if C == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
	q = d + 1
	if 79 != q {
		d = q
		goto s
	}
	D = A + q
	E = d + 8811646
u:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(ac)
	m.StepsLeft = a - 1
	ad = Fn18585(m, E)
	b = m.M
	a = m.StepsLeft
	goto l
t:
	D = B
	E = 8811645 + d
	goto u
n:
	m.StepsLeft = a - 1
	ak = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn6560(m, g)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn8554(m, l6, am, l7)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if s != 0 {
		K = s
		goto g
	}
	m.StepsLeft = a - 1
	ap = Fn6560(m, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn8015(m, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, J, 8410958)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn6560(m, g)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11734(m, 6, 160, aw, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = J
	goto m
g:
	m.StepsLeft = a - 1
	az = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = s
	t = K
	goto o
h:
	if G != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	aS = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = i
	k = w
	l = aS
	goto b
p:
	L = 0
	v = L
	w = L
	goto h
e:
	m.StepsLeft = a - 1
	aO = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = Q
	w = u
	goto h
v:
	m.StepsLeft = a - 1
	aQ = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = i
	k = w
	l = aQ
	goto b
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, x, N, O, y, j, P, p, Q, z, c, A, R, S int32
	var T, U, V, W, X, Y, B, Z, C, q, aa, k, ab, D, r, ac int32
	var ad, ae, af, E, g, ag, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var F, aG, G, s, aH, l, aI, H, t, aJ, aK, aL, aM, I, h, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, e, J, u, n int32
	var o, v, w, a0, i int32
	d = 0
	if l0 == d {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)+144))
	if N == 0 {
		i = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+148))
	if O == 0 {
		i = d
		goto c
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	j = Fn8406(m, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		u = d
		n = d
		o = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	m.StepsLeft = b - 1
	Fn8405(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	if p == z {
		u = d
		n = d
		o = z
		goto d
	}
	c = p
	A = p
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aX = Fn6872(m, l0, c, 135)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = aX
b:
	J = e
s:
	u = c
	n = J
	o = A
d:
	if l2 == 0 {
		w = o
		goto e
	}
	if n != 0 {
		goto t
	}
	v = 0
u:
	if v == 0 {
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = 0
e:
	m.StepsLeft = b - 1
	Fn8254(m, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = n
c:
	m.StepsLeft = b
	return i
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if L != 0 {
		goto n
	}
	i = d
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if y != 0 {
		c = y
		A = d
		goto q
	}
	goto p
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn8260(m, c, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = d
	goto b
f:
	J = f
	goto s
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+144))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if U == W {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aj = Fn6560(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn8257(m, c, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn8259(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+148))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, ao, l1, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av == 1) == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+144))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ay == aA {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn6876(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8260(m, c, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8254(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = d
	goto b
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y == 1) == 0 {
		e = d
		goto b
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	C = Fn6265(m, Z)
	a = m.M
	b = m.StepsLeft
	if B < C {
		goto y
	}
z:
	g = 0
h:
	if g == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
		e = ah
		goto b
	}
A:
	goto x
y:
	q = B
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn6266(m, aa, q)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = 135
	if ab&D != D {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == r {
		g = k
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ac != ad {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ae == af {
		g = k
		goto h
	}
i:
	E = q + 1
	if C != E {
		q = E
		goto B
	}
	goto z
g:
	m.StepsLeft = b - 1
	Fn8254(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	G = Fn6265(m, aG)
	a = m.M
	b = m.StepsLeft
	if F < G {
		goto C
	}
D:
	h = 0
j:
	if h == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn8260(m, c, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto b
k:
	m.StepsLeft = b - 1
	aQ = Fn6874(m, l0, c, f, 135)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aV
	goto f
C:
	s = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	l = Fn6266(m, aH, s)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = 135
	if aI&H != H {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == t {
		h = l
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aJ != aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aL == aM {
		h = l
		goto j
	}
l:
	I = s + 1
	if G != I {
		s = I
		goto F
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8260(m, c, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = d
	goto b
t:
	v = u
	goto u
}
func Fn8440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, e, I, i, J, j, K, L, N, O, k, P, l, Q, R int32
	var S, n, T, o, U, f, h, V, p, g, q, r, W, s, X, Y int32
	var t, u, Z, aa, ab, v, ac, w, ad, ae, af, ag, ah, x, ai, aj int32
	var y, z, A, ak, al, am, an, ao, ap, aq, ar, B, C, as, at, au int32
	var av, D, aw, ax, ay, az, E, aA, F, aB, d int32
	var G, aC, aD int64
	_ = as
	H = m.G0
	c = H - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if L != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 1
	z = int32(uint32(aj)>>(uint(y)%32)) & y
h:
	A = 0
	if base.B2i32(z == A)|base.B2i32(l2 < A) != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, l2, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if C != 0 {
		goto i
	}
	D = B
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	Fn6408(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = aq
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, i, 8818415)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 218, j, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if N == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if R&8 != 0 {
		goto l
	}
	f = c + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8585977
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	aC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(q != 256)&base.B2i32(q != 128) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+136))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
m:
	if v < 0 {
		x = p
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ac
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	af = *(*int32)(unsafe.Add(a, uint32(w)+84))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, l1, c+76, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = ag
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai | 2048
	d = x
	goto b
k:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, k, 8818415)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 188, l, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = k
	goto b
l:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, n, 8818415)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 188, o, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = n
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if u == 0 {
		w = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, Z, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
	goto m
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, E, 8818415)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 178, F, F)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = E
	goto b
g:
	z = 0
	goto h
i:
	m.StepsLeft = b - 1
	as = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au | 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = av
	goto j
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, c, N, O, P, Q, R, S, k, p, l, q, e, T, n int32
	var i, r, s, t, g, U, V, W, X, Y, u, Z, aa, v, ab, w int32
	var ac, x, ad, ae, af, y, ag, z, ah, A, B, o, j, f, C, ai int32
	var D, aj, E, ak, al, am, an, ao, F, ap, G, aq, ar, as, H, at int32
	var I, J, au, av, aw, K, d int32
	h = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if N&1 == h {
		d = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch O {
	case 0, 3:
		d = h
		goto b
	case 1:
		goto d
	default:
	}
e:
	if l5 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	if l1 != 0 {
		goto g
	}
	k = 4295
h:
	if l1 != 0 {
		goto i
	}
	p = 828
j:
	l = l0 + p
	if l1 != 0 {
		goto k
	}
	q = 792
l:
	e = l0 + q
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T == 0 {
		goto m
	}
	n = c + 12
	i = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 16 - s
	if uint32(r) < uint32(t) {
		goto n
	}
	g = t
o:
	if g != 0 {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V - g
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + g
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X + g
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	u = Y & -16
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 16 {
		o = l1
		j = 0
		f = u
		goto c
	}
	if uint32(l3) <= 15 {
		goto r
	}
	x = 16
	m.StepsLeft = b - 1
	ad = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l1, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if l1 != 0 {
		goto t
	}
	B = A
u:
	o = B
	j = x
	f = u
c:
	if f != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = at
	J = j
w:
	if I != 0 {
		goto x
	}
	K = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	d = K
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	m.StepsLeft = b - 1
	R = Fn9015(m, l0+624, l0+32, P, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = 1
	goto b
g:
	k = 4294
	goto h
i:
	p = 812
	goto j
k:
	q = 788
	goto l
m:
	o = l1
	j = 0
	f = l5 & -16
	goto c
n:
	g = r
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, l+s, U, g)
	goto q
r:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, v, 8603625)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = v
	goto b
s:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, y, 8603625)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 102, z, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = y
	goto b
t:
	B = l1 + 16
	goto u
v:
	C = j + f
	if uint32(l3) < uint32(C) {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, al, o, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar + f
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = as - f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	I = H
	J = C
	goto w
z:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, D, 8603625)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, E, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = D
	goto b
A:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, F, 8603625)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 102, G, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = F
	goto b
x:
	m.StepsLeft = b - 1
	au = Fn8887(m, l, e, 16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
		K = base.B2i32(aw == 0)
		goto y
	}
	d = 0
	goto b
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, K, L, l, N, O, u, P, e, Q, R, v, S, f, T, U int32
	var w, V, W, X, x, Y, n, o, y, z, p, Z, aa, c, ab, ac int32
	var ad, A, B, g, d, ae, h, af, ag, C, D, ah, ai, aj, E, F int32
	var ak, al, am, G, H, an, ao, ap, q, r, i, s, I, aq, ar, as int32
	var t, J, at, au, av, j, aw int32
	k = 0
	m.StepsLeft = a - 1
	K = Fn9694(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		j = k
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	au = Fn9695(m, l, e, o, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = au
b:
	m.StepsLeft = a
	return j
h:
	m.StepsLeft = a - 1
	Fn11742(m, c, l2, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640137)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640137)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 132, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640137)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 140, w, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640137)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, x, x)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = 1
	p = int32(uint32(o+z) >> (uint(z) % 32))
	m.StepsLeft = a - 1
	Z = Fn9695(m, l, e, p, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11736(m, l2, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	ac = Fn9695(m, y, e+o-p, p, n, f, c, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto h
	}
	A = l2 & 3
	B = 0
	if 4 <= uint32(l2) {
		goto i
	}
	r = B
j:
	i = l1 + r
	s = r + c
	I = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(as)
	t = 1
	J = I - t
	if J != 0 {
		i = i + t
		s = s + t
		I = J
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn11742(m, c, l2, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
i:
	g = B
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l1 + g
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	h = g + c
	af = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	C = 1
	D = d + C
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h+C))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aj)
	E = 2
	F = d + E
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h+E))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(am)
	G = 3
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(h+G))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(ap)
	q = g + 4
	if l2&-4 != q {
		g = q
		goto m
	}
	if A == 0 {
		goto l
	}
	r = q
	goto j
}
func Fn9887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aL, K, l, L, aM, N, O, f, aN, n, g, o, aO, p, aP int32
	var P, Q, aQ, R, h, q, aR, r, aS, S, T, aT, U, i, s, aU int32
	var t, aV, V, W, aW, X, u, Y, aX, aY, Z, aZ, aa, v, ab, a0 int32
	var ac, ad, w, a1, a2, ae, x, af, a3, ag, ah, y, a4, a5, ai, z int32
	var aj, a6, ak, al, A, a7, a8, am, B, an, a9, ao, ap, e, ba, aq int32
	var C, bb, bc, bd, ar, as, be, D, at, E, au, bf, av, aw, F, bg int32
	var bh, ax, G, ay, bi, az, aA, H, bj, bk, aB, I, aC, bl, aD, aE int32
	var j, bm, bn, bo, bp, aF, bq, aG, J, aH, br, aI, aJ, k, bs, bt int32
	var bu, bv, aK, bw, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aL == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto d
	}
	l = l1
	L = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn18578(m, 8665746, L)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto q
	}
	N = l + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		l = N
		L = O
		goto p
	}
d:
	f = 0
r:
	if f != 0 {
		goto s
	}
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aa == 0 {
		goto e
	}
	v = l1
	ab = aa
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a0 = Fn18578(m, 8410246, ab)
	b = m.M
	a = m.StepsLeft
	if a0 == 0 {
		goto v
	}
	ac = v + 20
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad != 0 {
		v = ac
		ab = ad
		goto u
	}
e:
	w = 0
w:
	if w != 0 {
		goto x
	}
y:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ae == 0 {
		goto f
	}
	x = l1
	af = ae
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a3 = Fn18578(m, 8528924, af)
	b = m.M
	a = m.StepsLeft
	if a3 == 0 {
		goto A
	}
	ag = x + 20
	ah = *(*int32)(unsafe.Add(b, uint32(ag)))
	if ah != 0 {
		x = ag
		af = ah
		goto z
	}
f:
	y = 0
B:
	if y != 0 {
		goto C
	}
D:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ai == 0 {
		goto g
	}
	z = l1
	aj = ai
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a6 = Fn18578(m, 8410239, aj)
	b = m.M
	a = m.StepsLeft
	if a6 == 0 {
		goto F
	}
	ak = z + 20
	al = *(*int32)(unsafe.Add(b, uint32(ak)))
	if al != 0 {
		z = ak
		aj = al
		goto E
	}
g:
	A = 0
G:
	if A != 0 {
		goto H
	}
I:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l1)))
	if am == 0 {
		goto h
	}
	B = l1
	an = am
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a9 = Fn18578(m, 8747262, an)
	b = m.M
	a = m.StepsLeft
	if a9 == 0 {
		goto K
	}
	ao = B + 20
	ap = *(*int32)(unsafe.Add(b, uint32(ao)))
	if ap != 0 {
		B = ao
		an = ap
		goto J
	}
h:
	e = 0
L:
	if e != 0 {
		goto M
	}
N:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)))
	if at == 0 {
		goto i
	}
	E = l1
	au = at
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bf = Fn18578(m, 8468043, au)
	b = m.M
	a = m.StepsLeft
	if bf == 0 {
		goto P
	}
	av = E + 20
	aw = *(*int32)(unsafe.Add(b, uint32(av)))
	if aw != 0 {
		E = av
		au = aw
		goto O
	}
i:
	F = 0
Q:
	if F != 0 {
		goto R
	}
S:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ax == 0 {
		goto j
	}
	G = l1
	ay = ax
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bi = Fn18578(m, 8468037, ay)
	b = m.M
	a = m.StepsLeft
	if bi == 0 {
		goto U
	}
	az = G + 20
	aA = *(*int32)(unsafe.Add(b, uint32(az)))
	if aA != 0 {
		G = az
		ay = aA
		goto T
	}
j:
	H = 0
V:
	if H != 0 {
		goto W
	}
X:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aB == 0 {
		goto k
	}
	I = l1
	aC = aB
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bl = Fn18578(m, 8426843, aC)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		goto Z
	}
	aD = I + 20
	aE = *(*int32)(unsafe.Add(b, uint32(aD)))
	if aE != 0 {
		I = aD
		aC = aE
		goto Y
	}
k:
	j = 0
aa:
	if j != 0 {
		goto ab
	}
ac:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aG == 0 {
		goto l
	}
	J = l1
	aH = aG
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	br = Fn18578(m, 8498048, aH)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		goto ae
	}
	aI = J + 20
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)))
	if aJ != 0 {
		J = aI
		aH = aJ
		goto ad
	}
l:
	k = 0
af:
	if k == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if bs != 4 {
		d = c
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11740(m, bt, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	aK = Fn6295(m, bv)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = aK
	if aK == 0 {
		d = c
		goto b
	}
c:
	d = 1
b:
	m.StepsLeft = a
	return d
q:
	f = l
	goto r
s:
	aN = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aN != 4 {
		goto m
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = 8444405
	o = n
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	p = Fn6282(m, aO)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	P = Fn6282(m, aP)
	b = m.M
	a = m.StepsLeft
	if p != P {
		R = P
		goto ah
	}
	Q = 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aQ != 0 {
		g = g + Q
		o = o + Q
		goto ag
	}
	R = p
ah:
	if p-R == 0 {
		u = 13313280
		goto n
	}
	h = 8869144
	q = n
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6282(m, aR)
	b = m.M
	a = m.StepsLeft
	aS = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	S = Fn6282(m, aS)
	b = m.M
	a = m.StepsLeft
	if r != S {
		U = S
		goto aj
	}
	T = 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aT != 0 {
		h = h + T
		q = q + T
		goto ai
	}
	U = r
aj:
	if r-U == 0 {
		u = 13313288
		goto n
	}
	i = 8879330
	s = n
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	t = Fn6282(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a - 1
	V = Fn6282(m, aV)
	b = m.M
	a = m.StepsLeft
	if t != V {
		X = V
		goto al
	}
	W = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aW != 0 {
		i = i + W
		s = s + W
		goto ak
	}
	X = t
al:
	if t-X != 0 {
		goto m
	}
	u = 13313296
n:
	Y = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if Y != -1 {
		goto am
	}
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8485090)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, Z, Z)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
am:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = Y
	goto t
a:
	m.StepsLeft = a
	return 0
v:
	w = v
	goto w
x:
	m.StepsLeft = a - 1
	a1 = Fn6704(m, w, l0+28)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		d = c
		goto b
	}
	goto y
A:
	y = x
	goto B
C:
	m.StepsLeft = a - 1
	a4 = Fn6704(m, y, l0+36)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		d = c
		goto b
	}
	goto D
F:
	A = z
	goto G
H:
	m.StepsLeft = a - 1
	a7 = Fn6704(m, A, l0+40)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		d = c
		goto b
	}
	goto I
K:
	e = B
	goto L
M:
	ba = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ba != 5 {
		d = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e)+8))
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11742(m, bb, bc, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	ar = 0
	if base.B2i32(aq == ar)|base.B2i32(C == ar) != 0 {
		D = 1
		goto o
	}
	m.StepsLeft = a - 1
	as = Fn6298(m, aq, C)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = as
	if as == 0 {
		D = 0
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = C
	D = 1
o:
	if D == 0 {
		d = c
		goto b
	}
	goto N
P:
	F = E
	goto Q
R:
	m.StepsLeft = a - 1
	bg = Fn6709(m, F, l0+12)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = c
		goto b
	}
	goto S
U:
	H = G
	goto V
W:
	m.StepsLeft = a - 1
	bj = Fn6709(m, H, l0+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		d = c
		goto b
	}
	goto X
Z:
	j = I
	goto aa
ab:
	bm = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if bm != 4 {
		d = c
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11740(m, bn, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	aF = Fn6295(m, bp)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = aF
	if aF == 0 {
		d = c
		goto b
	}
	goto ac
ae:
	k = J
	goto af
}
func Fn9918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bj, bk, ak, al, i, e, bl, bm, am, F, o, bn, p, an, q int32
	var ao, ap, bo, aq, bp, ar, as, r, G, j, k, at, au, H, s, bq int32
	var t, av, u, aw, ax, br, ay, bs, az, aA, v, I, l, aB, aC, c int32
	var bt, w, f, bu, J, K, L, bv, aD, bw, N, x, aE, aF, aG, O int32
	var aH, aI, P, Q, aJ, aK, R, S, aL, T, U, aM, V, W, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, bx, X, aV, aW, Y, aX, Z, aa, aY, ab int32
	var ac, aZ, ad, ae, a0, a1, y, by, bz, a2, bA, a3, bB, bC, bD, a4 int32
	var bE, bF, a5, bG, d, bH, bI, bJ, a6, bK, a7, af, z, bL, A, a8 int32
	var B, a9, ba, bM, bb, bN, bc, bd, C, ag, bO, bP, be, bQ, bR, D int32
	var bS, g, bT, bU, bV, bW, bf, bX, bY, bZ, b0, ah, b1, b2, bg, b3 int32
	var ai, b4, b5, b6, bh, b7, b8, bi, b9, n, ca, cb, h, E int32
	_, _ = bm, bK
	if l1&131 == 0 {
		goto p
	}
	aj = 3
	if l1&aj == aj {
		goto q
	}
	ak = 1
	if l1&ak != 0 {
		goto r
	}
	if l1&2 == 0 {
		E = ak
		goto d
	}
s:
	c = 0
	bt = m.G0
	w = bt - 16
	m.G0 = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == c {
		h = c
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bu == 0 {
		h = c
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = K - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv&4 != 0 {
		goto t
	}
	if K == 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(bx+L<<2)))
	aV = 0
	aW = 16
	Y = int32(uint32(X) >> (uint(aW) % 32))
	if Y != 0 {
		goto v
	}
	aX = aV
w:
	if Y != 0 {
		goto x
	}
	Z = X
y:
	aa = int32(uint32(Z) >> 8)
	if aa != 0 {
		goto z
	}
	aY = 0
A:
	if aa != 0 {
		goto B
	}
	ab = Z
C:
	ac = int32(uint32(ab) >> 4)
	if ac != 0 {
		goto D
	}
	aZ = 0
E:
	if ac != 0 {
		goto F
	}
	ad = ab
G:
	ae = int32(uint32(ad) >> 2)
	if ae != 0 {
		goto H
	}
	a0 = 0
I:
	if ae != 0 {
		goto J
	}
	a1 = ad
K:
	y = L<<5 | base.B2i32(X != aV) | aX | aY | aZ | a0 + base.B2i32(1 < uint32(a1))
i:
	if 16385 <= y {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bB <= 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	a4 = bD & 1
N:
	if a4 == 0 {
		goto O
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bH <= 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	a6 = bJ & 1
Q:
	if a6 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8762259)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 178, be, be)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = c
b:
	m.G0 = w + 16
	E = base.B2i32(h != 0)
d:
	m.StepsLeft = b
	return E
p:
	m.StepsLeft = b
	return 1
q:
	m.StepsLeft = b - 1
	bj = Fn8712(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		m.StepsLeft = b
		return base.B2i32(0 < bj)
	}
a:
	m.StepsLeft = b
	return 0
r:
	al = l1 & 2
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == i {
		l = i
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bl == 0 {
		l = i
		goto e
	}
	bm = 13188376
	if e == 0 {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != 0 {
		goto U
	}
	o = 1
V:
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	if F != bn {
		r = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	if an < p {
		r = o
		goto f
	}
	if an <= p {
		goto W
	}
X:
	if F != 0 {
		goto Y
	}
	as = -1
Z:
	r = as
f:
	G = r
j:
	if G < 0 {
		l = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto aa
	}
	at = 0
ab:
	if at == 0 {
		goto ac
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto ad
	}
	s = 1
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != bq {
		v = s
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av < t {
		v = s
		goto g
	}
	if av <= t {
		goto af
	}
ag:
	if H != 0 {
		goto ah
	}
	aA = -1
ai:
	v = aA
g:
	I = v
k:
	l = int32(uint32(I) >> 31)
e:
	aB = 0
	aC = base.B2i32(al == i) & base.B2i32(l != aB)
	if al == aB {
		E = aC
		goto d
	}
	if l != 0 {
		goto s
	}
	E = aC
	goto d
T:
	if e != 0 {
		goto aj
	}
	am = 1
ak:
	G = am
	goto j
aj:
	am = -1
	goto ak
U:
	o = -1
	goto V
W:
	q = p<<2 - 4
	ao = p + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ao - 1
	if ap <= 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(bo+q)))
	bp = *(*int32)(unsafe.Add(a, _consts[34]))
	ar = *(*int32)(unsafe.Add(a, uint32(bp+q)))
	if uint32(ar) < uint32(aq) {
		r = o
		goto f
	}
	if uint32(ar) <= uint32(aq) {
		q = q - 4
		ao = ap
		goto al
	}
	goto X
am:
	G = 0
	goto j
Y:
	as = 1
	goto Z
aa:
	at = j
	goto ab
ac:
	if j != 0 {
		goto an
	}
	au = base.B2i32(k != 0)
ao:
	I = au
	goto k
an:
	au = -1
	goto ao
ad:
	s = -1
	goto ae
af:
	u = t<<2 - 4
	aw = t + 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = aw - 1
	if ax <= 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(br+u)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(bs+u)))
	if uint32(az) < uint32(ay) {
		v = s
		goto g
	}
	if uint32(az) <= uint32(ay) {
		u = u - 4
		aw = ax
		goto ap
	}
	goto ag
aq:
	I = 0
	goto k
ah:
	aA = 1
	goto ai
t:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aD {
		goto ar
	}
	aT = J
as:
	if K != 0 {
		goto at
	}
	aU = 0
au:
	y = aU
	goto i
ar:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bw
	x = L
	aE = J
	aF = aD
	aG = J
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto aw
	}
	O = -1
ax:
	aH = 0
	aI = 16
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = int32(uint32(P) >> (uint(aI) % 32))
	if Q != 0 {
		goto ay
	}
	aJ = aH
az:
	aK = 0
	if Q != 0 {
		goto aA
	}
	R = P
aB:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto aC
	}
	aL = aK
aD:
	if S != 0 {
		goto aE
	}
	T = R
aF:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto aG
	}
	aM = 0
aH:
	if U != 0 {
		goto aI
	}
	V = T
aJ:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto aK
	}
	aN = 0
aL:
	if W != 0 {
		goto aM
	}
	aO = V
aN:
	if x != 0 {
		goto aO
	}
	aP = aJ | base.B2i32(P != aK) | aL | aM | aN + base.B2i32(1 < uint32(aO))
aP:
	aQ = (O^-1)&32 + aE + aP
	aR = 1
	aS = aF - aR
	if aS != 0 {
		N = N + 4
		x = x - aR
		aE = aQ
		aF = aS
		aG = O
		goto av
	}
	aT = aQ
	goto as
aw:
	O = aG
	goto ax
ay:
	aJ = aI
	goto az
aA:
	R = Q
	goto aB
aC:
	aL = 8
	goto aD
aE:
	T = S
	goto aF
aG:
	aM = 4
	goto aH
aI:
	V = U
	goto aJ
aK:
	aN = 2
	goto aL
aM:
	aO = W
	goto aN
aO:
	aP = aH
	goto aP
at:
	aU = aT
	goto au
u:
	y = 0
	goto i
v:
	aX = aW
	goto w
x:
	Z = Y
	goto y
z:
	aY = 8
	goto A
B:
	ab = aa
	goto C
D:
	aZ = 4
	goto E
F:
	ad = ac
	goto G
H:
	a0 = 2
	goto I
J:
	a1 = ae
	goto K
L:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8762259)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 105, a2, a2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = c
	goto b
M:
	a4 = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8762259)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a5 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 174, a5, a5)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = c
	goto b
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	D = Fn6427(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if base.B2i32(D == 0)|base.B2i32(g == 0) != 0 {
		n = c
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	bV = Fn6482(m, g, bU, 13231476, D)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto aR
	}
l:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8762259)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 174, bg, bg)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	n = c
c:
	m.StepsLeft = b - 1
	Fn6498(m, g)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6431(m, D)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	h = n
	goto b
P:
	a6 = 0
	goto Q
R:
	bK = 13188376
	if d == 0 {
		goto aS
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != 0 {
		goto aT
	}
	z = 1
aU:
	bL = *(*int32)(unsafe.Add(a, _consts[32]))
	if af != bL {
		C = z
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a8 < A {
		C = z
		goto h
	}
	if a8 <= A {
		goto aV
	}
aW:
	if af != 0 {
		goto aX
	}
	bd = -1
aY:
	C = bd
h:
	ag = C
m:
	if 0 < ag {
		goto aQ
	}
	goto S
aS:
	if d != 0 {
		goto aZ
	}
	a7 = 1
a0:
	ag = a7
	goto m
aZ:
	a7 = -1
	goto a0
aT:
	z = -1
	goto aU
aV:
	B = A<<2 - 4
	a9 = A + 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = a9 - 1
	if ba <= 0 {
		goto a2
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(bM+B)))
	bN = *(*int32)(unsafe.Add(a, _consts[34]))
	bc = *(*int32)(unsafe.Add(a, uint32(bN+B)))
	if uint32(bc) < uint32(bb) {
		C = z
		goto h
	}
	if uint32(bc) <= uint32(bb) {
		B = B - 4
		a9 = ba
		goto a1
	}
	goto aW
a2:
	ag = 0
	goto m
aX:
	bd = 1
	goto aY
a3:
	ai = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	b5 = Fn7243(m, b4, 5, D, 0, ai, w+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 1 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bh == 2 {
		n = ai
		goto c
	}
	if 511 < y {
		goto n
	}
	if bh == 1 {
		n = ai
		goto c
	}
n:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8762259)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, 174, bi, bi)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	n = 0
	goto c
aR:
	bf = 0
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bX != 1 {
		ah = bf
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 1 {
		ah = bf
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = base.B2i32(b0 == 0)
o:
	if ah != 0 {
		goto a3
	}
	goto l
	goto l
}
func Fn10705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, l, c, aZ, h, ab, ac, ad, ae, af, g, i, a0, a1, j int32
	var y, a2, z, A, ag, a3, ah, ai, aj, B, C, a4, D, ak, E, F int32
	var al, a5, G, d, a6, a7, a8, f, H, a9, ba, I, J, am, bb, an int32
	var ao, ap, K, L, bc, N, aq, o, e, bd, be, bf, ar, p, as, bg int32
	var bh, bi, bj, at, O, bk, au, P, av, bl, bm, bn, aw, q, ax, bo int32
	var bp, bq, br, ay, Q, bs, az, R, aA, bt, bu, bv, aB, r, aC, bw int32
	var bx, by, bz, aD, S, bA, aE, T, aF, bB, bC, bD, aG, s, aH, bE int32
	var bF, bG, bH, aI, U, bI, aJ, V, aK, bJ, bK, bL, aL, t, aM, bM int32
	var bN, bO, bP, aN, W, bQ, aO, X, aP, bR, bS, bT, aQ, u, aR, bU int32
	var bV, bW, bX, aS, Y, bY, aT, Z, aU, aV, bZ, b0, b1, b2, k, aW int32
	var n, aX, b3, aa int32
	var v, w int64
	_, _ = a0, a7
	x = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	m.StepsLeft = b - 1
	c = Fn11737(m, 56, 8993003, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		aa = x
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + 240
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 144
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	if l3 != 0 {
		goto o
	}
p:
	aa = c
e:
	m.G0 = l + 16
	m.StepsLeft = b
	return aa
a:
	m.StepsLeft = b
	return 0
o:
	ab = c + 40
	ac = c + 32
	ad = c + 24
	ae = c + 16
	af = c + 8
	g = l3
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8903276
	a1 = m.G0
	j = a1 - 32
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	y = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if y == 0 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if a2 != 0 {
		goto s
	}
	F = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = F + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	if a5 == y {
		F = al
		goto t
	}
	G = al - 1
f:
	d = G + g
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 != 0 {
		goto u
	}
	if i != 0 {
		aX = i
		goto g
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, aV)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8537045)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 245, 8744233, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = aV
	goto e
v:
	m.StepsLeft = b - 1
	Fn18566(m, c, 6, 8, 5897)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+aX<<3))) = 0
	goto p
g:
	goto v
c:
	if n < 6 {
		g = d + e
		i = n
		goto q
	}
	aX = n
	goto g
b:
	aW = i + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	n = aW
	goto c
r:
	G = 0
	goto f
s:
	z = 8903277
	A = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = j + int32(uint32(A)>>3)&28
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(a3) | int64(ah<<(uint(A)%32)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 0 {
		z = z + ah
		A = ai
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		E = g
		goto h
	}
	B = g
	C = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(C)>>3)&28)))
	if int32(uint32(a4)>>(uint(C)%32))&1 == 0 {
		E = B
		goto h
	}
	D = B + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak != 0 {
		B = D
		C = ak
		goto x
	}
	E = D
h:
	G = E - g
	goto f
u:
	a7 = 8903276
	a8 = m.G0
	f = a8 - 32
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if H != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ba = Fn18577(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	o = ba
d:
	m.G0 = f + 32
	e = o - d
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd <= 0 {
		goto A
	}
B:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl <= 0 {
		goto C
	}
D:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bt <= 0 {
		goto E
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bB <= 0 {
		goto G
	}
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bJ <= 0 {
		goto I
	}
J:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < bR {
		n = i
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aQ = 0
	if e == aQ {
		goto K
	}
	u = aQ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bT + u
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	bV = Fn6282(m, bU)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d+u))))
	m.StepsLeft = b - 1
	bX = Fn6282(m, bW)
	a = m.M
	b = m.StepsLeft
	aS = bV - bX
	if aS != 0 {
		Z = aS
		goto i
	}
	Y = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bY == Y {
		Z = Y
		goto i
	}
	aT = u + 1
	if uint32(aT) < uint32(e) {
		u = aT
		goto L
	}
	Z = Y
i:
	aU = Z
M:
	if aU == 0 {
		k = ab
		goto b
	}
	n = i
	goto c
N:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	I = 8903277
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = f + int32(uint32(J)>>3)&28
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bb) | int64(an<<(uint(J)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != 0 {
		I = I + an
		J = ao
		goto O
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 0 {
		o = d
		goto d
	}
	K = d
	L = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(L)>>3)&28)))
	if int32(uint32(bc)>>(uint(L)%32))&1 != 0 {
		o = K
		goto d
	}
	N = K + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		K = N
		L = aq
		goto P
	}
	o = N
	goto d
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if a9 != 0 {
		goto N
	}
	goto z
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = 0
	if e == ar {
		goto Q
	}
	p = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bf + p
	bg = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	bh = Fn6282(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	m.StepsLeft = b - 1
	bj = Fn6282(m, bi)
	a = m.M
	b = m.StepsLeft
	at = bh - bj
	if at != 0 {
		P = at
		goto j
	}
	O = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bk == O {
		P = O
		goto j
	}
	au = p + 1
	if uint32(au) < uint32(e) {
		p = au
		goto R
	}
	P = O
j:
	av = P
S:
	if av == 0 {
		k = c
		goto b
	}
	goto B
Q:
	av = 0
	goto S
C:
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aw = 0
	if e == aw {
		goto T
	}
	q = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bn + q
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	bp = Fn6282(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d+q))))
	m.StepsLeft = b - 1
	br = Fn6282(m, bq)
	a = m.M
	b = m.StepsLeft
	ay = bp - br
	if ay != 0 {
		R = ay
		goto k
	}
	Q = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bs == Q {
		R = Q
		goto k
	}
	az = q + 1
	if uint32(az) < uint32(e) {
		q = az
		goto U
	}
	R = Q
k:
	aA = R
V:
	if aA == 0 {
		k = af
		goto b
	}
	goto D
T:
	aA = 0
	goto V
E:
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aB = 0
	if e == aB {
		goto W
	}
	r = aB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bv + r
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	bx = Fn6282(m, bw)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*int8)(unsafe.Add(a, uint32(d+r))))
	m.StepsLeft = b - 1
	bz = Fn6282(m, by)
	a = m.M
	b = m.StepsLeft
	aD = bx - bz
	if aD != 0 {
		T = aD
		goto l
	}
	S = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA == S {
		T = S
		goto l
	}
	aE = r + 1
	if uint32(aE) < uint32(e) {
		r = aE
		goto X
	}
	T = S
l:
	aF = T
Y:
	if aF == 0 {
		k = ae
		goto b
	}
	goto F
W:
	aF = 0
	goto Y
G:
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = 0
	if e == aG {
		goto Z
	}
	s = aG
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = bD + s
	bE = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	m.StepsLeft = b - 1
	bF = Fn6282(m, bE)
	a = m.M
	b = m.StepsLeft
	bG = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	m.StepsLeft = b - 1
	bH = Fn6282(m, bG)
	a = m.M
	b = m.StepsLeft
	aI = bF - bH
	if aI != 0 {
		V = aI
		goto m
	}
	U = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bI == U {
		V = U
		goto m
	}
	aJ = s + 1
	if uint32(aJ) < uint32(e) {
		s = aJ
		goto aa
	}
	V = U
m:
	aK = V
ab:
	if aK == 0 {
		k = ad
		goto b
	}
	goto H
Z:
	aK = 0
	goto ab
I:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aL = 0
	if e == aL {
		goto ac
	}
	t = aL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bL + t
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	m.StepsLeft = b - 1
	bN = Fn6282(m, bM)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+t))))
	m.StepsLeft = b - 1
	bP = Fn6282(m, bO)
	a = m.M
	b = m.StepsLeft
	aN = bN - bP
	if aN != 0 {
		X = aN
		goto n
	}
	W = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bQ == W {
		X = W
		goto n
	}
	aO = t + 1
	if uint32(aO) < uint32(e) {
		t = aO
		goto ad
	}
	X = W
n:
	aP = X
ae:
	if aP == 0 {
		k = ac
		goto b
	}
	goto J
ac:
	aP = 0
	goto ae
K:
	aU = 0
	goto M
}
func Fn11285(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Z, ac, aA, aB, cJ, cK, cL, aC, aD, aE, aF, cM, b, aG, k, aH int32
	var at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, n, f, q, ad, d, g, ae int32
	var r, af, s, ag, t, dH, dI, dJ, dK, dL, dM, dN, dO, ah, ai, aj int32
	var ak, aI, aa, aJ, au, aK, dP, aL, dQ, aM, dR, dS, av, aN, dT, dU int32
	var dV, dW, aO, aP, aw, aQ, aR, p, u, v, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, dX, c, a1, l, a2, ax, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, o, h, w, al, e, i, am, x, an, y, ao, z, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, ap, aq, ar, as, a3, ab, a4, ay, a5, e0, a6 int32
	var e1, a7, e2, e3, az, a8, e4, e5, e6, e7, a9, ba, e8 int32
	var bb, bc, bd, be, bf, bg, bh, bi, e9, bj, bk, bl, bm, bn, bo, bp int64
	var bq, fa, br, fb, bs, fc, bt, fd, bu, fe, bv, ff, bw, fg, bx, fh int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, I, J, K, L, N, O, P int64
	var Q, A, fi, B, fj, C, fk, D, fl, fm, fn, fo, fp, bH, fq, fr int64
	var fs, ft, fu, fv, fw, fx, bI, fy, fz, fA, fB, fC, fD, fE, fF, bJ int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, bK, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, bL, fW, fX, fY, fZ, f0, f1, f2, f3, bM, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, bN, gc, gd, ge, gf, gg, gh, gi, gj, bO, gk, gl, gm int64
	var gn, gp, gq, gr, gs, bP, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB int64
	var gC, gD, gE, gF, gG, gH, gI, bR, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var bS, gR, gS, gT, gU, gV, gW, gX, gY, bT, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, bU, g7, g8, g9, ha, hb, hc, hd, he, hf, bV, hg, hh, hi int64
	var hj, hk, hl, hm, hn, bW, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, bX, bY, bZ, b0, b1, b2, b3, b4, hE, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, hF, cd, hG, ce, hH, cf, hI, cg, hJ int64
	var ch, hK, ci, hL, cj, hM, ck, cl, cm, cn, co, cp, cq, cr, cs, R int64
	var S, T, U, V, W, X, Y, E, hN, F, hO, G, hP, H, hQ, hR int64
	var hS, hT, hU, ct, hV, hW, hX, hY, hZ, h0, h1, h2, cu, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, cv, ib, ic, id, ie, ig, ih, ii, ij, cw, ik int64
	var il, im, in, io, ip, iq, ir, cx, is, it, iu, iv, iw, ix, iy, iz int64
	var cy, iA, iB, iC, iD, iE, iF, iG, iH, cz, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, cA, iQ, iR, iS, iT, iU, iV, iW, iX, cB, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, cC, i6, i7, i8, i9, ja, jb, jc, jd, cD, je, jf int64
	var jg, jh, ji, jj, jk, jl, cE, jm, jn, jo, jp, jq, jr, js, jt, cF int64
	var ju, jv, jw, jx, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, cH, jL, jM, jN, jO, jP, jQ, jR, jS, cI, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ac = int32(uint32(Z) >> 3)
	aA = Z & 7
	if aA != 0 {
		goto c
	}
	cL = 128
	*(*uint8)(unsafe.Add(a, uint32(l1+ac)+64)) = uint8(cL)
d:
	aC = ac + 1
	if 256 <= uint32(Z) {
		goto e
	}
	if 247 < uint32(Z) {
		goto a
	}
	aw = aC
f:
	aQ = 32 - aw
	if aQ == 0 {
		goto a
	}
	base.MemoryFill(m, l1+aw - -64, int32(0), aQ)
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	p = 16711935
	u = 8
	v = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = base.I32_rotr(aR&p, u) | base.I32_rotr(aR, v)&p
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = base.I32_rotr(aS&p, u) | base.I32_rotr(aS, v)&p
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = base.I32_rotr(aT&p, u) | base.I32_rotr(aT, v)&p
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = base.I32_rotr(aU&p, u) | base.I32_rotr(aU, v)&p
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = base.I32_rotr(aV&p, u) | base.I32_rotr(aV, v)&p
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = base.I32_rotr(aW&p, u) | base.I32_rotr(aW, v)&p
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = base.I32_rotr(aX&p, u) | base.I32_rotr(aX, v)&p
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = base.I32_rotr(aY&p, u) | base.I32_rotr(aY, v)&p
	aZ = -64
	a0 = l1 - aZ
	dX = m.G0
	c = dX + aZ
	a1 = a0 & 7
	l = a0
	a2 = 1
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if a1 != 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	hF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc ^ hF
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ hG
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	hH = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ce ^ hH
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hI = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf ^ hI
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	hJ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cg ^ hJ
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hK = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch ^ hK
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hL = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci ^ hL
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	hM = *(*int64)(unsafe.Add(a, uint32(l)+56))
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cs = cj ^ hM
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cs
	ax = 16384
	R = ck
	S = cl
	T = cm
	U = cn
	V = co
	W = cp
	X = cq
	Y = cr
j:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 29
	o = 2040
	h = 3
	hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	F = 37
	hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	G = 45
	hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	H = 53
	w = 56
	hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	al = base.I32_wrap_i64(U)
	e = 6
	i = 16320
	hR = *(*int64)(unsafe.Add(a, uint32(al<<(uint(e)%32)&i)+uint32(_consts[40])))
	am = base.I32_wrap_i64(T)
	x = 2
	hS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[41])))
	an = base.I32_wrap_i64(S)
	y = 10
	hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[42])))
	ao = base.I32_wrap_i64(R)
	z = 18
	hU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(z)%32))&i)+uint32(_consts[43])))
	ct = hN ^ (hO ^ (hP ^ (hQ ^ (hR ^ (hS ^ (hT ^ hU))))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	hV = *(*int64)(unsafe.Add(a, uint32(eS<<(uint(e)%32))+uint32(_consts[37])))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	hW = *(*int64)(unsafe.Add(a, uint32(eT<<(uint(e)%32))+uint32(_consts[38])))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	hX = *(*int64)(unsafe.Add(a, uint32(eU<<(uint(e)%32))+uint32(_consts[39])))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	hY = *(*int64)(unsafe.Add(a, uint32(eV<<(uint(e)%32))+uint32(_consts[44])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	hZ = *(*int64)(unsafe.Add(a, uint32(eW<<(uint(e)%32))+uint32(_consts[40])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h0 = *(*int64)(unsafe.Add(a, uint32(eX<<(uint(e)%32))+uint32(_consts[41])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(eY<<(uint(e)%32))+uint32(_consts[43])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ<<(uint(e)%32))+uint32(_consts[42])))
	cu = ct ^ (hV ^ (hW ^ (hX ^ (hY ^ (hZ ^ (h0 ^ (h1 ^ h2)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cu
	ap = base.I32_wrap_i64(Y)
	h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(z)%32))&i)+uint32(_consts[43])))
	h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	h8 = *(*int64)(unsafe.Add(a, uint32(am<<(uint(e)%32)&i)+uint32(_consts[40])))
	h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[41])))
	ia = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[42])))
	cv = h3 ^ (h4 ^ (h5 ^ (h6 ^ (h7 ^ (h8 ^ (h9 ^ ia))))))
	ib = *(*int64)(unsafe.Add(a, uint32(eK<<(uint(e)%32))+uint32(_consts[43])))
	ic = *(*int64)(unsafe.Add(a, uint32(eL<<(uint(e)%32))+uint32(_consts[37])))
	id = *(*int64)(unsafe.Add(a, uint32(eM<<(uint(e)%32))+uint32(_consts[38])))
	ie = *(*int64)(unsafe.Add(a, uint32(eN<<(uint(e)%32))+uint32(_consts[39])))
	ig = *(*int64)(unsafe.Add(a, uint32(eO<<(uint(e)%32))+uint32(_consts[44])))
	ih = *(*int64)(unsafe.Add(a, uint32(eP<<(uint(e)%32))+uint32(_consts[40])))
	ii = *(*int64)(unsafe.Add(a, uint32(eQ<<(uint(e)%32))+uint32(_consts[42])))
	ij = *(*int64)(unsafe.Add(a, uint32(eR<<(uint(e)%32))+uint32(_consts[41])))
	cw = cv ^ (ib ^ (ic ^ (id ^ (ie ^ (ig ^ (ih ^ (ii ^ ij)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[42])))
	aq = base.I32_wrap_i64(X)
	il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(z)%32))&i)+uint32(_consts[43])))
	im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	iq = *(*int64)(unsafe.Add(a, uint32(an<<(uint(e)%32)&i)+uint32(_consts[40])))
	ir = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[41])))
	cx = ik ^ (il ^ (im ^ (in ^ (io ^ (ip ^ (iq ^ ir))))))
	is = *(*int64)(unsafe.Add(a, uint32(eC<<(uint(e)%32))+uint32(_consts[42])))
	it = *(*int64)(unsafe.Add(a, uint32(eD<<(uint(e)%32))+uint32(_consts[43])))
	iu = *(*int64)(unsafe.Add(a, uint32(eE<<(uint(e)%32))+uint32(_consts[37])))
	iv = *(*int64)(unsafe.Add(a, uint32(eF<<(uint(e)%32))+uint32(_consts[38])))
	iw = *(*int64)(unsafe.Add(a, uint32(eG<<(uint(e)%32))+uint32(_consts[39])))
	ix = *(*int64)(unsafe.Add(a, uint32(eH<<(uint(e)%32))+uint32(_consts[44])))
	iy = *(*int64)(unsafe.Add(a, uint32(eI<<(uint(e)%32))+uint32(_consts[41])))
	iz = *(*int64)(unsafe.Add(a, uint32(eJ<<(uint(e)%32))+uint32(_consts[40])))
	cy = cx ^ (is ^ (it ^ (iu ^ (iv ^ (iw ^ (ix ^ (iy ^ iz)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	iA = *(*int64)(unsafe.Add(a, uint32(ap<<(uint(e)%32)&i)+uint32(_consts[40])))
	iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[41])))
	ar = base.I32_wrap_i64(W)
	iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[42])))
	as = base.I32_wrap_i64(V)
	iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(z)%32))&i)+uint32(_consts[43])))
	iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	cz = iA ^ (iB ^ (iC ^ (iD ^ (iE ^ (iF ^ (iG ^ iH))))))
	iI = *(*int64)(unsafe.Add(a, uint32(eu<<(uint(e)%32))+uint32(_consts[40])))
	iJ = *(*int64)(unsafe.Add(a, uint32(ev<<(uint(e)%32))+uint32(_consts[41])))
	iK = *(*int64)(unsafe.Add(a, uint32(ew<<(uint(e)%32))+uint32(_consts[42])))
	iL = *(*int64)(unsafe.Add(a, uint32(ex<<(uint(e)%32))+uint32(_consts[43])))
	iM = *(*int64)(unsafe.Add(a, uint32(ey<<(uint(e)%32))+uint32(_consts[37])))
	iN = *(*int64)(unsafe.Add(a, uint32(ez<<(uint(e)%32))+uint32(_consts[38])))
	iO = *(*int64)(unsafe.Add(a, uint32(eA<<(uint(e)%32))+uint32(_consts[44])))
	iP = *(*int64)(unsafe.Add(a, uint32(eB<<(uint(e)%32))+uint32(_consts[39])))
	cA = cz ^ (iI ^ (iJ ^ (iK ^ (iL ^ (iM ^ (iN ^ (iO ^ iP)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cA
	iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	iR = *(*int64)(unsafe.Add(a, uint32(aq<<(uint(e)%32)&i)+uint32(_consts[40])))
	iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[41])))
	iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(y)%32))&i)+uint32(_consts[42])))
	iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(z)%32))&i)+uint32(_consts[43])))
	iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	iW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	iX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	cB = iQ ^ (iR ^ (iS ^ (iT ^ (iU ^ (iV ^ (iW ^ iX))))))
	iY = *(*int64)(unsafe.Add(a, uint32(em<<(uint(e)%32))+uint32(_consts[44])))
	iZ = *(*int64)(unsafe.Add(a, uint32(en<<(uint(e)%32))+uint32(_consts[40])))
	i0 = *(*int64)(unsafe.Add(a, uint32(eo<<(uint(e)%32))+uint32(_consts[41])))
	i1 = *(*int64)(unsafe.Add(a, uint32(ep<<(uint(e)%32))+uint32(_consts[42])))
	i2 = *(*int64)(unsafe.Add(a, uint32(eq<<(uint(e)%32))+uint32(_consts[43])))
	i3 = *(*int64)(unsafe.Add(a, uint32(er<<(uint(e)%32))+uint32(_consts[37])))
	i4 = *(*int64)(unsafe.Add(a, uint32(es<<(uint(e)%32))+uint32(_consts[39])))
	i5 = *(*int64)(unsafe.Add(a, uint32(et<<(uint(e)%32))+uint32(_consts[38])))
	cC = cB ^ (iY ^ (iZ ^ (i0 ^ (i1 ^ (i2 ^ (i3 ^ (i4 ^ i5)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cC
	i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	i8 = *(*int64)(unsafe.Add(a, uint32(ar<<(uint(e)%32)&i)+uint32(_consts[40])))
	i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32))&i)+uint32(_consts[41])))
	ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[42])))
	jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(z)%32))&i)+uint32(_consts[43])))
	jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	cD = i6 ^ (i7 ^ (i8 ^ (i9 ^ (ja ^ (jb ^ (jc ^ jd))))))
	je = *(*int64)(unsafe.Add(a, uint32(ee<<(uint(e)%32))+uint32(_consts[39])))
	jf = *(*int64)(unsafe.Add(a, uint32(ef<<(uint(e)%32))+uint32(_consts[44])))
	jg = *(*int64)(unsafe.Add(a, uint32(eg<<(uint(e)%32))+uint32(_consts[40])))
	jh = *(*int64)(unsafe.Add(a, uint32(eh<<(uint(e)%32))+uint32(_consts[41])))
	ji = *(*int64)(unsafe.Add(a, uint32(ei<<(uint(e)%32))+uint32(_consts[42])))
	jj = *(*int64)(unsafe.Add(a, uint32(ej<<(uint(e)%32))+uint32(_consts[43])))
	jk = *(*int64)(unsafe.Add(a, uint32(ek<<(uint(e)%32))+uint32(_consts[38])))
	jl = *(*int64)(unsafe.Add(a, uint32(el<<(uint(e)%32))+uint32(_consts[37])))
	cE = cD ^ (je ^ (jf ^ (jg ^ (jh ^ (ji ^ (jj ^ (jk ^ jl)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	jn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	jp = *(*int64)(unsafe.Add(a, uint32(as<<(uint(e)%32)&i)+uint32(_consts[40])))
	jq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[41])))
	jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[42])))
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(z)%32))&i)+uint32(_consts[43])))
	jt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	cF = jm ^ (jn ^ (jo ^ (jp ^ (jq ^ (jr ^ (js ^ jt))))))
	ju = *(*int64)(unsafe.Add(a, uint32(d6<<(uint(e)%32))+uint32(_consts[38])))
	jv = *(*int64)(unsafe.Add(a, uint32(d7<<(uint(e)%32))+uint32(_consts[39])))
	jw = *(*int64)(unsafe.Add(a, uint32(d8<<(uint(e)%32))+uint32(_consts[44])))
	jx = *(*int64)(unsafe.Add(a, uint32(d9<<(uint(e)%32))+uint32(_consts[40])))
	jy = *(*int64)(unsafe.Add(a, uint32(ea<<(uint(e)%32))+uint32(_consts[41])))
	jz = *(*int64)(unsafe.Add(a, uint32(eb<<(uint(e)%32))+uint32(_consts[42])))
	jA = *(*int64)(unsafe.Add(a, uint32(ec<<(uint(e)%32))+uint32(_consts[37])))
	jB = *(*int64)(unsafe.Add(a, uint32(ed<<(uint(e)%32))+uint32(_consts[43])))
	cG = cF ^ (ju ^ (jv ^ (jw ^ (jx ^ (jy ^ (jz ^ (jA ^ jB)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cG
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[41])))
	jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[42])))
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(z)%32))&i)+uint32(_consts[43])))
	jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[39])))
	jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[40])))
	jJ = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	jK = *(*int64)(unsafe.Add(a, uint32(ao<<(uint(e)%32)&i)+uint32(_consts[40])))
	cH = jC ^ (jD ^ (jE ^ (jF ^ (jG ^ (jH ^ (jI ^ (jJ ^ jK)))))))
	jL = *(*int64)(unsafe.Add(a, uint32(dY<<(uint(e)%32))+uint32(_consts[41])))
	jM = *(*int64)(unsafe.Add(a, uint32(dZ<<(uint(e)%32))+uint32(_consts[42])))
	jN = *(*int64)(unsafe.Add(a, uint32(d0<<(uint(e)%32))+uint32(_consts[43])))
	jO = *(*int64)(unsafe.Add(a, uint32(d1<<(uint(e)%32))+uint32(_consts[37])))
	jP = *(*int64)(unsafe.Add(a, uint32(d2<<(uint(e)%32))+uint32(_consts[38])))
	jQ = *(*int64)(unsafe.Add(a, uint32(d3<<(uint(e)%32))+uint32(_consts[39])))
	jR = *(*int64)(unsafe.Add(a, uint32(d4<<(uint(e)%32))+uint32(_consts[40])))
	jS = *(*int64)(unsafe.Add(a, uint32(d5<<(uint(e)%32))+uint32(_consts[44])))
	cI = cH ^ (jL ^ (jM ^ (jN ^ (jO ^ (jP ^ (jQ ^ (jR ^ jS)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = cI
	a3 = ax + 8
	if a3 != 16464 {
		ax = a3
		R = cH
		S = cx
		T = cv
		U = ct
		V = cF
		W = cD
		X = cB
		Y = cz
		goto j
	}
	if a1 != 0 {
		goto k
	}
	jT = *(*int64)(unsafe.Add(a, uint32(l)))
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = jT ^ jU ^ cI
	jV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = jV ^ jW ^ cy
	jX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = jX ^ jY ^ cw
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = jZ ^ j0 ^ cu
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = j1 ^ j2 ^ cG
	j3 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j3 ^ j4 ^ cE
	j5 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = j5 ^ j6 ^ cC
	j7 = *(*int64)(unsafe.Add(a, uint32(l)+56))
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = j7 ^ j8 ^ cA
l:
	ba = a2 - 1
	if ba != 0 {
		l = l - -64
		a2 = ba
		goto g
	}
	if l0 == 0 {
		goto m
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.StepsLeft = j - 1
	Fn6408(m, l1, 168)
	a = m.M
	j = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto n
	}
	m.StepsLeft = j
	return 1
c:
	aB = l1 + ac
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+64)))
	cK = cJ | int32(base.Ui32(int32(128))>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(aB)+64)) = uint8(cK)
	goto d
e:
	if 503 < uint32(Z) {
		goto b
	}
	aD = 63 - ac
	if aD == 0 {
		goto b
	}
	base.MemoryFill(m, l1+aC - -64, int32(0), aD)
b:
	aE = -64
	aF = l1 - aE
	cM = m.G0
	b = cM + aE
	aG = aF & 7
	k = aF
	aH = 1
o:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if aG != 0 {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq ^ fa
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br ^ fb
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs ^ fc
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	fd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt ^ fd
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu ^ fe
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv ^ ff
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw ^ fg
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	fh = *(*int64)(unsafe.Add(a, uint32(k)+56))
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	bE = bw
	bF = bx
	bG = bx ^ fh
q:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	at = 16384
	I = by
	J = bz
	K = bA
	L = bB
	N = bC
	O = bD
	P = bE
	Q = bF
r:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	A = 29
	n = 2040
	f = 3
	fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	B = 37
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	C = 45
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	D = 53
	q = 56
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	ad = base.I32_wrap_i64(L)
	d = 6
	g = 16320
	fm = *(*int64)(unsafe.Add(a, uint32(ad<<(uint(d)%32)&g)+uint32(_consts[40])))
	ae = base.I32_wrap_i64(K)
	r = 2
	fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[41])))
	af = base.I32_wrap_i64(J)
	s = 10
	fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[42])))
	ag = base.I32_wrap_i64(I)
	t = 18
	fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(t)%32))&g)+uint32(_consts[43])))
	bH = fi ^ (fj ^ (fk ^ (fl ^ (fm ^ (fn ^ (fo ^ fp))))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	fq = *(*int64)(unsafe.Add(a, uint32(dH<<(uint(d)%32))+uint32(_consts[37])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	fr = *(*int64)(unsafe.Add(a, uint32(dI<<(uint(d)%32))+uint32(_consts[38])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	fs = *(*int64)(unsafe.Add(a, uint32(dJ<<(uint(d)%32))+uint32(_consts[39])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	ft = *(*int64)(unsafe.Add(a, uint32(dK<<(uint(d)%32))+uint32(_consts[44])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fu = *(*int64)(unsafe.Add(a, uint32(dL<<(uint(d)%32))+uint32(_consts[40])))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	fv = *(*int64)(unsafe.Add(a, uint32(dM<<(uint(d)%32))+uint32(_consts[41])))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	fw = *(*int64)(unsafe.Add(a, uint32(dN<<(uint(d)%32))+uint32(_consts[43])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	fx = *(*int64)(unsafe.Add(a, uint32(dO<<(uint(d)%32))+uint32(_consts[42])))
	bI = bH ^ (fq ^ (fr ^ (fs ^ (ft ^ (fu ^ (fv ^ (fw ^ fx)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	ah = base.I32_wrap_i64(Q)
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&g)+uint32(_consts[43])))
	fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	fD = *(*int64)(unsafe.Add(a, uint32(ae<<(uint(d)%32)&g)+uint32(_consts[40])))
	fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[41])))
	fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[42])))
	bJ = fy ^ (fz ^ (fA ^ (fB ^ (fC ^ (fD ^ (fE ^ fF))))))
	fG = *(*int64)(unsafe.Add(a, uint32(dz<<(uint(d)%32))+uint32(_consts[43])))
	fH = *(*int64)(unsafe.Add(a, uint32(dA<<(uint(d)%32))+uint32(_consts[37])))
	fI = *(*int64)(unsafe.Add(a, uint32(dB<<(uint(d)%32))+uint32(_consts[38])))
	fJ = *(*int64)(unsafe.Add(a, uint32(dC<<(uint(d)%32))+uint32(_consts[39])))
	fK = *(*int64)(unsafe.Add(a, uint32(dD<<(uint(d)%32))+uint32(_consts[44])))
	fL = *(*int64)(unsafe.Add(a, uint32(dE<<(uint(d)%32))+uint32(_consts[40])))
	fM = *(*int64)(unsafe.Add(a, uint32(dF<<(uint(d)%32))+uint32(_consts[42])))
	fN = *(*int64)(unsafe.Add(a, uint32(dG<<(uint(d)%32))+uint32(_consts[41])))
	bK = bJ ^ (fG ^ (fH ^ (fI ^ (fJ ^ (fK ^ (fL ^ (fM ^ fN)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[42])))
	ai = base.I32_wrap_i64(P)
	fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&g)+uint32(_consts[43])))
	fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	fU = *(*int64)(unsafe.Add(a, uint32(af<<(uint(d)%32)&g)+uint32(_consts[40])))
	fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[41])))
	bL = fO ^ (fP ^ (fQ ^ (fR ^ (fS ^ (fT ^ (fU ^ fV))))))
	fW = *(*int64)(unsafe.Add(a, uint32(dr<<(uint(d)%32))+uint32(_consts[42])))
	fX = *(*int64)(unsafe.Add(a, uint32(ds<<(uint(d)%32))+uint32(_consts[43])))
	fY = *(*int64)(unsafe.Add(a, uint32(dt<<(uint(d)%32))+uint32(_consts[37])))
	fZ = *(*int64)(unsafe.Add(a, uint32(du<<(uint(d)%32))+uint32(_consts[38])))
	f0 = *(*int64)(unsafe.Add(a, uint32(dv<<(uint(d)%32))+uint32(_consts[39])))
	f1 = *(*int64)(unsafe.Add(a, uint32(dw<<(uint(d)%32))+uint32(_consts[44])))
	f2 = *(*int64)(unsafe.Add(a, uint32(dx<<(uint(d)%32))+uint32(_consts[41])))
	f3 = *(*int64)(unsafe.Add(a, uint32(dy<<(uint(d)%32))+uint32(_consts[40])))
	bM = bL ^ (fW ^ (fX ^ (fY ^ (fZ ^ (f0 ^ (f1 ^ (f2 ^ f3)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	f4 = *(*int64)(unsafe.Add(a, uint32(ah<<(uint(d)%32)&g)+uint32(_consts[40])))
	f5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[41])))
	aj = base.I32_wrap_i64(O)
	f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[42])))
	ak = base.I32_wrap_i64(N)
	f7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&g)+uint32(_consts[43])))
	f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	bN = f4 ^ (f5 ^ (f6 ^ (f7 ^ (f8 ^ (f9 ^ (ga ^ gb))))))
	gc = *(*int64)(unsafe.Add(a, uint32(dj<<(uint(d)%32))+uint32(_consts[40])))
	gd = *(*int64)(unsafe.Add(a, uint32(dk<<(uint(d)%32))+uint32(_consts[41])))
	ge = *(*int64)(unsafe.Add(a, uint32(dl<<(uint(d)%32))+uint32(_consts[42])))
	gf = *(*int64)(unsafe.Add(a, uint32(dm<<(uint(d)%32))+uint32(_consts[43])))
	gg = *(*int64)(unsafe.Add(a, uint32(dn<<(uint(d)%32))+uint32(_consts[37])))
	gh = *(*int64)(unsafe.Add(a, uint32(do<<(uint(d)%32))+uint32(_consts[38])))
	gi = *(*int64)(unsafe.Add(a, uint32(dp<<(uint(d)%32))+uint32(_consts[44])))
	gj = *(*int64)(unsafe.Add(a, uint32(dq<<(uint(d)%32))+uint32(_consts[39])))
	bO = bN ^ (gc ^ (gd ^ (ge ^ (gf ^ (gg ^ (gh ^ (gi ^ gj)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	gl = *(*int64)(unsafe.Add(a, uint32(ai<<(uint(d)%32)&g)+uint32(_consts[40])))
	gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[41])))
	gn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&g)+uint32(_consts[42])))
	gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(t)%32))&g)+uint32(_consts[43])))
	gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	bP = gk ^ (gl ^ (gm ^ (gn ^ (gp ^ (gq ^ (gr ^ gs))))))
	gt = *(*int64)(unsafe.Add(a, uint32(db<<(uint(d)%32))+uint32(_consts[44])))
	gu = *(*int64)(unsafe.Add(a, uint32(dc<<(uint(d)%32))+uint32(_consts[40])))
	gv = *(*int64)(unsafe.Add(a, uint32(dd<<(uint(d)%32))+uint32(_consts[41])))
	gw = *(*int64)(unsafe.Add(a, uint32(de<<(uint(d)%32))+uint32(_consts[42])))
	gx = *(*int64)(unsafe.Add(a, uint32(df<<(uint(d)%32))+uint32(_consts[43])))
	gy = *(*int64)(unsafe.Add(a, uint32(dg<<(uint(d)%32))+uint32(_consts[37])))
	gz = *(*int64)(unsafe.Add(a, uint32(dh<<(uint(d)%32))+uint32(_consts[39])))
	gA = *(*int64)(unsafe.Add(a, uint32(di<<(uint(d)%32))+uint32(_consts[38])))
	bQ = bP ^ (gt ^ (gu ^ (gv ^ (gw ^ (gx ^ (gy ^ (gz ^ gA)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	gD = *(*int64)(unsafe.Add(a, uint32(aj<<(uint(d)%32)&g)+uint32(_consts[40])))
	gE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[41])))
	gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[42])))
	gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(t)%32))&g)+uint32(_consts[43])))
	gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	bR = gB ^ (gC ^ (gD ^ (gE ^ (gF ^ (gG ^ (gH ^ gI))))))
	gJ = *(*int64)(unsafe.Add(a, uint32(c3<<(uint(d)%32))+uint32(_consts[39])))
	gK = *(*int64)(unsafe.Add(a, uint32(c4<<(uint(d)%32))+uint32(_consts[44])))
	gL = *(*int64)(unsafe.Add(a, uint32(c5<<(uint(d)%32))+uint32(_consts[40])))
	gM = *(*int64)(unsafe.Add(a, uint32(c6<<(uint(d)%32))+uint32(_consts[41])))
	gN = *(*int64)(unsafe.Add(a, uint32(c7<<(uint(d)%32))+uint32(_consts[42])))
	gO = *(*int64)(unsafe.Add(a, uint32(c8<<(uint(d)%32))+uint32(_consts[43])))
	gP = *(*int64)(unsafe.Add(a, uint32(c9<<(uint(d)%32))+uint32(_consts[38])))
	gQ = *(*int64)(unsafe.Add(a, uint32(da<<(uint(d)%32))+uint32(_consts[37])))
	bS = bR ^ (gJ ^ (gK ^ (gL ^ (gM ^ (gN ^ (gO ^ (gP ^ gQ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	gU = *(*int64)(unsafe.Add(a, uint32(ak<<(uint(d)%32)&g)+uint32(_consts[40])))
	gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[41])))
	gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[42])))
	gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(t)%32))&g)+uint32(_consts[43])))
	gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	bT = gR ^ (gS ^ (gT ^ (gU ^ (gV ^ (gW ^ (gX ^ gY))))))
	gZ = *(*int64)(unsafe.Add(a, uint32(cV<<(uint(d)%32))+uint32(_consts[38])))
	g0 = *(*int64)(unsafe.Add(a, uint32(cW<<(uint(d)%32))+uint32(_consts[39])))
	g1 = *(*int64)(unsafe.Add(a, uint32(cX<<(uint(d)%32))+uint32(_consts[44])))
	g2 = *(*int64)(unsafe.Add(a, uint32(cY<<(uint(d)%32))+uint32(_consts[40])))
	g3 = *(*int64)(unsafe.Add(a, uint32(cZ<<(uint(d)%32))+uint32(_consts[41])))
	g4 = *(*int64)(unsafe.Add(a, uint32(c0<<(uint(d)%32))+uint32(_consts[42])))
	g5 = *(*int64)(unsafe.Add(a, uint32(c1<<(uint(d)%32))+uint32(_consts[37])))
	g6 = *(*int64)(unsafe.Add(a, uint32(c2<<(uint(d)%32))+uint32(_consts[43])))
	bU = bT ^ (gZ ^ (g0 ^ (g1 ^ (g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[41])))
	g8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[42])))
	g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&g)+uint32(_consts[43])))
	ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[39])))
	hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[40])))
	he = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	hf = *(*int64)(unsafe.Add(a, uint32(ag<<(uint(d)%32)&g)+uint32(_consts[40])))
	bV = g7 ^ (g8 ^ (g9 ^ (ha ^ (hb ^ (hc ^ (hd ^ (he ^ hf)))))))
	hg = *(*int64)(unsafe.Add(a, uint32(cN<<(uint(d)%32))+uint32(_consts[41])))
	hh = *(*int64)(unsafe.Add(a, uint32(cO<<(uint(d)%32))+uint32(_consts[42])))
	hi = *(*int64)(unsafe.Add(a, uint32(cP<<(uint(d)%32))+uint32(_consts[43])))
	hj = *(*int64)(unsafe.Add(a, uint32(cQ<<(uint(d)%32))+uint32(_consts[37])))
	hk = *(*int64)(unsafe.Add(a, uint32(cR<<(uint(d)%32))+uint32(_consts[38])))
	hl = *(*int64)(unsafe.Add(a, uint32(cS<<(uint(d)%32))+uint32(_consts[39])))
	hm = *(*int64)(unsafe.Add(a, uint32(cT<<(uint(d)%32))+uint32(_consts[40])))
	hn = *(*int64)(unsafe.Add(a, uint32(cU<<(uint(d)%32))+uint32(_consts[44])))
	bW = bV ^ (hg ^ (hh ^ (hi ^ (hj ^ (hk ^ (hl ^ (hm ^ hn)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	aI = at + 8
	if aI != 16464 {
		at = aI
		I = bV
		J = bL
		K = bJ
		L = bH
		N = bT
		O = bR
		P = bP
		Q = bN
		goto r
	}
	if aG != 0 {
		goto s
	}
	ho = *(*int64)(unsafe.Add(a, uint32(k)))
	hp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ho ^ hp ^ bW
	hq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = hq ^ hr ^ bM
	hs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = hs ^ ht ^ bK
	hu = *(*int64)(unsafe.Add(a, uint32(k)+24))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = hu ^ hv ^ bI
	hw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = hw ^ hx ^ bU
	hy = *(*int64)(unsafe.Add(a, uint32(k)+40))
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = hy ^ hz ^ bS
	hA = *(*int64)(unsafe.Add(a, uint32(k)+48))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hA ^ hB ^ bQ
	hC = *(*int64)(unsafe.Add(a, uint32(k)+56))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = hC ^ hD ^ bO
t:
	aP = aH - 1
	if aP != 0 {
		k = k - -64
		aH = aP
		goto o
	}
	aw = 0
	goto f
p:
	bb = *(*int64)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi ^ e9
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj ^ bh
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk ^ bg
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl ^ bf
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm ^ be
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn ^ bd
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo ^ bc
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	by = bi
	bz = bj
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	bF = bp
	bG = bp ^ bb
	goto q
s:
	aa = -64
u:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	aJ = l1 + aa
	au = -64
	aK = aJ - au
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = k + aa
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL-au))))
	aM = b + aa
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aM-au))))
	dS = dP ^ (dQ ^ dR)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dS)
	av = 65
	aN = aJ + av
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aL+av))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+av))))
	dW = dT ^ (dU ^ dV)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dW)
	aO = aa + 2
	if aO != 0 {
		aa = aO
		goto u
	}
	goto t
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hE = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ hE
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5 ^ b3
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b6 ^ b2
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7 ^ b1
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8 ^ b0
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9 ^ bZ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ca ^ bY
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ck = b4
	cl = b5
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = ca
	cr = cb
	cs = cb ^ bX
	goto i
k:
	ab = -64
v:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a4 = l1 + ab
	ay = -64
	a5 = a4 - ay
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = l + ab
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-ay))))
	a7 = c + ab
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-ay))))
	e3 = e0 ^ (e1 ^ e2)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(e3)
	az = 65
	a8 = a4 + az
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+az))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+az))))
	e7 = e4 ^ (e5 ^ e6)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(e7)
	a9 = ab + 2
	if a9 != 0 {
		ab = a9
		goto v
	}
	goto l
m:
	m.StepsLeft = j
	return 0
n:
	m.StepsLeft = j
	return 0
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, s, aN, q, dH, dI, dJ, x, G, H, y, V, dK, aO, dL, z int32
	var A, r, f, aP, dM, I, W, X, t, aQ, J, dN, u, dO, d, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, dP, K, L, B, N, Y int32
	var Z, aa, ab, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, g, bg, bh, h, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, j int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, af, ag, ah int32
	var bR, bS, bT, bU, bV, bW, bX, ai, aj, ak, bY, bZ, b0, b1, b2, b3 int32
	var al, am, an, b4, b5, b6, b7, v, b8, C, b9, ca, dQ, cb, dR, dS int32
	var ao, dT, dU, dV, ap, O, dW, dX, dY, cc, P, cd, dZ, ce, cf, aq int32
	var ar, as, at, d0, e, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var d1, Q, R, D, S, au, av, aw, ax, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, k, cF, cG, l, cH, cI, cJ, cK, cL int32
	var cM, cN, n, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, ay, az, aA, c8, c9, da, db, dc int32
	var dd, de, df, aB, aC, aD, dg, dh, di, dj, dk, dl, dm, aE, aF, aG int32
	var dn, do, dp, dq, dr, ds, aH, aI, aJ, dt, du, dv, dw, w, dx, E int32
	var dy, dz, d2, dA, d3, d4, aK, d5, d6, d7, aL, T, d8, d9, ea, dB int32
	var dC, F, dD, dE, eb, dF, ec, ed, dG, ee, ef, eg, aM, U, eh, ei int32
	var ej int32
	var p int64
	_ = dN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		z = l1
		A = l2
		r = l3
		goto a
	}
	aN = 0
	if base.B2i32(l3 == aN)|base.B2i32(63 < uint32(s)) == aN {
		goto c
	}
	G = l1
	H = l2
	y = l3
	V = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if y == 0 {
		goto b
	}
	if V != 64 {
		z = G
		A = H
		r = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = dK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		z = G
		A = H
		r = y
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL + 1
	z = G
	A = H
	r = y
a:
	f = b + 32
	aP = r & -64
	if aP != 0 {
		goto e
	}
	aq = z
	ar = A
f:
	as = r & 63
	if as == 0 {
		goto b
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	at = b + 48
	d0 = m.G0
	e = d0 + -64
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = at
	R = at
	D = 64
	S = d1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = cq
	av = cp
	aw = co
	ax = cn
	cr = S
	cs = cm
	ct = ci
	cu = 1634760805
	cv = 857760878
	cw = 2036477234
	cx = ck
	cy = cg
	cz = cj
	cA = cl
	cB = ch
	cC = 1797285236
	cD = 22
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = ax + cC
	k = 16
	cF = base.I32_rotl(cy^cE, k)
	cG = cz + cF
	l = 12
	cH = base.I32_rotl(ax^cG, l)
	cI = cH + cE
	cJ = au + cu
	cK = base.I32_rotl(cr^cJ, k)
	cL = cs + cK
	cM = base.I32_rotl(au^cL, l)
	cN = cM + cJ
	n = 8
	cO = base.I32_rotl(cN^cK, n)
	cP = cO + cL
	o = 7
	cQ = base.I32_rotl(cP^cM, o)
	cR = cI + cQ
	cS = aw + cw
	cT = base.I32_rotl(cB^cS, k)
	cU = cx + cT
	cV = base.I32_rotl(aw^cU, l)
	cW = cV + cS
	cX = base.I32_rotl(cW^cT, n)
	cY = base.I32_rotl(cR^cX, k)
	cZ = av + cv
	c0 = base.I32_rotl(ct^cZ, k)
	c1 = cA + c0
	c2 = base.I32_rotl(av^c1, l)
	c3 = c2 + cZ
	c4 = base.I32_rotl(c3^c0, n)
	c5 = c4 + c1
	c6 = cY + c5
	c7 = base.I32_rotl(c6^cQ, l)
	ay = c7 + cR
	az = base.I32_rotl(ay^cY, n)
	aA = az + c6
	c8 = base.I32_rotl(aA^c7, o)
	c9 = base.I32_rotl(cF^cI, n)
	da = c9 + cG
	db = base.I32_rotl(da^cH, o)
	dc = cW + db
	dd = base.I32_rotl(c4^dc, k)
	de = cP + dd
	df = base.I32_rotl(de^db, l)
	aB = df + dc
	aC = base.I32_rotl(aB^dd, n)
	aD = aC + de
	dg = base.I32_rotl(aD^df, o)
	dh = cU + cX
	di = base.I32_rotl(dh^cV, o)
	dj = c3 + di
	dk = base.I32_rotl(cO^dj, k)
	dl = da + dk
	dm = base.I32_rotl(dl^di, l)
	aE = dm + dj
	aF = base.I32_rotl(aE^dk, n)
	aG = aF + dl
	dn = base.I32_rotl(aG^dm, o)
	do = base.I32_rotl(c2^c5, o)
	dp = do + cN
	dq = base.I32_rotl(c9^dp, k)
	dr = dh + dq
	ds = base.I32_rotl(dr^do, l)
	aH = ds + dp
	aI = base.I32_rotl(aH^dq, n)
	aJ = aI + dr
	dt = base.I32_rotl(aJ^ds, o)
	du = 2
	dv = cD - du
	if uint32(du) < uint32(dv) {
		au = c8
		av = dt
		aw = dn
		ax = dg
		cr = aF
		cs = aD
		ct = aC
		cu = aH
		cv = aE
		cw = aB
		cx = aJ
		cy = aI
		cz = aG
		cA = aA
		cB = az
		cC = ay
		cD = dv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aI + cg
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = az + ch
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC + ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aF + S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG + cj
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ + ck
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA + cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD + cm
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dg + cn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dn + co
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dt + cp
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8 + cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay + 1797285236
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 2036477234
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE + 857760878
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1634760805
	dw = 64
	if uint32(dw) <= uint32(D) {
		goto i
	}
	w = D
j:
	dx = 0
	if D != 1 {
		goto k
	}
	T = dx
l:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R+T))))
	ea = d8 ^ d9
	*(*uint8)(unsafe.Add(a, uint32(Q+T))) = uint8(ea)
m:
	dB = D - w
	if dB != 0 {
		Q = Q + w
		R = R + w
		D = dB
		S = S + 1
		goto g
	}
	dC = 0
	if as != 1 {
		goto n
	}
	U = dC
o:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U+at))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(U+aq))) = uint8(ej)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
b:
	m.StepsLeft = c
	return 1
c:
	q = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+(b+s+48)))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	dJ = dH ^ dI
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(dJ)
	x = q + 1
	if q == l3-1 {
		goto r
	}
	if uint32(q+s) < 63 {
		q = x
		goto q
	}
r:
	G = l1 + x
	H = l2 + x
	y = l3 - x
	V = x + s
	goto d
e:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aP
	W = z
	X = A
	t = dM
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = 6
	J = t + int32(uint32(I)>>(uint(aQ)%32))
	dN = base.B2i32(uint32(J) < uint32(t))
	if uint32(J) < uint32(t) {
		goto t
	}
	u = I
u:
	if u != 0 {
		goto v
	}
w:
	if uint32(J) < uint32(t) {
		goto x
	}
	P = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cd = I - u
	if P == 0 {
		goto z
	}
A:
	ce = W + u
	cf = X + u
	if cd != 0 {
		I = cd
		W = ce
		X = cf
		t = P
		goto s
	}
	aq = ce
	ar = cf
	goto f
t:
	u = 0 - t<<(uint(aQ)%32)
	goto u
v:
	dO = m.G0
	d = dO + -64
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = W
	L = X
	B = u
	N = dP
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = a1
	Z = a0
	aa = aZ
	ab = aY
	a2 = N
	a3 = aX
	a4 = aT
	a5 = 1634760805
	a6 = 857760878
	a7 = 2036477234
	a8 = aV
	a9 = aR
	ba = aU
	bb = aW
	bc = aS
	bd = 1797285236
	be = 22
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = ab + bd
	g = 16
	bg = base.I32_rotl(a9^bf, g)
	bh = ba + bg
	h = 12
	bi = base.I32_rotl(ab^bh, h)
	bj = bi + bf
	bk = Y + a5
	bl = base.I32_rotl(a2^bk, g)
	bm = a3 + bl
	bn = base.I32_rotl(Y^bm, h)
	bo = bn + bk
	i = 8
	bp = base.I32_rotl(bo^bl, i)
	bq = bp + bm
	j = 7
	br = base.I32_rotl(bq^bn, j)
	bs = bj + br
	bt = aa + a7
	bu = base.I32_rotl(bc^bt, g)
	bv = a8 + bu
	bw = base.I32_rotl(aa^bv, h)
	bx = bw + bt
	by = base.I32_rotl(bx^bu, i)
	bz = base.I32_rotl(bs^by, g)
	bA = Z + a6
	bB = base.I32_rotl(a4^bA, g)
	bC = bb + bB
	bD = base.I32_rotl(Z^bC, h)
	bE = bD + bA
	bF = base.I32_rotl(bE^bB, i)
	bG = bF + bC
	bH = bz + bG
	bI = base.I32_rotl(bH^br, h)
	ac = bI + bs
	ad = base.I32_rotl(ac^bz, i)
	ae = ad + bH
	bJ = base.I32_rotl(ae^bI, j)
	bK = base.I32_rotl(bg^bj, i)
	bL = bK + bh
	bM = base.I32_rotl(bL^bi, j)
	bN = bx + bM
	bO = base.I32_rotl(bF^bN, g)
	bP = bq + bO
	bQ = base.I32_rotl(bP^bM, h)
	af = bQ + bN
	ag = base.I32_rotl(af^bO, i)
	ah = ag + bP
	bR = base.I32_rotl(ah^bQ, j)
	bS = bv + by
	bT = base.I32_rotl(bS^bw, j)
	bU = bE + bT
	bV = base.I32_rotl(bp^bU, g)
	bW = bL + bV
	bX = base.I32_rotl(bW^bT, h)
	ai = bX + bU
	aj = base.I32_rotl(ai^bV, i)
	ak = aj + bW
	bY = base.I32_rotl(ak^bX, j)
	bZ = base.I32_rotl(bD^bG, j)
	b0 = bZ + bo
	b1 = base.I32_rotl(bK^b0, g)
	b2 = bS + b1
	b3 = base.I32_rotl(b2^bZ, h)
	al = b3 + b0
	am = base.I32_rotl(al^b1, i)
	an = am + b2
	b4 = base.I32_rotl(an^b3, j)
	b5 = 2
	b6 = be - b5
	if uint32(b5) < uint32(b6) {
		Y = bJ
		Z = b4
		aa = bY
		ab = bR
		a2 = aj
		a3 = ah
		a4 = ag
		a5 = al
		a6 = ai
		a7 = af
		a8 = an
		a9 = am
		ba = ak
		bb = ae
		bc = ad
		bd = ac
		be = b6
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am + aR
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad + aS
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ag + aT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj + N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak + aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = an + aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ae + aW
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah + aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bR + aY
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bY + aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b4 + a0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 1797285236
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 2036477234
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai + 857760878
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1634760805
	b7 = 64
	if uint32(b7) <= uint32(B) {
		goto D
	}
	v = B
E:
	b8 = 0
	if B != 1 {
		goto F
	}
	O = b8
G:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(O+d))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	dY = dW ^ dX
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(dY)
H:
	cc = B - v
	if cc != 0 {
		K = K + v
		L = L + v
		B = cc
		N = N + 1
		goto B
	}
	goto w
D:
	v = b7
	goto E
F:
	C = b8
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = K + C
	ca = C + d
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cb = L + C
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = dQ ^ dR
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dS)
	ao = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ao))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cb+ao))))
	dV = dT ^ dU
	*(*uint8)(unsafe.Add(a, uint32(b9+ao))) = uint8(dV)
	ap = C + 2
	if v&126 != ap {
		C = ap
		goto I
	}
	if v&1 == 0 {
		goto H
	}
	O = ap
	goto G
x:
	P = 0
	goto y
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + 1
	goto A
i:
	w = dw
	goto j
k:
	E = dx
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = Q + E
	dz = E + e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = R + E
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	d4 = d2 ^ d3
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(d4)
	aK = 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aK))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+aK))))
	d7 = d5 ^ d6
	*(*uint8)(unsafe.Add(a, uint32(dy+aK))) = uint8(d7)
	aL = E + 2
	if w&126 != aL {
		E = aL
		goto J
	}
	if w&1 == 0 {
		goto m
	}
	T = aL
	goto l
n:
	F = dC
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = F + aq
	dE = F + b
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(dE+48))))
	dF = F + ar
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	ed = eb ^ ec
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(ed)
	dG = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(dE+49))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(dF+dG))))
	eg = ee ^ ef
	*(*uint8)(unsafe.Add(a, uint32(dD+dG))) = uint8(eg)
	aM = F + 2
	if r&62 != aM {
		F = aM
		goto K
	}
	if r&1 == 0 {
		goto p
	}
	U = aM
	goto o
}
func Fn11984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, A, e, d, B, C, D, q, E, F, G, r, H, I int32
	var J, s, K, L, t, N, O, i, u, c, P, Q, R, v, S, T int32
	var U, V, W, X, Y, f, Z, aa, ab, ac, ad, w, ae, af, ag, x int32
	var ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au, y int32
	var av, aw, ax, j, k, ay, az, z, aA, aB, aC, aD, l, h, aE, aF int32
	var aG, aH, aI, aJ int32
	_, _, _ = V, aa, af
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == n {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	e = 149
j:
	if e == -1 {
		goto k
	}
	u = 0
	m.StepsLeft = a - 1
	c = Fn7980(m, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn7971(m, c, 26)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = n
		k = 120
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn6560(m, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn8554(m, 0, X, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ac = Fn6560(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn8015(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	x = w
o:
	m.StepsLeft = a - 1
	ah = Fn7076(m, x, l3, -1, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
p:
	if g == 0 {
		j = f
		k = 524301
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	am = *(*int32)(unsafe.Add(b, uint32(al)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am)+4))
	m.StepsLeft = a - 1
	Fn8024(m, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	*(*int32)(unsafe.Add(b, uint32(aq)+4)) = g
	ar = *(*int32)(unsafe.Add(b, uint32(c)+20))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as)+8))
	m.StepsLeft = a - 1
	Fn6418(m, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn10796(m, g, 13250428, l4, -1, l1, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = y
	if y != 0 {
		goto q
	}
	j = f
	k = 103
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411816)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, k, z, z)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7981(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8529(m, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
c:
	h = l
r:
	if h == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aF = Fn6261(m, aE, h)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	if p == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = a
	return 0
d:
	if o == 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn7981(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
i:
	e = l2
	goto j
k:
	m.StepsLeft = a - 1
	d = Fn6587(m, 13248528)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	F = Fn6558(m, 21)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = F
	m.StepsLeft = a - 1
	r = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = r
	if r != 0 {
		goto v
	}
	s = 524301
w:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770541)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, s, t, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7981(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
f:
	h = i
	goto r
u:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770541)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto f
v:
	m.StepsLeft = a - 1
	I = Fn6649(m, l1, 13250428, d+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = d
		goto f
	}
	s = 100
	goto w
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411816)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	goto c
q:
	m.StepsLeft = a - 1
	Fn8529(m, f)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = c
	goto c
n:
	m.StepsLeft = a - 1
	aj = Fn7071(m, e, l3, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
m:
	m.StepsLeft = a - 1
	aa = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = f
	goto o
s:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6249(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto t
}
func Fn12110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var I, g, h, b, s, J, t, u, K, L, N, v, O, P, n, Q int32
	var R, S, i, w, T, x, U, y, V, z, W, A, c, e, X, Y int32
	var Z, f, B, o, C, p, j, q, aa, r, k, l, ab, ac, ad, D int32
	var E, ae, af, F, ag, ah, ai, G, H, aj, ak int32
	I = m.G0
	g = I - 16
	m.G0 = g
	h = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = h + int32(uint32(b)>>3)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = 1
	u = b & 7
	K = int32(int64(J) | int64(t<<(uint(u)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	if base.B2i32(l3 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		e = l1 + t
		goto a
	}
	if b&32 == 0 {
		goto c
	}
	if b&16 == 0 {
		goto d
	}
	if b&8 == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = 63
	w = S & i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	x = T & i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = U & i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	z = V & i
	if b&4 == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	A = 6
	c = W&63 | (b<<30&1073741824 | z<<24 | y<<18 | x<<12 | w<<(uint(A)%32))
	e = l1 + A
a:
	if l2 == 0 {
		goto b
	}
	if l3|l4 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai+c)+256)))
	H = h + int32(uint32(G)>>3)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = int32(int64(aj) | int64(int32(1)<<(uint(G&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
b:
	m.G0 = g + 16
	m.StepsLeft = d
	return e
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | L&63
	e = l1 + 2
	goto a
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	v = 63
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = N&v | (b<<12&61440 | O&v<<6)
	e = l1 + 3
	goto a
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = 63
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = P&n | (Q&n<<12 | u<<18 | R&n<<6)
	e = l1 + 4
	goto a
f:
	c = b<<24&50331648 | z<<18 | y<<12 | x<<6 | w
	e = l1 + 5
	goto a
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[45]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10938032+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[46])))
	f = Z + c
	if l3 != 0 {
		goto h
	}
	if 255 < uint32(f) {
		goto b
	}
	F = h + int32(uint32(f)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(f&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ah)
	goto b
h:
	B = g + 10
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10893744
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j != p {
		goto l
	}
	r = p
m:
	k = f
	l = r
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 0 < l {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[48])))
	ad = ac | k
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	E = h + int32(uint32(D)>>3)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(int64(ae) | int64(int32(1)<<(uint(D&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(af)
	goto b
i:
	p = C
	goto j
p:
	j = j + 1
	q = q + 4
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < f {
		goto p
	}
	r = j
	goto m
o:
	ab = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(B+l))) = uint8(ab)
	k = int32(uint32(k) >> 6)
	l = l - 1
	goto n
}
func Fn12246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, D, E, F, G, H, k, c int32
	var l, n, I, d, J, K, L, N, O, P, f, o, Q, R, S, T int32
	var U, V, W, g, X, Y, p, Z, aa, ab, ac, ad, q, r, s, t int32
	var u, ae, af, ag, ah, e, v, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = B, K, ag, ap, ar
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j&2 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	g = 23
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	m.StepsLeft = b - 1
	X = Fn5014(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&q != 0 {
		goto j
	}
	s = 2
k:
	t = r & 8
	if t != 0 {
		goto l
	}
	u = s
m:
	m.StepsLeft = b - 1
	ae = Fn12211(m, l0, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae {
	case 0:
		goto n
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	ar = Fn12208(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	x = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	y = Fn12207(m, l0, w, 8, x, 9, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = A
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn12208(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D&8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[49]))
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	G = Fn12207(m, l0, E, 8, F, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	m.StepsLeft = b
	return k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(n) < uint32(c) {
		goto o
	}
	f = c
	o = l
p:
	if f != 0 {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(W), float64(1.015))) + 23
	goto i
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	d = Fn5015(m, l, I+(c+n))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = N + O
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = P
		o = d
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn12208(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, o+Q, R, f)
	goto r
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto s
	}
	h = p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = al + (ak - h)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn12208(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn12208(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	s = 3
	goto k
l:
	u = q
	goto m
s:
	if e != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, v, v+ai-e, e)
	goto v
}
func Fn12309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, v, k, l, w, x, n, ao, ap, d, aZ, aq, y, ar, e, a0 int32
	var z, as, A, B, C, D, E, F, G, H, at, a1, a2, au, I, J int32
	var K, L, N, O, P, Q, av, a3, a4, aw, ax, a5, ay, o, R, az int32
	var aA, a6, S, T, U, g, V, W, X, a7, a8, h, Y, Z, i, aB int32
	var p, a9, aa, ab, ac, j, aC, q, ba, f, aD, ad, ae, af, ag, r int32
	var aE, s, ah, ai, bb, bc, bd, aF, aG, aj, be, aH, aI, aJ, ak, t int32
	var al, aK, aL, aM, aN, aO, aP, aQ, aR, bf, u, am, aS, aT, bg, bh int32
	var c, bi, bj, bk, bl, an, bm, aU, aV, aW, bn, bo, aX int32
	aY = m.G0
	v = aY - 32
	m.G0 = v
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(k) {
		goto d
	}
	w = l
e:
	if uint32(w) < uint32(l2) {
		goto f
	}
	x = w
g:
	n = l + k
	if uint32(x) < uint32(n) {
		goto h
	}
	ao = n
i:
	ap = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = l + ap
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aq = 1
	y = d + aZ - aq
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = k + ar
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	z = e + a0 - aq
	as = 4
	if base.B2i32(uint32(as) < uint32(e))|base.B2i32(uint32(as) < uint32(d)) == 0 {
		goto j
	}
	S = d + e
	T = 3
	U = 2
	g = int32(uint32(S+T) >> (uint(U) % 32))
	V = int32(uint32(d+T) >> (uint(U) % 32))
	W = int32(uint32(e+T) >> (uint(U) % 32))
	X = g + (V + W)
	if 9 <= uint32(X) {
		goto k
	}
	h = v
l:
	Y = h
	Z = z
	i = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto n
	}
	aa = h + W<<2
	ab = aa
	ac = y
	j = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto p
	}
	f = aa + V<<2
	aD = 0
	ad = g
	ae = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad != 0 {
		goto r
	}
	af = aD
	ag = f
	r = aD
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == r {
		goto t
	}
	if 42 <= uint32(af) {
		goto u
	}
	aE = af
v:
	s = ag
	ah = V
	ai = aa
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto x
	}
	aG = 1
	af = aE + aG
	ag = ag + 4
	r = r + aG
	goto s
d:
	w = k
	goto e
f:
	x = l2
	goto g
h:
	ao = x
	goto i
b:
	bi = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = base.B2i32(bj != bi)
	bk = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bk - n
	bl = *(*int32)(unsafe.Add(b, uint32(c)+8))
	an = bl
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bm != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aU) < 2 {
		goto c
	}
	aV = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = aU - aV
	aW = an + aV
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aW
	an = aW
	goto y
j:
	if e != 4 {
		goto z
	}
	m.StepsLeft = a - 1
	a2 = Fn12305(m, z-3)
	b = m.M
	a = m.StepsLeft
	au = a2
A:
	if d != 4 {
		goto B
	}
	m.StepsLeft = a - 1
	a4 = Fn12305(m, y-3)
	b = m.M
	a = m.StepsLeft
	aw = a4
C:
	m.StepsLeft = a - 1
	ax = Fn12291(m, d+e, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	o = ay + (ap + n + ar) - 1
	R = au * aw
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o) < uint32(ay) {
		c = ax
		goto b
	}
	az = 10
	aA = base.I32_div_u_s(R, az)
	a6 = R - aA*az
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(a6)
	o = o - 1
	R = aA
	goto D
z:
	B = z
	D = e
	F = 1
	H = 0
	A = B
	C = D
	E = F
	G = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		au = G
		goto A
	}
	at = 1
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	B = A - at
	D = C - at
	F = E * 10
	H = E*a1 + G
	A = B
	C = D
	E = F
	G = H
	goto E
B:
	J = y
	L = d
	O = 1
	Q = 0
	I = J
	K = L
	N = O
	P = Q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		aw = P
		goto C
	}
	av = 1
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	J = I - av
	L = K - av
	O = N * 10
	Q = N*a3 + P
	I = J
	K = L
	N = O
	P = Q
	goto F
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	a7 = Fn5017(m, X, 4, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = a7
	goto l
n:
	aB = 4
	if uint32(aB) <= uint32(i) {
		goto G
	}
	p = i
H:
	m.StepsLeft = a - 1
	a9 = Fn12310(m, Z, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(Y))) = a9
	Y = Y + 4
	Z = Z - p
	i = i - p
	goto m
G:
	p = aB
	goto H
p:
	aC = 4
	if uint32(aC) <= uint32(j) {
		goto I
	}
	q = j
J:
	m.StepsLeft = a - 1
	ba = Fn12310(m, ac, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(ab))) = ba
	ab = ab + 4
	ac = ac - q
	j = j - q
	goto o
I:
	q = aC
	goto J
K:
	m.StepsLeft = a - 1
	aj = Fn12291(m, S, 0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	aI = 1
	aJ = g - aI
	ak = f
	t = S + aH - aI
	al = aJ
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al != 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(b, uint32(f+aJ<<2)))
	u = t
	am = bf
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aH) <= uint32(u) {
		goto O
	}
	if uint32(X) < 9 {
		c = aj
		goto b
	}
	m.StepsLeft = a - 1
	Fn4966(m, h)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = aj
	goto b
t:
	m.StepsLeft = a - 1
	Fn12313(m, f, g)
	b = m.M
	a = m.StepsLeft
	goto K
r:
	*(*int32)(unsafe.Add(b, uint32(ae))) = 0
	ad = ad - 1
	ae = ae + 4
	goto q
u:
	m.StepsLeft = a - 1
	Fn12313(m, f, g)
	b = m.M
	a = m.StepsLeft
	aE = 0
	goto v
x:
	bb = *(*int32)(unsafe.Add(b, uint32(s)))
	bc = *(*int32)(unsafe.Add(b, uint32(ai)))
	bd = *(*int32)(unsafe.Add(b, uint32(h+r<<2)))
	*(*int32)(unsafe.Add(b, uint32(s))) = bb + bc*bd
	aF = 4
	s = s + aF
	ah = ah - 1
	ai = ai + aF
	goto w
M:
	aK = *(*int32)(unsafe.Add(b, uint32(ak)))
	aL = 100
	aM = base.I32_div_u_s(aK, aL)
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aK-aM*aL)+uint32(_consts[51]))))
	aO = 4
	aP = 3855
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aM)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(b, uint32(t-3))) = (aN<<(uint(aO)%32)|aN)&aP<<16 | (aQ<<(uint(aO)%32)|aQ)&aP
	aR = 4
	ak = ak + aR
	t = t - aR
	al = al - 1
	goto L
O:
	aS = 10
	aT = base.I32_div_u_s(am, aS)
	bg = am - aT*aS
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bg)
	u = u - 1
	am = aT
	goto N
P:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	bo = Fn12299(m, c, bn)
	b = m.M
	a = m.StepsLeft
	if bo != 0 {
		goto Q
	}
R:
	m.G0 = v + 32
	m.StepsLeft = a
	return c
c:
	goto P
Q:
	aX = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aX
	goto R
}
func Fn12351(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 13702692
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn697(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[52])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn12347(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn12347(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn12314(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn12307(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn12292(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[52])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn680(m, 3, 8759648, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8739764, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8739764, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn528(m, af, w, 8549548, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 13702692
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn697(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[52])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn12347(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn12347(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn12317(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn12307(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn12292(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[52])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn680(m, 3, 8759648, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8739764, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8739764, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn528(m, af, w, 8549533, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, f, q, r, s, g, t, u, v, h, w, x int32
	var d, y, z, A, B, C, i, D, E, F, j, G, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, k, ae int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
	}
	if c != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if l != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12620(m, n, o, 14)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q | 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8170
	goto c
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, ac, l1, 27)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ae | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8161
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if c == 39 {
		goto m
	}
	if c != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if D&1 != 0 {
		goto p
	}
	j = i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = v
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, U, l1, 33)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if W&16 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aa = Fn12622(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8167
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, L, l1, 33)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn12622(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8166
	goto c
n:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = F
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
v:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
}
func Fn12680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, g, F, G, H, h, I, i, J, K, L, N, j, O, k, P int32
	var Q, R, S, T, U, V, l, W, n, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, o, ag, ah, ai, p, aj, ak, f, al, am, an, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn12634(m, l0, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	g = c
k:
	d = g
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
e:
	c = c + 1
	goto h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if ag&1 != 0 {
		goto o
	}
	p = o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	goto c
r:
	m.StepsLeft = b - 1
	T = Fn12634(m, l0, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = l2
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	n = Fn12558(m, V, l, W-l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8181
	goto c
f:
	m.StepsLeft = b - 1
	K = Fn12634(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn12558(m, N, j, O-j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8186
	goto c
g:
	if e == 62 {
		goto s
	}
	if e == 47 {
		goto r
	}
	if e != 32 {
		goto e
	}
	goto f
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(e) {
		goto g
	}
	if e != 0 {
		goto t
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if q == 1 {
		goto u
	}
	m.StepsLeft = b - 1
	x = Fn12634(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	z = Fn12633(m, l0, 10556544, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, B, c, 45)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
t:
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto g
	}
	goto f
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn12620(m, t, v, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
j:
	g = l2
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	m.StepsLeft = b - 1
	F = Fn12634(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = l2
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	i = Fn12558(m, H, h, I-h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = ai
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn13099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, u, v, O, w, x, P, Q, R, y, z, S, T, d, U int32
	var V, W, g, X, h, c, Y, A, Z, aa, B, ab, i, ac, ad, j int32
	var ae, C, k, af, D, ag, E, l, ah, s, ai, e, F, n, aj, ak int32
	var G, o, al, H, p, am, I, q, an, ao, ap, J, r, aq, K, L int32
	var N, ar, as, at int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	t = 1
	u = base.I32_rotl(f-t, int32(31))
	if t<<(uint(u)%32)&113 != 0 {
		goto m
	}
	v = 0
n:
	if v == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if l4 != O {
		goto o
	}
	if l3 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if R == l1 {
		goto g
	}
	if l0 != 0 {
		goto p
	}
q:
	z = 11210920
r:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(z)+9)))
	m.StepsLeft = a - 1
	Fn12438(m, 8, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn12437(m, 3, 8439267, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
d:
	if l0 != 0 {
		goto s
	}
i:
	N = 11210920
t:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(N)+9)))
	m.StepsLeft = a - 1
	Fn12438(m, 3, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
m:
	v = base.B2i32(uint32(u) <= 6)
	goto n
o:
	if l0 != 0 {
		goto u
	}
v:
	x = 11210920
w:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn12438(m, 4, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
u:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if w != 0 {
		x = w
		goto w
	}
	goto v
a:
	m.StepsLeft = a
	return 0
g:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		h = d
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	V = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if U != V {
		h = d
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if W == 9 {
		goto j
	}
	g = l1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		h = d
		goto e
	}
	if g == l2 {
		goto j
	}
	X = *(*int32)(unsafe.Add(b, uint32(g)+20))
	g = X
	goto x
p:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		z = y
		goto r
	}
	goto q
y:
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if c == 2 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if Y != 2 {
		goto b
	}
	if int32(1)<<(uint(c)%32)&12896 != 0 {
		goto z
	}
	A = 0
A:
	if base.B2i32(15 <= uint32(c))|A != 0 {
		goto d
	}
	switch f - 9 {
	case 0, 4:
		goto B
	default:
	}
C:
	if c == 14 {
		goto D
	}
	if f != 13 {
		goto b
	}
E:
	switch c - 11 {
	case 0:
		goto F
	case 1, 2:
		goto b
	case 3:
		goto G
	default:
	}
	if c != 1 {
		goto b
	}
	I = l1 + 12
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(I)))
	if q != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
	if l3 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ap != 14 {
		goto L
	}
M:
	goto h
e:
	goto y
j:
	h = -1
	goto e
k:
	m.StepsLeft = a
	return K
b:
	K = 1
	goto k
z:
	A = base.B2i32(uint32(c) <= 13)
	goto A
B:
	if uint32(c-3) <= 1 {
		goto N
	}
	switch f - 9 {
	case 0, 4:
		goto E
	default:
		goto C
	}
N:
	m.StepsLeft = a - 1
	Fn12437(m, 3, 8439480, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = a - 1
	Fn12437(m, 3, 8439374, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
G:
	F = l1 + 12
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(F)))
	if n != 0 {
		goto P
	}
Q:
	if n != 0 {
		goto R
	}
	if l3 != 0 {
		goto S
	}
	H = l1 + 12
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(H)))
	if p != 0 {
		goto U
	}
V:
	if base.B2i32(p != 0) == 0 {
		goto b
	}
W:
	goto h
F:
	B = 0
	ab = m.G0
	i = ab - 16
	m.G0 = i
	m.StepsLeft = a - 1
	ac = Fn13096(m, l2, i+15)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = B
		goto f
	}
	j = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(i)+15)))
	if ae != j {
		e = j
		goto f
	}
	C = l1 + 12
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(C)))
	if k != 0 {
		goto Y
	}
Z:
	if k != 0 {
		s = 8439320
		goto l
	}
	if l3 == 0 {
		e = j
		goto f
	}
	D = 8439267
	ag = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ag == 14 {
		s = D
		goto l
	}
	E = l3
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(E)+24))
	if l != 0 {
		goto ab
	}
ac:
	if base.B2i32(l != 0) == 0 {
		e = j
		goto f
	}
	s = D
l:
	m.StepsLeft = a - 1
	Fn12437(m, 3, s, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 0
f:
	m.G0 = i + 16
	if e != 0 {
		goto b
	}
	K = B
	goto k
Y:
	af = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if af != 1 {
		C = k + 24
		goto X
	}
	goto Z
ab:
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ah != 14 {
		E = l
		goto aa
	}
	goto ac
P:
	aj = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if aj != 14 {
		F = n + 24
		goto O
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn12437(m, 3, 8662184, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
S:
	G = l3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(G)+28))
	if o != 0 {
		goto ae
	}
af:
	if o != 0 {
		goto W
	}
	goto b
ae:
	al = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if al != 1 {
		G = o
		goto ad
	}
	goto af
U:
	am = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if am != 1 {
		H = p + 24
		goto T
	}
	goto V
I:
	an = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if an != 1 {
		I = q + 24
		goto H
	}
	goto J
K:
	m.StepsLeft = a - 1
	Fn12437(m, 3, 8439320, 1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
L:
	J = l3
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(J)+24))
	if r != 0 {
		goto ah
	}
ai:
	if base.B2i32(r != 0) == 0 {
		goto b
	}
	goto M
ah:
	aq = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if aq != 14 {
		J = r
		goto ag
	}
	goto ai
s:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L != 0 {
		N = L
		goto t
	}
	goto i
	goto i
}
func Fn13407(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, D, E, n, o, p, F, G, H, i, q, r, s int32
	var I, J, K, t, L, N, u, O, P, j, k, Q, d, e, R, S int32
	var T, g, U, V, f, W, v, w, x, y, X, Y, l, Z, h, aa int32
	var z int32
	_ = O
	A = m.G0
	b = A - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	m.StepsLeft = c - 1
	D = Fn710(m, B, 8944903, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = n - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		u = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if L == i {
		u = t
		goto d
	}
	m.StepsLeft = c - 1
	Fn12438(m, 4, 1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	m.StepsLeft = c - 1
	Fn4505(m, 0, 8793108, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8388
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	m.StepsLeft = c - 1
	O = Fn13402(m, b+48, o, i, u)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	h = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto j
	}
	z = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	Fn4505(m, 0, 8793108, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	k = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+16)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == k {
		h = k
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	g = Fn5019(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -513
	l = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	h = l
	goto c
l:
	h = d
	goto c
e:
	m.StepsLeft = c - 1
	f = Fn5014(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(v) {
		goto m
	}
	w = v
n:
	x = w + 1
	if x != 0 {
		goto o
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		l = f
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	l = f
	goto f
m:
	w = e
	goto n
o:
	y = 16
	base.MemoryCopy(m, f+y, d+y, x)
	goto p
j:
	z = 6
	goto k
}
func Fn13818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, e, p, k, Q, q, R, S, r, l, T, s, U, V, W int32
	var X, i, t, j, n, u, v, Y, Z, w, x, aa, ab, ac, y, ad int32
	var z, ae, A, B, C, af, f, h, D, E, F, ag, G, H, ah, I int32
	var ai, g, J, aj, K, o, ak, al, L, am, an, N, ao, O, ap, aq int32
	var d int32
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	k = Fn13677(m, e, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		d = k
		goto a
	}
	q = c + 12
	m.StepsLeft = b - 1
	R = Fn13693(m, e, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		d = r
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn13693(m, e, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		d = s
		goto a
	}
	switch R {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 8
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		d = t
		goto a
	}
	if 63 < uint32(l) {
		goto g
	}
	j = int32(uint32(l) >> 4)
	n = j + 1
	if uint32(l4) < uint32(i*n) {
		goto h
	}
	u = 0
	v = c + 12
	m.StepsLeft = b - 1
	Y = Fn13607(m, p, 4, u, i, u, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		d = w
		goto a
	}
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ab = Fn13607(m, p, 4, x, aa, x, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ab
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		d = y
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	z = Fn13685(m, e, ad*n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z != 0 {
		d = 8
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn13687(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aq
	goto a
f:
	m.StepsLeft = b - 1
	W = Fn13680(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = W
	goto d
e:
	m.StepsLeft = b - 1
	U = Fn13676(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = U
	goto d
g:
	d = 8
	goto a
h:
	d = 8
	goto a
i:
	B = l & 15
	C = 1
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = af
	h = 0
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 0 {
		g = E
		goto c
	}
	F = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	G = ag | E<<8
	if j == F {
		g = G
		goto c
	}
	H = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	I = ah | G<<8
	if j == H {
		g = I
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	g = ai | I<<8
c:
	if g == -1 {
		goto l
	}
	K = 8
	o = int32(uint32(g) >> (uint(B+C) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ak) <= uint32(o) {
		d = K
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(al+h))) = o
	L = g & (int32(2)<<(uint(B)%32) - C)
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+o*20)))
	if uint32(an) <= uint32(L) {
		d = K
		goto a
	}
	N = L
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+h))) = N
	O = D - 1
	if O != 0 {
		f = f + n
		h = h + 4
		D = O
		goto k
	}
	goto j
l:
	J = 65535
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+h))) = J
	N = J
	goto m
}
func Fn13863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var K, q, r, ap, e, L, s, f, N, k, g, c, t, u, v, aq int32
	var w, O, P, x, y, Q, h, z, R, S, T, U, l, V, A, B int32
	var ar, W, X, C, Y, Z, n, i, d, D, E, F, as, G, aa, ab int32
	var H, I, ac, j, J, ad, ae int32
	var af, o, ag, ah, at, ai, aj, ak, p, al, am, au, an, ao int64
	_, _ = ap, ar
	if uint32(l1) < uint32(l0) {
	} else {
		K = 3
		q = *(*int32)(unsafe.Add(a, uint32(l4+l2<<(uint(K)%32))))
		r = *(*int32)(unsafe.Add(a, uint32(l4+l3<<(uint(K)%32))))
		ap = base.B2i32(r < q)
		if r < q {
			e = l2
		} else {
			e = l3
		}
		L = e << 3
		s = *(*int32)(unsafe.Add(a, uint32(l5+L)))
		if r < q {
			f = l3
		} else {
			f = l2
		}
		N = f << 3
		k = *(*int32)(unsafe.Add(a, uint32(l5+N)))
		g = *(*int32)(unsafe.Add(a, uint32(l4+L)))
		c = *(*int32)(unsafe.Add(a, uint32(N+l4)))
		if base.B2i32(g == c)&base.B2i32(s != k) == 0 {
			if c != g {
				t = s - k
				u = g - c
				v = 0
				af = base.I64_extend_i32_s(u)
				aq = base.B2i32(u < v)
				if u < v {
					o = 0 - af
				} else {
					o = af
				}
				if o == 0 {
					w = 2147483647
				} else {
					ag = base.I64_extend_i32_s(t)
					if t < 0 {
						ah = 0 - ag
					} else {
						ah = ag
					}
					at = base.I64_div_u_s(ah<<16+int64(uint64(o)>>1), o)
					w = base.I32_wrap_i64(at)
				}
				if base.B2i32(t < 0)^aq != 0 {
					O = v - w
				} else {
					O = w
				}
				ai = base.I64_extend_i32_s(O)
			} else {
				ai = 0
			}
			P = l0 << 3
			x = P + l5
			y = l4 + P
			Q = l1 - l0 + 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = *(*int32)(unsafe.Add(a, uint32(y)))
				if h <= c {
					z = h + (k - c)
				} else {
					if g <= h {
						z = h + (s - g)
					} else {
						aj = ai * base.I64_extend_i32_s(h-c)
						z = k + base.I32_wrap_i64(int64(uint64(aj+aj>>63+32768)>>16))
					}
				}
				*(*int32)(unsafe.Add(a, uint32(x))) = z
				R = 8
				S = Q - 1
				if S != 0 {
					x = x + R
					y = y + R
					Q = S
					continue
				}
				break
				break
			}
		} else {
		}
		T = 4
		U = l5 + T
		l = l4 + T
		V = 3
		A = *(*int32)(unsafe.Add(a, uint32(l+f<<(uint(V)%32))))
		B = *(*int32)(unsafe.Add(a, uint32(l+e<<(uint(V)%32))))
		ar = base.B2i32(B < A)
		if B < A {
			W = f
		} else {
			W = e
		}
		X = W << 3
		C = *(*int32)(unsafe.Add(a, uint32(U+X)))
		if B < A {
			Y = e
		} else {
			Y = f
		}
		Z = Y << 3
		n = *(*int32)(unsafe.Add(a, uint32(U+Z)))
		i = *(*int32)(unsafe.Add(a, uint32(l+X)))
		d = *(*int32)(unsafe.Add(a, uint32(l+Z)))
		if base.B2i32(i == d)&base.B2i32(C != n) != 0 {
		} else {
			if d != i {
				D = C - n
				E = i - d
				F = 0
				ak = base.I64_extend_i32_s(E)
				as = base.B2i32(E < F)
				if E < F {
					p = 0 - ak
				} else {
					p = ak
				}
				if p == 0 {
					G = 2147483647
				} else {
					al = base.I64_extend_i32_s(D)
					if D < 0 {
						am = 0 - al
					} else {
						am = al
					}
					au = base.I64_div_u_s(am<<16+int64(uint64(p)>>1), p)
					G = base.I32_wrap_i64(au)
				}
				if base.B2i32(D < 0)^as != 0 {
					aa = F - G
				} else {
					aa = G
				}
				an = base.I64_extend_i32_s(aa)
			} else {
				an = 0
			}
			ab = l0<<3 | 4
			H = ab + l5
			I = l4 + ab
			ac = l1 - l0 + 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				j = *(*int32)(unsafe.Add(a, uint32(I)))
				if j <= d {
					J = j + (n - d)
				} else {
					if i <= j {
						J = j + (C - i)
					} else {
						ao = an * base.I64_extend_i32_s(j-d)
						J = n + base.I32_wrap_i64(int64(uint64(ao+ao>>63+32768)>>16))
					}
				}
				*(*int32)(unsafe.Add(a, uint32(H))) = J
				ad = 8
				ae = ac - 1
				if ae != 0 {
					H = H + ad
					I = I + ad
					ac = ae
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn14162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, d, c, q, h, a8, a9, V, aq, ar, W, X, ba, r, bb, as int32
	var at, bc, s, au, y, bd, Y, Z, av, be, aw, ax, bf, z, ay, az int32
	var bg, A, t, bh, aA, f, aB, k, bi, bj, aC, bk, bl, bm, bn, bo int32
	var B, e, C, u, D, aD, aa, bp, E, aE, F, l, i, v, ab, ac int32
	var aF, G, H, aG, I, J, K, aH, aI, ad, aJ, g, aK, n, bq, aL int32
	var o, L, aM, ae, br, N, aN, O, p, j, w, af, ag, aO, P, Q int32
	var aP, R, S, T, aQ, aR, ah, aS, x, aT, ai, aj, ak, aU, aV, al int32
	var U, am, an, aW, aX, ao, aY, aZ, a0, a1, a2, a3, bs, a4, a5, bt int32
	var bu, bv, a6, ap int32
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l1 + q<<3
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 == 0 {
		goto s
	}
	av = 0
	m.StepsLeft = b - 1
	Fn14160(m, c)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av < be {
		t = av
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw - 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aw
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 3
	if uint32(bf) <= uint32(z) {
		A = ay
		goto c
	}
	az = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch bg - 9 {
	case 0, 23:
		t = ax
		goto e
	case 1, 4:
		goto u
	default:
		z = az
		goto t
	case 17:
		A = ay
		goto c
	case 50:
		goto v
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return ap
w:
	ap = l2
	goto f
k:
	aB = aA - f
	k = aB - 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bi {
	case 0, 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
a:
	a6 = q + 1
	if a6 != l2 {
		q = a6
		goto r
	}
	goto w
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < a9 {
		goto l
	}
	V = 3
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ar) <= uint32(aq) {
		r = V
		goto b
	}
	W = aq
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch ba - 9 {
	case 0, 23:
		goto D
	case 1, 4:
		goto E
	default:
	case 17:
		r = V
		goto b
	case 50:
		goto F
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < bb {
		ap = q
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = as - 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 3
	if uint32(bc) <= uint32(s) {
		goto H
	}
	y = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bd - 10 {
	case 0, 3:
		goto I
	default:
		s = y
		goto G
	case 16:
		Y = y
		Z = au
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	goto l
F:
	r = 1
	goto b
E:
	r = 2
	goto b
D:
	if X != ar {
		W = X
		goto C
	}
	r = V
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	aA = Y
	f = at
	goto k
I:
	Y = y
	Z = 2
	goto g
H:
	Y = s
	Z = au
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	if t == 0 {
		ap = q
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bh
	f = t
	goto k
e:
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	t = ax
	goto e
v:
	A = 1
	goto c
u:
	A = 2
	goto c
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto a
A:
	if k == 4 {
		goto L
	}
	a4 = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(base.B2i32(a4 == 0))
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	B = d + 12
	e = k + f
	C = 10
	u = 0
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(e) <= uint32(D) {
		g = u
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch aD - 43 {
	case 0, 2:
		goto N
	default:
		E = D
		aE = 1
	}
O:
	F = base.I32_div_u_s(int32(2147483647), C)
	if uint32(e) <= uint32(E) {
		goto P
	}
	l = E
	i = u
	v = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ab {
	case 0, 9, 10, 12, 13, 32:
		I = l
		J = i
		K = v
		goto i
	default:
	}
	if base.I32_extend8_s(ab) < 0 {
		I = l
		J = i
		K = v
		goto i
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[56]))))
	if uint32(C) <= uint32(ac) {
		I = l
		J = i
		K = v
		goto i
	}
	aF = 1
	if F < i {
		G = aF
		H = i
		goto m
	}
	if i == F {
		goto R
	}
S:
	G = v
	H = C*i + ac
m:
	aG = l + 1
	if aG != e {
		l = aG
		i = H
		v = G
		goto Q
	}
	I = e
	J = H
	K = G
i:
	if K&255 != 0 {
		goto T
	}
	aH = J
U:
	aI = I
	ad = aH
V:
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aE != 0 {
		goto W
	}
	aJ = 0 - ad
X:
	g = aJ
h:
	aK = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == f {
		ak = aK
		goto n
	}
	if uint32(e) <= uint32(n) {
		ai = n
		aj = g
		goto o
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 35 {
		ai = n
		aj = g
		goto o
	}
	aL = n + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	o = 0
	if uint32(g-37) < 4294967261 {
		x = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(e) <= uint32(L) {
		x = o
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch aM - 43 {
	case 0, 2:
		goto Y
	default:
		N = L
		aN = 1
	}
Z:
	O = base.I32_div_u_s(int32(2147483647), g)
	if uint32(e) <= uint32(N) {
		goto aa
	}
	p = N
	j = o
	w = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch af {
	case 0, 9, 10, 12, 13, 32:
		R = p
		S = j
		T = w
		goto j
	default:
	}
	if base.I32_extend8_s(af) < 0 {
		R = p
		S = j
		T = w
		goto j
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[56]))))
	if uint32(g) <= uint32(ag) {
		R = p
		S = j
		T = w
		goto j
	}
	aO = 1
	if O < j {
		P = aO
		Q = j
		goto p
	}
	if j == O {
		goto ac
	}
ad:
	P = w
	Q = g*j + ag
p:
	aP = p + 1
	if aP != e {
		p = aP
		j = Q
		w = P
		goto ab
	}
	R = e
	S = Q
	T = P
j:
	if T&255 != 0 {
		goto ae
	}
	aQ = S
af:
	aR = R
	ah = aQ
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aN != 0 {
		goto ah
	}
	aS = 0 - ah
ai:
	x = aS
d:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aL == aT {
		ak = aK
		goto n
	}
	ai = aT
	aj = x
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	ak = aj
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	goto a
y:
	m.StepsLeft = b - 1
	bo = Fn14129(m, d+8, k+f, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bo
	goto a
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aC = Fn13649(m, bj, aB, d+4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bl != 0 {
		goto a
	}
	if k != 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+k))) = uint8(bn)
	goto a
q:
	m.StepsLeft = b
	return 0
aj:
	base.MemoryCopy(m, aC, f, k)
	goto ak
N:
	aa = D + 1
	if aa == e {
		g = u
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch bp - 43 {
	case 0, 2:
		g = u
		goto h
	default:
		E = aa
		aE = base.B2i32(aD != 45)
		goto O
	}
P:
	aI = E
	ad = 0
	goto V
R:
	if C*F^2147483647 < ac {
		G = aF
		H = F
		goto m
	}
	goto S
T:
	aH = 2147483647
	goto U
W:
	aJ = ad
	goto X
Y:
	ae = L + 1
	if ae == e {
		x = o
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch br - 43 {
	case 0, 2:
		x = o
		goto d
	default:
		N = ae
		aN = base.B2i32(aM != 45)
		goto Z
	}
aa:
	aR = N
	ah = 0
	goto ag
ac:
	if g*O^2147483647 < ag {
		P = aO
		Q = O
		goto p
	}
	goto ad
ae:
	aQ = 2147483647
	goto af
ah:
	aS = ah
	goto ai
L:
	aU = 8641412
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 0 {
		goto al
	}
	al = f + 1
	U = aU
	am = 3
	an = aV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(am == aW)|(base.B2i32(an != aX)|base.B2i32(aX == aW)) != 0 {
		a0 = U
		a1 = an
		goto an
	}
	ao = 1
	aY = U + ao
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aZ != 0 {
		al = al + ao
		U = aY
		am = am - ao
		an = aZ
		goto am
	}
	a0 = aY
	a1 = 0
an:
	a2 = a0
	a3 = a1
ao:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 - bs
	goto M
al:
	a2 = aU
	a3 = 0
	goto ao
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bu = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, f, k, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	goto a
}
func Fn14185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, E int32
	var b, F, G, H, I, J, K int64
	c = l2
	d = 0
	base.MemoryFill(m, l0, d, int32(656))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1 + 24
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if c != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
		F = *(*int64)(unsafe.Add(a, _consts[57]))
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = F
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(n)
		*(*uint16)(unsafe.Add(a, uint32(l0)+45)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = l1 + 1508
		o = *(*int32)(unsafe.Add(a, uint32(l1)+1348))
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = o
		p = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
		*(*int32)(unsafe.Add(a, uint32(l0)+584)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
		*(*int32)(unsafe.Add(a, uint32(l0)+580)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l1)+1472))
		*(*int32)(unsafe.Add(a, uint32(l0)+588)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l1)+1468))
		*(*int32)(unsafe.Add(a, uint32(l0)+644)) = s
		t = *(*int32)(unsafe.Add(a, uint32(l1)+1364))
		*(*int32)(unsafe.Add(a, uint32(l0)+556)) = t
		u = *(*int32)(unsafe.Add(a, uint32(l1)+1368))
		G = *(*int64)(unsafe.Add(a, uint32(l1)+1372))
		*(*int64)(unsafe.Add(a, uint32(l0)+612)) = G
		*(*int32)(unsafe.Add(a, uint32(l0)+572)) = u
		H = *(*int64)(unsafe.Add(a, uint32(l1)+1496))
		*(*int64)(unsafe.Add(a, uint32(l0)+648)) = H
		v = *(*int32)(unsafe.Add(a, uint32(l1)+1360))
		*(*int32)(unsafe.Add(a, uint32(l0)+608)) = v
		return
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	I = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = A
	J = *(*int64)(unsafe.Add(a, uint32(l1)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+556)) = J
	B = *(*int32)(unsafe.Add(a, uint32(l1)+744))
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+736))
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = l1 + 584
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = e + 3100
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+593)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = E
	K = *(*int64)(unsafe.Add(a, uint32(l1)+772))
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = K
	return
}
func Fn14258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, i, V, W, C, p, j, X, Y, D, Z, q, k, g, l, r int32
	var aa, ab, ac, ad, h, E, F, s, G, H, n, c, I, t, ae, af int32
	var u, J, e, o, v, K, ag, ah, L, N, ai, O, w, x, aj, P int32
	var y, Q, f, d, R, z, S, T, U, A int32
	B = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	C = V<<8 | W
	p = int32(uint32(C) >> 1)
	if p == B {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+524))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+528))
	D = X + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = C & 65534
	k = Z + l2
	g = i + q + 16
	l = i + 14
	r = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	h = ac<<8 | ad
	if base.B2i32(uint32(h) <= uint32(k))|l2 == 0 {
		goto g
	}
	E = 2
	F = 65535
	s = aa<<8 | ab
	if uint32(h) < uint32(k) {
		goto h
	}
	G = h
i:
	H = g + q
	n = H + q
	c = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < uint32(c) {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	t = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = ae | af<<(uint(t)%32)
	J = base.B2i32(h == F) & base.B2i32(s == F) & base.B2i32(uint32(p-1) <= uint32(r)) & base.B2i32(u != 0) & base.B2i32(uint32(D) < uint32(u+n+2))
	if J != 0 {
		goto k
	}
	e = base.I32_extend16_s(I<<(uint(t)%32) | int32(uint32(I)>>(uint(t)%32)))
l:
	if J != 0 {
		goto m
	}
	o = u
n:
	if o != 0 {
		goto o
	}
	w = c + e
	x = w & 65535
	if l2 == 0 {
		A = x
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(x) < uint32(aj) {
		f = x
		d = c
		goto b
	}
	P = e + s
	y = 0
	if base.B2i32(P < y)|base.B2i32(y <= w) == y {
		goto p
	}
	if base.B2i32(P < 65536)|base.B2i32(65535 < w) != 0 {
		goto a
	}
	f = 0
	d = 65536 - e
b:
	if base.B2i32(l2 == 0)|f != 0 {
		z = f
		S = d
		goto d
	}
	if uint32(d) <= 65534 {
		c = d + 1
		goto j
	}
	T = 0
	U = d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	A = T
c:
	m.StepsLeft = b
	return A
e:
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		A = z
		goto c
	}
	T = z
	U = S
	goto q
r:
	z = 0
	S = c
	goto d
g:
	m.StepsLeft = b
	return 0
h:
	G = k
	goto i
a:
	R = r + 1
	if R != p {
		k = c
		g = g + E
		l = l + E
		r = R
		goto f
	}
	goto r
k:
	e = 1
	goto l
m:
	o = 0
	goto n
o:
	if o == 65535 {
		goto a
	}
	v = o + n + (c-h)<<1
	if uint32(D) < uint32(v) {
		goto s
	}
	K = 0
t:
	if K != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = ag | ah<<8
	if L == 0 {
		goto u
	}
	N = (L + e) & 65535
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(N) < uint32(ai) {
		goto v
	}
	O = 0
w:
	f = O
	d = c
	goto b
s:
	K = l2
	goto t
u:
	f = 0
	d = c
	goto b
v:
	O = N
	goto w
p:
	Q = 0
	f = Q
	d = Q - e
	goto b
}
func Fn14298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, z, g, ak, al, am, A, k, h, B, l, C, e, D, E int32
	var an, ao, n, ap, aq, o, F, G, H, I, p, J, K, ar, L, N int32
	var O, P, i, Q, as, at, R, au, av, j, f, q, S, aw, ax, ay int32
	var T, r, U, s, t, u, V, W, X, Y, Z, aa, v, ab, c, d int32
	var ac, ad, w, ae, af, x, ag, ah, ai int32
	y = 0
	aj = m.G0
	z = 16
	g = aj - z
	m.G0 = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = ak<<(uint(z)%32) | al<<24 | am<<8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	h = A | k
	if h != 0 {
		goto a
	}
	i = 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if uint32(i) <= uint32(Q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	R = Fn13660(m, l2, 4, Q, i, at, g+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if av != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = R
f:
	if h != 0 {
		goto g
	}
	ah = j
h:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = j
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return ai
a:
	B = 3
	l = k & B
	C = l1 + 7
	if uint32(B) <= uint32(k|A-1) {
		goto j
	}
	H = C
	I = y
k:
	p = H
	J = I
	K = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = 1
	N = J + ar + L
	O = K - L
	if O != 0 {
		p = p + 4
		J = N
		K = O
		goto l
	}
	P = N
m:
	i = P + 1
	goto b
j:
	e = C
	D = y
	E = h - l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	n = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = an + (ao + (ap + (D + aq))) + n
	F = e + 16
	G = E - n
	if G != 0 {
		e = F
		D = o
		E = G
		goto n
	}
	if l == 0 {
		P = o
		goto m
	}
	H = F
	I = o
	goto k
e:
	ai = 0
	goto i
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = as
	goto f
d:
	m.StepsLeft = b
	return 0
g:
	f = l1
	q = j
	S = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	T = aw | (ax<<8 | ay<<16)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	U = r + 1
	s = U & 7
	if s != 0 {
		goto p
	}
	aa = T
	v = q
	ab = U
q:
	if 7 <= uint32(r) {
		goto r
	}
	x = v
s:
	ag = S - 1
	if ag != 0 {
		f = f + 4
		q = x
		S = ag
		goto o
	}
	ah = x
	goto h
p:
	t = T
	u = q
	V = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	W = u + 4
	X = 1
	Y = t + X
	Z = V - X
	if Z != 0 {
		t = Y
		u = W
		V = Z
		goto t
	}
	aa = Y
	v = W
	ab = r - s + 1
	goto q
r:
	c = aa
	d = v
	ac = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + ad
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	w = 8
	*(*int32)(unsafe.Add(a, uint32(d+w))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = c + 1
	ae = d + 32
	af = ac - w
	if af != 0 {
		c = c + w
		d = ae
		ac = af
		goto u
	}
	x = ae
	goto s
}
func Fn14373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, F, k, Y, G, H, Z, e, aa, c, t, I, f, J, l, g int32
	var u, K, n, L, v, N, ab, ac, O, ad, w, P, Q, R, x, o int32
	var p, h, ae, y, S, af, ag, ah, ai, T, z, q, i, A, r, B int32
	var U, aj, ak, al, C, V, s, D, E, am, an, ao, W, X, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == 0 {
		goto b
	}
	k = 3
	if l3|l4 < 0 {
		d = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if uint32(Y) < uint32(l3+H) {
		d = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(Z) < uint32(l4+e) {
		d = k
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	c = aa * H
	if uint32(l2) < uint32(l1+int32(uint32(c+7)>>3)*e) {
		d = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = F + t*l4 + int32(uint32(l3)>>3)
	f = l3 & 7
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto b
	}
	J = 8
	l = l1
	g = I
	u = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if uint32(c) < uint32(J) {
		goto e
	}
	n = 0
	L = K
	v = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = n + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	O = L | ac
	ad = ab | int32(uint32(O)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ad)
	w = n + 1
	P = 8
	Q = v - P
	R = O << (uint(P) % 32)
	if 15 < v {
		n = w
		L = R
		v = Q
		goto f
	}
	x = R
	o = Q
	p = w + l
	h = w + g
g:
	if o <= 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	y = ae&int32(base.Ui32(int32(65280))>>(uint(o)%32)) | x
	S = p + 1
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = af | int32(uint32(y)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	if J-f < o {
		goto j
	}
k:
	T = 1
	if T < u {
		l = S
		g = g + t
		u = u - T
		goto d
	}
b:
	d = 0
a:
	m.StepsLeft = b
	return d
c:
	z = 0
	if e == z {
		d = z
		goto a
	}
	q = l1
	i = I
	A = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < 8 {
		goto m
	}
	r = 0
	B = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = r + i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	al = aj | ak
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(al)
	C = r + 1
	V = B - 8
	if 15 < B {
		r = C
		B = V
		goto n
	}
	s = C + q
	D = V
	E = C + i
o:
	if 0 < D {
		goto p
	}
	W = s
q:
	X = 1
	if X < A {
		q = W
		i = i + t
		A = A - X
		goto l
	}
	d = z
	goto a
e:
	x = K
	o = c
	p = l
	h = g
	goto g
h:
	y = x
	S = p
	goto i
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ai = ah | int32(uint32(y<<8)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ai)
	goto k
m:
	s = q
	D = c
	E = i
	goto o
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = am | an&int32(base.Ui32(int32(65280))>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ao)
	W = s + 1
	goto q
}
func Fn14593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, s, ae, i, t, af, ag, u, f, v, d, w, x, ah, g, ai int32
	var aj, j, y, z, k, A, ak, B, C, D, E, F, G, H, I, h int32
	var J, K, L, al, N, am, O, P, e, l, n, Q, o, R, S, p int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, an, q, r, ao, ap, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	s = Fn14592(m, l0, l1, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto a
	}
	i = 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	t = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = i
	f = l0 + 288
	v = ag
	d = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = v
	if u == 0 {
		goto d
	}
	z = f
	k = d
e:
	m.StepsLeft = b - 1
	A = Fn12211(m, l0+232, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if A == C {
		u = D
		f = z
		v = B
		d = k
		goto c
	}
	E = D
	F = A
	G = B
	H = k
f:
	I = E
	h = F
	J = H
	K = base.B2i32(G == 0)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	L = J - I
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	if 2147483647 <= uint32(L+l3) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if al == 0 {
		goto i
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = P
	if base.B2i32(h == 1)&K == P {
		c = h
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 16384 < uint32(l) {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n&15 != 8 {
		c = e
		goto a
	}
	Q = n & 240
	if 112 < uint32(Q) {
		c = e
		goto a
	}
	o = int32(uint32(n) >> 4)
	R = int32(128) << (uint(o) % 32)
	if uint32(R) < uint32(l) {
		c = e
		goto a
	}
	S = o << 12
	p = o - 1
	T = Q + 8
	U = S ^ -2048
	V = S | 2048
	W = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = T - 16
	Y = 4096
	Z = U + Y
	aa = V - Y
	if p == 0 {
		goto l
	}
	ab = 1
	ac = int32(uint32(W) >> (uint(ab) % 32))
	if uint32(l) <= uint32(ac) {
		p = p - ab
		T = X
		U = Z
		V = aa
		W = ac
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(X)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = an & 224
	r = 31
	ao = base.I32_div_u_s(q+aa, r)
	ap = q | (q - ao*r - Z) ^ r
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(ap)
	c = e
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
d:
	w = 0
	if l3+d < w {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		goto n
	}
	j = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = j + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = y
	z = j
	k = y + d
	goto e
m:
	E = w
	F = -4
	G = 0
	H = d
	goto f
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	g = Fn14549(m, l0, ah+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		j = g
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	I = aj
	h = -4
	J = d
	K = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8622266
	m.StepsLeft = b
	return -4
i:
	N = h + 7
	if uint32(N) <= 9 {
		goto p
	}
	O = 8700236
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = O
	goto j
p:
	am = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[58])))
	O = am
	goto q
}
func Fn14747(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, O, w, d, c, P, x, Q, y, R, z, A, S, B, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, C, ad, D, p, ae, i, q, af int32
	var ag, ah, r, j, f, ai, aj, E, F, G, H, ak, al, s, I, am int32
	var an, g, ao, ap, t, aq, k, ar, as, l, n, u, at, h, o, v int32
	var au, av, aw, J, ax, K, L, ay, N int32
	e = 0
	O = m.G0
	w = 16
	d = O - w
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn5026(m, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	H = -1
g:
	s = H
d:
	if s == 0 {
		goto h
	}
	N = e
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return N
c:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = -1
	goto d
b:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		s = -1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn14535(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		goto c
	}
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn14535(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y < 0 {
		z = -1
		goto k
	}
	if y&128 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn14743(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn14743(m, l0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	if B == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	V = Fn14447(m, 4, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Z = Fn14447(m, X<<2, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn5026(m, ab*ac<<2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	if C == 0 {
		goto b
	}
	D = e
	p = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if !(p < ae) {
		*(*int32)(unsafe.Add(b, uint32(d+12))) = c
		H = 0
		goto g
	}
	i = 0
	q = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i < af {
		goto n
	}
	D = q
	p = p + 1
	goto l
o:
	i = i + 8
	q = f
	goto m
n:
	m.StepsLeft = a - 1
	ag = Fn14535(m, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = i
	j = 7
	f = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == -1 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r < ai {
		goto q
	}
	F = f
r:
	G = 1
	r = r + G
	j = j - G
	f = F
	goto p
q:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = 1
	*(*int32)(unsafe.Add(b, uint32(aj+f<<2))) = int32(uint32(ag)>>(uint(j)%32)) & E
	F = f + E
	goto r
h:
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	am = *(*int32)(unsafe.Add(b, uint32(I)+4))
	an = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	g = Fn14455(m, am, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	t = 255
	m.StepsLeft = a - 1
	aq = Fn14464(m, g, t, t, t, 0)
	b = m.M
	a = m.StepsLeft
	k = 0
	m.StepsLeft = a - 1
	ar = Fn14464(m, g, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = as
	n = e
	u = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if at <= n {
		K = l
		L = g
		goto e
	}
	h = 0
	o = l
	v = u << 2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if h < au {
		goto v
	}
	l = o
	n = n + 1
	u = h + u
	goto t
e:
	m.StepsLeft = a - 1
	Fn14745(m, K)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L
	goto i
s:
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	K = ap
	L = 0
	goto e
v:
	av = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(b, uint32(av+v)))
	if aw == 1 {
		goto w
	}
	J = ar
x:
	m.StepsLeft = a - 1
	Fn14469(m, g, h, n, J)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = h + 1
	o = ax
	v = v + 4
	goto u
w:
	J = aq
	goto x
}
func Fn14836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, ab, aK, L, e, aL, aM, q, aN, ac, ad, N, O, ae, af int32
	var aO, aP, ag, r, ah, s, ai, aj, P, ak, aQ, d, t, aR, Q, u int32
	var aS, al, am, R, S, an, ao, aT, aU, ap, v, aq, w, ar, aV, aW int32
	var T, as, aX, at, au, av, x, y, z, A, B, aY, U, aZ, aw, c int32
	var k, a0, a1, f, C, a2, a3, V, D, a4, a5, a6, a7, E, F, G int32
	var H, ax, a8, l, ay, az, aA, aB, g, h, i, n, o, a9, ba, bb int32
	var aC, bc, aD, bd, aE, be, aF, W, X, p, aG, I, J, K, Y, Z int32
	var aH, bf, aa, bg, aI, bh int32
	j = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aQ + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn673(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(aZ-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = k
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a1 != 0 {
		goto d
	}
	f = 0
	C = 5156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 <= f {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a3 != 0 {
		goto p
	}
	D = k + C
	a4 = *(*int32)(unsafe.Add(a, uint32(D+1044)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-5140)))
	E = a4
	F = a5
	G = a6
	H = a7
q:
	ax = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a8 == ax {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn672(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aX + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if q == e {
		d = e
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+N)))
	if aP != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aS&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	T = aW
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+R)))
	if aU != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aV
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = Z - 16
	m.StepsLeft = b - 1
	Fn4682(m, aH)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z-12))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa
	if aI&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = 0
	if ay < l {
		goto J
	}
	az = ay
K:
	aA = -1
	aB = c + 6200
	g = aB
	h = ax
	i = aA
	n = aA
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != az {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aB))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aG = X
P:
	Y = aG
	goto i
J:
	az = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if a9 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if h == ba {
		I = i
		J = n
		K = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bb - G
	bc = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bc - H
	bd = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bd - F
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = be - E
	W = aC*aC + aD*aD + aE*aE + aF*aF
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aG = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	goto I
}
func Fn14837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, ab, aL, L, e, aM, aN, q, aO, ac, ad, N, O, ae, af int32
	var aP, aQ, ag, r, ah, s, ai, aj, P, ak, aR, d, t, aS, Q, u int32
	var aT, al, am, R, S, an, ao, aU, aV, ap, v, aq, w, ar, aW, aX int32
	var T, as, aY, at, au, av, x, y, z, A, B, aZ, U, a0, aw, c int32
	var k, a1, a2, f, C, a3, a4, V, D, ax, a5, a6, a7, a8, E, F int32
	var G, H, ay, a9, l, az, aA, aB, aC, g, h, i, n, o, ba, bb int32
	var bc, aD, bd, aE, be, aF, bf, aG, W, X, p, aH, I, J, K, Y int32
	var Z, aI, bg, aa, bh, aJ, bi int32
	j = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aR + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn673(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(a0-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a2 != 0 {
		goto d
	}
	f = 0
	C = 4132
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 <= f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a4 != 0 {
		goto p
	}
	D = k + C
	ax = 2068
	a5 = *(*int32)(unsafe.Add(a, uint32(D+ax)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	E = a5
	F = a6
	G = a7
	H = a8
q:
	ay = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a9 == ay {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn672(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aY + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if q == e {
		d = e
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if aQ != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[59]))
	T = aX
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	if aV != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aW
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = Z - 32
	m.StepsLeft = b - 1
	Fn4682(m, aI)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-24))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z-28))) = bh
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	if aJ&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 0
	if az < l {
		goto J
	}
	aA = az
K:
	aB = -1
	aC = c + 6200
	g = aC
	h = ay
	i = aB
	n = aB
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != aA {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aC))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aH = X
P:
	Y = aH
	goto i
J:
	aA = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	ba = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if ba != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if h == bb {
		I = i
		J = n
		K = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aD = bc - G
	bd = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aE = bd - H
	be = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aF = be - F
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = bf - E
	W = aD*aD + aE*aE + aF*aF + aG*aG
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aH = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	goto I
}
func Fn14884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, c, ai, J, aj, p, j, ak, al, q, am, K, L, w, x int32
	var N, O, an, ao, P, r, Q, s, R, ap, y, S, z, aq, ar, T int32
	var as, at, au, A, av, aw, U, ax, ay, B, V, az, aA, aB, aC, C int32
	var aD, aE, W, aF, aG, D, aH, X, Y, aI, aJ, e, f, g, h, i int32
	var aK, aL, E, aM, t, k, l, n, o, F, aN, Z, aa, G, ab, ac int32
	var H, aO, ad, ae, I, af, ag, u, v int32
	d = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 6 {
		goto k
	}
	p = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 8 {
		goto l
	}
	y = j
m:
	S = 1
	if y != 0 {
		goto n
	}
	e = 18
	f = p
	g = S
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	t = *(*int32)(unsafe.Add(a, uint32(aM-40)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(k != n)|base.B2i32(l != o) == 0 {
		goto p
	}
	if o < l {
		goto q
	}
	F = o
r:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = aN - 1
	if F < Z {
		goto s
	}
	aa = Z
t:
	if l < o {
		goto u
	}
	G = o
v:
	ab = 0
	if ab < G {
		goto w
	}
	ac = ab
x:
	if n < k {
		goto y
	}
	H = n
z:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = aO - 1
	if H < ad {
		goto A
	}
	ae = ad
B:
	if k < n {
		goto C
	}
	I = n
D:
	af = 0
	if af < I {
		goto E
	}
	ag = af
F:
	u = ac
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < u {
		goto f
	}
	v = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= ae {
		goto I
	}
	u = u + 1
	goto G
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aL
	goto e
k:
	J = 6
	m.StepsLeft = b - 1
	Fn672(m, J, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	A = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto K
	}
	U = 3
	m.StepsLeft = b - 1
	ax = Fn697(m, A, c+24, U)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto h
	}
	e = 0
	f = A
	g = U
	h = d
	i = 9
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = 0
	f = p
	g = S
	h = au + 16
	i = 3
	goto a
c:
	z = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto L
	}
	T = 2
	m.StepsLeft = b - 1
	as = Fn697(m, z, c+28, T)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto g
	}
	e = 0
	f = z
	g = T
	h = d
	i = 9
	goto a
l:
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q == j {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto M
	}
	P = q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(r == j)
	if r == j {
		s = Q
		goto d
	}
	if r != 0 {
		P = r
		goto N
	}
	s = Q
d:
	R = s
O:
	if R != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[59]))
	y = ap
	goto m
M:
	K = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if K == 0 {
		goto P
	}
	L = K + 1
	w = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L - 1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		s = O
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+w)))
	if ao != j {
		L = x
		w = w + 4
		goto Q
	}
	s = O
	goto d
P:
	R = 0
	goto O
L:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	goto g
h:
	B = l0 + 96
	V = 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if az == V {
		goto R
	}
	m.StepsLeft = b - 1
	aB = Fn697(m, B, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto i
	}
	e = 0
	f = B
	g = V
	h = d
	i = 9
	goto a
K:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	goto h
i:
	C = l0 + 112
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aD == 4 {
		goto S
	}
	W = 5
	m.StepsLeft = b - 1
	aF = Fn697(m, C, c+16, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto j
	}
	e = 0
	f = C
	g = W
	h = d
	i = 9
	goto a
R:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	goto i
j:
	D = l0 + 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aH == 4 {
		goto T
	}
	Y = 6
	m.StepsLeft = b - 1
	aI = Fn697(m, D, c+12, Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto J
	}
	e = 0
	f = D
	g = Y
	h = d
	i = 9
	goto a
S:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	E = X
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto o
f:
	goto U
p:
	m.StepsLeft = b - 1
	Fn14469(m, t, k, l, E)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	F = l
	goto r
s:
	aa = F
	goto t
u:
	G = l
	goto v
w:
	ac = G
	goto x
y:
	H = k
	goto z
A:
	ae = H
	goto B
C:
	I = k
	goto D
E:
	ag = I
	goto F
I:
	m.StepsLeft = b - 1
	Fn14469(m, t, v, u, E)
	a = m.M
	b = m.StepsLeft
	v = v + 1
	goto H
}
func Fn15062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn15078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, d, h, x, y, e, i, z, n, A, B, C, D, E, F int32
	var f, G, H, o, I, J, g, K, L, p, N, c, j, q, O, r int32
	var P, Q, s, R, k, t, u, S, v, T, U, V, W, X int32
	var Y int64
	_, _, _ = C, U, W
	l = 0
	w = m.G0
	d = w - 48
	m.G0 = d
	base.MemoryFill(m, l0, l, int32(576))
	if l1 == l {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4536(m, l1, 8747262, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = l
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = y + 8
f:
	m.StepsLeft = b - 1
	i = Fn4536(m, l1, 8451156, 6)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if E == 10 {
		goto j
	}
	f = i
k:
	if e != 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 6 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if K&64 != 0 {
		c = g
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	c = g
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto o
	}
	if 257 <= uint32(j) {
		goto p
	}
	k = j
q:
	t = l0 + 576
	if k != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	U = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	W = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	e = h
	goto f
i:
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto u
	}
v:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	C = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
u:
	n = 0
	m.StepsLeft = b - 1
	Fn18325(m, n, 8192, 8735361, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 4 {
		goto c
	}
	goto v
a:
	m.StepsLeft = b
	return
j:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	f = F + 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8565364, d+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	p = Fn4704(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
m:
	o = 0
	m.StepsLeft = b - 1
	Fn18325(m, o, 8192, 8488151, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 6 {
		goto w
	}
	goto n
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8734075, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	s = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8747295, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = s
	goto q
r:
	base.MemoryCopy(m, t, c+16, k)
	goto s
t:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn15267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var l, D, f, c, a, e, d, n, h, o, E, p, q, r, s, F int32
	var t, u, v, w, i, x, j, y, z, A, B, k, G, C int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + D
	c = l2
	a = l
a:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if base.B2i32(uint32(f) <= uint32(a))|base.B2i32(uint32(l2+l3<<2) <= uint32(c)) == 0 {
		goto g
	}
	i = a
	x = c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - i
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	m.StepsLeft = g
	return (x - l2) >> 2
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	c = c + 4
	a = e
	goto a
d:
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	c = c + 4
	a = e
	goto a
i:
	if base.I32_extend8_s(d) < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l4)))
	C = G
	goto d
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if 93 < uint32((j-33)&255) {
		k = -1
		goto e
	}
	if uint32(d) <= 70 {
		goto k
	}
	if base.B2i32(d == 73)|base.B2i32(125 < uint32(d)) != 0 {
		goto b
	}
	y = 11679200
	z = 188
	A = -13414
l:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A+(y+d*z+j<<1)))))
	if B != 0 {
		k = B
		goto e
	}
b:
	k = -1
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	c = c + 4
	a = a + 2
	goto a
g:
	e = a + 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 14 {
	case 0:
		goto m
	case 1:
		t = e
		goto n
	default:
	}
	if d != 27 {
		goto o
	}
	if f-e <= 2 {
		goto p
	}
	q = a + 4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(r != 36)|base.B2i32(s != 41) != 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if F != 67 {
		goto f
	}
	t = q
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	a = t
	goto a
o:
	if 93 < uint32((d-33)&255) {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if w != 1 {
		C = w
		goto d
	}
	if e != f {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	i = f
	x = c + 4
	goto h
m:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	a = e
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	if r == 36 {
		goto q
	}
	u = a + 2
r:
	if s == 41 {
		goto s
	}
	v = u
t:
	c = c + 4
	a = v
	goto a
p:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	n = c + 4
	if uint32(f) <= uint32(e) {
		c = n
		a = e
		goto a
	}
	h = a + 2
	if uint32(h) < uint32(f) {
		goto u
	}
	o = h
v:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if E == 36 {
		goto w
	}
	p = h
x:
	c = n
	a = p
	goto a
u:
	o = a + 3
	goto v
w:
	p = o
	goto x
q:
	u = a + 3
	goto r
s:
	v = q
	goto t
k:
	if base.B2i32(d != 34)|base.B2i32(uint32(j) < 102) != 0 {
		y = 11652592
		z = 380
		A = -254
		goto l
	}
	goto b
	goto b
}
func Fn15297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	d := m.M
	var u, C, e, c, n, v, i, r, j, f, D, g, w, k, h, o int32
	var s, x, y, z, p, A, q, t, B, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	C = *(*int32)(unsafe.Add(d, uint32(l1)))
	e = u + C
	c = u
	n = 0
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if uint32(e) <= uint32(c) {
		goto d
	}
	v = l2 + n
	if uint32(l2+l3<<2) <= uint32(v) {
		goto d
	}
	i = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	j = base.I32_extend8_s(r)
	if 0 <= j {
		goto h
	}
	if 6 <= uint32((j+95)&255) {
		goto i
	}
	if uint32(e) <= uint32(i) {
		a = -1
		b = i
		goto a
	}
j:
	o = c + 2
	s = -1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((x+95)&255) {
		a = s
		b = o
		goto a
	}
	y = r*94 + x
	if 23985 < uint32(y) {
		a = s
		b = o
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(d, uint32(y<<1)+uint32(_consts[64]))))
	if z == 0 {
		a = s
		b = o
		goto a
	}
	a = z
	b = o
a:
	*(*int32)(unsafe.Add(d, uint32(v))) = a
	c = b
	n = n + 4
	goto g
e:
	p = c + 4
	A = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	if uint32((A+1)&255) < 162 {
		a = f
		b = p
		goto a
	}
	q = h*94 + A - 15134
	if g|base.B2i32(8852 <= uint32(q)) == 0 {
		t = 11855120
		goto f
	}
	if base.B2i32(g != 1)|base.B2i32(7811 <= uint32(q)) == 0 {
		t = 11872512
		goto f
	}
	if base.B2i32(g != 13)|base.B2i32(6750 < uint32(q)) != 0 {
		a = f
		b = p
		goto a
	}
	t = 11887824
f:
	B = int32(*(*uint16)(unsafe.Add(d, uint32(t+q<<1-322))))
	if B == 0 {
		a = f
		b = p
		goto a
	}
	a = B
	b = p
	goto a
b:
	if uint32(e) <= uint32(k) {
		a = f
		b = k
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = e - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = l
	return n >> 2
h:
	a = r
	b = i
	goto a
c:
	if base.B2i32(g != 13)|base.B2i32(231 < uint32(h))|base.B2i32(uint32(e) <= uint32(k)) != 0 {
		a = f
		b = k
		goto a
	}
	goto e
k:
	if g != 1 {
		goto c
	}
	if uint32(h) < 243 {
		goto b
	}
	goto c
i:
	if base.B2i32(base.B2i32(j == -61)|base.B2i32(59 < uint32((j+62)&255)) == 0)&base.B2i32(uint32(i) < uint32(e)) != 0 {
		goto j
	}
	f = -1
	if base.B2i32(j != -114)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		a = f
		b = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	g = D - 161
	w = c + 2
	if base.B2i32(13 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8195 == 0)|base.B2i32(uint32(e) <= uint32(w)) != 0 {
		a = f
		b = w
		goto a
	}
	k = c + 3
	h = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if uint32(h) < 161 {
		a = f
		b = k
		goto a
	}
	if g != 0 {
		goto k
	}
	if uint32(h) < 167 {
		goto b
	}
	if base.B2i32(h == 195)|base.B2i32(60 <= uint32((h+62)&255)) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn15314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var o, z, e, b, c, j, g, k, h, p, A, B, C, l, q, r int32
	var s, t, u, v, n, i, w, x, d, D, y int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + z
	b = o
	c = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto g
	}
	k = b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = f
	return (c - l2) >> 2
d:
	b = h
	c = c + 4
	goto a
i:
	l = base.I32_extend8_s(g)
	q = 255
	r = (l - 33) & q
	if base.B2i32(8 < uint32(r))&base.B2i32(71 < uint32((l-48)&q))|base.B2i32(uint32(e) <= uint32(j)) == 0 {
		goto j
	}
	if l < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = D
k:
	if y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
l:
	b = j
	c = c + 4
	goto a
m:
	h = b + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch p - 123 {
	case 0:
		goto n
	case 1:
		goto c
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	if p == 10 {
		b = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto d
g:
	j = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 126 {
		goto i
	}
	if j != e {
		goto m
	}
	k = e
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 126
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	b = h
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = h
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto l
j:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 1 {
		y = s
		goto k
	}
	t = -1
	if 93 < uint32(r) {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((u-33)&255) {
		d = t
		goto b
	}
	v = 192
	n = g*v + u
	i = n - v
	switch n - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if i == 6180 {
		d = 12539
		goto b
	}
r:
	if base.B2i32(i&32736 == 7200)|base.B2i32(uint32(i-6368) < 11) != 0 {
		goto f
	}
	w = n - 128
	if base.B2i32(w == 6499)|base.B2i32(uint32(i-7547) < 10) != 0 {
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[65]))))
	if x != 0 {
		d = x
		goto b
	}
f:
	d = -1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = b + 2
	c = c + 4
	goto a
s:
	d = 8741
	goto b
q:
	d = 8213
	goto b
}
func Fn15338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, u, v, k, w, x, d, l, n, o, p, y int32
	var z, A, B, q, C, D, E, F, r, G, H, I, J, s, K, L int32
	var N, O, t, P, Q, R, S, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	switch l0 - 14 {
	case 0:
		goto l
	case 1:
		e = 0
		goto c
	default:
	}
	if l0 == 27 {
		goto m
	}
	g = c & 16
	h = 0
	if base.B2i32(g == h)|base.B2i32(93 < uint32(l0-33)) == h {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(127 < uint32(l0))|g == 0 {
		goto o
	}
	k = -1
	m.StepsLeft = b - 1
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, k, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	f = k
d:
	m.StepsLeft = b
	return f
e:
	m.StepsLeft = b
	return -1
a:
	f = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	goto a
l:
	e = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if l0 == 67 {
		goto a
	}
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 0 <= R {
		goto a
	}
	f = t
	goto d
j:
	if l0 == 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	s = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		goto a
	}
	f = s
	goto d
i:
	if l0 == 36 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	r = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, r, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	f = r
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(d-33) <= 37 {
		goto r
	}
	if base.B2i32(d == 73)|base.B2i32(93 < uint32(l0-33))|base.B2i32(56 <= uint32(d-71)) != 0 {
		goto f
	}
	l = l0 + d*94 - 6674
	if 5202 < uint32(l) {
		goto g
	}
	n = l<<1 + 11679134
s:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		p = o
		goto t
	}
g:
	p = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, p, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		goto e
	}
	goto a
m:
	e = c + 2
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = 17
	goto c
o:
	m.StepsLeft = b - 1
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if 0 <= u {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	q = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	f = q
	goto d
r:
	if 94 <= uint32(l0-33) {
		goto f
	}
	if base.B2i32(d == 34)&base.B2i32(102 <= uint32(l0)) != 0 {
		goto g
	}
	n = d*380 + l0<<1 + 11652338
	goto s
q:
	e = c + 1
	goto c
p:
	e = c + 1
	goto c
}
func Fn15341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, i, v, w, x, y, j, k, h, f, l, n int32
	var e, z, A, B, C, o, D, E, F, G, p, H, I, J, K, L int32
	var q, N, O, P, Q, d, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l0 == 126 {
		d = c + 2
		goto a
	}
	if c == 16 {
		goto m
	}
	if base.B2i32(127 < uint32(l0))|c != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
h:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return g
c:
	g = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto c
l:
	p = 0
	if base.B2i32(l0 != 125)|base.B2i32(c != 18) == p {
		d = p
		goto a
	}
	switch l0 - 123 {
	case 0:
		goto n
	case 1, 2:
		goto f
	case 3:
		goto o
	default:
	}
	if l0 == 10 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c - 2
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto c
	}
	g = q
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	if 93 < uint32(l0-33) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto i
	}
	k = 192
	h = l0 + j*k
	f = h - k
	switch h - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if f == 6180 {
		e = 12539
		goto e
	}
r:
	if base.B2i32(f&32736 == 7200)|base.B2i32(uint32(f-6368) < 11) != 0 {
		goto j
	}
	l = h - 128
	if base.B2i32(l == 6499)|base.B2i32(uint32(f-7547) < 10) != 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[65]))))
	if n != 0 {
		e = n
		goto e
	}
j:
	e = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		goto h
	}
	goto c
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	g = i
	goto d
m:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 17
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	o = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	g = o
	goto d
s:
	e = 8741
	goto e
q:
	e = 8213
	goto e
p:
	d = c - 2
	goto a
o:
	if c != 2 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = L - 2
	goto a
n:
	if c != 2 {
		goto f
	}
	d = 16
	goto a
}
func Fn16144(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, g, U, k, V, W, D, X, Y, l, Z, aa, E, ab int32
	var ac, n, ad, ae, F, af, ag, o, p, G, H, I, J, ah, f, q int32
	var ai, aj, ak, al, d, am, an, ao, ap, aq, ar, h, K, L, as, at int32
	var au, av, aw, ax, N, ay, O, az, aA, r, P, s, t, u, i, Q int32
	var v, w, aB, aC, aD, aE, aF, aG, x, R, y, z, A, j, S, B int32
	var C, aH, aI int32
	e = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto c
	}
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	X = Fn697(m, k, c+12, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		o = k
		p = D
		goto d
	}
k:
	if g == 1 {
		goto c
	}
	l = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto l
	}
	E = 2
	m.StepsLeft = b - 1
	ab = Fn697(m, l, c+8, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		o = l
		p = E
		goto d
	}
m:
	if g != 3 {
		goto c
	}
	n = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto n
	}
	F = 3
	m.StepsLeft = b - 1
	af = Fn697(m, n, c+4, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	o = n
	p = F
d:
	G = o
	H = p
	I = 9
o:
	J = 0
	m.StepsLeft = b - 1
	Fn673(m, I, H, J, J, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = f - 24
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 0 {
		goto p
	}
	d = f - 80
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(f-52)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aq = Fn16145(m, ao, ap, 1, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	h = f - 88
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&15 == 12 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	aF = Fn16147(m, h, l1, K, aD, aE, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(x == 0)|base.B2i32(x != R) != 0 {
		B = x
		C = R
		goto e
	}
	y = d + 1
	z = 8894990
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if j == 0 {
		B = j
		C = A
		goto e
	}
	S = 1
	if j == A {
		y = y + S
		z = z + S
		goto r
	}
	B = j
	C = A
e:
	if B-C != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn672(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		G = e
		H = e
		I = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
j:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	goto c
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8719778, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	L = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	av = Fn16146(m, h, at, au, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ax == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ay - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4681(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto h
	}
	s = d + 1
	t = 8894990
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i == 0 {
		v = i
		w = u
		goto h
	}
	Q = 1
	if i == u {
		s = s + Q
		t = t + Q
		goto t
	}
	v = i
	w = u
h:
	if v-w != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn16197(m, aB, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
s:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn16197(m, aH, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn16285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, c, w, x, f, L, y, N, O, q, g, z, h, r, A int32
	var i, P, Q, R, B, s, j, S, T, U, C, k, t, u, D, l int32
	var V, W, X, E, n, F, Y, d, o, Z, aa, G, H, ab, v, ac int32
	var p, ad, ae, I, J int32
	e = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	if l0 == e {
		goto f
	}
	w = 8718554
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch x - 109 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = w
		goto b
	case 9:
		goto h
	default:
	}
	if x != 186 {
		f = w
		goto b
	}
g:
	f = 8739317
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8529037, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8652203
	y = 21
	m.StepsLeft = b - 1
	Fn16233(m, y, 8777808, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	J = y
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	if O == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	F = Fn16423(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
o:
	v = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ac == v {
		I = v
		goto p
	}
	p = v
c:
	m.StepsLeft = b - 1
	ad = Fn16294(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 0
	J = I
	goto j
h:
	if l1 != 0 {
		goto k
	}
	goto i
f:
	f = 8811645
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	q = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		n = q
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 1 {
		goto q
	}
	u = q
	D = e
r:
	l = *(*int32)(unsafe.Add(a, uint32(z+D<<4)+4))
	if l == 0 {
		n = u
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X != 0 {
		goto s
	}
	E = u
t:
	n = E
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(n)
	goto m
q:
	h = z + 20
	r = q
	A = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto v
	}
	s = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j != 0 {
		goto x
	}
	k = s
y:
	t = A + 2
	if g&2147483646 != t {
		h = h + 32
		r = k
		A = t
		goto u
	}
	if g&1 == 0 {
		n = k
		goto d
	}
	u = k
	D = t
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R != 0 {
		goto z
	}
	B = r
A:
	s = B
	goto w
z:
	B = 0
	goto A
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if U != 0 {
		goto B
	}
	C = s
C:
	k = C
	goto y
B:
	C = 0
	goto C
s:
	E = 0
	goto t
n:
	d = F
	o = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if Z != 0 {
		p = d
		goto c
	}
	if base.B2i32(d != 513)|base.B2i32(25 <= o) == 0 {
		goto E
	}
	if d != 17 {
		p = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn16424(m, l0, -1, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		G = 1
		goto e
	}
	p = 17
	goto c
e:
	m.StepsLeft = b - 1
	H = Fn16423(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		d = H
		o = G
		goto D
	}
	goto o
E:
	G = o + 1
	goto e
}
func Fn16510(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, N, l, h, O, e, n, P, Q, o, R, p int64
	var S, c, q, T, U, r, V, s, i, W, X, t, Y, u, v, w int32
	var Z, aa, x, ab, y, z, A, ac, ad, B, ae, C, D, af, ag, E int32
	var ah, ai, F, aj, G, H, g, I, J, f, ak, al, K, L, d int32
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if k == j {
		goto c
	}
	l = 1
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	O = base.I64_div_s(k-l, h)
	e = (O + l) * h
	n = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	if l2 < e+n {
		d = 101
		goto a
	}
	if l1 == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	r = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, c+4, 8, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+4))
	if Q != -2926318169871755815 {
		d = 101
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.StepsLeft = b - 1
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, s, i, 4, e+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if t != 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = 16711935
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	x = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, w, i, 4, e+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if x != 0 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_rotr(y&z, int32(8)) | base.I32_rotr(y, int32(24))&z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	B = m.T0[ad].(func(*base.Module, int32, int32, int32, int64) int32)(m, A, i, 4, e+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if B != 0 {
		d = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 16711935
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_rotr(C&D, int32(8)) | base.I32_rotr(C, int32(24))&D
	o = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	E = Fn16513(m, ag, e+20, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		d = E
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	F = Fn16513(m, ai, e+24, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if F != 0 {
		d = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto i
	}
	g = G
j:
	I = 101
	if uint32(g-65537) < 4294902271 {
		d = I
		goto a
	}
	J = 131071
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if (g+J)&g|base.B2i32(uint32(f-65537) < 4294901791)|(f+J)&f != 0 {
		d = I
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn16457(m, l0, c+12, -1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	K = f
	L = ak
	p = R
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p + base.I64_extend_i32_u(K)
	d = L
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	e = j
	n = N
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if e == P {
		goto g
	}
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = af
	L = 0
	p = o
	goto k
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	g = H
	goto j
}
func Fn16695(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, g, v, w, h, x, y, z, A, B, C, D int32
	var k, E, F, G, e, H, I, J, K, L, i, N, O, P, j, Q int32
	var R, S, T, U, V, f, d, l, W, X, Y, Z int32
	var n, o, p, q int64
	_ = O
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	if C != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	if f != 0 {
		d = f
		goto b
	}
c:
	m.StepsLeft = c
	return 7
b:
	l = 0
	base.MemoryFill(m, d, l, int32(240))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d + 74
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(Z)
	m.StepsLeft = c
	return l
e:
	m.StepsLeft = c - 1
	U = Fn16409(m, b, 240)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
	goto d
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(r) <= 239 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z + 1
	m.StepsLeft = c - 1
	A = Fn16409(m, b, 240)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if s == 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if u == 0 {
		goto e
	}
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t + 1
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	d = g
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = y + 1
	d = h
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = c - 1
	k = m.T0[D].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(F) <= 239 {
		goto m
	}
n:
	n = *(*int64)(unsafe.Add(a, _consts[72]))
	if n <= 0 {
		goto f
	}
	o = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	p = base.I64_extend_i32_s(k)
	if n-p <= o {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
f:
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = c - 1
	e = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[73]))
	i = J + L
	*(*int32)(unsafe.Add(a, _consts[73])) = i
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(N) < uint32(i) {
		goto p
	}
q:
	O = 13710288
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	j = P + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(j) <= uint32(Q) {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = j
	d = e
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[71])) = 240
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[79]))
	if base.B2i32(q == 0)|base.B2i32(o < q-p) != 0 {
		goto f
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[76])) = i
	goto q
}
func Fn16760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, h, i, E, F, r, G, e, H, I, c, J, s, K, t, L int32
	var f, n, u, d, N, v, o, O, j, k, l, w, x, P, y, z int32
	var A, Q, p, R, S, T, U, V, W, X, Y, Z, aa, B, ab, C int32
	var ac, q, ad, g int32
	D = m.G0
	h = D - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1|base.B2i32(l6 == 0) != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if F == 0 {
		goto e
	}
	r = 8816920
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8509803, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	if B != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if C == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16240(m, i, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	q = 0
	if l5 == q {
		g = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn16640(m, i, l5, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = q
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b - 1
	e = Fn16766(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
	if l6 == 0 {
		goto b
	}
	goto j
h:
	r = 8807896
	goto i
a:
	m.StepsLeft = b
	return 0
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	c = e + I*48 - 40
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(J) < 2 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto f
	}
	if l3 != 0 {
		goto m
	}
n:
	t = l2
o:
	m.StepsLeft = b - 1
	Fn16767(m, l0, s, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f != 0 {
		goto p
	}
q:
	if l5 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn16862(m, l0, c, l5, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+5)))
	if T&8 == 0 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	V = U | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(V)
d:
	if l6 == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if W != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	g = e
	goto c
m:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 0 {
		t = l3
		goto o
	}
	goto n
p:
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u == n {
		p = n
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn16258(m, i, base.I64_extend_i32_u(f)+1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		p = n
		goto g
	}
	if f != 0 {
		goto t
	}
u:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(v)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if O < v {
		goto v
	}
w:
	p = d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	goto q
t:
	base.MemoryCopy(m, d, u, f)
	goto u
v:
	if o == 91 {
		goto x
	}
	j = o
y:
	k = 1
	l = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	if j == w {
		goto A
	}
	y = k
	z = w
B:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	A = 1
	k = y + A
	l = l + A
	goto z
x:
	j = 93
	goto y
C:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	goto w
A:
	x = k + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	if j != P {
		goto C
	}
	y = x
	z = j
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	g = e
	goto c
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	Y = X | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	g = e
	goto c
k:
	m.StepsLeft = b - 1
	Fn16239(m, i, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, v, w, l, f, n, J, x, y, K, z, L, N, o int32
	var O, d, A, g, p, h, P, Q, R, S, q, T, U, V, W, r int32
	var s, i, X, Y, B, j, C, t, e, D, Z, aa, E, k, F, ab int32
	var ac, ad, ae, af, u, ag int32
	var G int64
	_ = ac
	H = m.G0
	c = H - 48
	m.G0 = c
	if l1 != 0 {
		goto g
	}
	v = 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(l3 == l) == l {
		goto i
	}
	if l3 == 0 {
		u = l1
		goto c
	}
	k = l1
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(F) {
		goto j
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16239(m, ae, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = k
c:
	m.StepsLeft = b - 1
	Fn16240(m, w, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return u
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = I
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if n == 139 {
		goto d
	}
	if n == 176 {
		goto l
	}
	x = n
m:
	y = x & 255
	if y != 177 {
		goto n
	}
	z = l3
o:
	L = *(*int32)(unsafe.Add(a, uint32(z)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	o = N
p:
	if o == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8490701, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = l1
	goto b
d:
	if 0 < f {
		goto q
	}
	e = l1
	D = f
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if Z != 0 {
		k = e
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if base.B2i32(e == 0)|base.B2i32(aa != 139) != 0 {
		k = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+v<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l3
	u = e
	goto c
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	x = J
	goto m
n:
	if y != 139 {
		o = 1
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	z = K
	goto o
a:
	m.StepsLeft = b
	return 0
q:
	d = l1
	A = f
	g = l2 + 4
	p = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn16935(m, l0, l3, p, A)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		j = d
		goto e
	}
	if d == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q < T {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	V = Fn16839(m, U, d, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = V
v:
	if r != 0 {
		i = r
		goto f
	}
	j = 0
e:
	C = p + 1
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < t {
		d = j
		A = t
		g = g + 4
		p = C
		goto s
	}
	e = j
	D = t
	goto r
f:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(i+Y<<(uint(B)%32)-B))) = X
	j = i
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	s = d + q<<4
	*(*int32)(unsafe.Add(a, uint32(s+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = h
	i = d
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn16770(m, Q, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto v
j:
	ab = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(ab)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10757
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10758
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b - 1
	ac = Fn16396(m, c+20, l3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(F)
	goto k
}
func Fn16830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, L, N, p, v, q, w, x, O, y, f, P, z, A, g, B int32
	var e, r, s, c, Q, h, R, C, i, S, T, U, V, j, D, E int32
	var t, F, W, k, X, G, Y, l, Z, H, u, I, aa, n, ab, J int32
	var d, K, ac int32
	_ = T
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if L != 0 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+6)))
	if N&1056 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	if v <= 0 {
		goto d
	}
	q = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = p + 8 + q<<4
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if x == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w)+9)))
	if O&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if y == 0 {
		goto b
	}
	f = y
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z != 0 {
		f = z
		goto j
	}
b:
	A = q + 1
	if A != v {
		q = A
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B <= 0 {
		goto e
	}
	e = B
	r = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 8 + r*48
	c = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if c == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	h = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(h)))
	if Q == R {
		goto n
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if C != 0 {
		h = C
		goto m
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(s)+40))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s)+14)))
	if S&8 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j <= 0 {
		d = e
		goto a
	}
	D = i + 4
	E = 0
	if j != 1 {
		goto p
	}
	I = E
q:
	if c == 0 {
		d = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(D+I<<2)))
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if aa != ab {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	d = e
a:
	K = r + 1
	if K < d {
		e = d
		r = K
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn17033(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto t
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 2
h:
	m.StepsLeft = a
	return 1
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto f
o:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn16396(m, l0, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(b, uint32(g)))
		d = V
		goto a
	}
t:
	m.StepsLeft = a
	return 0
p:
	t = E
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	F = D + t<<2
	W = *(*int32)(unsafe.Add(b, uint32(F)))
	k = c
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(k)))
	if W == X {
		goto w
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if G != 0 {
		k = G
		goto v
	}
x:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = c
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	if Y != Z {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0
c:
	u = t + 2
	if u != j&2147483646 {
		t = u
		goto u
	}
	if j&1 == 0 {
		d = e
		goto a
	}
	I = u
	goto q
w:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto x
z:
	H = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if H != 0 {
		l = H
		goto y
	}
	goto c
s:
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if J != 0 {
		n = J
		goto r
	}
	d = e
	goto a
}
func Fn16907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, o, P, B, C, i, Q, D, E, F, G, R, S, T int32
	var p, U, V, H, I, W, X, c, Y, Z, aa, q, r, l, ab, ac int32
	var ad, ae, af, s, J, t, ag, u, ah, n, K, L, k, h, v, ai int32
	var aj, ak, w, x, N, al, y, am, f int32
	var an, ao, O, ap, aq, z, j int64
	var A float64
	_ = ad
	d = 0
	if l0 == d {
		f = d
		goto a
	}
	e = l0
	g = l2
	o = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if P&8 != 0 {
		goto m
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch B - 173 {
	case 0:
		goto n
	case 1:
		E = e
		goto e
	default:
	}
	if base.B2i32(g == 0)|base.B2i32(B != 157) != 0 {
		f = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		f = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if T&128 != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+260))
	if p == 0 {
		n = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+100))
	V = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	H = U + V*40
	I = H - 24
	W = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if W&1 != 0 {
		n = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	c = Fn16309(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		n = d
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if Z&144 != 0 {
		goto o
	}
p:
	q = H - 40
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	an = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	l = r & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	if r&18 == 0 {
		s = l
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ab&32 != 0 {
		s = l
		goto f
	}
	ac = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ac)
	m.StepsLeft = b - 1
	ad = Fn16360(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	s = af
f:
	J = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(s))%64)&1347440720 == 0 {
		u = J
		goto g
	}
	O = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&36 != 0 {
		goto q
	}
	if t&8 != 0 {
		goto r
	}
	if t&18 == 0 {
		z = O
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		z = O
		goto h
	}
	m.StepsLeft = b - 1
	aq = Fn16249(m, c)
	a = m.M
	b = m.StepsLeft
	z = aq
h:
	j = z
c:
	if 2147483647 < uint64(j) {
		u = J
		goto g
	}
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(j)
	u = 1
g:
	m.StepsLeft = b - 1
	Fn16351(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	n = u
d:
	K = 1
	L = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if 31 < L {
		goto s
	}
	k = K << (uint(L-K) % 32)
t:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l3 != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = aj & (k ^ -1)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+220))
	w = ak
i:
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = k | w
	f = n
a:
	m.StepsLeft = b
	return f
j:
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al * o
	y = 0
	if base.B2i32(l3 == y)|base.B2i32(N == y) == y {
		goto v
	}
k:
	m.StepsLeft = b
	return 1
m:
	x = e
	N = base.B2i32(g == 0)
	goto j
w:
	m.StepsLeft = b
	return 0
e:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if G != 0 {
		e = G
		g = F
		o = F - o
		goto l
	}
	goto w
n:
	C = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i == 0 {
		f = d
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if Q&8 != 0 {
		x = i
		N = 1
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D == 173 {
		C = i
		goto x
	}
	if D != 174 {
		f = d
		goto a
	}
	E = i
	goto e
b:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn16300(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto p
q:
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	j = ap
	goto c
r:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(A, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(A, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	j = base.I64_trunc_sat_f64_s(A)
	goto c
y:
	j = int64(-9223372036854775807 - 1)
	goto c
z:
	j = 9223372036854775807
	goto c
s:
	k = -2147483648
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if v&k != 0 {
		w = v
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = ai | k
	w = v
	goto i
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if am != 0 {
		f = d
		goto a
	}
	goto k
	goto k
}
func Fn16917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, u, l, v, E, w, n, x, F, c, d, G, h, i, H int32
	var I, J, K, L, N, O, P, Q, R, y, o, j, f, p, S, T int32
	var k, U, z, q, V, W, X, Y, e, r, Z, A, aa, ab, s, B int32
	var C, t, ac int32
	_ = W
	g = l2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if D == 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if v == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = -1
	n = E + 12
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != F {
		w = x
		n = n + 16
		goto h
	}
	c = x
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 < 0 {
		goto j
	}
	h = l4
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	i = h + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if H&128 != 0 {
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn16807(m, l0, h, c, l1, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto n
	}
	o = l3
	j = 0
	f = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = j + i
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if S&3 != 2 {
		k = o
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&128 == 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	k = 0
d:
	if l5 != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	V = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if V <= q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = Y + q*20
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(r)
s:
	m.StepsLeft = b - 1
	Fn16915(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if A <= 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ab = k & 255
	*(*uint16)(unsafe.Add(a, uint32(aa+A*20-18))) = uint16(ab)
e:
	s = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if B != 0 {
		o = k
		j = s
		f = B
		goto o
	}
	C = s
	t = s + i
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac < t {
		goto u
	}
v:
	m.StepsLeft = b
	return C
f:
	u = -999
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	m.StepsLeft = b
	return 0
g:
	c = -32768
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = G
	goto k
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+91)))
	if K|base.B2i32(c == 1) != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L+c<<4)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn16975(m, l0, c, P, base.B2i32(g == 114), Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if I == 0 {
		goto c
	}
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	C = 0
	t = i
	goto t
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l5+1)))))
	if U == 0 {
		goto e
	}
	goto q
r:
	m.StepsLeft = b - 1
	W = Fn16410(m, d, g, p, z, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	goto v
}
func Fn16921(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, d, q, A, f, B, C, g, r, D, s, t, E, h, u, j int32
	var v, F, G, H, I, i, J, K, L, N, O, w, P, Q, R, l int32
	var S, b, k, x, T, U, V, W, y, n, X, o, Y, z int32
	var e int64
	_ = G
	p = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l0 + 132
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = p
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if r == 0 {
		goto e
	}
	t = r - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(t)
	E = *(*int32)(unsafe.Add(a, uint32(q+t&255<<2)))
	h = E
f:
	u = g + 2
	j = *(*int32)(unsafe.Add(a, uint32(d)+108))
	v = j + 7
	F = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if F <= j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	i = I + j*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
h:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(B<<4+C)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.StepsLeft = c - 1
	Fn16807(m, l0, 0, J, L, 114)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+112))
	w = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if O < w+5 {
		goto i
	}
	l = w
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = S + l*20
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 420906795008
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = e
	x = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + x
	T = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	U = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(U)
	V = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = W + 5
	y = 1
	n = g + y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g - y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(X)
	if h == k {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(o) {
		goto c
	}
	Y = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(q+o<<2))) = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		f = z
		goto d
	}
a:
	m.StepsLeft = c
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	h = s
	goto f
g:
	m.StepsLeft = c - 1
	G = Fn16410(m, d, 56, u, v, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto h
	}
b:
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	P = Fn16399(m, d)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+108))
	l = R
	goto j
}
func Fn16992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, c, q, L, N, O, P, Q, R, S, r, T, U, V, g int32
	var W, s, t, X, u, v, Y, Z, j, aa, ab, ac, ad, k, ae, h int32
	var w, x, i, y, af, ag, z, l, A, n, ah, ai, e, o, aj, ak int32
	var B, f, al, C, D, E, F, G, H, p, am, I, an, ao, d int32
	m.StepsLeft = b - 1
	J = Fn16989(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	c = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q == 43 {
		goto k
	}
	r = q
l:
	if r&255 == 52 {
		goto m
	}
n:
	g = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = W - 158
	if s != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
d:
	d = 1
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	N = Fn16992(m, l0, c, L, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Q = Fn16992(m, l0, c, P, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	r = S
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn16999(m, l0, c, T, l3, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto d
	}
	goto n
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ae - 2 {
	case 0:
		goto e
	case 1:
		goto p
	default:
		d = g
		goto a
	}
o:
	if s != 14 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if X|32 != 105 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	m.StepsLeft = b - 1
	j = Fn16441(m, v, t, Y, Z, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if j == 0 {
		d = g
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if ab&64 == 0 {
		d = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != 5 {
		d = g
		goto a
	}
	goto f
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	an = Fn16989(m, l0, I, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		c = I
		goto j
	}
	goto d
p:
	h = *(*int32)(unsafe.Add(a, uint32(k)+40))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 122 {
		goto e
	}
	if w == 171 {
		goto q
	}
r:
	e = h
	o = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aj&8 != 0 {
		H = e
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ak - 173 {
	case 0:
		goto t
	case 1:
		E = e
		goto h
	default:
		d = 0
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x&532480 == 0 {
		n = h
		goto i
	}
	i = h
	y = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&524288 != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag != 114 {
		n = i
		goto i
	}
	z = i + 12
w:
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if A&532480 != 0 {
		i = l
		y = A
		goto u
	}
	n = l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai != 0 {
		goto e
	}
	goto r
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = af + 8
	goto w
x:
	p = 0
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(am != p)&base.B2i32(o != p) != 0 {
		d = p
		goto a
	}
	goto e
g:
	goto x
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if G != 0 {
		e = G
		o = F - o
		goto s
	}
	d = F
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto c
	}
	f = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if al&8 != 0 {
		H = f
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 173 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		f = D
		goto y
	}
	goto c
z:
	if C == 174 {
		E = f
		goto h
	}
	goto c
	goto c
}
func Fn17040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, l, S, z, e, T, f, U, V, A, W, B, X int32
	var Y, g, C, Z, c, aa, ab, h, D, E, F, n, G, H, I, J int32
	var o, ac, p, d, K, ad, ae, L, N, q int32
	var O, r, s, P, i, t, Q, u, R, v, j int64
	k = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x <= w {
		goto e
	}
	g = w
f:
	C = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 == 0 {
		goto g
	}
h:
	c = Z + g*48
	if l1 == 0 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ab&8 == 0 {
		p = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.I64_extend_i32_s(h)
	if 8 <= uint32(h) {
		goto j
	}
	if uint32(h) < 2 {
		p = 65266
		goto a
	}
	I = 40
	u = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = u << 1
	J = I - 10
	if uint64(u) < 4 {
		I = J
		u = R
		goto k
	}
	o = J
	v = R
b:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&7<<1)+uint32(_consts[81]))))
	p = o + ac - 280
a:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(p)
	d = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&532480 == 0 {
		q = d
		goto c
	}
	if K&524288 != 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 114 {
		q = d
		goto c
	}
	L = d + 12
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		d = N
		goto l
	}
o:
	q = 0
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	O = base.I64_extend_i32_u(x * 96)
	m.StepsLeft = b - 1
	e = Fn16258(m, z, O|16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = W * 48
	if B != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X << 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Y
	goto f
d:
	m.StepsLeft = b
	return 0
p:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if base.B2i32(l1 == f)|base.B2i32(k&1 == f) == f {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn16239(m, z, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto t
q:
	base.MemoryCopy(m, A, y, B)
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	goto h
i:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aa)
	goto o
j:
	D = 40
	if 256 <= uint32(h) {
		goto u
	}
	n = D
	i = r
v:
	if uint64(i) < 16 {
		o = n
		v = i
		goto b
	}
	G = n
	t = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int64(uint64(t) >> 1)
	H = G + 10
	if 31 < uint64(t) {
		G = H
		t = Q
		goto w
	}
	o = H
	v = Q
	goto b
u:
	E = D
	s = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int64(uint64(s) >> 4)
	F = E + 40
	if 4095 < uint64(s) {
		E = F
		s = P
		goto x
	}
	n = F
	i = P
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = ad + 8
	goto n
}
func Fn17190(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, n, o, p, g, q, r, i, s, h, t, u, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, j, d, k, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _ = n, I, K, aa, ac
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if q == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn16235(m, c, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if h != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	m.StepsLeft = b - 1
	Fn16234(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(x) <= uint32(e) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(y) <= uint32(e) {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if j != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn16313(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	if l != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn16236(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
q:
	m.StepsLeft = b - 1
	n = Fn16293(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	if i != 0 {
		goto c
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = t
	m.StepsLeft = b - 1
	Fn16580(m, c, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	if E != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto b
s:
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 13710252
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = J - G
	K = 13710288
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = L - 1
	goto t
o:
	d = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(P) <= uint32(d) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(Q) <= uint32(d) {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(S) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
d:
	if k != 0 {
		d = k
		goto u
	}
	goto p
g:
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	if W != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if U == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto d
w:
	X = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 13710252
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ab - Y
	ac = 13710288
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ad - 1
	goto x
}
func Fn17232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Z, b, c, aa, ab, ac, ad, ae, r, af, s, t, ag, u, k, v int32
	var w, x, y, z, ah, ai, aj, ak, al, l, am, A, B, an, C, ao int32
	var D, E, d, F, ap, f, aq, G, H, ar, as, I, J, at, au, av int32
	var aw, ax, n, K, i, L, ay, az, aA, aB, aC, aD, aE, aF, aG, N int32
	var O, aH, aI, aJ, aK, aL, h, j, P, aM, o, aN, aO, aP, aQ, aR int32
	var aS, aT, Q, aU, R, S, T, p, U, aV, V, aW, aX, aY, aZ, a0 int32
	var q, a1 int32
	var W, g, X, a2, a3 int64
	var Y float64
	Z = m.G0
	b = Z - 80
	m.G0 = b
	c = b + 32
	m.StepsLeft = e - 1
	aa = Fn17227(m, l0, l1, l2, c)
	a = m.M
	e = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ac != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ad == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(W) {
		goto e
	}
	X = base.I64_div_u_s(W+43200000, int64(86400000))
	r = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(X), float64(32044.75)), float64(36524.25)))
	af = base.I32_div_s(r+48, int32(-4))
	s = base.I32_wrap_i64(X) + r + af + 1498
	t = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(s), float64(-122.1)), float64(365.25)))
	ag = base.I32_div_u_s(t&32767*36525, int32(100))
	u = s - ag
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(u), float64(30.6001)))
	if k < 14 {
		goto f
	}
	v = -13
g:
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(k), float64(30.6001)))
	if 2 < w {
		goto h
	}
	x = -4715
i:
	y = x + t
	z = 8
j:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(c+z))) = y
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ai == 0 {
		goto k
	}
l:
	C = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(C)
	ao = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	D = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 10
	F = base.I32_div_s(E, d)
	ap = base.I32_rem_s(F, d)
	f = 48
	aq = ap + f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aq)
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = base.I32_div_s(G, d)
	ar = base.I32_rem_s(H, d)
	as = ar + f
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(as)
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = base.I32_div_s(I, d)
	at = base.I32_rem_s(J, d)
	au = at + f
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(au)
	av = E - F*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(av)
	aw = G - H*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aw)
	ax = I - J*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ax)
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = n >> 31
	i = n ^ K - K
	L = base.I32_div_u_s(i, d)
	ay = base.I32_rem_u_s(L, d)
	az = ay | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(az)
	aA = base.I32_div_u_s(i, int32(100))
	aB = base.I32_rem_u_s(aA, d)
	aC = aB | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aC)
	aD = base.I32_div_u_s(i, int32(1000))
	aE = base.I32_rem_u_s(aD, d)
	aF = aE | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
	aG = i - L*d | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aG)
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(D)
	O = base.I32_div_s(N, d)
	aH = N - O*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aH)
	aI = base.I32_rem_s(O, d)
	aJ = aI + f
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aJ)
	Y = *(*float64)(unsafe.Add(a, uint32(b)+64))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aK&4 != 0 {
		goto m
	}
	Q = base.I32_trunc_sat_f64_s(Y)
	aU = base.I32_div_s(Q, int32(10))
	R = 0
	S = aU
	T = Q
	p = 20
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(R)
	U = 10
	aV = base.I32_rem_s(T, U)
	V = 48
	aW = aV + V
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aW)
	aX = base.I32_rem_s(S, U)
	aY = aX + V
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aY)
	if n < 0 {
		goto o
	}
	q = 1
	m.StepsLeft = e - 1
	Fn16362(m, l0, b|q, p-q, q, -1)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = e
	return
a:
	m.StepsLeft = e
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	y = 1
	z = 16
	goto j
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ae)
	goto c
f:
	v = -1
	goto g
h:
	x = -4716
	goto i
k:
	m.StepsLeft = e - 1
	Fn17228(m, c)
	a = m.M
	e = m.StepsLeft
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	al = ak & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(al)
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = base.I64_rem_s(a2+43200000, int64(86400000))
	l = base.I32_wrap_i64(a3)
	am = base.I32_div_s(l, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	A = 60000
	B = base.I32_div_s(l, A)
	an = base.I32_rem_s(base.I32_extend16_s(B), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(l-B*A), float64(1000))
	goto l
m:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aL)
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y, float64(1000)), float64(0.5)))
	j = 10
	P = base.I32_div_s(h, j)
	aM = base.I32_rem_s(P, j)
	o = 48
	aN = aM + o
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(aN)
	aO = base.I32_div_s(h, int32(100))
	aP = base.I32_rem_s(aO, j)
	aQ = aP + o
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aQ)
	aR = h - P*j + o
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aR)
	aS = base.I32_div_s(h, int32(1000))
	aT = base.I32_div_s(h, int32(10000))
	R = 46
	S = aT
	T = aS
	p = 24
	goto n
o:
	aZ = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	m.StepsLeft = e - 1
	Fn16362(m, l0, b, p, 1, -1)
	a = m.M
	e = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, p, c, g, H, I, h, J, K, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, i, j, u, f, v, k, U, e, V, w, W int32
	var l, X, Y, d, x, y, Z, n, aa, z, o, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, A, B, ak, al, am, C, an, D, ao, ap, E, F int32
	var aq, ar int32
	_ = al
	G = m.G0
	p = 16
	c = G - p
	m.G0 = c
	g = l1 + p
	*(*int32)(unsafe.Add(b, _consts[83])) = g
	if l5 != 1 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		goto b
	}
	I = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(I)
	m.StepsLeft = a - 1
	h = Fn5023(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(K)
	m.StepsLeft = a - 1
	Fn89(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(b, _consts[85])) = q
	r = 13596072
	m.StepsLeft = a - 1
	N = Fn4536(m, r, 8878387, 3)
	b = m.M
	a = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(b, _consts[86])) = uint8(base.B2i32(N != s))
	t = 4
	m.StepsLeft = a - 1
	O = Fn4536(m, r, 8767471, t)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, _consts[87])) = uint8(base.B2i32(O != s))
	m.StepsLeft = a - 1
	Fn4539(m, 13711252, t, 11238, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4539(m, 13711208, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4539(m, 13710932, 4, 11238, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4539(m, 13710980, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 257
	*(*uint16)(unsafe.Add(b, _consts[88])) = uint16(T)
	i = h
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = c + 10
	f = c + 12
	if i != 0 {
		k = i
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		k = v
		goto d
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(D)
	*(*uint8)(unsafe.Add(b, _consts[89])) = uint8(D)
	m.StepsLeft = a - 1
	Fn4598(m, 13711252)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4598(m, 13711208)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 44
	base.MemoryCopy(m, int32(13711252), int32(13710932), E)
	base.MemoryCopy(m, int32(13711208), int32(13710980), E)
	F = 8
	*(*int32)(unsafe.Add(b, _consts[90])) = F
	*(*int32)(unsafe.Add(b, _consts[91])) = F
	m.StepsLeft = a - 1
	Fn4602(m, 13689696)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.MemoryFill(m, int32(13689696), int32(0), int32(44))
	m.StepsLeft = a - 1
	Fn4966(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	U = Fn18592(m, k, u)
	b = m.M
	a = m.StepsLeft
	e = U + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn18580(m, e, u)
	b = m.M
	a = m.StepsLeft
	l = W + e
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	d = e
	goto c
g:
	w = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	d = w
	goto c
h:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Y)
	*(*int32)(unsafe.Add(b, uint32(f))) = l + 1
	d = e
	goto c
f:
	x = 58
	m.StepsLeft = a - 1
	y = Fn18577(m, d, x)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if Z == x {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aa = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	z = aa
l:
	o = 0
	m.StepsLeft = a - 1
	ab = Fn17517(m, d, z, o, o, c+4, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(B)+232)) = j
	ak = *(*int32)(unsafe.Add(b, uint32(B)+180))
	m.StepsLeft = a - 1
	al = Fn3155(m, ak, 3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	an = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(an)+180)) = C
	i = C
	j = j + 1
	goto e
i:
	n = y
	goto j
k:
	z = n - d
	goto l
m:
	ad = 0
	*(*uint16)(unsafe.Add(b, _consts[88])) = uint16(ad)
	m.StepsLeft = a - 1
	Fn4966(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4598(m, 13710932)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 8
	m.StepsLeft = a - 1
	Fn4598(m, 13710980)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 8
	m.StepsLeft = a - 1
	Fn4598(m, 13711252)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4598(m, 13711208)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4602(m, 13689696)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	base.MemoryFill(m, int32(13689696), A, int32(44))
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(A)
	goto b
}
func Fn17540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, z, o, k, A, p, q, r, B, d, s, c, C, e, D int32
	var E, F, G, H, I, J, t, K, L, N, O, u, P, l, Q, v int32
	var R, S, f, T, w, U, V, x, n, W, X, Y, Z, aa, ab, y int32
	var ac, ad, ae, af, j, g int32
	h = -1
	if 49 < uint32(l2) {
		goto d
	}
	switch l3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32(r-46) < 2)|base.B2i32(r == 0) != 0 {
		g = h
		goto c
	}
f:
	B = m.G0
	d = B - 144
	m.G0 = d
	s = l1 - l0 + l2
	m.StepsLeft = a - 1
	c = Fn5024(m, l0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn1426(m, c, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	t = 0
	m.StepsLeft = a - 1
	K = Fn3192(m, c, t, d, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn18585(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn18573(m, c, 47, P+1)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto o
	}
p:
	v = 0
	m.StepsLeft = a - 1
	R = Fn3192(m, c, v, d, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	y = 1
	j = int32(uint32(ab)>>14)&y - y
e:
	m.G0 = d + 144
	g = j
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return -1
j:
	m.StepsLeft = a - 1
	k = Fn18593(m, l1, 8541662)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	if A == 47 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if base.B2i32(uint32(p-46) < 2)|base.B2i32(p == 0) != 0 {
		g = h
		goto c
	}
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32(q-46) < 2 {
		goto d
	}
	if q != 0 {
		goto f
	}
	g = h
	goto c
k:
	m.StepsLeft = a - 1
	i = Fn18593(m, l1, 8541662)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	if l1 != i {
		goto r
	}
s:
	if uint32(l1+l2-i) < 5 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+5)))
	if base.B2i32(uint32(o-46) < 2)|base.B2i32(o == 0) != 0 {
		goto f
	}
	g = h
	goto c
r:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if z == 47 {
		g = h
		goto c
	}
	goto s
h:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	goto e
i:
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn18585(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn4536(m, 13710932, e, E)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if G == 1 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
t:
	m.StepsLeft = a - 1
	H = Fn18585(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn4536(m, 13711252, e, H)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto i
	}
	goto u
n:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if O&64 != 0 {
		j = -1
		goto e
	}
	if l4 == 1 {
		goto v
	}
	u = 0
w:
	j = u
	goto e
v:
	u = -1
	goto w
b:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = -1
	goto e
o:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Q)
	goto p
x:
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1426(m, c, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn18593(m, f, c)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	V = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn18573(m, f, 47, V+1)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto x
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(n)
	m.StepsLeft = a - 1
	W = Fn3192(m, f, n, d, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if Z&64 == 0 {
		goto b
	}
	goto h
y:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(s+w))) = uint8(U)
	goto z
}
func Fn17988(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, F, ag, ah, h, ai, aj, ak, al, G, am, an, ao, ap int32
	var aq, ar, as, i, at, j, au, av, aw, ax, ay, az, e, d, v, w int32
	var aA, l, k, aB, x, y, H, I, f, n, aC, aD, J, g, o, aE int32
	var aF, aG, K, aH, L, aI, N, O, p, aJ, aK, z, P, aL, aM, A int32
	var B, aN, Q, C, R, q, r, aO, S, aP, aQ, T, D, U, E, V int32
	var s, t, aR, aS, W, aT, u, aU, aV, X, aW, Y, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4 int32
	var a5, Z, a6, a7 float64
	var aa, ab, ac, ad, a8, a9 int64
	_, _, _, _ = ai, aL, a0, a2
	ae = m.G0
	c = ae - 16
	m.G0 = c
	if l1 == 0 {
		goto n
	}
o:
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn17939(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != -1 {
		goto p
	}
q:
	ar = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(ar)
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F < ag {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[93]))
	if base.F64_gt(a5, float64(0)) != 0 {
		goto r
	}
	G = F
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G + am
	goto o
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if c != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = base.F64_add(base.F64_div(base.F64_convert_i64_s(a8), float64(1e+06)), base.F64_convert_i64_s(a9))
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_lt(Z, a6) != 0 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(Z, a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = al
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn18408(m, 0, 1000, h+8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = 1000000000
	ad = base.I64_div_u_s(ab, ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	aj = base.I32_div_u_s(base.I32_wrap_i64(ab-ad*ac), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(aj)
	goto u
v:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if as != 10 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if at != 7 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(au) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn4568(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay - 1
i:
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	e = *(*int32)(unsafe.Add(a, uint32(az)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v <= 47 {
		goto w
	}
x:
	l = d + 16
	k = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = base.B2i32(aB == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(l+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		g = k
		goto a
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		g = k
		goto a
	}
	f = y - 48
	n = x + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if w == n {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	J = (aD - 48) & 255
	if 9 < uint32(J) {
		g = k
		goto a
	}
	f = f*10 + J
	n = n + 1
	goto y
b:
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	if aq == 2 {
		goto v
	}
	goto q
e:
	m.StepsLeft = b - 1
	a2 = Fn17944(m, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(a4)
	goto d
j:
	t = 0
	if s == t {
		u = t
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aR != 7 {
		u = t
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	W = Fn4536(m, aS, 8749601, 13)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		u = t
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	u = base.B2i32(aT == 3)
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aV = aU | u
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aV)
	X = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aW != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a0 = Fn4572(m, aY, aZ, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto C
	}
	A = P
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B+(aN|A)<<2)))
	if Q == -1 {
		goto k
	}
	C = Q + B
	R = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if R == d {
		E = C
		goto l
	}
	q = C
	r = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aO != A) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != aP {
		goto m
	}
	m.StepsLeft = b - 1
	aQ = Fn18572(m, r+16, d+16, S)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = q
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if T == -1 {
		goto k
	}
	D = T + B
	U = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if U != d {
		q = D
		r = U
		goto E
	}
	E = D
l:
	V = E
F:
	s = V
	goto j
w:
	if v != 45 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aA-58)&255) < 246 {
		goto c
	}
	goto x
G:
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aE&4 != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = L + (aI|o)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	p = O + L
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aJ {
		goto J
	}
K:
	N = p + 12
	goto I
a:
	goto G
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aC == 45 {
		goto L
	}
	if f < 0 {
		g = k
		goto a
	}
M:
	g = 1
	goto a
L:
	if f-1 < 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto M
N:
	s = z
	goto j
h:
	goto N
g:
	z = 0
	goto h
H:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aF) <= uint32(o) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aG + o<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aH != 0 {
		z = K
		goto h
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aK == 0 {
		z = p
		goto h
	}
	goto K
C:
	m.StepsLeft = b - 1
	aL = Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aM
	goto D
k:
	V = 0
	goto F
A:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	goto B
}
func Fn18030(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, D, E, F, G, H, p, i, q, r, j, I, s, J int32
	var t, K, g, L, u, N, v, w, x, k, O, y, P, h, Q, R int32
	var l, S, f, T, n, U, V, W, X, z, Y, Z, aa, ab, ac, A int32
	var ad, ae, B, af, o, ag, ah, ai, C, aj, ak int32
	_ = W
	e = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -20
	m.StepsLeft = b - 1
	E = Fn710(m, D, 8943572, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = p - 72
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8719806, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if J == 3 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn18009(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = O + 1
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn5419(m, P, d+-28)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto m
	}
	l = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	f = Fn5462(m, g, 0, l, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if U == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	z = Fn5502(m, g, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ab = Fn5425(m, f, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = ab
q:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ad|ae == 0 {
		o = e
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if B == 0 {
		o = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = af
e:
	m.StepsLeft = b - 1
	Fn18018(m, i, f, l1, 0, l, o, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		s = r
		goto j
	}
	goto i
k:
	t = 0
	m.StepsLeft = b - 1
	Fn18325(m, t, 2, 8492371, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	u = 0
	m.StepsLeft = b - 1
	Fn18325(m, u, 2, 8686819, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	l = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	W = Fn5425(m, f, n, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
p:
	A = z
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn18339(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aN, c, w, aO, g, V, aP, aQ, p, W, x, J, aR, y, X, Y int32
	var aS, Z, aa, ab, aT, aU, z, aV, h, ac, aW, aX, q, ad, A, K int32
	var aY, B, ae, af, aZ, ag, ah, ai, a0, a1, C, a2, i, aj, a3, a4 int32
	var r, ak, D, L, a5, E, al, am, a6, an, a7, a8, a9, s, ba, ao int32
	var ap, bb, l, t, bc, d, bd, N, be, aq, ar, j, u, as, at, n int32
	var F, O, au, bf, av, aw, ax, P, G, bg, bh, bi, e, Q, bj, R int32
	var bk, ay, az, k, v, aA, aB, o, H, S, aC, bl, aD, aE, aF, T int32
	var I, bm, bn, bo, f, U, bp, bq, br, bs, bt, aG, aH, bu, bv, aI int32
	var aJ, bw, bx, by, bz int32
	var aK, bA, bB, aL, bC, bD, bE, aM int64
	_, _, _ = ba, bu, bw
	aN = m.G0
	c = aN - 4288
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	case 5:
		goto w
	}
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return
w:
	a9 = m.G0
	s = a9 - 16
	m.G0 = s
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 0
	aK = 1000000000
	m.StepsLeft = a - 1
	ba = Fn18408(m, 0, aK, s+8)
	b = m.M
	a = m.StepsLeft
	bA = *(*int64)(unsafe.Add(b, uint32(s)+8))
	bB = base.I64_div_u_s(bA, aK)
	if c+4232 != 0 {
		goto x
	}
y:
	m.G0 = s + 16
	ao = c + 4240
	aL = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[97])))
	if 18310926899920143615 <= uint64(aL-67908586878892801) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, _consts[2])) = 61
	l = 0
B:
	t = c + 4176
	bc = m.G0
	d = bc - 32
	m.G0 = d
	bd = *(*int32)(unsafe.Add(b, uint32(l)+24))
	N = bd + 131072
	if N == 14 {
		goto C
	}
	ar = 65535
	j = N & ar
	u = N >> 16
	if base.B2i32(j != ar)|base.B2i32(5 < u) == 0 {
		goto D
	}
	n = 8993003
	switch u - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		e = n
	case 3:
		goto G
	case 4:
		goto H
	}
b:
	Q = e
m:
	bj = *(*int32)(unsafe.Add(b, uint32(l)+16))
	R = bj + 131086
	if R == 14 {
		goto I
	}
	az = 65535
	k = R & az
	v = R >> 16
	if base.B2i32(k != az)|base.B2i32(5 < v) == 0 {
		goto J
	}
	o = 8993003
	switch v - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		f = o
	case 3:
		goto M
	case 4:
		goto N
	}
c:
	U = f
n:
	bD = *(*int64)(unsafe.Add(b, uint32(l)+8))
	bE = *(*int64)(unsafe.Add(b, uint32(l)))
	bp = *(*int32)(unsafe.Add(b, uint32(l)+20))
	*(*int32)(unsafe.Add(b, uint32(d+24))) = bp + 1900
	aM = 32
	*(*int64)(unsafe.Add(b, uint32(d+16))) = base.I64_rotl(bE, aM)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = base.I64_rotl(bD, aM)
	m.StepsLeft = a - 1
	bq = Fn18554(m, t, 26, 8974608, d)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 26 <= bq {
		goto O
	}
	m.G0 = d + 32
	if t != 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(b, _consts[98]))
	if aI != 0 {
		goto Q
	}
	aJ = 8903239
R:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aJ
	m.StepsLeft = a - 1
	bw = Fn885(m, c+80, 4096, 8988980, c+48)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
S:
	by = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn18546(m, c+80, by)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = a - 1
	C = Fn5023(m, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if C == 0 {
		goto T
	}
	i = C
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj != 58 {
		goto V
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if a3 != 47 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	if a4 != 47 {
		goto e
	}
	r = i + 3
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ak == 0 {
		goto f
	}
	if ak == 64 {
		goto X
	}
	r = r + 1
	goto W
u:
	m.StepsLeft = a - 1
	z = Fn5023(m, l1)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if z == 0 {
		goto Y
	}
	h = z
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac != 58 {
		goto aa
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if aW != 47 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	if aX != 47 {
		goto g
	}
	q = h + 3
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ad == 0 {
		goto h
	}
	if ad == 64 {
		goto ac
	}
	q = q + 1
	goto ab
t:
	m.StepsLeft = a - 1
	w = Fn5023(m, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if w == 0 {
		goto ad
	}
	g = w
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if V != 58 {
		goto af
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if aP != 47 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if aQ != 47 {
		goto i
	}
	p = g + 3
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W == 0 {
		goto j
	}
	if W == 64 {
		goto ah
	}
	p = p + 1
	goto ag
a:
	m.StepsLeft = a
	return
o:
	*(*int32)(unsafe.Add(b, uint32(c))) = Z
	aa = *(*int32)(unsafe.Add(b, _consts[100]))
	if aa != 0 {
		goto ai
	}
	ab = 8993003
aj:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ab
	m.StepsLeft = a - 1
	Fn18325(m, 8687144, 2, 8923408, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, w)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
ad:
	Z = 8993003
	goto o
i:
	g = g + 1
	goto ae
j:
	Z = w
	goto o
af:
	if V == 0 {
		goto j
	}
	goto i
ah:
	x = 3
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = g + x
	if base.B2i32(uint32(J) < uint32(p))&base.B2i32(uint32(x-3) <= 2) != 0 {
		goto al
	}
	y = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = y + J
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(y+p))))
	if Y != 0 {
		goto an
	}
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(aS)
	goto j
al:
	aR = 46
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(aR)
	x = x + 1
	goto ak
an:
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(Y)
	y = y + 1
	goto am
ai:
	ab = aa
	goto aj
p:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ag
	ah = *(*int32)(unsafe.Add(b, _consts[100]))
	if ah != 0 {
		goto ao
	}
	ai = 8993003
ap:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = ai
	m.StepsLeft = a - 1
	Fn4505(m, 0, 8923462, c+16)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, z)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto d
Y:
	ag = 8993003
	goto p
g:
	h = h + 1
	goto Z
h:
	ag = z
	goto p
aa:
	if ac == 0 {
		goto h
	}
	goto g
ac:
	A = 3
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = h + A
	if base.B2i32(uint32(K) < uint32(q))&base.B2i32(uint32(A-3) <= 2) != 0 {
		goto ar
	}
	B = 0
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = B + K
	af = int32(*(*uint8)(unsafe.Add(b, uint32(B+q))))
	if af != 0 {
		goto at
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aZ)
	goto h
ar:
	aY = 46
	*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(aY)
	A = A + 1
	goto aq
at:
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(af)
	B = B + 1
	goto as
ao:
	ai = ah
	goto ap
q:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = an
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8623480, c+32)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, C)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
T:
	an = 8993003
	goto q
e:
	i = i + 1
	goto U
f:
	an = C
	goto q
V:
	if aj == 0 {
		goto f
	}
	goto e
X:
	D = 3
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = i + D
	if base.B2i32(uint32(L) < uint32(r))&base.B2i32(uint32(D-3) <= 2) != 0 {
		goto av
	}
	E = 0
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = E + L
	am = int32(*(*uint8)(unsafe.Add(b, uint32(E+r))))
	if am != 0 {
		goto ax
	}
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(al))) = uint8(a6)
	goto f
av:
	a5 = 46
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a5)
	D = D + 1
	goto au
ax:
	*(*uint8)(unsafe.Add(b, uint32(al))) = uint8(am)
	E = E + 1
	goto aw
x:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[97]))) = bB
	goto y
z:
	ap = 0
	m.StepsLeft = a - 1
	Fn18459(m, c+4272, c+4276, ap, c+4280)
	b = m.M
	a = m.StepsLeft
	bC = int64(*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[101]))))
	m.StepsLeft = a - 1
	bb = Fn18458(m, aL+bC, ao)
	b = m.M
	a = m.StepsLeft
	if ap <= bb {
		l = ao
		goto B
	}
	goto A
C:
	be = *(*int32)(unsafe.Add(b, _consts[102]))
	if be != 0 {
		goto ay
	}
	aq = 8814221
az:
	Q = aq
	goto m
ay:
	aq = 8858368
	goto az
D:
	as = *(*int32)(unsafe.Add(b, uint32(u<<2)+uint32(_consts[102])))
	if as != 0 {
		goto aA
	}
	at = 8830633
aB:
	Q = at
	goto m
aA:
	at = as + 8
	goto aB
r:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bg == 0 {
		e = G
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(u<<2)+uint32(_consts[102])))
	m.StepsLeft = a - 1
	bi = Fn18481(m, G, bh)
	b = m.M
	a = m.StepsLeft
	e = bi
	goto b
k:
	if j != 0 {
		goto aC
	}
	P = F
aD:
	if u == 1 {
		e = P
		goto b
	}
	G = P
	goto r
H:
	if 3 < uint32(j) {
		e = n
		goto b
	}
	F = 12445232
	goto k
G:
	if j == 0 {
		G = n
		goto r
	}
	e = n
	goto b
F:
	if 49 < uint32(j) {
		e = n
		goto b
	}
	F = 12444912
	goto k
E:
	if 1 < uint32(j) {
		e = n
		goto b
	}
	F = 12444894
	goto k
aC:
	O = F
	au = j
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bf = Fn18585(m, O)
	b = m.M
	a = m.StepsLeft
	av = 1
	aw = bf + O + av
	ax = au - av
	if ax != 0 {
		O = aw
		au = ax
		goto aE
	}
	P = aw
	goto aD
I:
	bk = *(*int32)(unsafe.Add(b, _consts[102]))
	if bk != 0 {
		goto aF
	}
	ay = 8814221
aG:
	U = ay
	goto n
aF:
	ay = 8858368
	goto aG
J:
	aA = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[102])))
	if aA != 0 {
		goto aH
	}
	aB = 8830633
aI:
	U = aB
	goto n
aH:
	aB = aA + 8
	goto aI
s:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bm == 0 {
		f = I
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[102])))
	m.StepsLeft = a - 1
	bo = Fn18481(m, I, bn)
	b = m.M
	a = m.StepsLeft
	f = bo
	goto c
l:
	if k != 0 {
		goto aJ
	}
	T = H
aK:
	if v == 1 {
		f = T
		goto c
	}
	I = T
	goto s
N:
	if 3 < uint32(k) {
		f = o
		goto c
	}
	H = 12445232
	goto l
M:
	if k == 0 {
		I = o
		goto s
	}
	f = o
	goto c
L:
	if 49 < uint32(k) {
		f = o
		goto c
	}
	H = 12444912
	goto l
K:
	if 1 < uint32(k) {
		f = o
		goto c
	}
	H = 12444894
	goto l
aJ:
	S = H
	aC = k
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bl = Fn18585(m, S)
	b = m.M
	a = m.StepsLeft
	aD = 1
	aE = bl + S + aD
	aF = aC - aD
	if aF != 0 {
		S = aE
		aC = aF
		goto aL
	}
	T = aE
	goto aK
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = a - 1
	bs = Fn18585(m, t)
	b = m.M
	a = m.StepsLeft
	bt = 0
	*(*uint8)(unsafe.Add(b, uint32(bs+t-1))) = uint8(bt)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = t
	aG = *(*int32)(unsafe.Add(b, _consts[98]))
	if aG != 0 {
		goto aM
	}
	aH = 8903239
aN:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aH
	m.StepsLeft = a - 1
	bu = Fn885(m, c+80, 4096, 8988959, c - -64)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto S
aM:
	aH = aG
	goto aN
Q:
	aJ = aI
	goto R
}
func Fn18816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, c, g, u, n, v, k, w, f, i, l, o, p int32
	var x, y, z, A, B, h, d, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, q, r, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	_ = F
	e = 0
	s = m.G0
	j = s - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	t = m.G0
	c = t - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	if l0 == e {
		h = e
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		h = e
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n < 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(v+n<<2-8)))
	if k == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	i = g
	l = base.B2i32(w == 0)
c:
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	if l == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 8951377, c - -64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = f
	d = i
b:
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, D, 8950379, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn5073(m, c+92, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H != 0 {
		goto j
	}
k:
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5519(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 8951377, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, X, 8992977, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5519(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.G0 = j + 16
	m.StepsLeft = b
	return
f:
	f = g
	i = e
	l = e
	goto c
g:
	f = g
	i = e
	l = 1
	goto c
h:
	h = 0
	d = g
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 8951337, c+80)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = f
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, J, 8515931, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 8951337, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
