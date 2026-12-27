//go:build !arm64 && !amd64

package p57

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p51"
	"math"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, e, k, I, J, aj, g, ak, al, r, s, am, t, an, l int32
	var u, v, ao, K, w, L, N, ap, aq, n, x, ar, f, y, as, h int32
	var at, au, O, j, c, av, P, Q, R, aw, ax, z, A, ay, S, B int32
	var T, o, p, az, U, aA, aB, V, C, W, D, E, aC, aD, X, aE int32
	var Y, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, Z, aO, aP, aQ, aa int32
	var aR, ab, aS, ac, aT, q, aU, aV, i, ad, F, aW, aX, G, ae, af int32
	var ag, aY, aZ, ah, a0 int32
	_, _, _ = at, aw, aJ
	H = 0
	ai = m.G0
	e = ai - 32
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto k
	}
l:
	J = k
m:
	aj = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	g = Fn4513(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = k
	s = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn4984(m, s)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = k
	u = t
	v = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto q
	}
	K = k + 88
	w = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < w {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4936(m, t)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = aV
	ad = 0
	F = aU
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aW&4 != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = aX
	ae = i + 24
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if base.B2i32(af == 12)|base.B2i32(af == 0) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ag = Fn4544(m, g, G, i)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if aZ == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
e:
	i = ae
	ad = G
	F = F - 1
	goto t
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		J = I
		goto m
	}
	goto l
a:
	m.StepsLeft = b
	return 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = am
	s = s + 4
	goto n
w:
	m.StepsLeft = b
	return g
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	l = ao
	u = u + 4
	v = v + 1
	goto p
s:
	L = w - 1
	N = *(*int32)(unsafe.Add(a, uint32(t+L<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(N)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+104))
	n = aq
	x = ap * 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		w = L
		goto r
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ar == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y&16 != 0 {
		goto b
	}
	if y&512 != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&2 == 0 {
		d = h
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn4773(m, h, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	j = Fn17670(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4984(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	P = c + 16
	if j != 0 {
		goto A
	}
B:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == Q {
		goto C
	}
	z = R
D:
	A = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A+(ay|z)<<2)))
	if S == -1 {
		goto f
	}
	B = S + A
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T == c {
		D = B
		goto g
	}
	o = B
	p = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(az != z) != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aA {
		goto h
	}
	m.StepsLeft = b - 1
	aB = Fn17657(m, p+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		D = o
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == -1 {
		goto f
	}
	C = V + A
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W != c {
		o = C
		p = W
		goto E
	}
	D = C
g:
	E = D
F:
	if E == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if aD&1 == 0 {
		goto i
	}
	d = c
c:
	if l1 != 0 {
		goto G
	}
H:
	if l2 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	m.StepsLeft = b - 1
	aJ = Fn4542(m, g, d, e+16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == aQ {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa&64 != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ac = 24
	n = n + ac
	x = x - ac
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if as == 0 {
		goto b
	}
	goto z
A:
	base.MemoryCopy(m, P, O, j)
	goto B
i:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		d = h
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		d = h
		goto c
	}
	if X&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = h
	goto c
C:
	m.StepsLeft = b - 1
	aw = Fn4490(m, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = ax
	goto D
f:
	E = 0
	goto F
L:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	d = h
	goto c
G:
	m.StepsLeft = b - 1
	aG = Fn4399(m, l0, d, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto j
	}
	goto H
M:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL)+8)))
	if aM == 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Z = Fn4547(m, g, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = l0 + aP
	goto j
I:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aI == 0 {
		goto M
	}
	goto J
N:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN | 32
	goto O
K:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	m.G0 = e + 32
	goto w
u:
	G = ad
	ae = i + 16
	goto v
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, q, J, x, y, aw, ax, r, ay, az, aA, e, aB, aC, h, aD int32
	var aE, aF, aG, aH, aI, K, aJ, L, aK, aL, c, aM, N, aN, aO, aP int32
	var aQ, i, O, P, aR, z, aS, aT, Q, s, aU, aV, j, R, S, aW int32
	var A, aX, aY, T, f, aZ, k, t, a0, l, U, V, a1, B, a2, a3 int32
	var W, a4, a5, a6, a7, a8, d, a9, g, ba, bb, n, X, Y, bc, C int32
	var bd, be, Z, aa, bf, bg int32
	var u, bh, bi, ab, D, ac, E, F, ad, v, bj, bk, bl, bm, bn, o int64
	var bo, bp, G, bq, H, ae, br, bs, bt, af, I, bu, ag, bv, bw, bx int64
	var by, bz, bA, bB, p, bC, bD, bE, bF, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, w, bG, bH int64
	_, _, _, _, _ = aF, aT, aY, a3, be
	av = m.G0
	q = av - 16
	m.G0 = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J - 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r-8))))
	if ay == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aB == 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	L = 0
	m.StepsLeft = b - 1
	Fn17415(m, L, 2, 8562889, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return
g:
	aw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn1138(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn1138(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
l:
	aL = *(*int32)(unsafe.Add(a, uint32(r-12)))
	if aL == 2 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn980(m, y)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, d+72, int32(0), int32(104))
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto n
	}
	ai = 0 - ah
o:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto p
	}
	ak = 0 - aj
q:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if g != 0 {
		goto r
	}
	am = 0 - al
s:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if g != 0 {
		goto t
	}
	ao = 0 - an
u:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if g != 0 {
		goto v
	}
	aq = 0 - ap
w:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if g != 0 {
		goto x
	}
	as = 0 - ar
y:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	if g != 0 {
		goto z
	}
	au = 0 - at
A:
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = au
	m.StepsLeft = b - 1
	Fn975(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = m.G0
	n = bb - 16
	m.G0 = n
	w = *(*int64)(unsafe.Add(a, uint32(d)+176))
	X = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch bc - 1 {
	case 0, 1:
		goto B
	case 2:
		goto C
	default:
	}
	m.StepsLeft = b - 1
	Fn957(m, d, w)
	a = m.M
	b = m.StepsLeft
c:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	aa = d
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn978(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aC == 0 {
		goto l
	}
	goto j
k:
	m.StepsLeft = b - 1
	h = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 16
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aF = Fn528(m, aE, 0, 8562883, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	c = Fn980(m, y)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aN == N {
		goto E
	}
F:
	base.MemoryCopy(m, c+72, e, int32(104))
	m.StepsLeft = b - 1
	Fn975(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	u = *(*int64)(unsafe.Add(a, uint32(c)+176))
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aR - 1 {
	case 0, 1:
		goto G
	case 2:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	Fn957(m, c, u)
	a = m.M
	b = m.StepsLeft
d:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	m.G0 = i + 16
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if a6 == 3 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	aa = c
	goto D
L:
	s = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto M
	}
	D = 0 - ab
N:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto O
	}
	E = 0 - ac
P:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto Q
	}
	ad = 0 - F
R:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ad
	if base.B2i32(D|(F|E) == 0) == 0 {
		goto S
	}
T:
	if s != 0 {
		goto U
	}
	v = 1
V:
	bj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if bj == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	f = Fn983(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = f + 48
	t = f + 40
	G = *(*int64)(unsafe.Add(a, uint32(k)))
	if G < 0 {
		goto X
	}
	I = G
Y:
	if 1000000 <= uint64(I) {
		goto Z
	}
aa:
	by = *(*int64)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int64)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+176))
	p = bB - v*(bz*60+by*3600+bA)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch a1 - 1 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	m.StepsLeft = b - 1
	Fn957(m, c, p)
	a = m.M
	b = m.StepsLeft
e:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	m.G0 = l + 16
	bE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bE - bF*v
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn975(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn982(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
ad:
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	goto I
E:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aO == 0 {
		goto L
	}
	goto F
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aT = Fn954(m, u, aS, i+12, z, z)
	a = m.M
	b = m.StepsLeft
	bh = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn957(m, c, bh+bi)
	a = m.M
	b = m.StepsLeft
	goto d
G:
	m.StepsLeft = b - 1
	Fn957(m, c, base.I64_extend_i32_s(O*3600)+(u+base.I64_extend_i32_s(P)))
	a = m.M
	b = m.StepsLeft
	goto d
M:
	D = ab
	goto N
O:
	E = ac
	goto P
Q:
	ad = F
	goto R
S:
	m.StepsLeft = b - 1
	Fn975(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto T
U:
	v = -1
	goto V
W:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+176))
	o = bn - v*(bl*60+bk*3600+bm)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	aV = m.G0
	j = aV - 16
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aW - 1 {
	case 0, 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = b - 1
	Fn957(m, c, o)
	a = m.M
	b = m.StepsLeft
f:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	m.G0 = j + 16
	goto ad
af:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	aX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aY = Fn954(m, o, aX, j+12, A, A)
	a = m.M
	b = m.StepsLeft
	bo = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bp = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn957(m, c, bo+bp)
	a = m.M
	b = m.StepsLeft
	goto f
ae:
	m.StepsLeft = b - 1
	Fn957(m, c, base.I64_extend_i32_s(R*3600)+(o+base.I64_extend_i32_s(S)))
	a = m.M
	b = m.StepsLeft
	goto f
X:
	bq = *(*int64)(unsafe.Add(a, uint32(t)))
	H = -1
	ae = 1000000
	br = base.I64_div_u_s(G^H, ae)
	*(*int64)(unsafe.Add(a, uint32(t))) = bq + (br ^ H)
	bs = *(*int64)(unsafe.Add(a, uint32(k)))
	bt = base.I64_rem_s(bs^H, ae)
	af = 999999 - bt
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	I = af
	goto Y
Z:
	bu = *(*int64)(unsafe.Add(a, uint32(t)))
	ag = 1000000
	bv = base.I64_div_u_s(I, ag)
	*(*int64)(unsafe.Add(a, uint32(t))) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)))
	bx = base.I64_rem_s(bw, ag)
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
	goto aa
ac:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	a3 = Fn954(m, p, a2, l+12, B, B)
	a = m.M
	b = m.StepsLeft
	bC = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bD = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn957(m, c, bC+bD)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	m.StepsLeft = b - 1
	Fn957(m, c, base.I64_extend_i32_s(U*3600)+(p+base.I64_extend_i32_s(V)))
	a = m.M
	b = m.StepsLeft
	goto e
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn961(m, c, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
n:
	ai = ah
	goto o
p:
	ak = aj
	goto q
r:
	am = al
	goto s
t:
	ao = an
	goto u
v:
	aq = ap
	goto w
x:
	as = ar
	goto y
z:
	au = at
	goto A
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	bd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	be = Fn954(m, w, bd, n+12, C, C)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn957(m, d, bG+bH)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	Fn957(m, d, base.I64_extend_i32_s(X*3600)+(w+base.I64_extend_i32_s(Y)))
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn1510(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, aT, c, aU, R, aV, y, aW, aX, S, T, aY, U, z, aZ, a0 int32
	var V, a1, a2, A, a3, a4, W, a5, a6, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, a7, ag, a8, a9, ba, q, bb, d, ah, bc, f, ai, bd, be int32
	var bf, r, aj, ak, B, al, am, an, ao, C, s, ap, aq, ar, D, t int32
	var as, at, E, au, av, u, bg, aw, g, ax, h, bh, bi, bj, bk, v int32
	var bl, bm, w, ay, az, aA, F, aB, bn, i, j, bo, bp, aC, k, bq int32
	var aD int32
	var br, aE, n, e, aF, aG, o, aH float64
	var p, G, l, aI, aJ, aK, aL, H, aM, aN, aO, I, J, K, aP, aQ int64
	var L, N, x, O, aR, P, aS int64
	Q = 0
	aT = m.G0
	c = aT - 32
	m.G0 = c
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aU != 3 {
		goto i
	}
	y = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aW == 6 {
		goto j
	}
	S = 1
	m.StepsLeft = a - 1
	T = Fn690(m, y, S)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if T != 0 {
		U = T
		goto e
	}
	Z = y
	aa = S
	ab = 4
k:
	ac = ab
	ad = Z
	ae = aa
	af = 9
l:
	m.StepsLeft = a - 1
	Fn673(m, af, ae, 0, ac, ad)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(ag-37) <= 4294967260 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(a9-37) <= 4294967260 {
		goto n
	}
	q = c + 16
	m.StepsLeft = a - 1
	Fn1502(m, U, ag, q)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ah = 0
	bc = m.G0
	f = bc - 1104
	m.G0 = f
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(q)+8)))
	if ai != 4 {
		goto o
	}
	if 4294967260 < uint32(d-37) {
		goto p
	}
q:
	be = *(*int32)(unsafe.Add(b, _consts[1]))
	k = be
d:
	m.G0 = f + 1104
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	bq = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if bq&64 != 0 {
		goto r
	}
	aD = 262
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aD
	goto b
i:
	R = 3
	m.StepsLeft = a - 1
	Fn672(m, R, R)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		ac = 0
		ad = Q
		ae = Q
		af = 1
		goto l
	}
a:
	m.StepsLeft = a
	return
e:
	z = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aZ == 4 {
		goto t
	}
	V = 2
	m.StepsLeft = a - 1
	a1 = Fn697(m, z, c+12, V)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		X = z
		Y = V
		goto u
	}
v:
	A = l0 + 80
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if a3 == 4 {
		goto w
	}
	W = 3
	m.StepsLeft = a - 1
	a5 = Fn697(m, A, c+8, W)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto f
	}
	X = A
	Y = W
u:
	Z = X
	aa = Y
	ab = 0
	goto k
j:
	aX = *(*int32)(unsafe.Add(b, uint32(y)))
	U = aX
	goto e
t:
	a0 = *(*int32)(unsafe.Add(b, uint32(z)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a0
	goto v
w:
	a4 = *(*int32)(unsafe.Add(b, uint32(A)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = a4
	goto f
m:
	m.StepsLeft = a - 1
	Fn680(m, 2, 8904109, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn680(m, 3, 8904109, 0)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
p:
	bj = *(*int32)(unsafe.Add(b, uint32(q)))
	bk = m.G0
	v = bk - 48
	m.G0 = v
	if uint32(d-37) <= 4294967260 {
		goto x
	}
	bm = 0
	*(*uint8)(unsafe.Add(b, uint32(v)+32)) = uint8(bm)
	w = bj
	ay = ah
	az = v + 32
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	F = az - aA
	aB = base.I32_div_u_s(w, d)
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(w-aB*d)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(bn)
	i = ay + aA
	if uint32(d) <= uint32(w) {
		w = aB
		ay = i
		az = F
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn4984(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	if i != 0 {
		goto z
	}
A:
	bp = 0
	*(*uint8)(unsafe.Add(b, uint32(j+i+16))) = uint8(bp)
	aC = j
B:
	m.G0 = v + 48
	k = aC
	goto d
C:
	bf = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+1092)) = uint8(bf)
	n = base.F64_convert_i32_u(d)
	r = f + 1091
	aj = ah
	e = aE
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = base.I64_reinterpret_f64(n)
	G = p << 1
	if base.B2i32(G == 0)|base.F64_ne(n, n) == 0 {
		goto E
	}
F:
	aF = base.F64_mul(e, n)
	o = base.F64_div(aF, aF)
c:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(bg)
	aw = 1
	g = aj + aw
	ax = r - aw
	if uint32(r) <= uint32(f+16) {
		goto G
	}
	aH = base.F64_div(e, n)
	if base.F64_ge(base.F64_abs(aH), float64(1)) != 0 {
		r = ax
		aj = g
		e = aH
		goto D
	}
G:
	m.StepsLeft = a - 1
	h = Fn4984(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	if g != 0 {
		goto H
	}
I:
	bi = 0
	*(*uint8)(unsafe.Add(b, uint32(h+g+16))) = uint8(bi)
	k = h
	goto d
o:
	if base.B2i32(ai != 5)|base.B2i32(uint32(d-37) < 4294967261) != 0 {
		goto q
	}
	br = *(*float64)(unsafe.Add(b, uint32(q)))
	aE = base.F64_floor(br)
	if base.F64_ne(base.F64_abs(aE), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	m.StepsLeft = a - 1
	Fn4479(m, 8755443, f)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	k = 0
	goto d
J:
	aI = l << 1
	if uint64(aI) <= uint64(G) {
		goto K
	}
	al = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if B == 0 {
		goto L
	}
	s = B
	H = l&4503599627370495 | 4503599627370496
M:
	if al == 0 {
		goto N
	}
	t = al
	I = p&4503599627370495 | 4503599627370496
O:
	if t < s {
		goto P
	}
	L = H
	E = s
Q:
	N = L - I
	if N < 0 {
		x = L
		goto g
	}
	if N != 0 {
		x = N
		goto g
	}
	o = base.F64_mul(e, float64(0))
	goto c
E:
	l = base.I64_reinterpret_f64(e)
	ak = 2047
	B = base.I32_wrap_i64(int64(uint64(l)>>52)) & ak
	if B != ak {
		goto J
	}
	goto F
K:
	if aI == G {
		goto R
	}
	aG = e
S:
	o = aG
	goto c
R:
	aG = base.F64_mul(e, float64(0))
	goto S
L:
	am = 0
	aJ = l << 12
	if 0 <= aJ {
		goto T
	}
	C = am
U:
	s = C
	H = l << (uint(base.I64_extend_i32_u(1-C)) % 64)
	goto M
T:
	aK = aJ
	an = am
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = an - 1
	aL = aK << 1
	if 0 <= aL {
		aK = aL
		an = ao
		goto V
	}
	C = ao
	goto U
N:
	ap = 0
	aM = p << 12
	if 0 <= aM {
		goto W
	}
	D = ap
X:
	t = D
	I = p << (uint(base.I64_extend_i32_u(1-D)) % 64)
	goto O
W:
	aN = aM
	aq = ap
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = aq - 1
	aO = aN << 1
	if 0 <= aO {
		aN = aO
		aq = ar
		goto Y
	}
	D = ar
	goto X
P:
	J = H
	as = s
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J - I
	if K < 0 {
		aP = J
		goto h
	}
	if K != 0 {
		aP = K
		goto h
	}
	o = base.F64_mul(e, float64(0))
	goto c
aa:
	L = aQ
	E = t
	goto Q
h:
	aQ = aP << 1
	at = as - 1
	if t < at {
		J = aQ
		as = at
		goto Z
	}
	goto aa
g:
	if uint64(x) <= 4503599627370495 {
		goto ab
	}
	P = x
	u = E
ac:
	if 0 < u {
		goto ad
	}
	aS = int64(uint64(P) >> (uint(base.I64_extend_i32_u(1-u)) % 64))
ae:
	o = base.F64_reinterpret_i64(l&int64(-9223372036854775807-1) | aS)
	goto c
ab:
	O = x
	au = E
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = au - 1
	aR = O << 1
	if uint64(O) < 2251799813685248 {
		O = aR
		au = av
		goto af
	}
	P = aR
	u = av
	goto ac
ad:
	aS = P - 4503599627370496 | base.I64_extend_i32_u(u)<<52
	goto ae
H:
	base.MemoryCopy(m, h+16, ax+1, g)
	goto I
x:
	bl = *(*int32)(unsafe.Add(b, _consts[1]))
	aC = bl
	goto B
z:
	base.MemoryCopy(m, j+16, F, i)
	goto A
r:
	aD = 6
	goto s
}
func Fn1573(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, ar, j, J, K, as, y, at, au, L, N, av, c, z, aw, O int32
	var P, ax, Q, R, S, T, U, V, ay, W, A, X, Y, B, d, Z int32
	var aa, ab, p, ac, az, aA, C, q, aB, aC, r, s, aD, ad, aE, ae int32
	var aF, af, D, k, ag, t, E, ah, u, ai, aj, ak, f, g, F, v int32
	var al, am, an, w, G, H, aG, I, ao, e, h, l, i, aH, aI, aJ int32
	var n, aK, ap, aL, o, aM, aq int32
	x = 0
	ar = m.G0
	j = ar - 256
	m.G0 = j
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(J-3) <= 4294967293 {
		goto k
	}
	y = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if at == 6 {
		goto l
	}
	L = 1
	m.StepsLeft = a - 1
	N = Fn690(m, y, L)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N == 0 {
		Q = y
		R = L
		goto m
	}
	c = N
n:
	if J == 1 {
		goto e
	}
	z = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aw == 6 {
		goto o
	}
	O = 2
	m.StepsLeft = a - 1
	P = Fn690(m, z, O)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if P != 0 {
		A = P
		goto f
	}
	Q = z
	R = O
m:
	S = 9
	T = Q
	U = R
	V = 4
p:
	m.StepsLeft = a - 1
	Fn673(m, S, U, 0, V, T)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	m.G0 = j + 256
	m.StepsLeft = a
	return
b:
	i = h - e
	if i == l {
		goto r
	}
	if e == h {
		goto s
	}
	m.StepsLeft = a - 1
	n = Fn4984(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	ap = n + 16
	if i != 0 {
		goto t
	}
u:
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(ap+i))) = uint8(aL)
	o = n
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	aM = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if aM&64 != 0 {
		goto v
	}
	aq = 262
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aq
	goto q
g:
	e = I
	h = I
	l = ao
	goto b
h:
	G = c + d + 17
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H == w {
		I = w
		ao = d
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(G-2))))
	if aG == ab {
		G = H
		goto x
	}
	e = w
	h = H
	l = d
	goto b
e:
	D = c + 16
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = D + k
	t = 0
	E = D
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == k {
		goto z
	}
	ah = t + D
	u = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 32 < uint32(u) {
		goto A
	}
	if u&59 == 9 {
		goto i
	}
	ai = u - 10
	if int32(1)<<(uint(ai)%32)&4194311 != 0 {
		goto B
	}
	aj = 0
C:
	if aj != 0 {
		goto i
	}
	if u != 0 {
		f = ah
		goto d
	}
i:
	ak = 1
	t = t + ak
	E = E + ak
	goto y
f:
	X = 16
	Y = A + X
	B = c + X
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Z = B + d
	aa = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if aa == 1 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn1572(m, Y, aa, j)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = d
	q = B
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C != 0 {
		goto F
	}
	r = Z
G:
	s = c + d + 15
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == s+1 {
		ae = r
		goto I
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ad = s - 1
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+j))))
	if aE != 0 {
		s = ad
		goto H
	}
	ae = ad + 2
I:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = r
	h = ae
	l = aF
	goto b
o:
	W = *(*int32)(unsafe.Add(b, uint32(z)))
	if W == 0 {
		goto e
	}
	A = W
	goto f
k:
	K = 1
	m.StepsLeft = a - 1
	Fn672(m, K, 2)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		S = K
		T = x
		U = x
		V = 0
		goto p
	}
a:
	m.StepsLeft = a
	return
l:
	au = *(*int32)(unsafe.Add(b, uint32(y)))
	c = au
	goto n
D:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	p = x
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == d {
		goto K
	}
	ac = B + p
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if az != ab {
		w = ac
		goto h
	}
	p = p + 1
	goto J
K:
	w = Z
	goto h
L:
	af = 1
	C = C - af
	q = q + af
	goto E
F:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(j+aB))))
	if aC != 0 {
		goto L
	}
	r = q
	goto G
M:
	g = ag
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == f {
		I = f
		ao = k
		goto g
	}
	F = g - 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if 32 < uint32(v) {
		e = f
		h = g
		l = k
		goto b
	}
	if v&59 == 9 {
		g = F
		goto j
	}
	al = 0
	am = v - 10
	if int32(1)<<(uint(am)%32)&4194311 != 0 {
		goto N
	}
	an = al
O:
	if base.B2i32(v == al)|an != 0 {
		g = F
		goto j
	}
	e = f
	h = g
	l = k
	goto b
d:
	goto M
z:
	f = ag
	goto d
A:
	f = E
	goto d
B:
	aj = base.B2i32(uint32(ai) <= 22)
	goto C
N:
	an = base.B2i32(uint32(am) <= 22)
	goto O
r:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aH&64 != 0 {
		o = c
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = aI + 1
	o = c
	goto c
s:
	aJ = *(*int32)(unsafe.Add(b, _consts[1]))
	o = aJ
	goto c
t:
	base.MemoryCopy(m, ap, e, i)
	goto u
v:
	aq = 6
	goto w
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, c, I, bs, ai, bt, bu, bv, aH, bw, J, aI, bx, by, K, h int32
	var L, bz, aj, bA, bB, bC, aJ, bD, aK, bE, bF, p, z, bG, aL, bH int32
	var bI, ak, aM, A, e, f, d, q, N, bJ, O, al, P, bK, Q, am int32
	var R, bL, aN, S, an, T, bM, aO, j, k, B, aP, bN, U, ao, bO int32
	var aQ, aR, aS, aT, ap, aU, aq, r, s, V, aV, bP, aW, aX, aY, ar int32
	var aZ, a0, a1, a2, bQ, g, t, i, W, bR, a3, X, as, Y, bS, a4 int32
	var Z, at, aa, bT, au, ab, av, ac, bU, a5, a6, l, n, C, a7, bV int32
	var ad, aw, bW, a8, a9, ba, bb, ax, bc, ay, u, v, ae, bd, bX, be int32
	var bf, w, bY, az, aA, aB, bg, bh, bi, aC, bj, aD, bZ, D, af, ag int32
	var aE, b0, bk, bl, o, E, b1, b2, b3, b4, bm, aF, ah, x, F, b5 int32
	var bn, b6, b7, G, H, b8, bo, b9, y, bp, bq, ca, aG, cb int32
	br = m.G0
	c = br - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bs == 6 {
		K = l1
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	if ai&65280 != 0 {
		goto s
	}
	aH = ai
t:
	if aH&255 == 6 {
		goto u
	}
	J = c + 16
	m.StepsLeft = b - 1
	aI = Fn703(m, J, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aI != 0 {
		K = J
		h = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 4, J)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bp = J
	bq = l2
v:
	m.StepsLeft = b - 1
	Fn4652(m, bp)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aG = bq
w:
	if aG == c {
		goto x
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bz == 6 {
		p = l2
		z = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	if aj&65280 != 0 {
		goto y
	}
	aJ = aj
z:
	if aJ&255 == 6 {
		goto A
	}
	m.StepsLeft = b - 1
	aK = Fn703(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aK != 0 {
		p = c
		z = aK
		goto i
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = c
d:
	if K != c+16 {
		aG = y
		goto w
	}
	bp = K
	bq = y
	goto v
s:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aH = bv
	goto t
u:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = c + 16
	h = bw
	goto h
a:
	m.StepsLeft = b
	return
i:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch bG - 2 {
	case 0:
		goto B
	case 1:
		ak = 1
		goto j
	default:
	}
	m.StepsLeft = b - 1
	aL = Fn695(m, l3, 3)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn678(m, 3, 2, l3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = p
	goto d
y:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aJ = bC
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	p = c
	z = bD
	goto i
j:
	aM = 16
	A = z + aM
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = h + aM
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch d {
	case 0:
		ah = f
		goto k
	case 1:
		goto D
	default:
	}
	if uint32(e) < uint32(d) {
		goto e
	}
	ar = f + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto E
	}
	bZ = m.G0
	D = bZ - 1024
	m.G0 = D
	if uint32(ar-f) <= uint32(d-1) {
		goto l
	}
	af = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 1024 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(af+D))) = d + 1
	af = af + 4
	goto F
B:
	ak = 0
	goto j
C:
	ak = base.B2i32(aL != 0)
	goto j
k:
	x = ah - f
	if ak != 0 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = b7 - x
	m.StepsLeft = b - 1
	H = Fn4984(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	bo = H + 16
	if G != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+G))) = uint8(b9)
	y = p
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = p
	goto d
n:
	if aF != 0 {
		ah = aF
		goto k
	}
	goto e
D:
	q = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(e == N) == N {
		goto K
	}
	j = f
	k = e
	B = base.B2i32(e != N)
f:
	if B == 0 {
		goto o
	}
	aP = q & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aP == bN)|base.B2i32(uint32(k) < 4) == 0 {
		goto L
	}
	aU = j
	aq = k
M:
	if aq == 0 {
		goto o
	}
	r = aU
	s = aq
b:
	V = r
	aV = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if q&255 == bP {
		goto O
	}
	aW = 1
	aX = aV - aW
	if aX != 0 {
		V = V + aW
		aV = aX
		goto N
	}
o:
	aY = 0
P:
	aF = aY
	goto n
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bJ == q&255 {
		goto Q
	}
	O = e - 1
	al = 0
	P = h + 17
	if base.B2i32(P&3 == al)|base.B2i32(O == al) != 0 {
		j = P
		k = O
		B = base.B2i32(O != al)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bK == q&255 {
		r = P
		s = O
		goto b
	}
	Q = e - 2
	am = 0
	R = h + 18
	if base.B2i32(R&3 == am)|base.B2i32(Q == am) != 0 {
		j = R
		k = Q
		B = base.B2i32(Q != am)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == q&255 {
		r = R
		s = Q
		goto b
	}
	aN = 3
	S = e - aN
	an = 0
	T = h + 19
	if base.B2i32(T&aN == an)|base.B2i32(S == an) != 0 {
		j = T
		k = S
		B = base.B2i32(S != an)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bM == q&255 {
		r = T
		s = S
		goto b
	}
	aO = e - 4
	j = h + 20
	k = aO
	B = base.B2i32(aO != 0)
	goto f
Q:
	r = f
	s = e
	goto b
L:
	U = j
	ao = k
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = bO ^ aP*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		r = U
		s = ao
		goto b
	}
	aS = 4
	aT = U + aS
	ap = ao - aS
	if 3 < uint32(ap) {
		U = aT
		ao = ap
		goto R
	}
	aU = aT
	aq = ap
	goto M
O:
	aY = V
	goto P
E:
	aZ = d - 2
	a0 = ar - d
	a1 = 1
	a2 = d - a1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+a2))))
	g = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a0) < uint32(g) {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	i = a0 + a1 - g
	W = 0
	if base.B2i32(g&3 == W)|base.B2i32(i == W) == W {
		goto T
	}
	l = g
	n = i
	C = base.B2i32(i != W)
g:
	if C == 0 {
		goto p
	}
	a7 = t & 255
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a7 == bV)|base.B2i32(uint32(n) < 4) == 0 {
		goto U
	}
	bc = l
	ay = n
V:
	if ay == 0 {
		goto p
	}
	u = bc
	v = ay
c:
	ae = u
	bd = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if t&255 == bX {
		goto X
	}
	be = 1
	bf = bd - be
	if bf != 0 {
		ae = ae + be
		bd = bf
		goto W
	}
p:
	w = 0
Y:
	if w == 0 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(w+a2))))
	if bY == bQ {
		goto Z
	}
aa:
	g = w + 1
	goto S
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR == t&255 {
		goto ab
	}
	a3 = 1
	X = i - a3
	as = 0
	Y = g + a3
	if base.B2i32(Y&3 == as)|base.B2i32(X == as) != 0 {
		l = Y
		n = X
		C = base.B2i32(X != as)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bS == t&255 {
		u = Y
		v = X
		goto c
	}
	a4 = 2
	Z = i - a4
	at = 0
	aa = g + a4
	if base.B2i32(aa&3 == at)|base.B2i32(Z == at) != 0 {
		l = aa
		n = Z
		C = base.B2i32(Z != at)
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bT == t&255 {
		u = aa
		v = Z
		goto c
	}
	au = 3
	ab = i - au
	av = 0
	ac = g + au
	if base.B2i32(ac&au == av)|base.B2i32(ab == av) != 0 {
		l = ac
		n = ab
		C = base.B2i32(ab != av)
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bU == t&255 {
		u = ac
		v = ab
		goto c
	}
	a5 = 4
	a6 = i - a5
	l = g + a5
	n = a6
	C = base.B2i32(a6 != 0)
	goto g
ab:
	u = g
	v = i
	goto c
U:
	ad = l
	aw = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	a8 = bW ^ a7*16843009
	a9 = -2139062144
	if (16843008-a8|a8)&a9 != a9 {
		u = ad
		v = aw
		goto c
	}
	ba = 4
	bb = ad + ba
	ax = aw - ba
	if 3 < uint32(ax) {
		ad = bb
		aw = ax
		goto ac
	}
	bc = bb
	ay = ax
	goto V
X:
	w = ae
	goto Y
Z:
	az = 0
	if aZ == az {
		aD = az
		goto q
	}
	aA = z + 17
	aB = w + 1
	bg = aZ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bh == bi {
		goto ae
	}
	aD = bh - bi
q:
	if aD == 0 {
		ah = w
		goto k
	}
	goto aa
ae:
	aC = 1
	bj = bg - aC
	if bj != 0 {
		aA = aA + aC
		aB = aB + aC
		bg = bj
		goto ad
	}
	aD = az
	goto q
af:
	aF = bm
	goto n
r:
	m.G0 = D + 1024
	goto af
l:
	bm = 0
	goto r
G:
	ag = d
	aE = A
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto ah
	}
	bl = ar - d
	o = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bl) < uint32(o) {
		goto l
	}
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		bm = o
		goto r
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+E))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+E))))
	if b1 == b2 {
		E = E + 1
		goto aj
	}
	if o == bl {
		goto l
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	b4 = *(*int32)(unsafe.Add(a, uint32(D+b3<<2)))
	o = o + b4
	goto ai
ah:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*int32)(unsafe.Add(a, uint32(D+b0<<2))) = ag
	bk = 1
	ag = ag - bk
	aE = aE + bk
	goto ag
H:
	m.StepsLeft = b - 1
	F = Fn4984(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bn = F + 16
	if x != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bn))) = uint8(b6)
	y = p
	goto d
ak:
	base.MemoryCopy(m, bn, f, x)
	goto al
I:
	base.MemoryCopy(m, bo, ah, G)
	goto J
x:
	m.StepsLeft = b - 1
	Fn4652(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1647(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, z, T, A, p, U, V, B, C, W, D, E, F, G, X int32
	var q, l, i, Y, H, Z, aa, I, h, r, J, n, j, c, d, K int32
	var g, s, ab, ac, ad, ae, af, ag, ah, ai, t, u, v, w, aj, ak int32
	var L, N, al, am, an, k, O, o, x, P, Q, ao, ap, aq, e, f int32
	var R int32
	y = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != y {
		goto h
	}
	p = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn690(m, p, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if C != 0 {
		q = C
		goto d
	}
	D = B
	E = 9
	F = p
	G = 4
j:
	m.StepsLeft = b - 1
	Fn673(m, E, D, 0, G, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	i = Fn4984(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(Z)
	aa = m.G0
	I = 16
	h = aa - I
	m.G0 = h
	r = i + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = r + J
	j = r
	c = J
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(n) {
		goto n
	}
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	m.G0 = h + 16
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn672(m, z, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		A = 0
		D = A
		E = y
		F = 0
		G = A
		goto j
	}
b:
	m.StepsLeft = b
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = V
	goto d
k:
	base.MemoryCopy(m, H, q+16, l)
	goto l
a:
	R = 1
	j = e + R
	c = f
	d = d + R
	goto m
c:
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = j + k
	o = O + 1
	if uint32(n) <= uint32(o) {
		goto e
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(x < 48)|base.B2i32(55 < uint32(x))|base.B2i32(2 < uint32(k)) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(h+12+k))) = uint8(x)
	k = k + 1
	goto q
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 92 {
		goto f
	}
	g = j + 1
	if uint32(n) <= uint32(g) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 110 {
	case 0:
		goto r
	case 1, 2, 3, 5, 7, 9:
		goto c
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	default:
	}
	switch s - 97 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		goto c
	case 5:
		goto y
	default:
	}
	if s == 92 {
		goto z
	}
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	e = j
	f = c
	goto a
v:
	t = j + 2
	if uint32(n) <= uint32(t) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(uint32(u-48) < 10)|base.B2i32(uint32(u|32-97) < 6) == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(u)
	v = j + 3
	if uint32(n) <= uint32(v) {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 6) == 0 {
		goto g
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(w)
	L = v
	N = -3
A:
	m.StepsLeft = b - 1
	al = Fn17654(m, h+12, 0, 16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	e = L
	f = N + c
	goto a
z:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	e = g
	f = c - 1
	goto a
y:
	ah = 12
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	e = g
	f = c - 1
	goto a
x:
	ag = 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	e = g
	f = c - 1
	goto a
u:
	af = 11
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	e = g
	f = c - 1
	goto a
t:
	ae = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	e = g
	f = c - 1
	goto a
w:
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	e = g
	f = c - 1
	goto a
s:
	ac = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	e = g
	f = c - 1
	goto a
r:
	ab = 10
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	e = g
	f = c - 1
	goto a
g:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(ak)
	L = t
	N = -2
	goto A
o:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	goto p
B:
	if k != 0 {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	e = o
	f = c - 1
	goto a
e:
	goto B
C:
	P = h + 12
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P+k))) = uint8(Q)
	m.StepsLeft = b - 1
	ao = Fn17654(m, P, Q, 8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	e = O
	f = c - k
	goto a
}
func Fn1670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, bM, d, ai, bN, aj, bO, bP, aS, aT, bQ, ak, al, G, bR, bS int32
	var aU, aV, bT, H, c, am, an, bU, bV, aW, bW, bX, ao, bY, bZ, aX int32
	var aY, aZ, b0, b1, I, b2, a0, J, ap, K, b3, x, y, aq, a1, L int32
	var b4, ar, z, o, f, as, g, N, b5, a2, O, at, P, b6, a3, Q int32
	var au, R, b7, av, S, aw, T, b8, a4, a5, i, j, A, a6, b9, U int32
	var ax, ca, a7, a8, a9, ba, ay, bb, az, p, q, V, bc, cb, bd, be int32
	var aA, bf, bg, bh, bi, W, bj, B, r, bk, bl, cc, e, s, h, X int32
	var cd, bm, Y, aB, Z, ce, bn, aa, aC, ab, cf, aD, ac, aE, ad, cg int32
	var bo, bp, k, l, C, bq, ch, ae, aF, ci, br, bs, bt, bu, aG, bv int32
	var aH, t, u, af, bw, cj, bx, by, v, ck, aI, aJ, aK, bz, bA, bB int32
	var aL, bC, aM, cl, D, ag, ah, aN, cm, bD, bE, n, E, cn, co, cp int32
	var cq, aO, bF, F, bG, bH, aP, aQ, aR, bI, bJ, bK, bL, cr int32
	w = 0
	bM = m.G0
	d = bM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ai-5) <= 4294967292 {
		goto s
	}
	aj = l0 + 48
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bO == 6 {
		goto t
	}
	aS = 1
	m.StepsLeft = a - 1
	aT = Fn690(m, aj, aS)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aT == 0 {
		bG = aj
		bH = aS
		goto j
	}
	ak = aT
u:
	al = l0 - -64
	G = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bR == 6 {
		goto v
	}
	aU = 2
	m.StepsLeft = a - 1
	aV = Fn690(m, al, aU)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aV == 0 {
		bG = al
		bH = aU
		goto j
	}
	H = aV
w:
	c = *(*int32)(unsafe.Add(b, uint32(H)+12))
	am = 1
	if ai == 2 {
		I = am
		goto e
	}
	an = l0 + 80
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bU == 4 {
		goto x
	}
	aW = 3
	m.StepsLeft = a - 1
	bW = Fn697(m, an, d+12, aW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto k
	}
	aP = an
	aQ = aW
	aR = 0
l:
	bI = aP
	bJ = aR
	bK = aQ
	bL = 9
y:
	m.StepsLeft = a - 1
	Fn673(m, bL, bK, 0, bJ, bI)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn672(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bI = w
		bJ = w
		bK = w
		bL = 1
		goto y
	}
a:
	m.StepsLeft = a
	return
j:
	aP = bG
	aQ = bH
	aR = 4
	goto l
t:
	bP = *(*int32)(unsafe.Add(b, uint32(aj)))
	ak = bP
	goto u
v:
	bS = *(*int32)(unsafe.Add(b, uint32(al)))
	H = bS
	goto w
e:
	if c == 0 {
		goto z
	}
	a0 = ak + 16
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if J != 0 {
		goto A
	}
	x = a0
	y = G
B:
	if I == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = y
	ar = y
D:
	z = H + 16
	if c == 1 {
		goto E
	}
	bg = c - 2
	bh = 1
	bi = c - bh
	W = x + ar
	bj = W - c
	B = x
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = W - B
	if uint32(bk) < uint32(c) {
		F = r
		goto b
	}
	bl = 0
	if base.B2i32(base.B2i32(uint32(c) < 9) == bl)&base.B2i32(1023 < uint32(bk)) == bl {
		goto G
	}
	cl = m.G0
	D = cl - 1024
	m.G0 = D
	if uint32(W-B) <= uint32(c-1) {
		goto i
	}
	ag = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 1024 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(ag+D))) = c + 1
	ag = ag + 4
	goto H
k:
	if ai != 4 {
		I = am
		goto e
	}
	ao = l0 + 96
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	switch bY - 1 {
	case 0:
		aX = 0
		aY = am
		goto m
	default:
	case 3:
		goto J
	}
	aZ = 4
	m.StepsLeft = a - 1
	b0 = Fn697(m, ao, d+8, aZ)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		aP = ao
		aQ = aZ
		aR = 1
		goto l
	}
	I = 0
	goto e
x:
	bV = *(*int32)(unsafe.Add(b, uint32(an)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = bV
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aX
	I = aY
	goto e
J:
	bZ = *(*int32)(unsafe.Add(b, uint32(ao)))
	aX = bZ
	aY = 0
	goto m
z:
	m.StepsLeft = a - 1
	Fn685(m, 2)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto f
A:
	if J < 0 {
		goto K
	}
	K = J
L:
	if uint32(K) <= uint32(G) {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn680(m, 3, 8903312, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto f
M:
	x = a0 + K
	y = G - K
	goto B
K:
	ap = J + G
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ap
	if ap < 0 {
		goto N
	}
	K = ap
	goto L
C:
	aq = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if aq < 0 {
		goto O
	}
	L = aq
P:
	if base.B2i32(uint32(L) <= uint32(y))&base.B2i32(0 <= L) != 0 {
		ar = L
		goto D
	}
	m.StepsLeft = a - 1
	Fn680(m, 4, 8903312, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
O:
	a1 = aq + y
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = a1
	L = a1
	goto P
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto f
E:
	o = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	f = x
	as = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = x + ar - f
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(g == N) == N {
		goto R
	}
	i = f
	j = g
	A = base.B2i32(g != N)
g:
	if A == 0 {
		goto n
	}
	a6 = o & 255
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(a6 == b9)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bb = i
	az = j
T:
	if az == 0 {
		goto n
	}
	p = bb
	q = az
c:
	V = p
	bc = q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if o&255 == cb {
		goto V
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		V = V + bd
		bc = be
		goto U
	}
n:
	aA = 0
W:
	if aA == 0 {
		F = as
		goto b
	}
	bf = 1
	f = aA + bf
	as = as + bf
	goto Q
R:
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if b5 == o&255 {
		goto X
	}
	a2 = 1
	O = g - a2
	at = 0
	P = f + a2
	if base.B2i32(P&3 == at)|base.B2i32(O == at) != 0 {
		i = P
		j = O
		A = base.B2i32(O != at)
		goto g
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b6 == o&255 {
		p = P
		q = O
		goto c
	}
	a3 = 2
	Q = g - a3
	au = 0
	R = f + a3
	if base.B2i32(R&3 == au)|base.B2i32(Q == au) != 0 {
		i = R
		j = Q
		A = base.B2i32(Q != au)
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if b7 == o&255 {
		p = R
		q = Q
		goto c
	}
	av = 3
	S = g - av
	aw = 0
	T = f + av
	if base.B2i32(T&av == aw)|base.B2i32(S == aw) != 0 {
		i = T
		j = S
		A = base.B2i32(S != aw)
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if b8 == o&255 {
		p = T
		q = S
		goto c
	}
	a4 = 4
	a5 = g - a4
	i = f + a4
	j = a5
	A = base.B2i32(a5 != 0)
	goto g
X:
	p = f
	q = g
	goto c
S:
	U = i
	ax = j
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(U)))
	a7 = ca ^ a6*16843009
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		p = U
		q = ax
		goto c
	}
	a9 = 4
	ba = U + a9
	ay = ax - a9
	if 3 < uint32(ay) {
		U = ba
		ax = ay
		goto Y
	}
	bb = ba
	az = ay
	goto T
V:
	aA = V
	goto W
o:
	B = bF + c
	r = r + 1
	goto F
G:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(z+bi))))
	e = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) < uint32(e) {
		F = r
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	h = bj + bh - e
	X = 0
	if base.B2i32(e&3 == X)|base.B2i32(h == X) == X {
		goto aa
	}
	k = e
	l = h
	C = base.B2i32(h != X)
h:
	if C == 0 {
		goto p
	}
	bq = s & 255
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bq == ch)|base.B2i32(uint32(l) < 4) == 0 {
		goto ab
	}
	bv = k
	aH = l
ac:
	if aH == 0 {
		goto p
	}
	t = bv
	u = aH
d:
	af = t
	bw = u
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if s&255 == cj {
		goto ae
	}
	bx = 1
	by = bw - bx
	if by != 0 {
		af = af + bx
		bw = by
		goto ad
	}
p:
	v = 0
af:
	if v == 0 {
		F = r
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(v+bi))))
	if ck == cc {
		goto ag
	}
ah:
	e = v + 1
	goto Z
aa:
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cd == s&255 {
		goto ai
	}
	bm = 1
	Y = h - bm
	aB = 0
	Z = e + bm
	if base.B2i32(Z&3 == aB)|base.B2i32(Y == aB) != 0 {
		k = Z
		l = Y
		C = base.B2i32(Y != aB)
		goto h
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ce == s&255 {
		t = Z
		u = Y
		goto d
	}
	bn = 2
	aa = h - bn
	aC = 0
	ab = e + bn
	if base.B2i32(ab&3 == aC)|base.B2i32(aa == aC) != 0 {
		k = ab
		l = aa
		C = base.B2i32(aa != aC)
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cf == s&255 {
		t = ab
		u = aa
		goto d
	}
	aD = 3
	ac = h - aD
	aE = 0
	ad = e + aD
	if base.B2i32(ad&aD == aE)|base.B2i32(ac == aE) != 0 {
		k = ad
		l = ac
		C = base.B2i32(ac != aE)
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cg == s&255 {
		t = ad
		u = ac
		goto d
	}
	bo = 4
	bp = h - bo
	k = e + bo
	l = bp
	C = base.B2i32(bp != 0)
	goto h
ai:
	t = e
	u = h
	goto d
ab:
	ae = k
	aF = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(ae)))
	br = ci ^ bq*16843009
	bs = -2139062144
	if (16843008-br|br)&bs != bs {
		t = ae
		u = aF
		goto d
	}
	bt = 4
	bu = ae + bt
	aG = aF - bt
	if 3 < uint32(aG) {
		ae = bu
		aF = aG
		goto aj
	}
	bv = bu
	aH = aG
	goto ac
ae:
	v = af
	goto af
ag:
	aI = 0
	if bg == aI {
		aM = aI
		goto q
	}
	aJ = H + 17
	aK = v + 1
	bz = bg
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bA == bB {
		goto al
	}
	aM = bA - bB
q:
	if aM == 0 {
		bF = v
		goto o
	}
	goto ah
al:
	aL = 1
	bC = bz - aL
	if bC != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bz = bC
		goto ak
	}
	aM = aI
	goto q
am:
	if aO == 0 {
		F = r
		goto b
	}
	bF = aO
	goto o
r:
	m.G0 = D + 1024
	goto am
i:
	aO = 0
	goto r
I:
	ah = c
	aN = z
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto ao
	}
	bE = W - c
	n = B
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(n) {
		goto i
	}
	E = 0
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == E {
		aO = n
		goto r
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(z+E))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(n+E))))
	if cn == co {
		E = E + 1
		goto aq
	}
	if n == bE {
		goto i
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	cq = *(*int32)(unsafe.Add(b, uint32(D+cp<<2)))
	n = n + cq
	goto ap
ao:
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*int32)(unsafe.Add(b, uint32(D+cm<<2))) = ah
	bD = 1
	ah = ah - bD
	aN = aN + bD
	goto an
}
func Fn1893(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, av, i, aw, ax, ay, J, az, c, r, K, aA, aB, j, L, g int32
	var N, h, s, t, aC, d, aD, u, v, O, aE, P, aF, e, Q, aG int32
	var aH, w, x, aI, R, y, S, k, l, aJ, T, aK, aL, U, z, V int32
	var A, B, aM, W, aN, aO, X, aP, n, aQ, aR, Y, aS, Z, aa, aT int32
	var aU, aV, aW, aX, C, aY, ab, aZ, o, ac, ad, ae, a0, p, D, a1 int32
	var a2, af, a3, a4, a5, ag, ah, ai, a6, E, a7, a8, a9, aj, ak, ba int32
	var F, bb, bc, al, am, bd, G, H, be, an, bf, bg, ao, bh, q, bi int32
	var f, bj, ap, bk, aq, bl, ar, bm, as, at, bn, bo, bp, bq, au, br int32
	var bs, bt, bu, bv, bw, bx int32
	_, _, _, _, _, _ = ax, aG, aN, aU, a4, bb
	I = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	if aw == I {
		goto l
	}
m:
	az = m.G0
	c = az - 16
	m.G0 = c
	r = i + 12
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+36))
	j = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn4983(m, j, 4080)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	j = bv
	goto n
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
l:
	ax = 13430212
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn4936(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
o:
	L = I
	g = aA
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if au != 0 {
		goto s
	}
e:
	m.G0 = c + 16
	goto p
r:
	N = 0
	h = L
	s = N
	t = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if t < aC {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn4983(m, g, 4088)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = h
	g = bo
	goto q
u:
	d = g + s
	aD = *(*int32)(unsafe.Add(a, uint32(d+20)))
	switch aD - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		q = h
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if bi == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = bj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq == 26 {
		goto y
	}
	as = f
	at = aq
z:
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4635(m, as)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	h = q
	s = s + 16
	t = t + 1
	goto t
f:
	q = 1
	goto c
w:
	if h&1 == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bh | 256
	goto f
v:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if h&1 != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(v)+4))
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = aX | 256
		goto f
	}
	O = 0
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = aE + 44
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == O {
		goto B
	}
	w = Q
C:
	x = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aI|w)<<2)))
	if R == -1 {
		goto g
	}
	y = R + x
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == e {
		A = y
		goto h
	}
	k = y
	l = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aJ != w) != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != aK {
		goto i
	}
	m.StepsLeft = b - 1
	aL = Fn17657(m, l+16, e+16, T)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		A = k
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == -1 {
		goto g
	}
	z = U + x
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != e {
		k = z
		l = V
		goto D
	}
	A = z
h:
	B = A
E:
	if B != 0 {
		goto F
	}
	W = O
G:
	aN = 13430196
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3210(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 13430196
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aV - 1
	m.StepsLeft = b - 1
	Fn4652(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = Z
	goto c
B:
	m.StepsLeft = b - 1
	aG = Fn4490(m, e)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = aH
	goto C
g:
	B = 0
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	W = aM
	goto G
a:
	m.StepsLeft = b
	return
H:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT | 256
	goto I
A:
	C = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if ab&65280 != 0 {
		goto J
	}
K:
	o = d + 8
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	if a0&32 == ad {
		goto j
	}
	p = ac + 40
	D = ad
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(a1) <= uint32(D) {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a2 == 0 {
		goto M
	}
	af = p + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 | 2
M:
	p = p + 16
	D = D + 1
	goto L
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	goto K
N:
	a4 = 13430196
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn3210(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 13430196
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = bc - 1
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	if bd&32 == F {
		goto k
	}
	G = al + 40
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(be) <= uint32(H) {
		goto k
	}
	an = G + 4
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf & -3
	G = G + 16
	H = H + 1
	goto Q
j:
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba | 256
	goto P
R:
	m.StepsLeft = b - 1
	Fn4652(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = base.B2i32(aj != F)
	goto c
k:
	goto R
x:
	m.StepsLeft = b - 1
	Fn4651(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bl&2 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	at = bm
	goto z
s:
	m.StepsLeft = b - 1
	Fn4568(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn4981(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, S, aw, ax, ay, az, aA, c, e, T, D, E, U, V, aB, s int32
	var t, u, W, aC, X, aD, F, Y, Z, j, v, w, G, x, k, l int32
	var H, y, I, aa, z, ab, ac, ad, ae, n, J, aE, A, af, K, ag int32
	var ah, ai, aj, ak, L, aF, N, aG, o, O, aH, aI, P, aJ, al, aK int32
	var aL, am, an, ao, Q, ap, R, aq, ar, as, aM, aN, f, at, aO, aP int32
	var B, i, g, au, p, aQ, q, aR, aS, aT, aU, aV, aW, aX, aY, r int32
	var C, av, aZ, a0, d, a1, a2, a3, a4 int32
	_ = aO
	h = 0
	S = l1 - l0
	if S < 13 {
		i = h
		goto c
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aw|32 != 120 {
		i = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ax|32 != 110 {
		i = h
		goto c
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ay != 45 {
		i = h
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if az != 45 {
		i = h
		goto c
	}
	aA = m.G0
	c = aA - 16400
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[9]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[10]))) = c
	E = D << (uint(T) % 32)
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto j
	}
	U = E - 4
	V = U + e
	aB = *(*int32)(unsafe.Add(b, uint32(V)))
	if aB != 45 {
		E = U
		goto i
	}
	s = V
k:
	t = c
	u = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(s) {
		goto m
	}
	if s == e {
		goto n
	}
	Z = s + 4
o:
	j = t
	v = (Z - e) >> 2
	w = h
	G = 128
	x = 72
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) < uint32(D) {
		goto q
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[10])))
	m.StepsLeft = a - 1
	aM = Fn2570(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[10])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn2330(m, at)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	B = f
f:
	m.G0 = c + 16400
	if B != 0 {
		i = B
		goto c
	}
	m.StepsLeft = a
	return 0
c:
	g = S >> 2
	au = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	p = 0
	aQ = m.G0
	q = aQ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = l0
	if au&4 != 0 {
		goto r
	}
	if uint32(g) < 4 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aV|32 != 120 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aW|32 != 110 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aX != 45 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aY != 45 {
		goto b
	}
	d = p
a:
	m.G0 = q + 16
	if d == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, a1, i)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	m.StepsLeft = a
	return a3
j:
	s = e
	goto k
g:
	B = 2
	goto f
m:
	W = *(*int32)(unsafe.Add(b, uint32(u)))
	if 127 < uint32(W) {
		goto t
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[9])))
	if uint32(aC) <= uint32(t) {
		goto u
	}
	F = t
v:
	Y = 4
	*(*int32)(unsafe.Add(b, uint32(F))) = W
	t = F + Y
	u = u + Y
	goto l
t:
	f = 12
	goto d
u:
	m.StepsLeft = a - 1
	X = Fn2559(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	if X == 0 {
		goto g
	}
	F = X
	goto v
e:
	m.StepsLeft = a
	return 0
n:
	Z = e
	goto o
q:
	k = 36
	l = 1
	H = w
	y = v
	I = e + v<<2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 12
	if y == D {
		f = aa
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(z-48) <= 9 {
		n = z - 22
		goto x
	}
	ab = z - 65
	if 26 <= uint32(ab) {
		goto y
	}
	ae = ab
z:
	n = ae
x:
	if 35 < uint32(n) {
		f = aa
		goto d
	}
	J = 13
	aE = base.I32_div_u_s(H^-1, l)
	if uint32(aE) < uint32(n) {
		f = J
		goto d
	}
	A = l*n + H
	if uint32(x+26) <= uint32(k) {
		goto A
	}
	af = k + (0 - x)
B:
	if uint32(k) <= uint32(x) {
		goto C
	}
	K = af
D:
	if uint32(K) <= uint32(n) {
		goto E
	}
	ah = A - w
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[10])))
	aj = (j - ai) >> 2
	ak = 1
	L = aj + ak
	aF = base.I32_div_u_s(ah, int32(700))
	if w == 0 {
		goto F
	}
	N = int32(uint32(ah) >> (uint(ak) % 32))
G:
	aG = base.I32_div_u_s(N, L)
	o = N + aG
	O = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 456 <= uint32(o) {
		goto I
	}
	aI = base.I32_div_u_s(o*36&65532, (o+38)&65535)
	P = base.I32_div_u_s(A, L)
	if uint32(G^-1) < uint32(P) {
		f = J
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[9])))
	if uint32(aJ) <= uint32(j) {
		goto J
	}
	am = j
	an = ai
K:
	ao = P + G
	Q = A - L*P
	ap = 2
	R = an + Q<<(uint(ap)%32)
	aq = (aj - Q) << (uint(ap) % 32)
	if aq != 0 {
		goto L
	}
M:
	ar = 1
	*(*int32)(unsafe.Add(b, uint32(R))) = ao
	j = am + 4
	v = y + ar
	w = Q + ar
	G = ao
	x = O + aI
	goto p
y:
	ac = z - 97
	if 26 <= uint32(ac) {
		goto N
	}
	ad = ac
O:
	ae = ad
	goto z
N:
	ad = 36
	goto O
A:
	af = 26
	goto B
C:
	K = 1
	goto D
E:
	ag = 36 - K
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ag)*base.I64_extend_i32_u(l))>>32)) != 0 {
		f = J
		goto d
	}
	k = k + 36
	l = l * ag
	H = A
	y = y + 1
	I = I + 4
	goto w
F:
	N = aF
	goto G
I:
	aH = base.I32_div_u_s(o, int32(35))
	o = aH
	O = O + 36
	goto H
J:
	m.StepsLeft = a - 1
	al = Fn2559(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[10])))
	am = al
	an = aL
	goto K
L:
	base.MemoryCopy(m, R+4, R, aq)
	goto M
b:
	r = l0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = base.B2i32(uint32(l0+g<<2) <= uint32(r))
	if uint32(l0+g<<2) <= uint32(r) {
		d = C
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = r + 4
	if av == 46 {
		d = C
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn2555(m, av)
	b = m.M
	a = m.StepsLeft
	switch aZ - 1 {
	case 0:
		goto Q
	default:
		d = C
		goto a
	case 4:
		goto h
	}
r:
	if 5 <= uint32(g) {
		goto R
	}
	if g == 0 {
		goto b
	}
S:
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aT == 45 {
		d = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0+g<<2-4)))
	if aU == 45 {
		d = p
		goto a
	}
	goto b
R:
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aR == 45 {
		d = p
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aS != 45 {
		goto S
	}
	d = p
	goto a
h:
	a0 = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = a0
	goto P
Q:
	if au&32 != 0 {
		d = C
		goto a
	}
	goto h
s:
	m.StepsLeft = a
	return 11
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, au, G, v, av, w, H, I, J, c, h, k, l, aw, K, e int32
	var s, n, L, N, O, ax, P, Q, x, R, d, i, o, S, ay, y int32
	var T, p, j, z, U, V, W, az, X, aA, A, B, Y, Z, aB, aC int32
	var aa, ab, ac, ad, ae, q, r, af, aD, ag, ah, ai, aj, C, t, ak int32
	var D, E, al, am, an, aE, ao, aF, ap, aq, u, f, g, ar, aG, as int32
	var at int64
	F = 0
	at = 0
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(b, uint32(l2))) = at
	if uint32(l1) <= uint32(l0) {
		goto k
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if au != 58 {
		goto l
	}
	G = 10
	v = l0 + 1
	if uint32(l1) <= uint32(v) {
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if av != 58 {
		f = v
		g = G
		goto a
	}
	w = 2
	H = w
	I = l2 + w
	J = l0 + w
n:
	c = J
	h = H
	k = I
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = l2 + h
	if uint32(l1) <= uint32(c) {
		ah = c
		ai = l
		goto e
	}
	if h == 16 {
		goto o
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aw != 58 {
		goto p
	}
	if k != 0 {
		goto q
	}
	O = h + 2
	c = c + 1
	h = O
	k = l2 + O
	goto d
a:
	m.StepsLeft = a - 1
	ar = Fn2601(m, f, g)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	if ar != 0 {
		goto r
	}
	as = 12
s:
	m.StepsLeft = a
	return as
c:
	m.StepsLeft = a
	return u
g:
	if aq-l2 == 16 {
		u = 0
		goto c
	}
	f = ap
	g = 14
	goto a
k:
	ap = l0
	aq = l2
	goto g
l:
	H = F
	I = F
	J = l0
	goto n
m:
	f = l0
	g = G
	goto a
h:
	if k == 0 {
		goto t
	}
	t = 14
	ak = int32(uint32(C-k) >> 1)
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 0
	if t == D {
		u = D
		goto c
	}
	E = ak & 65535
	if E == 0 {
		u = D
		goto c
	}
	al = 1
	am = 2
	an = k + E<<(uint(al)%32) - am
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(an))))
	ao = t + l2
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(ao))))
	*(*uint16)(unsafe.Add(b, uint32(an))) = uint16(aF)
	*(*uint16)(unsafe.Add(b, uint32(ao))) = uint16(aE)
	t = t - am
	ak = E - al
	goto u
e:
	aj = ah
	C = ai
	goto h
b:
	m.StepsLeft = a - 1
	af = Fn2601(m, r, q)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	if af != 0 {
		goto v
	}
	ag = 12
w:
	u = ag
	goto c
x:
	q = 16
	r = j
	goto b
o:
	f = c
	g = 11
	goto a
i:
	Q = P & 255
	if Q != 58 {
		goto y
	}
	ac = e + c
	ad = ac + 1
	if uint32(ad) < uint32(l1) {
		goto z
	}
	ae = ac + 1
A:
	f = ae
	g = 13
	goto a
B:
	if uint32(l1) <= uint32(n) {
		goto C
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	P = ax
	goto i
p:
	K = 0
	e = K
	s = K
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = e + c
	if base.B2i32(3 < uint32(e))|base.B2i32(uint32(l1) <= uint32(n)) != 0 {
		goto B
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[11]))))
	if N == 255 {
		P = L
		goto i
	}
	e = e + 1
	s = s<<4 | N
	goto D
q:
	f = c
	g = 12
	goto a
C:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(s)
	aj = n
	C = l + 2
	goto h
j:
	goto x
z:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(s)
	c = ad
	h = h + 2
	goto d
y:
	x = e + c
	if Q != 46 {
		ae = x
		goto A
	}
	if e == 0 {
		goto E
	}
	R = x - e
	if 12 < uint32(h) {
		goto F
	}
	d = R
	i = 0
	o = l
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l1) {
		goto H
	}
	if i == 4 {
		ah = d
		ai = o
		goto e
	}
	ab = d
I:
	q = 18
	r = ab
	goto b
E:
	f = x
	g = 16
	goto a
F:
	f = R
	g = 15
	goto a
H:
	if i != 0 {
		goto J
	}
	T = d
K:
	p = 65535
	j = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if uint32((z-58)&255) <= 245 {
		goto M
	}
	V = 65535
	W = p & V
	if W != V {
		goto N
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[12]))))
	A = aA
O:
	B = j + 1
	if uint32(B) < uint32(l1) {
		p = A
		j = B
		goto L
	}
	Y = A
	Z = B
P:
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	aC = aB<<8 + Y
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(aC)
	if i&-3 == 1 {
		goto Q
	}
	aa = 0
R:
	d = Z
	i = i + 1
	o = o + aa
	goto G
J:
	S = 16
	if 3 < uint32(i) {
		q = S
		r = d
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay != 46 {
		q = S
		r = d
		goto b
	}
	y = d + 1
	if uint32(l1) <= uint32(y) {
		ab = y
		goto I
	}
	T = y
	goto K
M:
	U = 65535
	if p&U != U {
		Y = p
		Z = j
		goto P
	}
	goto j
N:
	if W == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[12]))))
	X = base.I32_extend16_s(az + p*10)
	if X <= 255 {
		A = X
		goto O
	}
	q = 17
	r = j
	goto b
Q:
	aa = 2
	goto R
f:
	m.StepsLeft = a
	return 0
v:
	ag = af
	goto w
t:
	ap = aj
	aq = C
	goto g
r:
	as = ar
	goto s
}
func Fn2744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, ak, h, J, f, al, i, am, K, L, q, r, N int32
	var O, an, ao, P, j, Q, k, R, ap, S, s, T, U, aq, t, u int32
	var v, w, x, ar, l, c, V, as, at, y, W, au, av, X, Y, aw int32
	var ax, z, Z, ay, az, aa, ab, aA, aB, A, ac, aC, aD, ad, ae, aE int32
	var aF, af, aG, aH, B, aI, C, d, aJ, D, ag, aK, n, E, aL, aM int32
	var aN, F, ah, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, o, ai, a7, a8, a9, ba, bb, bc, bd int32
	var p, be, bf, bg, aj int32
	_, _, _, _ = aM, aR, a9, bf
	g = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(G) {
		goto j
	}
	if G == 0 {
		goto k
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto l
	}
	S = J
m:
	s = 1
	if S&255 == s {
		l = 0
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U == T {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = aq + 16
	u = 4
	v = h
	w = s
	x = 0
g:
	m.StepsLeft = b - 1
	Fn673(m, u, w, t, x, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if as == 10 {
		goto o
	}
	y = V
p:
	W = c + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if au == 10 {
		goto q
	}
	X = W
r:
	Y = c - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aw == 10 {
		goto s
	}
	z = Y
t:
	Z = c + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ay == 10 {
		goto u
	}
	aa = Z
v:
	ab = c + 96
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if aA == 10 {
		goto w
	}
	A = ab
x:
	ac = c + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aC == 10 {
		goto y
	}
	ad = ac
z:
	ae = c + 128
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aE == 10 {
		goto A
	}
	af = ae
B:
	if l != 0 {
		goto C
	}
	B = 0
D:
	aI = m.G0
	C = aI - 96
	m.G0 = C
	m.StepsLeft = b - 1
	d = Fn2289(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ag == 0 {
		e = g
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aK != 1 {
		F = g
		goto h
	}
	n = D + 16
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(E == 0)|base.B2i32(E == 47) != 0 {
		F = n
		goto h
	}
	if E != 58 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	aM = Fn507(m, aL, 8667790, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn2255(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = 0
i:
	m.G0 = C + 96
	if p != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
e:
	l = h
	goto c
j:
	H = 1
	I = 0
	m.StepsLeft = b - 1
	Fn672(m, I, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		t = I
		u = H
		v = g
		w = g
		x = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	l = 0
	goto c
l:
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if i == f {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if am&1 != 0 {
		goto I
	}
	P = i
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == f)
	if j == f {
		k = Q
		goto f
	}
	if j != 0 {
		P = j
		goto J
	}
	k = Q
f:
	R = k
K:
	if R != 0 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	S = ap
	goto m
I:
	K = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if K == 0 {
		goto L
	}
	L = K + 1
	q = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = L - 1
	N = 0
	O = base.B2i32(r != N)
	if r == N {
		k = O
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+q)))
	if ao != f {
		L = r
		q = q + 4
		goto M
	}
	k = O
	goto f
L:
	R = 0
	goto K
n:
	t = T
	u = 9
	v = h
	w = s
	x = 19
	goto g
o:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	y = at + 8
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	X = av + 8
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = ax + 8
	goto t
u:
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = az + 8
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = aB + 8
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aD + 8
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aF + 8
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	B = aH
	goto D
d:
	m.StepsLeft = b - 1
	aT = Fn2297(m, d, y, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn2298(m, d, z, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aX = Fn2285(m, d, X)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn2299(m, d, aa, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a1 = Fn2300(m, d, A, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn2301(m, d, ad, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn2302(m, d, af, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		goto b
	}
	if B == 0 {
		p = d
		goto i
	}
	o = C + 12
	ai = 0
	base.MemoryFill(m, o, ai, int32(84))
	m.StepsLeft = b - 1
	a7 = Fn2287(m, o, d, B, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn2231(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2255(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.MemoryCopy(m, d, o, int32(84))
	p = d
	goto i
h:
	ah = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if base.B2i32(ag == ah)|base.B2i32(aO != ah) != 0 {
		e = F
		goto d
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if aP != 12079 {
		e = F
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	aR = Fn507(m, aQ, 8420823, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
F:
	n = n + 1
	goto E
G:
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bf = Fn719(m, l1, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = p
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 9631112
	goto H
}
func Fn2859(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, c, H, q, I, ai, J, f, r, K, u, aj, ak, L, N int32
	var al, v, am, w, O, P, Q, an, ao, i, x, ap, aq, y, ar, as int32
	var j, k, l, n, at, s, au, R, z, S, T, av, aw, ax, U, V int32
	var ay, W, A, az, aA, aB, aC, X, t, aD, Y, aE, aF, Z, B, aG int32
	var aa, aH, aI, aJ, aK, aL, ab, C, D, aM, aN, E, F, aO, d, e int32
	var aP, aQ, aR, o, aS, aT, g, aU, ac, ad, ae, af, aV, aW, G, aX int32
	var p, aY, ag int32
	h = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967291 {
		goto n
	}
	f = l0 + 48
	r = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 1 < uint32((K-7)&255) {
		j = f
		k = H
		l = r
		n = 6
		goto b
	}
	if q == 1 {
		goto o
	}
	u = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto p
	}
	L = 2
	m.StepsLeft = b - 1
	N = Fn690(m, u, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N != 0 {
		v = N
		goto f
	}
	j = u
	k = L
	l = r
	n = 4
b:
	m.StepsLeft = b - 1
	Fn673(m, l, k, 0, n, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	if z&255 == 8 {
		goto q
	}
	Z = z
r:
	B = 0
	switch Z&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		C = B
		D = B
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2858(m, C, c+8, R, T, 0, D, S, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aX
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY&64 != 0 {
		goto v
	}
	ag = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	goto g
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	R = v + 16
	z = au
	S = s
	T = am
	goto h
n:
	I = 1
	m.StepsLeft = b - 1
	Fn672(m, I, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		J = 0
		j = h
		k = J
		l = I
		n = J
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	R = 0
	z = K
	S = h
	T = h
	goto h
f:
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(q) < 3 {
		s = h
		goto c
	}
	w = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != 6 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	i = ao
j:
	if q != 4 {
		s = i
		goto c
	}
	x = l0 + 96
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == 4 {
		goto y
	}
	y = 4
	m.StepsLeft = b - 1
	ar = Fn697(m, x, c+y, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		s = i
		goto c
	}
	j = x
	k = y
	l = r
	n = 0
	goto b
p:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ak
	goto f
x:
	if O == 1 {
		i = h
		goto j
	}
	P = 3
	m.StepsLeft = b - 1
	Q = Fn690(m, w, P)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		i = Q
		goto j
	}
	j = w
	k = P
	l = r
	n = 5
	goto b
y:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	s = i
	goto c
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	if ax&16 != 0 {
		goto z
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn17415(m, Y, 8192, 8746920, Y)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Z = aF
	goto r
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 10 {
		goto A
	}
	W = f
	A = U
B:
	switch A {
	case 0:
		X = 8596925
		goto k
	default:
	case 2:
		goto C
	case 3:
		goto D
	case 8:
		goto E
	}
	m.StepsLeft = b - 1
	aC = Fn668(m, A)
	a = m.M
	b = m.StepsLeft
	t = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn679(m, 1, 8579179, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
A:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	A = ay
	goto B
k:
	t = X
	goto e
D:
	X = 8638543
	goto k
C:
	t = 8651226
	goto e
E:
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	t = aB + 16
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto F
	}
	ab = 0
G:
	C = aJ
	D = ab
	goto i
s:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aG
	D = B
	goto i
F:
	ab = f
	goto G
u:
	F = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+aO)+16)) = uint8(F)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == F {
		p = F
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aP) <= uint32(e) {
		goto H
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	o = Fn4989(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aT & -513
	G = o
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	p = G
	goto d
H:
	p = d
	goto d
l:
	m.StepsLeft = b - 1
	g = Fn4984(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ac) {
		goto I
	}
	ad = ac
J:
	ae = ad + 1
	if ae != 0 {
		goto K
	}
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 != 0 {
		G = g
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW - 1
	G = g
	goto m
I:
	ad = e
	goto J
K:
	af = 16
	base.MemoryCopy(m, g+af, d+af, ae)
	goto L
v:
	ag = 6
	goto w
}
func Fn3110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, c, e, C, ak, D, al, am, k, an, ao, ap, aq, E, F int32
	var G, H, l, d, n, I, o, ar, as, J, K, L, at, au, p, q int32
	var r, av, aw, N, O, ax, s, P, t, ay, az, Q, R, aA, u, aB int32
	var v, aC, aD, S, T, aE, U, V, W, X, Y, f, g, h, i, aF int32
	var w, aG, aH, aI, Z, aa, aJ, x, y, z, A, ab, aK, ac, aL, aM int32
	var ad, ae, af, aN, aO, B, aP, aQ, aR, aS, aT, aU, ag, aV, ah, aW int32
	var aX, aY, aZ, ai int32
	j = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967290 {
		goto o
	}
	D = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 9 {
		goto p
	}
q:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		goto r
	}
	G = 9
s:
	if F != 0 {
		goto t
	}
	H = 14
u:
	f = G
	g = H
	h = D
	i = E
c:
	m.StepsLeft = b - 1
	Fn673(m, f, i, 0, g, h)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ab = Fn3107(m, x, 5)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab == -500 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(ac == 0)|A != 0 {
		goto v
	}
	if uint32(ac) < 2147483647 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483646
	m.StepsLeft = b - 1
	Fn680(m, 2, 8756079, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
g:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	x = Z
	y = aa
	z = aJ
	A = p
	goto d
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	Z = w
	aa = aI
	goto g
h:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8529138, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	if P != 1 {
		goto h
	}
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn680(m, 4, 8529138, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
o:
	C = 1
	m.StepsLeft = b - 1
	Fn672(m, C, 5)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		f = C
		g = 0
		h = j
		i = j
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 34
	I = 44
	if e == l {
		goto x
	}
	o = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ar - 1 {
	case 0:
		J = 0
		K = l
		goto j
	default:
	case 3:
		goto y
	}
	L = 2
	m.StepsLeft = b - 1
	at = Fn697(m, o, c+12, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		W = o
		X = L
		Y = 1
		goto k
	}
	p = 0
z:
	q = 0
	if uint32(e) < 3 {
		x = q
		y = n
		z = I
		A = p
		goto d
	}
	r = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 6 {
		goto A
	}
	N = 3
	m.StepsLeft = b - 1
	O = Fn690(m, r, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O == 0 {
		U = r
		V = N
		goto l
	}
	s = O
B:
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if e != 3 {
		goto C
	}
	if P == 1 {
		Z = q
		aa = n
		goto g
	}
	goto h
p:
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	G = E
	goto s
t:
	H = 0
	goto u
x:
	x = 0
	y = n
	z = I
	A = l
	goto d
k:
	f = 9
	g = Y
	h = W
	i = X
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	p = K
	goto z
y:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	J = as
	K = 0
	goto j
l:
	W = U
	X = V
	Y = 4
	goto k
A:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aw
	goto B
m:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e != 5 {
		w = q
		goto e
	}
	v = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 6 {
		goto D
	}
	S = 5
	m.StepsLeft = b - 1
	T = Fn690(m, v, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T != 0 {
		w = T
		goto e
	}
	U = v
	V = S
	goto l
C:
	t = l0 + 96
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ay == 6 {
		goto E
	}
	Q = 4
	m.StepsLeft = b - 1
	R = Fn690(m, t, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if R != 0 {
		u = R
		goto m
	}
	f = 9
	g = 4
	h = t
	i = Q
	goto c
E:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az
	goto m
D:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aD
	goto e
f:
	m.StepsLeft = b - 1
	Fn3055(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	B = Fn4984(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3140(m, d, B, aQ+1, c+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		ag = B
		goto n
	}
	m.StepsLeft = b - 1
	Fn4936(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3058(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ah = Fn3111(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3058(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ah == 0 {
		goto G
	}
	ai = ah
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	goto b
F:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn3140(m, d, ae, ae, c+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto n
	}
	m.StepsLeft = b - 1
	Fn3058(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	aY = Fn3112(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, aM, c, Z, j, e, y, t, aa, z, aN, aO, A, B, ab, ac int32
	var ad, C, ae, af, ag, aP, u, aQ, k, aR, aS, ah, aT, ai, l, D int32
	var aj, aU, ak, E, F, aV, g, h, n, al, am, an, G, o, H, p int32
	var I, ao, aW, aX, J, ap, aq, ar, K, L, aY, aZ, a0, as, at, au int32
	var N, q, O, r, P, av, a1, a2, Q, aw, ax, ay, R, S, a3, a4 int32
	var a5, az, aA, aB, a6, aC, v, a7, aD, f, a8, a9, s, T, aE, ba int32
	var aF, U, aG, w, x, bb, aH, bc, bd, aI, V, aJ, W, X, be, aK int32
	var bf, bg, bh, bi, bj, Y, bk, bl, aL, d int32
	i = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	Z = *(*int32)(unsafe.Add(b, _consts[17]))
	if l1 != 0 {
		goto l
	}
m:
	if l2&2 == 0 {
		goto n
	}
	if l2&64 != 0 {
		goto o
	}
	aL = 12934240
p:
	d = aL
a:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
l:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	goto m
d:
	d = h
	goto a
n:
	if Z != 0 {
		goto q
	}
	j = 13430700
r:
	e = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = l0 + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(uint32(t-48) < 10)|base.B2i32(uint32(t|32-97) < 26) == 0 {
		goto t
	}
u:
	e = e + 1
	goto s
q:
	j = Z
	goto r
v:
	z = 0
	if base.B2i32(t != 58)|base.B2i32(uint32(e) < 2) != 0 {
		f = i
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(y+1))))
	if aN == 47 {
		goto w
	}
x:
	if e != 4 {
		f = i
		goto c
	}
	A = 8848311
	B = l0
	ab = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ac == ad {
		goto z
	}
	af = ac - ad
A:
	if af == 0 {
		goto e
	}
	f = i
c:
	if l2&64 != 0 {
		d = 0
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, _consts[17]))
	if a8 == 0 {
		goto B
	}
	if f != 0 {
		d = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[6]))
	s = *(*int32)(unsafe.Add(b, uint32(a9)))
	T = *(*int32)(unsafe.Add(b, uint32(j)+16))
	aE = *(*int32)(unsafe.Add(b, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(b, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(b, uint32(T+(aE|ba)<<2)))
	if aF == -1 {
		goto f
	}
	U = aF + T
	aG = *(*int32)(unsafe.Add(b, uint32(U)+20))
	if aG == s {
		W = U
		goto g
	}
	w = U
	x = aG
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bb != aE) != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(b, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if aH != bc {
		goto h
	}
	m.StepsLeft = a - 1
	bd = Fn17657(m, x+16, s+16, aH)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		W = w
		goto g
	}
h:
	aI = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aI == -1 {
		goto f
	}
	V = aI + T
	aJ = *(*int32)(unsafe.Add(b, uint32(V)+20))
	if aJ != s {
		w = V
		x = aJ
		goto C
	}
	W = V
g:
	X = W
D:
	if X != 0 {
		goto E
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn3062(m, 12934240, aK, l2, 2, 1, 15, 8565857, aK)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	d = 0
	goto a
t:
	aa = t - 43
	if base.B2i32(3 < uint32(aa))|base.B2i32(aa == 1) != 0 {
		goto v
	}
	goto u
F:
	if h == 0 {
		d = z
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if bg == 0 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if bh == 1 {
		goto G
	}
	if l2&8 == 0 {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8887449, c+32)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	d = z
	goto a
e:
	m.StepsLeft = a - 1
	ag = Fn4506(m, j, l0, e)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	u = Fn4994(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	k = u
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(u+e) {
		goto J
	}
	m.StepsLeft = a - 1
	ah = Fn4506(m, j, u, e)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto K
	}
	ai = 31
	if uint32(ai) <= uint32(e) {
		goto L
	}
	l = e
M:
	if l != 0 {
		goto N
	}
O:
	D = 0
	aj = c - -64
	*(*uint8)(unsafe.Add(b, uint32(aj+l))) = uint8(D)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aj
	m.StepsLeft = a - 1
	Fn17415(m, D, 2, 8830597, c+48)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ak = l
	E = D
	F = 0
P:
	m.StepsLeft = a - 1
	Fn4936(m, u)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if E == 0 {
		f = F
		goto c
	}
	g = ak
	h = F
	n = E
Q:
	al = 8674671
	if g == 0 {
		goto R
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if am != 0 {
		goto S
	}
	ar = al
T:
	K = ar
	L = 0
i:
	m.StepsLeft = a - 1
	aY = Fn17569(m, L)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	a0 = Fn17569(m, aZ)
	b = m.M
	a = m.StepsLeft
	as = aY - a0
U:
	if as != 0 {
		goto F
	}
	at = 8891289
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if au != 0 {
		goto V
	}
	ay = at
W:
	R = ay
	S = 0
j:
	m.StepsLeft = a - 1
	a3 = Fn17569(m, S)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	m.StepsLeft = a - 1
	a5 = Fn17569(m, a4)
	b = m.M
	a = m.StepsLeft
	az = a3 - a5
	if az == 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l0+g+3))))
	if base.B2i32(aA == 0)|base.B2i32(aA == 47) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	aB = 0
	m.StepsLeft = a - 1
	Fn3062(m, 12934240, aB, l2, 2, 1, 44, 8513481, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	d = aB
	goto a
X:
	if l0 == 0 {
		f = i
		goto c
	}
	goto e
w:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(y+2))))
	if aO == 47 {
		goto X
	}
	goto x
z:
	C = 1
	ae = ab - C
	if ae != 0 {
		A = A + C
		B = B + C
		ab = ae
		goto y
	}
	af = 0
	goto A
H:
	aP = *(*int32)(unsafe.Add(b, uint32(ag)))
	g = e
	h = aP
	n = l0
	goto Q
b:
	m.StepsLeft = a
	return 0
J:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(aS)
	k = k + 1
	goto I
K:
	aT = *(*int32)(unsafe.Add(b, uint32(ah)))
	ak = e
	E = l0
	F = aT
	goto P
L:
	l = ai
	goto M
N:
	base.MemoryCopy(m, c - -64, l0, l)
	goto O
R:
	as = 0
	goto U
S:
	an = 1
	G = n + an
	o = al
	H = g - an
	p = am
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	ao = 0
	if base.B2i32(I == ao)|base.B2i32(H == ao) != 0 {
		K = o
		L = p
		goto i
	}
	if p != I {
		goto Z
	}
aa:
	J = 1
	ap = o + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aq != 0 {
		G = G + J
		o = ap
		H = H - J
		p = aq
		goto Y
	}
	ar = ap
	goto T
Z:
	m.StepsLeft = a - 1
	aW = Fn17569(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn17569(m, I)
	b = m.M
	a = m.StepsLeft
	if aW != aX {
		K = o
		L = p
		goto i
	}
	goto aa
k:
	if l1 == 0 {
		f = h
		goto c
	}
	if az != 0 {
		goto ab
	}
	aC = 12
ac:
	v = aC + g + l0 + 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aD = v + 1
	if a7 == 47 {
		v = aD
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aD - 2
	f = h
	goto c
V:
	N = l0 + 1
	q = at
	O = 16
	r = au
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = 0
	if base.B2i32(P == av)|base.B2i32(O == av) != 0 {
		R = q
		S = r
		goto j
	}
	if r != P {
		goto af
	}
ag:
	Q = 1
	aw = q + Q
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ax != 0 {
		N = N + Q
		q = aw
		O = O - Q
		r = ax
		goto ae
	}
	ay = aw
	goto W
af:
	m.StepsLeft = a - 1
	a1 = Fn17569(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn17569(m, P)
	b = m.M
	a = m.StepsLeft
	if a1 != a2 {
		R = q
		S = r
		goto j
	}
	goto ag
ab:
	aC = 1
	goto ac
B:
	d = 12934240
	goto a
f:
	X = 0
	goto D
E:
	be = *(*int32)(unsafe.Add(b, uint32(X)))
	d = be
	goto a
G:
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	if (bi|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	if bj&1 != 0 {
		d = h
		goto a
	}
	Y = 0
	if l2&8 == Y {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8887585, c+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	d = Y
	goto a
o:
	aL = 0
	goto p
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, n, t, u, R, i, j, v, w, x, y, d, z, f, S, A int32
	var o, B, T, U, V, W, C, X, Y, Z, aa, ab, g, ac, ad, ae int32
	var af, ag, D, ah, ai, aj, p, ak, al, E, am, c, k, an, ao, ap int32
	var aq, ar, F, G, as, e, at, au, av, H, aw, I, ax, ay, J, az int32
	var l, aA, aB, aC, K, h, aD, aE, aF, L, aG, aH, q, aI, aJ, r int32
	var N, aK, aL, aM, aN, s, aO, O, aP, P, aQ, aR, aS int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if t == 12 {
		goto j
	}
	i = n
	j = t
k:
	if j == 7 {
		goto l
	}
	if j == 10 {
		goto m
	}
	y = j
	d = i
n:
	z = y & 255
	switch z - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(z) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3465(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4651(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS + 56
j:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	i = u
	j = R
	goto k
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(an) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn4538(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aq&64 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar - 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = l0 + F
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as != 0 {
		l = G
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = av
s:
	m.StepsLeft = b - 1
	Fn3275(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 13434128
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&64 != 0 {
		l = I
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4570(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
l:
	c = i
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x == 7 {
		c = w
		goto c
	}
	y = x
	d = w
	goto n
f:
	m.StepsLeft = b - 1
	Fn3463(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4374(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn3275(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 13434128
	goto f
o:
	m.StepsLeft = b - 1
	Fn3474(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 0 {
		goto t
	}
	if B != 10 {
		p = o
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T + 8
	goto f
a:
	m.StepsLeft = b
	return 0
q:
	if j != 10 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn3272(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	g = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ad != 2 {
		c = d
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	m.StepsLeft = b - 1
	Fn3257(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aB == 10 {
		goto u
	}
	K = l
v:
	m.StepsLeft = b - 1
	h = Fn4556(m, aA, K)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aF != 0 {
		goto x
	}
y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aJ
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	goto b
r:
	H = F
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aC + 8
	goto v
w:
	m.StepsLeft = b - 1
	Fn3265(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
x:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	goto y
}
func Fn3535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, z, A, T, p, i, B, C, D, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, E, ac, ad, ae, g, e, af, F, ag, ah, ai int32
	var aj, h, ak, j, al, k, r, G, am, an, f, ao, s, H, ap, aq int32
	var l, ar, as, at, au, n, av, t, aw, ax, u, I, ay, az, aA, v int32
	var aB, J, aC, K, aD, aE, aF, aG, w, aH, L, aI, N, aJ, aK, aL int32
	var aM, aN, x, aO, O, aP, P, aQ, aR, aS, y, aT, Q, aU, R, aV int32
	var aW, aX int32
	_ = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if z == 12 {
		goto l
	}
	p = z
	i = o
m:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto n
	}
o:
	if q&255 == 8 {
		goto p
	}
	if uint32(q&255) <= 2 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3533(m, d, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aF&6 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aI - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4651(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4651(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aT == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aU - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4651(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	p = T
	i = A
	goto m
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3536(m, h, l0+ak, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto r
	}
	if r != 8 {
		goto s
	}
	G = l0 + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		f = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn3275(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 13434128
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao != 10 {
		l = j
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	H = s + 8
	ap = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ap == 0 {
		l = H
		goto j
	}
	m.StepsLeft = b - 1
	Fn3525(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = H
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ax
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if I&65280 == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aB == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4651(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(af) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	F = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		h = F
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aj
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		g = C
		goto f
	}
	q = D
	d = C
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3532(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	c = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		h = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	m.StepsLeft = b - 1
	Fn3257(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
u:
	h = e
	goto c
r:
	f = l0 + k
	goto d
s:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = l
	goto t
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, y, z, T, p, i, A, B, C, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, D, ac, E, F, ad, ae, G, af, g, e, ag int32
	var H, ah, ai, aj, ak, h, al, j, am, k, r, I, an, ao, f, ap int32
	var s, J, aq, ar, l, as, at, au, av, n, aw, t, ax, ay, u, K int32
	var az, aA, aB, v, aC, L, aD, N, aE, aF, aG, aH, w, aI, O, aJ int32
	var P, aK, aL, aM, aN, aO, x, aP, Q, aQ, R, aR, aS, aT int32
	_ = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 12 {
		goto k
	}
	p = y
	i = o
l:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto m
	}
n:
	if q&255 == 8 {
		goto o
	}
	if uint32(q&255) <= 2 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3275(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 13434128
r:
	m.StepsLeft = b - 1
	Fn3533(m, d, G, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aI == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4651(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aP == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4651(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = T
	i = z
	goto l
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3536(m, h, l0+al, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto s
	}
	if r != 8 {
		goto t
	}
	I = l0 + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an != 0 {
		f = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn3275(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 13434128
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	J = s + 8
	aq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aq == 0 {
		l = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn3525(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = J
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ay
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if K&65280 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
j:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4651(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	H = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		h = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ak
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto f
	}
	q = C
	d = B
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3532(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		h = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	m.StepsLeft = b - 1
	Fn3257(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	G = F
	goto r
v:
	h = e
	goto c
s:
	f = l0 + k
	goto d
t:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
	goto u
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, c, F, ah, p, G, H, ai, q, I, J, aj, K, d int32
	var ak, f, al, r, g, am, e, L, N, an, s, ao, ap, aq, ar, as int32
	var t, at, u, au, O, av, aw, ax, ay, h, P, az, aA, Q, R, aB int32
	var v, j, w, S, aC, T, x, U, l, n, aD, V, aE, aF, W, y int32
	var X, z, A, Y, aG, aH, B, aI, aJ, aK, i, aL, aM, o, aN, aO int32
	var aP, aQ, Z, aa, aR, ab, aS, C, aT, ac, aU, k, aV, D, E, aW int32
	var ad, aX, aY, aZ int32
	var a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ag
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ah
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if G == 12 {
		goto l
	}
	q = p
	I = G
m:
	switch I - 8 {
	case 0:
		K = q
		goto d
	default:
	case 2:
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if aS == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 12 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if ad&65280 == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
f:
	m.StepsLeft = b - 1
	Fn4651(m, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 28
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ae + af
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == al {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = b - 1
	B = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 5, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if B == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Z == 15 {
		goto p
	}
	if Z != 0 {
		aa = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aj != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	q = H
	I = ai
	goto m
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto s
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto t
	}
	v = h
u:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w+(S|aC)<<2)))
	if T == -1 {
		goto h
	}
	x = T + w
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == j {
		z = x
		goto i
	}
	l = x
	n = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aD != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aE {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn17657(m, n+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		z = l
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto h
	}
	y = W + w
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != j {
		l = y
		n = X
		goto v
	}
	z = y
i:
	A = z
w:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
s:
	g = r + d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if am == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto x
	}
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at == 8 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3241(m, e, 8400380)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
x:
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	if N == 0 {
		goto C
	}
	s = N
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == ao {
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ap&8 == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	as = Fn4397(m, ar, s)
	a = m.M
	b = m.StepsLeft
	t = as
k:
	if t != 0 {
		goto a
	}
	goto y
C:
	m.StepsLeft = b - 1
	an = Fn3204(m)
	a = m.M
	b = m.StepsLeft
	s = an
	goto D
E:
	t = 1
	goto k
F:
	t = 0
	goto k
z:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if O&65280 == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
	goto a
A:
	m.StepsLeft = b - 1
	Fn3239(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = aA
H:
	m.StepsLeft = b - 1
	R = Fn4538(m, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	v = R
	goto u
G:
	Q = h
	goto H
h:
	A = 0
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	i = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if c == i {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aQ == 0 {
		aa = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aM != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if aN != 1 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(i))) = a0
	m.StepsLeft = b - 1
	Fn4980(m, o)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, A, n, i, B, s, C, D, aa, o, ab, h, c, ac, E, F int32
	var g, ad, t, ae, af, G, ag, j, d, ah, H, ai, I, aj, ak, al int32
	var am, e, an, ao, ap, aq, J, ar, u, as, at, K, au, av, aw, L int32
	var ax, ay, az, N, aA, aB, aC, v, aD, p, aE, aF, O, aG, aH, P int32
	var w, aI, aJ, Q, aK, R, aL, S, aM, q, x, aN, T, k, U, aO int32
	var V, aP, W, X, Y, y, aQ, l, z, aR, r, f int32
	Z = m.G0
	A = 16
	n = Z - A
	m.G0 = n
	i = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto j
	}
	C = s - 1
	D = C + i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aa != 58 {
		s = C
		goto i
	}
	o = D
k:
	if uint32(o) <= uint32(i) {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if ab != 58 {
		goto c
	}
	h = o + (i ^ -1)
	m.StepsLeft = b - 1
	c = Fn4984(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	E = c + 16
	if h != 0 {
		goto l
	}
m:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(F)
	m.StepsLeft = b - 1
	g = Fn3224(m, c, F, 512)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	j = B - h - 2
	m.StepsLeft = b - 1
	d = Fn4984(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = d + 16
	if j != 0 {
		goto o
	}
p:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H))) = uint8(ai)
	I = *(*int32)(unsafe.Add(a, uint32(g)+260))
	if I != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	al = Fn4434(m, g, d, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
r:
	if e == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	N = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&16 == 0 {
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if P != 2 {
		T = P
		k = e
		U = g
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w&1 != 0 {
		goto v
	}
	Q = w
w:
	if Q != 0 {
		q = e
		x = g
		goto f
	}
	m.StepsLeft = b - 1
	Fn3287(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = e
	x = g
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = aN
	k = q
	U = x
u:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+44))
	V = l1 + aO + 3
	if T != 1 {
		goto x
	}
	Y = V
y:
	y = Y << 4
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(aQ-l) < uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l + y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 33554432
	r = l
A:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	f = r
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	R = Fn3285(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if R != 0 {
		q = R
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	S = 0
	m.StepsLeft = b - 1
	Fn4475(m, S, 8917053, n)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = S
	goto b
j:
	o = 0
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, E, i, h)
	goto m
n:
	t = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		f = t
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	G = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		f = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = t
	goto b
o:
	base.MemoryCopy(m, H, h+i+2, j)
	goto p
q:
	m.StepsLeft = b - 1
	aj = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto r
s:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == 0 {
		goto B
	}
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	u = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		f = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		f = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = u
	goto b
B:
	m.StepsLeft = b - 1
	Fn3262(m, g, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	m.StepsLeft = b - 1
	Fn3263(m, e)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aD&4 == v {
		f = v
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aE&64 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aF - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4427(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = v
	goto b
v:
	aI = *(*int32)(unsafe.Add(a, _consts[26]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+w)))
	Q = aJ
	goto w
x:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+60))
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(W) < uint32(l1) {
		goto D
	}
	X = l1
E:
	Y = aP + V - X
	goto y
D:
	X = W
	goto E
z:
	m.StepsLeft = b - 1
	z = Fn3230(m, y)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 33816576
	r = z
	goto A
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, U, V, W, X, Y, Z, aa, ab, s, f, ac, k, j, g int32
	var ad, ae, t, af, ag, u, l, v, ah, w, h, x, y, z, A, B int32
	var C, D, E, F, ai, aj, G, n, H, I, o, ak, al, J, am, an int32
	var K, ao, ap, aq, ar, L, i, N, as, O, at, P, au, av, Q, p int32
	var aw, ax, ay, e, q, az, aA, aB, R, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, r, aP, S, T int32
	var aQ int64
	_, _, _, _, _ = ay, aD, aF, aJ, aL
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if V&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3252(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if L != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&134479872 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
b:
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	if aO != 0 {
		goto l
	}
	T = l1 + 28
m:
	m.StepsLeft = b
	return T
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, c, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aq == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[27])) = l0
	goto d
a:
	m.StepsLeft = b
	return 0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ac) < uint32(f) {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aj&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f*28
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(f) < uint32(G) {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto t
	}
	J = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return am | 1
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ad&1 == 0 {
		goto v
	}
w:
	t = k << 4
	af = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = af + ag
	if g == u {
		goto x
	}
	h = c + t
	x = 0
	y = g - k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = h + (u-g)<<4
	A = 40
	B = h + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = C
	D = 32
	aQ = *(*int64)(unsafe.Add(a, uint32(h+D)))
	*(*int64)(unsafe.Add(a, uint32(z+D))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	E = x | C
	F = y + 1
	if F != 0 {
		h = h - 16
		x = E
		y = F
		goto y
	}
	if E&65280 == 0 {
		goto f
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai | 524288
f:
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + g*28
	goto w
x:
	l = c + t + 41
	v = g - k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto z
	}
	w = v + 1
	if w != 0 {
		l = l - 16
		v = w
		goto A
	}
	goto f
r:
	n = f<<4 + c + 56
	H = f - G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	I = H + 1
	if I != 0 {
		n = n + 16
		H = I
		goto B
	}
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto u
o:
	m.StepsLeft = b - 1
	Fn3284(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
i:
	i = c + 48
	N = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if as == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4651(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	Q = N - 1
	if Q != 0 {
		i = i + 16
		N = Q
		goto C
	}
	goto j
k:
	if p&134217728 != 0 {
		goto D
	}
E:
	if p&262144 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3292(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	ay = 13434440
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[25])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[24])) = aA
	*(*int32)(unsafe.Add(a, _consts[29])) = q
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = aB - e
	if R == 16384 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	if 31 < uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	if R == aI {
		aJ = 13435548
		aK = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int32)(unsafe.Add(a, _consts[32])) = e
		aL = 13435552
		aM = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, _consts[30])) = aM + 1
		goto b
	}
h:
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	if 31 < uint32(aC) {
		goto h
	}
	aD = 13435556
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	aF = 13435560
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aG + 1
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aP == 149 {
		T = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = r
	S = 13434816
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.StepsLeft = b
	return S
}
func Fn4165(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, v, aa, ab, w, x, ac, ad, ae, f, af int32
	var y, ag, z, A, ah, ai, i, o, B, aj, C, p, D, j, k, ak int32
	var E, al, am, F, q, G, r, s, c, an, H, I, ao, ap, aq, J int32
	var K, L, N, O, ar, as, at, au, P, av, aw, ax, ay, t, Q, R int32
	var az, aA, aB, aC, aD, aE, aF, aG, u, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, S, h, l, aV, aW, n, T, U, V int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, g int32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == aa {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if af&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if y == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	z = *(*int32)(unsafe.Add(a, uint32(ag+y)))
	if z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ah = Fn712(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = ah
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|aj)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == f {
		r = p
		goto h
	}
	j = p
	k = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ak != B) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != al {
		goto i
	}
	m.StepsLeft = b - 1
	am = Fn17657(m, k+16, f+16, E)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		r = j
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != f {
		j = q
		k = G
		goto o
	}
	r = q
h:
	s = r
p:
	if s == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1 != 0 {
		goto r
	}
	if I&4 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aq = Fn4425(m, ap, H)
	a = m.M
	b = m.StepsLeft
	J = aq
t:
	K = J
u:
	if K == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P&2 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = t & 2048
	R = 0
	if base.B2i32(Q == R)|t&16 == R {
		goto x
	}
	u = P
y:
	if u&268435456 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aH == 0)|u&4096 != 0 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn715(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aM
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8784753, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a4
	goto b
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aW
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if T&65280 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&15 != 8 {
		goto A
	}
	V = 0
B:
	if V == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4656(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
k:
	ab = *(*int32)(unsafe.Add(a, uint32(v+4)))
	h = ab
	goto d
l:
	m.StepsLeft = b - 1
	Fn3240(m, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = ae
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	i = d + 132
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		i = A
		goto f
	}
	goto n
g:
	s = 0
	goto p
r:
	J = 1
	goto t
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = base.B2i32(ao == H)
	goto u
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&4 != 0 {
		goto D
	}
	N = 8724178
E:
	if L&1 != 0 {
		goto F
	}
	O = N
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8784619, e+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = au
	goto b
D:
	N = 8644962
	goto E
F:
	O = 8758836
	goto G
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8397534, e+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ay
	goto b
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA == 2 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn3255(m, c, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 2 {
		goto J
	}
K:
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	if aF != 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = aG
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t | 16
	goto I
J:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE & -17
	goto K
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aN != 11 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn714(m, c, f, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 0
		aS = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aS
		goto b
	}
L:
	if Q != 0 {
		h = c
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = aT + aU
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	h = c
	goto d
A:
	V = U & 128
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
	goto j
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, d, j, t, g, u, G, as, H, v, I, k, l, at int32
	var J, au, av, K, w, L, x, n, N, aw, O, P, ax, Q, ay, az int32
	var o, aA, aB, aC, R, aD, S, aE, T, U, p, aF, aG, h, V, aH int32
	var W, X, aI, Y, aJ, i, y, Z, aK, aa, z, ab, q, r, aL, ac int32
	var aM, aN, ad, A, ae, B, s, af, aO, ag, ah, aP, ai, aQ, aR, aj int32
	var C, D, E, aS, ak, aT, al, aU, aV, aW, am, an, aX, aY, F, aZ int32
	var ao, ap, a0, a1, a2, e, a3, a4, c int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 6 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto p
	}
	if uint32(t) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aj
	D = aR * 24
	E = aj + 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	aT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aT&64 != 0 {
		goto s
	}
	al = 262
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	m.StepsLeft = b - 1
	aU = Fn4708(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	if aW != 0 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 18 {
		goto u
	}
	if am == 34 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 3
	c = l1 + 28
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	a3 = Fn3298(m, l0, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	c = a3
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u+(G|as)<<2)))
	if H == -1 {
		goto i
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == g {
		x = v
		goto j
	}
	k = v
	l = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != G) != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != au {
		goto k
	}
	m.StepsLeft = b - 1
	av = Fn17657(m, l+16, g+16, J)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto i
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != g {
		k = w
		l = L
		goto w
	}
	x = w
j:
	n = x
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 18 {
		goto y
	}
	if n != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ax != 1 {
		c = P
		goto a
	}
	e = P
	goto b
i:
	n = 0
	goto x
A:
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ay == 1 {
		e = Q
		goto b
	}
	c = Q
	goto a
y:
	if N == 34 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto C
	}
	O = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = O
	c = l1 + 28
	goto a
C:
	O = 3
	goto D
z:
	c = l1 + 56
	goto a
B:
	c = l1 + 56
	goto a
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a2
	goto a
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if a0 == 1 {
		e = ap
		goto b
	}
	c = ap
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto e
p:
	if t != 4 {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA&4 != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = S + (aE|o)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto c
	}
	p = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aF {
		goto I
	}
J:
	T = p + 12
	goto H
K:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto L
	}
	if h != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aI == 1 {
		e = X
		goto b
	}
	c = X
	goto a
d:
	goto K
c:
	h = 0
	goto d
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aB) <= uint32(o) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aC + o<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		h = R
		goto d
	}
	goto c
I:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aG == 0 {
		h = p
		goto d
	}
	goto J
N:
	if h == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aJ == 1 {
		e = Y
		goto b
	}
	c = Y
	goto a
L:
	if V == 34 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto P
	}
	W = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = W
	c = l1 + 28
	goto a
P:
	W = 3
	goto Q
M:
	c = l1 + 56
	goto a
O:
	c = l1 + 56
	goto a
q:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y+(Z|aK)<<2)))
	if aa == -1 {
		goto l
	}
	z = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == i {
		B = z
		goto m
	}
	q = z
	r = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aL != Z) != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aM {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn17657(m, r+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = q
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto l
	}
	A = ad + y
	ae = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ae != i {
		q = A
		r = ae
		goto R
	}
	B = A
m:
	s = B
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto T
	}
	if s != 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aP == 1 {
		e = ah
		goto b
	}
	c = ah
	goto a
l:
	s = 0
	goto S
V:
	if s == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aQ == 1 {
		e = ai
		goto b
	}
	c = ai
	goto a
T:
	if af == 34 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto X
	}
	ag = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = ag
	c = l1 + 28
	goto a
X:
	ag = 3
	goto Y
U:
	c = l1 + 56
	goto a
W:
	c = l1 + 56
	goto a
u:
	c = l1 + 56
	goto a
f:
	F = 24
	C = C + F
	D = D - F
	E = E + F
	goto r
s:
	al = 6
	goto t
g:
	m.StepsLeft = b
	return 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aX == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 2
	c = l1 + 28
	goto a
E:
	if ao != 34 {
		goto Z
	}
	c = l1 + 56
	goto a
}
func Fn4448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, aX, af, aY, r, c, f, aZ, a0, ag, a1, a2, a3, a4, a5, o int32
	var C, a6, s, i, a7, a8, a9, ba, D, E, F, ah, ai, bb, aj, G int32
	var H, t, I, ak, bc, al, am, J, K, bd, an, be, ao, ap, aq, ar int32
	var bf, g, d, u, bg, bh, as, bi, bj, bk, bl, bm, p, L, bn, v int32
	var j, bo, bp, bq, br, N, O, P, at, au, bs, av, Q, R, w, S int32
	var aw, bt, ax, ay, T, U, az, bu, aA, aB, aC, aD, bv, e, bw, x int32
	var aE, bx, by, aF, bz, bA, bB, bC, bD, q, V, bE, y, k, bF, bG int32
	var bH, bI, W, X, Y, aG, aH, bJ, aI, Z, aa, z, ab, aJ, bK, aK int32
	var aL, ac, ad, aM, bL, aN, aO, aP, aQ, bM, h, aR, aS, ae, aT, aU int32
	var A, aV, B, aW, l int32
	n = 1612824704
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aX != 0 {
		l = n
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af != 2 {
		goto h
	}
	if l1 == 0 {
		l = n
		goto d
	}
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if aY&16 != 0 {
		l = n
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f != 0 {
		goto j
	}
	ag = 0
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if a1 == 1 {
		goto l
	}
	ap = -486539265
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aq == 0 {
		g = f
		d = ap
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ar < 0 {
		g = f
		d = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq+ar*24)))
	g = f
	d = bf
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto m
	}
	as = 0
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+25)))
	if bi == 1 {
		goto o
	}
	aB = -486539265
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aC == 0 {
		e = aB
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(as)))
	if aD < 0 {
		e = aB
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+aD*24)))
	e = bv
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bw == 3 {
		goto p
	}
	aR = 0
q:
	if e&64 != 0 {
		goto r
	}
	aS = 1073741952
s:
	if d&64 != 0 {
		goto t
	}
	ae = 1073741952
u:
	aT = ae | 32768
	if aR != 0 {
		goto v
	}
	aU = ae
w:
	if (e|d)&96 != 0 {
		goto x
	}
	A = aU
y:
	if e&991 != 0 {
		goto z
	}
	aV = A
A:
	if d&991 != 0 {
		goto B
	}
	B = A
C:
	if B&114688 != 0 {
		goto D
	}
	aW = B
E:
	l = aW
d:
	m.StepsLeft = b
	return l
h:
	if l1 == 0 {
		l = n
		goto d
	}
	if af == 3 {
		goto i
	}
	l = n
	goto d
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a0 = base.I32_div_s(r-aZ, int32(28))
	ag = f + a0*36
	goto k
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if a2&2 != 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a4 + a5<<4
G:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch C - 7 {
	case 0:
		goto H
	default:
	case 4:
		g = f
		d = -521143298
		goto a
	}
	an = int32(1) << (uint(C) % 32)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if be != 0 {
		g = f
		d = an
		goto a
	}
	if C == 6 {
		goto I
	}
	ao = an
J:
	g = f
	d = ao
	goto a
H:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a6 != 0 {
		goto K
	}
	s = -2147483520
L:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a7 == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a8&4 != 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = bb * 24
	H = aj
	t = s
	I = aj + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		K = t
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		goto P
	}
	am = t
Q:
	J = 24
	G = G - J
	H = H + J
	t = am
	I = I + J
	goto O
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a3
	goto G
R:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = bd
	d = K
	goto a
K:
	s = -1073741696
	goto L
e:
	goto R
M:
	K = s | 536870912
	goto e
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	D = a9 << 4
	E = ba
	F = s | 2097152
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		K = F
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ah != 0 {
		goto T
	}
	ai = 0
U:
	D = D - 16
	E = E + 16
	F = F | ai
	goto S
T:
	ai = int32(1024) << (uint(ah) % 32)
	goto U
P:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc != 0 {
		goto V
	}
	al = 4194304
W:
	am = int32(int64(int32(1024)<<(uint(ak)%32))|int64(al)) | t
	goto Q
V:
	al = 8388608
	goto W
I:
	ao = -2147483584
	goto J
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bh = base.I32_div_s(u-bg, int32(28))
	as = g + bh*36
	goto n
o:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bj&2 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bl + bm<<4
Y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch L - 7 {
	case 0:
		goto Z
	default:
	case 4:
		e = -521143298
		goto b
	}
	az = int32(1) << (uint(L) % 32)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bu != 0 {
		e = az
		goto b
	}
	if L == 6 {
		goto aa
	}
	aA = az
ab:
	e = aA
	goto b
Z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bn != 0 {
		goto ac
	}
	v = -2147483520
ad:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bo == 0 {
		goto ae
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp&4 != 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Q = bs * 24
	R = av
	w = v
	S = av + 20
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		U = w
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aw != 0 {
		goto ah
	}
	ay = w
ai:
	T = 24
	Q = Q - T
	R = R + T
	w = ay
	S = S + T
	goto ag
X:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bk
	goto Y
aj:
	e = U
	goto b
ac:
	v = -1073741696
	goto ad
f:
	goto aj
ae:
	U = v | 536870912
	goto f
af:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	N = bq << 4
	O = br
	P = v | 2097152
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		U = P
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if at != 0 {
		goto al
	}
	au = 0
am:
	N = N - 16
	O = O + 16
	P = P | au
	goto ak
al:
	au = int32(1024) << (uint(at) % 32)
	goto am
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if bt != 0 {
		goto an
	}
	ax = 4194304
ao:
	ay = int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax)) | w
	goto ai
an:
	ax = 8388608
	goto ao
aa:
	aA = -2147483584
	goto ab
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto ap
	}
	aF = 0
aq:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if bz == 1 {
		goto ar
	}
	aO = -486539265
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aP == 0 {
		h = aO
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aQ < 0 {
		h = aO
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+aQ*24)))
	h = bM
c:
	aR = base.B2i32(h&96 != 0)
	goto q
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = base.I32_div_s(x-bx, int32(28))
	aF = aE + by*36
	goto aq
ar:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bA&2 != 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bC + bD<<4
at:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch V - 7 {
	case 0:
		goto au
	default:
	case 4:
		h = -521143298
		goto c
	}
	aM = int32(1) << (uint(V) % 32)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bL != 0 {
		h = aM
		goto c
	}
	if V == 6 {
		goto av
	}
	aN = aM
aw:
	h = aN
	goto c
au:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bE != 0 {
		goto ax
	}
	y = -2147483520
ay:
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bF == 0 {
		goto az
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bG&4 != 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = bJ * 24
	aa = aI
	z = y
	ab = aI + 20
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		ad = z
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aJ != 0 {
		goto aC
	}
	aL = z
aD:
	ac = 24
	Z = Z - ac
	aa = aa + ac
	z = aL
	ab = ab + ac
	goto aB
as:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bB
	goto at
aE:
	h = ad
	goto c
ax:
	y = -1073741696
	goto ay
g:
	goto aE
az:
	ad = y | 536870912
	goto g
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = bH << 4
	X = bI
	Y = y | 2097152
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		ad = Y
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aG != 0 {
		goto aG
	}
	aH = 0
aH:
	W = W - 16
	X = X + 16
	Y = Y | aH
	goto aF
aG:
	aH = int32(1024) << (uint(aG) % 32)
	goto aH
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK != 0 {
		goto aI
	}
	aK = 4194304
aJ:
	aL = int32(int64(int32(1024)<<(uint(aJ)%32))|int64(aK)) | z
	goto aD
aI:
	aK = 8388608
	goto aJ
av:
	aN = -2147483584
	goto aw
r:
	aS = 1073856640
	goto s
t:
	ae = aS
	goto u
v:
	aU = aT
	goto w
x:
	A = aT
	goto y
z:
	aV = A | 16384
	goto A
B:
	B = aV
	goto C
D:
	aW = B | 2097152
	goto E
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, g, p, K, L, N, O, c, P, Q, d, q, R, r, i, s int32
	var l, S, T, U, t, V, u, W, X, Y, Z, aa, v, ab, ac, ad int32
	var ae, af, ag, w, ah, x, y, ai, aj, z, ak, al, am, an, ao, ap int32
	var A, aq, B, ar, j, k, n, h, as, C, e, D, at, o, au, av int32
	var aw, ax, E, ay, F, G, az, H, aA, I, aB, aC, f int32
	J = m.G0
	g = J - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L != 4 {
		c = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | N
d:
	f = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 10 {
		goto l
	}
	d = l2
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if q != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = 0
		goto b
	}
e:
	m.StepsLeft = b - 1
	ad = Fn4660(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if af != 1 {
		x = ad
		goto i
	}
	m.StepsLeft = b - 1
	Fn4681(m, 8388871, c, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Q + 8
	goto m
f:
	m.StepsLeft = b - 1
	h = Fn4984(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	e = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(e) < uint32(at) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay - e + 1
	if F != 0 {
		goto r
	}
s:
	if l0 != c {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4936(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto d
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aq
u:
	if l0 == c {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | x
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ah
	goto i
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(i) < uint32(l) {
		goto x
	}
	if i != 1 {
		goto y
	}
	if l != 1 {
		j = c
		k = i
		n = d
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4936(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto d
x:
	j = d
	k = l
	n = c
	goto f
y:
	j = c
	k = i
	n = d
	goto f
a:
	m.StepsLeft = b
	return 0
t:
	if y != 8 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	am = Fn4660(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ao != 1 {
		B = am
		goto u
	}
	m.StepsLeft = b - 1
	Fn4681(m, 8388871, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = A
	goto b
v:
	m.StepsLeft = b - 1
	Fn4652(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
q:
	o = 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+D+o))))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+e+o))))
	ax = au | aw
	*(*uint8)(unsafe.Add(a, uint32(e+h+o))) = uint8(ax)
	e = e + 1
	goto p
r:
	G = 16
	base.MemoryCopy(m, e+h+G, E+e+G, F)
	goto s
}
func Fn4727(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, b, D, h, i, j, E, F, G, H, I, J, K, k, L int32
	var l, N, O, n, P, o, Q, p, R, S, e, T, U, V, W, q int32
	var X, r, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, t, u, ai int32
	var aj, ak, al, am, an, v, ao, w, x, ap, aq, ar, as, at, y, z int32
	var au, A, g, av, aw, ax, ay, B, f, az int32
	var aA, aB float64
	var aC, aD, aE int64
	C = m.G0
	d = C - 32
	m.G0 = d
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch D - 2 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5, 7:
		goto e
	case 6:
		goto m
	case 8:
		goto n
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4469(m, 2, 8801014, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		goto q
	}
	A = b
	g = y
r:
	switch g {
	case 0:
		B = 8596925
		goto f
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = c - 1
	ay = Fn668(m, g)
	a = m.M
	c = m.StepsLeft
	f = ay
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = c - 1
	Fn4477(m, 8505426, d)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
e:
	goto p
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if ai != 0 {
		goto v
	}
	w = t
	x = u
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+72))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, w, d+8, 19)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ah + 8
	goto d
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4469(m, 2, 8800926, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	I = Fn4726(m, j, d+28, d+8)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	switch I - 4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	Fn4469(m, 8192, 8729024, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto D
	}
	s = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto a
k:
	aA = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aA, float64(-1))
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h - 1
	if i < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
x:
	m.StepsLeft = c - 1
	Fn4469(m, 8192, 8758432, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	m.StepsLeft = c
	return
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4936(m, R)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4936(m, N)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = n - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	r = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn4936(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn17682(m, e)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	s = 6
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, d+8)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = v
	x = ao
	goto w
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	g = au
	goto r
f:
	f = B
	goto c
t:
	B = 8638543
	goto f
s:
	f = 8651226
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn4767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aw, a0, a1, a2, ax, ay, a3, x, l, a4, a5, a6, a7, a8, n int32
	var a9, y, ba, az, bb, aA, bc, u, bd, be, bf, bg, o, d, bh, bi int32
	var bj, bk, bl, U, bm, bn, p, V, bo, bp, W, bq, br, bs, X, Y int32
	var bt, z, bu, bv, Z, bw, bx, by, bz, aa, bA, bB, bC, bD, ab, bE int32
	var bF, bG, bH, ac, bI, bJ, bK, bL, ad, bM, bN, bO, bP, ae, bQ, bR int32
	var bS, bT, af, aB, ag, bU, bV, bW, bX, ah, bY, bZ, b0, b1, ai, b2 int32
	var b3, b4, b5, c, f, e, A, b6, B, aj, C, b7, D, ak, E, b8 int32
	var aC, F, al, G, b9, aD, g, h, v, ca, H, am, cb, aE, aF, aG int32
	var aH, an, aI, ao, q, r, I, aJ, cc, aK, aL, aM, J, cd, K, ap int32
	var L, ce, N, aq, O, cf, aN, P, ar, Q, cg, aO, i, j, w, ch int32
	var R, as, ci, aP, aQ, aR, aS, at, aT, au, s, t, S, aU, cj, aV int32
	var aW, aX, T, ck, aY, cl, aZ, cm, cn, co, cp, cq, av int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&524288 != 0 {
		goto q
	}
	if k&4194304 != 0 {
		goto r
	}
	if k&16777216 == 0 {
		o = 0
		d = k
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	be = Fn4769(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
	d = k
h:
	if d&262143 == 1022 {
		goto s
	}
	if d&32768 != 0 {
		goto t
	}
	Z = o
u:
	if d&4096 != 0 {
		goto v
	}
	aa = Z
w:
	if d&256 != 0 {
		goto x
	}
	ab = aa
y:
	if d&128 != 0 {
		goto z
	}
	ac = ab
A:
	if d&64 != 0 {
		goto B
	}
	ad = ac
C:
	if d&16 != 0 {
		goto D
	}
	ae = ad
E:
	if d&32 != 0 {
		goto F
	}
	af = ae
G:
	aB = 12
	if d&aB == aB {
		ag = 212
		goto k
	}
	if d&4 != 0 {
		ag = 240
		goto k
	}
	if d&8 == 0 {
		ah = af
		goto H
	}
	ag = 244
k:
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4770(m, af, bV, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = bW
H:
	if d&16384 != 0 {
		goto I
	}
	ai = ah
J:
	if d&131072 != 0 {
		goto K
	}
	c = ai
L:
	if d&2 == 0 {
		goto M
	}
	if c == 0 {
		goto l
	}
	f = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = 0
	if base.B2i32(f&3 == A)|base.B2i32(e == A) == A {
		goto N
	}
	g = f
	h = e
	v = base.B2i32(e != A)
d:
	if v == 0 {
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(124 == ca)|base.B2i32(uint32(h) < 4) == 0 {
		goto O
	}
	aI = g
	ao = h
P:
	if ao == 0 {
		goto m
	}
	q = aI
	r = ao
b:
	I = q
	aJ = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 124 == cc {
		goto R
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		I = I + aK
		aJ = aL
		goto Q
	}
m:
	aM = 0
S:
	J = 0
	if base.B2i32(f&3 == J)|base.B2i32(e == J) == J {
		goto T
	}
	i = f
	j = e
	w = base.B2i32(e != J)
e:
	if w == 0 {
		goto n
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(38 == ch)|base.B2i32(uint32(j) < 4) == 0 {
		goto U
	}
	aT = i
	au = j
V:
	if au == 0 {
		goto n
	}
	s = aT
	t = au
c:
	S = s
	aU = t
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 38 == cj {
		goto X
	}
	aV = 1
	aW = aU - aV
	if aW != 0 {
		S = S + aV
		aU = aW
		goto W
	}
n:
	aX = 0
Y:
	if aM|aX != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn4503(m, 8830951, 1, f, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aY&64 != 0 {
		av = T
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cl - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		av = T
		goto i
	}
	if aY&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return T
q:
	aw = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a1 = Fn4768(m, aw, a0, aw)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		o = a1
		d = k
		goto h
	}
a:
	m.StepsLeft = b
	return 0
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	d = bg
	goto h
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = ax + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	x = 0
	l = ay
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay+a3<<3) <= uint32(l) {
		goto aa
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a4&8 != 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	n = Fn4769(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4770(m, x, n, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if az&64 != 0 {
		u = y
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		u = y
		goto f
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4936(m, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = y
f:
	x = u
	l = l + 8
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	a6 = Fn4768(m, x, a5, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = a6
	goto f
ad:
	m.StepsLeft = b - 1
	Fn17682(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	m.StepsLeft = b - 1
	bj = Fn4770(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[27]))
	p = bn
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bo == 8 {
		goto af
	}
	if V != 0 {
		X = V
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != 0 {
		goto ag
	}
ah:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	p = bs
	goto ae
g:
	m.StepsLeft = b - 1
	bu = Fn4770(m, o, z, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = bu
	goto u
p:
	if Y == 0 {
		z = U
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = bt
	goto g
o:
	Y = 0
	goto p
ai:
	Y = X
	goto p
j:
	goto ai
af:
	bp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = bp
	goto j
ag:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if br != 0 {
		X = 0
		goto j
	}
	goto ah
v:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+224))
	m.StepsLeft = b - 1
	by = Fn4770(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4770(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	m.StepsLeft = b - 1
	bG = Fn4770(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	m.StepsLeft = b - 1
	bK = Fn4770(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+216))
	m.StepsLeft = b - 1
	bO = Fn4770(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+220))
	m.StepsLeft = b - 1
	bS = Fn4770(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+232))
	m.StepsLeft = b - 1
	b0 = Fn4770(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+236))
	m.StepsLeft = b - 1
	b4 = Fn4770(m, ai, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b4
	goto L
M:
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return av
l:
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+248))
	m.StepsLeft = b - 1
	cp = Fn4770(m, c, co, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	av = cp
	goto i
N:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b6 == 124 {
		goto aj
	}
	B = e - 1
	aj = 0
	C = c + 17
	if base.B2i32(C&3 == aj)|base.B2i32(B == aj) != 0 {
		g = C
		h = B
		v = base.B2i32(B != aj)
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b7 == 124 {
		q = C
		r = B
		goto b
	}
	D = e - 2
	ak = 0
	E = c + 18
	if base.B2i32(E&3 == ak)|base.B2i32(D == ak) != 0 {
		g = E
		h = D
		v = base.B2i32(D != ak)
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b8 == 124 {
		q = E
		r = D
		goto b
	}
	aC = 3
	F = e - aC
	al = 0
	G = c + 19
	if base.B2i32(G&aC == al)|base.B2i32(F == al) != 0 {
		g = G
		h = F
		v = base.B2i32(F != al)
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b9 == 124 {
		q = G
		r = F
		goto b
	}
	aD = e - 4
	g = c + 20
	h = aD
	v = base.B2i32(aD != 0)
	goto d
aj:
	q = f
	r = e
	goto b
O:
	H = g
	am = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = cb ^ 2088533116
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		q = H
		r = am
		goto b
	}
	aG = 4
	aH = H + aG
	an = am - aG
	if 3 < uint32(an) {
		H = aH
		am = an
		goto ak
	}
	aI = aH
	ao = an
	goto P
R:
	aM = I
	goto S
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd == 38 {
		goto al
	}
	K = e - 1
	ap = 0
	L = c + 17
	if base.B2i32(L&3 == ap)|base.B2i32(K == ap) != 0 {
		i = L
		j = K
		w = base.B2i32(K != ap)
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ce == 38 {
		s = L
		t = K
		goto c
	}
	N = e - 2
	aq = 0
	O = c + 18
	if base.B2i32(O&3 == aq)|base.B2i32(N == aq) != 0 {
		i = O
		j = N
		w = base.B2i32(N != aq)
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 38 {
		s = O
		t = N
		goto c
	}
	aN = 3
	P = e - aN
	ar = 0
	Q = c + 19
	if base.B2i32(Q&aN == ar)|base.B2i32(P == ar) != 0 {
		i = Q
		j = P
		w = base.B2i32(P != ar)
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cg == 38 {
		s = Q
		t = P
		goto c
	}
	aO = e - 4
	i = c + 20
	j = aO
	w = base.B2i32(aO != 0)
	goto e
al:
	s = f
	t = e
	goto c
U:
	R = i
	as = j
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = ci ^ 640034342
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		s = R
		t = as
		goto c
	}
	aR = 4
	aS = R + aR
	at = as - aR
	if 3 < uint32(at) {
		R = aS
		as = at
		goto am
	}
	aT = aS
	au = at
	goto V
X:
	aX = S
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, f, g, F, c, G, H, h, i, o, p, q, j, r, s int32
	var I, J, k, l, t, u, v, n, w, x, y, d, z, K, L, N int32
	var O, P, A, B, C, Q, R, S, T, U, D, V, W, X int32
	E = m.G0
	e = E - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	c = Fn4798(m, g, F, e+15)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 24 {
		goto e
	}
f:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if I == 2 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 24 {
		goto b
	}
	k = g + 16
	l = 10623536
	t = 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
j:
	y = 13433972
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if z != 132 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto b
	}
	y = d + 8 + B<<2
	goto k
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.StepsLeft = b - 1
	Q = Fn4799(m, l0+8, c, C)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn4906(m, l0, c, (C^-1)&base.B2i32(V != 0), l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	h = c + 16
	i = 10623536
	o = 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto o
	}
	s = p - q
p:
	if s == 0 {
		goto j
	}
	goto f
o:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto n
	}
	s = 0
	goto p
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
l:
	if z != 281 {
		goto b
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	A = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	goto d
m:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn5532(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, Y, Z, d, aa, u, ab, ac, v, w, q, x, l, ad, f int32
	var ae, y, af, z, ag, ah, A, ai, aj, ak, al, am, g, B, an, C int32
	var ao, ap, aq, ar, D, as, at, E, au, F, av, G, n, H, I, r int32
	var o, J, aw, h, ax, K, ay, L, az, aA, N, aB, aC, aD, aE, aF int32
	var i, O, e, P, Q, R, s, S, p, aG, j, aH, T, aI, U, aJ int32
	var aK, V, aL, aM, aN, aO, aP, k, W, aQ, X, aR, aS, aT, aU, aV int32
	var aW int32
	t = 0
	if l1 == t {
		goto f
	}
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn5529(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Z - 1 {
	case 0, 8:
		goto l
	case 1, 2:
		goto b
	case 3:
		goto m
	default:
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto o
	}
p:
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto f
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if c != 0 {
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < H {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	m.StepsLeft = b
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au <= E {
		goto n
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == F {
		goto f
	}
	n = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 40 < aa {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(ab <= u) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ac
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		n = d
		goto g
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != 0 {
		goto v
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < w {
		goto x
	}
	C = v
y:
	ao = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
x:
	q = 0
	x = t
	l = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	if f == 0 {
		g = l
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 18 {
		g = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		g = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if af == 18 {
		g = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z != 0 {
		goto A
	}
B:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto C
	}
D:
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	g = am
c:
	B = x + 1
	if B < g {
		q = q + 4
		x = B
		l = g
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = an
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
s:
	as = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
q:
	I = 0
	r = I
	o = H
	J = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aw+r)))
	if h == 0 {
		i = o
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax != 18 {
		i = o
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		i = o
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ay == 18 {
		i = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != 0 {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N != 0 {
		goto H
	}
I:
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	i = aF
d:
	O = J + 1
	if O < i {
		r = r + 4
		o = i
		J = O
		goto E
	}
	goto r
F:
	az = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto I
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P != 0 {
		goto J
	}
K:
	aT = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
J:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Q {
		goto L
	}
	X = P
M:
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto K
L:
	R = 0
	s = R
	S = R
	p = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aG+s)))
	if j == 0 {
		k = p
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aH != 18 {
		k = p
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == 0 {
		k = p
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aI == 18 {
		k = p
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U != 0 {
		goto O
	}
P:
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != 0 {
		goto Q
	}
h:
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	k = aP
e:
	W = S + 1
	if W < k {
		s = s + 4
		S = W
		p = k
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aQ
	goto M
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
Q:
	aL = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ak, al, A, B, n, C, c, D, o, am, l, an, ao, ap, aq int32
	var p, q, r, s, E, ar, F, i, as, G, at, H, au, av, I, aw int32
	var ax, ay, az, J, K, d, aA, L, N, O, P, t, aB, aC, u, aD int32
	var aE, Q, v, R, S, aF, T, U, V, W, w, j, aG, e, aH, X int32
	var aI, Y, aJ, aK, Z, aL, aM, aN, aO, aP, f, aa, aQ, ab, aR, aS int32
	var ac, aT, aU, ad, ae, x, k, aV, g, aW, af, aX, ag, aY, aZ, ah int32
	var a0, a1, a2, a3, a4, h, ai, y, aj int32
	z = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak <= z {
		y = l0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = al
	n = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = n << 2
	c = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if base.B2i32(A <= 0) == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K < d {
		goto m
	}
	if d <= 0 {
		goto n
	}
	if 9999999 < uint32(d) {
		goto h
	}
	L = 10000000
	N = 1
	O = int32(uint32(d+N) >> (uint(N) % 32))
	if uint32(L-O) < uint32(d) {
		goto o
	}
	P = O + d
p:
	t = P
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	u = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aB, t<<2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = u
	v = aE
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(Q+v<<2))) = c
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(R+C))) = 0
	S = n + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < aF {
		B = R
		n = S
		goto j
	}
	y = l0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aj = y
s:
	m.StepsLeft = b
	return aj
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto t
	}
u:
	ac = 0
	aT = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad <= 0 {
		aj = ac
		goto s
	}
	ae = 0
	x = ac
	k = ad
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aV+x)))
	if g == 0 {
		h = k
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 18 {
		h = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af == 0 {
		h = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aX == 18 {
		h = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ag != 0 {
		goto w
	}
x:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ah != 0 {
		goto y
	}
i:
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = a4
c:
	ai = ae + 1
	if ai < h {
		ae = ai
		x = x + 4
		k = h
		goto v
	}
	y = 0
	goto g
k:
	D = A
	o = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(am+o)))
	if l == c {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if an != 18 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao != 18 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != aq {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == q {
		goto A
	}
	if p == 0 {
		goto B
	}
	if q == 0 {
		goto C
	}
	r = p
	s = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if E != ar {
		goto E
	}
	F = 1
	if E != 0 {
		r = r + F
		s = s + F
		goto D
	}
	i = 1
e:
	if i == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 18 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if at == 18 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto H
	}
I:
	ay = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
d:
	J = D - 1
	if J != 0 {
		D = J
		o = o + 4
		goto z
	}
	goto l
A:
	i = 1
	goto e
B:
	i = 0
	goto e
C:
	i = 0
	goto e
E:
	i = 0
	goto e
F:
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto G
	}
a:
	m.StepsLeft = b
	return 0
H:
	aw = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto I
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = aA
	v = K
	goto r
n:
	t = 10
	goto q
o:
	P = L
	goto p
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < U {
		goto J
	}
	ab = T
K:
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto u
J:
	V = 0
	W = V
	w = V
	j = U
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aG+w)))
	if e == 0 {
		f = j
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 18 {
		f = j
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		f = j
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aI == 18 {
		f = j
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 0 {
		goto M
	}
N:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aP
f:
	aa = W + 1
	if aa < f {
		W = aa
		w = w + 4
		j = f
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = aQ
	goto K
M:
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto N
O:
	aL = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto P
w:
	aY = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, B, e, g, ad, C, q, h, ae, D, E, r, F, s, G int32
	var H, t, u, af, ag, ah, v, ai, I, aj, ak, al, am, an, ao, f int32
	var ap, k, aq, J, ar, as, at, au, w, av, aw, x, ax, K, ay, l int32
	var az, aA, aB, aC, aD, aE, L, aF, aG, aH, i, N, O, aI, aJ, y int32
	var P, aK, Q, aL, aM, R, n, S, aN, aO, aP, aQ, T, aR, aS, aT int32
	var aU, U, aV, aW, z, V, A, W, aX, aY, X, aZ, Y, a0, j, a1 int32
	var Z, a2, a3, a4, a5, a6, aa, a7, a8, o, p, a9, ba, bb, bc, d int32
	var bd, be, bf, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = l1
	B = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = B
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == B {
		goto n
	}
	g = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	C = ad - 9
	if base.B2i32(23 < uint32(C))|base.B2i32(int32(1)<<(uint(C)%32)&8388627 == 0) != 0 {
		goto p
	}
	g = g + 1
	goto o
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return ab
m:
	ab = -1
	goto d
b:
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	be = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	bf = *(*int32)(unsafe.Add(b, uint32(bd+be<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = bf
	ab = d
	goto d
e:
	p = 0
	m.StepsLeft = a - 1
	Fn5828(m, l0, 1851, p, K, 8559026, o, p, p, p)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
f:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = bc
	goto b
g:
	m.StepsLeft = a - 1
	a7 = Fn5042(m, aa, 8909130)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = a7
	goto e
h:
	W = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = W
	m.StepsLeft = a - 1
	Fn5838(m, c+12, l0, W)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	X = Fn5042(m, aY, 8566662)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	m.StepsLeft = a - 1
	Y = Fn5042(m, X, 8980603)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	j = 0
	m.StepsLeft = a - 1
	Fn5829(m, l0, 2, 1852, j, j, Y, V, j, j, j)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Z != 0 {
		goto r
	}
s:
	if A != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = a6
	goto b
i:
	V = z
	A = z
	goto h
j:
	m.StepsLeft = a - 1
	aV = Fn5042(m, U, 8909130)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
	goto i
k:
	if u != -1 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn5826(m, l0, 8566883, 8922042)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = -1
	goto b
n:
	u = -1
	goto k
p:
	q = 1
	m.StepsLeft = a - 1
	h = Fn6073(m, g, -1, q)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == 0)|base.B2i32(g == h) != 0 {
		t = q
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ae == 58 {
		goto w
	}
	F = h
x:
	s = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	H = G - 9
	if base.B2i32(23 < uint32(H))|base.B2i32(int32(1)<<(uint(H)%32)&8388627 == 0) != 0 {
		goto z
	}
	s = s + 1
	goto y
c:
	u = t
	goto k
w:
	D = 1
	E = h + D
	m.StepsLeft = a - 1
	r = Fn6073(m, E, -1, D)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(r == 0)|base.B2i32(E == r) != 0 {
		t = q
		goto c
	}
	F = r
	goto x
z:
	t = base.B2i32(G&255 != 0)
	goto c
v:
	if 0 < u {
		goto A
	}
	m.StepsLeft = a - 1
	v = Fn5389(m, e, c+8)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if v == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	al = Fn5512(m, I, v, -1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = al
C:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn5831(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if J == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, J)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	at = Fn5989(m, 21)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn5828(m, l0, 1824, 0, at, 8664083, e, w, w, w)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 2
	goto b
A:
	m.StepsLeft = a - 1
	af = Fn5989(m, 21)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5834(m, l0, 1824, 0, e, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		d = 1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
B:
	m.StepsLeft = a - 1
	aj = Fn5512(m, I, e, -1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto C
l:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	x = Fn5873(m, aw, f, k)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	if x == 0 {
		goto D
	}
	i = 0
	if l3 == i {
		d = i
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	if N&2048 == 0 {
		goto E
	}
F:
	y = 2
G:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	if N&4096 == 0 {
		goto H
	}
I:
	Q = y | 1
J:
	m.StepsLeft = a - 1
	aL = Fn5962(m, l0, x, P, Q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = i
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = *(*int32)(unsafe.Add(b, uint32(R)+8))
	S = *(*int32)(unsafe.Add(b, uint32(R)+112))
	if S == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aN = Fn5028(m, 8389038)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn5042(m, aN, S)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn5042(m, aP, 8388869)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n == 0 {
		U = T
		goto j
	}
	m.StepsLeft = a - 1
	aS = Fn5042(m, T, n)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = aS
	goto i
D:
	m.StepsLeft = a - 1
	K = Fn5989(m, 21)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	aB = Fn5028(m, 8389038)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn5042(m, aB, k)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5042(m, aD, 8388869)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f == 0 {
		aa = L
		goto g
	}
	m.StepsLeft = a - 1
	aG = Fn5042(m, L, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = aG
	goto e
L:
	if f == 0 {
		goto M
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5828(m, l0, 1851, l, K, 8559026, f, l, l, l)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = aA
	goto b
M:
	aa = 0
	goto g
E:
	O = 0
	aI = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+50)))
	if aJ&4 == O {
		y = O
		goto G
	}
	goto F
H:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(P)+50)))
	if aK&8 == 0 {
		Q = y
		goto J
	}
	goto I
K:
	if n != 0 {
		V = n
		A = i
		goto h
	}
	U = i
	goto j
r:
	a2 = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, Z)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto s
t:
	a4 = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto u
q:
	ba = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, d, ai, s, k, E, l, t, i, aj, u, v, F, G, f int32
	var H, n, ak, al, c, j, I, w, J, am, an, K, ao, L, N, O int32
	var P, x, Q, y, ap, R, aq, S, T, U, V, W, ar, as, z, at int32
	var X, au, Y, Z, aa, ab, ac, av, aw, ax, e, ay, ad, o, A, az int32
	var B, ae, af, p, aA, g, aB, ag, aC, q, C, aD, ah, aE, D, aF int32
	var aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	_ = aj
	r = 0
	if base.B2i32(l0 == r)|base.B2i32(l1 == r) == r {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	f = 0
h:
	if uint32(h) <= uint32(f) {
		c = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if H == 0 {
		c = f
		goto a
	}
	n = H + f*20
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak != d {
		c = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	m.StepsLeft = b
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(j) < uint32(h+1) {
		goto i
	}
	e = h
j:
	if uint32(e) <= uint32(c) {
		goto c
	}
	if (e-c)&1 != 0 {
		goto k
	}
	B = e
l:
	if c+1 == e {
		goto c
	}
	ae = 20
	af = B
	p = B*ae - ae
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = aA + p
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g+36))) = aB
	aL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g+28))) = aL
	ag = 20
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g+ag))) = aM
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = aC + p
	C = q - ag
	aN = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aD
	aO = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	ah = af - 2
	if uint32(c) < uint32(ah) {
		af = ah
		p = p - 40
		goto m
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = aE + c*20
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aF
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aQ
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aG + 1
	goto e
f:
	c = -1
	goto a
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = h
	k = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	l = int32(uint32(s-k)>>(uint(E)%32)) + k
	t = l - E
	i = *(*int32)(unsafe.Add(a, uint32(ai+t*20)))
	aj = base.B2i32(uint32(i) < uint32(d))
	if i == d {
		goto o
	}
	if uint32(i) < uint32(d) {
		goto p
	}
	u = k
q:
	if uint32(d) < uint32(i) {
		goto r
	}
	v = s
s:
	if uint32(u) <= uint32(v) {
		s = v
		k = u
		goto n
	}
o:
	if uint32(i) < uint32(d) {
		goto t
	}
	F = t
u:
	if l != 0 {
		goto v
	}
	G = 0
w:
	f = G
	goto h
p:
	u = l + 1
	goto q
r:
	v = t
	goto s
t:
	F = l
	goto u
v:
	G = F
	goto w
i:
	if j <= 0 {
		goto x
	}
	if 107374182 < uint32(j) {
		goto y
	}
	I = 1
	w = int32(uint32(j+I)>>(uint(I)%32)) + j
z:
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	K = m.T0[an].(func(*base.Module, int32, int32) int32)(m, am, w*20)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if K != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	L = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if O == N {
		goto B
	}
	aa = J
	ab = O
	ac = 500
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	m.StepsLeft = b - 1
	Fn5490(m, ab, aa, av, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = K
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = ax
	goto j
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if at == -554844497 {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(z)+88))
	Y = au
	Z = 0
F:
	aa = Y
	ab = Z
	ac = 4
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	P = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = P
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if Q != 0 {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if ap == -554844497 {
		goto H
	}
I:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+88))
	S = aq
	T = 0
J:
	U = S
	V = T
	W = 4
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	m.StepsLeft = b - 1
	Fn5490(m, V, U, ar, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	m.StepsLeft = b
	return
x:
	w = 4
	goto z
b:
	m.StepsLeft = b
	return
G:
	U = x
	V = Q
	W = 500
	goto K
H:
	R = *(*int32)(unsafe.Add(a, uint32(y)+124))
	if R != 0 {
		S = x
		T = R
		goto J
	}
	goto I
D:
	X = *(*int32)(unsafe.Add(a, uint32(z)+124))
	if X != 0 {
		Y = J
		Z = X
		goto F
	}
	goto E
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = 20
	o = ay + e*ad
	A = o - ad
	az = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = az
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aK
	B = e - 1
	goto l
}
func Fn6107(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, g, U, V, W, X, Y, Z, f, h, aa, ab, i, ac, z int32
	var ad, ae, af, ag, ah, q, ai, j, aj, ak, al, A, c, r, B, am int32
	var an, ao, C, k, s, l, n, D, ap, aq, ar, as, at, au, e, t int32
	var av, aw, E, ax, ay, az, aA, F, u, v, aB, G, H, aC, aD, aE int32
	var aF, o, I, J, K, aG, L, p, N, O, w, P, Q, aH, R, x int32
	var S, y, aI int32
	_, _, _, _, _ = X, af, am, as, az
	T = m.G0
	d = T - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if U&64 != 0 {
		f = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 249 < V-W {
		f = g
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = Z
e:
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa == 60 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8965464
	i = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 74, 3, i, i, i, i, 8514042, d+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	z = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h + z
	ad = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ad + z
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ae == 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	q = Fn6108(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if aj&64 != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+20))
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < ak-al {
		goto g
	}
	A = 0
o:
	c = j
	r = A
	B = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = C
	s = C
	l = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == 32 {
		goto b
	}
	if 2 <= uint32((n-9)&255) {
		goto r
	}
	if n != 10 {
		goto b
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap + D
s:
	R = l + 1
	if R < l {
		goto t
	}
	x = R
u:
	S = 1
	y = k + S
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aI != 0 {
		k = y
		s = s + S
		l = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	r = 0
	B = x
	goto h
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ab == 47 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	af = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
g:
	A = 1
	goto o
p:
	m.StepsLeft = b - 1
	am = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = ao
	r = 1
	goto h
b:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if l < 5 {
		e = c
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if aq&64 != 0 {
		e = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < ar-s {
		e = c
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = au
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av != 62 {
		goto w
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t + E
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax + E
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ay != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	if q != 1 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if H == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < o {
		goto z
	}
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if p <= 0 {
		goto f
	}
	N = 1
	O = p - N
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	P = 2
	*(*int32)(unsafe.Add(a, uint32(w+O<<(uint(P)%32)))) = -1
	if p == N {
		goto B
	}
	Q = w + p<<(uint(P)%32) - 8
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = Q
	goto f
r:
	if n != 13 {
		goto v
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn6024(m, l0, 73, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if q != 0 {
		goto D
	}
	u = 8676815
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 76, 3, F, u, v, v, 8957286, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto y
D:
	u = q
	goto E
z:
	I = 1
	J = o - I
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if o != I {
		goto F
	}
	L = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = L
	*(*int32)(unsafe.Add(a, uint32(K+J<<2))) = 0
	goto A
F:
	aG = *(*int32)(unsafe.Add(a, uint32(K+o<<2-8)))
	L = aG
	goto G
B:
	Q = w
	goto C
t:
	x = 2147483647
	goto u
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, fH, fI, fJ, a9, ba, fK, fL, bb, bc, bd, fM, fN, be, bf, bg int32
	var bh, fO, fP, bi, bj, bk, bl, bm, fQ, fR, bn, bo, bp, bq, br, bs int32
	var fS, fT, bt, bu, bv, bw, bx, by, bz, fU, fV, bA, bB, bC, bD, bE int32
	var bF, fW, fX, bG, bH, bI, bJ, bK, fY, fZ, bL, bM, bN, bO, f0, f1 int32
	var bP, bQ, bR, f2, f3, bS, bT, f4, f5, bU, f6, s, bV, bW, ah, x int32
	var t, bX, oF, f7, oG, oH, y, R, ai, bY, bZ, aj, oI, oJ, b0, oK int32
	var oL, b1, oM, oN, b2, f8, oO, oP, f9, ga, gb, gc, ak, z, c, q int32
	var S, u, gd, b3, ge, oQ, gf, gg, b4, gh, oR, gi, gj, gk, gl, gm int32
	var gn, gp, b5, b6, gq, gr, gs, gt, gu, al, am, d, r, an, gv, b7 int32
	var gw, oS, gx, gy, b8, gz, oT, gA, gB, gC, gD, gE, gF, gG, b9, ca int32
	var gH, gI, gJ, gK, gL, ao, ap, gM, A, p, e, gN, gO, gP, cb, cc int32
	var gQ, gR, cd, ce, cf, gS, gT, cg, ch, ci, cj, gU, gV, ck, cl, cm int32
	var cn, co, gW, gX, cp, cq, cr, cs, ct, cu, gY, gZ, cv, cw, cx, cy int32
	var cz, cA, cB, g0, g1, cC, cD, cE, cF, cG, cH, g2, g3, cI, cJ, cK int32
	var cL, cM, g4, g5, cN, cO, cP, cQ, g6, g7, cR, cS, cT, g8, g9, cU int32
	var cV, ha, hb, cW, hc, v, hd, he, hf, hg, cX, cY, hh, hi, cZ, c0 int32
	var c1, hj, hk, c2, c3, c4, c5, hl, hm, c6, c7, c8, c9, da, hn, ho int32
	var db, dc, dd, de, df, dg, hp, hq, dh, di, dj, dk, dl, dm, dn, hr int32
	var hs, do, dp, dq, dr, ds, dt, ht, hu, du, dv, dw, dx, dy, hv, hw int32
	var dz, dA, dB, dC, hx, hy, dD, dE, dF, hz, hA, dG, dH, hB, hC, dI int32
	var hD, o, hE, hF, hG, dJ, dK, hH, hI, dL, dM, dN, hJ, hK, dO, dP int32
	var dQ, dR, hL, hM, dS, dT, dU, dV, dW, hN, hO, dX, dY, dZ, d0, d1 int32
	var d2, hP, hQ, d3, d4, d5, d6, d7, d8, d9, hR, hS, ea, eb, ec, ed int32
	var ee, ef, hT, hU, eg, eh, ei, ej, ek, hV, hW, el, em, en, eo, hX int32
	var hY, ep, eq, er, hZ, h0, es, et, h1, h2, eu, h3, h4, B, C, D int32
	var h5, T, ev, ew, ex, h6, h7, h8, aq, ey, ez, eA, eB, U, h9, ar int32
	var eC, ia, ib, V, as, at, au, av, eD, eE, ic, eF, id, ie, ig, eG int32
	var eH, ih, aw, eI, E, F, G, ii, W, eJ, eK, eL, ij, ik, il, ax int32
	var eM, eN, eO, eP, X, im, ay, eQ, in, io, Y, az, aA, aB, aC, eR int32
	var eS, ip, eT, iq, aD, eU, H, I, J, ir, eV, is, it, iu, iv, iw int32
	var ix, eW, eX, iy, eY, iz, eZ, iA, e0, iB, e1, iC, e2, e3, iD, iE int32
	var iF, aE, aF, aG, aH, Z, aI, iG, iH, iI, e4, iJ, iK, iL, e5, iM int32
	var aJ, aK, aL, e6, iN, iO, iP, iQ, e7, iR, iS, iT, iU, iV, e8, iW int32
	var e9, iX, iY, aM, iZ, K, L, N, i0, aa, fa, fb, fc, i1, i2, i3 int32
	var aN, fd, fe, ff, fg, ab, i4, aO, fh, i5, i6, ac, aP, aQ, aR, aS int32
	var fi, fj, i7, i8, i9, ja, jb, ad, fk, jc, jd, O, P, Q, je, ae int32
	var fl, fm, fn, jf, jg, jh, aT, fo, fp, fq, fr, af, ji, aU, fs, jj int32
	var jk, ag, aV, aW, aX, aY, ft, fu, jl, jm, jn, jo, jp, jq, aZ, oU int32
	var jr int32
	var oV, oW, js, oX, oY, oZ, o0, f, jt, j, ju, o1, o2, o3, o4, o5 int64
	var o6, jv, jw, jx, o7, o8, o9, pa, pb, pc, pd, pe, jy, jz, jA, jB int64
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, jC, jD, jE, jF, jG, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, jH, jI, jJ, jK, jL int64
	var jM, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, jN int64
	var jO, jP, jQ, jR, jS, jT, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY int64
	var pZ, p0, p1, p2, p3, p4, jU, jV, jW, jX, jY, jZ, j0, j1, p5, p6 int64
	var p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, j2, j3, j4, j5 int64
	var j6, j7, j8, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, j9 int64
	var ka, kb, kc, kd, ke, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, kf int64
	var kg, kh, ki, kj, qF, qG, qH, qI, qJ, qK, qL, qM, kk, kl, km, kn int64
	var qN, qO, qP, qQ, qR, qS, ko, kp, kq, qT, qU, qV, qW, kr, ks, qX int64
	var qY, kt, qZ, q0, ku, q1, q2, q3, q4, g, kv, k, kw, q5, q6, q7 int64
	var q8, q9, ra, kx, ky, kz, rb, rc, rd, re, rf, rg, rh, ri, kA, kB int64
	var kC, kD, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, kE, kF, kG, kH int64
	var kI, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, kJ, kK, kL int64
	var kM, kN, kO, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int64
	var rS, kP, kQ, kR, kS, kT, kU, kV, rT, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, r7, r8, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, k4, k5 int64
	var k6, k7, k8, k9, la, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx int64
	var sy, lb, lc, ld, le, lf, lg, sz, sA, sB, sC, sD, sE, sF, sG, sH int64
	var sI, lh, li, lj, lk, ll, sJ, sK, sL, sM, sN, sO, sP, sQ, lm, ln int64
	var lo, lp, sR, sS, sT, sU, sV, sW, lq, lr, ls, sX, sY, sZ, s0, lt int64
	var lu, s1, s2, lv, w, s3, s4, lw, s5, s6, s7, s8, h, lx, l, ly int64
	var s9, ta, tb, tc, td, te, lz, lA, lB, tf, tg, th, ti, tj, tk, tl int64
	var tm, lC, lD, lE, lF, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, lG int64
	var lH, lI, lJ, lK, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI int64
	var lL, lM, lN, lO, lP, lQ, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS int64
	var tT, tU, tV, tW, lR, lS, lT, lU, lV, lW, lX, tX, tY, tZ, t0, t1 int64
	var t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, lY, lZ, l7, l8, l9 int64
	var ma, mb, mc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up int64
	var uq, md, me, mf, mg, mh, mi, mj, ur, us, ut, uu, uv, uw, ux, uy int64
	var uz, uA, uB, uC, mk, ml, mm, mn, mo, mp, uD, uE, uF, uG, uH, uI int64
	var uJ, uK, uL, uM, mq, mr, ms, mt, mu, uN, uO, uP, uQ, uR, uS, uT int64
	var uU, mv, mw, mx, my, uV, uW, uX, uY, uZ, u0, mz, mA, mB, u1, u2 int64
	var u3, u4, mC, mD, u5, u6, mE, u7, u8, mF, u9, va, vb, vc, i, mG int64
	var n, mH, vd, ve, vf, vg, vh, vi, mI, mJ, mK, vj, vk, vl, vm, vn int64
	var vo, vp, vq, mL, mM, mN, mO, vr, vs, vt, vu, vv, vw, vx, vy, vz int64
	var vA, mP, mQ, mR, mS, mT, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK int64
	var vL, vM, mU, mV, mW, mX, mY, mZ, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, vY, vZ, v0, m0, m1, m2, m3, m4, m5, m6, v1, v2, v3 int64
	var v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, m7, m8, m9 int64
	var na, nb, nc, nd, ne, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr int64
	var ws, wt, wu, nf, ng, nh, ni, nj, nk, nl, wv, ww, wx, wy, wz, wA int64
	var wB, wC, wD, wE, wF, wG, nm, nn, no, np, nq, nr, wH, wI, wJ, wK int64
	var wL, wM, wN, wO, wP, wQ, ns, nt, nu, nv, nw, wR, wS, wT, wU, wV int64
	var wW, wX, wY, nx, ny, nz, nA, wZ, w0, w1, w2, w3, w4, nB, nC, nD int64
	var w5, w6, w7, w8, nE, nF, w9, xa, nG, nH, nI, xb, xc, nJ, xd, xe int64
	var a0, nK, xf, xg, nL, xh, xi, nM, fv, nN, nO, xj, xk, nP, fw, nQ int64
	var xl, xm, nR, xn, xo, a1, nS, xp, xq, nT, xr, xs, nU, nV, fx, nW int64
	var nX, xt, xu, nY, xv, xw, a2, nZ, xx, xy, n0, xz, xA, n1, fy, n2 int64
	var n3, xB, xC, n4, fz, n5, xD, xE, n6, xF, xG, a3, n7, xH, xI, n8 int64
	var xJ, xK, n9, oa, fA, ob, oc, xL, xM, od, xN, xO, a4, oe, xP, xQ int64
	var of, xR, xS, og, fB, oh, oi, xT, xU, oj, fC, ok, xV, xW, ol, xX int64
	var xY, a5, om, xZ, x0, on, x1, x2, oo, op, fD, oq, or, x3, x4, os int64
	var x5, x6, a6, ot, x7, x8, ou, x9, ya, ov, fE, ow, ox, yb, yc, oy int64
	var fF, oz, yd, ye, oA, yf, yg, a7, oB, yh, yi, oC, yj, yk, oD, oE int64
	var fG int64
	_ = oF
	a8 = l4 | l5
	if a8|base.B2i32(l3 != 8) == 0 {
		goto s
	}
	s = base.I32_div_s(l3, int32(2))
	if l3 <= 15 {
		goto t
	}
	ak = 1
	z = s << 2
	c = l1 + z
	q = l4 + s
	S = 0
	u = S - l4
	if S <= u {
		goto h
	}
	gd = 2
	b3 = q<<(uint(gd)%32) - u<<(uint(gd)%32) + c - 4
	ge = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if oQ == 0 {
		goto v
	}
	am = -1
d:
	d = l2 + z
	r = l5 + s
	an = 0
	if an <= l5 {
		goto i
	}
	gv = 2
	b7 = r<<(uint(gv)%32) - l5<<(uint(gv)%32) + l2 - 4
	gw = l5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if oS == 0 {
		goto x
	}
	ap = -1
e:
	switch am*3 + ap + 4 {
	case 0:
		goto y
	case 1, 3, 4, 5, 7:
		goto z
	case 2:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	default:
		A = ak
	}
b:
	if base.B2i32(l3&2147483646 != 16)|a8 != 0 {
		goto D
	}
	p = l6 + l3<<2
	e = l6 + 32
	qZ = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	q0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	ku = qZ * q0
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ku)
	q1 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	q2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	q3 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	q4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	g = 32
	kv = q3*q4 + int64(uint64(ku)>>(uint(g)%64))
	k = 4294967295
	kw = q1*q2 + kv&k
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(kw)
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	q6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	q7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	q8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gN = base.I32_wrap_i64(int64(uint64(kw) >> (uint(g) % 64)))
	gO = gN + base.I32_wrap_i64(int64(uint64(kv)>>(uint(g)%64)))
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kx = base.I64_extend_i32_u(gO) + q9*ra
	ky = q7*q8 + kx&k
	kz = q5*q6 + ky&k
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(kz)
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	re = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gP = base.I32_wrap_i64(int64(uint64(kx) >> (uint(g) % 64)))
	cb = gP + base.B2i32(uint32(gO) < uint32(gN))
	cc = cb + base.I32_wrap_i64(int64(uint64(ky)>>(uint(g)%64)))
	gQ = cc + base.I32_wrap_i64(int64(uint64(kz)>>(uint(g)%64)))
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ri = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kA = base.I64_extend_i32_u(gQ) + rh*ri
	kB = rf*rg + kA&k
	kC = rd*re + kB&k
	kD = rb*rc + kC&k
	*(*uint32)(unsafe.Add(a, uint32(p)+12)) = uint32(kD)
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	ro = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	gR = base.B2i32(uint32(cb) < uint32(gP)) + base.B2i32(uint32(cc) < uint32(cb)) + base.B2i32(uint32(gQ) < uint32(cc))
	cd = gR + base.I32_wrap_i64(int64(uint64(kA)>>(uint(g)%64)))
	ce = cd + base.I32_wrap_i64(int64(uint64(kB)>>(uint(g)%64)))
	cf = ce + base.I32_wrap_i64(int64(uint64(kC)>>(uint(g)%64)))
	gS = cf + base.I32_wrap_i64(int64(uint64(kD)>>(uint(g)%64)))
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	kE = base.I64_extend_i32_u(gS) + rr*rs
	kF = rp*rq + kE&k
	kG = rn*ro + kF&k
	kH = rl*rm + kG&k
	kI = rj*rk + kH&k
	*(*uint32)(unsafe.Add(a, uint32(p)+16)) = uint32(kI)
	rt = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rz = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gT = base.B2i32(uint32(cd) < uint32(gR)) + base.B2i32(uint32(ce) < uint32(cd)) + base.B2i32(uint32(cf) < uint32(ce)) + base.B2i32(uint32(gS) < uint32(cf))
	cg = gT + base.I32_wrap_i64(int64(uint64(kE)>>(uint(g)%64)))
	ch = cg + base.I32_wrap_i64(int64(uint64(kF)>>(uint(g)%64)))
	ci = ch + base.I32_wrap_i64(int64(uint64(kG)>>(uint(g)%64)))
	cj = ci + base.I32_wrap_i64(int64(uint64(kH)>>(uint(g)%64)))
	gU = cj + base.I32_wrap_i64(int64(uint64(kI)>>(uint(g)%64)))
	rD = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	rE = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kJ = base.I64_extend_i32_u(gU) + rD*rE
	kK = rB*rC + kJ&k
	kL = rz*rA + kK&k
	kM = rx*ry + kL&k
	kN = rv*rw + kM&k
	kO = rt*ru + kN&k
	*(*uint32)(unsafe.Add(a, uint32(p)+20)) = uint32(kO)
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	rH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	rI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	rJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	rK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	rL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	rM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	rN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	rP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	gV = base.B2i32(uint32(cg) < uint32(gT)) + base.B2i32(uint32(ch) < uint32(cg)) + base.B2i32(uint32(ci) < uint32(ch)) + base.B2i32(uint32(cj) < uint32(ci)) + base.B2i32(uint32(gU) < uint32(cj))
	ck = gV + base.I32_wrap_i64(int64(uint64(kJ)>>(uint(g)%64)))
	cl = ck + base.I32_wrap_i64(int64(uint64(kK)>>(uint(g)%64)))
	cm = cl + base.I32_wrap_i64(int64(uint64(kL)>>(uint(g)%64)))
	cn = cm + base.I32_wrap_i64(int64(uint64(kM)>>(uint(g)%64)))
	co = cn + base.I32_wrap_i64(int64(uint64(kN)>>(uint(g)%64)))
	gW = co + base.I32_wrap_i64(int64(uint64(kO)>>(uint(g)%64)))
	rR = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	kP = base.I64_extend_i32_u(gW) + rR*rS
	kQ = rP*rQ + kP&k
	kR = rN*rO + kQ&k
	kS = rL*rM + kR&k
	kT = rJ*rK + kS&k
	kU = rH*rI + kT&k
	kV = rF*rG + kU&k
	*(*uint32)(unsafe.Add(a, uint32(p)+24)) = uint32(kV)
	rT = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	rU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	rV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	rY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	rZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	r0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	r1 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	r6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	gX = base.B2i32(uint32(ck) < uint32(gV)) + base.B2i32(uint32(cl) < uint32(ck)) + base.B2i32(uint32(cm) < uint32(cl)) + base.B2i32(uint32(cn) < uint32(cm)) + base.B2i32(uint32(co) < uint32(cn)) + base.B2i32(uint32(gW) < uint32(co))
	cp = gX + base.I32_wrap_i64(int64(uint64(kP)>>(uint(g)%64)))
	cq = cp + base.I32_wrap_i64(int64(uint64(kQ)>>(uint(g)%64)))
	cr = cq + base.I32_wrap_i64(int64(uint64(kR)>>(uint(g)%64)))
	cs = cr + base.I32_wrap_i64(int64(uint64(kS)>>(uint(g)%64)))
	ct = cs + base.I32_wrap_i64(int64(uint64(kT)>>(uint(g)%64)))
	cu = ct + base.I32_wrap_i64(int64(uint64(kU)>>(uint(g)%64)))
	gY = cu + base.I32_wrap_i64(int64(uint64(kV)>>(uint(g)%64)))
	r7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	r8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kW = base.I64_extend_i32_u(gY) + r7*r8
	kX = r5*r6 + kW&k
	kY = r3*r4 + kX&k
	kZ = r1*r2 + kY&k
	k0 = rZ*r0 + kZ&k
	k1 = rX*rY + k0&k
	k2 = rV*rW + k1&k
	k3 = rT*rU + k2&k
	*(*uint32)(unsafe.Add(a, uint32(p)+28)) = uint32(k3)
	r9 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sa = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	sb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	sd = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	se = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	si = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	gZ = base.B2i32(uint32(cp) < uint32(gX)) + base.B2i32(uint32(cq) < uint32(cp)) + base.B2i32(uint32(cr) < uint32(cq)) + base.B2i32(uint32(cs) < uint32(cr)) + base.B2i32(uint32(ct) < uint32(cs)) + base.B2i32(uint32(cu) < uint32(ct)) + base.B2i32(uint32(gY) < uint32(cu))
	cv = gZ + base.I32_wrap_i64(int64(uint64(kW)>>(uint(g)%64)))
	cw = cv + base.I32_wrap_i64(int64(uint64(kX)>>(uint(g)%64)))
	cx = cw + base.I32_wrap_i64(int64(uint64(kY)>>(uint(g)%64)))
	cy = cx + base.I32_wrap_i64(int64(uint64(kZ)>>(uint(g)%64)))
	cz = cy + base.I32_wrap_i64(int64(uint64(k0)>>(uint(g)%64)))
	cA = cz + base.I32_wrap_i64(int64(uint64(k1)>>(uint(g)%64)))
	cB = cA + base.I32_wrap_i64(int64(uint64(k2)>>(uint(g)%64)))
	g0 = cB + base.I32_wrap_i64(int64(uint64(k3)>>(uint(g)%64)))
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	k4 = base.I64_extend_i32_u(g0) + sl*sm
	k5 = sj*sk + k4&k
	k6 = sh*si + k5&k
	k7 = sf*sg + k6&k
	k8 = sd*se + k7&k
	k9 = sb*sc + k8&k
	la = r9*sa + k9&k
	*(*uint32)(unsafe.Add(a, uint32(p)+32)) = uint32(la)
	sn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	so = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ss = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	st = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	su = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	g1 = base.B2i32(uint32(cv) < uint32(gZ)) + base.B2i32(uint32(cw) < uint32(cv)) + base.B2i32(uint32(cx) < uint32(cw)) + base.B2i32(uint32(cy) < uint32(cx)) + base.B2i32(uint32(cz) < uint32(cy)) + base.B2i32(uint32(cA) < uint32(cz)) + base.B2i32(uint32(cB) < uint32(cA)) + base.B2i32(uint32(g0) < uint32(cB))
	cC = g1 + base.I32_wrap_i64(int64(uint64(k4)>>(uint(g)%64)))
	cD = cC + base.I32_wrap_i64(int64(uint64(k5)>>(uint(g)%64)))
	cE = cD + base.I32_wrap_i64(int64(uint64(k6)>>(uint(g)%64)))
	cF = cE + base.I32_wrap_i64(int64(uint64(k7)>>(uint(g)%64)))
	cG = cF + base.I32_wrap_i64(int64(uint64(k8)>>(uint(g)%64)))
	cH = cG + base.I32_wrap_i64(int64(uint64(k9)>>(uint(g)%64)))
	g2 = cH + base.I32_wrap_i64(int64(uint64(la)>>(uint(g)%64)))
	sx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sy = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	lb = base.I64_extend_i32_u(g2) + sx*sy
	lc = sv*sw + lb&k
	ld = st*su + lc&k
	le = sr*ss + ld&k
	lf = sp*sq + le&k
	lg = sn*so + lf&k
	*(*uint32)(unsafe.Add(a, uint32(p)+36)) = uint32(lg)
	sz = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	sD = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g3 = base.B2i32(uint32(cC) < uint32(g1)) + base.B2i32(uint32(cD) < uint32(cC)) + base.B2i32(uint32(cE) < uint32(cD)) + base.B2i32(uint32(cF) < uint32(cE)) + base.B2i32(uint32(cG) < uint32(cF)) + base.B2i32(uint32(cH) < uint32(cG)) + base.B2i32(uint32(g2) < uint32(cH))
	cI = g3 + base.I32_wrap_i64(int64(uint64(lb)>>(uint(g)%64)))
	cJ = cI + base.I32_wrap_i64(int64(uint64(lc)>>(uint(g)%64)))
	cK = cJ + base.I32_wrap_i64(int64(uint64(ld)>>(uint(g)%64)))
	cL = cK + base.I32_wrap_i64(int64(uint64(le)>>(uint(g)%64)))
	cM = cL + base.I32_wrap_i64(int64(uint64(lf)>>(uint(g)%64)))
	g4 = cM + base.I32_wrap_i64(int64(uint64(lg)>>(uint(g)%64)))
	sH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	sI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lh = base.I64_extend_i32_u(g4) + sH*sI
	li = sF*sG + lh&k
	lj = sD*sE + li&k
	lk = sB*sC + lj&k
	ll = sz*sA + lk&k
	*(*uint32)(unsafe.Add(a, uint32(p)+40)) = uint32(ll)
	sJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	sK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	sL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	sN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	g5 = base.B2i32(uint32(cI) < uint32(g3)) + base.B2i32(uint32(cJ) < uint32(cI)) + base.B2i32(uint32(cK) < uint32(cJ)) + base.B2i32(uint32(cL) < uint32(cK)) + base.B2i32(uint32(cM) < uint32(cL)) + base.B2i32(uint32(g4) < uint32(cM))
	cN = g5 + base.I32_wrap_i64(int64(uint64(lh)>>(uint(g)%64)))
	cO = cN + base.I32_wrap_i64(int64(uint64(li)>>(uint(g)%64)))
	cP = cO + base.I32_wrap_i64(int64(uint64(lj)>>(uint(g)%64)))
	cQ = cP + base.I32_wrap_i64(int64(uint64(lk)>>(uint(g)%64)))
	g6 = cQ + base.I32_wrap_i64(int64(uint64(ll)>>(uint(g)%64)))
	sP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lm = base.I64_extend_i32_u(g6) + sP*sQ
	ln = sN*sO + lm&k
	lo = sL*sM + ln&k
	lp = sJ*sK + lo&k
	*(*uint32)(unsafe.Add(a, uint32(p)+44)) = uint32(lp)
	sR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	sS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g7 = base.B2i32(uint32(cN) < uint32(g5)) + base.B2i32(uint32(cO) < uint32(cN)) + base.B2i32(uint32(cP) < uint32(cO)) + base.B2i32(uint32(cQ) < uint32(cP)) + base.B2i32(uint32(g6) < uint32(cQ))
	cR = g7 + base.I32_wrap_i64(int64(uint64(lm)>>(uint(g)%64)))
	cS = cR + base.I32_wrap_i64(int64(uint64(ln)>>(uint(g)%64)))
	cT = cS + base.I32_wrap_i64(int64(uint64(lo)>>(uint(g)%64)))
	g8 = cT + base.I32_wrap_i64(int64(uint64(lp)>>(uint(g)%64)))
	sV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lq = base.I64_extend_i32_u(g8) + sV*sW
	lr = sT*sU + lq&k
	ls = sR*sS + lr&k
	*(*uint32)(unsafe.Add(a, uint32(p)+48)) = uint32(ls)
	sX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	sY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	g9 = base.B2i32(uint32(cR) < uint32(g7)) + base.B2i32(uint32(cS) < uint32(cR)) + base.B2i32(uint32(cT) < uint32(cS)) + base.B2i32(uint32(g8) < uint32(cT))
	cU = g9 + base.I32_wrap_i64(int64(uint64(lq)>>(uint(g)%64)))
	cV = cU + base.I32_wrap_i64(int64(uint64(lr)>>(uint(g)%64)))
	ha = cV + base.I32_wrap_i64(int64(uint64(ls)>>(uint(g)%64)))
	sZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	lt = base.I64_extend_i32_u(ha) + sZ*s0
	lu = sX*sY + lt&k
	*(*uint32)(unsafe.Add(a, uint32(p)+52)) = uint32(lu)
	hb = base.B2i32(uint32(cU) < uint32(g9)) + base.B2i32(uint32(cV) < uint32(cU)) + base.B2i32(uint32(ha) < uint32(cV))
	cW = hb + base.I32_wrap_i64(int64(uint64(lt)>>(uint(g)%64)))
	hc = cW + base.I32_wrap_i64(int64(uint64(lu)>>(uint(g)%64)))
	s1 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lv = base.I64_extend_i32_u(hc) + s1*s2
	*(*uint32)(unsafe.Add(a, uint32(p)+56)) = uint32(lv)
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = base.I32_wrap_i64(int64(uint64(lv)>>(uint(g)%64))) + (base.B2i32(uint32(cW) < uint32(hb)) + base.B2i32(uint32(hc) < uint32(cW)))
	hd = A
E:
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lw = s3 * s4
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(lw)
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	s6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	s7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	s8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h = 32
	lx = s7*s8 + int64(uint64(lw)>>(uint(h)%64))
	l = 4294967295
	ly = s5*s6 + lx&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ly)
	s9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ta = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	he = base.I32_wrap_i64(int64(uint64(ly) >> (uint(h) % 64)))
	hf = he + base.I32_wrap_i64(int64(uint64(lx)>>(uint(h)%64)))
	td = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	te = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	lz = base.I64_extend_i32_u(hf) + td*te
	lA = tb*tc + lz&l
	lB = s9*ta + lA&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(lB)
	tf = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	th = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ti = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hg = base.I32_wrap_i64(int64(uint64(lz) >> (uint(h) % 64)))
	cX = hg + base.B2i32(uint32(hf) < uint32(he))
	cY = cX + base.I32_wrap_i64(int64(uint64(lA)>>(uint(h)%64)))
	hh = cY + base.I32_wrap_i64(int64(uint64(lB)>>(uint(h)%64)))
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lC = base.I64_extend_i32_u(hh) + tl*tm
	lD = tj*tk + lC&l
	lE = th*ti + lD&l
	lF = tf*tg + lE&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(lF)
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hi = base.B2i32(uint32(cX) < uint32(hg)) + base.B2i32(uint32(cY) < uint32(cX)) + base.B2i32(uint32(hh) < uint32(cY))
	cZ = hi + base.I32_wrap_i64(int64(uint64(lC)>>(uint(h)%64)))
	c0 = cZ + base.I32_wrap_i64(int64(uint64(lD)>>(uint(h)%64)))
	c1 = c0 + base.I32_wrap_i64(int64(uint64(lE)>>(uint(h)%64)))
	hj = c1 + base.I32_wrap_i64(int64(uint64(lF)>>(uint(h)%64)))
	tv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	lG = base.I64_extend_i32_u(hj) + tv*tw
	lH = tt*tu + lG&l
	lI = tr*ts + lH&l
	lJ = tp*tq + lI&l
	lK = tn*to + lJ&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(lK)
	tx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	ty = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	tz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	hk = base.B2i32(uint32(cZ) < uint32(hi)) + base.B2i32(uint32(c0) < uint32(cZ)) + base.B2i32(uint32(c1) < uint32(c0)) + base.B2i32(uint32(hj) < uint32(c1))
	c2 = hk + base.I32_wrap_i64(int64(uint64(lG)>>(uint(h)%64)))
	c3 = c2 + base.I32_wrap_i64(int64(uint64(lH)>>(uint(h)%64)))
	c4 = c3 + base.I32_wrap_i64(int64(uint64(lI)>>(uint(h)%64)))
	c5 = c4 + base.I32_wrap_i64(int64(uint64(lJ)>>(uint(h)%64)))
	hl = c5 + base.I32_wrap_i64(int64(uint64(lK)>>(uint(h)%64)))
	tH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lL = base.I64_extend_i32_u(hl) + tH*tI
	lM = tF*tG + lL&l
	lN = tD*tE + lM&l
	lO = tB*tC + lN&l
	lP = tz*tA + lO&l
	lQ = tx*ty + lP&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(lQ)
	tJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	tK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	tL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	tM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	tR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	tU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hm = base.B2i32(uint32(c2) < uint32(hk)) + base.B2i32(uint32(c3) < uint32(c2)) + base.B2i32(uint32(c4) < uint32(c3)) + base.B2i32(uint32(c5) < uint32(c4)) + base.B2i32(uint32(hl) < uint32(c5))
	c6 = hm + base.I32_wrap_i64(int64(uint64(lL)>>(uint(h)%64)))
	c7 = c6 + base.I32_wrap_i64(int64(uint64(lM)>>(uint(h)%64)))
	c8 = c7 + base.I32_wrap_i64(int64(uint64(lN)>>(uint(h)%64)))
	c9 = c8 + base.I32_wrap_i64(int64(uint64(lO)>>(uint(h)%64)))
	da = c9 + base.I32_wrap_i64(int64(uint64(lP)>>(uint(h)%64)))
	hn = da + base.I32_wrap_i64(int64(uint64(lQ)>>(uint(h)%64)))
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	lR = base.I64_extend_i32_u(hn) + tV*tW
	lS = tT*tU + lR&l
	lT = tR*tS + lS&l
	lU = tP*tQ + lT&l
	lV = tN*tO + lU&l
	lW = tL*tM + lV&l
	lX = tJ*tK + lW&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(lX)
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ho = base.B2i32(uint32(c6) < uint32(hm)) + base.B2i32(uint32(c7) < uint32(c6)) + base.B2i32(uint32(c8) < uint32(c7)) + base.B2i32(uint32(c9) < uint32(c8)) + base.B2i32(uint32(da) < uint32(c9)) + base.B2i32(uint32(hn) < uint32(da))
	db = ho + base.I32_wrap_i64(int64(uint64(lR)>>(uint(h)%64)))
	dc = db + base.I32_wrap_i64(int64(uint64(lS)>>(uint(h)%64)))
	dd = dc + base.I32_wrap_i64(int64(uint64(lT)>>(uint(h)%64)))
	de = dd + base.I32_wrap_i64(int64(uint64(lU)>>(uint(h)%64)))
	df = de + base.I32_wrap_i64(int64(uint64(lV)>>(uint(h)%64)))
	dg = df + base.I32_wrap_i64(int64(uint64(lW)>>(uint(h)%64)))
	hp = dg + base.I32_wrap_i64(int64(uint64(lX)>>(uint(h)%64)))
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lY = base.I64_extend_i32_u(hp) + ub*uc
	lZ = t9*ua + lY&l
	l7 = t7*t8 + lZ&l
	l8 = t5*t6 + l7&l
	l9 = t3*t4 + l8&l
	ma = t1*t2 + l9&l
	mb = tZ*t0 + ma&l
	mc = tX*tY + mb&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(mc)
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ul = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	um = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	un = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	uo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hq = base.B2i32(uint32(db) < uint32(ho)) + base.B2i32(uint32(dc) < uint32(db)) + base.B2i32(uint32(dd) < uint32(dc)) + base.B2i32(uint32(de) < uint32(dd)) + base.B2i32(uint32(df) < uint32(de)) + base.B2i32(uint32(dg) < uint32(df)) + base.B2i32(uint32(hp) < uint32(dg))
	dh = hq + base.I32_wrap_i64(int64(uint64(lY)>>(uint(h)%64)))
	di = dh + base.I32_wrap_i64(int64(uint64(lZ)>>(uint(h)%64)))
	dj = di + base.I32_wrap_i64(int64(uint64(l7)>>(uint(h)%64)))
	dk = dj + base.I32_wrap_i64(int64(uint64(l8)>>(uint(h)%64)))
	dl = dk + base.I32_wrap_i64(int64(uint64(l9)>>(uint(h)%64)))
	dm = dl + base.I32_wrap_i64(int64(uint64(ma)>>(uint(h)%64)))
	dn = dm + base.I32_wrap_i64(int64(uint64(mb)>>(uint(h)%64)))
	hr = dn + base.I32_wrap_i64(int64(uint64(mc)>>(uint(h)%64)))
	up = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	uq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	md = base.I64_extend_i32_u(hr) + up*uq
	me = un*uo + md&l
	mf = ul*um + me&l
	mg = uj*uk + mf&l
	mh = uh*ui + mg&l
	mi = uf*ug + mh&l
	mj = ud*ue + mi&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(mj)
	ur = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	us = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ut = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	uv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	ux = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	hs = base.B2i32(uint32(dh) < uint32(hq)) + base.B2i32(uint32(di) < uint32(dh)) + base.B2i32(uint32(dj) < uint32(di)) + base.B2i32(uint32(dk) < uint32(dj)) + base.B2i32(uint32(dl) < uint32(dk)) + base.B2i32(uint32(dm) < uint32(dl)) + base.B2i32(uint32(dn) < uint32(dm)) + base.B2i32(uint32(hr) < uint32(dn))
	do = hs + base.I32_wrap_i64(int64(uint64(md)>>(uint(h)%64)))
	dp = do + base.I32_wrap_i64(int64(uint64(me)>>(uint(h)%64)))
	dq = dp + base.I32_wrap_i64(int64(uint64(mf)>>(uint(h)%64)))
	dr = dq + base.I32_wrap_i64(int64(uint64(mg)>>(uint(h)%64)))
	ds = dr + base.I32_wrap_i64(int64(uint64(mh)>>(uint(h)%64)))
	dt = ds + base.I32_wrap_i64(int64(uint64(mi)>>(uint(h)%64)))
	ht = dt + base.I32_wrap_i64(int64(uint64(mj)>>(uint(h)%64)))
	uB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	mk = base.I64_extend_i32_u(ht) + uB*uC
	ml = uz*uA + mk&l
	mm = ux*uy + ml&l
	mn = uv*uw + mm&l
	mo = ut*uu + mn&l
	mp = ur*us + mo&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(mp)
	uD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	uF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	uH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hu = base.B2i32(uint32(do) < uint32(hs)) + base.B2i32(uint32(dp) < uint32(do)) + base.B2i32(uint32(dq) < uint32(dp)) + base.B2i32(uint32(dr) < uint32(dq)) + base.B2i32(uint32(ds) < uint32(dr)) + base.B2i32(uint32(dt) < uint32(ds)) + base.B2i32(uint32(ht) < uint32(dt))
	du = hu + base.I32_wrap_i64(int64(uint64(mk)>>(uint(h)%64)))
	dv = du + base.I32_wrap_i64(int64(uint64(ml)>>(uint(h)%64)))
	dw = dv + base.I32_wrap_i64(int64(uint64(mm)>>(uint(h)%64)))
	dx = dw + base.I32_wrap_i64(int64(uint64(mn)>>(uint(h)%64)))
	dy = dx + base.I32_wrap_i64(int64(uint64(mo)>>(uint(h)%64)))
	hv = dy + base.I32_wrap_i64(int64(uint64(mp)>>(uint(h)%64)))
	uL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	uM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mq = base.I64_extend_i32_u(hv) + uL*uM
	mr = uJ*uK + mq&l
	ms = uH*uI + mr&l
	mt = uF*uG + ms&l
	mu = uD*uE + mt&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(mu)
	uN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	uO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	uP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	uQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	hw = base.B2i32(uint32(du) < uint32(hu)) + base.B2i32(uint32(dv) < uint32(du)) + base.B2i32(uint32(dw) < uint32(dv)) + base.B2i32(uint32(dx) < uint32(dw)) + base.B2i32(uint32(dy) < uint32(dx)) + base.B2i32(uint32(hv) < uint32(dy))
	dz = hw + base.I32_wrap_i64(int64(uint64(mq)>>(uint(h)%64)))
	dA = dz + base.I32_wrap_i64(int64(uint64(mr)>>(uint(h)%64)))
	dB = dA + base.I32_wrap_i64(int64(uint64(ms)>>(uint(h)%64)))
	dC = dB + base.I32_wrap_i64(int64(uint64(mt)>>(uint(h)%64)))
	hx = dC + base.I32_wrap_i64(int64(uint64(mu)>>(uint(h)%64)))
	uT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	mv = base.I64_extend_i32_u(hx) + uT*uU
	mw = uR*uS + mv&l
	mx = uP*uQ + mw&l
	my = uN*uO + mx&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(my)
	uV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	uW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	uX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	uY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hy = base.B2i32(uint32(dz) < uint32(hw)) + base.B2i32(uint32(dA) < uint32(dz)) + base.B2i32(uint32(dB) < uint32(dA)) + base.B2i32(uint32(dC) < uint32(dB)) + base.B2i32(uint32(hx) < uint32(dC))
	dD = hy + base.I32_wrap_i64(int64(uint64(mv)>>(uint(h)%64)))
	dE = dD + base.I32_wrap_i64(int64(uint64(mw)>>(uint(h)%64)))
	dF = dE + base.I32_wrap_i64(int64(uint64(mx)>>(uint(h)%64)))
	hz = dF + base.I32_wrap_i64(int64(uint64(my)>>(uint(h)%64)))
	uZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	u0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mz = base.I64_extend_i32_u(hz) + uZ*u0
	mA = uX*uY + mz&l
	mB = uV*uW + mA&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(mB)
	u1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	u2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hA = base.B2i32(uint32(dD) < uint32(hy)) + base.B2i32(uint32(dE) < uint32(dD)) + base.B2i32(uint32(dF) < uint32(dE)) + base.B2i32(uint32(hz) < uint32(dF))
	dG = hA + base.I32_wrap_i64(int64(uint64(mz)>>(uint(h)%64)))
	dH = dG + base.I32_wrap_i64(int64(uint64(mA)>>(uint(h)%64)))
	hB = dH + base.I32_wrap_i64(int64(uint64(mB)>>(uint(h)%64)))
	u3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	mC = base.I64_extend_i32_u(hB) + u3*u4
	mD = u1*u2 + mC&l
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(mD)
	hC = base.B2i32(uint32(dG) < uint32(hA)) + base.B2i32(uint32(dH) < uint32(dG)) + base.B2i32(uint32(hB) < uint32(dH))
	dI = hC + base.I32_wrap_i64(int64(uint64(mC)>>(uint(h)%64)))
	hD = dI + base.I32_wrap_i64(int64(uint64(mD)>>(uint(h)%64)))
	u5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	mE = base.I64_extend_i32_u(hD) + u5*u6
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(mE)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(mE)>>(uint(h)%64))) + (base.B2i32(uint32(dI) < uint32(hC)) + base.B2i32(uint32(hD) < uint32(dI)))
	o = l0 + l3<<2
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mF = u7 * u8
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(mF)
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	va = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	i = 32
	mG = vb*vc + int64(uint64(mF)>>(uint(i)%64))
	n = 4294967295
	mH = u9*va + mG&n
	*(*uint32)(unsafe.Add(a, uint32(o)+4)) = uint32(mH)
	vd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ve = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hE = base.I32_wrap_i64(int64(uint64(mH) >> (uint(i) % 64)))
	hF = hE + base.I32_wrap_i64(int64(uint64(mG)>>(uint(i)%64)))
	vh = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	mI = base.I64_extend_i32_u(hF) + vh*vi
	mJ = vf*vg + mI&n
	mK = vd*ve + mJ&n
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(mK)
	vj = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hG = base.I32_wrap_i64(int64(uint64(mI) >> (uint(i) % 64)))
	dJ = hG + base.B2i32(uint32(hF) < uint32(hE))
	dK = dJ + base.I32_wrap_i64(int64(uint64(mJ)>>(uint(i)%64)))
	hH = dK + base.I32_wrap_i64(int64(uint64(mK)>>(uint(i)%64)))
	vp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mL = base.I64_extend_i32_u(hH) + vp*vq
	mM = vn*vo + mL&n
	mN = vl*vm + mM&n
	mO = vj*vk + mN&n
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(mO)
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	hI = base.B2i32(uint32(dJ) < uint32(hG)) + base.B2i32(uint32(dK) < uint32(dJ)) + base.B2i32(uint32(hH) < uint32(dK))
	dL = hI + base.I32_wrap_i64(int64(uint64(mL)>>(uint(i)%64)))
	dM = dL + base.I32_wrap_i64(int64(uint64(mM)>>(uint(i)%64)))
	dN = dM + base.I32_wrap_i64(int64(uint64(mN)>>(uint(i)%64)))
	hJ = dN + base.I32_wrap_i64(int64(uint64(mO)>>(uint(i)%64)))
	vz = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mP = base.I64_extend_i32_u(hJ) + vz*vA
	mQ = vx*vy + mP&n
	mR = vv*vw + mQ&n
	mS = vt*vu + mR&n
	mT = vr*vs + mS&n
	*(*uint32)(unsafe.Add(a, uint32(o)+16)) = uint32(mT)
	vB = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	vC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	vD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hK = base.B2i32(uint32(dL) < uint32(hI)) + base.B2i32(uint32(dM) < uint32(dL)) + base.B2i32(uint32(dN) < uint32(dM)) + base.B2i32(uint32(hJ) < uint32(dN))
	dO = hK + base.I32_wrap_i64(int64(uint64(mP)>>(uint(i)%64)))
	dP = dO + base.I32_wrap_i64(int64(uint64(mQ)>>(uint(i)%64)))
	dQ = dP + base.I32_wrap_i64(int64(uint64(mR)>>(uint(i)%64)))
	dR = dQ + base.I32_wrap_i64(int64(uint64(mS)>>(uint(i)%64)))
	hL = dR + base.I32_wrap_i64(int64(uint64(mT)>>(uint(i)%64)))
	vL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	vM = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	mU = base.I64_extend_i32_u(hL) + vL*vM
	mV = vJ*vK + mU&n
	mW = vH*vI + mV&n
	mX = vF*vG + mW&n
	mY = vD*vE + mX&n
	mZ = vB*vC + mY&n
	*(*uint32)(unsafe.Add(a, uint32(o)+20)) = uint32(mZ)
	vN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	vO = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	vP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	vQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	vR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	vS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	vV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	vW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	hM = base.B2i32(uint32(dO) < uint32(hK)) + base.B2i32(uint32(dP) < uint32(dO)) + base.B2i32(uint32(dQ) < uint32(dP)) + base.B2i32(uint32(dR) < uint32(dQ)) + base.B2i32(uint32(hL) < uint32(dR))
	dS = hM + base.I32_wrap_i64(int64(uint64(mU)>>(uint(i)%64)))
	dT = dS + base.I32_wrap_i64(int64(uint64(mV)>>(uint(i)%64)))
	dU = dT + base.I32_wrap_i64(int64(uint64(mW)>>(uint(i)%64)))
	dV = dU + base.I32_wrap_i64(int64(uint64(mX)>>(uint(i)%64)))
	dW = dV + base.I32_wrap_i64(int64(uint64(mY)>>(uint(i)%64)))
	hN = dW + base.I32_wrap_i64(int64(uint64(mZ)>>(uint(i)%64)))
	vZ = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	m0 = base.I64_extend_i32_u(hN) + vZ*v0
	m1 = vX*vY + m0&n
	m2 = vV*vW + m1&n
	m3 = vT*vU + m2&n
	m4 = vR*vS + m3&n
	m5 = vP*vQ + m4&n
	m6 = vN*vO + m5&n
	*(*uint32)(unsafe.Add(a, uint32(o)+24)) = uint32(m6)
	v1 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	v3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	v4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	v5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	v6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	v9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wd = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	we = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	hO = base.B2i32(uint32(dS) < uint32(hM)) + base.B2i32(uint32(dT) < uint32(dS)) + base.B2i32(uint32(dU) < uint32(dT)) + base.B2i32(uint32(dV) < uint32(dU)) + base.B2i32(uint32(dW) < uint32(dV)) + base.B2i32(uint32(hN) < uint32(dW))
	dX = hO + base.I32_wrap_i64(int64(uint64(m0)>>(uint(i)%64)))
	dY = dX + base.I32_wrap_i64(int64(uint64(m1)>>(uint(i)%64)))
	dZ = dY + base.I32_wrap_i64(int64(uint64(m2)>>(uint(i)%64)))
	d0 = dZ + base.I32_wrap_i64(int64(uint64(m3)>>(uint(i)%64)))
	d1 = d0 + base.I32_wrap_i64(int64(uint64(m4)>>(uint(i)%64)))
	d2 = d1 + base.I32_wrap_i64(int64(uint64(m5)>>(uint(i)%64)))
	hP = d2 + base.I32_wrap_i64(int64(uint64(m6)>>(uint(i)%64)))
	wf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wg = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	m7 = base.I64_extend_i32_u(hP) + wf*wg
	m8 = wd*we + m7&n
	m9 = wb*wc + m8&n
	na = v9*wa + m9&n
	nb = v7*v8 + na&n
	nc = v5*v6 + nb&n
	nd = v3*v4 + nc&n
	ne = v1*v2 + nd&n
	*(*uint32)(unsafe.Add(a, uint32(o)+28)) = uint32(ne)
	wh = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	wj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	wl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ws = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hQ = base.B2i32(uint32(dX) < uint32(hO)) + base.B2i32(uint32(dY) < uint32(dX)) + base.B2i32(uint32(dZ) < uint32(dY)) + base.B2i32(uint32(d0) < uint32(dZ)) + base.B2i32(uint32(d1) < uint32(d0)) + base.B2i32(uint32(d2) < uint32(d1)) + base.B2i32(uint32(hP) < uint32(d2))
	d3 = hQ + base.I32_wrap_i64(int64(uint64(m7)>>(uint(i)%64)))
	d4 = d3 + base.I32_wrap_i64(int64(uint64(m8)>>(uint(i)%64)))
	d5 = d4 + base.I32_wrap_i64(int64(uint64(m9)>>(uint(i)%64)))
	d6 = d5 + base.I32_wrap_i64(int64(uint64(na)>>(uint(i)%64)))
	d7 = d6 + base.I32_wrap_i64(int64(uint64(nb)>>(uint(i)%64)))
	d8 = d7 + base.I32_wrap_i64(int64(uint64(nc)>>(uint(i)%64)))
	d9 = d8 + base.I32_wrap_i64(int64(uint64(nd)>>(uint(i)%64)))
	hR = d9 + base.I32_wrap_i64(int64(uint64(ne)>>(uint(i)%64)))
	wt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	wu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nf = base.I64_extend_i32_u(hR) + wt*wu
	ng = wr*ws + nf&n
	nh = wp*wq + ng&n
	ni = wn*wo + nh&n
	nj = wl*wm + ni&n
	nk = wj*wk + nj&n
	nl = wh*wi + nk&n
	*(*uint32)(unsafe.Add(a, uint32(o)+32)) = uint32(nl)
	wv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	ww = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wD = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	hS = base.B2i32(uint32(d3) < uint32(hQ)) + base.B2i32(uint32(d4) < uint32(d3)) + base.B2i32(uint32(d5) < uint32(d4)) + base.B2i32(uint32(d6) < uint32(d5)) + base.B2i32(uint32(d7) < uint32(d6)) + base.B2i32(uint32(d8) < uint32(d7)) + base.B2i32(uint32(d9) < uint32(d8)) + base.B2i32(uint32(hR) < uint32(d9))
	ea = hS + base.I32_wrap_i64(int64(uint64(nf)>>(uint(i)%64)))
	eb = ea + base.I32_wrap_i64(int64(uint64(ng)>>(uint(i)%64)))
	ec = eb + base.I32_wrap_i64(int64(uint64(nh)>>(uint(i)%64)))
	ed = ec + base.I32_wrap_i64(int64(uint64(ni)>>(uint(i)%64)))
	ee = ed + base.I32_wrap_i64(int64(uint64(nj)>>(uint(i)%64)))
	ef = ee + base.I32_wrap_i64(int64(uint64(nk)>>(uint(i)%64)))
	hT = ef + base.I32_wrap_i64(int64(uint64(nl)>>(uint(i)%64)))
	wF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	nm = base.I64_extend_i32_u(hT) + wF*wG
	nn = wD*wE + nm&n
	no = wB*wC + nn&n
	np = wz*wA + no&n
	nq = wx*wy + np&n
	nr = wv*ww + nq&n
	*(*uint32)(unsafe.Add(a, uint32(o)+36)) = uint32(nr)
	wH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	wJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	wL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	wN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hU = base.B2i32(uint32(ea) < uint32(hS)) + base.B2i32(uint32(eb) < uint32(ea)) + base.B2i32(uint32(ec) < uint32(eb)) + base.B2i32(uint32(ed) < uint32(ec)) + base.B2i32(uint32(ee) < uint32(ed)) + base.B2i32(uint32(ef) < uint32(ee)) + base.B2i32(uint32(hT) < uint32(ef))
	eg = hU + base.I32_wrap_i64(int64(uint64(nm)>>(uint(i)%64)))
	eh = eg + base.I32_wrap_i64(int64(uint64(nn)>>(uint(i)%64)))
	ei = eh + base.I32_wrap_i64(int64(uint64(no)>>(uint(i)%64)))
	ej = ei + base.I32_wrap_i64(int64(uint64(np)>>(uint(i)%64)))
	ek = ej + base.I32_wrap_i64(int64(uint64(nq)>>(uint(i)%64)))
	hV = ek + base.I32_wrap_i64(int64(uint64(nr)>>(uint(i)%64)))
	wP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	wQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	ns = base.I64_extend_i32_u(hV) + wP*wQ
	nt = wN*wO + ns&n
	nu = wL*wM + nt&n
	nv = wJ*wK + nu&n
	nw = wH*wI + nv&n
	*(*uint32)(unsafe.Add(a, uint32(o)+40)) = uint32(nw)
	wR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	wS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	wT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	wU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	wV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	wW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	hW = base.B2i32(uint32(eg) < uint32(hU)) + base.B2i32(uint32(eh) < uint32(eg)) + base.B2i32(uint32(ei) < uint32(eh)) + base.B2i32(uint32(ej) < uint32(ei)) + base.B2i32(uint32(ek) < uint32(ej)) + base.B2i32(uint32(hV) < uint32(ek))
	el = hW + base.I32_wrap_i64(int64(uint64(ns)>>(uint(i)%64)))
	em = el + base.I32_wrap_i64(int64(uint64(nt)>>(uint(i)%64)))
	en = em + base.I32_wrap_i64(int64(uint64(nu)>>(uint(i)%64)))
	eo = en + base.I32_wrap_i64(int64(uint64(nv)>>(uint(i)%64)))
	hX = eo + base.I32_wrap_i64(int64(uint64(nw)>>(uint(i)%64)))
	wX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	wY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	nx = base.I64_extend_i32_u(hX) + wX*wY
	ny = wV*wW + nx&n
	nz = wT*wU + ny&n
	nA = wR*wS + nz&n
	*(*uint32)(unsafe.Add(a, uint32(o)+44)) = uint32(nA)
	wZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	w0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	w1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	w2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	hY = base.B2i32(uint32(el) < uint32(hW)) + base.B2i32(uint32(em) < uint32(el)) + base.B2i32(uint32(en) < uint32(em)) + base.B2i32(uint32(eo) < uint32(en)) + base.B2i32(uint32(hX) < uint32(eo))
	ep = hY + base.I32_wrap_i64(int64(uint64(nx)>>(uint(i)%64)))
	eq = ep + base.I32_wrap_i64(int64(uint64(ny)>>(uint(i)%64)))
	er = eq + base.I32_wrap_i64(int64(uint64(nz)>>(uint(i)%64)))
	hZ = er + base.I32_wrap_i64(int64(uint64(nA)>>(uint(i)%64)))
	w3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	w4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nB = base.I64_extend_i32_u(hZ) + w3*w4
	nC = w1*w2 + nB&n
	nD = wZ*w0 + nC&n
	*(*uint32)(unsafe.Add(a, uint32(o)+48)) = uint32(nD)
	w5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	w6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	h0 = base.B2i32(uint32(ep) < uint32(hY)) + base.B2i32(uint32(eq) < uint32(ep)) + base.B2i32(uint32(er) < uint32(eq)) + base.B2i32(uint32(hZ) < uint32(er))
	es = h0 + base.I32_wrap_i64(int64(uint64(nB)>>(uint(i)%64)))
	et = es + base.I32_wrap_i64(int64(uint64(nC)>>(uint(i)%64)))
	h1 = et + base.I32_wrap_i64(int64(uint64(nD)>>(uint(i)%64)))
	w7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	w8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	nE = base.I64_extend_i32_u(h1) + w7*w8
	nF = w5*w6 + nE&n
	*(*uint32)(unsafe.Add(a, uint32(o)+52)) = uint32(nF)
	h2 = base.B2i32(uint32(es) < uint32(h0)) + base.B2i32(uint32(et) < uint32(es)) + base.B2i32(uint32(h1) < uint32(et))
	eu = h2 + base.I32_wrap_i64(int64(uint64(nE)>>(uint(i)%64)))
	h3 = eu + base.I32_wrap_i64(int64(uint64(nF)>>(uint(i)%64)))
	w9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	xa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	nG = base.I64_extend_i32_u(h3) + w9*xa
	*(*uint32)(unsafe.Add(a, uint32(o)+56)) = uint32(nG)
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = base.I32_wrap_i64(int64(uint64(nG)>>(uint(i)%64))) + (base.B2i32(uint32(eu) < uint32(h2)) + base.B2i32(uint32(h3) < uint32(eu)))
	nH = 0
	h4 = 0
	if l3 <= h4 {
		goto F
	}
	if 4 <= uint32(l3) {
		goto G
	}
	ey = l6
	ez = l0
	eA = o
	eB = l3
	nN = nH
H:
	nO = nN
	U = h4
	h9 = eB
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xj = int64(*(*uint32)(unsafe.Add(a, uint32(eA+U))))
	xk = int64(*(*uint32)(unsafe.Add(a, uint32(ez+U))))
	nP = xj + (nO + xk)
	*(*uint32)(unsafe.Add(a, uint32(ey+U))) = uint32(nP)
	fw = int64(uint64(nP) >> 32)
	ar = U + 4
	eC = h9 - 1
	if eC != 0 {
		nO = fw
		U = ar
		h9 = eC
		goto I
	}
	if uint32(eB) < 4 {
		fx = fw
		goto j
	}
	ia = 0
	ib = ia
	nQ = fw
	V = ia
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = V + (ey + ar)
	at = V + (eA + ar)
	xl = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	au = V + (ez + ar)
	xm = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	nR = xl + (nQ + xm)
	*(*uint32)(unsafe.Add(a, uint32(as))) = uint32(nR)
	av = 4
	xn = int64(*(*uint32)(unsafe.Add(a, uint32(at+av))))
	xo = int64(*(*uint32)(unsafe.Add(a, uint32(au+av))))
	a1 = 32
	nS = xn + (xo + int64(uint64(nR)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+av))) = uint32(nS)
	eD = 8
	xp = int64(*(*uint32)(unsafe.Add(a, uint32(at+eD))))
	xq = int64(*(*uint32)(unsafe.Add(a, uint32(au+eD))))
	nT = xp + (xq + int64(uint64(nS)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+eD))) = uint32(nT)
	eE = 12
	xr = int64(*(*uint32)(unsafe.Add(a, uint32(at+eE))))
	xs = int64(*(*uint32)(unsafe.Add(a, uint32(au+eE))))
	nU = xr + (xs + int64(uint64(nT)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+eE))) = uint32(nU)
	nV = int64(uint64(nU) >> (uint(a1) % 64))
	ic = ib + av
	if eC != ic {
		ib = ic
		nQ = nV
		V = V + 16
		goto J
	}
	fx = nV
j:
	eF = base.I32_wrap_i64(fx)
K:
	if hd == 0 {
		iq = eF
		goto k
	}
	iY = eF
L:
	aM = l6 + l3<<2
	ob = 0
	iZ = 0
	if l3 <= iZ {
		goto M
	}
	if 4 <= uint32(l3) {
		goto N
	}
	fd = aM
	fe = aM
	ff = l6
	fg = l3
	oh = ob
O:
	oi = oh
	ab = iZ
	i4 = fg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(ff+ab))))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(fe+ab))))
	oj = xT + (oi + xU)
	*(*uint32)(unsafe.Add(a, uint32(fd+ab))) = uint32(oj)
	fC = int64(uint64(oj) >> 32)
	aO = ab + 4
	fh = i4 - 1
	if fh != 0 {
		oi = fC
		ab = aO
		i4 = fh
		goto P
	}
	if uint32(fg) < 4 {
		fD = fC
		goto l
	}
	i5 = 0
	i6 = i5
	ok = fC
	ac = i5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = ac + (fd + aO)
	aQ = ac + (ff + aO)
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	aR = ac + (fe + aO)
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	ol = xV + (ok + xW)
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(ol)
	aS = 4
	xX = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+aS))))
	xY = int64(*(*uint32)(unsafe.Add(a, uint32(aR+aS))))
	a5 = 32
	om = xX + (xY + int64(uint64(ol)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+aS))) = uint32(om)
	fi = 8
	xZ = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fi))))
	x0 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fi))))
	on = xZ + (x0 + int64(uint64(om)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fi))) = uint32(on)
	fj = 12
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ+fj))))
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(aR+fj))))
	oo = x1 + (x2 + int64(uint64(on)>>(uint(a5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aP+fj))) = uint32(oo)
	op = int64(uint64(oo) >> (uint(a5) % 64))
	i7 = i6 + aS
	if fh != i7 {
		i6 = i7
		ok = op
		ac = ac + 16
		goto Q
	}
	fD = op
l:
	i8 = base.I32_wrap_i64(fD)
R:
	i9 = i8 + iY
S:
	ja = 2
	jb = s << (uint(ja) % 32)
	ad = l0 + jb
	fk = l3 << (uint(ja) % 32)
	jc = l6 + fk
	oq = 0
	jd = 0
	if l3 <= jd {
		goto T
	}
	if 4 <= uint32(l3) {
		goto U
	}
	fo = ad
	fp = ad
	fq = jc
	fr = l3
	ow = oq
V:
	ox = ow
	af = jd
	ji = fr
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(fq+af))))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(fp+af))))
	oy = yb + (ox + yc)
	*(*uint32)(unsafe.Add(a, uint32(fo+af))) = uint32(oy)
	fF = int64(uint64(oy) >> 32)
	aU = af + 4
	fs = ji - 1
	if fs != 0 {
		ox = fF
		af = aU
		ji = fs
		goto W
	}
	if uint32(fr) < 4 {
		fG = fF
		goto m
	}
	jj = 0
	jk = jj
	oz = fF
	ag = jj
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = ag + (fo + aU)
	aW = ag + (fq + aU)
	yd = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	aX = ag + (fp + aU)
	ye = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	oA = yd + (oz + ye)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(oA)
	aY = 4
	yf = int64(*(*uint32)(unsafe.Add(a, uint32(aW+aY))))
	yg = int64(*(*uint32)(unsafe.Add(a, uint32(aX+aY))))
	a7 = 32
	oB = yf + (yg + int64(uint64(oA)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+aY))) = uint32(oB)
	ft = 8
	yh = int64(*(*uint32)(unsafe.Add(a, uint32(aW+ft))))
	yi = int64(*(*uint32)(unsafe.Add(a, uint32(aX+ft))))
	oC = yh + (yi + int64(uint64(oB)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+ft))) = uint32(oC)
	fu = 12
	yj = int64(*(*uint32)(unsafe.Add(a, uint32(aW+fu))))
	yk = int64(*(*uint32)(unsafe.Add(a, uint32(aX+fu))))
	oD = yj + (yk + int64(uint64(oC)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+fu))) = uint32(oD)
	oE = int64(uint64(oD) >> (uint(a7) % 64))
	jl = jk + aY
	if fs != jl {
		jk = jl
		oz = oE
		ag = ag + 16
		goto X
	}
	fG = oE
m:
	jm = base.I32_wrap_i64(fG)
Y:
	jn = jm + i9
	if jn == 0 {
		goto c
	}
	jo = ad + fk
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = jp + jn
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq
	if uint32(jp) <= uint32(jq) {
		goto c
	}
	aZ = fk + jb + l0 + 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jr = oU + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jr
	if jr == 0 {
		aZ = aZ + 4
		goto Z
	}
c:
	m.StepsLeft = b
	return
s:
	oV = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	js = oV * oW
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(js)
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	f = 32
	jt = oZ*o0 + int64(uint64(js)>>(uint(f)%64))
	j = 4294967295
	ju = oX*oY + jt&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ju)
	o1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	o3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fH = base.I32_wrap_i64(int64(uint64(ju) >> (uint(f) % 64)))
	fI = fH + base.I32_wrap_i64(int64(uint64(jt)>>(uint(f)%64)))
	o5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	jv = base.I64_extend_i32_u(fI) + o5*o6
	jw = o3*o4 + jv&j
	jx = o1*o2 + jw&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(jx)
	o7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	o8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	o9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fJ = base.I32_wrap_i64(int64(uint64(jv) >> (uint(f) % 64)))
	a9 = fJ + base.B2i32(uint32(fI) < uint32(fH))
	ba = a9 + base.I32_wrap_i64(int64(uint64(jw)>>(uint(f)%64)))
	fK = ba + base.I32_wrap_i64(int64(uint64(jx)>>(uint(f)%64)))
	pd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pe = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jy = base.I64_extend_i32_u(fK) + pd*pe
	jz = pb*pc + jy&j
	jA = o9*pa + jz&j
	jB = o7*o8 + jA&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(jB)
	pf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fL = base.B2i32(uint32(a9) < uint32(fJ)) + base.B2i32(uint32(ba) < uint32(a9)) + base.B2i32(uint32(fK) < uint32(ba))
	bb = fL + base.I32_wrap_i64(int64(uint64(jy)>>(uint(f)%64)))
	bc = bb + base.I32_wrap_i64(int64(uint64(jz)>>(uint(f)%64)))
	bd = bc + base.I32_wrap_i64(int64(uint64(jA)>>(uint(f)%64)))
	fM = bd + base.I32_wrap_i64(int64(uint64(jB)>>(uint(f)%64)))
	pn = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	po = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	jC = base.I64_extend_i32_u(fM) + pn*po
	jD = pl*pm + jC&j
	jE = pj*pk + jD&j
	jF = ph*pi + jE&j
	jG = pf*pg + jF&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(jG)
	pp = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ps = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	px = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fN = base.B2i32(uint32(bb) < uint32(fL)) + base.B2i32(uint32(bc) < uint32(bb)) + base.B2i32(uint32(bd) < uint32(bc)) + base.B2i32(uint32(fM) < uint32(bd))
	be = fN + base.I32_wrap_i64(int64(uint64(jC)>>(uint(f)%64)))
	bf = be + base.I32_wrap_i64(int64(uint64(jD)>>(uint(f)%64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(jE)>>(uint(f)%64)))
	bh = bg + base.I32_wrap_i64(int64(uint64(jF)>>(uint(f)%64)))
	fO = bh + base.I32_wrap_i64(int64(uint64(jG)>>(uint(f)%64)))
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jH = base.I64_extend_i32_u(fO) + pz*pA
	jI = px*py + jH&j
	jJ = pv*pw + jI&j
	jK = pt*pu + jJ&j
	jL = pr*ps + jK&j
	jM = pp*pq + jL&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(jM)
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fP = base.B2i32(uint32(be) < uint32(fN)) + base.B2i32(uint32(bf) < uint32(be)) + base.B2i32(uint32(bg) < uint32(bf)) + base.B2i32(uint32(bh) < uint32(bg)) + base.B2i32(uint32(fO) < uint32(bh))
	bi = fP + base.I32_wrap_i64(int64(uint64(jH)>>(uint(f)%64)))
	bj = bi + base.I32_wrap_i64(int64(uint64(jI)>>(uint(f)%64)))
	bk = bj + base.I32_wrap_i64(int64(uint64(jJ)>>(uint(f)%64)))
	bl = bk + base.I32_wrap_i64(int64(uint64(jK)>>(uint(f)%64)))
	bm = bl + base.I32_wrap_i64(int64(uint64(jL)>>(uint(f)%64)))
	fQ = bm + base.I32_wrap_i64(int64(uint64(jM)>>(uint(f)%64)))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	jN = base.I64_extend_i32_u(fQ) + pN*pO
	jO = pL*pM + jN&j
	jP = pJ*pK + jO&j
	jQ = pH*pI + jP&j
	jR = pF*pG + jQ&j
	jS = pD*pE + jR&j
	jT = pB*pC + jS&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(jT)
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	pY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	pZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	p0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fR = base.B2i32(uint32(bi) < uint32(fP)) + base.B2i32(uint32(bj) < uint32(bi)) + base.B2i32(uint32(bk) < uint32(bj)) + base.B2i32(uint32(bl) < uint32(bk)) + base.B2i32(uint32(bm) < uint32(bl)) + base.B2i32(uint32(fQ) < uint32(bm))
	bn = fR + base.I32_wrap_i64(int64(uint64(jN)>>(uint(f)%64)))
	bo = bn + base.I32_wrap_i64(int64(uint64(jO)>>(uint(f)%64)))
	bp = bo + base.I32_wrap_i64(int64(uint64(jP)>>(uint(f)%64)))
	bq = bp + base.I32_wrap_i64(int64(uint64(jQ)>>(uint(f)%64)))
	br = bq + base.I32_wrap_i64(int64(uint64(jR)>>(uint(f)%64)))
	bs = br + base.I32_wrap_i64(int64(uint64(jS)>>(uint(f)%64)))
	fS = bs + base.I32_wrap_i64(int64(uint64(jT)>>(uint(f)%64)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jU = base.I64_extend_i32_u(fS) + p3*p4
	jV = p1*p2 + jU&j
	jW = pZ*p0 + jV&j
	jX = pX*pY + jW&j
	jY = pV*pW + jX&j
	jZ = pT*pU + jY&j
	j0 = pR*pS + jZ&j
	j1 = pP*pQ + j0&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(j1)
	p5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	p6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	p7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	p8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qe = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fT = base.B2i32(uint32(bn) < uint32(fR)) + base.B2i32(uint32(bo) < uint32(bn)) + base.B2i32(uint32(bp) < uint32(bo)) + base.B2i32(uint32(bq) < uint32(bp)) + base.B2i32(uint32(br) < uint32(bq)) + base.B2i32(uint32(bs) < uint32(br)) + base.B2i32(uint32(fS) < uint32(bs))
	bt = fT + base.I32_wrap_i64(int64(uint64(jU)>>(uint(f)%64)))
	bu = bt + base.I32_wrap_i64(int64(uint64(jV)>>(uint(f)%64)))
	bv = bu + base.I32_wrap_i64(int64(uint64(jW)>>(uint(f)%64)))
	bw = bv + base.I32_wrap_i64(int64(uint64(jX)>>(uint(f)%64)))
	bx = bw + base.I32_wrap_i64(int64(uint64(jY)>>(uint(f)%64)))
	by = bx + base.I32_wrap_i64(int64(uint64(jZ)>>(uint(f)%64)))
	bz = by + base.I32_wrap_i64(int64(uint64(j0)>>(uint(f)%64)))
	fU = bz + base.I32_wrap_i64(int64(uint64(j1)>>(uint(f)%64)))
	qh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	j2 = base.I64_extend_i32_u(fU) + qh*qi
	j3 = qf*qg + j2&j
	j4 = qd*qe + j3&j
	j5 = qb*qc + j4&j
	j6 = p9*qa + j5&j
	j7 = p7*p8 + j6&j
	j8 = p5*p6 + j7&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(j8)
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	qk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ql = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fV = base.B2i32(uint32(bt) < uint32(fT)) + base.B2i32(uint32(bu) < uint32(bt)) + base.B2i32(uint32(bv) < uint32(bu)) + base.B2i32(uint32(bw) < uint32(bv)) + base.B2i32(uint32(bx) < uint32(bw)) + base.B2i32(uint32(by) < uint32(bx)) + base.B2i32(uint32(bz) < uint32(by)) + base.B2i32(uint32(fU) < uint32(bz))
	bA = fV + base.I32_wrap_i64(int64(uint64(j2)>>(uint(f)%64)))
	bB = bA + base.I32_wrap_i64(int64(uint64(j3)>>(uint(f)%64)))
	bC = bB + base.I32_wrap_i64(int64(uint64(j4)>>(uint(f)%64)))
	bD = bC + base.I32_wrap_i64(int64(uint64(j5)>>(uint(f)%64)))
	bE = bD + base.I32_wrap_i64(int64(uint64(j6)>>(uint(f)%64)))
	bF = bE + base.I32_wrap_i64(int64(uint64(j7)>>(uint(f)%64)))
	fW = bF + base.I32_wrap_i64(int64(uint64(j8)>>(uint(f)%64)))
	qt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	j9 = base.I64_extend_i32_u(fW) + qt*qu
	ka = qr*qs + j9&j
	kb = qp*qq + ka&j
	kc = qn*qo + kb&j
	kd = ql*qm + kc&j
	ke = qj*qk + kd&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(ke)
	qv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	qz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fX = base.B2i32(uint32(bA) < uint32(fV)) + base.B2i32(uint32(bB) < uint32(bA)) + base.B2i32(uint32(bC) < uint32(bB)) + base.B2i32(uint32(bD) < uint32(bC)) + base.B2i32(uint32(bE) < uint32(bD)) + base.B2i32(uint32(bF) < uint32(bE)) + base.B2i32(uint32(fW) < uint32(bF))
	bG = fX + base.I32_wrap_i64(int64(uint64(j9)>>(uint(f)%64)))
	bH = bG + base.I32_wrap_i64(int64(uint64(ka)>>(uint(f)%64)))
	bI = bH + base.I32_wrap_i64(int64(uint64(kb)>>(uint(f)%64)))
	bJ = bI + base.I32_wrap_i64(int64(uint64(kc)>>(uint(f)%64)))
	bK = bJ + base.I32_wrap_i64(int64(uint64(kd)>>(uint(f)%64)))
	fY = bK + base.I32_wrap_i64(int64(uint64(ke)>>(uint(f)%64)))
	qD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	kf = base.I64_extend_i32_u(fY) + qD*qE
	kg = qB*qC + kf&j
	kh = qz*qA + kg&j
	ki = qx*qy + kh&j
	kj = qv*qw + ki&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(kj)
	qF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	qG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	qH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	qJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fZ = base.B2i32(uint32(bG) < uint32(fX)) + base.B2i32(uint32(bH) < uint32(bG)) + base.B2i32(uint32(bI) < uint32(bH)) + base.B2i32(uint32(bJ) < uint32(bI)) + base.B2i32(uint32(bK) < uint32(bJ)) + base.B2i32(uint32(fY) < uint32(bK))
	bL = fZ + base.I32_wrap_i64(int64(uint64(kf)>>(uint(f)%64)))
	bM = bL + base.I32_wrap_i64(int64(uint64(kg)>>(uint(f)%64)))
	bN = bM + base.I32_wrap_i64(int64(uint64(kh)>>(uint(f)%64)))
	bO = bN + base.I32_wrap_i64(int64(uint64(ki)>>(uint(f)%64)))
	f0 = bO + base.I32_wrap_i64(int64(uint64(kj)>>(uint(f)%64)))
	qL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	kk = base.I64_extend_i32_u(f0) + qL*qM
	kl = qJ*qK + kk&j
	km = qH*qI + kl&j
	kn = qF*qG + km&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(kn)
	qN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	qP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	f1 = base.B2i32(uint32(bL) < uint32(fZ)) + base.B2i32(uint32(bM) < uint32(bL)) + base.B2i32(uint32(bN) < uint32(bM)) + base.B2i32(uint32(bO) < uint32(bN)) + base.B2i32(uint32(f0) < uint32(bO))
	bP = f1 + base.I32_wrap_i64(int64(uint64(kk)>>(uint(f)%64)))
	bQ = bP + base.I32_wrap_i64(int64(uint64(kl)>>(uint(f)%64)))
	bR = bQ + base.I32_wrap_i64(int64(uint64(km)>>(uint(f)%64)))
	f2 = bR + base.I32_wrap_i64(int64(uint64(kn)>>(uint(f)%64)))
	qR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	qS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ko = base.I64_extend_i32_u(f2) + qR*qS
	kp = qP*qQ + ko&j
	kq = qN*qO + kp&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(kq)
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	qU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	f3 = base.B2i32(uint32(bP) < uint32(f1)) + base.B2i32(uint32(bQ) < uint32(bP)) + base.B2i32(uint32(bR) < uint32(bQ)) + base.B2i32(uint32(f2) < uint32(bR))
	bS = f3 + base.I32_wrap_i64(int64(uint64(ko)>>(uint(f)%64)))
	bT = bS + base.I32_wrap_i64(int64(uint64(kp)>>(uint(f)%64)))
	f4 = bT + base.I32_wrap_i64(int64(uint64(kq)>>(uint(f)%64)))
	qV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	kr = base.I64_extend_i32_u(f4) + qV*qW
	ks = qT*qU + kr&j
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(ks)
	f5 = base.B2i32(uint32(bS) < uint32(f3)) + base.B2i32(uint32(bT) < uint32(bS)) + base.B2i32(uint32(f4) < uint32(bT))
	bU = f5 + base.I32_wrap_i64(int64(uint64(kr)>>(uint(f)%64)))
	f6 = bU + base.I32_wrap_i64(int64(uint64(ks)>>(uint(f)%64)))
	qX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	qY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	kt = base.I64_extend_i32_u(f6) + qX*qY
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(kt)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(kt)>>(uint(f)%64))) + (base.B2i32(uint32(bU) < uint32(f5)) + base.B2i32(uint32(f6) < uint32(bU)))
	m.StepsLeft = b
	return
t:
	bV = l3 + l4
	bW = l3 + l5
	if bW <= bV {
		goto aa
	}
	ah = bV
	x = l2
	t = bW
	bX = l1
ab:
	if ah <= 0 {
		goto ac
	}
	f7 = l0 + t<<2
	oG = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.StepsLeft = b - 1
	oH = Fn6407(m, l0, x, t, oG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f7))) = oH
	if ah == 1 {
		goto a
	}
	y = ah
	R = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = R + f7
	bY = 4
	bZ = l0 + R
	aj = R + bX
	oI = *(*int32)(unsafe.Add(a, uint32(aj+bY)))
	m.StepsLeft = b - 1
	oJ = Fn6406(m, bZ+bY, x, t, oI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+bY))) = oJ
	if y == 2 {
		goto a
	}
	b0 = 8
	oK = *(*int32)(unsafe.Add(a, uint32(aj+b0)))
	m.StepsLeft = b - 1
	oL = Fn6406(m, bZ+b0, x, t, oK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b0))) = oL
	if uint32(y) < 4 {
		goto a
	}
	b1 = 12
	oM = *(*int32)(unsafe.Add(a, uint32(aj+b1)))
	m.StepsLeft = b - 1
	oN = Fn6406(m, bZ+b1, x, t, oM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b1))) = oN
	if y == 4 {
		goto a
	}
	b2 = 16
	f8 = R + b2
	oO = *(*int32)(unsafe.Add(a, uint32(aj+b2)))
	m.StepsLeft = b - 1
	oP = Fn6406(m, f8+l0, x, t, oO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b2))) = oP
	if 5 < uint32(y) {
		y = y - 4
		R = f8
		goto ad
	}
a:
	f9 = l4 + l5
	if 0 <= f9 {
		goto c
	}
	ga = 0
	gb = ga - f9<<2
	if gb == ga {
		goto c
	}
	gc = 2
	base.MemoryFill(m, l0+l3<<3+l4<<(uint(gc)%32)+l5<<(uint(gc)%32), int32(0), gb)
	m.StepsLeft = b
	return
aa:
	ah = bW
	x = l1
	t = bV
	bX = l2
	goto ab
ac:
	m.StepsLeft = b - 1
	oF = Fn6407(m, l0, x, t, 0)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	aD = l6 + l3<<2
	eU = 0
	if l3 <= eU {
		goto ae
	}
	if 4 <= uint32(l3) {
		goto af
	}
	aF = aD
	aG = l6
	aH = aD
	Z = l3
	aI = eU
ag:
	if Z&1 != 0 {
		goto ah
	}
	iJ = aF
	iK = aG
	iL = aH
	e5 = aI
	iM = Z
ai:
	if Z == 1 {
		e9 = e5
		goto n
	}
	aJ = iJ
	aK = iK
	aL = iL
	e6 = e5
	iN = iM
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aK)))
	iP = iO - e6
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iP - iQ
	e7 = 4
	iR = *(*int32)(unsafe.Add(a, uint32(aK+e7)))
	iS = base.B2i32(uint32(iP) < uint32(iQ)) + base.B2i32(uint32(iO) < uint32(e6))
	iT = iR - iS
	iU = *(*int32)(unsafe.Add(a, uint32(aL+e7)))
	*(*int32)(unsafe.Add(a, uint32(aJ+e7))) = iT - iU
	iV = base.B2i32(uint32(iT) < uint32(iU)) + base.B2i32(uint32(iR) < uint32(iS))
	e8 = 8
	iW = iN - 2
	if iW != 0 {
		aJ = aJ + e8
		aK = aK + e8
		aL = aL + e8
		e6 = iV
		iN = iW
		goto aj
	}
	e9 = iV
n:
	iX = e9
ak:
	i9 = iq - iX
	goto S
o:
	aw = 0
	m.StepsLeft = b - 1
	Fn6419(m, l0, l1, l2, s, aw, aw, eH)
	a = m.M
	b = m.StepsLeft
	eI = l0 + l3<<2
	m.StepsLeft = b - 1
	Fn6419(m, eI, c, d, s, l4, l5, eH)
	a = m.M
	b = m.StepsLeft
	nW = 0
	if l3 <= aw {
		goto al
	}
	if 4 <= uint32(l3) {
		goto am
	}
	eM = l6
	eN = l0
	eO = eI
	eP = l3
	n2 = nW
an:
	n3 = n2
	X = aw
	im = eP
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xB = int64(*(*uint32)(unsafe.Add(a, uint32(eO+X))))
	xC = int64(*(*uint32)(unsafe.Add(a, uint32(eN+X))))
	n4 = xB + (n3 + xC)
	*(*uint32)(unsafe.Add(a, uint32(eM+X))) = uint32(n4)
	fz = int64(uint64(n4) >> 32)
	ay = X + 4
	eQ = im - 1
	if eQ != 0 {
		n3 = fz
		X = ay
		im = eQ
		goto ao
	}
	if uint32(eP) < 4 {
		fA = fz
		goto p
	}
	in = 0
	io = in
	n5 = fz
	Y = in
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = Y + (eM + ay)
	aA = Y + (eO + ay)
	xD = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	aB = Y + (eN + ay)
	xE = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	n6 = xD + (n5 + xE)
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(n6)
	aC = 4
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(aA+aC))))
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(aB+aC))))
	a3 = 32
	n7 = xF + (xG + int64(uint64(n6)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+aC))) = uint32(n7)
	eR = 8
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eR))))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(aB+eR))))
	n8 = xH + (xI + int64(uint64(n7)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+eR))) = uint32(n8)
	eS = 12
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(aA+eS))))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(aB+eS))))
	n9 = xJ + (xK + int64(uint64(n8)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(az+eS))) = uint32(n9)
	oa = int64(uint64(n9) >> (uint(a3) % 64))
	ip = io + aC
	if eQ != ip {
		io = ip
		n5 = oa
		Y = Y + 16
		goto ap
	}
	fA = oa
p:
	eT = base.I32_wrap_i64(fA)
aq:
	if ih != 0 {
		iY = eT
		goto L
	}
	iq = eT
	goto k
ar:
	eG = l3 << 2
	if eG != 0 {
		goto as
	}
at:
	eH = l6 + l3<<3
	ih = 1
	goto o
D:
	id = 2
	ie = 0
	ig = l6 + l3<<3
	m.StepsLeft = b - 1
	Fn6419(m, l6+l3<<(uint(id)%32), l6, l6+s<<(uint(id)%32), s, ie, ie, ig)
	a = m.M
	b = m.StepsLeft
	eH = ig
	ih = A
	goto o
z:
	if base.B2i32(l3&2147483646 != 16)|a8 != 0 {
		goto ar
	}
	v = l6 + l3<<2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(v))) = w
	hd = ak
	goto E
C:
	m.StepsLeft = b - 1
	Fn6418(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6418(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = ak
	goto b
B:
	m.StepsLeft = b - 1
	Fn6418(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	gM = 0
	m.StepsLeft = b - 1
	Fn6418(m, l6+z, l2, d, r, gM-l5)
	a = m.M
	b = m.StepsLeft
	A = gM
	goto b
A:
	m.StepsLeft = b - 1
	Fn6418(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6418(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn6418(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6418(m, l6+z, l2, d, r, 0-l5)
	a = m.M
	b = m.StepsLeft
	A = ak
	goto b
h:
	if u <= 0 {
		goto q
	}
	gg = 2
	b4 = u<<(uint(gg)%32) + q<<(uint(gg)%32) + l1 - 4
	gh = u + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if oR == 0 {
		goto av
	}
	am = 1
	goto d
v:
	gf = ge + 1
	if gf != 0 {
		b3 = b3 - 4
		ge = gf
		goto u
	}
	goto h
q:
	if q == 0 {
		al = S
		goto f
	}
	gj = (q - 1) << 2
	gk = *(*int32)(unsafe.Add(a, uint32(l1+gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(c+gj)))
	if gk != gl {
		goto aw
	}
	if q < 2 {
		al = S
		goto f
	}
	gn = q<<2 - 8
	gp = q - 1
	b5 = l1 + gn
	b6 = c + gn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b5)))
	gr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gq == gr {
		goto ay
	}
	if uint32(gr) < uint32(gq) {
		goto az
	}
	gu = -1
aA:
	al = gu
f:
	am = al
	goto d
av:
	gi = gh - 1
	if 2 <= gi {
		b4 = b4 - 4
		gh = gi
		goto au
	}
	goto q
aw:
	if uint32(gl) < uint32(gk) {
		goto aB
	}
	gm = -1
aC:
	am = gm
	goto d
aB:
	gm = 1
	goto aC
ay:
	gs = 4
	gt = gp - 1
	if 0 < gt {
		gp = gt
		b5 = b5 - gs
		b6 = b6 - gs
		goto ax
	}
	al = S
	goto f
az:
	gu = 1
	goto aA
i:
	if l5 <= 0 {
		goto r
	}
	gy = 2
	b8 = l5<<(uint(gy)%32) + r<<(uint(gy)%32) + d - 4
	gz = l5 + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if oT == 0 {
		goto aE
	}
	ap = 1
	goto e
x:
	gx = gw + 1
	if gx != 0 {
		b7 = b7 - 4
		gw = gx
		goto w
	}
	goto i
r:
	if r == 0 {
		ao = an
		goto g
	}
	gB = (r - 1) << 2
	gC = *(*int32)(unsafe.Add(a, uint32(d+gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(l2+gB)))
	if gC != gD {
		goto aF
	}
	if r < 2 {
		ao = an
		goto g
	}
	gF = r<<2 - 8
	gG = r - 1
	b9 = d + gF
	ca = l2 + gF
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b9)))
	gI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gH == gI {
		goto aH
	}
	if uint32(gI) < uint32(gH) {
		goto aI
	}
	gL = -1
aJ:
	ao = gL
g:
	ap = ao
	goto e
aE:
	gA = gz - 1
	if 2 <= gA {
		b8 = b8 - 4
		gz = gA
		goto aD
	}
	goto r
aF:
	if uint32(gD) < uint32(gC) {
		goto aK
	}
	gE = -1
aL:
	ap = gE
	goto e
aK:
	gE = 1
	goto aL
aH:
	gJ = 4
	gK = gG - 1
	if 0 < gK {
		gG = gK
		b9 = b9 - gJ
		ca = ca - gJ
		goto aG
	}
	ao = an
	goto g
aI:
	gL = 1
	goto aJ
F:
	eF = 0
	goto K
G:
	B = l6
	C = l0
	D = o
	h5 = l3
	nI = nH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	xc = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	nJ = xb + (nI + xc)
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(nJ)
	T = 4
	xd = int64(*(*uint32)(unsafe.Add(a, uint32(D+T))))
	xe = int64(*(*uint32)(unsafe.Add(a, uint32(C+T))))
	a0 = 32
	nK = xd + xe + int64(uint64(nJ)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+T))) = uint32(nK)
	ev = 8
	xf = int64(*(*uint32)(unsafe.Add(a, uint32(D+ev))))
	xg = int64(*(*uint32)(unsafe.Add(a, uint32(C+ev))))
	nL = xf + xg + int64(uint64(nK)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+ev))) = uint32(nL)
	ew = 12
	xh = int64(*(*uint32)(unsafe.Add(a, uint32(D+ew))))
	xi = int64(*(*uint32)(unsafe.Add(a, uint32(C+ew))))
	nM = xh + xi + int64(uint64(nL)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(B+ew))) = uint32(nM)
	fv = int64(uint64(nM) >> (uint(a0) % 64))
	ex = 16
	h6 = B + ex
	h7 = D + ex
	h8 = C + ex
	aq = h5 - T
	if uint32(T) <= uint32(aq) {
		B = h6
		C = h8
		D = h7
		h5 = aq
		nI = fv
		goto aM
	}
	if aq == 0 {
		fx = fv
		goto j
	}
	ey = h6
	ez = h8
	eA = h7
	eB = aq
	nN = fv
	goto H
as:
	base.MemoryFill(m, l6+eG, int32(0), eG)
	goto at
al:
	eT = 0
	goto aq
am:
	E = l6
	F = l0
	G = eI
	ii = l3
	nX = nW
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xt = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	xu = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	nY = xt + (nX + xu)
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(nY)
	W = 4
	xv = int64(*(*uint32)(unsafe.Add(a, uint32(G+W))))
	xw = int64(*(*uint32)(unsafe.Add(a, uint32(F+W))))
	a2 = 32
	nZ = xv + xw + int64(uint64(nY)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+W))) = uint32(nZ)
	eJ = 8
	xx = int64(*(*uint32)(unsafe.Add(a, uint32(G+eJ))))
	xy = int64(*(*uint32)(unsafe.Add(a, uint32(F+eJ))))
	n0 = xx + xy + int64(uint64(nZ)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+eJ))) = uint32(n0)
	eK = 12
	xz = int64(*(*uint32)(unsafe.Add(a, uint32(G+eK))))
	xA = int64(*(*uint32)(unsafe.Add(a, uint32(F+eK))))
	n1 = xz + xA + int64(uint64(n0)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(E+eK))) = uint32(n1)
	fy = int64(uint64(n1) >> (uint(a2) % 64))
	eL = 16
	ij = E + eL
	ik = G + eL
	il = F + eL
	ax = ii - W
	if uint32(W) <= uint32(ax) {
		E = ij
		F = il
		G = ik
		ii = ax
		nX = fy
		goto aN
	}
	if ax == 0 {
		fA = fy
		goto p
	}
	eM = ij
	eN = il
	eO = ik
	eP = ax
	n2 = fy
	goto an
ae:
	iX = 0
	goto ak
af:
	H = aD
	I = l6
	J = aD
	ir = l3
	eV = eU
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(I)))
	it = is - eV
	iu = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(H))) = it - iu
	iv = 4
	iw = *(*int32)(unsafe.Add(a, uint32(I+iv)))
	if uint32(is) < uint32(eV) {
		goto aP
	}
	ix = 0
aQ:
	eW = iw + (ix - base.B2i32(uint32(it) < uint32(iu)))
	eX = 4
	iy = *(*int32)(unsafe.Add(a, uint32(J+eX)))
	*(*int32)(unsafe.Add(a, uint32(H+iv))) = eW - iy
	eY = 8
	iz = *(*int32)(unsafe.Add(a, uint32(I+eY)))
	eZ = iz - base.B2i32(uint32(eW) < uint32(iy)) - base.B2i32(uint32(iw) < uint32(eW))
	iA = *(*int32)(unsafe.Add(a, uint32(J+eY)))
	*(*int32)(unsafe.Add(a, uint32(H+eY))) = eZ - iA
	e0 = 12
	iB = *(*int32)(unsafe.Add(a, uint32(I+e0)))
	e1 = iB - base.B2i32(uint32(eZ) < uint32(iA)) - base.B2i32(uint32(iz) < uint32(eZ))
	iC = *(*int32)(unsafe.Add(a, uint32(J+e0)))
	*(*int32)(unsafe.Add(a, uint32(H+e0))) = e1 - iC
	e2 = base.B2i32(uint32(iB) < uint32(e1)) + base.B2i32(uint32(e1) < uint32(iC))
	e3 = 16
	iD = H + e3
	iE = J + e3
	iF = I + e3
	aE = ir - eX
	if uint32(eX) <= uint32(aE) {
		H = iD
		I = iF
		J = iE
		ir = aE
		eV = e2
		goto aO
	}
	if aE == 0 {
		e9 = e2
		goto n
	}
	aF = iD
	aG = iF
	aH = iE
	Z = aE
	aI = e2
	goto ag
aP:
	ix = -1
	goto aQ
ah:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	iH = iG - aI
	iI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH - iI
	e4 = 4
	iJ = aF + e4
	iK = aG + e4
	iL = aH + e4
	e5 = base.B2i32(uint32(iH) < uint32(iI)) + base.B2i32(uint32(iG) < uint32(aI))
	iM = Z - 1
	goto ai
M:
	i8 = 0
	goto R
N:
	K = aM
	L = aM
	N = l6
	i0 = l3
	oc = ob
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	od = xL + (oc + xM)
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(od)
	aa = 4
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(N+aa))))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(L+aa))))
	a4 = 32
	oe = xN + xO + int64(uint64(od)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+aa))) = uint32(oe)
	fa = 8
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(N+fa))))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(L+fa))))
	of = xP + xQ + int64(uint64(oe)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+fa))) = uint32(of)
	fb = 12
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(N+fb))))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(L+fb))))
	og = xR + xS + int64(uint64(of)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(K+fb))) = uint32(og)
	fB = int64(uint64(og) >> (uint(a4) % 64))
	fc = 16
	i1 = K + fc
	i2 = N + fc
	i3 = L + fc
	aN = i0 - aa
	if uint32(aa) <= uint32(aN) {
		K = i1
		L = i3
		N = i2
		i0 = aN
		oc = fB
		goto aR
	}
	if aN == 0 {
		fD = fB
		goto l
	}
	fd = i1
	fe = i3
	ff = i2
	fg = aN
	oh = fB
	goto O
T:
	jm = 0
	goto Y
U:
	O = ad
	P = ad
	Q = jc
	je = l3
	or = oq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	os = x3 + (or + x4)
	*(*uint32)(unsafe.Add(a, uint32(O))) = uint32(os)
	ae = 4
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ae))))
	x6 = int64(*(*uint32)(unsafe.Add(a, uint32(P+ae))))
	a6 = 32
	ot = x5 + x6 + int64(uint64(os)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+ae))) = uint32(ot)
	fl = 8
	x7 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+fl))))
	x8 = int64(*(*uint32)(unsafe.Add(a, uint32(P+fl))))
	ou = x7 + x8 + int64(uint64(ot)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+fl))) = uint32(ou)
	fm = 12
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+fm))))
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(P+fm))))
	ov = x9 + ya + int64(uint64(ou)>>(uint(a6)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+fm))) = uint32(ov)
	fE = int64(uint64(ov) >> (uint(a6) % 64))
	fn = 16
	jf = O + fn
	jg = Q + fn
	jh = P + fn
	aT = je - ae
	if uint32(ae) <= uint32(aT) {
		O = jf
		P = jh
		Q = jg
		je = aT
		or = fE
		goto aS
	}
	if aT == 0 {
		fG = fE
		goto m
	}
	fo = jf
	fp = jh
	fq = jg
	fr = aT
	ow = fE
	goto V
}
func Fn7121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, ac, c, d, g, F, ad, r, h, G, ae, f, i, s, l, t int32
	var H, n, I, af, u, J, ag, v, K, L, ah, w, N, ai, x, y int32
	var O, aj, P, ak, al, Q, z, e, j, R, S, T, am, A, U, an int32
	var B, V, W, ao, o, X, ap, p, q, Y, Z, aa, C, ab, D, aq int32
	var ar, as, k int32
	E = 0
	if l0 == E {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ac&2 == 0 {
		goto c
	}
	c = 10737488
g:
	if l3 <= 0 {
		goto h
	}
	d = l3
	g = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if F < 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+c))))
	if ad != 224 {
		goto d
	}
	r = 1
	if r < d {
		d = d - r
		g = g + r
		goto i
	}
	m.StepsLeft = b
	return 0
c:
	c = 10737616
	goto g
a:
	m.StepsLeft = b
	return k
b:
	s = -1
	if f&3 != 0 {
		k = s
		goto a
	}
	if f == 0 {
		goto j
	}
	if 5 <= f {
		goto k
	}
	e = l1
	j = i
	R = 3
l:
	S = 255
	T = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= T {
		goto m
	}
	A = S
n:
	U = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= U {
		goto o
	}
	B = S
p:
	V = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= W {
		goto q
	}
	o = V
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if 0 <= X {
		goto s
	}
	p = V
t:
	if base.I32_extend8_s(A|B|o|p) < 0 {
		k = s
		goto a
	}
	q = 255
	Y = B&q<<12 | A&q<<18
	Z = o << 6 & 16320
	aa = Y | Z
	C = int32(uint32(Y) >> 16)
	ab = 61
	if l4 == -1 {
		goto u
	}
	D = l4
v:
	switch D - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	ar = p | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	as = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(as)
e:
	k = R - D
	goto a
h:
	f = l3
	i = l2
	goto b
d:
	if uint32(d) < 4 {
		goto y
	}
	h = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l2+l3-1+h))))
	if G < 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	if ae&236 != 224 {
		goto f
	}
	if 4 < d+h {
		h = h - 1
		goto z
	}
	k = -1
	goto a
y:
	f = d
	i = g
	goto b
A:
	f = d + h
	i = g
	goto b
f:
	goto A
j:
	m.StepsLeft = b
	return 0
k:
	l = 0
	t = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 255
	n = i + t
	I = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= I {
		goto C
	}
	u = H
D:
	J = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if 0 <= J {
		goto E
	}
	v = H
F:
	K = 255
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if 0 <= L {
		goto G
	}
	w = K
H:
	N = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	if 0 <= N {
		goto I
	}
	x = K
J:
	if base.I32_extend8_s(u|v|w|x) < 0 {
		k = s
		goto a
	}
	y = l + l1
	O = w << 6
	aj = x | O
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(aj)
	P = v << 12
	ak = int32(uint32(P|O&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(ak)
	al = int32(uint32(P&983040|u<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(al)
	Q = l + 3
	z = t + 4
	if z < f-4 {
		l = Q
		t = z
		goto B
	}
	e = Q + l1
	j = i + z
	R = l + 6
	goto l
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I+c))))
	u = af
	goto D
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
	v = ag
	goto F
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	w = ah
	goto H
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	x = ai
	goto J
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(T+c))))
	A = am
	goto n
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(U+c))))
	B = an
	goto p
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+W))))
	o = ao
	goto r
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X+c))))
	p = ap
	goto t
w:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	aq = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
	goto e
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	goto e
u:
	D = base.B2i32(p&q == ab) + base.B2i32(o&q == ab)
	goto v
}
func Fn7127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bc, cJ, t, bd, cK, be, bf, J, v, K, L, bg, bh, N, bi, bj int32
	var bk, bl, bm, bn, cL, g, i, cM, cN, j, O, cO, P, Q, bo, cP int32
	var bp, bq, br, R, S, cQ, T, bs, U, V, bt, cR, W, X, cS, cT int32
	var k, cU, cV, l, Y, cW, Z, aa, bu, cX, bv, bw, bx, ab, ac, cY int32
	var ad, by, ae, af, bz, cZ, ag, ah, bA, bB, ai, w, aj, ak, bC, bD int32
	var al, bE, bF, bG, bH, bI, bJ, c0, d, c1, c2, n, am, c3, an, ao int32
	var bK, c4, bL, bM, bN, ap, aq, c5, ar, bO, as, at, bP, c6, au, c7 int32
	var c8, bQ, c9, da, db, o, av, dc, aw, ax, bR, dd, bS, bT, bU, ay int32
	var az, de, aA, bV, aB, aC, bW, df, aD, x, dg, dh, di, bX, dj, bY int32
	var bZ, aE, y, aF, aG, b0, b1, aH, b2, b3, b4, b5, b6, b7, dk, p int32
	var dl, dm, q, aI, dn, aJ, aK, b8, do, b9, ca, cb, aL, aM, dp, aN int32
	var cc, aO, aP, cd, dq, aQ, h, dr, ds, f, aR, dt, du, aS, aT, ce int32
	var dv, cf, cg, ch, aU, aV, dw, aW, ci, z, e, dx, dy, r, dz, dA int32
	var dB, s, aX, dC, aY, aZ, cj, dD, ck, cl, cm, a0, a1, dE, a2, cn int32
	var a3, a4, co, dF, a5, A, dG, dH, cp, dI, dJ, a6, dK, dL, cq, dM int32
	var cr, dN, dO, dP, cs, dQ, ct, dR, cu, cv, dS, u, a7, a8, cw, cx int32
	var B, a9, dT, cy, dU, ba, dV, dW, cz, dX, cA, cB, dY, cC, dZ, bb int32
	var cD, cE, d0, cF, d1, cG, d2, d3, d4, cH, d5, c int32
	var cI, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _ = cM, cU, c1, da, dl, dr, dA
	bc = 0
	cJ = m.G0
	t = cJ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = bc
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = cI
	*(*int64)(unsafe.Add(b, uint32(l1))) = cI
	bd = 1
	if l0 == bc {
		c = bd
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch cK {
	case 0, 10:
		c = bd
		goto b
	default:
	}
	be = 8848136
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bf == 0 {
		goto q
	}
	J = l0 + 1
	v = be
	K = 9
	L = bf
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = 0
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(K == bg)|(base.B2i32(L != bh)|base.B2i32(bh == bg)) != 0 {
		bk = v
		bl = L
		goto s
	}
	N = 1
	bi = v + N
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bj != 0 {
		J = J + N
		v = bi
		K = K - N
		L = bj
		goto r
	}
	bk = bi
	bl = 0
s:
	bm = bk
	bn = bl
t:
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if bn-cL == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, cF, 8801827)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 107, cG, cG)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = cF
b:
	m.G0 = t + 16
	m.StepsLeft = a
	return c
v:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8801827)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 105, cH, cH)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	c = g
	goto b
q:
	bm = be
	bn = 0
	goto t
u:
	g = 0
	i = l0 + 10
	cM = 8986310
	cN = m.G0
	j = cN - 32
	C = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(j))) = C
	O = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if O == g {
		goto w
	}
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if cO != 0 {
		goto x
	}
	V = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = V + 1
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(i+V))))
	if cR == O {
		V = bt
		goto y
	}
	W = bt - 1
e:
	X = W + i
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cS != 52 {
		c = g
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(X)+1)))
	if cT != 44 {
		c = g
		goto b
	}
	k = X + 2
	cU = 8986310
	cV = m.G0
	l = cV - 32
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l))) = D
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if Y == 0 {
		goto z
	}
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if cW != 0 {
		goto A
	}
	af = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = af + 1
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(k+af))))
	if cZ == Y {
		af = bz
		goto B
	}
	ag = bz - 1
f:
	ah = ag + k
	bA = 8822093
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bB == 0 {
		goto C
	}
	ai = ah + 1
	w = bA
	aj = 8
	ak = bB
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(aj == bC)|(base.B2i32(ak != bD)|base.B2i32(bD == bC)) != 0 {
		bG = w
		bH = ak
		goto E
	}
	al = 1
	bE = w + al
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if bF != 0 {
		ai = ai + al
		w = bE
		aj = aj - al
		ak = bF
		goto D
	}
	bG = bE
	bH = 0
E:
	bI = bG
	bJ = bH
F:
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if bJ-c0 == 0 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8801827)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 106, bQ, bQ)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	c = g
	goto b
w:
	W = 0
	goto e
x:
	P = 8986311
	Q = O
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = j + int32(uint32(Q)>>3)&28
	cP = *(*int32)(unsafe.Add(b, uint32(bo)))
	bp = 1
	*(*int32)(unsafe.Add(b, uint32(bo))) = int32(int64(cP) | int64(bp<<(uint(Q)%32)))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bq != 0 {
		P = P + bp
		Q = bq
		goto I
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if br == 0 {
		U = i
		goto g
	}
	R = i
	S = br
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(j+int32(uint32(S)>>3)&28)))
	if int32(uint32(cQ)>>(uint(S)%32))&1 == 0 {
		U = R
		goto g
	}
	T = R + 1
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bs != 0 {
		R = T
		S = bs
		goto J
	}
	U = T
g:
	W = U - i
	goto e
K:
	da = 8945681
	db = m.G0
	o = db - 32
	F = 0
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(o))) = F
	av = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if av == 0 {
		goto L
	}
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if dc != 0 {
		goto M
	}
	aC = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = aC + 1
	df = int32(*(*uint8)(unsafe.Add(b, uint32(d+aC))))
	if df == av {
		aC = bW
		goto N
	}
	aD = bW - 1
h:
	x = aD + d
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if dg != 10 {
		goto O
	}
	bY = 8847845
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(x+1))))
	if bZ == 0 {
		goto P
	}
	aE = x + 2
	y = bY
	aF = 8
	aG = bZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 0
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(aF == b0)|(base.B2i32(aG != b1)|base.B2i32(b1 == b0)) != 0 {
		b4 = y
		b5 = aG
		goto R
	}
	aH = 1
	b2 = y + aH
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if b3 != 0 {
		aE = aE + aH
		y = b2
		aF = aF - aH
		aG = b3
		goto Q
	}
	b4 = b2
	b5 = 0
R:
	b6 = b4
	b7 = b5
S:
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if b7-dk != 0 {
		goto v
	}
	p = x + 10
	dl = 8986310
	dm = m.G0
	q = dm - 32
	G = 0
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(q))) = G
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if aI == 0 {
		goto T
	}
	dn = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if dn != 0 {
		goto U
	}
	aP = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = aP + 1
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(p+aP))))
	if dq == aI {
		aP = cd
		goto V
	}
	aQ = cd - 1
i:
	h = aQ + p
	dr = 8897256
	ds = m.G0
	f = ds - 32
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if aR != 0 {
		goto W
	}
X:
	m.StepsLeft = a - 1
	du = Fn17662(m, h, base.I32_extend8_s(aR))
	b = m.M
	a = m.StepsLeft
	z = du
c:
	m.G0 = f + 32
	e = z - h + h
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	dy = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dy)
	m.StepsLeft = a - 1
	r = Fn7985(m, h)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dx)
	dA = 8986310
	dB = m.G0
	s = dB - 32
	I = 0
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+16)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(s))) = I
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if aX == 0 {
		goto Y
	}
	dC = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if dC != 0 {
		goto Z
	}
	a4 = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	co = a4 + 1
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(e+a4))))
	if dF == aX {
		a4 = co
		goto aa
	}
	a5 = co - 1
j:
	A = a5 + e
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A
	if r == 0 {
		goto ab
	}
	if r == 0 {
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(r)+12))
	a6 = dJ
ad:
	if 0 < a6 {
		goto ae
	}
	if a6 != 0 {
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dO != 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, cs, 8801827)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 130, ct, ct)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	c = cs
	goto b
z:
	ag = 0
	goto f
A:
	Z = 8986311
	aa = Y
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = l + int32(uint32(aa)>>3)&28
	cX = *(*int32)(unsafe.Add(b, uint32(bu)))
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(bu))) = int32(int64(cX) | int64(bv<<(uint(aa)%32)))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bw != 0 {
		Z = Z + bv
		aa = bw
		goto af
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bx == 0 {
		ae = k
		goto k
	}
	ab = k
	ac = bx
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = *(*int32)(unsafe.Add(b, uint32(l+int32(uint32(ac)>>3)&28)))
	if int32(uint32(cY)>>(uint(ac)%32))&1 == 0 {
		ae = ab
		goto k
	}
	ad = ab + 1
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if by != 0 {
		ab = ad
		ac = by
		goto ag
	}
	ae = ad
k:
	ag = ae - k
	goto f
C:
	bI = bA
	bJ = 0
	goto F
G:
	d = ah + 9
	c1 = 8986228
	c2 = m.G0
	n = c2 - 32
	E = 0
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(n))) = E
	am = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if am == 0 {
		goto ah
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if c3 != 0 {
		goto ai
	}
	at = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = at + 1
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(d+at))))
	if c6 == am {
		at = bP
		goto aj
	}
	au = bP - 1
l:
	if au != 0 {
		goto K
	}
	goto H
ah:
	au = 0
	goto l
ai:
	an = 8986229
	ao = am
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = n + int32(uint32(ao)>>3)&28
	c4 = *(*int32)(unsafe.Add(b, uint32(bK)))
	bL = 1
	*(*int32)(unsafe.Add(b, uint32(bK))) = int32(int64(c4) | int64(bL<<(uint(ao)%32)))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bM != 0 {
		an = an + bL
		ao = bM
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bN == 0 {
		as = d
		goto m
	}
	ap = d
	aq = bN
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(n+int32(uint32(aq)>>3)&28)))
	if int32(uint32(c5)>>(uint(aq)%32))&1 == 0 {
		as = ap
		goto m
	}
	ar = ap + 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bO != 0 {
		ap = ar
		aq = bO
		goto al
	}
	as = ar
m:
	au = as - d
	goto l
a:
	m.StepsLeft = a
	return 0
L:
	aD = 0
	goto h
M:
	aw = 8945682
	ax = av
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = o + int32(uint32(ax)>>3)&28
	dd = *(*int32)(unsafe.Add(b, uint32(bR)))
	bS = 1
	*(*int32)(unsafe.Add(b, uint32(bR))) = int32(int64(dd) | int64(bS<<(uint(ax)%32)))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if bT != 0 {
		aw = aw + bS
		ax = bT
		goto am
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bU == 0 {
		aB = d
		goto n
	}
	ay = d
	az = bU
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	de = *(*int32)(unsafe.Add(b, uint32(o+int32(uint32(az)>>3)&28)))
	if int32(uint32(de)>>(uint(az)%32))&1 == 0 {
		aB = ay
		goto n
	}
	aA = ay + 1
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if bV != 0 {
		ay = aA
		az = bV
		goto an
	}
	aB = aA
n:
	aD = aB - d
	goto h
O:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8801827)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bX = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 112, bX, bX)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	c = g
	goto b
P:
	b6 = bY
	b7 = 0
	goto S
T:
	aQ = 0
	goto i
U:
	aJ = 8986311
	aK = aI
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = q + int32(uint32(aK)>>3)&28
	do = *(*int32)(unsafe.Add(b, uint32(b8)))
	b9 = 1
	*(*int32)(unsafe.Add(b, uint32(b8))) = int32(int64(do) | int64(b9<<(uint(aK)%32)))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if ca != 0 {
		aJ = aJ + b9
		aK = ca
		goto ao
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if cb == 0 {
		aO = p
		goto o
	}
	aL = p
	aM = cb
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dp = *(*int32)(unsafe.Add(b, uint32(q+int32(uint32(aM)>>3)&28)))
	if int32(uint32(dp)>>(uint(aM)%32))&1 == 0 {
		aO = aL
		goto o
	}
	aN = aL + 1
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cc != 0 {
		aL = aN
		aM = cc
		goto ap
	}
	aO = aN
o:
	aQ = aO - p
	goto i
aq:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(b, uint32(f))) = H
	aS = 8897257
	aT = aR
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = f + int32(uint32(aT)>>3)&28
	dv = *(*int32)(unsafe.Add(b, uint32(ce)))
	cf = 1
	*(*int32)(unsafe.Add(b, uint32(ce))) = int32(int64(dv) | int64(cf<<(uint(aT)%32)))
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cg != 0 {
		aS = aS + cf
		aT = cg
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ch == 0 {
		z = h
		goto c
	}
	aU = h
	aV = ch
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dw = *(*int32)(unsafe.Add(b, uint32(f+int32(uint32(aV)>>3)&28)))
	if int32(uint32(dw)>>(uint(aV)%32))&1 != 0 {
		z = aU
		goto c
	}
	aW = aU + 1
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if ci != 0 {
		aU = aW
		aV = ci
		goto as
	}
	z = aW
	goto c
W:
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if dt != 0 {
		goto aq
	}
	goto X
Y:
	a5 = 0
	goto j
Z:
	aY = 8986311
	aZ = aX
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = s + int32(uint32(aZ)>>3)&28
	dD = *(*int32)(unsafe.Add(b, uint32(cj)))
	ck = 1
	*(*int32)(unsafe.Add(b, uint32(cj))) = int32(int64(dD) | int64(ck<<(uint(aZ)%32)))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cl != 0 {
		aY = aY + ck
		aZ = cl
		goto at
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cm == 0 {
		a3 = e
		goto p
	}
	a0 = e
	a1 = cm
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(s+int32(uint32(a1)>>3)&28)))
	if int32(uint32(dE)>>(uint(a1)%32))&1 == 0 {
		a3 = a0
		goto p
	}
	a2 = a0 + 1
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cn != 0 {
		a0 = a2
		a1 = cn
		goto au
	}
	a3 = a2
p:
	a5 = a3 - e
	goto j
ab:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8801827)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cp = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 114, cp, cp)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = g
	goto b
d:
	cu = t + 12
	cv = l1 + 4
	if r == 0 {
		goto av
	}
	dS = *(*int32)(unsafe.Add(b, uint32(r)+12))
	u = dS
aw:
	a7 = *(*int32)(unsafe.Add(b, uint32(cu)))
	if 0 < u {
		goto ax
	}
	cD = a7
ay:
	*(*int32)(unsafe.Add(b, uint32(cu))) = cD
	cE = 1
az:
	c = cE
	goto b
ac:
	a6 = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A + 1
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dK == 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, cq, 8801827)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 129, cr, cr)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	c = cq
	goto b
av:
	u = 0
	goto aw
ax:
	if u != 0 {
		goto aA
	}
aB:
	a8 = 1
	cw = u << (uint(a8) % 32)
	if cw <= a8 {
		goto aC
	}
	cx = cw
aD:
	B = 0
	a9 = 0
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(B+a7))))
	cy = (dT - 48) & 255
	if uint32(cy) <= 54 {
		goto aF
	}
	ba = -1
aG:
	if ba < 0 {
		goto aH
	}
	cA = 1
	cB = cv + int32(uint32(B)>>(uint(cA)%32))
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	cC = 4
	dZ = int32(int64(dY) | int64(ba<<(uint((a9^-1)&cC)%32)))
	*(*uint8)(unsafe.Add(b, uint32(cB))) = uint8(dZ)
	bb = B + cA
	if cx != bb {
		B = bb
		a9 = a9 + cC
		goto aE
	}
	cD = bb + a7
	goto ay
aA:
	base.MemoryFill(m, cv, int32(0), u)
	goto aB
aC:
	cx = a8
	goto aD
aF:
	dU = *(*int32)(unsafe.Add(b, uint32(cy<<2)+uint32(_consts[49])))
	ba = dU
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8415109)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cz = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 103, cz, cz)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cE = 0
	goto az
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, bJ, bK, bL, bM, ax, bN, q, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ay, b1, b2, b3, b4, az, b5, d, b6, e int32
	var b7, r, aA, b8, c, n, B, C, D, b9, aB, ca, E, s, aC, aD int32
	var aE, F, aF, aG, G, H, aH, aI, I, J, aJ, K, L, aK, N, O int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, cb, P, aT, aU, Q, aV, R, S int32
	var aW, T, U, aX, V, W, aY, aZ, h, cc, cd, i, ce, cf, cg, ch int32
	var X, a0, ci, cj, ck, cl, cm, cn, Y, co, g, cp, t, Z, cq, u int32
	var aa, a1, a2, v, ab, a3, cr, w, a4, cs, x, ac, a5, a6, a7, ct int32
	var y, o, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ad int32
	var a8, cH, cI, cJ, ae, af, cK, a9, cL, j, f, ba, cM, bb, cN, bc int32
	var cO, bd, cP, be, cQ, bf, bg, p, k, bh, cR, bi, bj, cS, bk, ag int32
	var cT, bl, bm, bn, cU, bo, ah, bp, bq, ai, cV, br, bs, bt, cW, bu int32
	var bv, bw, cX, bx, cY, cZ, c0, c1, c2, c3, c4, by, l, c5, c6, aj int32
	var c7, c8, c9, da, db, dc, dd, de, bz, bA, df, bB, ak, dg, z, al int32
	var A, am, bC, an, bD, dh, di, ao, ap, bE, aq, dj, dk, ar, dl, dm int32
	var bF, bG, as, at, dn, do, bH, dp, dq, dr, au, bI, ds, dt, du int32
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == av {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bK != 0 {
		goto p
	}
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8541801)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 101, ax, ax)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bO == 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if bW != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if base.B2i32(bY != 0) == 0 {
		goto q
	}
c:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8541801)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 112, ay, ay)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b2 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	d = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(e == r) != 0 {
		at = r
		goto g
	}
	if l1 == 0 {
		goto s
	}
	c = l1
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = C - 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b9&4 != 0 {
		goto u
	}
	if C == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(cb+D<<2)))
	aT = 0
	aU = 16
	Q = int32(uint32(P) >> (uint(aU) % 32))
	if Q != 0 {
		goto w
	}
	aV = aT
x:
	if Q != 0 {
		goto y
	}
	R = P
z:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto A
	}
	aW = 0
B:
	if S != 0 {
		goto C
	}
	T = R
D:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto E
	}
	aX = 0
F:
	if U != 0 {
		goto G
	}
	V = T
H:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto I
	}
	aY = 0
J:
	if W != 0 {
		goto K
	}
	aZ = V
L:
	h = D<<5 | base.B2i32(P != aT) | aV | aW | aX | aY + base.B2i32(1 < uint32(aZ))
h:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if h < 128 {
		goto b
	}
	i = cd + 2
	m.StepsLeft = b - 1
	ce = Fn6472(m, d, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cg = Fn6472(m, e, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cm = Fn6879(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
i:
	Y = 0
	co = m.G0
	g = co - 16
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != 0 {
		o = Y
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		o = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cq == Y {
		goto O
	}
	u = 0
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u ^ -1
	aa = u & 1
	if t < 2 {
		o = aa
		goto d
	}
	if t != 2 {
		goto Q
	}
	a6 = aa
	a7 = 1
R:
	ct = *(*int32)(unsafe.Add(a, uint32(Z+a7<<2)))
	if ct != 0 {
		goto S
	}
	y = -1
T:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y ^ -1
	o = y & a6
d:
	if o != 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu | 4
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cv | 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cw&1 != 0 {
		goto U
	}
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cC = Fn6431(m, e, d, cB)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cF = Fn6431(m, d, e, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto b
	}
	ad = 0
	if h < ad {
		ae = ad
		goto j
	}
	a8 = int32(uint32(h) >> 5)
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cH <= a8 {
		ae = ad
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+a8<<2)))
	ae = int32(uint32(cJ)>>(uint(h)%32)) & 1
j:
	af = 0
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G0
	j = cL - 16
	if ae != 0 {
		goto W
	}
	f = af
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ba = f & (a9 ^ cK)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9 ^ ba
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cM ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bc = f & (bb ^ cN)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb ^ bc
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cO ^ bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	be = f & (bd ^ cP) & 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd ^ be
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cQ ^ be
	if i <= 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 1 {
		goto Y
	}
	bp = af
Z:
	bq = bp << 2
	ai = bf + bq
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	br = bq + bg
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bt = f & (bs ^ cV)
	*(*int32)(unsafe.Add(a, uint32(br))) = bs ^ bt
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW ^ bt
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if bx != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	c0 = Fn6884(m, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto b
	}
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c3 = Fn6430(m, 0, q, q, c2, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	l = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if l == 0 {
		as = 0
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c8 = Fn6475(m, l, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	da = Fn6434(m, aj, by, l)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dc = Fn6884(m, l, d, aj, by, c, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		bz = l
		goto ad
	}
e:
	m.StepsLeft = b - 1
	Fn6468(m, l)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bz = 0
ad:
	if c != 0 {
		goto ae
	}
l:
	as = bz
ac:
	if as != 0 {
		goto af
	}
b:
	at = c
g:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8541801)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 524291, bH, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	au = at
	bI = av
ag:
	if l1 != au {
		goto ah
	}
m:
	m.StepsLeft = b - 1
	Fn6466(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6466(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b
	return bI
r:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8541801)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 111, az, az)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
af:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6466(m, dq)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	au = c
	bI = 1
	goto ag
s:
	m.StepsLeft = b - 1
	aA = Fn6397(m, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aA == 0 {
		at = r
		goto g
	}
	c = aA
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < aB {
		goto ai
	}
	aR = B
aj:
	if C != 0 {
		goto ak
	}
	aS = 0
al:
	h = aS
	goto h
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ca
	s = D
	aC = B
	aD = aB
	aE = B
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto an
	}
	F = -1
ao:
	aF = 0
	aG = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(aG) % 32))
	if H != 0 {
		goto ap
	}
	aH = aF
aq:
	aI = 0
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto at
	}
	aJ = aI
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto ax
	}
	aK = 0
ay:
	if L != 0 {
		goto az
	}
	N = K
aA:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aB
	}
	aL = 0
aC:
	if O != 0 {
		goto aD
	}
	aM = N
aE:
	if s != 0 {
		goto aF
	}
	aN = aH | base.B2i32(G != aI) | aJ | aK | aL + base.B2i32(1 < uint32(aM))
aG:
	aO = (F^-1)&32 + aC + aN
	aP = 1
	aQ = aD - aP
	if aQ != 0 {
		E = E + 4
		s = s - aP
		aC = aO
		aD = aQ
		aE = F
		goto am
	}
	aR = aO
	goto aj
an:
	F = aE
	goto ao
ap:
	aH = aG
	goto aq
ar:
	I = H
	goto as
at:
	aJ = 8
	goto au
av:
	K = J
	goto aw
ax:
	aK = 4
	goto ay
az:
	N = L
	goto aA
aB:
	aL = 2
	goto aC
aD:
	aM = O
	goto aE
aF:
	aN = aF
	goto aG
ak:
	aS = aR
	goto al
v:
	h = 0
	goto h
w:
	aV = aU
	goto x
y:
	R = Q
	goto z
A:
	aW = 8
	goto B
C:
	T = S
	goto D
E:
	aX = 4
	goto F
G:
	V = U
	goto H
I:
	aY = 2
	goto J
K:
	aZ = W
	goto L
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(l6 != 1) == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	ck = Fn6880(m, d, X, a0, l4, l5, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto i
	}
	goto b
aH:
	m.StepsLeft = b - 1
	ci = Fn6991(m, d, X, a0, l4, l5, l7, l8, l9)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto i
	}
	goto b
O:
	u = -1
	goto P
Q:
	a1 = 1
	a2 = t - a1
	v = Z + 8
	ab = 0
	a3 = aa
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v-4)))
	if cr != 0 {
		goto aJ
	}
	w = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w ^ a4
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if cs != 0 {
		goto aL
	}
	x = a4
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x ^ -1
	ac = x & (a3 & w)
	a5 = ab + 2
	if a2&-2 != a5 {
		v = v + 8
		ab = a5
		a3 = ac
		goto aI
	}
	if a2&a1 == 0 {
		o = ac
		goto d
	}
	a6 = ac
	a7 = ab + 3
	goto R
aJ:
	w = 0
	goto aK
aL:
	x = 0
	goto aM
S:
	y = 0
	goto T
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cz = Fn6463(m, l0+76, cx, cy, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	goto V
W:
	f = -1
	goto X
Y:
	p = bg
	k = bf
	bh = af
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bj = f & (bi ^ cR)
	*(*int32)(unsafe.Add(a, uint32(p))) = bi ^ bj
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cS ^ bj
	bk = 4
	ag = k + bk
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	bl = p + bk
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bn = f & (bm ^ cT)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm ^ bn
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU ^ bn
	bo = 8
	ah = bh + 2
	if i&2147483646 != ah {
		p = p + bo
		k = k + bo
		bh = ah
		goto aN
	}
	if i&1 == 0 {
		goto k
	}
	bp = ah
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto ab
	}
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bA != 0 {
		goto aO
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = df - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(dg+bB<<2)))
	if uint32(ak) <= uint32(z) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak - z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al - A
	am = 1
	bC = (al - am) & 15
	if A&am == 0 {
		ao = A
		ap = bC
		goto o
	}
	an = 1
	bD = A - an
	if al&15 != an {
		ao = bD
		ap = bC - an
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	ao = bD
	ap = 15
o:
	if ak == z+am {
		goto n
	}
	bE = ao
	aq = ap
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto aQ
	}
	ar = aq - 1
aR:
	if ar != 0 {
		goto aS
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dm
	bF = 15
aT:
	bG = bE - 2
	if bG != 0 {
		bE = bG
		aq = bF
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	goto l
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA - 1
	goto l
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	ar = 15
	goto aR
aS:
	bF = ar - 1
	goto aT
ah:
	m.StepsLeft = b - 1
	Fn6401(m, au)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, d, o, x, R, S, T, j, U, y, V, W, z, X, Y, A int32
	var Z, B, aa, t, u, ab, f, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var C, al, D, am, E, an, c, ao, ap, k, aq, ar, v, F, as, at int32
	var au, av, aw, g, ax, ay, az, G, aA, aB, aC, aD, H, aE, aF, I int32
	var J, aG, aH, K, aI, aJ, w, aK, aL, aM, L, p, aN, aO, N, h int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2, a3 int32
	var O, a4, P, a5, l, n, a6, a7, q, r, s, a8, a9, e int32
	_, _, _, _, _ = aq, aK, aT, a1, a6
	Q = m.G0
	d = Q - 80
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto i
	}
	j = x
j:
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	if U == 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if W != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn6390(m, 3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = z
	if z != 0 {
		goto e
	}
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, A, 8410910)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 524299, B, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = A
b:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
i:
	m.StepsLeft = a - 1
	R = Fn7387(m, l0, l0, l8, l9)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = T
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	e = 0
	goto b
e:
	t = 0
	m.StepsLeft = a - 1
	u = Fn6628(m, l0, l1, l2, 12978628, l4, l5, l6, l7, t, t, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == C {
		goto p
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8196(m, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	aq = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 0
	F = c + 8
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	m.StepsLeft = a - 1
	au = Fn6538(m, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aw&1 != 0 {
		goto q
	}
	I = 0
r:
	w = I
f:
	switch w + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		l = v
		n = k
	}
c:
	m.StepsLeft = a - 1
	a6 = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = l
	r = n
	s = 1
d:
	m.StepsLeft = a - 1
	Fn7357(m, r)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, q, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = s
	goto b
k:
	m.StepsLeft = a - 1
	y = Fn6557(m, 12998672)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = y
	if y == 0 {
		goto m
	}
	goto l
o:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		e = u
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn7994(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn6388(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn8196(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn11710(m, ai, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	e = u
	goto b
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, D, 8410910)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 786691, E, E)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = D
	goto b
t:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aM&1 != 0 {
		l = v
		n = k
		goto c
	}
	L = C - o
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = L
	if l5 != 0 {
		goto u
	}
	N = o
	h = 0
v:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = N
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)))
	m.StepsLeft = a - 1
	aR = Fn6537(m, d+16, 50, aQ, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	i = Fn7366(m, F, 8798859, 8551622, d+16, 134, aV, aW)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if i == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	aY = Fn7339(m, i, d+76, d+12)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		l = h
		n = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if a0 == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	a1 = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, O, 8410910)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 110, P, P)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = h
	r = i
	s = O
	goto d
s:
	m.StepsLeft = a - 1
	aK = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = v
	r = k
	s = -1
	goto d
g:
	m.StepsLeft = a - 1
	Fn8196(m, g)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = 0
	goto f
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8696207)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, J, K, K)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = a - 1
	g = Fn8192(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	aB = Fn8193(m, g, au)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(b, uint32(g)+8))
	H = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	if H == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(F))) = g
	I = 1
	goto r
x:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8696207)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524294, G, G)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = -1
	goto f
y:
	J = 111
	goto h
z:
	J = 124
	goto h
A:
	e = 0
	goto b
u:
	m.StepsLeft = a - 1
	p = Fn6268(m, o, L)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if p == 0 {
		goto A
	}
	aO = 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aO)
	N = p
	h = p
	goto v
w:
	m.StepsLeft = a - 1
	aT = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	q = h
	r = k
	s = 0
	goto d
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, c, F, u, i, d, G, H, I, e, o, p, J, K, L int32
	var n, N, O, P, Q, h, R, S, j, v, T, U, q, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, f, au, w, k, r, av, aw, ax, g, ay int32
	var az, aA, x, aB, aC, aD, y, aE, aF, aG, aH, s, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, z, aU, A, B, C, aV, D, l int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, R, V, X, Z, ab, ad, af, ah, aj, al, ap, ar, ay, aG
	_, _ = aM, aS
	t = 0
	E = m.G0
	c = E - 96
	m.G0 = c
	if l1 == t {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = F
k:
	if u <= 0 {
		l = 1
		goto c
	}
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(i < d) != 0 {
		e = d
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= i {
		e = 0
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	e = I
f:
	if e == 0 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		h = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		h = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J < 2 {
		h = d
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	n = K | L<<8
	switch n - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		h = n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8986334
	m.StepsLeft = b - 1
	R = Fn6312(m, l2, 8417024, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T < 3 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto s
	case 63:
		goto t
	case 64:
		goto u
	case 65:
		goto v
	default:
	}
	if q == 128 {
		goto w
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	m.StepsLeft = b - 1
	aj = Fn6312(m, l2, 8899388, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	switch ao {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
e:
	B = 1
	C = i + B
	if l1 == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aV
A:
	if C < D {
		i = C
		goto l
	}
	l = B
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return l
j:
	u = -1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8986334
	m.StepsLeft = b - 1
	P = Fn6312(m, l2, 8854975, c+80)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8986334
	m.StepsLeft = b - 1
	N = Fn6312(m, l2, 8863864, c - -64)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		j = n
		goto g
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	al = Fn6300(m, l2, 8908938)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	ah = Fn6300(m, l2, 8907171)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	af = Fn6300(m, l2, 8908159)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	ad = Fn6300(m, l2, 8903260)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	ab = Fn6300(m, l2, 8908167)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Z = Fn6300(m, l2, 8899561)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	X = Fn6300(m, l2, 8899582)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	V = Fn6300(m, l2, 8899595)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	ar = Fn6300(m, l2, 8977938)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if f == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	w = au
C:
	if w <= 0 {
		goto e
	}
	k = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(k < r) != 0 {
		g = r
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= k {
		g = 0
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+k<<2)))
	g = ax
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8986334
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3 + 2
	m.StepsLeft = b - 1
	ay = Fn6312(m, l2, 8501794, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aA {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
i:
	z = k + 1
	if f == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aU
H:
	if z < A {
		k = z
		goto D
	}
	goto e
x:
	m.StepsLeft = b - 1
	ap = Fn6300(m, l2, 8951022)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
B:
	w = -1
	goto C
F:
	s = 0
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	aK = Fn7502(m, l2, j, s, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn6300(m, l2, 8897215)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	aQ = Fn7502(m, l2, j, 255, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aS = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
E:
	x = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aC = Fn7502(m, l2, j, x, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		l = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE<<3 - aF&7
	m.StepsLeft = b - 1
	aG = Fn6312(m, l2, 8967414, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
G:
	A = -1
	goto H
z:
	D = -1
	goto A
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, C, b, d, D, E, F, G, H, i, I, J, K, L, k, N int32
	var O, P, Q, R, S, l, n, o, p, q, r, T, U, V, W, X int32
	var Y, Z, aa, s, t, u, v, w, x, y, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, e, h, z, A, ar, as int32
	var at, au, j, B, av, aw, ax, ay, az, aA, f int32
	_, _, _, _, _, _, _, _ = F, K, P, X, at, av, ax, az
	g = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < g {
		f = g
		goto c
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8986334
	m.StepsLeft = c - 1
	F = Fn6312(m, l0, 8411829, b+32)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < 2 {
		goto d
	}
	i = 1
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8848558
	m.StepsLeft = c - 1
	K = Fn6312(m, l0, 8411829, b+16)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = i + 1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < N {
		i = k
		goto j
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 7
	m.StepsLeft = c - 1
	P = Fn6312(m, l0, 8774507, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	f = 1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
i:
	if 16 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto f
	}
	if d != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = aa & 7
	if s == 0 {
		goto f
	}
	t = b + d + 79
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = 8 - s
	if l2 != 0 {
		goto m
	}
	w = u & (int32(-256) >> (uint(v) % 32))
n:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(w)
f:
	x = 16
	y = x - d
	if y != 0 {
		goto o
	}
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if ab|ac != 0 {
		e = x
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if ad|ae != 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if af|ag != 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ah|ai != 0 {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if aj|ak != 0 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if al|am != 0 {
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	if an|ao != 0 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ap|aq == 0 {
		goto w
	}
	e = 2
b:
	h = 0
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) < 14 {
		goto y
	}
	z = 8986334
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = b + 80 + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar<<8 | as
	m.StepsLeft = c - 1
	at = Fn6312(m, l0, 8501805, b - -64)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = h + 2
	if uint32(j) < uint32(e) {
		h = j
		goto x
	}
	B = 1
	if 13 < uint32(j-2) {
		f = B
		goto c
	}
	m.StepsLeft = c - 1
	av = Fn6300(m, l0, 8848558)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = B
	goto c
h:
	if 4 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto g
	}
	if d != 0 {
		goto A
	}
B:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = S & 7
	if l == 0 {
		goto g
	}
	n = b + d + 79
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 8 - l
	if l2 != 0 {
		goto C
	}
	q = o & (int32(-256) >> (uint(p) % 32))
D:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
g:
	r = 4 - d
	if r != 0 {
		goto E
	}
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	m.StepsLeft = c - 1
	X = Fn6312(m, l0, 8753740, b+48)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return 0
A:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, R, d)
	goto B
C:
	q = o | int32(base.Ui32(int32(255))>>(uint(p)%32))
	goto D
E:
	base.MemoryFill(m, b+80+d, l2, r)
	goto F
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, Z, d)
	goto l
m:
	w = u | int32(base.Ui32(int32(255))>>(uint(v)%32))
	goto n
o:
	base.MemoryFill(m, b+80+d, l2, y)
	goto p
w:
	m.StepsLeft = c - 1
	ax = Fn6300(m, l0, 8848558)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	az = Fn6300(m, l0, 8848558)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
q:
	e = 14
	goto b
r:
	e = 12
	goto b
s:
	e = 10
	goto b
t:
	e = 8
	goto b
u:
	e = 6
	goto b
v:
	e = 4
	goto b
y:
	z = 8848558
	goto z
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, i, F, k, g, l, G, H, I, d, t, J, c, K, L int32
	var h, N, O, P, u, Q, R, S, T, U, V, W, X, Y, n, Z int32
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, o, aj, ak, al, e, am int32
	var p, an, ao, ap, q, aq, ar, as, at, au, v, av, aw, ax, ay, az int32
	var aA, w, aB, aC, x, y, z, j, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, A, aR, aS, B int32
	var r, C, D, aT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, Q, V, X, ac, ag, aj, aq, at, av, az, aF, aJ, aL, aR
	s = 0
	E = m.G0
	i = E - 16
	m.G0 = i
	if l1 == s {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = F
g:
	if 0 < k {
		goto h
	}
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return 1
f:
	k = -1
	goto g
h:
	g = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(g < l) != 0 {
		d = l
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= g {
		d = 0
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	d = I
b:
	t = 0
	J = m.G0
	c = J - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 8986334
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	m.StepsLeft = b - 1
	K = Fn6312(m, l2, 8847812, c+176)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8986334
	h = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	m.StepsLeft = b - 1
	N = Fn6312(m, l2, 8944967, c+160)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	V = Fn6312(m, l2, 8910087, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8986334
	m.StepsLeft = b - 1
	X = Fn6312(m, l2, 8945002, c+112)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = l3 + 16
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn6510(m, l2, n, Z, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8986334
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	m.StepsLeft = b - 1
	ac = Fn6312(m, l2, 8944904, c+96)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	f = Fn6390(m, 24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8986334
	m.StepsLeft = b - 1
	at = Fn6312(m, l2, 8943451, c - -64)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if v == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn6510(m, l2, n, ax, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8986334
	m.StepsLeft = b - 1
	az = Fn6312(m, l2, 8944932, c+48)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB != 0 {
		j = w
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aC != 4 {
		j = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if x == 1 {
		goto p
	}
	y = 0
q:
	if x == 3 {
		goto r
	}
	z = y
s:
	j = z
c:
	if j == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aH = Fn6531(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	m.StepsLeft = b - 1
	aJ = Fn6312(m, l2, 8514042, c+32)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8986334
	m.StepsLeft = b - 1
	aL = Fn6312(m, l2, 8945621, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn6510(m, l2, n, aN, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
v:
	m.G0 = c + 224
	if l1 == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aQ
x:
	if g < A-1 {
		goto y
	}
d:
	B = g + 1
	if k != B {
		g = B
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8986334
	u = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u
	m.StepsLeft = b - 1
	Q = Fn6312(m, l2, 8501710, c+144)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn6510(m, l2, u, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
l:
	C = 86400000
	D = base.I64_div_u_s(r, C)
	af = base.I32_div_u_s(base.I32_wrap_i64(r-D*C), int32(1000))
	m.StepsLeft = b - 1
	ag = Fn7055(m, f, 0, base.I32_wrap_i64(D), af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = base.I64_rem_u_s(r, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(c)+84)) = uint32(aT)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ai
	o = c + 192
	m.StepsLeft = b - 1
	aj = Fn6318(m, o, 20, 8774797, c+80)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	m.StepsLeft = b - 1
	am = Fn17670(m, o)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	m.StepsLeft = b - 1
	an = Fn7059(m, p, e)
	a = m.M
	b = m.StepsLeft
	if an == p {
		q = t
		goto e
	}
	if f != 0 {
		goto z
	}
A:
	q = 1
e:
	m.G0 = e + 16
	if q != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn6388(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
z:
	m.StepsLeft = b - 1
	ao = Fn6384(m, f, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		q = t
		goto e
	}
	goto A
B:
	m.StepsLeft = b - 1
	aq = Fn7056(m, l2, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto C
n:
	m.StepsLeft = b - 1
	av = Fn6312(m, l2, 8664886, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	y = 668
	goto q
r:
	z = 794
	goto s
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	m.StepsLeft = b - 1
	aF = Fn6312(m, l2, 8778819, c+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
w:
	A = -1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8986308
	m.StepsLeft = b - 1
	aR = Fn6312(m, l2, 8514042, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, o, k, a2, a3, a4, ab, a5, p, l, r, C, D, E, a6, ac int32
	var a7, F, u, ad, ae, af, G, ag, ah, H, I, ai, aj, J, K, ak int32
	var L, N, al, O, P, am, an, ao, ap, aq, ar, as, at, a8, Q, au int32
	var av, R, aw, S, T, ax, U, V, ay, W, X, az, aA, v, a9, ba int32
	var aB, aC, bb, aD, n, q, bc, bd, aE, be, w, aF, aG, c, aH, x int32
	var bf, bg, bh, bi, e, d, bj, bk, bl, bm, bn, bo, bp, bq, br, aI int32
	var aJ, bs, bt, aK, bu, bv, aL, aM, bw, bx, aN, Y, aO, y, s, by int32
	var z, bz, bA, aP, aQ, bB, bC, bD, aR, aS, bE, bF, bG, aT, aU, bH int32
	var bI, bJ, A, aV, aW, aX, Z, B, bK, bL, bM, aa, aY, bN, bO, aZ int32
	var bP, bQ, bR, a0, bS, t, a1, f, g, h, i, bT, bU int32
	j = 0
	o = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	k = Fn8546(m, l3)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if k <= 0 {
		t = o
		goto c
	}
	switch o + 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		p = o
		l = k
		goto d
	}
	if -5 < o {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8883048)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 136, ab, ab)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = o
c:
	a1 = 0
	f = a1
	g = t
	h = a1
	i = j
b:
	m.StepsLeft = a - 1
	Fn8400(m, f)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11712(m, h, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(r)+4))
	E = D - 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	if a6&4 != 0 {
		goto k
	}
	if D == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(r)))
	Q = *(*int32)(unsafe.Add(b, uint32(a8+E<<2)))
	au = 0
	av = 16
	R = int32(uint32(Q) >> (uint(av) % 32))
	if R != 0 {
		goto m
	}
	aw = au
n:
	if R != 0 {
		goto o
	}
	S = Q
p:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto q
	}
	ax = 0
r:
	if T != 0 {
		goto s
	}
	U = S
t:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto u
	}
	ay = 0
v:
	if V != 0 {
		goto w
	}
	W = U
x:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto y
	}
	az = 0
z:
	if X != 0 {
		goto A
	}
	aA = W
B:
	v = E<<5 | base.B2i32(Q != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
e:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ba = Fn6465(m, a9)
	b = m.M
	a = m.StepsLeft
	aB = base.I32_div_s(ba+7, int32(8))
	aC = v & 7
	if aC == 1 {
		goto C
	}
	n = l1
	q = aB
D:
	if q < k+2 {
		goto E
	}
	w = q - k - 2
	if l == -3 {
		goto F
	}
	if w < l {
		goto G
	}
	c = l
H:
	aH = 0
	if c <= aH {
		e = aH
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn11706(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if x == 0 {
		t = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bh = Fn8492(m, bg, x, c, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		e = x
		goto f
	}
	f = 0
	g = c
	h = x
	i = j
	goto b
i:
	p = -1
	l = -3
	goto d
h:
	p = k
	l = -3
	goto d
j:
	p = -1
	l = o
	goto d
k:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if 0 < ac {
		goto I
	}
	as = C
J:
	if D != 0 {
		goto K
	}
	at = 0
L:
	v = at
	goto e
I:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	F = a7
	u = E
	ad = C
	ae = ac
	af = C
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto N
	}
	G = -1
O:
	ag = 0
	ah = 16
	H = *(*int32)(unsafe.Add(b, uint32(F)))
	I = int32(uint32(H) >> (uint(ah) % 32))
	if I != 0 {
		goto P
	}
	ai = ag
Q:
	aj = 0
	if I != 0 {
		goto R
	}
	J = H
S:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto T
	}
	ak = aj
U:
	if K != 0 {
		goto V
	}
	L = J
W:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto X
	}
	al = 0
Y:
	if N != 0 {
		goto Z
	}
	O = L
aa:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto ab
	}
	am = 0
ac:
	if P != 0 {
		goto ad
	}
	an = O
ae:
	if u != 0 {
		goto af
	}
	ao = ai | base.B2i32(H != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ag:
	ap = (G^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		F = F + 4
		u = u - aq
		ad = ap
		ae = ar
		af = G
		goto M
	}
	as = ap
	goto J
N:
	G = af
	goto O
P:
	ai = ah
	goto Q
R:
	J = I
	goto S
T:
	ak = 8
	goto U
V:
	L = K
	goto W
X:
	al = 4
	goto Y
Z:
	O = N
	goto aa
ab:
	am = 2
	goto ac
ad:
	an = P
	goto ae
af:
	ao = ag
	goto ag
K:
	at = as
	goto L
l:
	v = 0
	goto e
m:
	aw = av
	goto n
o:
	S = R
	goto p
q:
	ax = 8
	goto r
s:
	U = T
	goto t
u:
	ay = 4
	goto v
w:
	W = V
	goto x
y:
	az = 2
	goto z
A:
	aA = X
	goto B
C:
	bb = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(bb)
	aD = 1
	n = l1 + aD
	q = aB - aD
	goto D
E:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8883048)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 110, aE, aE)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = l
	goto c
G:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8883048)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 110, a0, a0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = l
	goto c
F:
	if w < p {
		goto ah
	}
	aF = p
ai:
	if p < 0 {
		goto aj
	}
	aG = aF
ak:
	c = aG
	goto H
ah:
	aF = w
	goto ai
aj:
	aG = w
	goto ak
f:
	m.StepsLeft = a - 1
	d = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if d == 0 {
		goto al
	}
	m.StepsLeft = a - 1
	bk = Fn8406(m, d, l3, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bm = Fn8407(m, d, 10810880, 8)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bo = Fn8407(m, d, l2, k)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if c != 0 {
		goto am
	}
an:
	aI = q + (k ^ -1)
	aJ = n + aI
	m.StepsLeft = a - 1
	bs = Fn8409(m, d, aJ, 0)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if l4 != 0 {
		goto ao
	}
	aK = l3
ap:
	m.StepsLeft = a - 1
	bu = Fn8612(m, n, aI, aJ, k, aK)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	aL = n + (q - (c + k))
	aM = aL - 2
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	bx = bw ^ 1
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(bx)
	if c <= 0 {
		goto g
	}
	aN = c & 3
	Y = aL - 1
	aO = 0
	if 4 <= uint32(c) {
		goto aq
	}
	aV = aO
	aW = Y
ar:
	aX = aN
	Z = aV + e
	B = aW
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	bM = bK ^ bL
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(bM)
	aa = 1
	aY = aX - aa
	if aY != 0 {
		aX = aY
		Z = Z + aa
		B = B + aa
		goto as
	}
g:
	if aC != 1 {
		goto at
	}
au:
	aZ = 1
	bP = 188
	*(*uint8)(unsafe.Add(b, uint32(n+q-aZ))) = uint8(bP)
	*(*int32)(unsafe.Add(b, uint32(l5))) = c
	f = d
	g = c
	h = e
	i = aZ
	goto b
al:
	f = 0
	g = c
	h = e
	i = j
	goto b
am:
	m.StepsLeft = a - 1
	bq = Fn8407(m, d, e, c)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	goto an
ao:
	aK = l4
	goto ap
aq:
	y = aO
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = y + Y
	by = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = y + e
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bA = by ^ bz
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(bA)
	aP = 1
	aQ = s + aP
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(z+aP))))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(b, uint32(aQ))) = uint8(bD)
	aR = 2
	aS = s + aR
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(z+aR))))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(b, uint32(aS))) = uint8(bG)
	aT = 3
	aU = s + aT
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(z+aT))))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(bJ)
	A = y + 4
	if c&2147483644 != A {
		y = A
		goto av
	}
	if aN == 0 {
		goto g
	}
	aV = A
	aW = A + Y
	goto ar
at:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bO = bN & int32(base.Ui32(int32(255))>>(uint(8-(v-1)&7)%32))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(bO)
	goto au
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, v, b, w, x, y, z, A, B, n, C, o, D, E, l, i int32
	var g, h, c, j, e, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var f, p, q, r, ah, ai, s, aj, t, u, ak, al, am, an, ao int32
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	b = Fn11707(m, 72, 8986334, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	m.StepsLeft = d - 1
	Fn11702(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11703(m, 8986334, 0, 8589347)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = d - 1
	Fn11704(m, 6, 524294, n, n)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	m.StepsLeft = d - 1
	o = Fn6714(m, l1)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t - u
	if t <= u {
		goto k
	}
d:
	m.StepsLeft = d
	return 0
b:
	m.StepsLeft = d
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	m.StepsLeft = d - 1
	x = Fn11464(m, l2)
	a = m.M
	d = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn11710(m, b, 8986334, 0)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	l = 0
	i = l
	g = l
	h = l
	c = v
	j = k
	e = k
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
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
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	default:
		f = e
	}
a:
	c = c + 8
	e = f
	goto c
l:
	p = 3
	q = 1
	r = -3
	if base.B2i32(i != 2)|base.B2i32(uint32(p) < uint32(g))|(base.B2i32(g == q)|base.B2i32(uint32(p) < uint32(h)))|(base.B2i32(h == q)|base.B2i32(g != h)|(j&r|e&r)) == 0 {
		goto z
	}
	m.StepsLeft = d - 1
	Fn11702(m)
	a = m.M
	d = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11703(m, 8986334, 0, 8589347)
	a = m.M
	d = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = d - 1
	Fn11704(m, 6, 193, s, s)
	a = m.M
	d = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto j
e:
	f = e + 1
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		f = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != 0 {
		f = e
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab != 0 {
		f = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	c = c + 8
	j = j + 1
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		f = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	c = c + 8
	j = j + 1
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		f = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	c = c + 8
	goto c
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		f = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	i = i + 1
	c = c + 8
	goto c
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	h = h + 1
	c = c + 8
	goto c
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R != 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	h = h + 1
	c = c + 8
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		f = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	h = h + 1
	c = c + 8
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	g = g + 1
	c = c + 8
	goto c
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K != 0 {
		f = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	g = g + 1
	c = c + 8
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		f = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	g = g + 1
	c = c + 8
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		f = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	i = i + 1
	c = c + 8
	goto c
z:
	m.StepsLeft = d
	return b
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = d - 1
	Fn11710(m, ak, 8986334, 0)
	a = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	Fn11461(m, am)
	a = m.M
	d = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11710(m, b, 8986334, 0)
	a = m.M
	d = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8380(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, V, d, b, W, j, q, X, r, Y, s, t, Z, aa, k, ab int32
	var ac, e, f, ad, u, v, w, ae, x, af, y, ag, ah, g, ai, z int32
	var A, B, aj, C, ak, D, al, am, h, an, E, F, G, ao, H, ap int32
	var I, aq, ar, i, as, J, K, L, at, N, au, O, av, aw, P, l int32
	var Q, ax, ay, n, R, az, aA, S, aB, aC, aD, aE, T, aF, aG, aH int32
	var aI, aJ, aK, aL, U, aM, o int32
	var aN int64
	p = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn11707(m, 92, 8986334, p)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if b == 0 {
		o = p
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j != 0 {
		goto f
	}
	r = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&2048 != 0 {
		goto l
	}
	if e&49648 != 0 {
		goto m
	}
	if e&1536 != 0 {
		goto n
	}
	if e&12288 != 0 {
		goto o
	}
	if e&6 != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto p
	}
	n = P
	R = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if n == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = c - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK <= 0 {
		goto a
	}
c:
	o = b
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
b:
	m.StepsLeft = c
	return 0
a:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	m.StepsLeft = c - 1
	Fn8375(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	o = U
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q + 1
	if base.B2i32(0 < q) == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = X
	goto g
h:
	m.StepsLeft = c - 1
	t = Fn6265(m, s)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if t == 0 {
		goto a
	}
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	goto k
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if w == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = x
v:
	if y != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7550(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = ae
	goto v
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	if B == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = C
z:
	if D != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7550(m, al)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai + 1
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aj
	goto z
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto A
	}
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if G == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = H
D:
	if I != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7550(m, aq)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an + 1
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = ao
	goto D
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+44))
	if L == 0 {
		goto G
	}
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = N
H:
	if O != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7550(m, av)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = as + 1
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = at
	goto H
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = Q + 1
	if base.B2i32(0 < Q) == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = ax
	R = ay
	goto q
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if S == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	aD = Fn8190(m, S, aB, d+12, aC)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn8224(m, aG)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	goto c
}
func Fn8892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var H, ah, f, q, r, s, ai, I, aj, J, ak, K, L, N, al, g int32
	var a6, n, O, a7, a8, am, a9, ba, P, bb, an, bc, ao, ap, aq, t int32
	var ar, as, at, au, u, j, av, aw, ax, ay, Q, h, bd, R, be, bf int32
	var bg, bh, S, T, U, V, bi, az, aA, aB, v, aC, aD, aE, aF, aG int32
	var w, k, aH, aI, aJ, aK, W, e, bj, X, bk, bl, bm, bn, Y, Z int32
	var aa, l, bo, bp, ab, bq, br, bs, aL, bt, aM, bu, aN, aO, x, ac int32
	var ad, aP, ae, af, aQ, ag, o, bv, p, bw, y, aR, bx, aS, by, aT int32
	var aU, bz, aV, bA, aW, aX, bB, aY, bC, aZ, a0, bD, i, a1, z, A int32
	var d, bE, c, bF, B, bG, bH, C, bI, bJ, D, bK, bL, a2, E, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, a3, F, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, a4, G, b2, b3, b4, b5, b6, b7, b8, b9, a5, ca int32
	H = 0
	if base.B2i32(l0 == H)|base.B2i32(l2 == H) != 0 {
		x = -1
		goto a
	}
	if base.B2i32(l1 == 128)|base.B2i32(l1 == 256)|base.B2i32(l1 == 192) == 0 {
		goto f
	}
	if l1 == 128 {
		goto g
	}
	if l1 == 192 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 16711935
	q = 8
	r = 24
	s = base.I32_rotr(ah&f, q) | base.I32_rotr(ah, r)&f
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = base.I32_rotr(ai&f, q) | base.I32_rotr(ai, r)&f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = I
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = base.I32_rotr(aj&f, q) | base.I32_rotr(aj, r)&f
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = J
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = base.I32_rotr(ak&f, q) | base.I32_rotr(ak, r)&f
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	if l1 == 128 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 16711935
	ar = 8
	as = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = base.I32_rotr(aq&t, ar) | base.I32_rotr(aq, as)&t
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = base.I32_rotr(at&t, ar) | base.I32_rotr(at, as)&t
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = au
	if l1 == 192 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 16711935
	aC = 8
	aD = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = base.I32_rotr(aB&v, aC) | base.I32_rotr(aB, aD)&v
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = base.I32_rotr(aE&v, aC) | base.I32_rotr(aE, aD)&v
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aF
	aG = 0
	if l1 != 256 {
		x = aG
		goto a
	}
	w = -192
	k = aF
	aH = I
	aI = J
	aJ = s
	aK = K
	W = 10818448
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = w + l2
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1020
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&X)+uint32(_consts[53]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&X)+uint32(_consts[50]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&X)+uint32(_consts[51]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[52]))))
	Y = bj ^ (bk ^ (bl<<24 ^ aJ ^ bm<<16 ^ bn<<8))
	*(*int32)(unsafe.Add(a, uint32(e+224))) = Y
	Z = aH ^ Y
	*(*int32)(unsafe.Add(a, uint32(e+228))) = Z
	aa = Z ^ aI
	*(*int32)(unsafe.Add(a, uint32(e+232))) = aa
	l = aa ^ aK
	*(*int32)(unsafe.Add(a, uint32(e+236))) = l
	if w == 0 {
		x = aG
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[53]))))
	bp = *(*int32)(unsafe.Add(a, uint32(e+208)))
	ab = 1020
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&ab)+uint32(_consts[50]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&ab)+uint32(_consts[51]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&ab)+uint32(_consts[52]))))
	aL = bo ^ (bp ^ bq<<24 ^ br<<16 ^ bs<<8)
	*(*int32)(unsafe.Add(a, uint32(e+240))) = aL
	bt = *(*int32)(unsafe.Add(a, uint32(e+212)))
	aM = bt ^ aL
	*(*int32)(unsafe.Add(a, uint32(e+244))) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(e+216)))
	aN = bu ^ aM
	*(*int32)(unsafe.Add(a, uint32(e+248))) = aN
	aO = k ^ aN
	*(*int32)(unsafe.Add(a, uint32(e+252))) = aO
	w = w + 32
	k = aO
	aH = Z
	aI = aa
	aJ = Y
	aK = l
	W = W + 4
	goto k
b:
	m.StepsLeft = b
	return ac
d:
	if ac < 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if ad <= 0 {
		goto b
	}
	aP = 4
	ae = ad << (uint(aP) % 32)
	af = aP
	aQ = ad << 2
	ag = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l2 + ag
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ae + l2
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	y = 4
	aR = o + y
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = p + y
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = by
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx
	aT = 8
	aU = o + aT
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = p + aT
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz
	aW = 12
	aX = o + aW
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = p + aW
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC
	*(*int32)(unsafe.Add(a, uint32(aY))) = bB
	aZ = 16
	a0 = aQ - y
	if af < a0 {
		ae = ae - aZ
		af = af + y
		aQ = a0
		ag = ag + aZ
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if bD < 2 {
		goto b
	}
	i = l2 + 16
	a1 = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = 14
	d = 1020
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&d)+uint32(_consts[53]))))
	c = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(c)%32))+uint32(_consts[54])))
	B = 22
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(B)%32))&d)+uint32(_consts[53]))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(c)%32))+uint32(_consts[55])))
	C = 6
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&d)+uint32(_consts[53]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<(uint(c)%32))+uint32(_consts[56])))
	D = 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z&D<<(uint(c)%32))+uint32(_consts[53]))))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<(uint(c)%32))+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(i))) = bF ^ bH ^ bJ ^ bL
	a2 = i + 4
	E = *(*int32)(unsafe.Add(a, uint32(a2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(A)%32))&d)+uint32(_consts[53]))))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<(uint(c)%32))+uint32(_consts[54])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(B)%32))&d)+uint32(_consts[53]))))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<(uint(c)%32))+uint32(_consts[55])))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(C)%32))&d)+uint32(_consts[53]))))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<(uint(c)%32))+uint32(_consts[56])))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E&D<<(uint(c)%32))+uint32(_consts[53]))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(c)%32))+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN ^ bP ^ bR ^ bT
	a3 = i + 8
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&d)+uint32(_consts[53]))))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(c)%32))+uint32(_consts[54])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(B)%32))&d)+uint32(_consts[53]))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(c)%32))+uint32(_consts[55])))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&d)+uint32(_consts[53]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<(uint(c)%32))+uint32(_consts[56])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(F&D<<(uint(c)%32))+uint32(_consts[53]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(c)%32))+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV ^ bX ^ bZ ^ b1
	a4 = i + 12
	G = *(*int32)(unsafe.Add(a, uint32(a4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(A)%32))&d)+uint32(_consts[53]))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(c)%32))+uint32(_consts[54])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(B)%32))&d)+uint32(_consts[53]))))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(c)%32))+uint32(_consts[55])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(C)%32))&d)+uint32(_consts[53]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<(uint(c)%32))+uint32(_consts[56])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G&D<<(uint(c)%32))+uint32(_consts[53]))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<(uint(c)%32))+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 ^ b5 ^ b7 ^ b9
	a5 = a1 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if a5 < ca {
		i = i + 16
		a1 = a5
		goto m
	}
	goto b
a:
	ac = x
	goto d
f:
	ac = -2
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto c
e:
	x = 0
	goto a
i:
	L = 10818448
	N = -160
	al = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = l2 + N
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	n = *(*int32)(unsafe.Add(a, uint32(g+172)))
	O = 1020
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&O)+uint32(_consts[50]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&O)+uint32(_consts[51]))))
	am = 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[52]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&O)+uint32(_consts[53]))))
	P = a6 ^ (a7<<24 ^ al ^ a8<<(uint(am)%32) ^ a9<<8 ^ ba)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = P
	bb = *(*int32)(unsafe.Add(a, uint32(g+164)))
	an = bb ^ P
	*(*int32)(unsafe.Add(a, uint32(g+180))) = an
	bc = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ao = bc ^ an
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ao
	*(*int32)(unsafe.Add(a, uint32(g+188))) = n ^ ao
	ap = N + am
	if ap != 0 {
		L = L + 4
		N = ap
		al = P
		goto n
	}
	goto e
j:
	u = -168
	j = au
	av = I
	aw = J
	ax = s
	ay = K
	Q = 10818448
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = u + l2
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&R)+uint32(_consts[53]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&R)+uint32(_consts[50]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&R)+uint32(_consts[51]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[52]))))
	S = bd ^ (be ^ (bf<<24 ^ ax ^ bg<<16 ^ bh<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = S
	T = av ^ S
	*(*int32)(unsafe.Add(a, uint32(h+196))) = T
	U = T ^ aw
	*(*int32)(unsafe.Add(a, uint32(h+200))) = U
	V = U ^ ay
	*(*int32)(unsafe.Add(a, uint32(h+204))) = V
	if u == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+184)))
	az = bi ^ V
	*(*int32)(unsafe.Add(a, uint32(h+208))) = az
	aA = j ^ az
	*(*int32)(unsafe.Add(a, uint32(h+212))) = aA
	u = u + 24
	j = aA
	av = T
	aw = U
	ax = S
	ay = V
	Q = Q + 4
	goto o
}
func Fn9086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, c, s, O, P, Q, R, S, T, U, t, u, V, W, X int32
	var v, Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al int32
	var am, an, h, x, ao, ap, aq, ar, y, as, at, z, A, au, av, aw int32
	var ax, ay, i, g, az, d, B, C, aA, j, D, aB, k, E, aC, l int32
	var F, aD, n, G, aE, o, H, aF, p, I, aG, q, J, aH, aI, aJ int32
	var aK, aL, K, L, f, aM, aN, N, aO int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto g
	}
	e = l0 + 53
	c = l1
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn9080(m, s)
	a = m.M
	b = m.StepsLeft
	switch O - 35 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 17:
		goto n
	case 18:
		goto o
	case 19:
		goto p
	case 40:
		goto q
	}
b:
	K = c + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		c = K
		s = L
		goto h
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8482971)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, f, N, N)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	f = 104
	goto f
d:
	m.StepsLeft = b
	return 0
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	m.StepsLeft = b - 1
	aK = Fn6682(m, c, int32(uint32(aJ)>>3)&1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if as != 5 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	z = 20
	if at&z != z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, au)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A-1) < uint32(i) {
		goto r
	}
	g = i
s:
	if g != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = e + az
	B = 1
	C = d - B
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = aA + B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(j)
	if j&255 == j {
		goto e
	}
	D = d - 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(k)
	if k&255 == k {
		goto e
	}
	E = d - 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	l = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(l)
	if l&255 == l {
		goto e
	}
	F = d - 4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = aD + 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(n)
	if n&255 == n {
		goto e
	}
	G = d - 5
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(o)
	if o&255 == o {
		goto e
	}
	H = d - 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = aF + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(p)
	if p&255 == p {
		goto e
	}
	I = d - 7
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(q)
	if q&255 == q {
		goto e
	}
	J = d - 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	goto b
j:
	h = 110
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(x-17) < 4294967280 {
		f = h
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ao&1 == 0 {
		f = h
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == -1 {
		f = h
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn6697(m, c, l0+181, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	am = Fn6682(m, c, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(af) < uint32(w) {
		goto v
	}
	m.StepsLeft = b - 1
	ag = Fn6697(m, c, e, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aj = Fn6703(m, c, e, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(Y) < uint32(v) {
		goto w
	}
	m.StepsLeft = b - 1
	Z = Fn6697(m, c, e, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ac = Fn6703(m, c, e, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == -1 {
		goto x
	}
	u = t
y:
	m.StepsLeft = b - 1
	V = Fn6682(m, c, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = Fn6682(m, c, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Q = Fn6682(m, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
x:
	u = 16
	goto y
w:
	f = 109
	goto f
v:
	f = 109
	goto f
r:
	g = A
	goto s
t:
	base.MemoryCopy(m, y, i+e-g, g)
	goto u
}
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, w, x, y, z, A, aj, ak, al, dv, k, dw, l, d, am int32
	var an, ao, ap, aq, ar, as, B, at, au, C, av, aw, ax, ay, az, aA int32
	var aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, U, V, W, aV, aW, aX, X, Y, D, h, aY int32
	var E, n, aZ, o, a0, dx, a1, a2, a3, dy, a4, a5, a6, dz, a7, a8 int32
	var a9, dA, ba, bb, bc, bd, dB, be, bf, bg, bh, dC, bi, bj, bk, dD int32
	var bl, bm, p, e, bn, bo, F, bp, bq, br, bs, bt, G, bu, bv, H int32
	var bw, bx, by, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, I, J, bY int32
	var bZ, b0, Z, q, aa, r, f, b1, b2, b3, b4, b5, b6, b7, b8, K int32
	var b9, ca, L, cb, cc, cd, ce, cf, cg, ch, ci, s, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, dE, dF int32
	var ab, cB, cC, cD, ac, ad, N, ae, af, cE, ag, ah, t, g, cF, cG int32
	var cH, O, cI, cJ, cK, cL, cM, P, cN, cO, Q, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, u, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, v, df, dG, ai, dH, R, dg, dI, dh, di int32
	var dJ, dj, dk, dl, dm, dK, dn, do, dL, dp, dq, dM, dr, ds, dt, S int32
	var T int32
	du = m.G0
	c = du - 16
	m.G0 = c
	w = l2 - 8
	x = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	ac = l0
	ad = l1
	N = l2
	ae = y
	af = x
	cE = w
q:
	if N == 0 {
		ds = ae
		dt = af
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	t = 8
	g = c + t
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 4
	cI = 252645135
	cJ = (cG ^ int32(uint32(cH)>>(uint(O)%32))) & cI
	cK = cJ<<(uint(O)%32) ^ cH
	cL = 65535
	cM = cG ^ cJ
	P = 16
	cN = cK&cL ^ int32(uint32(cM)>>(uint(P)%32))
	cO = cN ^ cK
	Q = 2
	cP = cN<<(uint(P)%32) ^ cM
	cQ = 858993459
	cR = (int32(uint32(cO)>>(uint(Q)%32)) ^ cP) & cQ
	cS = cR ^ cP
	cT = cR<<(uint(Q)%32) ^ cO
	cU = 16711935
	cV = (int32(uint32(cS)>>(uint(t)%32)) ^ cT) & cU
	cW = cV ^ cT
	u = 1
	cX = cV<<(uint(t)%32) ^ cS
	cY = 1431655765
	cZ = (int32(uint32(cW)>>(uint(u)%32)) ^ cX) & cY
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ ^ cX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cZ<<(uint(u)%32) ^ cW
	m.StepsLeft = b - 1
	Fn9241(m, g, l5, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, g, l4, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, g, l3, cF)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = (c0 ^ int32(uint32(c1)>>(uint(u)%32))) & cY
	c3 = c2 ^ c0
	c4 = c2<<(uint(u)%32) ^ c1
	c5 = (int32(uint32(c3)>>(uint(t)%32)) ^ c4) & cU
	c6 = c5 ^ c4
	c7 = c5<<(uint(t)%32) ^ c3
	c8 = (int32(uint32(c6)>>(uint(Q)%32)) ^ c7) & cQ
	c9 = c8<<(uint(Q)%32) ^ c6
	da = c7 ^ c8
	db = c9&cL ^ int32(uint32(da)>>(uint(P)%32))
	dc = db ^ c9
	dd = db<<(uint(P)%32) ^ da
	de = (int32(uint32(dc)>>(uint(O)%32)) ^ dd) & cI
	*(*int32)(unsafe.Add(a, uint32(g))) = de ^ dd
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = de<<(uint(O)%32) ^ dc
	v = ad + N
	df = ad + cE
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = dG ^ af
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dH ^ ae
	switch N - 1 {
	case 0:
		dr = v
		goto c
	case 1:
		dp = v
		goto d
	case 2:
		dn = v
		goto e
	case 3:
		dl = v
		goto f
	case 4:
		dj = v
		goto g
	case 5:
		dh = 8
		goto h
	case 6:
		goto r
	default:
		S = ah
		T = ag
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l6))) = T
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	S = dt
	T = ds
	goto a
o:
	if l2 < 8 {
		goto s
	}
	z = l0
	A = l1
	aj = l2
	ak = y
	al = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv ^ ak
	k = 4
	dw = *(*int32)(unsafe.Add(a, uint32(z+k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw ^ al
	l = 8
	d = c + l
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = 252645135
	ap = (am ^ int32(uint32(an)>>(uint(k)%32))) & ao
	aq = ap<<(uint(k)%32) ^ an
	ar = 65535
	as = am ^ ap
	B = 16
	at = aq&ar ^ int32(uint32(as)>>(uint(B)%32))
	au = at ^ aq
	C = 2
	av = at<<(uint(B)%32) ^ as
	aw = 858993459
	ax = (int32(uint32(au)>>(uint(C)%32)) ^ av) & aw
	ay = ax ^ av
	az = ax<<(uint(C)%32) ^ au
	aA = 16711935
	aB = (int32(uint32(ay)>>(uint(l)%32)) ^ az) & aA
	aC = aB ^ az
	i = 1
	aD = aB<<(uint(l)%32) ^ ay
	aE = 1431655765
	aF = (int32(uint32(aC)>>(uint(i)%32)) ^ aD) & aE
	*(*int32)(unsafe.Add(a, uint32(d))) = aF ^ aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF<<(uint(i)%32) ^ aC
	m.StepsLeft = b - 1
	Fn9241(m, d, l3, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, d, l5, i)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = (aG ^ int32(uint32(aH)>>(uint(i)%32))) & aE
	aJ = aI ^ aG
	aK = aI<<(uint(i)%32) ^ aH
	aL = (int32(uint32(aJ)>>(uint(l)%32)) ^ aK) & aA
	aM = aL ^ aK
	aN = aL<<(uint(l)%32) ^ aJ
	aO = (int32(uint32(aM)>>(uint(C)%32)) ^ aN) & aw
	aP = aO<<(uint(C)%32) ^ aM
	aQ = aN ^ aO
	aR = aP&ar ^ int32(uint32(aQ)>>(uint(B)%32))
	aS = aR ^ aP
	aT = aR<<(uint(B)%32) ^ aQ
	aU = (int32(uint32(aS)>>(uint(k)%32)) ^ aT) & ao
	*(*int32)(unsafe.Add(a, uint32(d))) = aU ^ aT
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU<<(uint(k)%32) ^ aS
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	W = 8
	aV = z + W
	aW = A + W
	aX = aj - W
	if 7 < uint32(aX) {
		z = aV
		A = aW
		aj = aX
		ak = V
		al = U
		goto t
	}
	X = aV
	Y = aW
	D = V
	h = U
	aY = l2 - w&-8 - 16
	E = l2 & 7
u:
	if E == 0 {
		ds = D
		dt = h
		goto b
	}
	n = X + E
	aZ = X + aY
	o = 0
	switch E - 1 {
	case 0:
		bi = o
		bj = n
		bk = h
		goto i
	case 1:
		be = o
		bf = n
		bg = h
		goto j
	case 2:
		ba = o
		bb = n
		bc = h
		goto k
	case 3:
		a7 = n
		a8 = h
		goto l
	case 4:
		a4 = o
		a5 = n
		goto m
	case 5:
		a1 = o
		a2 = 8
		goto n
	case 6:
		goto v
	default:
		bl = D
		bm = h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	p = 8
	e = c + p
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = 4
	bp = 252645135
	bq = (bn ^ int32(uint32(bo)>>(uint(F)%32))) & bp
	br = bq<<(uint(F)%32) ^ bo
	bs = 65535
	bt = bn ^ bq
	G = 16
	bu = br&bs ^ int32(uint32(bt)>>(uint(G)%32))
	bv = bu ^ br
	H = 2
	bw = bu<<(uint(G)%32) ^ bt
	bx = 858993459
	by = (int32(uint32(bv)>>(uint(H)%32)) ^ bw) & bx
	bz = by ^ bw
	bA = by<<(uint(H)%32) ^ bv
	bB = 16711935
	bC = (int32(uint32(bz)>>(uint(p)%32)) ^ bA) & bB
	bD = bC ^ bA
	j = 1
	bE = bC<<(uint(p)%32) ^ bz
	bF = 1431655765
	bG = (int32(uint32(bD)>>(uint(j)%32)) ^ bE) & bF
	*(*int32)(unsafe.Add(a, uint32(e))) = bG ^ bE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG<<(uint(j)%32) ^ bD
	m.StepsLeft = b - 1
	Fn9241(m, e, l3, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, e, l5, j)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = (bH ^ int32(uint32(bI)>>(uint(j)%32))) & bF
	bK = bJ ^ bH
	bL = bJ<<(uint(j)%32) ^ bI
	bM = (int32(uint32(bK)>>(uint(p)%32)) ^ bL) & bB
	bN = bM ^ bL
	bO = bM<<(uint(p)%32) ^ bK
	bP = (int32(uint32(bN)>>(uint(H)%32)) ^ bO) & bx
	bQ = bP<<(uint(H)%32) ^ bN
	bR = bO ^ bP
	bS = bQ&bs ^ int32(uint32(bR)>>(uint(G)%32))
	bT = bS ^ bQ
	bU = bS<<(uint(G)%32) ^ bR
	bV = (int32(uint32(bT)>>(uint(F)%32)) ^ bU) & bp
	*(*int32)(unsafe.Add(a, uint32(e))) = bV ^ bU
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV<<(uint(F)%32) ^ bT
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	S = bW
	T = bX
	goto a
s:
	X = l0
	Y = l1
	D = y
	h = x
	aY = w
	E = l2
	goto u
i:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bj-1))))
	bl = bi | dD ^ D
	bm = bk
	goto w
j:
	bh = bf - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = dC<<8 | be
	bj = bh
	bk = bg
	goto i
k:
	bd = bb - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = dB<<16 | ba
	bf = bd
	bg = bc
	goto j
l:
	a9 = a7 - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = dA << 24
	bb = a9
	bc = a8
	goto k
m:
	a6 = a5 - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = a6
	a8 = a4 | dz ^ h
	goto l
n:
	a3 = a2 + aZ - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = dy<<8 | a1
	a5 = a3
	goto m
v:
	a0 = 7
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+a0))))
	a1 = dx << 16
	a2 = a0
	goto n
p:
	I = l0
	J = l1
	bY = l2
	bZ = y
	b0 = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	q = 4
	aa = *(*int32)(unsafe.Add(a, uint32(I+q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	r = 8
	f = c + r
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = 252645135
	b5 = (b2 ^ int32(uint32(b3)>>(uint(q)%32))) & b4
	b6 = b5<<(uint(q)%32) ^ b3
	b7 = 65535
	b8 = b2 ^ b5
	K = 16
	b9 = b6&b7 ^ int32(uint32(b8)>>(uint(K)%32))
	ca = b9 ^ b6
	L = 2
	cb = b9<<(uint(K)%32) ^ b8
	cc = 858993459
	cd = (int32(uint32(ca)>>(uint(L)%32)) ^ cb) & cc
	ce = cd ^ cb
	cf = cd<<(uint(L)%32) ^ ca
	cg = 16711935
	ch = (int32(uint32(ce)>>(uint(r)%32)) ^ cf) & cg
	ci = ch ^ cf
	s = 1
	cj = ch<<(uint(r)%32) ^ ce
	ck = 1431655765
	cl = (int32(uint32(ci)>>(uint(s)%32)) ^ cj) & ck
	*(*int32)(unsafe.Add(a, uint32(f))) = cl ^ cj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cl<<(uint(s)%32) ^ ci
	m.StepsLeft = b - 1
	Fn9241(m, f, l5, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, f, l4, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9241(m, f, l3, b1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = (cm ^ int32(uint32(cn)>>(uint(s)%32))) & ck
	cp = co ^ cm
	cq = co<<(uint(s)%32) ^ cn
	cr = (int32(uint32(cp)>>(uint(r)%32)) ^ cq) & cg
	cs = cr ^ cq
	ct = cr<<(uint(r)%32) ^ cp
	cu = (int32(uint32(cs)>>(uint(L)%32)) ^ ct) & cc
	cv = cu<<(uint(L)%32) ^ cs
	cw = ct ^ cu
	cx = cv&b7 ^ int32(uint32(cw)>>(uint(K)%32))
	cy = cx ^ cv
	cz = cx<<(uint(K)%32) ^ cw
	cA = (int32(uint32(cy)>>(uint(q)%32)) ^ cz) & b4
	*(*int32)(unsafe.Add(a, uint32(f))) = cA ^ cz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cA<<(uint(q)%32) ^ cy
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = b0 ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ ^ dF
	ab = 8
	cB = I + ab
	cC = J + ab
	cD = bY - ab
	if 7 < uint32(cD) {
		I = cB
		J = cC
		bY = cD
		bZ = Z
		b0 = aa
		goto x
	}
	ac = cB
	ad = cC
	N = l2 & 7
	ae = Z
	af = aa
	cE = l2 - w&-8 - 16
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(dr-1))) = uint8(R)
	S = ah
	T = ag
	goto a
d:
	dq = dp - 1
	dM = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(dM)
	dr = dq
	goto c
e:
	do = dn - 1
	dL = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(dL)
	dp = do
	goto d
f:
	dm = dl - 1
	dK = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dK)
	dn = dm
	goto e
g:
	dk = dj - 1
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ai)
	dl = dk
	goto f
h:
	di = df + dh - 1
	dJ = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dJ)
	dj = di
	goto g
r:
	dg = 7
	dI = int32(uint32(ai) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(df+dg))) = uint8(dI)
	dh = dg
	goto h
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ab, g, ac, ad, ae, af, ag, B, ah, ai, aj, ak, C, al, am int32
	var D, an, ao, ap, E, k, aq, ar, as, F, at, G, u, au, av, H int32
	var aw, l, ax, ay, az, c, aA, n, o, q, I, j, aB, aC, aD, aE int32
	var aF, aG, J, aH, aI, h, K, v, L, aJ, aK, N, aL, aM, aN, aO int32
	var O, r, p, aP, s, aQ, aR, P, Q, aS, aT, aU, R, S, aV, aW int32
	var aX, T, U, aY, aZ, a0, w, x, t, y, V, a1, a2, a3, z, W int32
	var X, Y, d, e, a4, a5, i int32
	var A, Z, aa int64
	f = 0
	ab = m.G0
	g = ab - 80
	m.G0 = g
	m.StepsLeft = a - 1
	ac = Fn9638(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		i = f
		goto c
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ae == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ai == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	A = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	k = Fn8546(m, E)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k <= 0 {
		i = f
		goto c
	}
	if base.B2i32(l2 != -1)|base.B2i32(k != 1) == 0 {
		goto i
	}
	if am == 0 {
		goto d
	}
	G = 112
	if uint32(l2<<3) < uint32(G) {
		goto j
	}
	if D < 16 {
		u = G
		goto e
	}
	if 999 < uint64(A) {
		goto d
	}
	u = 123
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637523)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, u, H, H)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = f
c:
	m.G0 = g + 80
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637519)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 130, B, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = f
	goto c
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637519)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 131, C, C)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = f
	goto c
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637523)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, F, F)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = f
	goto c
d:
	m.StepsLeft = a - 1
	l = Fn8630(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l == 0 {
		i = f
		goto c
	}
	m.StepsLeft = a - 1
	ay = Fn8627(m, l, ap, ao, E, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = f
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn8630(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	n = l1
	o = l2
	q = 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 16711935
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = base.I32_rotr(q, int32(24))&I | base.I32_rotr(q&I, int32(8))
	j = 0
	m.StepsLeft = a - 1
	aB = Fn8632(m, c, l)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aD = Fn8628(m, c, an, D)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aF = Fn8628(m, c, g+12, 4)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		d = c
		e = j
		goto b
	}
	J = g + 16
	m.StepsLeft = a - 1
	aH = Fn8629(m, c, J, 0)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		e = j
		goto b
	}
	if o < k {
		goto n
	}
	h = k
o:
	if h != 0 {
		goto p
	}
q:
	if 2 <= uint64(A) {
		goto r
	}
s:
	X = 1
	Y = o - h
	if Y != 0 {
		n = n + h
		o = Y
		q = q + X
		goto m
	}
	d = c
	e = X
b:
	m.StepsLeft = a - 1
	Fn8631(m, d)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8631(m, l)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = e
	goto c
j:
	u = 171
	goto e
k:
	d = 0
	e = f
	goto b
l:
	d = c
	e = 1
	goto b
n:
	h = o
	goto o
p:
	base.MemoryCopy(m, n, J, h)
	goto q
r:
	K = 1
	if h <= K {
		goto t
	}
	v = h
u:
	L = v & 3
	Z = 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aJ = Fn8632(m, c, l)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		d = c
		e = j
		goto b
	}
	N = g + 16
	m.StepsLeft = a - 1
	aL = Fn8628(m, c, N, k)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = c
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	aN = Fn8629(m, c, N, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = c
		e = j
		goto b
	}
	if o <= 0 {
		goto f
	}
	O = 0
	if 4 <= h {
		goto w
	}
	x = O
x:
	t = n + x
	y = g + 16 + x
	V = L
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(a3)
	z = 1
	W = V - z
	if W != 0 {
		t = t + z
		y = y + z
		V = W
		goto y
	}
f:
	aa = Z + 1
	if aa != A {
		Z = aa
		goto v
	}
	goto s
t:
	v = K
	goto u
w:
	r = O
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = n + r
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	s = g + 16 + r
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aR)
	P = 1
	Q = p + P
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(s+P))))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aU)
	R = 2
	S = p + R
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(s+R))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(aX)
	T = 3
	U = p + T
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(s+T))))
	a0 = aY ^ aZ
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(a0)
	w = r + 4
	if v&2147483644 != w {
		r = w
		goto z
	}
	if L == 0 {
		goto f
	}
	x = w
	goto x
}
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, E, F, G, H, l, I, n, J, K, L, N, j, O, o int32
	var h, P, p, Q, R, S, q, T, e, U, V, r, s, i, W, X int32
	var t, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, u, ai, aj, ak, k int32
	var al, am, an, v, ao, ap, aq, ar, as, w, at, au, av, aw, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, z, aF, A, aG, aH, aI, aJ, B int32
	var aK, aL, C, aM, D, aN, aO, g, d int32
	f = m.G0
	c = f + -64
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(b, uint32(aC)+20))
	m.StepsLeft = a - 1
	aE = Fn6465(m, aD)
	b = m.M
	a = m.StepsLeft
	z = base.I32_div_s(aE+7, int32(8))
	if uint32(l3) < uint32(z) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	B = Fn7823(m, l5, l4, l1, aI, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= B {
		g = B
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, C, 8526205)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524292, D, D)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = C
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return d
e:
	d = 1
	goto b
f:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(b, uint32(E)+20))
	m.StepsLeft = a - 1
	G = Fn6465(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = H
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
i:
	aO = *(*int32)(unsafe.Add(b, uint32(c)+60))
	g = aO
	goto c
g:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch I - 1 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, y, 8526205)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 57, 168, 8718371, 0)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = y
	goto b
j:
	m.StepsLeft = a - 1
	k = Fn8546(m, l)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k <= 0 {
		goto l
	}
	if uint32(l3) < uint32(k) {
		goto m
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	w = 0
	at = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	au = Fn8249(m, as, w, w, l1, f+-4, l4, l5, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524292, x, x)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = 0
	goto b
k:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if n == 0 {
		goto n
	}
	o = n
o:
	h = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn7823(m, l5, l4, o, P, 5)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p <= 0 {
		goto p
	}
	e = p - 1
	U = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e+U))))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch r - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if r != 64 {
		goto t
	}
	s = 51
u:
	i = s
d:
	if V != i {
		goto v
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aa = Fn8546(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != e {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	u = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if l1 == u {
		g = e
		goto c
	}
	if uint32(l3) < uint32(e) {
		goto x
	}
	if e == 0 {
		g = e
		goto c
	}
	base.MemoryCopy(m, l1, u, e)
	g = e
	goto c
n:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(b, uint32(J)+20))
	m.StepsLeft = a - 1
	L = Fn6465(m, K)
	b = m.M
	a = m.StepsLeft
	N = base.I32_div_s(L+7, int32(8))
	m.StepsLeft = a - 1
	j = Fn11706(m, N, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = j
	if j == 0 {
		d = 0
		goto b
	}
	o = j
	goto o
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524292, q, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = h
	goto b
s:
	i = 53
	goto d
r:
	i = 54
	goto d
q:
	i = 52
	goto d
t:
	s = -1
	goto u
v:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 173, t, t)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = h
	goto b
w:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	af = Fn8546(m, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = af
	m.StepsLeft = a - 1
	Fn11704(m, 57, 166, 8754206, f+-32)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = h
	goto b
x:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	m.StepsLeft = a - 1
	Fn11704(m, 57, 106, 8755741, f+-48)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = h
	goto b
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 166, v, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8526205)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	m.StepsLeft = a - 1
	Fn11704(m, 57, 106, 8755741, f+-16)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, A, 8526205)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn11704(m, 57, 106, 8755741, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn10543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aN, x, aO, ae, aP, af, aQ, y, s, aR, aS, aT, ag, aU, ah int32
	var q, o, t, aV, I, ai, aj, u, aW, k, c, aX, aY, p, aZ, ak int32
	var a0, l, a1, e, a2, d, a3, a4, a5, a6, a7, a8, a9, al, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, am, an, bm, z, v, ao int32
	var A, ap, B, bn, C, bo, aq, bp, bq, ar, br, bs, as, bt, bu, J int32
	var K, L, at, N, O, au, av, bv, bw, aw, P, ax, ay, az, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, r, bM, Q int32
	var bN, bO, bP, bQ, bR, bS, g, h, i, j, R, S, T, U, V, bT int32
	var bU, aA, bV, bW, bX, aB, f, w, aC, bY, aD, W, bZ, D, X, E int32
	var Y, aE, Z, aF, b0, b1, aa, ab, aG, ac, b2, b3, ad, b4, b5, aH int32
	var aI, b6, b7, b8, aJ, b9, aK, ca, aL, cb, cc, cd, aM, ce, F, G int32
	var H, cf, cg int32
	n = 0
	aN = m.G0
	x = aN - 16
	m.G0 = x
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = l2
	if l2 == n {
		goto j
	}
	y = 0
	m.StepsLeft = a - 1
	s = Fn6476(m, l0, l1, y)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8576793)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524291, ag, ag)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ah = y
l:
	F = -1
	G = 0
	H = ah
d:
	m.StepsLeft = a - 1
	Fn6974(m, H)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, G)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.G0 = x + 16
	m.StepsLeft = a
	return F
k:
	q = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	o = *(*int32)(unsafe.Add(b, uint32(q)+8))
	t = *(*int32)(unsafe.Add(b, uint32(q)+92))
	aV = *(*int32)(unsafe.Add(b, uint32(l4)+48))
	I = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	if I == 0 {
		goto m
	}
	ai = 524304
	if t != 0 {
		goto n
	}
	aj = ai
o:
	R = y
	S = 0
	T = n
	U = n
	V = aj
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8584512)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, V, aA, aA)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, U)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, T)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aB = R
	f = S
	w = n
p:
	if f != 0 {
		goto q
	}
g:
	m.StepsLeft = a - 1
	Fn6401(m, f)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8017(m, aB)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if w == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	aL = Fn6976(m, w, x+12)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aL < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = aL
	F = 1
	G = s
	H = w
	goto d
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, ae, 8576793)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 786690, af, af)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		ah = ae
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	u = Fn8020(m, q)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if u == 0 {
		R = y
		S = 0
		T = n
		U = n
		V = ai
		goto f
	}
	k = 524291
	m.StepsLeft = a - 1
	c = Fn6397(m, aV)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn6402(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6404(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6404(m, c)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6404(m, c)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l == 0 {
		g = c
		h = n
		i = n
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0) != 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	a4 = Fn6878(m, p, o, c)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto c
	}
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(p)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = a6 | 4
	a7 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	a8 = Fn6871(m, p, a7)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	al = 0
	m.StepsLeft = a - 1
	ba = Fn8041(m, q, u, p, al, al, c)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	bc = Fn8036(m, q, u, ak, 0, c)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	be = Fn6436(m, e, s, ak, o, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if bg == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bh = Fn6434(m, l, o, e)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	bj = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	bk = Fn6871(m, l, bj)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)))
	an = *(*int32)(unsafe.Add(b, uint32(l)))
	bm = *(*int32)(unsafe.Add(b, uint32(o)+4))
	z = bm << 2
	v = 0
	if z == v {
		goto v
	}
	ao = z & 3
	if 4 <= uint32(z) {
		goto w
	}
	L = v
	at = v
x:
	N = am + L
	O = an + L
	au = at
	av = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aw = bv ^ bw | au
	P = 1
	ax = av - P
	if ax != 0 {
		N = N + P
		O = O + P
		au = aw
		av = ax
		goto y
	}
	ay = aw
z:
	az = ay & 255
A:
	if az == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bx = Fn6431(m, d, I, 12935240)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bz = Fn8043(m, q, d, d, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bB = Fn6458(m, l, e, t, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bD = Fn6454(m, l, l, I, t, c)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bF = Fn6439(m, l, p, l, o)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bH = Fn6458(m, l, l, t, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	bJ = Fn6453(m, d, l, d, t, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		g = c
		h = d
		i = e
		j = k
		goto b
	}
	bL = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if bL == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn6340(m)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if r == 0 {
		goto B
	}
	Q = 0
	if base.B2i32(e == Q)|base.B2i32(d == Q) == Q {
		goto C
	}
D:
	aB = u
	f = c
	w = r
	goto p
m:
	aj = 113
	goto o
b:
	R = u
	S = g
	T = h
	U = i
	V = j
	goto f
t:
	g = 0
	h = n
	i = n
	j = k
	goto b
c:
	g = c
	h = d
	i = e
	j = 786691
	goto b
e:
	m.StepsLeft = a - 1
	bR = Fn6878(m, p, o, c)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto u
	}
	goto c
v:
	az = 0
	goto A
w:
	A = v
	ap = v
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = am + A
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	C = an + A
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aq = 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(B+aq))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(C+aq))))
	ar = 2
	br = int32(*(*uint8)(unsafe.Add(b, uint32(B+ar))))
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(C+ar))))
	as = 3
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(B+as))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(C+as))))
	J = ap | (bn ^ bo) | (bp ^ bq) | (br ^ bs) | (bt ^ bu)
	K = A + 4
	if z&-4 != K {
		A = K
		ap = J
		goto E
	}
	if ao == 0 {
		ay = J
		goto z
	}
	L = K
	at = J
	goto x
B:
	g = c
	h = d
	i = e
	j = 524330
	goto b
C:
	bN = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	Fn6466(m, bN)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	Fn6466(m, bP)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(r))) = e
	goto D
q:
	aC = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if aC != 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(b, uint32(f)+24))
	aD = bY - 1
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = aD
	W = *(*int32)(unsafe.Add(b, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(b, uint32(f)+20))
	D = *(*int32)(unsafe.Add(b, uint32(bZ+aD<<2)))
	if uint32(W) <= uint32(D) {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(f)+12))
	E = W - D
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = X - E
	Y = 1
	aE = (X - Y) & 15
	if E&Y == 0 {
		aa = E
		ab = aE
		goto i
	}
	Z = 1
	aF = E - Z
	if X&15 != Z {
		aa = aF
		ab = aE - Z
		goto i
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b1
	aa = aF
	ab = 15
i:
	if W == D+Y {
		goto h
	}
	aG = aa
	ac = ab
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		goto H
	}
	ad = ac - 1
I:
	if ad != 0 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(b, uint32(b4)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b5
	aH = 15
K:
	aI = aG - 2
	if aI != 0 {
		aG = aI
		ac = aH
		goto G
	}
h:
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = D
	goto g
F:
	*(*int32)(unsafe.Add(b, uint32(f)+36)) = aC - 1
	goto g
H:
	b2 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b3 = *(*int32)(unsafe.Add(b, uint32(b2)+320))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = b3
	ad = 15
	goto I
J:
	aH = ad - 1
	goto K
r:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aJ, 8576793)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 786691, aK, aK)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	F = -1
	G = s
	H = aJ
	goto d
s:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8576793)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 786691, aM, aM)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	F = -1
	G = s
	H = w
	goto d
}
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, d, P, Q, s, R, t, S, l, T, o, u, U, V, p int32
	var W, X, v, Y, Z, aa, w, ab, ac, q, ad, ae, x, j, af, ag int32
	var ah, i, ai, aj, ak, n, y, z, A, al, am, an, B, ao, C, ap int32
	var aq, D, ar, as, at, au, av, r, E, aw, ax, F, ay, az, aA, aB int32
	var aC, aD, aE, e, aF, f, aG, aH, aI, aJ, G, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, H, I, J, aV, aW, aX, aY, aZ, a0, g int32
	var h, a1, a2, a3, K, L, N, a4, a5, k int32
	O = m.G0
	c = O - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(P) <= 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = T + 32
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if l2 != 0 {
		goto g
	}
h:
	if U+V != l4 {
		goto i
	}
	q = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	i = Fn8376(m, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i == 0 {
		g = j
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	aj = Fn8243(m, i, 8192)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		goto j
	}
	n = 0
	y = l3 + ae*p
	z = l1 + ad*p
	A = c + 28
	if base.B2i32(i == n)|base.B2i32(y == n)|(base.B2i32(x == n)|base.B2i32(z|A == n)) != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al != 8192 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if C == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, z, A, y, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = au
d:
	E = r
n:
	if E <= 0 {
		g = j
		h = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw != 32 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn8375(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	e = Fn8376(m, aC, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn8192(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aI = Fn8185(m, f, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		g = f
		h = e
		goto b
	}
	G = 1 - p
	m.StepsLeft = b - 1
	aK = Fn8214(m, f, l3+aA*G, aB)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn8240(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aO = Fn8241(m, e, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	aQ = Fn8242(m, e, l1+G<<5, c+28)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		g = f
		h = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if aS == aU {
		K = 1
		L = f
		N = e
		goto r
	}
	H = f
	I = q
	J = e
s:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8645764)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	m.StepsLeft = b - 1
	Fn11704(m, 57, 786691, 8416166, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = H
	h = J
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	m.StepsLeft = b - 1
	Fn6378(m, l1, a2+32)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = 0
	L = g
	N = h
r:
	m.StepsLeft = b - 1
	Fn8375(m, N)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8196(m, L)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = K
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
e:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, s, 8645764)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 128, t, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		k = s
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = o
		k = 1
		goto c
	}
	k = 0
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(W) < uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, v, 8645764)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, 8597501, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = v
	goto c
i:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, w, 8645764)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	m.StepsLeft = b - 1
	Fn11704(m, 57, 251, 8416035, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = w
	goto c
j:
	g = j
	h = i
	goto b
k:
	E = 0
	goto n
l:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8645803)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 151, B, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = -1
	goto d
m:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8645803)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 150, D, D)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = -2
	goto d
o:
	H = j
	I = d + 8
	J = i
	goto s
p:
	g = j
	h = 0
	goto b
q:
	g = 0
	h = e
	goto b
}
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	l := m.StepsLeft
	a := m.M
	var cB, cC, cD, br, ca, I, hQ, cE, hR, cF, hS, cG, hT, cH, hU, cI int32
	var hV, cJ, hW, cK, cL, H, L, bh, bi, aB, cM, hX, hY, hZ, cN, cO int32
	var h0, b, cP, x, cQ, cb, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, C, n int32
	var N, bs, g, o, bt, O, bu, P, bv, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bw, bx, by, bz, cR, bj, cS, cc, cT, i4, cU, i5, cV, i6 int32
	var i7, cd, cW, i8, i9, ja, jb, cX, cY, jc, bA, jd, ce, cZ, je, jf int32
	var cf, jg, c, c0, y, c1, cg, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, D int32
	var p, R, bB, h, q, bC, S, bD, T, bE, U, kb, kc, kd, ke, kf int32
	var kg, kh, ki, bF, bG, bH, bI, c2, bk, c3, ch, c4, kj, c5, kk, c6 int32
	var kl, km, ci, c7, kn, ko, kp, kq, c8, c9, cj, da, db, dc, dd, kr int32
	var ks, de, kt, d, df, z, dg, ck, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var E, r, V, bJ, i, s, bK, W, bL, X, bM, Y, lo, lp, lq, lr int32
	var ls, lt, lu, lv, bN, bO, bP, bQ, dh, bl, di, cl, dj, lw, dk, lx int32
	var dl, ly, lz, cm, dm, lA, lB, lC, lD, dn, do, dp, cn, dq, dr, ds int32
	var dt, du, dv, co, bR, bS, cp, dw, cq, dx, bT, J, bm, K, bn, aC int32
	var bo, dy, lE, e, dz, A, dA, cr, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var F, t, Z, bU, j, u, bV, aa, bW, ab, bX, ac, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, bY, bZ, b0, b1, dB, bp, dC, cs, dD, mK, dE, mL int32
	var dF, mM, mN, ct, dG, mO, mP, mQ, mR, dH, dI, dJ, dK, cu, cv, mS int32
	var f, dL, B, dM, cw, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, G, v, ad int32
	var b2, k, w, b3, ae, b4, af, b5, ag, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, b6, b7, b8, b9, dN, bq, dO, cx, dP, nV, dQ, nW, dR, nX, nY int32
	var cy, dS, nZ, n0, n1, n2, dT, dU, dV, dW, cz, cA int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, n3, d5, d6, d7, d8, d9, ea, eb int64
	var ec, n4, ed, n5, ee, n6, ef, n7, eg, n8, eh, n9, ei, oa, ej, ob int64
	var ek, el, em, en, eo, ep, eq, er, es, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, ah, oc, ai, od, aj, oe, ak, of, og, oh, oi, oj, et, ok, ol int64
	var om, on, oo, op, oq, or, eu, os, ot, ou, ov, ow, ox, oy, oz, ev int64
	var oA, oB, oC, oD, oE, oF, oG, oH, ew, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, ex, oQ, oR, oS, oT, oU, oV, oW, oX, ey, oY, oZ, o0, o1, o2 int64
	var o3, o4, o5, ez, o6, o7, o8, o9, pa, pb, pc, pd, eA, pe, pf, pg int64
	var ph, pi, pj, pk, pl, eB, pm, pn, po, pp, pq, pr, ps, pt, eC, pu int64
	var pv, pw, px, py, pz, pA, pB, eD, pC, pD, pE, pF, pG, pH, pI, pJ int64
	var eE, pK, pL, pM, pN, pO, pP, pQ, pR, eF, pS, pT, pU, pV, pW, pX int64
	var pY, pZ, eG, p0, p1, p2, p3, p4, p5, p6, p7, p8, eH, p9, qa, qb int64
	var qc, qd, qe, qf, qg, eI, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int64
	var qr, qs, qt, qu, qv, qw, eJ, eK, eL, eM, eN, eO, eP, eQ, qx, eR int64
	var eS, eT, eU, eV, eW, eX, eY, qy, eZ, qz, e0, qA, e1, qB, e2, qC int64
	var e3, qD, e4, qE, e5, qF, e6, e7, e8, e9, fa, fb, fc, fd, fe, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, al, qG, am, qH, an, qI, ao, qJ, qK int64
	var qL, qM, qN, ff, qO, qP, qQ, qR, qS, qT, qU, qV, fg, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, fh, q4, q5, q6, q7, q8, q9, ra, rb, fi, rc int64
	var rd, re, rf, rg, rh, ri, rj, fj, rk, rl, rm, rn, ro, rp, rq, rr int64
	var fk, rs, rt, ru, rv, rw, rx, ry, rz, fl, rA, rB, rC, rD, rE, rF int64
	var rG, rH, fm, rI, rJ, rK, rL, rM, rN, rO, rP, fn, rQ, rR, rS, rT int64
	var rU, rV, rW, rX, fo, rY, rZ, r0, r1, r2, r3, r4, r5, fp, r6, r7 int64
	var r8, r9, sa, sb, sc, sd, fq, se, sf, sg, sh, si, sj, sk, sl, fr int64
	var sm, sn, so, sp, sq, sr, ss, st, fs, su, sv, sw, sx, sy, sz, sA int64
	var sB, sC, ft, sD, sE, sF, sG, sH, sI, sJ, sK, fu, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, fv, fw, fx, fy int64
	var fz, fA, fB, fC, s1, fD, fE, fF, fG, fH, fI, fJ, fK, s2, fL, s3 int64
	var fM, s4, fN, s5, fO, s6, fP, s7, fQ, s8, fR, s9, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, aT, aU, aV, aW, aX, aY, aZ, a0, ap, ta, aq int64
	var tb, ar, tc, as, td, te, tf, tg, th, f1, ti, tj, tk, tl, tm, tn int64
	var to, tp, f2, tq, tr, ts, tt, tu, tv, tw, tx, f3, ty, tz, tA, tB int64
	var tC, tD, tE, tF, f4, tG, tH, tI, tJ, tK, tL, tM, tN, f5, tO, tP int64
	var tQ, tR, tS, tT, tU, tV, f6, tW, tX, tY, tZ, t0, t1, t2, t3, f7 int64
	var t4, t5, t6, t7, t8, t9, ua, ub, f8, uc, ud, ue, uf, ug, uh, ui int64
	var uj, f9, uk, ul, um, un, uo, up, uq, ur, ga, us, ut, uu, uv, uw int64
	var ux, uy, uz, gb, uA, uB, uC, uD, uE, uF, uG, uH, gc, uI, uJ, uK int64
	var uL, uM, uN, uO, uP, gd, uQ, uR, uS, uT, uU, uV, uW, uX, ge, uY int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, gf, u7, u8, u9, va, vb, vc, vd int64
	var ve, gg, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int64
	var vt, vu, gh, gi, gj, gk, gl, gm, gn, gp, vv, gq, gr, gs, gt, gu int64
	var gv, gw, gx, vw, gy, vx, gz, vy, gA, vz, gB, vA, gC, vB, gD, vC int64
	var gE, vD, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, at, vE, au, vF, av, vG, aw, vH, vI, vJ, vK, vL, gO int64
	var vM, vN, vO, vP, vQ, vR, vS, vT, gP, vU, vV, vW, vX, vY, vZ, v0 int64
	var v1, gQ, v2, v3, v4, v5, v6, v7, v8, v9, gR, wa, wb, wc, wd, we int64
	var wf, wg, wh, gS, wi, wj, wk, wl, wm, wn, wo, wp, gT, wq, wr, ws int64
	var wt, wu, wv, ww, wx, gU, wy, wz, wA, wB, wC, wD, wE, wF, gV, wG int64
	var wH, wI, wJ, wK, wL, wM, wN, gW, wO, wP, wQ, wR, wS, wT, wU, wV int64
	var gX, wW, wX, wY, wZ, w0, w1, w2, w3, gY, w4, w5, w6, w7, w8, w9 int64
	var xa, xb, gZ, xc, xd, xe, xf, xg, xh, xi, xj, g0, xk, xl, xm, xn int64
	var xo, xp, xq, xr, g1, xs, xt, xu, xv, xw, xx, xy, xz, xA, g2, xB int64
	var xC, xD, xE, xF, xG, xH, xI, g3, xJ, xK, xL, xM, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, xV, xW, xX, xY, g4, g5, g6, g7, g8, g9, ha, hb int64
	var xZ, hc, hd, he, hf, hg, hh, hi, hj, x0, hk, x1, hl, x2, hm, x3 int64
	var hn, x4, ho, x5, hp, x6, hq, x7, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, a9, ba, bb, bc, bd, be, bf, bg, ax, x8, ay, x9, az, ya, aA int64
	var yb, yc, yd, ye, yf, hA, yg, yh, yi, yj, yk, yl, ym, yn, hB, yo int64
	var yp, yq, yr, ys, yt, yu, yv, hC, yw, yx, yy, yz, yA, yB, yC, yD int64
	var hD, yE, yF, yG, yH, yI, yJ, yK, yL, hE, yM, yN, yO, yP, yQ, yR int64
	var yS, yT, hF, yU, yV, yW, yX, yY, yZ, y0, y1, hG, y2, y3, y4, y5 int64
	var y6, y7, y8, y9, hH, za, zb, zc, zd, ze, zf, zg, zh, hI, zi, zj int64
	var zk, zl, zm, zn, zo, zp, hJ, zq, zr, zs, zt, zu, zv, zw, zx, hK int64
	var zy, zz, zA, zB, zC, zD, zE, zF, hL, zG, zH, zI, zJ, zK, zL, zM int64
	var zN, hM, zO, zP, zQ, zR, zS, zT, zU, zV, hN, zW, zX, zY, zZ, z0 int64
	var z1, z2, z3, z4, hO, z5, z6, z7, z8, z9, Aa, Ab, Ac, hP, Ad, Ae int64
	var Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As int64
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cC = cB + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cC
	cD = 7
	br = (0 - l2) & cD
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	I = ca & cD
	if uint32(cB) <= uint32(cC) {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cE = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cE
	if cE != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cF = hR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cF
	if cF != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cG = hS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cG
	if cG != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cH = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cH
	if cH != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cI = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cI
	if cI != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cJ = hV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cJ
	if cJ != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hW + 1
a:
	if I|br != 0 {
		goto g
	}
	dw = l1
	cq = l2
	dx = ca
h:
	if cq == 0 {
		goto b
	}
	bT = l0 - -64
	bm = dw
	bn = cq
	bo = dx
	J = bm
	K = bn
	aC = bo
c:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if aC != 0 {
		goto d
	}
	dy = int32(uint32(K) >> 9)
	if dy == 0 {
		goto d
	}
	lE = m.G0
	e = lE + -64
	dz = J & 7
	A = J
	dA = dy
i:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dz != 0 {
		goto j
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	vw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gx ^ vw
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vx = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gy ^ vx
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	vy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gz ^ vy
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vz = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gA ^ vz
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vA = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gB ^ vA
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vB = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gC ^ vB
	gD = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vC = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gD ^ vC
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vD = *(*int64)(unsafe.Add(a, uint32(A)+56))
	gF = gx
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gE
	gN = gE ^ vD
k:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gN
	cr = 16384
	a1 = gF
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = gK
	a7 = gL
	a8 = gM
l:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	at = 29
	F = 2040
	t = 3
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	au = 37
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	av = 45
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	aw = 53
	Z = 56
	vH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	bU = base.I32_wrap_i64(a4)
	j = 6
	u = 16320
	vI = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&u)+uint32(_consts[61])))
	bV = base.I32_wrap_i64(a3)
	aa = 2
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	bW = base.I32_wrap_i64(a2)
	ab = 10
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	bX = base.I32_wrap_i64(a1)
	ac = 18
	vL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	gO = vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ (vK ^ vL))))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[58])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[59])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[60])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[65])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[61])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[62])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[64])))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vT = *(*int64)(unsafe.Add(a, uint32(mJ<<(uint(j)%32))+uint32(_consts[63])))
	gP = gO ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ (vS ^ vT)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	bY = base.I32_wrap_i64(a8)
	vU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	vV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	vW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	vX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	vY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	vZ = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&u)+uint32(_consts[61])))
	v0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	gQ = vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ (v0 ^ v1))))))
	v2 = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[64])))
	v3 = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[58])))
	v4 = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[59])))
	v5 = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[60])))
	v6 = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[65])))
	v7 = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[61])))
	v8 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[63])))
	v9 = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[62])))
	gR = gQ ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ (v8 ^ v9)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gR
	wa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	bZ = base.I32_wrap_i64(a7)
	wb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	wc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	wd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	we = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	wf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	wg = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&u)+uint32(_consts[61])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	gS = wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ (wg ^ wh))))))
	wi = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[63])))
	wj = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[64])))
	wk = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[58])))
	wl = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[59])))
	wm = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[60])))
	wn = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[65])))
	wo = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[62])))
	wp = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[61])))
	gT = gS ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ (wo ^ wp)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gT
	wq = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&u)+uint32(_consts[61])))
	wr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	b0 = base.I32_wrap_i64(a6)
	ws = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	b1 = base.I32_wrap_i64(a5)
	wt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	wu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	wv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	ww = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	wx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	gU = wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ (ww ^ wx))))))
	wy = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[61])))
	wz = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[62])))
	wA = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[63])))
	wB = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[64])))
	wC = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[58])))
	wD = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[59])))
	wE = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[65])))
	wF = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[60])))
	gV = gU ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ (wE ^ wF)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gV
	wG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	wH = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&u)+uint32(_consts[61])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	wK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	wN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	gW = wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ (wM ^ wN))))))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[65])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[61])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[62])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[63])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[64])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[58])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[60])))
	wV = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[59])))
	gX = gW ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ (wU ^ wV)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gX
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	wX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	wY = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&u)+uint32(_consts[61])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	w1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	w3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	gY = wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ (w2 ^ w3))))))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[60])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[65])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[61])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[62])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[63])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[64])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[59])))
	xb = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[58])))
	gZ = gY ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ (xa ^ xb)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gZ
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	xe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	xf = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(j)%32)&u)+uint32(_consts[61])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	xi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	xj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	g0 = xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ (xi ^ xj))))))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[59])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[60])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[65])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[61])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[62])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[63])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[58])))
	xr = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[64])))
	g1 = g0 ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ (xq ^ xr)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g1
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&u)+uint32(_consts[62])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&u)+uint32(_consts[63])))
	xu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ac)%32))&u)+uint32(_consts[64])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[58])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[59])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[60])))
	xy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[61])))
	xz = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[61])))
	xA = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&u)+uint32(_consts[61])))
	g2 = xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ (xz ^ xA)))))))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[62])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[63])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[64])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[58])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[59])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[60])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[61])))
	xI = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[65])))
	g3 = g2 ^ (xB ^ (xC ^ (xD ^ (xE ^ (xF ^ (xG ^ (xH ^ xI)))))))
	*(*int64)(unsafe.Add(a, uint32(e))) = g3
	dB = cr + 8
	if dB != 16464 {
		cr = dB
		a1 = g2
		a2 = gS
		a3 = gQ
		a4 = gO
		a5 = g0
		a6 = gY
		a7 = gW
		a8 = gU
		goto l
	}
	if dz != 0 {
		goto m
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(A)))
	xK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xJ ^ xK ^ g3
	xL = *(*int64)(unsafe.Add(a, uint32(A)+8))
	xM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xL ^ xM ^ gT
	xN = *(*int64)(unsafe.Add(a, uint32(A)+16))
	xO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xN ^ xO ^ gR
	xP = *(*int64)(unsafe.Add(a, uint32(A)+24))
	xQ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xP ^ xQ ^ gP
	xR = *(*int64)(unsafe.Add(a, uint32(A)+32))
	xS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xR ^ xS ^ g1
	xT = *(*int64)(unsafe.Add(a, uint32(A)+40))
	xU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = xT ^ xU ^ gZ
	xV = *(*int64)(unsafe.Add(a, uint32(A)+48))
	xW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = xV ^ xW ^ gX
	xX = *(*int64)(unsafe.Add(a, uint32(A)+56))
	xY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = xX ^ xY ^ gV
n:
	dI = dA - 1
	if dI != 0 {
		A = A - -64
		dA = dI
		goto i
	}
	dJ = K & 511
	if dJ != 0 {
		bm = J + int32(uint32(K)>>3)&536870848
		bn = dJ
		bo = 0
		J = bm
		K = bn
		aC = bo
		goto c
	}
b:
	m.StepsLeft = l
	return
g:
	if l2 == 0 {
		goto b
	}
	cK = 8
	cL = cK - I
	H = l0 - -64
	L = l1
	bh = l2
	bi = ca
o:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	aB = int32(uint32(bi) >> 3)
	if I == br {
		goto p
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bA = jc << (uint(br) % 32)
	if 9 <= uint32(bh) {
		goto q
	}
	if I != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(bA)
s:
	de = bh + bi
	if de != 512 {
		goto t
	}
	kt = m.G0
	d = kt + -64
	df = H & 7
	z = H
	dg = 1
u:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if df != 0 {
		goto v
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l0)))
	s2 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fK ^ s2
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fL ^ s3
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fM ^ s4
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s5 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fN ^ s5
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s6 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fO ^ s6
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	s7 = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fP ^ s7
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s8 = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fQ ^ s8
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	s9 = *(*int64)(unsafe.Add(a, uint32(z)+56))
	fS = fK
	fT = fL
	fU = fM
	fV = fN
	fW = fO
	fX = fP
	fY = fQ
	fZ = fR
	f0 = fR ^ s9
w:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f0
	ck = 16384
	aT = fS
	aU = fT
	aV = fU
	aW = fV
	aX = fW
	aY = fX
	aZ = fY
	a0 = fZ
x:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ap = 29
	E = 2040
	r = 3
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	aq = 37
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	ar = 45
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	as = 53
	V = 56
	td = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	bJ = base.I32_wrap_i64(aW)
	i = 6
	s = 16320
	te = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&s)+uint32(_consts[61])))
	bK = base.I32_wrap_i64(aV)
	W = 2
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&s)+uint32(_consts[62])))
	bL = base.I32_wrap_i64(aU)
	X = 10
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&s)+uint32(_consts[63])))
	bM = base.I32_wrap_i64(aT)
	Y = 18
	th = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	f1 = ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ (tg ^ th))))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[58])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[59])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[60])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[65])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[61])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[62])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[64])))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	tp = *(*int64)(unsafe.Add(a, uint32(lv<<(uint(i)%32))+uint32(_consts[63])))
	f2 = f1 ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ (to ^ tp)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f2
	bN = base.I32_wrap_i64(a0)
	tq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	tr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	ts = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	tt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	tu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	tv = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&s)+uint32(_consts[61])))
	tw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&s)+uint32(_consts[62])))
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&s)+uint32(_consts[63])))
	f3 = tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ (tw ^ tx))))))
	ty = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[64])))
	tz = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[58])))
	tA = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[59])))
	tB = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[60])))
	tC = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[65])))
	tD = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[61])))
	tE = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[63])))
	tF = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[62])))
	f4 = f3 ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ (tE ^ tF)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f4
	tG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&s)+uint32(_consts[63])))
	bO = base.I32_wrap_i64(aZ)
	tH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	tI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	tJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	tK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	tL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	tM = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&s)+uint32(_consts[61])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&s)+uint32(_consts[62])))
	f5 = tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ (tM ^ tN))))))
	tO = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[63])))
	tP = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[64])))
	tQ = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[58])))
	tR = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[59])))
	tS = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[60])))
	tT = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[65])))
	tU = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[62])))
	tV = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[61])))
	f6 = f5 ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ (tU ^ tV)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f6
	tW = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&s)+uint32(_consts[61])))
	tX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&s)+uint32(_consts[62])))
	bP = base.I32_wrap_i64(aY)
	tY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&s)+uint32(_consts[63])))
	bQ = base.I32_wrap_i64(aX)
	tZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	t0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	t1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	t2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	t3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	f7 = tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ (t2 ^ t3))))))
	t4 = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[61])))
	t5 = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[62])))
	t6 = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[63])))
	t7 = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[64])))
	t8 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[58])))
	t9 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[59])))
	ua = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[65])))
	ub = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[60])))
	f8 = f7 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ (ua ^ ub)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f8
	uc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	ud = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&s)+uint32(_consts[61])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&s)+uint32(_consts[62])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(X)%32))&s)+uint32(_consts[63])))
	ug = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	uj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	f9 = uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ (ui ^ uj))))))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[65])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[61])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[62])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[63])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[64])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[58])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[60])))
	ur = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[59])))
	ga = f9 ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ (uq ^ ur)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ga
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	ut = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	uu = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&s)+uint32(_consts[61])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(W)%32))&s)+uint32(_consts[62])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&s)+uint32(_consts[63])))
	ux = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	uz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	gb = us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ (uy ^ uz))))))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[60])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[65])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[61])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[62])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[63])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[64])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[59])))
	uH = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[58])))
	gc = gb ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ (uG ^ uH)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gc
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	uK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	uL = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(i)%32)&s)+uint32(_consts[61])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&s)+uint32(_consts[62])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&s)+uint32(_consts[63])))
	uO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	uP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	gd = uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ (uO ^ uP))))))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[59])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[60])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[65])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[61])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[62])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[63])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[58])))
	uX = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[64])))
	ge = gd ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ (uW ^ uX)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ge
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&s)+uint32(_consts[62])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&s)+uint32(_consts[63])))
	u0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(Y)%32))&s)+uint32(_consts[64])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[58])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[59])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[60])))
	u4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[61])))
	u5 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[61])))
	u6 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&s)+uint32(_consts[61])))
	gf = uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ (u5 ^ u6)))))))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[62])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[63])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[64])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[58])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[59])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[60])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[61])))
	ve = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[65])))
	gg = gf ^ (u7 ^ (u8 ^ (u9 ^ (va ^ (vb ^ (vc ^ (vd ^ ve)))))))
	*(*int64)(unsafe.Add(a, uint32(d))) = gg
	dh = ck + 8
	if dh != 16464 {
		ck = dh
		aT = gf
		aU = f5
		aV = f3
		aW = f1
		aX = gd
		aY = gb
		aZ = f9
		a0 = f7
		goto x
	}
	if df != 0 {
		goto y
	}
	vf = *(*int64)(unsafe.Add(a, uint32(z)))
	vg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vf ^ vg ^ gg
	vh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	vi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vh ^ vi ^ f6
	vj = *(*int64)(unsafe.Add(a, uint32(z)+16))
	vk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vj ^ vk ^ f4
	vl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	vm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vl ^ vm ^ f2
	vn = *(*int64)(unsafe.Add(a, uint32(z)+32))
	vo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vn ^ vo ^ ge
	vp = *(*int64)(unsafe.Add(a, uint32(z)+40))
	vq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = vp ^ vq ^ gc
	vr = *(*int64)(unsafe.Add(a, uint32(z)+48))
	vs = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = vr ^ vs ^ ga
	vt = *(*int64)(unsafe.Add(a, uint32(z)+56))
	vu = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = vt ^ vu ^ f8
z:
	do = dg - 1
	if do != 0 {
		z = z - -64
		dg = do
		goto u
	}
	dp = 0
	cn = dp
	dq = dp
A:
	if I == 0 {
		goto B
	}
	dr = L
	ds = 0
	dt = cn
	du = dq
	dv = bA << (uint(cL) % 32)
C:
	*(*uint8)(unsafe.Add(a, uint32(H+du))) = uint8(dv)
	co = dr
	bR = ds
	bS = dt
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bS
	if bR != 0 {
		L = co
		bh = bR
		bi = bS
		goto o
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cp
	dw = L + 1
	cq = bh - cN
	dx = cp
	goto h
f:
	goto D
p:
	cM = H + aB
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	hZ = hX | hY&int32(base.Ui32(int32(255))>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(hZ)
	cN = 8 - I
	cO = cN + bi
	if cO != 512 {
		cp = cO
		goto f
	}
	h0 = m.G0
	b = h0 + -64
	cP = H & 7
	x = H
	cQ = 1
E:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if cP != 0 {
		goto F
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l0)))
	n4 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec ^ n4
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed ^ n5
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee ^ n6
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	n7 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef ^ n7
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n8 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg ^ n8
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n9 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh ^ n9
	ei = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	oa = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei ^ oa
	ej = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ob = *(*int64)(unsafe.Add(a, uint32(x)+56))
	ek = ec
	el = ed
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ej ^ ob
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	cb = 16384
	aD = ek
	aE = el
	aF = em
	aG = en
	aH = eo
	aI = ep
	aJ = eq
	aK = er
H:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ah = 29
	C = 2040
	n = 3
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	ai = 37
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	aj = 45
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	ak = 53
	N = 56
	of = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	bs = base.I32_wrap_i64(aG)
	g = 6
	o = 16320
	og = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&o)+uint32(_consts[61])))
	bt = base.I32_wrap_i64(aF)
	O = 2
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&o)+uint32(_consts[62])))
	bu = base.I32_wrap_i64(aE)
	P = 10
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&o)+uint32(_consts[63])))
	bv = base.I32_wrap_i64(aD)
	Q = 18
	oj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	et = oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ (oi ^ oj))))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[58])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[59])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[60])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[65])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[61])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[62])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[64])))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	or = *(*int64)(unsafe.Add(a, uint32(i3<<(uint(g)%32))+uint32(_consts[63])))
	eu = et ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ (oq ^ or)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	bw = base.I32_wrap_i64(aK)
	os = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	ot = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	ou = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	ov = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	ow = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	ox = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&o)+uint32(_consts[61])))
	oy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&o)+uint32(_consts[62])))
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&o)+uint32(_consts[63])))
	ev = os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ (oy ^ oz))))))
	oA = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[64])))
	oB = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[58])))
	oC = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[59])))
	oD = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[60])))
	oE = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[65])))
	oF = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[61])))
	oG = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[63])))
	oH = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[62])))
	ew = ev ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ (oG ^ oH)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	oI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&o)+uint32(_consts[63])))
	bx = base.I32_wrap_i64(aJ)
	oJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	oK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	oL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	oM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	oN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	oO = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&o)+uint32(_consts[61])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&o)+uint32(_consts[62])))
	ex = oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ (oO ^ oP))))))
	oQ = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[63])))
	oR = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[64])))
	oS = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[58])))
	oT = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[59])))
	oU = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[60])))
	oV = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[65])))
	oW = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[62])))
	oX = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[61])))
	ey = ex ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ (oW ^ oX)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	oY = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&o)+uint32(_consts[61])))
	oZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&o)+uint32(_consts[62])))
	by = base.I32_wrap_i64(aI)
	o0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&o)+uint32(_consts[63])))
	bz = base.I32_wrap_i64(aH)
	o1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	o2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	o3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	o4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	o5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	ez = oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ (o4 ^ o5))))))
	o6 = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[61])))
	o7 = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[62])))
	o8 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[63])))
	o9 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[64])))
	pa = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[58])))
	pb = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[59])))
	pc = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[65])))
	pd = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[60])))
	eA = ez ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ (pc ^ pd)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	pe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	pf = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&o)+uint32(_consts[61])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&o)+uint32(_consts[62])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(P)%32))&o)+uint32(_consts[63])))
	pi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	pl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	eB = pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ (pk ^ pl))))))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[65])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[61])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[62])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[63])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[64])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[58])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[60])))
	pt = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[59])))
	eC = eB ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ (ps ^ pt)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	pv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	pw = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&o)+uint32(_consts[61])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(O)%32))&o)+uint32(_consts[62])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&o)+uint32(_consts[63])))
	pz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	pB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	eD = pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ (pA ^ pB))))))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[60])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[65])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[61])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[62])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[63])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[64])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[59])))
	pJ = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[58])))
	eE = eD ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ (pI ^ pJ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	pM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	pN = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(g)%32)&o)+uint32(_consts[61])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&o)+uint32(_consts[62])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&o)+uint32(_consts[63])))
	pQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	pR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	eF = pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ (pQ ^ pR))))))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[59])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[60])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[65])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[61])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[62])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[63])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[58])))
	pZ = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[64])))
	eG = eF ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ (pY ^ pZ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&o)+uint32(_consts[62])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&o)+uint32(_consts[63])))
	p2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(Q)%32))&o)+uint32(_consts[64])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[58])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[59])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[60])))
	p6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[61])))
	p7 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[61])))
	p8 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&o)+uint32(_consts[61])))
	eH = p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ (p7 ^ p8)))))))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[62])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[63])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[64])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[58])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[59])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[60])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[61])))
	qg = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[65])))
	eI = eH ^ (p9 ^ (qa ^ (qb ^ (qc ^ (qd ^ (qe ^ (qf ^ qg)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	cR = cb + 8
	if cR != 16464 {
		cb = cR
		aD = eH
		aE = ex
		aF = ev
		aG = et
		aH = eF
		aI = eD
		aJ = eB
		aK = ez
		goto H
	}
	if cP != 0 {
		goto I
	}
	qh = *(*int64)(unsafe.Add(a, uint32(x)))
	qi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qh ^ qi ^ eI
	qj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	qk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qj ^ qk ^ ey
	ql = *(*int64)(unsafe.Add(a, uint32(x)+16))
	qm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ql ^ qm ^ ew
	qn = *(*int64)(unsafe.Add(a, uint32(x)+24))
	qo = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qn ^ qo ^ eu
	qp = *(*int64)(unsafe.Add(a, uint32(x)+32))
	qq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qp ^ qq ^ eG
	qr = *(*int64)(unsafe.Add(a, uint32(x)+40))
	qs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qr ^ qs ^ eE
	qt = *(*int64)(unsafe.Add(a, uint32(x)+48))
	qu = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = qt ^ qu ^ eC
	qv = *(*int64)(unsafe.Add(a, uint32(x)+56))
	qw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qv ^ qw ^ eA
J:
	cY = cQ - 1
	if cY != 0 {
		x = x - -64
		cQ = cY
		goto E
	}
	cp = 0
	goto f
F:
	dX = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4 ^ n3
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5 ^ d3
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6 ^ d2
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7 ^ d1
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8 ^ d0
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9 ^ dZ
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea ^ dY
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ek = d4
	el = d5
	em = d6
	en = d7
	eo = d8
	ep = d9
	eq = ea
	er = eb
	es = eb ^ dX
	goto G
I:
	bj = -64
K:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	cS = l0 + bj
	cc = -64
	cT = cS - cc
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = x + bj
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cc))))
	cV = b + bj
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV-cc))))
	i7 = i4 ^ (i5 ^ i6)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(i7)
	cd = 65
	cW = cS + cd
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+cd))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cV+cd))))
	jb = i8 ^ (i9 ^ ja)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(jb)
	cX = bj + 2
	if cX != 0 {
		bj = cX
		goto K
	}
	goto J
q:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ce = int32(int64(int32(uint32(jd)>>(uint(cK-br)%32))) | int64(bA))
	if I != 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(ce)
M:
	cf = bi + 8
	if uint32(cf) < 512 {
		goto N
	}
	jg = m.G0
	c = jg + -64
	c0 = H & 7
	y = H
	c1 = 1
O:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if c0 != 0 {
		goto P
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l0)))
	qy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eY ^ qy
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eZ ^ qz
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	qA = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e0 ^ qA
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	qB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e1 ^ qB
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	qC = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e2 ^ qC
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	qD = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e3 ^ qD
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e4 ^ qE
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	qF = *(*int64)(unsafe.Add(a, uint32(y)+56))
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
	fa = e2
	fb = e3
	fc = e4
	fd = e5
	fe = e5 ^ qF
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fe
	cg = 16384
	aL = e6
	aM = e7
	aN = e8
	aO = e9
	aP = fa
	aQ = fb
	aR = fc
	aS = fd
R:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	al = 29
	D = 2040
	p = 3
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	am = 37
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	an = 45
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	ao = 53
	R = 56
	qJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	bB = base.I32_wrap_i64(aO)
	h = 6
	q = 16320
	qK = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&q)+uint32(_consts[61])))
	bC = base.I32_wrap_i64(aN)
	S = 2
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&q)+uint32(_consts[62])))
	bD = base.I32_wrap_i64(aM)
	T = 10
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&q)+uint32(_consts[63])))
	bE = base.I32_wrap_i64(aL)
	U = 18
	qN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(U)%32))&q)+uint32(_consts[64])))
	ff = qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ (qM ^ qN))))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[58])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[59])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[60])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[65])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[61])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[62])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[64])))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qV = *(*int64)(unsafe.Add(a, uint32(ki<<(uint(h)%32))+uint32(_consts[63])))
	fg = ff ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ (qU ^ qV)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	bF = base.I32_wrap_i64(aS)
	qW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(U)%32))&q)+uint32(_consts[64])))
	qX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	qY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	qZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	q0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	q1 = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&q)+uint32(_consts[61])))
	q2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&q)+uint32(_consts[62])))
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&q)+uint32(_consts[63])))
	fh = qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ (q2 ^ q3))))))
	q4 = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[64])))
	q5 = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[58])))
	q6 = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[59])))
	q7 = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[60])))
	q8 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[65])))
	q9 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[61])))
	ra = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[63])))
	rb = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[62])))
	fi = fh ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ (ra ^ rb)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fi
	rc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&q)+uint32(_consts[63])))
	bG = base.I32_wrap_i64(aR)
	rd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(U)%32))&q)+uint32(_consts[64])))
	re = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	rf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	rg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	rh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	ri = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&q)+uint32(_consts[61])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&q)+uint32(_consts[62])))
	fj = rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ (ri ^ rj))))))
	rk = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[63])))
	rl = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[64])))
	rm = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[58])))
	rn = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[59])))
	ro = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[60])))
	rp = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[65])))
	rq = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[62])))
	rr = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[61])))
	fk = fj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ (rq ^ rr)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	rs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&q)+uint32(_consts[61])))
	rt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&q)+uint32(_consts[62])))
	bH = base.I32_wrap_i64(aQ)
	ru = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&q)+uint32(_consts[63])))
	bI = base.I32_wrap_i64(aP)
	rv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(U)%32))&q)+uint32(_consts[64])))
	rw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	rx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	ry = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	rz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	fl = rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ (ry ^ rz))))))
	rA = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[61])))
	rB = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[62])))
	rC = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[63])))
	rD = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[64])))
	rE = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[58])))
	rF = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[59])))
	rG = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[65])))
	rH = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[60])))
	fm = fl ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ (rG ^ rH)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fm
	rI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	rJ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&q)+uint32(_consts[61])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&q)+uint32(_consts[62])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(T)%32))&q)+uint32(_consts[63])))
	rM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(U)%32))&q)+uint32(_consts[64])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	rP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	fn = rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ (rO ^ rP))))))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[65])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[61])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[62])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[63])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[64])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[58])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[60])))
	rX = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[59])))
	fo = fn ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ (rW ^ rX)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fo
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	rZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	r0 = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&q)+uint32(_consts[61])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(S)%32))&q)+uint32(_consts[62])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&q)+uint32(_consts[63])))
	r3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(U)%32))&q)+uint32(_consts[64])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	r5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	fp = rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ (r4 ^ r5))))))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[60])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[65])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[61])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[62])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[63])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[64])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[59])))
	sd = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[58])))
	fq = fp ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ (sc ^ sd)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fq
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	sg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	sh = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(h)%32)&q)+uint32(_consts[61])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&q)+uint32(_consts[62])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&q)+uint32(_consts[63])))
	sk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(U)%32))&q)+uint32(_consts[64])))
	sl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	fr = se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ (sk ^ sl))))))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[59])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[60])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[65])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[61])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[62])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[63])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[58])))
	st = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[64])))
	fs = fr ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ (ss ^ st)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fs
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&q)+uint32(_consts[62])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&q)+uint32(_consts[63])))
	sw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(U)%32))&q)+uint32(_consts[64])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[58])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[59])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[60])))
	sA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[61])))
	sB = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[61])))
	sC = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&q)+uint32(_consts[61])))
	ft = su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ (sB ^ sC)))))))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[62])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[63])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[64])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[58])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[59])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[60])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[61])))
	sK = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[65])))
	fu = ft ^ (sD ^ (sE ^ (sF ^ (sG ^ (sH ^ (sI ^ (sJ ^ sK)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = fu
	c2 = cg + 8
	if c2 != 16464 {
		cg = c2
		aL = ft
		aM = fj
		aN = fh
		aO = ff
		aP = fr
		aQ = fp
		aR = fn
		aS = fl
		goto R
	}
	if c0 != 0 {
		goto S
	}
	sL = *(*int64)(unsafe.Add(a, uint32(y)))
	sM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sL ^ sM ^ fu
	sN = *(*int64)(unsafe.Add(a, uint32(y)+8))
	sO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sN ^ sO ^ fk
	sP = *(*int64)(unsafe.Add(a, uint32(y)+16))
	sQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sP ^ sQ ^ fi
	sR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	sS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sR ^ sS ^ fg
	sT = *(*int64)(unsafe.Add(a, uint32(y)+32))
	sU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sT ^ sU ^ fs
	sV = *(*int64)(unsafe.Add(a, uint32(y)+40))
	sW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sV ^ sW ^ fq
	sX = *(*int64)(unsafe.Add(a, uint32(y)+48))
	sY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sX ^ sY ^ fo
	sZ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	s0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sZ ^ s0 ^ fm
T:
	c9 = c1 - 1
	if c9 != 0 {
		y = y - -64
		c1 = c9
		goto O
	}
	cj = cf & 511
	da = 0
U:
	db = L + 1
	dc = bh - 8
	if I == 0 {
		co = db
		bR = dc
		bS = cj
		goto e
	}
	dr = db
	ds = dc
	dt = cj
	du = da
	dv = ce << (uint(cL) % 32)
	goto C
L:
	cZ = H + aB
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	jf = je | int32(uint32(ce&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jf)
	goto M
N:
	cj = cf
	da = aB + 1
	goto U
P:
	eJ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	qx = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eQ ^ qx
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eR ^ eP
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS ^ eO
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eT ^ eN
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eU ^ eM
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eV ^ eL
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eW ^ eK
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	fa = eU
	fb = eV
	fc = eW
	fd = eX
	fe = eX ^ eJ
	goto Q
S:
	bk = -64
V:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	c3 = l0 + bk
	ch = -64
	c4 = c3 - ch
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = y + bk
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c5-ch))))
	c6 = c + bk
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c6-ch))))
	km = kj ^ (kk ^ kl)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(km)
	ci = 65
	c7 = c3 + ci
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c5+ci))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c6+ci))))
	kq = kn ^ (ko ^ kp)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(kq)
	c8 = bk + 2
	if c8 != 0 {
		bk = c8
		goto V
	}
	goto T
r:
	dd = H + aB
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	ks = kr | int32(uint32(bA&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(ks)
	goto s
t:
	cn = de
	dq = aB + 1
	goto A
v:
	fv = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)))
	s1 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fC ^ s1
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fD ^ fB
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fE ^ fA
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fF ^ fz
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fG ^ fy
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fH ^ fx
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fI ^ fw
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fJ ^ fv
	goto w
y:
	bl = -64
W:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	di = l0 + bl
	cl = -64
	dj = di - cl
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dk = z + bl
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dk-cl))))
	dl = d + bl
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dl-cl))))
	lz = lw ^ (lx ^ ly)
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(lz)
	cm = 65
	dm = di + cm
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dk+cm))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(dl+cm))))
	lD = lA ^ (lB ^ lC)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(lD)
	dn = bl + 2
	if dn != 0 {
		bl = dn
		goto W
	}
	goto z
B:
	co = L
	bR = 0
	bS = cn
	goto e
d:
	dK = int32(uint32(aC) >> 3)
	cu = 512 - aC
	if uint32(cu) <= uint32(K) {
		goto X
	}
	dV = int32(uint32(K) >> 3)
	if dV != 0 {
		goto Y
	}
Z:
	dW = J
	cz = K + aC
	cA = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cz
	if cA != 0 {
		bm = dW
		bn = cA
		bo = cz
		J = bm
		K = bn
		aC = bo
		goto c
	}
	goto b
j:
	gh = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l0)))
	vv = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gp ^ vv
	gq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq ^ gn
	gr = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gr ^ gm
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gs ^ gl
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gt ^ gk
	gu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gu ^ gj
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gv ^ gi
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	gJ = gt
	gK = gu
	gL = gv
	gM = gw
	gN = gw ^ gh
	goto k
m:
	bp = -64
ab:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dC = l0 + bp
	cs = -64
	dD = dC - cs
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = A + bp
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dE-cs))))
	dF = e + bp
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dF-cs))))
	mN = mK ^ (mL ^ mM)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(mN)
	ct = 65
	dG = dC + ct
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dE+ct))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(dF+ct))))
	mR = mO ^ (mP ^ mQ)
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(mR)
	dH = bp + 2
	if dH != 0 {
		bp = dH
		goto ab
	}
	goto n
X:
	cv = int32(uint32(cu) >> 3)
	if cv != 0 {
		goto ac
	}
ad:
	mS = m.G0
	f = mS + -64
	dL = bT & 7
	B = bT
	dM = 1
ae:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dL != 0 {
		goto af
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l0)))
	x0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hj ^ x0
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x1 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hk ^ x1
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x2 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hl ^ x2
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hm ^ x3
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x4 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hn ^ x4
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x5 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ho ^ x5
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	x6 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hp ^ x6
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x7 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	hr = hj
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hq
	hz = hq ^ x7
ag:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hz
	cw = 16384
	a9 = hr
	ba = hs
	bb = ht
	bc = hu
	bd = hv
	be = hw
	bf = hx
	bg = hy
ah:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	ax = 29
	G = 2040
	v = 3
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	ay = 37
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	az = 45
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	aA = 53
	ad = 56
	yb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	b2 = base.I32_wrap_i64(bc)
	k = 6
	w = 16320
	yc = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&w)+uint32(_consts[61])))
	b3 = base.I32_wrap_i64(bb)
	ae = 2
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	b4 = base.I32_wrap_i64(ba)
	af = 10
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&w)+uint32(_consts[63])))
	b5 = base.I32_wrap_i64(a9)
	ag = 18
	yf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	hA = x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ (ye ^ yf))))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[58])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[59])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[60])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[65])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[61])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[62])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[64])))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	yn = *(*int64)(unsafe.Add(a, uint32(nU<<(uint(k)%32))+uint32(_consts[63])))
	hB = hA ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ (ym ^ yn)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hB
	b6 = base.I32_wrap_i64(bg)
	yo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	yp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	yq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	yr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	ys = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	yt = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&w)+uint32(_consts[61])))
	yu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&w)+uint32(_consts[63])))
	hC = yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ (yu ^ yv))))))
	yw = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[64])))
	yx = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[58])))
	yy = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[59])))
	yz = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[60])))
	yA = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[65])))
	yB = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[61])))
	yC = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[63])))
	yD = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[62])))
	hD = hC ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ (yC ^ yD)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
	yE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&w)+uint32(_consts[63])))
	b7 = base.I32_wrap_i64(bf)
	yF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	yG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	yH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	yI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	yJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	yK = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&w)+uint32(_consts[61])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	hE = yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ (yK ^ yL))))))
	yM = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[63])))
	yN = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[64])))
	yO = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[58])))
	yP = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[59])))
	yQ = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[60])))
	yR = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[65])))
	yS = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[62])))
	yT = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[61])))
	hF = hE ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ (yS ^ yT)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	yU = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&w)+uint32(_consts[61])))
	yV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	b8 = base.I32_wrap_i64(be)
	yW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&w)+uint32(_consts[63])))
	b9 = base.I32_wrap_i64(bd)
	yX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	yY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	yZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	y0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	y1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	hG = yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ (y0 ^ y1))))))
	y2 = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[61])))
	y3 = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[62])))
	y4 = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[63])))
	y5 = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[64])))
	y6 = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[58])))
	y7 = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[59])))
	y8 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[65])))
	y9 = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[60])))
	hH = hG ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ (y8 ^ y9)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hH
	za = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	zb = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&w)+uint32(_consts[61])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(af)%32))&w)+uint32(_consts[63])))
	ze = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	zh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	hI = za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ (zg ^ zh))))))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[65])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[61])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[62])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[63])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[64])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[58])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[60])))
	zp = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[59])))
	hJ = hI ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ (zo ^ zp)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hJ
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	zr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	zs = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&w)+uint32(_consts[61])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&w)+uint32(_consts[63])))
	zv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	zx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	hK = zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ (zw ^ zx))))))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[60])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[65])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[61])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[62])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[63])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[64])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[59])))
	zF = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[58])))
	hL = hK ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ (zE ^ zF)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hL
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	zI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	zJ = *(*int64)(unsafe.Add(a, uint32(b9<<(uint(k)%32)&w)+uint32(_consts[61])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&w)+uint32(_consts[63])))
	zM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	zN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	hM = zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ (zM ^ zN))))))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[59])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[60])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[65])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[61])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[62])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[63])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[58])))
	zV = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[64])))
	hN = hM ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ (zU ^ zV)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hN
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&w)+uint32(_consts[62])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&w)+uint32(_consts[63])))
	zY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ag)%32))&w)+uint32(_consts[64])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[58])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[59])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[60])))
	z2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[61])))
	z3 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[61])))
	z4 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&w)+uint32(_consts[61])))
	hO = zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ (z3 ^ z4)))))))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[62])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[63])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[64])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[58])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[59])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[60])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[61])))
	Ac = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[65])))
	hP = hO ^ (z5 ^ (z6 ^ (z7 ^ (z8 ^ (z9 ^ (Aa ^ (Ab ^ Ac)))))))
	*(*int64)(unsafe.Add(a, uint32(f))) = hP
	dN = cw + 8
	if dN != 16464 {
		cw = dN
		a9 = hO
		ba = hE
		bb = hC
		bc = hA
		bd = hM
		be = hK
		bf = hI
		bg = hG
		goto ah
	}
	if dL != 0 {
		goto ai
	}
	Ad = *(*int64)(unsafe.Add(a, uint32(B)))
	Ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ad ^ Ae ^ hP
	Af = *(*int64)(unsafe.Add(a, uint32(B)+8))
	Ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Af ^ Ag ^ hF
	Ah = *(*int64)(unsafe.Add(a, uint32(B)+16))
	Ai = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ah ^ Ai ^ hD
	Aj = *(*int64)(unsafe.Add(a, uint32(B)+24))
	Ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Aj ^ Ak ^ hB
	Al = *(*int64)(unsafe.Add(a, uint32(B)+32))
	Am = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Al ^ Am ^ hN
	An = *(*int64)(unsafe.Add(a, uint32(B)+40))
	Ao = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = An ^ Ao ^ hL
	Ap = *(*int64)(unsafe.Add(a, uint32(B)+48))
	Aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Ap ^ Aq ^ hJ
	Ar = *(*int64)(unsafe.Add(a, uint32(B)+56))
	As = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Ar ^ As ^ hH
aj:
	dU = dM - 1
	if dU != 0 {
		B = B - -64
		dM = dU
		goto ae
	}
	dW = J + cv
	cz = 0
	cA = K - cu
	goto aa
ac:
	base.MemoryCopy(m, dK+bT, J, cv)
	goto ad
af:
	g4 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hb ^ xZ
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hc ^ ha
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hd ^ g9
	he = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = he ^ g8
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hf ^ g7
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hg ^ g6
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hh ^ g5
	hi = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hr = hb
	hs = hc
	ht = hd
	hu = he
	hv = hf
	hw = hg
	hx = hh
	hy = hi
	hz = hi ^ g4
	goto ag
ai:
	bq = -64
ak:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dO = l0 + bq
	cx = -64
	dP = dO - cx
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	dQ = B + bq
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-cx))))
	dR = f + bq
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(dR-cx))))
	nY = nV ^ (nW ^ nX)
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(nY)
	cy = 65
	dS = dO + cy
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+cy))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR+cy))))
	n2 = nZ ^ (n0 ^ n1)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(n2)
	dT = bq + 2
	if dT != 0 {
		bq = dT
		goto ak
	}
	goto aj
Y:
	base.MemoryCopy(m, dK+bT, J, dV)
	goto Z
}
func Fn12008(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, al, g, J, am, d, K, B, e, r, an, L, N, C, D, O int32
	var P, ao, ap, Q, s, R, t, S, aq, ar, T, as, E, U, at, V int32
	var W, X, au, u, h, F, av, aw, Y, Z, ax, aa, ab, ay, i, j int32
	var k, l, n, az, v, w, aA, ac, aB, ad, x, aC, aD, ae, aE, aF int32
	var aG, af, aH, f, aI, G, aJ, aK, y, aL, ag, ah, aM, H, z, I int32
	var aN, A, aO, aP, aQ, aR, aS, o, aT, ai, aU, aV, aW, aX, aj, aY int32
	var p, q, aZ, ak, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	_ = a2
	c = 0
	al = m.G0
	g = al - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(J-6) <= 4294967293 {
		goto l
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K == 8 {
		goto m
	}
	T = K
n:
	if T&255 == 6 {
		goto o
	}
	E = 1
	m.StepsLeft = a - 1
	U = Fn690(m, d, E)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	V = U
q:
	u = 0
	h = V
d:
	F = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if av == 6 {
		goto r
	}
	Y = 4
	m.StepsLeft = a - 1
	Z = Fn690(m, F, Y)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if Z != 0 {
		aa = Z
		goto h
	}
	i = F
	j = 4
	k = Y
	l = 0
	n = 9
b:
	m.StepsLeft = a - 1
	Fn673(m, n, k, l, j, i)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a - 1
	w = Fn11775(m, u, h, 1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	ad = 0
	m.StepsLeft = a - 1
	x = Fn11785(m, l0+80, ad, 8986334, ad, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if x == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aF = Fn8436(m, w, x)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto u
	}
	f = 0
	if v == f {
		H = f
		z = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	G = Fn4506(m, aI, 8668721, 13)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		y = f
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(G)+8)))
	if aJ != 6 {
		y = f
		goto k
	}
	aK = *(*int32)(unsafe.Add(b, uint32(G)))
	y = aK + 16
k:
	aL = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	ag = Fn4506(m, aL, 8461965, 10)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		H = y
		z = f
		goto j
	}
	m.StepsLeft = a - 1
	ah = Fn11781(m, ag)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	H = y
	z = ah
j:
	m.StepsLeft = a - 1
	I = Fn11955(m, aa+16, H, x, w, z)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if I != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	Fn11780(m, z)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn8196(m, x)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7772(m, w)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = a - 1
	Fn672(m, 4, 5)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		i = c
		j = c
		k = c
		l = c
		n = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
p:
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[66]))
	if X == W {
		goto x
	}
	au = *(*int32)(unsafe.Add(b, uint32(X)+4))
	i = d
	j = 0
	k = E
	l = au + 16
	n = 5
	goto b
m:
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, _consts[66]))
	if e == 0 {
		u = B
		h = c
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if r == e {
		u = B
		h = c
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if an&1 != 0 {
		goto y
	}
	Q = r
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	R = base.B2i32(s == e)
	if s == e {
		t = R
		goto f
	}
	if s != 0 {
		Q = s
		goto z
	}
	t = R
f:
	S = t
A:
	if S != 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	T = ar
	goto n
y:
	L = *(*int32)(unsafe.Add(b, uint32(r)+272))
	if L == 0 {
		goto C
	}
	N = L + 1
	C = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = N - 1
	O = 0
	P = base.B2i32(D != O)
	if D == O {
		t = P
		goto f
	}
	ao = *(*int32)(unsafe.Add(b, uint32(r)+288))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+C)))
	if ap != e {
		N = D
		C = C + 4
		goto D
	}
	t = P
	goto f
C:
	S = 0
	goto A
B:
	aq = *(*int32)(unsafe.Add(b, uint32(d)))
	u = aq
	h = c
	goto d
o:
	as = *(*int32)(unsafe.Add(b, uint32(d)))
	V = as
	goto q
x:
	i = d
	j = 34
	k = E
	l = W
	n = 9
	goto b
h:
	if J == 4 {
		goto E
	}
	ab = l0 + 112
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if ay == 7 {
		v = ab
		goto i
	}
	i = ab
	j = 6
	k = 5
	l = 0
	n = 9
	goto b
r:
	aw = *(*int32)(unsafe.Add(b, uint32(F)))
	aa = aw
	goto h
E:
	v = 0
	goto i
s:
	ac = 0
	m.StepsLeft = a - 1
	Fn17415(m, ac, 2, 8719213, ac)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
t:
	aD = *(*int32)(unsafe.Add(b, _consts[8]))
	if aD != 0 {
		goto c
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn17415(m, ae, 2, 8873096, ae)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
u:
	af = 0
	m.StepsLeft = a - 1
	Fn17415(m, af, 2, 8428595, af)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
v:
	m.StepsLeft = a - 1
	A = Fn6284(m, 12976932)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aP = Fn7972(m, A, I)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aR = Fn6299(m, A, 115, 0, g+12)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	aT = *(*int32)(unsafe.Add(b, uint32(o)+24))
	if aT != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn4653(m, o+8)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	p = *(*int32)(unsafe.Add(b, uint32(aj)))
	m.StepsLeft = a - 1
	q = Fn4984(m, p&-8+24)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	ak = q + 16
	if p != 0 {
		goto G
	}
H:
	a0 = 0
	*(*uint8)(unsafe.Add(b, uint32(p+ak))) = uint8(a0)
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = 262
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = q
I:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
J:
	m.StepsLeft = a - 1
	a2 = Fn6285(m, A)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7965(m, I)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto w
g:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto J
F:
	ai = *(*int32)(unsafe.Add(b, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	aV = *(*int32)(unsafe.Add(b, uint32(ai)))
	m.StepsLeft = a - 1
	Fn784(m, o, aU, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto I
G:
	base.MemoryCopy(m, ak, aY, p)
	goto H
}
func Fn12042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, c, v, k, U, o, V, W, w, x, X, p, y, l, Y int32
	var Z, z, aa, ab, ac, q, ad, ae, A, af, ag, r, ah, ai, B, aj int32
	var ak, C, D, s, t, u, E, F, G, H, al, I, e, am, an, J int32
	var ao, K, ap, aq, ar, as, at, n, au, av, L, aw, g, ax, h, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, N, O, aJ, aK, P, d int32
	var aL, Q, aM, aN, R, aO, i, aP, aQ, aR, f, aS, aT, S, aU, aV int32
	var aW int32
	j = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-7) <= 4294967291 {
		goto j
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto k
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn690(m, o, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto f
	}
	s = o
	t = w
	u = 4
g:
	E = u
	F = s
	G = 9
	H = t
l:
	m.StepsLeft = b - 1
	Fn673(m, G, H, 0, E, F)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	I = 0
	m.StepsLeft = b - 1
	e = Fn11785(m, l0+80, I, 8986334, I, 3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	as = Fn11937(m, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
o:
	if n != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8196(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn17415(m, L, 2, 8589629, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
j:
	m.StepsLeft = b - 1
	Fn672(m, 3, 6)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		E = 0
		F = j
		G = v
		H = j
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if k == 3 {
		goto c
	}
	l = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch Y - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	z = 4
	m.StepsLeft = b - 1
	aa = Fn704(m, l, c+28, c+24, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	s = l
	t = z
	u = 28
	goto g
k:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	p = W
	goto f
e:
	if uint32(k) < 5 {
		goto c
	}
	q = l0 + 112
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ad == 4 {
		goto r
	}
	A = 5
	m.StepsLeft = b - 1
	af = Fn697(m, q, c+20, A)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		C = q
		D = A
		goto s
	}
t:
	if k != 6 {
		goto c
	}
	r = l0 + 128
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ah == 4 {
		goto u
	}
	B = 6
	m.StepsLeft = b - 1
	aj = Fn697(m, r, c+16, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	C = r
	D = B
s:
	s = C
	t = D
	u = 0
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	goto e
r:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
v:
	J = 0
	m.StepsLeft = b - 1
	Fn17415(m, J, 2, 8403227, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
h:
	m.StepsLeft = b - 1
	g = Fn8399(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	h = 0
	m.StepsLeft = b - 1
	ay = Fn7562(m, g, c+12, n, h, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		f = h
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aC = Fn12043(m, aA, e, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		f = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aH = Fn12044(m, aE, e, aF, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		f = h
		goto b
	}
	N = c + 8
	O = p + 16
	m.StepsLeft = b - 1
	aJ = Fn7567(m, g, 0, N, O, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn4984(m, P&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Q = d + 16
	m.StepsLeft = b - 1
	aM = Fn7567(m, g, Q, N, O, y)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(R+Q))) = uint8(aO)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aP != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4653(m, i+8)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
i:
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	m.StepsLeft = b - 1
	Fn8400(m, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11938(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8196(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	ap = Fn11936(m, K+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
	goto o
b:
	m.StepsLeft = b - 1
	Fn11989(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 2
	goto z
x:
	f = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn782(m, i, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12192(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, l, O, h, P, n, o, p, w, Q, R, S, T, x, U int32
	var V, W, q, d, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, y, ak, z, al, A, f, am, g, an, r, ao, B, ap, s int32
	var aq, C, D, E, ar, c, t, F, as, i, at, u, v, au, G, H int32
	var I, J, av, aw, ax, ay, az, aA, aB, aC, aD, aE, j, aF, aG, aH int32
	var k int32
	var K int64
	_, _ = ac, ai
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch L + 5 {
	case 0, 5:
		goto k
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if N == 0 {
		m.StepsLeft = b
		return -1
	}
k:
	l = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	switch O {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	Fn12187(m, l0, -2, 8430607)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
o:
	m.StepsLeft = b
	return k
d:
	goto o
h:
	j = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		k = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aG == 0 {
		l = j
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aH != 0 {
		l = j
		goto g
	}
	k = j
	goto d
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aC << 1
	m.StepsLeft = b - 1
	aD = Fn12193(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		k = -1
		goto d
	}
	goto h
m:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = ao << 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1073741824
	D = B - s
	if uint32(C) <= uint32(D) {
		goto q
	}
	E = D
r:
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + ap
	m.StepsLeft = b - 1
	t = Fn17500(m, aq, c+8, 1, c+4)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = as
t:
	m.G0 = c + 16
	if 0 < i {
		goto u
	}
	if i < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	m.StepsLeft = b
	return 0
l:
	h = l0 + 112
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	o = Fn17681(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	m.StepsLeft = b - 1
	p = Fn17681(m, n<<1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	if p != 0 {
		goto w
	}
	w = 0
x:
	if w == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = K
	m.StepsLeft = b - 1
	Q = Fn2097(m, h, 31)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17682(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn17682(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
z:
	m.StepsLeft = b - 1
	Fn12187(m, l0, -4, 8394575)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = -1
e:
	if g == -1 {
		k = -1
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if an != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U != -1 {
		goto A
	}
	if x != 0 {
		goto f
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ae != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn12194(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		f = -1
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ah != 0 {
		goto f
	}
	g = 0
	goto e
w:
	w = o
	goto x
y:
	m.StepsLeft = b - 1
	Fn17682(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn17682(m, o)
	a = m.M
	b = m.StepsLeft
	goto z
a:
	m.StepsLeft = b
	return 0
b:
	g = f
	goto e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	f = A
	goto b
f:
	m.StepsLeft = b - 1
	ai = Fn2096(m, h)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = base.B2i32(ak != -1)
	g = y
	goto e
A:
	if x == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	V = Fn12194(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		f = -1
		goto b
	}
	q = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d == q {
		f = q
		goto b
	}
	if uint32(d) <= 3 {
		goto E
	}
F:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) < 4 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y != 31 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Z != 139 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aa != 8 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 31 < uint32(ab) {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn2096(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	g = 0
	goto e
E:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if X != 0 {
		f = q
		goto b
	}
	goto F
C:
	base.MemoryCopy(m, z, e, d)
	goto D
q:
	E = C
	goto r
s:
	if t == 76 {
		goto G
	}
	F = t
H:
	*(*int32)(unsafe.Add(a, _consts[67])) = F
	i = -1
	goto t
G:
	F = 8
	goto H
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = at + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if uint32(u) < uint32(B) {
		s = u
		goto p
	}
	goto i
v:
	v = *(*int32)(unsafe.Add(a, _consts[67]))
	if v == 6 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	if G == 0 {
		goto K
	}
	I = G
L:
	if uint32(v) <= 76 {
		goto M
	}
	J = 0
N:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[69]))))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	ax = Fn17571(m, av+12189400, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12187(m, l0, -1, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto i
	}
	goto J
K:
	H = 30233424
	*(*int32)(unsafe.Add(a, _consts[68])) = H
	I = H
	goto L
M:
	J = v
	goto N
}
func Fn12941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, ev, c, bW, j, d, bX, k, G, aC, bY, ew, l, W, s, aD int32
	var aE, aF, ex, X, t, bZ, b0, ey, b1, H, aG, I, aH, aI, ez, aJ int32
	var eA, b2, b3, b4, aK, aL, eB, aM, eC, eD, Y, b5, eE, b6, b7, eF int32
	var b8, b9, aN, ca, cb, f, aO, cc, cd, ce, cf, cg, J, ch, Z, eG int32
	var ci, cj, K, aa, ck, cl, i, aP, cm, u, aQ, v, w, eH, eI, ab int32
	var cn, co, eJ, eK, eL, eM, cp, eN, eO, eP, cq, x, aR, cr, ac, ad int32
	var cs, y, eQ, ct, cu, cv, eR, cw, eS, eT, cx, eU, n, ae, z, aS int32
	var aT, aU, eV, af, A, cy, cz, eW, cA, L, aV, N, aW, aX, eX, aY int32
	var eY, cB, cC, cD, aZ, a0, eZ, a1, e0, e1, ag, cE, e2, cF, cG, e3 int32
	var cH, cI, a2, cJ, cK, g, a3, cL, cM, cN, cO, cP, O, cQ, ah, e4 int32
	var e5, o, ai, B, a4, a5, a6, e6, aj, C, cR, cS, e7, cT, P, a7 int32
	var Q, a8, a9, e8, ba, e9, cU, cV, cW, bb, bc, fa, bd, fb, fc, ak int32
	var cX, fd, cY, cZ, fe, c0, c1, be, c2, c3, h, bf, c4, c5, c6, c7 int32
	var c8, R, c9, al, ff, da, fg, am, db, fh, e int32
	var dc, S, an, dd, bg, bh, de, bi, df, bj, bk, fi, dg, fj, bl, dh int64
	var bm, di, dj, bn, bo, dk, D, dl, ao, dm, dn, do, dp, dq, bp, bq int64
	var br, dr, bs, ds, dt, du, dv, bt, dw, dx, dy, ap, aq, ar, dz, dA int64
	var dB, dC, dD, T, as, dE, bu, bv, dF, bw, dG, bx, by, fk, dH, fl int64
	var bz, dI, bA, dJ, dK, bB, bC, dL, E, dM, at, dN, dO, dP, dQ, dR int64
	var bD, bE, bF, dS, bG, dT, dU, dV, dW, bH, dX, dY, dZ, au, av, aw int64
	var d0, d1, d2, d3, d4, U, ax, d5, bI, bJ, d6, bK, d7, bL, bM, fm int64
	var d8, fn, bN, d9, bO, ea, eb, bP, bQ, ec, F, ed, ay, ee, ef, eg int64
	var eh, ei, bR, bS, bT, ej, bU, ek, el, em, en, bV, eo, ep, eq, az int64
	var aA, aB, er, es, et, eu int64
	var p, fo, fp, fq, fr, q, r, fs float64
	V = 0
	ev = m.G0
	c = ev - 128
	m.G0 = c
	bW = l1 + 32
	j = l2
	d = V
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = d + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if 9 < uint32((k-48)&255) {
		goto s
	}
	if d != 128 {
		goto t
	}
	G = 128
u:
	aC = j + 1
	if uint32(aC) < uint32(l3) {
		j = aC
		d = G
		goto r
	}
	bY = 0
	dc = 0
	ew = m.G0
	l = ew - 32
	m.G0 = l
	W = G + bY
	s = bY
	aD = W<<2 + 9632700
	aE = W<<3 + 9632728
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = c + s
	if uint32(c+G) <= uint32(aF) {
		goto w
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if ex != 48 {
		X = aF
		goto f
	}
	s = s + 1
	aD = aD - 4
	aE = aE - 8
	goto v
a:
	m.G0 = c + 128
	m.StepsLeft = a
	return e
s:
	if k != 46 {
		goto x
	}
	ci = j + 1
	if uint32(l3) <= uint32(ci) {
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if uint32((cj-58)&255) < 246 {
		goto g
	}
	K = j + 2
	aa = d
	ck = cj
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = 128
	if aa != cl {
		goto z
	}
	i = cl
A:
	if uint32(l3) <= uint32(K) {
		goto B
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	cm = K + 1
	if uint32((aP-48)&255) < 10 {
		K = cm
		aa = i
		ck = aP
		goto y
	}
	u = i + c
	aQ = aP
	v = d - i
	w = cm - 1
C:
	if aQ&223 != 69 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(bW))) = w
	ab = w + 1
	if uint32(l3) <= uint32(ab) {
		goto E
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	switch eP - 43 {
	case 0:
		cq = V
		goto h
	default:
		x = ab
		aR = V
	case 2:
		goto F
	}
G:
	if uint32(l3) <= uint32(x) {
		goto i
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if uint32((cr-58)&255) < 246 {
		goto i
	}
	ac = x + 1
	ad = 0
	cs = cr
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < 214748364 {
		goto I
	}
	y = ad
J:
	if uint32(l3) <= uint32(ac) {
		goto K
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cv = ac + 1
	if uint32((cu-48)&255) < 10 {
		ac = cv
		ad = y
		cs = cu
		goto H
	}
	eR = 1
	if aR != 0 {
		goto L
	}
	cw = y
M:
	m.StepsLeft = a - 1
	fr = Fn2354(m, c, u-c, cw+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eR)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fr
	m.StepsLeft = a - 1
	eS = Fn12943(m, l0, l1, cv-1, l3)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto e
	}
	e = eS
	goto a
t:
	*(*uint8)(unsafe.Add(b, uint32(bX))) = uint8(k)
	G = d + 1
	goto u
N:
	eG = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eG)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = p
	e = aC
	goto a
O:
	t = G - s
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = X + t
	b0 = bZ - 1
	if uint32(X) < uint32(b0) {
		goto Q
	}
R:
	if t == 0 {
		p = float64(0)
		goto b
	}
	b1 = W - s
	if 309 < b1 {
		p = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if b1 < -323 {
		p = float64(0)
		goto b
	}
	H = X
	S = dc
	aG = t
	I = s - W
	aH = aD
	aI = aE
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(bZ) <= uint32(H))|base.B2i32(1844674407370955160 < uint64(S)) == 0 {
		goto T
	}
	if aG != 0 {
		goto U
	}
	an = S
	dd = 0
V:
	b2 = 0 - I
	if an == 0 {
		goto W
	}
	bg = an
	bh = dc
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bg < 0 {
		bi = bh
		goto j
	}
	de = 1
	bg = bg << (uint(de) % 64)
	bh = bh + de
	goto X
f:
	goto O
w:
	X = c
	goto f
Q:
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if ey == 48 {
		t = t - 1
		goto P
	}
	goto R
b:
	m.G0 = l + 32
	goto N
T:
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aJ = 1
	H = H + aJ
	S = S*10 + base.I64_extend_i32_u(ez-48)&255
	aG = aG - aJ
	I = I + aJ
	aH = aH - 4
	aI = aI - 8
	goto S
U:
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	an = S + base.I64_extend_i32_u(base.B2i32(52 < uint32(eA)))
	dd = 4
	goto V
j:
	if b2 < -348 {
		p = float64(0)
		goto b
	}
	df = bi & 4294967295
	bj = dd << (uint(df) % 64)
	bk = an << (uint(df) % 64)
	b3 = base.I32_wrap_i64(bi)
	b4 = 8
	aK = l + b4
	aL = 0
	*(*int32)(unsafe.Add(b, uint32(aK)+12)) = aL
	eB = base.I32_div_s(b2+348, b4)
	aM = eB << 4
	eC = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[70]))))
	*(*int32)(unsafe.Add(b, uint32(aK)+8)) = eC
	fi = *(*int64)(unsafe.Add(b, uint32(aM)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(aK))) = fi
	eD = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[72]))))
	*(*int32)(unsafe.Add(b, uint32(l+28))) = eD
	dg = *(*int64)(unsafe.Add(b, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(l)+28))
	if I == aL-Y {
		goto Y
	}
	b5 = 0 - (Y + I)
	if uint32(b5) <= 7 {
		goto Z
	}
	b6 = aL
	bl = 0
aa:
	if 19-t < b5 {
		goto ab
	}
	dh = bj
ac:
	bm = 32
	di = bl * (bk & 4294967295)
	dj = 2147483648
	bn = bl*int64(uint64(bk)>>(uint(bm)%64)) + int64(uint64(di)>>(uint(bm)%64)) + int64(uint64(di&dj+dj)>>(uint(bm)%64))
	bo = dh
	b7 = b6 - b3 - -64
ad:
	eF = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if bo == 0 {
		goto ae
	}
	dk = 9
af:
	D = 32
	dl = int64(uint64(bn) >> (uint(D) % 64))
	ao = 4294967295
	dm = dg & ao
	dn = dl * dm
	do = int64(uint64(dg) >> (uint(D) % 64))
	dp = bn & ao
	dq = dp * do
	bp = int64(uint64(dn)>>(uint(D)%64)) + dl*do + int64(uint64(dq)>>(uint(D)%64)) + int64(uint64(dn&ao+int64(uint64(dp*dm)>>(uint(D)%64))+dq&ao+2147483648)>>(uint(D)%64))
	if bp == 0 {
		goto ag
	}
	bq = bp
	br = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bq < 0 {
		bs = br
		goto k
	}
	dr = 1
	bq = bq << (uint(dr) % 64)
	br = br + dr
	goto ah
W:
	bi = 64
	goto j
Y:
	bn = bk
	bo = bj
	b7 = 0 - b3
	goto ad
Z:
	fj = *(*int64)(unsafe.Add(b, uint32(aI-Y<<3)))
	eE = *(*int32)(unsafe.Add(b, uint32(aH-Y<<2)))
	b6 = eE
	bl = fj
	goto aa
ab:
	dh = bj + 4
	goto ac
ae:
	dk = 8
	goto af
k:
	ds = bs & 4294967295
	dt = (dk + bo) << (uint(ds) % 64)
	du = bp << (uint(ds) % 64)
	b8 = b7 + eF
	b9 = base.I32_wrap_i64(bs)
	aN = b8 - b9
	ca = aN + 1202
	if uint32(ca) <= uint32(aN+128) {
		goto ai
	}
	cb = 0
aj:
	if -1086 < aN - -64 {
		goto ak
	}
	f = cb
al:
	if 3 < uint32(f) {
		goto am
	}
	dv = base.I64_extend_i32_u(4 - f)
	bt = int64(uint64(du) >> (uint(dv) % 64))
	dw = dt>>(uint(dv)%64) + 9
	aO = 60
an:
	cc = 4
	if uint32(cc) <= uint32(f) {
		goto ao
	}
	cd = f
ap:
	ce = 4
	if uint32(f) <= uint32(ce) {
		goto aq
	}
	cf = f
ar:
	cg = 1
	dx = base.I64_extend_i32_u(aO)
	dy = -1
	J = b8 + cd + cf - b9 - f<<(uint(cg)%32) + 1198
	ap = int64(uint64(bt)>>(uint(dx)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aO-cg))%64)+dw) <= uint64(bt&(dy<<(uint(dx)%64)^dy)<<3)))
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(ap) {
		goto at
	}
	ch = J - 1074
	if 971 < ch {
		p = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if ch < -1074 {
		p = float64(0)
		goto b
	}
	Z = J
	aq = ap
	ar = base.I64_extend_i32_u(J+1) << 52
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = aq & 4503599627370496
	if base.B2i32(Z-1074 < -1073)|base.B2i32(dz != 0) == 0 {
		goto av
	}
	dA = 0
	if dz == dA {
		goto aw
	}
	dB = ar
ax:
	if Z != 0 {
		goto ay
	}
	dC = dB
az:
	p = base.F64_reinterpret_i64(aq&4503599627370495 | dC)
	goto b
ag:
	bs = 64
	goto k
ai:
	cb = ca
	goto aj
ak:
	f = 53
	goto al
am:
	bt = du
	dw = dt
	aO = 64 - f
	goto an
ao:
	cd = cc
	goto ap
aq:
	cf = ce
	goto ar
at:
	J = J + 1
	ap = int64(uint64(ap) >> 1)
	goto as
av:
	Z = Z - 1
	aq = aq << 1
	ar = ar - 4503599627370496
	goto au
aw:
	dB = dA
	goto ax
ay:
	dC = ar
	goto az
i:
	da = x - 1
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	m.StepsLeft = a - 1
	fs = Fn2354(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fs
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	if fg == aQ&255 {
		goto aA
	}
	am = x - 2
aB:
	m.StepsLeft = a - 1
	db = Fn12936(m, l0, bW, am, l3)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = am
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = db - am
	e = db
	goto a
B:
	d4 = 0
	e5 = m.G0
	o = e5 - 32
	m.G0 = o
	ai = i + (d - i)
	B = 0
	a4 = ai<<2 + 9632700
	a5 = ai<<3 + 9632728
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = c + B
	if uint32(c+i) <= uint32(a6) {
		goto aD
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if e6 != 48 {
		aj = a6
		goto l
	}
	B = B + 1
	a4 = a4 - 4
	a5 = a5 - 8
	goto aC
g:
	cx = 0
	dD = 0
	eU = m.G0
	n = eU - 32
	m.G0 = n
	ae = d + cx
	z = cx
	aS = ae<<2 + 9632700
	aT = ae<<3 + 9632728
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = c + z
	if uint32(c+d) <= uint32(aU) {
		goto aF
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if eV != 48 {
		af = aU
		goto m
	}
	z = z + 1
	aS = aS - 4
	aT = aT - 8
	goto aE
x:
	u = bX
	aQ = k
	v = V
	w = j
	goto C
z:
	*(*uint8)(unsafe.Add(b, uint32(aa+c))) = uint8(ck)
	i = aa + 1
	goto A
D:
	m.StepsLeft = a - 1
	fo = Fn2354(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fo
	m.StepsLeft = a - 1
	eH = Fn12943(m, l0, l1, w, l3)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		e = eH
		goto a
	}
e:
	m.StepsLeft = a
	return 0
E:
	cn = 1
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = cn
	co = 0
	m.StepsLeft = a - 1
	eJ = Fn12926(m, l0, w, cn)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto e
	}
	if eJ != 0 {
		e = co
		goto a
	}
	m.StepsLeft = a - 1
	fp = Fn2354(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fp
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	eL = Fn12930(m, l0)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto e
	}
	if eL != 0 {
		e = co
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = cp
	eN = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = eN - cp
	eO = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = eO
	e = ab
	goto a
h:
	x = w + 2
	aR = cq
	goto G
F:
	cq = 1
	goto h
I:
	y = ad*10 + cs&255 - 48
	goto J
K:
	eQ = 1
	if aR != 0 {
		goto aG
	}
	ct = y
aH:
	m.StepsLeft = a - 1
	fq = Fn2354(m, c, u-c, ct+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eQ)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fq
	e = l3
	goto a
aG:
	ct = 0 - y
	goto aH
L:
	cw = 0 - y
	goto M
aI:
	e4 = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(e4)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = q
	e = j
	goto a
aJ:
	A = d - z
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = af + A
	cz = cy - 1
	if uint32(af) < uint32(cz) {
		goto aL
	}
aM:
	if A == 0 {
		q = float64(0)
		goto c
	}
	cA = ae - z
	if 309 < cA {
		q = math.Float64frombits(uint64(0x7ff0000000000000))
		goto c
	}
	if cA < -323 {
		q = float64(0)
		goto c
	}
	L = af
	T = dD
	aV = A
	N = z - ae
	aW = aS
	aX = aT
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(cy) <= uint32(L))|base.B2i32(1844674407370955160 < uint64(T)) == 0 {
		goto aO
	}
	if aV != 0 {
		goto aP
	}
	as = T
	dE = 0
aQ:
	cB = 0 - N
	if as == 0 {
		goto aR
	}
	bu = as
	bv = dD
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bu < 0 {
		bw = bv
		goto n
	}
	dF = 1
	bu = bu << (uint(dF) % 64)
	bv = bv + dF
	goto aS
m:
	goto aJ
aF:
	af = c
	goto m
aL:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(cz))))
	if eW == 48 {
		A = A - 1
		goto aK
	}
	goto aM
c:
	m.G0 = n + 32
	goto aI
aO:
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aY = 1
	L = L + aY
	T = T*10 + base.I64_extend_i32_u(eX-48)&255
	aV = aV - aY
	N = N + aY
	aW = aW - 4
	aX = aX - 8
	goto aN
aP:
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	as = T + base.I64_extend_i32_u(base.B2i32(52 < uint32(eY)))
	dE = 4
	goto aQ
n:
	if cB < -348 {
		q = float64(0)
		goto c
	}
	dG = bw & 4294967295
	bx = dE << (uint(dG) % 64)
	by = as << (uint(dG) % 64)
	cC = base.I32_wrap_i64(bw)
	cD = 8
	aZ = n + cD
	a0 = 0
	*(*int32)(unsafe.Add(b, uint32(aZ)+12)) = a0
	eZ = base.I32_div_s(cB+348, cD)
	a1 = eZ << 4
	e0 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[70]))))
	*(*int32)(unsafe.Add(b, uint32(aZ)+8)) = e0
	fk = *(*int64)(unsafe.Add(b, uint32(a1)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(aZ))) = fk
	e1 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[72]))))
	*(*int32)(unsafe.Add(b, uint32(n+28))) = e1
	dH = *(*int64)(unsafe.Add(b, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(n)+28))
	if N == a0-ag {
		goto aT
	}
	cE = 0 - (ag + N)
	if uint32(cE) <= 7 {
		goto aU
	}
	cF = a0
	bz = 0
aV:
	if 19-A < cE {
		goto aW
	}
	dI = bx
aX:
	bA = 32
	dJ = bz * (by & 4294967295)
	dK = 2147483648
	bB = bz*int64(uint64(by)>>(uint(bA)%64)) + int64(uint64(dJ)>>(uint(bA)%64)) + int64(uint64(dJ&dK+dK)>>(uint(bA)%64))
	bC = dI
	cG = cF - cC - -64
aY:
	e3 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if bC == 0 {
		goto aZ
	}
	dL = 9
a0:
	E = 32
	dM = int64(uint64(bB) >> (uint(E) % 64))
	at = 4294967295
	dN = dH & at
	dO = dM * dN
	dP = int64(uint64(dH) >> (uint(E) % 64))
	dQ = bB & at
	dR = dQ * dP
	bD = int64(uint64(dO)>>(uint(E)%64)) + dM*dP + int64(uint64(dR)>>(uint(E)%64)) + int64(uint64(dO&at+int64(uint64(dQ*dN)>>(uint(E)%64))+dR&at+2147483648)>>(uint(E)%64))
	if bD == 0 {
		goto a1
	}
	bE = bD
	bF = 0
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bE < 0 {
		bG = bF
		goto o
	}
	dS = 1
	bE = bE << (uint(dS) % 64)
	bF = bF + dS
	goto a2
aR:
	bw = 64
	goto n
aT:
	bB = by
	bC = bx
	cG = 0 - cC
	goto aY
aU:
	fl = *(*int64)(unsafe.Add(b, uint32(aX-ag<<3)))
	e2 = *(*int32)(unsafe.Add(b, uint32(aW-ag<<2)))
	cF = e2
	bz = fl
	goto aV
aW:
	dI = bx + 4
	goto aX
aZ:
	dL = 8
	goto a0
o:
	dT = bG & 4294967295
	dU = (dL + bC) << (uint(dT) % 64)
	dV = bD << (uint(dT) % 64)
	cH = cG + e3
	cI = base.I32_wrap_i64(bG)
	a2 = cH - cI
	cJ = a2 + 1202
	if uint32(cJ) <= uint32(a2+128) {
		goto a3
	}
	cK = 0
a4:
	if -1086 < a2 - -64 {
		goto a5
	}
	g = cK
a6:
	if 3 < uint32(g) {
		goto a7
	}
	dW = base.I64_extend_i32_u(4 - g)
	bH = int64(uint64(dV) >> (uint(dW) % 64))
	dX = dU>>(uint(dW)%64) + 9
	a3 = 60
a8:
	cL = 4
	if uint32(cL) <= uint32(g) {
		goto a9
	}
	cM = g
ba:
	cN = 4
	if uint32(g) <= uint32(cN) {
		goto bb
	}
	cO = g
bc:
	cP = 1
	dY = base.I64_extend_i32_u(a3)
	dZ = -1
	O = cH + cM + cO - cI - g<<(uint(cP)%32) + 1198
	au = int64(uint64(bH)>>(uint(dY)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(a3-cP))%64)+dX) <= uint64(bH&(dZ<<(uint(dY)%64)^dZ)<<3)))
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(au) {
		goto be
	}
	cQ = O - 1074
	if 971 < cQ {
		q = math.Float64frombits(uint64(0x7ff0000000000000))
		goto c
	}
	if cQ < -1074 {
		q = float64(0)
		goto c
	}
	ah = O
	av = au
	aw = base.I64_extend_i32_u(O+1) << 52
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d0 = av & 4503599627370496
	if base.B2i32(ah-1074 < -1073)|base.B2i32(d0 != 0) == 0 {
		goto bg
	}
	d1 = 0
	if d0 == d1 {
		goto bh
	}
	d2 = aw
bi:
	if ah != 0 {
		goto bj
	}
	d3 = d2
bk:
	q = base.F64_reinterpret_i64(av&4503599627370495 | d3)
	goto c
a1:
	bG = 64
	goto o
a3:
	cK = cJ
	goto a4
a5:
	g = 53
	goto a6
a7:
	bH = dV
	dX = dU
	a3 = 64 - g
	goto a8
a9:
	cM = cL
	goto ba
bb:
	cO = cN
	goto bc
be:
	O = O + 1
	au = int64(uint64(au) >> 1)
	goto bd
bg:
	ah = ah - 1
	av = av << 1
	aw = aw - 4503599627370496
	goto bf
bh:
	d2 = d1
	goto bi
bj:
	d3 = aw
	goto bk
bl:
	ff = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(ff)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = r
	e = K
	goto a
bm:
	C = i - B
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = aj + C
	cS = cR - 1
	if uint32(aj) < uint32(cS) {
		goto bo
	}
bp:
	if C == 0 {
		r = float64(0)
		goto d
	}
	cT = ai - B
	if 309 < cT {
		r = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if cT < -323 {
		r = float64(0)
		goto d
	}
	P = aj
	U = d4
	a7 = C
	Q = B - ai
	a8 = a4
	a9 = a5
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(cR) <= uint32(P))|base.B2i32(1844674407370955160 < uint64(U)) == 0 {
		goto br
	}
	if a7 != 0 {
		goto bs
	}
	ax = U
	d5 = 0
bt:
	cU = 0 - Q
	if ax == 0 {
		goto bu
	}
	bI = ax
	bJ = d4
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bI < 0 {
		bK = bJ
		goto p
	}
	d6 = 1
	bI = bI << (uint(d6) % 64)
	bJ = bJ + d6
	goto bv
l:
	goto bm
aD:
	aj = c
	goto l
bo:
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	if e7 == 48 {
		C = C - 1
		goto bn
	}
	goto bp
d:
	m.G0 = o + 32
	goto bl
br:
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ba = 1
	P = P + ba
	U = U*10 + base.I64_extend_i32_u(e8-48)&255
	a7 = a7 - ba
	Q = Q + ba
	a8 = a8 - 4
	a9 = a9 - 8
	goto bq
bs:
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ax = U + base.I64_extend_i32_u(base.B2i32(52 < uint32(e9)))
	d5 = 4
	goto bt
p:
	if cU < -348 {
		r = float64(0)
		goto d
	}
	d7 = bK & 4294967295
	bL = d5 << (uint(d7) % 64)
	bM = ax << (uint(d7) % 64)
	cV = base.I32_wrap_i64(bK)
	cW = 8
	bb = o + cW
	bc = 0
	*(*int32)(unsafe.Add(b, uint32(bb)+12)) = bc
	fa = base.I32_div_s(cU+348, cW)
	bd = fa << 4
	fb = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[70]))))
	*(*int32)(unsafe.Add(b, uint32(bb)+8)) = fb
	fm = *(*int64)(unsafe.Add(b, uint32(bd)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(bb))) = fm
	fc = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[72]))))
	*(*int32)(unsafe.Add(b, uint32(o+28))) = fc
	d8 = *(*int64)(unsafe.Add(b, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(o)+28))
	if Q == bc-ak {
		goto bw
	}
	cX = 0 - (ak + Q)
	if uint32(cX) <= 7 {
		goto bx
	}
	cY = bc
	bN = 0
by:
	if 19-C < cX {
		goto bz
	}
	d9 = bL
bA:
	bO = 32
	ea = bN * (bM & 4294967295)
	eb = 2147483648
	bP = bN*int64(uint64(bM)>>(uint(bO)%64)) + int64(uint64(ea)>>(uint(bO)%64)) + int64(uint64(ea&eb+eb)>>(uint(bO)%64))
	bQ = d9
	cZ = cY - cV - -64
bB:
	fe = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if bQ == 0 {
		goto bC
	}
	ec = 9
bD:
	F = 32
	ed = int64(uint64(bP) >> (uint(F) % 64))
	ay = 4294967295
	ee = d8 & ay
	ef = ed * ee
	eg = int64(uint64(d8) >> (uint(F) % 64))
	eh = bP & ay
	ei = eh * eg
	bR = int64(uint64(ef)>>(uint(F)%64)) + ed*eg + int64(uint64(ei)>>(uint(F)%64)) + int64(uint64(ef&ay+int64(uint64(eh*ee)>>(uint(F)%64))+ei&ay+2147483648)>>(uint(F)%64))
	if bR == 0 {
		goto bE
	}
	bS = bR
	bT = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bS < 0 {
		bU = bT
		goto q
	}
	ej = 1
	bS = bS << (uint(ej) % 64)
	bT = bT + ej
	goto bF
bu:
	bK = 64
	goto p
bw:
	bP = bM
	bQ = bL
	cZ = 0 - cV
	goto bB
bx:
	fn = *(*int64)(unsafe.Add(b, uint32(a9-ak<<3)))
	fd = *(*int32)(unsafe.Add(b, uint32(a8-ak<<2)))
	cY = fd
	bN = fn
	goto by
bz:
	d9 = bL + 4
	goto bA
bC:
	ec = 8
	goto bD
q:
	ek = bU & 4294967295
	el = (ec + bQ) << (uint(ek) % 64)
	em = bR << (uint(ek) % 64)
	c0 = cZ + fe
	c1 = base.I32_wrap_i64(bU)
	be = c0 - c1
	c2 = be + 1202
	if uint32(c2) <= uint32(be+128) {
		goto bG
	}
	c3 = 0
bH:
	if -1086 < be - -64 {
		goto bI
	}
	h = c3
bJ:
	if 3 < uint32(h) {
		goto bK
	}
	en = base.I64_extend_i32_u(4 - h)
	bV = int64(uint64(em) >> (uint(en) % 64))
	eo = el>>(uint(en)%64) + 9
	bf = 60
bL:
	c4 = 4
	if uint32(c4) <= uint32(h) {
		goto bM
	}
	c5 = h
bN:
	c6 = 4
	if uint32(h) <= uint32(c6) {
		goto bO
	}
	c7 = h
bP:
	c8 = 1
	ep = base.I64_extend_i32_u(bf)
	eq = -1
	R = c0 + c5 + c7 - c1 - h<<(uint(c8)%32) + 1198
	az = int64(uint64(bV)>>(uint(ep)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bf-c8))%64)+eo) <= uint64(bV&(eq<<(uint(ep)%64)^eq)<<3)))
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(az) {
		goto bR
	}
	c9 = R - 1074
	if 971 < c9 {
		r = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if c9 < -1074 {
		r = float64(0)
		goto d
	}
	al = R
	aA = az
	aB = base.I64_extend_i32_u(R+1) << 52
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = aA & 4503599627370496
	if base.B2i32(al-1074 < -1073)|base.B2i32(er != 0) == 0 {
		goto bT
	}
	es = 0
	if er == es {
		goto bU
	}
	et = aB
bV:
	if al != 0 {
		goto bW
	}
	eu = et
bX:
	r = base.F64_reinterpret_i64(aA&4503599627370495 | eu)
	goto d
bE:
	bU = 64
	goto q
bG:
	c3 = c2
	goto bH
bI:
	h = 53
	goto bJ
bK:
	bV = em
	eo = el
	bf = 64 - h
	goto bL
bM:
	c5 = c4
	goto bN
bO:
	c7 = c6
	goto bP
bR:
	R = R + 1
	az = int64(uint64(az) >> 1)
	goto bQ
bT:
	al = al - 1
	aA = aA << 1
	aB = aB - 4503599627370496
	goto bS
bU:
	et = es
	goto bV
bW:
	eu = aB
	goto bX
aA:
	am = da
	goto aB
}
func Fn13100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, D, c, E, F, u, G, p, v, H, I, J, q, o, w int32
	var K, L, x, y, r, N, O, P, s, i, j, Q, z, R, f, S int32
	var T, k, U, V, g, W, X, Y, d, Z, aa, ab, h, ac, ad, ae int32
	var af, ag, A, B, l, n, ah, C, ai int32
	var aj, ak, al, am, an int64
	e = 0
	if l0 == e {
		c = e
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		c = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	c = D
d:
	if c == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch F - 2 {
	case 0:
		o = e
		goto c
	case 1:
		goto j
	case 2:
		goto k
	case 3, 5, 10, 15:
		goto e
	case 4, 13, 14:
		goto l
	case 6:
		goto m
	case 7, 11:
		goto n
	case 8, 12:
		goto o
	case 9:
		goto p
	case 16:
		goto q
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		o = e
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if G != 2 {
		o = e
		goto c
	}
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v == p {
		q = p
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if H != 13 {
		q = p
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	J = Fn12387(m, c, I)
	a = m.M
	b = m.StepsLeft
	q = J
f:
	o = q
c:
	m.StepsLeft = b - 1
	w = Fn13098(m, c, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	l = Fn17670(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4984(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	C = n + 16
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l+C))) = uint8(ai)
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	m.StepsLeft = b
	return 0
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	h = Fn4959(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ae = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(af)
	goto b
p:
	m.StepsLeft = b - 1
	d = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	am = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(ab)
	goto b
n:
	m.StepsLeft = b - 1
	g = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	al = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = al
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Y)
	goto b
m:
	m.StepsLeft = b - 1
	k = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 8389754676499669795
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	A = k
	goto g
k:
	m.StepsLeft = b - 1
	f = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+30)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aj = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(f)+22)) = ak
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	i = Fn17670(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4984(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	z = j + 16
	if i != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(R)
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if r == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn17670(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn13097(m, N, r, 5, 8480841)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = O
	goto g
r:
	x = 6
	goto s
h:
	goto e
w:
	base.MemoryCopy(m, z, s, i)
	goto x
t:
	base.MemoryCopy(m, C, B, l)
	goto u
}
func Fn13312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, x, aa, h, ab, y, z, ac, ad, i, ae, af, A, ag int32
	var ah, B, j, C, ai, k, aj, ak, r, al, am, s, an, ao, D, ap int32
	var l, aq, n, ar, as, E, at, F, au, av, G, aw, f, ax, H, I int32
	var t, u, J, K, ay, az, L, o, N, p, O, P, Q, aA, R, aB int32
	var aC, aD, S, v, T, aE, w, aF, aG, aH, aI, U, V, aJ, d, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, q, aT, W, aU, X, aV, aW, aX int32
	var e int32
	var g int64
	_, _ = ac, aB
	Y = m.G0
	c = Y - 80
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch Z {
	case 0:
		goto d
	case 1:
		goto h
	default:
	}
	m.StepsLeft = b - 1
	B = Fn4506(m, l1, l5, l6)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if ai&4 == 0 {
		s = C
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, k, ak, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if al&64 != 0 {
		s = k
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	s = k
e:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = 0
	m.StepsLeft = b - 1
	Fn3210(m, s, an, ao, c - -64, l4, l3, D, D)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if l == 0 {
		e = l
		goto b
	}
	if l == 8 {
		goto k
	}
	U = l
l:
	V = U & 255
	switch V - 2 {
	case 0, 1:
		goto m
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	Fn4670(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn5549(m, aP+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5531(m, l2, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if aT == q {
		e = q
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		e = q
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4936(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8732930, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c - -64
	m.StepsLeft = b - 1
	h = Fn4984(m, l6&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	y = h + 16
	if l6 != 0 {
		goto p
	}
q:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l6))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	ac = Fn3208(m, c+16, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ae&64 != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4936(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	if ah == 0 {
		goto j
	}
	e = -1
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	Fn4475(m, x, 8732838, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		e = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	base.MemoryCopy(m, y, l5, l6)
	goto q
o:
	m.StepsLeft = b - 1
	Fn4477(m, 8570882, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
	goto b
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	d = m.T0[aJ].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn5531(m, l2, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if E != 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, _consts[84]))
	f = au
v:
	if n != f {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		goto y
	}
	R = P
z:
	m.StepsLeft = b - 1
	aB = Fn4557(m, R, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	S = aD - 16
	v = 0
	if S == v {
		w = v
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		w = v
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	w = aE
g:
	m.StepsLeft = b - 1
	aF = Fn5541(m, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5531(m, l2, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = 0
	goto b
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	U = aI
	goto l
B:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if av&255 == 2 {
		goto C
	}
	G = 13448976
D:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aw
	goto v
t:
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if F != 0 {
		goto B
	}
	goto u
C:
	G = 13449024
	goto D
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ax&1 != 0 {
		goto E
	}
	L = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(o == f)
	if o == f {
		p = N
		goto c
	}
	if o != 0 {
		L = o
		goto F
	}
	p = N
c:
	O = p
G:
	if O == 0 {
		goto A
	}
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if H == 0 {
		goto H
	}
	I = H + 1
	t = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I - 1
	J = 0
	K = base.B2i32(u != J)
	if u == J {
		p = K
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+288))
	az = *(*int32)(unsafe.Add(a, uint32(ay+t)))
	if az != f {
		I = u
		t = t + 4
		goto I
	}
	p = K
	goto c
H:
	O = 0
	goto G
y:
	m.StepsLeft = b - 1
	Q = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = Q
	goto z
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(V == 3)
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto s
}
func Fn13351(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, P, b, Q, R, S, T, U, V, l, W, X, Y, Z, aa, ab int32
	var n, w, x, d, ac, o, h, ad, ae, af, ag, ah, y, z, p, A int32
	var ai, g, aj, e, B, ak, al, q, am, C, D, an, f, ao, ap, aq int32
	var r, i, E, j, ar, as, at, F, au, av, aw, ax, s, ay, G, t int32
	var az, k, aA, aB, aC, aD, aE, aF, aG, H, aH, aI, aJ, aK, aL, aM int32
	var aN, I, aO, J, aP, aQ, K, aR, u, aS, L, aT, aU, aV, aW, aX int32
	var aY int32
	var N, O int64
	v = 0
	P = m.G0
	b = P - 20704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 20688
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 20692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20696
	m.StepsLeft = c - 1
	R = Fn710(m, Q, 8937103, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	m.StepsLeft = c - 1
	U = Fn13352(m, T)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 8391215
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 4294967297
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	X = int32(uint32(W)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = l
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if Y&32 != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn6176(m)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
	ab = *(*int32)(unsafe.Add(a, _consts[96]))
	n = int32(uint32((aa|ab)&2) >> 1)
d:
	if n != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = b + 20648
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = x
	d = b + 40
	ac = m.G0
	o = ac - 16
	m.G0 = o
	m.StepsLeft = c - 1
	h = Fn2589(m, 27)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = h
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	if h != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto e
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 3 <= uint32(af) {
		goto p
	}
q:
	if h == 0 {
		goto e
	}
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b + 4232
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ah == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o + 12
f:
	m.G0 = o + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if y != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn13358(m, b+20616, b+20692, b+40, b+20648)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
t:
	m.StepsLeft = c - 1
	f = Fn12793(m, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	ap = Fn12798(m, f)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+108))
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if i != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	au = Fn13360(m, b+20628, f, r, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aw = Fn12799(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	s = Fn12398(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	m.StepsLeft = c - 1
	t = Fn12802(m, f, b+36, int32(uint32(G&65536)>>16), int32(uint32(G^-1)>>31), s)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+45)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aE
	if t != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn12796(m, f)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	m.StepsLeft = c - 1
	Fn13362(m, aL, aM, b+20636)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I != 0 {
		goto w
	}
	J = 8853302
x:
	m.StepsLeft = c - 1
	aP = Fn5028(m, J)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = aP
	aR = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = c - 1
	u = Fn13486(m, l1, aR, K, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 11201244
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(aU+25))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = s
b:
	m.G0 = b + 20704
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
j:
	n = 0
	goto d
k:
	n = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 8376
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 8375
	goto m
e:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ag == 0 {
		goto f
	}
	goto r
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 136
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8388622
	goto q
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	p = 0
	if z == p {
		g = p
		goto h
	}
	m.StepsLeft = c - 1
	A = Fn2588(m, 10553648, y, z)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		g = p
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = ai
h:
	if g == 0 {
		goto y
	}
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = g
	B = b + 4232
	if g != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ak == 0 {
		goto i
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if al == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 11201260
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	am = base.B2i32(g == q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	if g == q {
		goto B
	}
	C = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = C
	if g == q {
		goto D
	}
	D = B
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = D
	goto t
y:
	m.StepsLeft = c - 1
	Fn680(m, 3, 8627230, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
z:
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	goto A
B:
	C = x
	goto C
D:
	D = 0
	goto E
c:
	m.StepsLeft = c - 1
	Fn12796(m, f)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12408(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	E = 4096
	if uint32(E) <= uint32(i) {
		goto F
	}
	j = i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = i - j
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	m.StepsLeft = c - 1
	as = Fn13359(m, b+20628, f, r, b+20616, ar+j, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = j + F
	goto g
F:
	j = E
	goto G
v:
	m.StepsLeft = c - 1
	Fn12401(m, s)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if uint32(t) <= 4 {
		goto H
	}
	H = 8521167
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	m.StepsLeft = c - 1
	Fn6171(m, 0, 8507333, b)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12796(m, f)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[110])))
	H = aG
	goto I
w:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = aO
	goto x
}
func Fn13674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var l, c, af, n, d, o, p, ag, ah, q, r, ai, s, aj, t, ak int32
	var u, al, v, am, w, an, x, y, z, A, h, B, ao, ap, C, D int32
	var e, E, F, aq, ar, G, as, H, at, I, au, J, av, K, aw, L int32
	var ax, N, O, P, Q, i, R, ay, az, S, T, f, aA, U, aB, V int32
	var aC, W, aD, X, Y, j, aE, aF, Z, g, aG, aa, aH, ab, aI, ac int32
	var aJ, ad, ae, k, aK, aL int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch af - 8 {
	case 0:
		goto b
	default:
	case 8:
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	switch l - 2 {
	case 0:
		goto d
	default:
		goto a
	case 4:
		goto e
	}
b:
	switch l - 2 {
	case 0:
	default:
		goto a
	case 4:
		goto f
	}
	if c == 0 {
		goto a
	}
	D = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	P = l1
h:
	Q = D
	i = P
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = i + 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ay)
	S = Q - 1
	if S != 0 {
		Q = S
		i = i + 3
		goto i
	}
	goto a
f:
	if c == 0 {
		goto a
	}
	n = c & 3
	if 4 <= uint32(c) {
		goto j
	}
	z = l1
k:
	A = n
	h = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = h + 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ao)
	C = A - 1
	if C != 0 {
		A = C
		h = h + 4
		goto l
	}
	goto a
j:
	d = l1
	o = c & -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = d + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	q = 4
	r = d + q
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = d + 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ai)
	t = d + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = d + 10
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ak)
	v = d + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = d + 14
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	x = d + 16
	y = o - q
	if y != 0 {
		d = x
		o = y
		goto m
	}
	if n == 0 {
		goto a
	}
	z = x
	goto k
g:
	e = l1
	E = c & -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = e + 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	G = e + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = e + 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(as)
	I = e + 6
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = e + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(au)
	K = e + 9
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = e + 11
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aw)
	N = e + 12
	O = E - 4
	if O != 0 {
		e = N
		E = O
		goto n
	}
	if D == 0 {
		goto a
	}
	P = N
	goto h
d:
	if c == 0 {
		goto a
	}
	if c != 1 {
		goto o
	}
	k = l1
p:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aK)
	goto a
e:
	if c == 0 {
		goto a
	}
	if c != 1 {
		goto q
	}
	j = l1
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aE)
	m.StepsLeft = b
	return
q:
	T = c & -2
	f = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	U = f + 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	V = f + 8
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	W = f + 12
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aD)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aC)
	X = f + 16
	Y = T - 2
	if Y != 0 {
		T = Y
		f = X
		goto s
	}
	if c&1 == 0 {
		goto a
	}
	j = X
	goto r
o:
	Z = c & -2
	g = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aa = g + 4
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aH)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aG)
	ab = g + 6
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ac = g + 10
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aI)
	ad = g + 12
	ae = Z - 2
	if ae != 0 {
		Z = ae
		g = ad
		goto t
	}
	if c&1 == 0 {
		goto a
	}
	k = ad
	goto p
}
func Fn14027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, d, ah, O, ai, z, aj, ak, P, al, am, e, an, Q, ao int32
	var R, S, ap, T, A, aq, ar, as, at, U, r, au, B, C, D, V int32
	var av, aw, n, W, ax, s, ay, az, t, aA, aB, aC, f, g, aD, o int32
	var E, aE, h, aF, p, F, aG, i, aH, aI, j, q, X, aJ, aK, u int32
	var G, aL, aM, aN int32
	var aO, H, Y, v, aP, aQ, I, aR, aS, J, k, aT, aU, aV, aW, w float64
	var l, aX, aY, aZ, a0, x, Z, aa, ab, a1 float64
	var ac, ad, K, ae, L, af, ag, y int64
	N = 0
	c = m.G0
	d = c + -64
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto i
	}
	z = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 4 {
		goto j
	}
	P = 1
	m.StepsLeft = b - 1
	al = Fn697(m, z, c+-52, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		B = z
		C = 9
		D = P
		goto d
	}
k:
	e = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch an - 5 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	Q = 2
	m.StepsLeft = b - 1
	H = Fn700(m, e, Q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_ne(H, H) != 0 {
		goto n
	}
	Y = H
o:
	v = Y
	n = 0
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch W {
	case 0, 1:
		goto q
	case 2, 3, 4:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn680(m, 1, 8659287, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
m:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	v = float64(0)
	n = aw
	goto p
d:
	V = 0
	m.StepsLeft = b - 1
	Fn673(m, C, D, V, V, B)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	O = 2
	m.StepsLeft = b - 1
	Fn672(m, O, O)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		B = N
		C = 1
		D = N
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto k
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 10 {
		goto s
	}
	T = e
	A = R
t:
	switch A {
	case 0:
		U = 8596925
		goto h
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn668(m, A)
	a = m.M
	b = m.StepsLeft
	r = at
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn679(m, 2, 8578832, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = e
	C = 1
	D = Q
	goto d
l:
	aO = *(*float64)(unsafe.Add(a, uint32(e)))
	Y = aO
	goto o
s:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	A = ap
	goto t
h:
	r = U
	goto e
v:
	U = 8638543
	goto h
u:
	r = 8651226
	goto e
w:
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = as + 16
	goto e
x:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8404591, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8404611, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
c:
	if q == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4519(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = 0
	G = c + -48
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 6 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn732(m, l1, u, a1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = u + 1
	G = G + 8
	goto A
B:
	j = c + -48
	y = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = y
	q = 1
	goto c
r:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8540193, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	if n == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s = Fn4506(m, n, 8412026, 1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ay == 5 {
		goto E
	}
	m.StepsLeft = b - 1
	aQ = Fn4676(m, s)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = aQ
F:
	m.StepsLeft = b - 1
	t = Fn4506(m, n, 8408067, 1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aA == 5 {
		goto G
	}
	m.StepsLeft = b - 1
	aS = Fn4676(m, t)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = aS
H:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto B
	}
	f = c + -48
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	q = 1
	goto c
D:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8679214, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
E:
	aP = *(*float64)(unsafe.Add(a, uint32(s)))
	I = aP
	goto F
G:
	aR = *(*float64)(unsafe.Add(a, uint32(t)))
	J = aR
	goto H
C:
	switch W - 3 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	i = c + -48
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ag
	Z = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	m.StepsLeft = b - 1
	aa = Fn17583(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aa
	m.StepsLeft = b - 1
	ab = Fn17602(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(i))) = aa
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_neg(ab)
	q = 1
	goto c
J:
	h = c + -48
	L = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = L
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = L
	l = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aF = m.G0
	p = aF - 16
	m.G0 = p
	F = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if uint32(F) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(F) {
		goto L
	}
	m.StepsLeft = b - 1
	aG = Fn17581(m, l, p)
	a = m.M
	b = m.StepsLeft
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	a0 = Fn17603(m, aY, aZ, aG&1)
	a = m.M
	b = m.StepsLeft
	x = a0
f:
	m.G0 = p + 16
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = x
	q = 1
	goto c
I:
	g = c + -48
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	k = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aD = m.G0
	o = aD - 16
	m.G0 = o
	E = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(E) <= 1072243195 {
		goto M
	}
	if 2146435072 <= uint32(E) {
		goto N
	}
	m.StepsLeft = b - 1
	aE = Fn17581(m, k, o)
	a = m.M
	b = m.StepsLeft
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	aW = Fn17603(m, aU, aV, aE&1)
	a = m.M
	b = m.StepsLeft
	w = aW
g:
	m.G0 = o + 16
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = w
	q = 1
	goto c
M:
	if uint32(E) < 1044381696 {
		w = k
		goto g
	}
	m.StepsLeft = b - 1
	aT = Fn17603(m, k, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	w = aT
	goto g
N:
	w = base.F64_sub(k, k)
	goto g
K:
	if uint32(F) < 1044381696 {
		x = l
		goto f
	}
	m.StepsLeft = b - 1
	aX = Fn17603(m, l, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	x = aX
	goto f
L:
	x = base.F64_sub(l, l)
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn14172(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, B, f, C, D, E, aS, aT, aU, aV, aW, g, F, G, aX, H int32
	var j, I, J, K, h, k, u, aY, L, l, N, v, O, aZ, n, P int32
	var Q, w, R, S, a0, o, x, p, q, a1, T, r, U int32
	var a2, a3, a4, i, V, a5, a6, a7, c, d, W, X, s, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, a8, ak, al, a9, ba, am, bb int64
	var bc, y, an, ao, ap, aq, ar, as, bd, be, at, au, av, aw, t, ax int64
	var bf, bg, ay, bh, bi, az, bj, aA, aB, bk, bl, aC, bm, bn, aD, bo int64
	var aE, bp, bq, aF, br, bs, aG, bt, z, aH, aI, aJ, bu, bv, aK, bw int64
	var bx, aL, by, A, aM, bz, bA, aN, bB, bC, aO, bD, aP, aQ, e int64
	aR = m.G0
	B = 16
	f = aR - B
	m.G0 = f
	if uint32(l1) <= uint32(B) {
		if 9 <= uint32(l1) {
			a2 = *(*int64)(unsafe.Add(a, uint32(l0+l1-8)))
			a3 = *(*int64)(unsafe.Add(a, uint32(l3)+48))
			a4 = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			i = a2 ^ (a3 ^ a4 - l2)
			V = 0
			a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
			a6 = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			a7 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
			c = a5 ^ (a6 ^ a7 + l2)
			d = 32
			W = int64(uint64(c) >> (uint(d) % 64))
			X = int64(uint64(i) >> (uint(d) % 64))
			s = 4294967295
			Y = c & s
			Z = i & s
			aa = Y * Z
			ab = int64(uint64(aa)>>(uint(d)%64)) + Y*X
			ac = Z*W + ab&s
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = i*V + V*c + W*X + int64(uint64(ab)>>(uint(d)%64)) + int64(uint64(ac)>>(uint(d)%64))
			*(*int64)(unsafe.Add(a, uint32(f))) = aa&s | ac<<(uint(d)%64)
			ad = 56
			ae = 65280
			af = 40
			ag = 16711680
			ah = 24
			ai = 4278190080
			aj = 8
			a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
			ak = base.I64_extend_i32_u(l1) + (c<<(uint(ad)%64) | c&ae<<(uint(af)%64) | (c&ag<<(uint(ah)%64) | c&ai<<(uint(aj)%64)) | (int64(uint64(c)>>(uint(aj)%64))&ai | int64(uint64(c)>>(uint(ah)%64))&ag | (int64(uint64(c)>>(uint(af)%64))&ae | int64(uint64(c)>>(uint(ad)%64))))) + i + (a8 ^ c*i)
			al = (int64(uint64(ak)>>37) ^ ak) * 1609587791953885689
			e = int64(uint64(al)>>32) ^ al
		} else {
			if 4 <= uint32(l1) {
				a9 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
				ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
				C = base.I32_wrap_i64(l2)
				D = 16711935
				am = 32
				bb = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1-4))))
				bc = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				y = a9 ^ ba - (base.I64_extend_i32_u(base.I32_rotr(C&D, int32(8))|base.I32_rotr(C, int32(24))&D)<<(uint(am)%64) ^ l2) ^ (bb | bc<<(uint(am)%64))
				an = -6939452855193903323
				ao = (base.I64_rotl(y, int64(49)) ^ base.I64_rotl(y, int64(24)) ^ y) * an
				ap = (base.I64_extend_i32_u(l1) + int64(uint64(ao)>>35) ^ ao) * an
				e = int64(uint64(ap)>>28) ^ ap
			} else {
				if l1 != 0 {
					E = 1
					aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-E))))
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>(uint(E)%32))))))
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
					aW = *(*int32)(unsafe.Add(a, uint32(l3)))
					aq = base.I64_extend_i32_u(aS|(aT<<24|aU<<16)|l1<<8) ^ (l2 + base.I64_extend_i32_u(aV^aW))
					ar = (int64(uint64(aq)>>33) ^ aq) * -4417276706812531889
					as = (int64(uint64(ar)>>29) ^ ar) * 1609587929392839161
					e = int64(uint64(as)>>32) ^ as
				} else {
					bd = *(*int64)(unsafe.Add(a, uint32(l3)+56))
					be = *(*int64)(unsafe.Add(a, uint32(l3)+64))
					at = bd ^ be ^ l2
					au = (int64(uint64(at)>>33) ^ at) * -4417276706812531889
					av = (int64(uint64(au)>>29) ^ au) * 1609587929392839161
					e = int64(uint64(av)>>32) ^ av
				}
			}
		}
	} else {
		aw = base.I64_extend_i32_u(l1) * -7046029288634856825
		if 129 <= uint32(l1) {
			t = aw
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 128 {
					break
				}
				F = l0 + g
				G = l3 + g
				ax = 0
				aX = m.G0
				H = 16
				j = aX - H
				m.G0 = j
				bf = *(*int64)(unsafe.Add(a, uint32(F)+8))
				bg = *(*int64)(unsafe.Add(a, uint32(G)+8))
				ay = bf ^ (bg - l2)
				bh = *(*int64)(unsafe.Add(a, uint32(F)))
				bi = *(*int64)(unsafe.Add(a, uint32(G)))
				az = bh ^ (bi + l2)
				m.StepsLeft = b - 1
				Fn17700(m, j, ay, ax, az, ax)
				a = m.M
				b = m.StepsLeft
				bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
				m.G0 = j + H
				t = bj ^ az*ay + t
				g = g + 16
				continue
				break
			}
			aI = (int64(uint64(t)>>37) ^ t) * 1609587791953885689
			w = 16
			R = l0 + l1 - w
			S = l3 + 119
			aJ = 0
			a0 = m.G0
			o = a0 - w
			m.G0 = o
			bu = *(*int64)(unsafe.Add(a, uint32(R)+8))
			bv = *(*int64)(unsafe.Add(a, uint32(S)+8))
			aK = bu ^ (bv - l2)
			bw = *(*int64)(unsafe.Add(a, uint32(R)))
			bx = *(*int64)(unsafe.Add(a, uint32(S)))
			aL = bw ^ (bx + l2)
			m.StepsLeft = b - 1
			Fn17700(m, o, aK, aJ, aL, aJ)
			a = m.M
			b = m.StepsLeft
			by = *(*int64)(unsafe.Add(a, uint32(o)+8))
			m.G0 = o + w
			A = by ^ aL*aK
			x = int32(uint32(l1)>>4) - 8
			p = l0 + 128
			q = l3 + 3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if x != 0 {
					aM = 0
					a1 = m.G0
					T = 16
					r = a1 - T
					m.G0 = r
					bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
					bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
					aN = bz ^ (bA - l2)
					bB = *(*int64)(unsafe.Add(a, uint32(p)))
					bC = *(*int64)(unsafe.Add(a, uint32(q)))
					aO = bB ^ (bC + l2)
					m.StepsLeft = b - 1
					Fn17700(m, r, aN, aM, aO, aM)
					a = m.M
					b = m.StepsLeft
					bD = *(*int64)(unsafe.Add(a, uint32(r)+8))
					m.G0 = r + T
					U = 16
					A = bD ^ aO*aN + A
					x = x - 1
					p = p + U
					q = q + U
					continue
				}
				break
				break
			}
			aP = A + (int64(uint64(aI)>>32) ^ aI)
			aQ = (int64(uint64(aP)>>37) ^ aP) * 1609587791953885689
			e = int64(uint64(aQ)>>32) ^ aQ
		} else {
			I = 1
			J = l1 - I
			K = int32(uint32(J)>>(uint(I)%32)) & 2147483632
			aA = aw
			h = l3 + J&-32
			k = l0 + K
			u = K ^ -16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aB = 0
				aY = m.G0
				L = 16
				l = aY - L
				m.G0 = l
				bk = *(*int64)(unsafe.Add(a, uint32(k)+8))
				bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
				aC = bk ^ (bl - l2)
				bm = *(*int64)(unsafe.Add(a, uint32(k)))
				bn = *(*int64)(unsafe.Add(a, uint32(h)))
				aD = bm ^ (bn + l2)
				m.StepsLeft = b - 1
				Fn17700(m, l, aC, aB, aD, aB)
				a = m.M
				b = m.StepsLeft
				bo = *(*int64)(unsafe.Add(a, uint32(l)+8))
				m.G0 = l + L
				N = u + (l0 + l1)
				v = 16
				O = h + v
				aE = 0
				aZ = m.G0
				n = aZ - v
				m.G0 = n
				bp = *(*int64)(unsafe.Add(a, uint32(N)+8))
				bq = *(*int64)(unsafe.Add(a, uint32(O)+8))
				aF = bp ^ (bq - l2)
				br = *(*int64)(unsafe.Add(a, uint32(N)))
				bs = *(*int64)(unsafe.Add(a, uint32(O)))
				aG = br ^ (bs + l2)
				m.StepsLeft = b - 1
				Fn17700(m, n, aF, aE, aG, aE)
				a = m.M
				b = m.StepsLeft
				bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
				m.G0 = n + v
				z = bo ^ aD*aC + aA + (bt ^ aG*aF)
				P = 16
				Q = u + P
				if Q != 0 {
					aA = z
					h = h - 32
					k = k - P
					u = Q
					continue
				}
				break
				break
			}
			aH = (int64(uint64(z)>>37) ^ z) * 1609587791953885689
			e = int64(uint64(aH)>>32) ^ aH
		}
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn14357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, w, x, y, z, k, A, B, C, h, f, d, D, E int32
	var F, G, H, I, J, e, l, g, K, L, N, O, P, Q, R, S int32
	var n, T, U, V, o, W, X, i, Y, Z, p, aa, ab, q, ac, ad int32
	var ae, j, r, af, s, ag, ah, ai, t, aj, ak, al int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x&16 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	y = Fn14281(m, l2, b+12, b+8, l1+4)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = 1126769691
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 4
f:
	h = l0
	f = l1 - 1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != -1 {
		goto h
	}
	if l3 == 0 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ah = Fn14281(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = 15
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 1
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = al
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	B = Fn14281(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	goto f
a:
	m.StepsLeft = c
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) <= 1105 {
		goto i
	}
	if uint32(d+-8192) <= 1645 {
		goto j
	}
	if uint32(d-12032) <= 1245 {
		goto k
	}
	if uint32(d-19712) <= 21148 {
		goto l
	}
	if uint32(d-43776) <= 11427 {
		goto m
	}
	if uint32(d-63488) <= 523 {
		goto n
	}
	if 230 < uint32(d-65280) {
		e = 0
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[111]))))
	e = J
c:
	if uint32(e&255) < 161 {
		goto o
	}
	l = e - 32896
p:
	if uint32(e) < 41216 {
		goto q
	}
	g = l
r:
	if base.B2i32(uint32(g) <= 32896)&base.B2i32(8352 < uint32(g-128)) == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = S & 1
	if uint32(g) <= 127 {
		goto t
	}
	if n == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	ac = Fn14281(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ae
v:
	r = 8
	af = g<<(uint(r)%32) | int32(uint32(g&65280)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	s = j + 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
x:
	h = h + 4
	f = f - 1
	goto g
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[112]))))
	e = D
	goto c
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[113]))))
	e = E
	goto c
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[114]))))
	e = F
	goto c
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[115]))))
	e = G
	goto c
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[116]))))
	e = H
	goto c
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[117]))))
	e = I
	goto c
o:
	l = d
	goto p
q:
	g = d
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = L
	m.StepsLeft = c - 1
	Fn14528(m, d, 9254, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	m.StepsLeft = c - 1
	Q = Fn14281(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto x
	}
	goto b
t:
	if n == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	U = Fn14281(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = 15
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X & -2
	i = o + 1
z:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	s = i + 1
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = T
	goto z
u:
	m.StepsLeft = c - 1
	Y = Fn14281(m, l2, b+12, b+8, f+3)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = 14
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab | q
	j = p + q
	goto v
}
func Fn14373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, z, X, Y, j, k, l, c, Z, aa, ab, A, ac int32
	var ad, B, n, C, D, e, h, E, ae, g, f, F, o, p, q, G int32
	var H, r, s, t, u, I, J, v, K, L, N, O, P, af, ag, ah int32
	var ai, aj, ak, al, Q, am, an, i, w, x, R, S, T, ao, y int32
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	z = l1 << 1
	m.StepsLeft = b - 1
	X = Fn14281(m, l2, d+12, d+8, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		goto e
	}
	j = l0
	k = l1
	l = z - 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	j = j + 4
	k = k - 1
	l = l - 2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = i & 255
	if i&256 != 0 {
		goto m
	}
	R = x + 126
n:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(R)
	S = int32(uint32(i)>>8) & 255
	if uint32(S) < 95 {
		goto o
	}
	T = 177
p:
	ao = int32(uint32(S+511)>>1) + T
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	y = w + 2
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c) <= 1119 {
		goto q
	}
	if c == 8254 {
		goto r
	}
	if uint32(c+-8192) <= 4351 {
		goto s
	}
	if uint32(c-19968) <= 20991 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(c) < uint32(A) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(ac) <= uint32(c) {
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((c-A)<<1)+uint32(_consts[120]))))
	e = 0
	h = ad
b:
	switch c - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if c == 0 {
		goto x
	}
	if c == 165 {
		g = e
		f = 92
		goto a
	}
	if c != 8741 {
		goto y
	}
	g = e
	f = 8514
a:
	if g|base.B2i32(uint32(f) < 32896) != 0 {
		goto z
	}
	F = 0
A:
	if F == 0 {
		goto B
	}
	if 255 < uint32(f) {
		i = f
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(f)
	y = Q + 1
	goto d
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[121]))))
	e = 0
	h = Z
	goto b
r:
	g = 0
	f = 126
	goto a
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[122]))))
	e = 0
	h = aa
	goto b
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[123]))))
	e = 0
	h = ab
	goto b
h:
	B = 0
	n = c - 57344
	if 1879 < uint32(n) {
		e = B
		h = B
		goto b
	}
	C = 94
	D = base.I32_div_u_s(n&65535, C)
	e = 1
	h = D<<8 | (n - D*C) + 32545
	goto b
C:
	g = e
	f = h & 65535
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	y = E + 1
	goto d
w:
	g = e
	f = 8780
	goto a
v:
	g = e
	f = 8562
	goto a
u:
	g = e
	f = 8561
	goto a
D:
	g = e
	f = 8541
	goto a
y:
	if c == 65293 {
		goto D
	}
	if c != 65340 {
		goto C
	}
	g = e
	f = 8512
	goto a
z:
	F = f
	goto A
B:
	o = 84
	p = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o <= p {
		goto E
	}
	q = (o + p) >> 1
	G = q << 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[124]))))
	if uint32(c) < uint32(H) {
		goto F
	}
	if uint32(H) < uint32(c) {
		goto G
	}
	r = G + 11389922
H:
	if r != 0 {
		goto I
	}
	s = 388
	t = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s <= t {
		goto J
	}
	u = (s + t) >> 1
	I = u << 2
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[125]))))
	if uint32(c) < uint32(J) {
		goto K
	}
	if uint32(J) < uint32(c) {
		goto L
	}
	v = I + 11391794
M:
	if v == 0 {
		goto N
	}
	K = v
	L = 37665
O:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	O = 94
	P = base.I32_div_u_s(N, O)
	i = P<<8 + (N-P*O+L)&65535
	goto g
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag
	m.StepsLeft = b - 1
	Fn14528(m, c, 9261, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	m.StepsLeft = b - 1
	ak = Fn14281(m, l2, d+12, d+8, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto f
	}
	goto e
E:
	r = 0
	goto H
F:
	o = q
	goto i
G:
	p = q + 1
	goto i
I:
	K = r
	L = 11553
	goto O
J:
	v = 0
	goto M
K:
	s = u
	goto j
L:
	t = u + 1
	goto j
m:
	R = x - base.B2i32(uint32(x) < 96) + 32
	goto n
o:
	T = 113
	goto p
}
func Fn15117(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, ac, z, n, ad, g, o, ae, af, ag, A, h int32
	var e, p, q, ah, ai, r, B, C, s, aj, D, ak, al, E, am, an int32
	var ao, t, ap, aq, ar, d, i, u, as, at, F, G, H, au, I, J int32
	var K, av, v, L, aw, j, N, ax, O, ay, az, aA, w, aB, aC, aD int32
	var aE, f, k, x, P, aF, Q, R, S, aG, y, T, aH, l, U, aI int32
	var V, aJ, aK, aL, aM, W, aN, aO, X, aP, aQ int32
	var aR, aS, aT int64
	_, _, _ = ak, aK, aP
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 15
	m.StepsLeft = b - 1
	ab = Fn710(m, aa, 8762127, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	n = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if base.B2i32(z&1 == n)|base.B2i32(o <= n) == n {
		goto h
	}
	O = 0
	if z&1|base.B2i32(o <= O) == O {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	aK = Fn719(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = aM - 16
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aN
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = aT
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	aO = *(*int32)(unsafe.Add(a, _consts[127]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn528(m, aO, X, 8724200, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae&4 != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = A + 16
	e = 0
	p = A
	q = ag * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 0 {
		goto n
	}
	C = e
o:
	s = 24
	h = h + s
	e = C
	p = p + s
	q = q - s
	goto l
d:
	m.StepsLeft = b - 1
	am = Fn15110(m, c+16, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = aq
	i = 0
	u = ap
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if as&4 != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = at
	G = i
	H = d + 24
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au != 0 {
		goto s
	}
t:
	d = H
	i = G
	u = u - 1
	goto p
k:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = af
	goto d
m:
	if 2147483647 <= uint32(e) {
		goto j
	}
	E = e + 1
	goto d
u:
	aj = *(*int32)(unsafe.Add(a, _consts[127]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn528(m, aj, D, 8458203, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	goto u
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ai != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 0 {
		goto e
	}
	if uint32(e) < uint32(r) {
		goto v
	}
	B = e
w:
	C = B
	goto o
v:
	B = r
	goto w
q:
	F = i
	G = i + 1
	H = d + 16
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&65280 == 0 {
		j = d
		goto f
	}
	if I&255 == 10 {
		goto x
	}
	v = d
y:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	j = v
f:
	aR = *(*int64)(unsafe.Add(a, uint32(j)))
	N = ar + F<<4
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(N))) = aR
	goto t
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = J + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if av == 0 {
		j = K
		goto f
	}
	v = K
	goto y
i:
	m.StepsLeft = b - 1
	ay = Fn15110(m, c+16, o)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aC
	k = 0
	x = aD
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	P = f + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aF != 0 {
		goto A
	}
	V = k
B:
	f = f + (aB<<1&8 ^ 24)
	k = V
	x = x - 1
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&65280 == 0 {
		l = f
		goto g
	}
	if Q&255 == 10 {
		goto C
	}
	y = f
D:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
	l = y
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	U = aE + k<<4
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(U))) = aS
	V = k + 1
	goto B
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = R + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aG == 0 {
		l = S
		goto g
	}
	y = S
	goto D
}
func Fn15307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f, d, Q, k, c, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, E, j, af, F, ag, ah, ai, aj, G, ak, al, g int32
	var h, am, an, ao, ap, aq, p, ar, q, as, e, at, au, av, aw, i int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, H int32
	var aL, aM, aN, aO, aP, aQ, aR, I, aS, aT, aU, aV, aW, J, aX, K int32
	var r, L, s, t, u, n, N, v, w, aY, aZ, x, O, y, z, A int32
	var o, P, B, C, a0, a1 int32
	D = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = D
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f + -9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + -4
	m.StepsLeft = b - 1
	S = Fn710(m, R, 8897468, f+-48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if U == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa == 0 {
		goto k
	}
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ae != 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	G = c + 72
	m.StepsLeft = b - 1
	ak = Fn15294(m, l1, aj, G)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+60))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g-12))) = h
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g-8))) = h
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+38)))
	p = g - 24
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(g-52))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	q = g - 20
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	as = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = g - 88
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, as, e, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if base.B2i32(x == 0)|base.B2i32(x != O) != 0 {
		B = x
		C = O
		goto d
	}
	y = c + 33
	z = 8889517
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if o == 0 {
		B = o
		C = A
		goto d
	}
	P = 1
	if o == A {
		y = y + P
		z = z + P
		goto s
	}
	B = o
	C = A
d:
	if B-C != 0 {
		goto t
	}
e:
	m.StepsLeft = b - 1
	Fn4652(m, l1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = E
	j = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	F = af - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F == E {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4635(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto m
u:
	m.StepsLeft = b - 1
	Fn4374(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
n:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	goto q
r:
	i = g - 80
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if az == 0 {
		goto v
	}
w:
	aF = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto c
	}
	l = g - 74
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if H&1 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if aM&8 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aO = Fn15225(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aR = aQ | 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aR)
	if aO == 0 {
		goto c
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if aS == 7 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn15295(m, e, l1, I, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aW
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aX - 1
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if base.B2i32(r == K)|base.B2i32(r != L) != 0 {
		v = r
		w = L
		goto i
	}
	s = i + 1
	t = 8889517
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if n == 0 {
		v = n
		w = u
		goto i
	}
	N = 1
	if n == u {
		s = s + N
		t = t + N
		goto z
	}
	v = n
	w = u
i:
	if v-w == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn15286(m, aY, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
v:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	aD = Fn15254(m, e, aA, 2, aB, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	goto w
x:
	aN = H | 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aN)
	goto h
y:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn15295(m, e, l1, I, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn15286(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, g, h, d, o, p, k, F, G, i, H, I, j, J, f int32
	var K, L, N, O, P, q, Q, R, S, e, T, U, V, W, X, l int32
	var r, s, t, u, Y, Z, aa, v, ab, ac, w, ad, ae, x, af, ag int32
	var n, y, z, A, B, ah, ai, aj, C, ak, al, am, an, D, ao, ap int32
	E = m.G0
	c = E - 4368
	m.G0 = c
	g = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l1 + g
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	p = 0
	if base.B2i32(o == p)|base.B2i32(o == 47) == p {
		goto f
	}
	k = d + g
	if k <= g {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F != 46 {
		goto g
	}
	if d == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 2 {
		f = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if H != 46 {
		f = i
		goto c
	}
	if i < 2 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i - 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+I))))
	if J != 47 {
		j = j - 1
		goto h
	}
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	if ap != 0 {
		g = k + 1
		goto d
	}
	m.G0 = c + 4368
	m.StepsLeft = b
	return
f:
	d = d + 1
	goto e
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K <= d+f+2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(L+f))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+q+d))) = uint8(S)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, c+4224)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if ac&61440 != 40960 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 1
	if 201 <= w {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	x = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, e, c+112, 4096)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if uint32(x-4096) <= 4294963200 {
		goto n
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c+112+x))) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if am != 47 {
		goto o
	}
	D = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	m.StepsLeft = b - 1
	Fn15366(m, l0, c+112)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, O+P, h, d)
	goto k
b:
	m.StepsLeft = b
	return
l:
	W = *(*int32)(unsafe.Add(a, _consts[67]))
	if W == 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8674361
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8774127, c+96)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	if r == 0 {
		goto q
	}
	t = r
r:
	if uint32(l) <= 76 {
		goto s
	}
	u = 0
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[69]))))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	aa = Fn17571(m, Y+12189400, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aa
	if e != 0 {
		goto u
	}
	v = 8986334
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8456305
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8513139, c - -64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
q:
	s = 30233424
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	t = s
	goto r
s:
	u = l
	goto t
u:
	v = e
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 8674361
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8774127, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8674361
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8774127, c+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	y = *(*int32)(unsafe.Add(a, _consts[68]))
	if y == 0 {
		goto w
	}
	A = y
x:
	if uint32(n) <= 76 {
		goto y
	}
	B = 0
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[69]))))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	aj = Fn17571(m, ah+12189400, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aj
	if e != 0 {
		goto A
	}
	C = 8986334
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8604247
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8513139, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
w:
	z = 30233424
	*(*int32)(unsafe.Add(a, _consts[68])) = z
	A = z
	goto x
y:
	B = n
	goto z
A:
	C = e
	goto B
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = an + (d ^ -1)
	goto p
}
func Fn15430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, q, r, U, V, s, W, t, X, Y, Z, u, v, aa, ab int32
	var ac, ad, i, ae, af, ag, ah, w, ai, x, y, aj, z, ak, al, am int32
	var A, an, B, C, ao, j, ap, D, f, aq, k, ar, as, at, E, g int32
	var au, l, av, aw, ax, p, F, h, ay, n, az, aA, aB, G, aC, H int32
	var I, aD, J, aE, aF, aG, aH, K, e, o, L, N, aI, aJ, O, aK int32
	var P, Q, R, S, d int32
	T = m.G0
	c = T - 48
	m.G0 = c
	if 2 <= uint32(l2) {
		goto h
	}
	v = 0
i:
	if v == l2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[133]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = base.I32_div_u_s(aa, ab)
	if l2 == ac+1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+37)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+38)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+39)))
	if ae|af|ag|ah == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	w = Fn15619(m, l0, l2, c+47, c+40)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	switch x - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	m.StepsLeft = b - 1
	A = Fn15598(m, l0, l2, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto b
	}
	if l3 != 0 {
		goto m
	}
	B = l1
n:
	if l3 != 0 {
		goto o
	}
	C = 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	j = Fn15620(m, l0, c+28, c+36, B, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+72))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if au&32 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn15378(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(ao) < uint32(p) {
		goto r
	}
	if uint32(l1) < uint32(p) {
		goto s
	}
	H = 0
t:
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	J = Fn15622(m, l0, I, x, aD, p, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15621(m, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if J != 0 {
		d = J
		goto b
	}
c:
	if l3 != 0 {
		d = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[133]))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = base.I32_div_u_s(aG, aH)
	e = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e - 1
	if e == K+2 {
		e = o
		goto f
	}
	if 2 <= uint32(o) {
		goto u
	}
	R = 0
v:
	if R == o {
		e = o
		goto f
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e - S
	d = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
h:
	q = 2
	r = l2 - q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = base.I32_div_u_s(U, int32(5))
	s = 1
	W = base.I32_rem_u_s(r, V+s)
	t = r - W
	X = *(*int32)(unsafe.Add(a, _consts[133]))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = base.I32_div_u_s(X, Y)
	if t+s == Z {
		goto w
	}
	u = q
x:
	v = u + t
	goto i
w:
	u = 3
	goto x
j:
	d = 101
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if l3 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn15620(m, l0, c+32, c+36, l2, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn15621(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 78222
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8555764
	y = 11
	m.StepsLeft = b - 1
	Fn15322(m, y, 8774127, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = y
	goto b
m:
	B = 0
	goto n
o:
	C = 0
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D == 0 {
		d = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+72))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if aq&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn15378(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = j
	goto b
y:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = as - 1
	d = j
	goto b
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = aw - 1
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(F)+72))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if ay&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn15378(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 78274
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	G = 11
	m.StepsLeft = b - 1
	Fn15322(m, G, 8774127, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = G
	goto b
z:
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	az = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = aA - 1
	goto g
s:
	H = l3
	goto t
u:
	L = 3
	N = e - L
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = base.I32_div_u_s(aI, int32(5))
	O = 1
	aK = base.I32_rem_u_s(N, aJ+O)
	P = N - aK
	if P+O == K {
		goto A
	}
	Q = 2
B:
	R = Q + P
	goto v
A:
	Q = L
	goto B
}
func Fn15566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, H, I, J, K, L, N, p, O, P, Q, R, q int32
	var S, g, T, U, r, V, s, t, W, u, X, Y, v, Z, w, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj, h, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, au, j, x, c int32
	var av, y, z, aw, A, k, f, ax, B, l, C, n, o, ay, D, az int64
	var aA, aB int64
	_, _ = H, an
	E = m.G0
	d = E - 160
	m.G0 = d
	switch l1 - 1 {
	case 0:
		goto g
	default:
		c = 12
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 15:
		goto n
	case 19:
		goto o
	case 39:
		goto p
	case 42:
		goto q
	}
a:
	m.G0 = d + 160
	m.StepsLeft = b
	return c
p:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	c = x
	goto a
o:
	i = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == i {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, aq, d+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		j = 1
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(au)+8))
	j = base.B2i32(aA != aB)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	c = i
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int64(*(*int32)(unsafe.Add(a, uint32(ag)+8)))
	e = 0
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	if ah == e {
		goto r
	}
d:
	m.StepsLeft = b - 1
	h = Fn15333(m, az)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	an = Fn15358(m, am, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	c = e
	goto a
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	ae = Fn15352(m, 8514042, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	c = 0
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < 0 {
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if v == 0 {
		goto t
	}
	ab = w | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ab)
	c = 0
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 0 {
		goto u
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if t == 0 {
		goto v
	}
	Y = u | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(Y)
	c = 0
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N <= 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, O, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto x
	}
	y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	z = av + y - 1
	aw = base.I64_rem_s(z, y)
	A = z - aw
	k = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if A <= k {
		c = p
		goto a
	}
	f = int64(*(*int32)(unsafe.Add(a, uint32(d)+72)))
	ax = base.I64_rem_s(k, f)
	B = k + (ax ^ -1) + f
	l = A - 1
	C = l + f
	if C <= B {
		c = p
		goto a
	}
	n = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < l {
		goto z
	}
	o = l
A:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn17494(m, q, o, 0)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	g = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, q, 8986334, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = base.B2i32(g < 0)
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if U&base.B2i32(r == 27) != 0 {
		goto B
	}
	if g < 0 {
		s = r
		goto e
	}
	if g != 1 {
		goto f
	}
	D = o + f
	if C <= D {
		c = 0
		goto a
	}
	n = D
	goto y
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	c = 0
	goto a
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	c = 0
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		c = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
w:
	c = 0
	goto a
x:
	c = 1802
	goto a
f:
	c = 778
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	goto f
C:
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	s = V
	goto e
z:
	o = n
	goto A
u:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(W)>>2) & 1
	c = 0
	goto a
v:
	X = u & 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(X)
	c = 0
	goto a
s:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(Z)>>4) & 1
	c = 0
	goto a
t:
	aa = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aa)
	c = 0
	goto a
r:
	m.StepsLeft = b - 1
	ai = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		c = e
		goto a
	}
	goto d
	goto d
}
func Fn15734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, j, x, y, R, k, z, g, A, l, B, C, n, o, p int32
	var h, D, q, r, E, S, c, T, U, s, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, F, G, H, I, ah, ai, J, aj, ak, al int32
	var i, am, an, ao, ap, aq, t, ar, as, at, u, au, av, K, aw, d int32
	var v int32
	var ax, e, ay, L, N, O, P, f, az int64
	_, _, _, _ = aa, ac, ag, as
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	if l1 == w {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn17670(m, l1)
	a = m.M
	b = m.StepsLeft
	j = Q & 1073741823
	if uint32(j) < 2 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(x != 92)&base.B2i32(x != 47) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	if y <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[140]))
	k = R
	z = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(l == 0)|base.B2i32(l != B) != 0 {
		q = l
		r = B
		goto e
	}
	C = 1
	n = A + C
	o = l1 + C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	D = 1
	if h == p {
		n = n + D
		o = o + D
		goto k
	}
	q = h
	r = p
e:
	if q-r != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = S + 1
	v = g
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v
	if l4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12118600
	m.StepsLeft = b
	return 0
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 3
	az = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	v = d
	goto f
g:
	m.StepsLeft = b
	return 7
b:
	ah = *(*int32)(unsafe.Add(a, _consts[142]))
	if ah != 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	K = m.T0[av].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		d = K
		goto c
	}
h:
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn15333(m, base.I64_extend_i32_u(j+59))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[140]))
	ax = int64(*(*int32)(unsafe.Add(a, _consts[139])))
	m.StepsLeft = b - 1
	s = Fn15335(m, U, ax<<2+4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s == 0 {
		goto p
	}
	ag = 13453304
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(s+F<<2))) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, _consts[140])) = s
	G = 1
	*(*int32)(unsafe.Add(a, _consts[139])) = F + G
	H = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	ay = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	I = j + G
	if I != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	v = c
	goto f
l:
	E = z - 1
	if E != 0 {
		k = k + 4
		z = E
		goto j
	}
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	W = *(*int32)(unsafe.Add(a, _consts[142]))
	if W != 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
s:
	X = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 13453036
	ab = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = ab - Y
	ac = 13453072
	ad = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ad - 1
	goto t
q:
	base.MemoryCopy(m, H, l1, I)
	goto r
o:
	ai = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	J = m.T0[ai].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(ak) <= 55 {
		goto u
	}
v:
	L = *(*int64)(unsafe.Add(a, _consts[150]))
	if L <= 0 {
		goto i
	}
	N = int64(*(*uint32)(unsafe.Add(a, _consts[146])))
	O = base.I64_extend_i32_s(J)
	if L-O <= N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 0
i:
	al = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	i = m.T0[al].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[146]))
	t = ao + aq
	*(*int32)(unsafe.Add(a, _consts[146])) = t
	ar = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(ar) < uint32(t) {
		goto x
	}
y:
	as = 13453072
	at = *(*int32)(unsafe.Add(a, _consts[147]))
	u = at + 1
	*(*int32)(unsafe.Add(a, _consts[147])) = u
	au = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(u) <= uint32(au) {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = u
	d = i
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[149])) = 56
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
	P = *(*int64)(unsafe.Add(a, _consts[154]))
	if base.B2i32(P == 0)|base.B2i32(N < P-O) != 0 {
		goto i
	}
	goto h
x:
	*(*int32)(unsafe.Add(a, _consts[152])) = t
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 | 128
	goto n
}
func Fn15817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, z, j, A, k, p, l, q, d, r int64
	var e, B, C, D, s, E, F, G, H, I, f, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, n, ac, ad int32
	var ae, t, af, ag, ah, g, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, u, v, at, au, av, o, aw, ax, ay, w, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, x, aK, aL, y int32
	_, _, _, _, _, _, _ = F, O, Q, am, ao, aE, aG
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = base.I64_extend_i32_u(l1)
	if uint64(i) < uint64(h) {
		goto g
	}
	c = i + h + 10
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if B != 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D&16 != 0 {
		d = c
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = z + i
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	A = int64(*(*int32)(unsafe.Add(a, uint32(E)+128)))
	k = A + 1
	if uint64(k) < uint64(j) {
		goto i
	}
	if uint64(c) < uint64(k) {
		goto j
	}
	l = k
k:
	if uint64(j) < uint64(l) {
		goto l
	}
	q = j + 1
m:
	d = q
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = av - 8
	aw = *(*int32)(unsafe.Add(a, _consts[135]))
	if aw == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	w = Fn15335(m, o, d+9)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w != 0 {
		goto q
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[142]))
	if aA != 0 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aL = aK | x
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aL)
	m.StepsLeft = b
	return 7
g:
	c = h << 1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	m.StepsLeft = b - 1
	F = Fn15388(m, s, 8629379, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = I - 8
	p = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2 <= uint64(p) {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	if J != 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	W = V | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(W)
	m.StepsLeft = b
	return 18
a:
	m.StepsLeft = b
	return 0
u:
	*(*int64)(unsafe.Add(a, uint32(f))) = p - 1
	goto c
v:
	K = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 13453036
	P = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = P - L
	Q = 13453072
	R = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = R - 1
	goto w
j:
	l = c
	goto k
l:
	q = l
	goto m
d:
	m.StepsLeft = b
	return y
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	y = 0
	goto d
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if Y != 0 {
		y = 1
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[135]))
	if Z == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	n = Fn15333(m, d+9)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	ae = ad | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ae)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto B
	}
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ag != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ah - 8
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(r) {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, _consts[142]))
	if ai != 0 {
		goto E
	}
F:
	aq = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	m.StepsLeft = b
	return 7
z:
	*(*int64)(unsafe.Add(a, uint32(n))) = 1
	u = n + 8
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto G
	}
H:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto e
x:
	m.StepsLeft = b - 1
	aa = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto A
	}
	goto y
B:
	m.StepsLeft = b - 1
	Fn15453(m, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = r - 1
	goto f
E:
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 13453036
	an = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = an - ak
	ao = 13453072
	ap = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ap - 1
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u, at, v)
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 8
	goto e
o:
	m.StepsLeft = b - 1
	ax = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto r
	}
	goto p
s:
	aB = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 13453036
	aF = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = aF - aC
	aG = 13453072
	aH = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = aH - 1
	goto t
}
func Fn15837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, c, d, g, G, H, p, I, J, q, K, r, s, t, L int32
	var N, O, P, Q, R, S, T, u, v, w, i, j, k, U, V, x int32
	var l, y, n, h, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, z int32
	var aw, ax, A, ay, az, aA, aB int32
	var f, B, C, D, E int64
	_, _, _, _, _ = L, an, ap, aw, az
	o = 0
	F = m.G0
	c = F - 96
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == o {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if G != 0 {
		goto g
	}
	p = o
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10058
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10059
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	K = p | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(K)
	r = 12
	s = I + J*r
	t = s - r
	if l1 == q {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn15485(m, c+16, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8441983, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(A) {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	p = base.B2i32(H != 1)
	goto h
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	if R&96 != 0 {
		goto l
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	T = 181
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T)
	u = 1
	v = l3 - l2 + u
	w = l2 - u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	j = v - i
	k = w + i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[155]))))
	if V&i != 0 {
		v = j
		w = k
		goto m
	}
	x = 1
	l = l3 - x
	y = j + x
	B = base.I64_extend_i32_s(j) + 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B - 1
	n = 1
	h = y - n
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[155]))))
	if X&n != 0 {
		l = l - n
		y = h
		B = C
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn15347(m, d, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8192
	m.StepsLeft = b - 1
	aa = Fn15918(m, d, c+16, 1, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(ac) <= uint32(e) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(ad) <= uint32(e) {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(e) < uint32(af) {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = e
c:
	m.StepsLeft = b - 1
	Fn15910(m, l0, g, t, aa)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if av == 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10083
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	if l1 == z {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn15485(m, c+68, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8575055, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	if h != 0 {
		goto r
	}
s:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(Z)
	goto p
r:
	base.MemoryCopy(m, e, k, h)
	goto s
f:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if ah != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[142]))
	if aj != 0 {
		goto u
	}
v:
	ar = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = e
	goto c
t:
	m.StepsLeft = b - 1
	Fn15327(m, d, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
u:
	ak = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 13453036
	ao = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = ao - al
	ap = 13453072
	aq = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = aq - 1
	goto v
i:
	ay = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(ay)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10084
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10085
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	if l1 != 0 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(A)
	goto j
w:
	m.StepsLeft = b - 1
	az = Fn15485(m, c+16, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn15328(m, d, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15934(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, af, f, e, y, ag, o, z, A, ah, c, i, p, B, q, C int32
	var D, E, F, r, G, ai, aj, H, I, J, K, L, N, O, j, ak int32
	var al, s, t, u, P, am, an, Q, R, v, S, ao, ap, aq, T, ar int32
	var U, as, at, au, av, V, aw, W, ax, X, ay, az, Y, aA, aB, aC int32
	var Z, aD, d, aa, aE, aF, aG, aH, aI, aJ, aK, aL, ab, g, aM, w int32
	var aN, aO, ac, aP, h, aQ, k, aR, ad, aS, aT, aU, l, x, aV, aW int32
	var aX, aY, ae, aZ int32
	_, _ = ap, aN
	n = 0
	af = m.G0
	f = af - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == n {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = ag + 12
	z = -1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + 1
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != ah {
		o = o + 16
		z = A
		goto g
	}
	c = A
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 0 {
		goto i
	}
	r = n
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if G != 0 {
		goto k
	}
	I = i + 12
	J = i + 16
l:
	K = 13453428
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		v = K
		goto d
	}
	N = J
	O = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if r != ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = p
	t = al
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if u == P {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[156]))))
	if am != an {
		goto e
	}
p:
	Q = 1
	s = s + Q
	t = t + Q
	goto n
f:
	c = -32768
	goto h
i:
	q = p + 1
	C = B
	D = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (D + C&223) * -1640531535
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F != 0 {
		q = q + 1
		C = F
		D = E
		goto q
	}
	r = E
	goto j
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = base.I32_rem_u_s(r, ai)
	H = G + aj<<3
	I = H
	J = H + 4
	goto l
d:
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if S == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if ao == 0 {
		goto b
	}
	ap = base.B2i32(c == 1)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(aq+c<<4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if ar == 0 {
		goto r
	}
	W = e
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W)+201)))
	if ax != 0 {
		goto b
	}
	if c == 1 {
		goto t
	}
	X = 8526880
u:
	m.StepsLeft = b - 1
	ay = Fn15899(m, l0, 9, X, 0, T)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto v
	}
	d = Y
w:
	aa = c << 4
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aa+aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	m.StepsLeft = b - 1
	Fn15915(m, l0, 8921120, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+aa)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	ab = aL + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+112))
	w = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if aM <= w {
		goto x
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = w + ac
	aP = *(*int32)(unsafe.Add(a, uint32(g)+104))
	h = aP + w*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 101
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aR <= k {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = k + 1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+104))
	l = aU + k*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = 158
	x = k
A:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+83)))
	if aW != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if x < 0 {
		goto B
	}
	ae = x
C:
	m.StepsLeft = b - 1
	Fn15489(m, d, aX+ae*20, aQ, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
D:
	v = K
	goto d
e:
	R = O - 1
	if R != 0 {
		N = j
		O = R
		goto m
	}
	goto D
o:
	if u != 0 {
		goto p
	}
	v = j
	goto d
r:
	if c == 1 {
		goto E
	}
	U = 16
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	au = Fn15899(m, l0, U, as, at, T)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)+372))
	if aw == 0 {
		goto b
	}
	W = V
	goto s
E:
	U = 14
	goto F
a:
	m.StepsLeft = b
	return
t:
	X = 8526861
	goto u
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aA == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Z = Fn15486(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	d = Z
	goto w
G:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aC = aB | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aC)
	goto H
x:
	m.StepsLeft = b - 1
	aN = Fn15499(m, g, 101, c, 1, ab)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto y
z:
	ad = 0
	m.StepsLeft = b - 1
	aS = Fn15499(m, d, 158, c, ad, ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = aS
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ae = aY - 1
	goto C
}
func Fn16017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aS, f, aT, aU, aV, H, g, j, k, I, J, d, K, L, N int32
	var O, P, Q, R, S, T, U, r, s, V, W, t, X, Y, Z, aa int32
	var ab, ac, l, ad, u, n, v, ae, af, w, ag, ah, ai, x, aj, aW int32
	var aX, ak, al, am, an, ao, ap, aq, o, aY, aZ, y, z, A, ar, a0 int32
	var a1, as, at, B, au, C, h, av, a2, a3, D, p, aw, ax, ay, e int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, aJ, aK, G, aL int32
	var aM, aN, aO, aP, aQ, i, aR, q int32
	_ = a2
	c = 0
	aS = m.G0
	f = aS - 16
	m.G0 = f
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT)+33)))
	if aU&64 == c {
		q = c
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+43)))
	if aV != 0 {
		q = c
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if H != 0 {
		goto f
	}
	u = c
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ae != 0 {
		goto h
	}
	x = c
i:
	aj = *(*int32)(unsafe.Add(b, uint32(n)+68))
	if aj != 0 {
		goto j
	}
	al = n + 60
	am = n - -64
k:
	an = 13453428
	ao = *(*int32)(unsafe.Add(b, uint32(al)))
	if ao == 0 {
		B = an
		goto b
	}
	ap = ao
	aq = am
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(aq)))
	aY = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if x != aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(o)+12))
	y = aZ
	z = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if A == ar {
		goto n
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[156]))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[156]))))
	if a0 != a1 {
		goto d
	}
o:
	as = 1
	y = y + as
	z = z + as
	goto m
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return q
f:
	g = H
	j = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if k <= 0 {
		l = j
		goto e
	}
	I = k & 3
	J = 0
	if 4 <= uint32(k) {
		goto q
	}
	V = J
	W = j
r:
	t = g + V<<3 + 36
	X = I
	Y = W
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(t)))
	if 31 < Z {
		goto t
	}
	aa = int32(1) << (uint(Z) % 32)
u:
	ab = aa | Y
	ac = X - 1
	if ac != 0 {
		t = t + 8
		X = ac
		Y = ab
		goto s
	}
	l = ab
e:
	ad = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if ad != 0 {
		g = ad
		j = l
		goto p
	}
	u = l
	goto g
q:
	d = g + 60
	K = J
	L = j
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(d-24)))
	if 31 < N {
		goto w
	}
	O = int32(1) << (uint(N) % 32)
x:
	P = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if 31 < P {
		goto y
	}
	Q = int32(1) << (uint(P) % 32)
z:
	R = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if 31 < R {
		goto A
	}
	S = int32(1) << (uint(R) % 32)
B:
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	if 31 < T {
		goto C
	}
	U = int32(1) << (uint(T) % 32)
D:
	r = O | L | Q | S | U
	s = K + 4
	if k&2147483644 != s {
		d = d + 32
		K = s
		L = r
		goto v
	}
	if I == 0 {
		l = r
		goto e
	}
	V = s
	W = r
	goto r
w:
	O = -1
	goto x
y:
	Q = -1
	goto z
A:
	S = -1
	goto B
C:
	U = -1
	goto D
t:
	aa = -1
	goto u
h:
	af = ae
	w = v + 1
	ag = c
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = (ag + af&223) * -1640531535
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ai != 0 {
		af = ai
		w = w + 1
		ag = ah
		goto E
	}
	x = ah
	goto i
j:
	aW = *(*int32)(unsafe.Add(b, uint32(n)+56))
	aX = base.I32_rem_u_s(x, aW)
	ak = aj + aX<<3
	al = ak
	am = ak + 4
	goto k
b:
	au = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if au == 0 {
		q = u
		goto a
	}
	C = au
	h = u
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = av
	m.StepsLeft = a - 1
	a2 = Fn16047(m, l0, l1, C, f+12, av)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto G
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if D == 0 {
		i = h
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(D)+50)))
	if p == 0 {
		i = h
		goto c
	}
	aw = p & 3
	ax = *(*int32)(unsafe.Add(b, uint32(D)+4))
	ay = 0
	if 4 <= uint32(p) {
		goto H
	}
	aJ = ay
	aK = h
I:
	G = ax + aJ<<1
	aL = aw
	aM = aK
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*int16)(unsafe.Add(b, uint32(G))))
	if 31 < aN {
		goto K
	}
	aO = int32(1) << (uint(aN) % 32)
L:
	aP = aO | aM
	aQ = aL - 1
	if aQ != 0 {
		G = G + 2
		aL = aQ
		aM = aP
		goto J
	}
	i = aP
c:
	aR = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if aR != 0 {
		C = aR
		h = i
		goto F
	}
	q = i
	goto a
M:
	B = an
	goto b
d:
	at = ap - 1
	if at != 0 {
		ap = at
		aq = o
		goto l
	}
	goto M
n:
	if A != 0 {
		goto o
	}
	B = o
	goto b
G:
	m.StepsLeft = a
	return 0
H:
	e = ax
	az = ay
	aA = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*int16)(unsafe.Add(b, uint32(e))))
	if 31 < aB {
		goto O
	}
	aC = int32(1) << (uint(aB) % 32)
P:
	aD = int32(*(*int16)(unsafe.Add(b, uint32(e+2))))
	if 31 < aD {
		goto Q
	}
	aE = int32(1) << (uint(aD) % 32)
R:
	aF = int32(*(*int16)(unsafe.Add(b, uint32(e+4))))
	if 31 < aF {
		goto S
	}
	aG = int32(1) << (uint(aF) % 32)
T:
	aH = int32(*(*int16)(unsafe.Add(b, uint32(e+6))))
	if 31 < aH {
		goto U
	}
	aI = int32(1) << (uint(aH) % 32)
V:
	E = aC | aA | aE | aG | aI
	F = az + 4
	if p&65532 != F {
		e = e + 8
		az = F
		aA = E
		goto N
	}
	if aw == 0 {
		i = E
		goto c
	}
	aJ = F
	aK = E
	goto I
O:
	aC = -1
	goto P
Q:
	aE = -1
	goto R
S:
	aG = -1
	goto T
U:
	aI = -1
	goto V
K:
	aO = -1
	goto L
}
func Fn16146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, F, G, H, I, J, c, K, f, d, L, n, k, o, p int32
	var N, w, O, P, Q, x, R, S, y, q, T, U, V, W, g, z int32
	var X, Y, Z, A, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, B, at, r, h, au, av, aw, ax int32
	var i, C, s, ay, az, aA, aB, j, t, aC, D, aD, aE, aF, l, E int32
	_, _, _, _, _, _ = U, al, an, av, az, aD
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == u {
		goto c
	}
	c = v
d:
	if l1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC <= t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = aF + t*20
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(l))) = 9
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	I = Fn15486(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto d
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H = G | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H)
	goto h
a:
	m.StepsLeft = b
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn15995(m, K, f, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	if base.B2i32(d == n)|base.B2i32(f <= n) == n {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if T <= q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = W + q*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = 91
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	if X != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+104))
	as = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B = ar + as*20
	*(*int32)(unsafe.Add(a, uint32(B-4))) = d
	at = 247
	*(*uint8)(unsafe.Add(a, uint32(B-19))) = uint8(at)
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = r + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if au <= r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = ax + r*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = 14
o:
	C = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ay <= s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = aB + s*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 81
	m.StepsLeft = b
	return
i:
	k = l1 + 8
	o = d + 20
	p = u
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	w = Fn15520(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	x = Q
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	*(*uint8)(unsafe.Add(a, uint32(R+p))) = uint8(S)
	y = p + 1
	if f != y {
		k = k + 16
		o = o + 4
		p = y
		goto q
	}
	goto j
r:
	x = w
	goto s
k:
	m.StepsLeft = b - 1
	U = Fn15499(m, c, 91, l3, l2, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	if d == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+536))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aa) <= uint32(d) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ab) <= uint32(d) {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if !(uint32(d) < uint32(ad)) {
		ae = *(*int32)(unsafe.Add(a, uint32(e)+344))
		*(*int32)(unsafe.Add(a, uint32(d))) = ae
		*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
		goto b
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if af != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, _consts[142]))
	if ah != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
v:
	m.StepsLeft = b - 1
	Fn15327(m, e, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 13453036
	am = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = am - aj
	an = 13453072
	ao = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ao - 1
	goto x
n:
	m.StepsLeft = b - 1
	av = Fn15499(m, c, 14, h, l4, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn15499(m, c, 81, l2, l3, C)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	D = 0
	m.StepsLeft = b - 1
	aD = Fn15499(m, c, 9, D, l4, D)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn16212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, e, ad, f, ae, af, g, o, ag, ah, C, ai, aj, ak, h, al int32
	var D, am, an, ao, i, E, F, ap, aq, ar, as, d, j, t, G, u int32
	var H, at, I, v, J, w, x, K, au, av, aw, L, N, O, y, P int32
	var Q, R, p, S, T, U, c, ax, ay, z, az, V, aA, aB, q, r int32
	var A, k, W, X, aC, aD, aE, aF, l, n, Y, Z, aG, aH, aI, aJ int32
	var B, aa, aK, s, aL, aM, aN int32
	var ab int64
	_, _ = an, av
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if o&2 == 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ag != 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ah
c:
	al = *(*int32)(unsafe.Add(a, uint32(af)+160))
	if al < h {
		goto k
	}
	if l1 == 3 {
		goto l
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	q = aB
	r = f
d:
	A = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == A {
		l = A
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	X = 514
	if W&X != X {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aC != 1 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aD
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	Z = 514
	if Y&Z != Z {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aG != 1 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = aH
m:
	aa = 0
	if base.B2i32(B == aa)|base.B2i32(l == aa) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn15511(m, l, B, r, q)
	a = m.M
	b = m.StepsLeft
	ab = base.I64_extend_i32_u(base.B2i32(aK == 0))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aL&144 != 0 {
		goto n
	}
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(s))) = ab
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	if o&16 != 0 {
		goto o
	}
	if o&1 != 0 {
		h = 0
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn15446(m, g, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	h = aj
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o&1024 == 0 {
		h = C
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai + C
	goto c
b:
	m.StepsLeft = b
	return
k:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn15388(m, am, 8409383, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	F = 514
	if E&F != F {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if ap != 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aq
p:
	if d == 0 {
		goto a
	}
	if d == -1 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto j
	}
	t = d
	G = j
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G&255) < 192 {
		goto r
	}
	I = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = I + 1
	J = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if J < -64 {
		I = v
		goto s
	}
	w = v
	x = J
t:
	if x&255 != 0 {
		goto u
	}
v:
	if u == 0 {
		goto w
	}
j:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	av = Fn15388(m, au, 8529120, -1, K, -1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
i:
	if E&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn15340(m, i, 1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = ar
	goto p
w:
	if 192 <= uint32(j) {
		goto x
	}
	c = j
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax != c {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	if z&255 == c {
		goto B
	}
C:
	V = e + 12
	if c != int32(uint32(z)>>8)&255 {
		q = c
		r = V
		goto d
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aA)
	q = c
	r = V
	goto d
r:
	H = t + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	w = H
	x = at
	goto t
u:
	if w != -1 {
		t = w
		G = x
		u = u + 1
		goto q
	}
	goto v
x:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if N <= -65 {
		goto D
	}
	p = L
E:
	S = 65533
	if p&-2048 == 55296 {
		goto F
	}
	T = p
G:
	if uint32(p) < 128 {
		goto H
	}
	U = T
I:
	c = U
	goto y
D:
	O = N
	y = d + 2
	P = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O&63 | P<<6
	R = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if R < -64 {
		O = R
		y = y + 1
		P = Q
		goto J
	}
	p = Q
	goto E
F:
	T = S
	goto G
H:
	U = S
	goto I
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if c != ay {
		q = c
		r = f
		goto d
	}
	goto A
B:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(az)
	goto C
g:
	if W&1 != 0 {
		l = A
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn15340(m, k, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	l = aE
	goto e
h:
	if Y&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn15340(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	B = aI
	goto m
n:
	m.StepsLeft = b - 1
	Fn15387(m, s, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, j, C, D, d, k, E, l, F, G, H, I int32
	var J, n, K, L, o, N, p, g, O, q, P, Q, R, S, T, U int32
	var r, f, s, V, W, X, t, Y, Z, aa, e, ab, ac, ad, u, v int32
	var h, ae, af, w, i, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, x, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU int64
	_, _, _, _, _, _, _, _ = F, K, am, au, az, aI, aL, aR
	y = m.G0
	c = y - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 104
	m.StepsLeft = b - 1
	A = Fn710(m, z, 8784203, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = j - D
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if H != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if I&128 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[160]))
	n = 0
	m.StepsLeft = b - 1
	K = Fn528(m, J, n, 8620430, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	l = 0
	m.StepsLeft = b - 1
	F = Fn528(m, E, l, 8453954, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 12288
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	if N&64 != 0 {
		goto h
	}
	p = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = p
	g = c + 168
	O = *(*int32)(unsafe.Add(a, _consts[161]))
	q = c - -64
	m.StepsLeft = b - 1
	P = Fn720(m, g, O, 2, q, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	S = Fn720(m, c+152, R, 1, g, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if f == r {
		e = r
		goto d
	}
	s = 0
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if V == s {
		e = s
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	aU = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X&64 != 0 {
		goto j
	}
	t = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	Y = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	Z = Fn720(m, c+136, Y, 2, q, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
	e = 1
d:
	m.StepsLeft = b - 1
	ab = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ad
	u = c + 136
	v = c + 152
	if e != 0 {
		goto m
	}
	h = v
n:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = af
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = w
	m.StepsLeft = b - 1
	i = Fn3027(m, w)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = i
	if i == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+237)))
	if ap&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn16450(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+152)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	au = Fn3125(m, i, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	az = Fn528(m, ay, 0, 8643988, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
h:
	p = 6
	goto i
l:
	m.StepsLeft = b - 1
	Fn4652(m, c+152)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
j:
	t = 6
	goto k
m:
	h = u
	goto n
o:
	m.StepsLeft = b - 1
	Fn4652(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	am = Fn528(m, al, 0, 8674132, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4652(m, u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
e:
	m.StepsLeft = b - 1
	aB = Fn14862(m, h, 10468, c+112)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+152)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aB == 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	aR = Fn3125(m, aQ, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn4652(m, c+136)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
t:
	if e != 0 {
		goto v
	}
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(aF)+184)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aI = Fn16617(m, aH, c+188)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	aK = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aL = Fn528(m, aK, 0, 8514042, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn4936(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4652(m, c+136)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = b - 1
	Fn4652(m, c+136)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn16533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, B, C, d, h, D, i, E, F, j, k, G, H, l int32
	var I, J, K, n, L, N, O, P, Q, e, R, S, o, T, p, U int32
	var V, W, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r int32
	var s, f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, t, au, u int32
	var av, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, w, aG, aH, aI int32
	var x, aJ, aK, aL, aM, y, aN, aO, aP, z, aQ, aR, aS, aT, aU int32
	_, _, _, _, _, _, _, _, _, _, _ = E, I, L, ah, an, aq, aw, aB, aL, aO, aR
	A = m.G0
	c = A - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = g - C
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	k = j & 128
	G = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if k|base.B2i32(G != 1) == 0 {
		goto h
	}
	if k != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 132
	m.StepsLeft = b - 1
	P = Fn705(m, O, 8593938, c+112)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 136
	m.StepsLeft = b - 1
	aE = Fn710(m, aD, 8795212, c+96)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+237)))
	if aG&1 == 0 {
		y = w
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn16450(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != -1 {
		y = x
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aL = Fn528(m, aK, 0, 8643988, c+80)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, _consts[158]))
	i = 0
	m.StepsLeft = b - 1
	E = Fn528(m, D, i, 8453954, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, _consts[160]))
	l = 0
	m.StepsLeft = b - 1
	I = Fn528(m, H, l, 8398462, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[160]))
	if j&64 != 0 {
		goto k
	}
	n = 8638087
l:
	m.StepsLeft = b - 1
	L = Fn528(m, K, 0, n, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	n = 8637733
	goto l
j:
	m.StepsLeft = b - 1
	e = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8729575, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	q = Fn86(m, W, 8593794, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[160]))
	v = 0
	m.StepsLeft = b - 1
	aB = Fn528(m, aA, v, 8593061, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn17682(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+237)))
	if ab&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn16450(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	ah = Fn528(m, ag, 0, 8643988, c+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if r <= 0 {
		goto o
	}
	s = r
p:
	m.StepsLeft = b - 1
	f = Fn3150(m, q, s)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aq = Fn16618(m, ap, f, 0, c+140)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	t = at - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if u != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	s = -1
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	an = Fn528(m, am, 0, 8933921, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	av = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aw = Fn528(m, av, 0, 8514042, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4936(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	aO = Fn16618(m, y, aN, 0, c+140)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	aQ = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aR = Fn528(m, aQ, 0, 8514042, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4936(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, cr, I, cs, bd, J, ax, K, ct, be, L, ay, N, cu, az, O int32
	var aA, P, cv, bf, bg, f, g, D, cw, Q, aB, cx, bh, bi, bj, bk int32
	var aC, bl, aD, p, q, R, bm, cy, bn, bo, h, bp, cz, aE, cA, cB int32
	var cC, cD, cE, bq, br, cF, bs, cG, cH, aF, r, cI, bt, s, aG, aH int32
	var aI, bu, bv, bw, aJ, bx, aK, by, bz, cJ, cK, aL, t, cL, bA, u int32
	var aM, aN, aO, bB, bC, bD, aP, bE, aQ, bF, bG, bH, bI, S, T, cM int32
	var U, aR, V, cN, W, aS, X, cO, bJ, Y, aT, Z, cP, bK, i, j int32
	var E, cQ, aa, aU, cR, bL, bM, bN, bO, aV, bP, aW, v, w, ab, bQ int32
	var cS, bR, bS, bT, c, bU, bV, ac, d, ad, cT, ae, aX, af, cU, ag int32
	var aY, ah, cV, bW, ai, aZ, aj, cW, bX, k, l, F, cX, ak, a0, cY int32
	var bY, bZ, b0, b1, a1, b2, a2, x, y, al, b3, cZ, b4, b5, b6, e int32
	var am, c0, b7, an, a3, ao, c1, b8, ap, a4, aq, c2, a5, ar, a6, as int32
	var c3, b9, ca, n, o, G, c4, at, a7, c5, cb, cc, cd, ce, a8, cf int32
	var a9, z, A, au, cg, c6, ch, ci, ba, cj, c7, c8, c9, ck, da, db int32
	var dc, cl, cm, dd, av, cn, B, C, aw, de, df, bb, dg, dh, H, co int32
	var cp, cq int32
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc
	if uint32(l1) < 2 {
		H = -1
		goto b
	}
	m.StepsLeft = b - 1
	Fn16629(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto m
	}
	I = 0
	if base.B2i32(l0&3 == I)|base.B2i32(l1 == I) == I {
		goto A
	}
	f = l0
	g = l1
	D = base.B2i32(l1 != I)
h:
	if D == 0 {
		goto r
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(47 == cw)|base.B2i32(uint32(g) < 4) == 0 {
		goto B
	}
	bl = f
	aD = g
C:
	if aD == 0 {
		goto r
	}
	p = bl
	q = aD
c:
	R = p
	bm = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 47 == cy {
		goto E
	}
	bn = 1
	bo = bm - bn
	if bo != 0 {
		R = R + bn
		bm = bo
		goto D
	}
r:
	h = 0
F:
	if base.B2i32(h == 0)|base.B2i32(l0 == h) != 0 {
		goto n
	}
	bp = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h-bp))))
	aE = h - l0
	if base.B2i32(cz != 58)|base.B2i32(uint32(l1-bp) <= uint32(aE)) != 0 {
		goto s
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cA != 47 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
i:
	m.StepsLeft = b
	return -1
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	co = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = co
	m.StepsLeft = b
	return co
b:
	m.StepsLeft = b
	return H
m:
	m.StepsLeft = b
	return 0
n:
	cE = *(*int32)(unsafe.Add(a, _consts[165]))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if cE|bq&1 == 0 {
		goto d
	}
	if l6 != 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, _consts[167]))
	cH = *(*int32)(unsafe.Add(a, _consts[168]))
	aF = cG * 24
	r = cH
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto I
	}
	if bq&1 == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[169]))
	cK = *(*int32)(unsafe.Add(a, _consts[170]))
	aL = cJ * 24
	t = cK
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if cL == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if uint32(l1) < uint32(u) {
		goto o
	}
	aM = 0
	if u == aM {
		aQ = aM
		goto u
	}
	aN = l0
	aO = bA + 16
	bB = u
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bC == bD {
		goto L
	}
	aQ = bC - bD
u:
	if aQ != 0 {
		goto o
	}
	if l1 == u {
		B = l1
		C = t
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u))))
	if base.B2i32(bF == 0)|base.B2i32(bF == 47) != 0 {
		goto M
	}
o:
	bG = 24
	aL = aL - bG
	t = t + bG
	goto J
A:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cs == 47 {
		goto N
	}
	bd = 1
	J = l1 - bd
	ax = 0
	K = l0 + bd
	if base.B2i32(K&3 == ax)|base.B2i32(J == ax) != 0 {
		f = K
		g = J
		D = base.B2i32(J != ax)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ct == 47 {
		p = K
		q = J
		goto c
	}
	be = 2
	L = l1 - be
	ay = 0
	N = l0 + be
	if base.B2i32(N&3 == ay)|base.B2i32(L == ay) != 0 {
		f = N
		g = L
		D = base.B2i32(L != ay)
		goto h
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cu == 47 {
		p = N
		q = L
		goto c
	}
	az = 3
	O = l1 - az
	aA = 0
	P = l0 + az
	if base.B2i32(P&az == aA)|base.B2i32(O == aA) != 0 {
		f = P
		g = O
		D = base.B2i32(O != aA)
		goto h
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cv == 47 {
		p = P
		q = O
		goto c
	}
	bf = 4
	bg = l1 - bf
	f = l0 + bf
	g = bg
	D = base.B2i32(bg != 0)
	goto h
N:
	p = l0
	q = l1
	goto c
B:
	Q = f
	aB = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bh = cx ^ 791621423
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		p = Q
		q = aB
		goto c
	}
	bj = 4
	bk = Q + bj
	aC = aB - bj
	if 3 < uint32(aC) {
		Q = bk
		aB = aC
		goto O
	}
	bl = bk
	aD = aC
	goto C
E:
	h = R
	goto F
s:
	m.StepsLeft = b - 1
	cB = Fn4506(m, 13453764, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if cC != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	cD = Fn4506(m, 13453992, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto t
	}
	goto n
a:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + (B - de)
	df = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = df
	bb = 0
	switch l4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		H = bb
		goto b
	default:
		goto i
	}
d:
	bH = l0 + l1
	bI = 1
	S = l0 + bI
	T = 0
	if base.B2i32(S&3 == T)|base.B2i32(l1 == T) == T {
		goto R
	}
	i = S
	j = l1
	E = base.B2i32(l1 != T)
j:
	if E == 0 {
		goto v
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(46 == cQ)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bP = i
	aW = j
T:
	if aW == 0 {
		goto v
	}
	v = bP
	w = aW
e:
	ab = v
	bQ = w
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 46 == cS {
		goto V
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		ab = ab + bR
		bQ = bS
		goto U
	}
v:
	bT = 0
W:
	c = bT
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		H = -1
		goto b
	}
	if l0 == c {
		goto w
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if bU != 0 {
		goto X
	}
	bV = 0
Y:
	if bV != 0 {
		goto w
	}
	ac = c + 1
	d = bH - bI - c
	ad = 0
	if base.B2i32(ac&3 == ad)|base.B2i32(d == ad) == ad {
		goto Z
	}
	k = ac
	l = d
	F = base.B2i32(d != ad)
k:
	if F == 0 {
		goto x
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(46 == cX)|base.B2i32(uint32(l) < 4) == 0 {
		goto aa
	}
	b2 = k
	a2 = l
ab:
	if a2 == 0 {
		goto x
	}
	x = b2
	y = a2
f:
	al = x
	b3 = y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if 46 == cZ {
		goto ad
	}
	b4 = 1
	b5 = b3 - b4
	if b5 != 0 {
		al = al + b4
		b3 = b5
		goto ac
	}
x:
	b6 = 0
ae:
	c = b6
	goto p
G:
	m.StepsLeft = b - 1
	br = Fn4506(m, 13453716, l0, l1)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		B = l1
		C = br
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if cF != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	bs = Fn4506(m, 13454036, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		B = l1
		C = bs
		goto a
	}
	goto d
af:
	B = s
	C = r
	goto a
I:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cI == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if uint32(l1) < uint32(s) {
		goto q
	}
	aG = 0
	if s == aG {
		aK = aG
		goto y
	}
	aH = l0
	aI = bt + 16
	bu = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bv == bw {
		goto ah
	}
	aK = bv - bw
y:
	if aK != 0 {
		goto q
	}
	if l1 == s {
		B = l1
		C = r
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if base.B2i32(by == 0)|base.B2i32(by == 47) != 0 {
		goto af
	}
q:
	bz = 24
	aF = aF - bz
	r = r + bz
	goto H
ah:
	aJ = 1
	bx = bu - aJ
	if bx != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bu = bx
		goto ag
	}
	aK = aG
	goto y
M:
	B = u
	C = t
	goto a
L:
	aP = 1
	bE = bB - aP
	if bE != 0 {
		aN = aN + aP
		aO = aO + aP
		bB = bE
		goto K
	}
	aQ = aM
	goto u
R:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cM == 46 {
		goto ai
	}
	U = l1 - 1
	aR = 0
	V = l0 + 2
	if base.B2i32(V&3 == aR)|base.B2i32(U == aR) != 0 {
		i = V
		j = U
		E = base.B2i32(U != aR)
		goto j
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cN == 46 {
		v = V
		w = U
		goto e
	}
	W = l1 - 2
	aS = 0
	cp = 3
	X = l0 + cp
	if base.B2i32(X&cp == aS)|base.B2i32(W == aS) != 0 {
		i = X
		j = W
		E = base.B2i32(W != aS)
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cO == 46 {
		v = X
		w = W
		goto e
	}
	bJ = 3
	Y = l1 - bJ
	aT = 0
	Z = l0 + 4
	if base.B2i32(Z&bJ == aT)|base.B2i32(Y == aT) != 0 {
		i = Z
		j = Y
		E = base.B2i32(Y != aT)
		goto j
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cP == 46 {
		v = Z
		w = Y
		goto e
	}
	bK = l1 - 4
	i = l0 + 5
	j = bK
	E = base.B2i32(bK != 0)
	goto j
ai:
	v = S
	w = l1
	goto e
S:
	aa = i
	aU = j
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	bL = cR ^ 774778414
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		v = aa
		w = aU
		goto e
	}
	bN = 4
	bO = aa + bN
	aV = aU - bN
	if 3 < uint32(aV) {
		aa = bO
		aU = aV
		goto aj
	}
	bP = bO
	aW = aV
	goto T
V:
	bT = ab
	goto W
w:
	e = bH - c
	am = 0
	if base.B2i32(c&3 == am)|base.B2i32(e == am) == am {
		goto ak
	}
	n = c
	o = e
	G = base.B2i32(e != am)
l:
	if G == 0 {
		goto z
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(47 == c4)|base.B2i32(uint32(o) < 4) == 0 {
		goto al
	}
	cf = n
	a9 = o
am:
	if a9 == 0 {
		goto z
	}
	z = cf
	A = a9
g:
	au = z
	cg = A
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 47 == c6 {
		goto ao
	}
	ch = 1
	ci = cg - ch
	if ci != 0 {
		au = au + ch
		cg = ci
		goto an
	}
z:
	ba = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if ba == 0 {
		goto aq
	}
	ck = ba - c
	*(*int32)(unsafe.Add(a, uint32(l3))) = ck
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	db = Fn16630(m, l0, da, ck, l4, l5)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto m
	}
	if db == 0 {
		goto ar
	}
	cl = 46
	m.StepsLeft = b - 1
	cm = Fn17662(m, c+1, cl)
	a = m.M
	b = m.StepsLeft
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dd == cl {
		goto as
	}
	av = 0
at:
	if av == 0 {
		c = av
		goto p
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn
	*(*int32)(unsafe.Add(a, uint32(l3))) = cn
	c = av
	goto p
X:
	bV = base.B2i32(bU != 47)
	goto Y
Z:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cT == 46 {
		goto au
	}
	ae = d - 1
	aX = 0
	af = c + 2
	if base.B2i32(af&3 == aX)|base.B2i32(ae == aX) != 0 {
		k = af
		l = ae
		F = base.B2i32(ae != aX)
		goto k
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cU == 46 {
		x = af
		y = ae
		goto f
	}
	ag = d - 2
	aY = 0
	cq = 3
	ah = c + cq
	if base.B2i32(ah&cq == aY)|base.B2i32(ag == aY) != 0 {
		k = ah
		l = ag
		F = base.B2i32(ag != aY)
		goto k
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cV == 46 {
		x = ah
		y = ag
		goto f
	}
	bW = 3
	ai = d - bW
	aZ = 0
	aj = c + 4
	if base.B2i32(aj&bW == aZ)|base.B2i32(ai == aZ) != 0 {
		k = aj
		l = ai
		F = base.B2i32(ai != aZ)
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cW == 46 {
		x = aj
		y = ai
		goto f
	}
	bX = d - 4
	k = c + 5
	l = bX
	F = base.B2i32(bX != 0)
	goto k
au:
	x = ac
	y = d
	goto f
aa:
	ak = k
	a0 = l
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	bY = cY ^ 774778414
	bZ = -2139062144
	if (16843008-bY|bY)&bZ != bZ {
		x = ak
		y = a0
		goto f
	}
	b0 = 4
	b1 = ak + b0
	a1 = a0 - b0
	if 3 < uint32(a1) {
		ak = b1
		a0 = a1
		goto av
	}
	b2 = b1
	a2 = a1
	goto ab
ad:
	b6 = al
	goto ae
ak:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c0 == 47 {
		goto aw
	}
	b7 = 1
	an = e - b7
	a3 = 0
	ao = c + b7
	if base.B2i32(ao&3 == a3)|base.B2i32(an == a3) != 0 {
		n = ao
		o = an
		G = base.B2i32(an != a3)
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if c1 == 47 {
		z = ao
		A = an
		goto g
	}
	b8 = 2
	ap = e - b8
	a4 = 0
	aq = c + b8
	if base.B2i32(aq&3 == a4)|base.B2i32(ap == a4) != 0 {
		n = aq
		o = ap
		G = base.B2i32(ap != a4)
		goto l
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if c2 == 47 {
		z = aq
		A = ap
		goto g
	}
	a5 = 3
	ar = e - a5
	a6 = 0
	as = c + a5
	if base.B2i32(as&a5 == a6)|base.B2i32(ar == a6) != 0 {
		n = as
		o = ar
		G = base.B2i32(ar != a6)
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if c3 == 47 {
		z = as
		A = ar
		goto g
	}
	b9 = 4
	ca = e - b9
	n = c + b9
	o = ca
	G = base.B2i32(ca != 0)
	goto l
aw:
	z = c
	A = e
	goto g
al:
	at = n
	a7 = o
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	cb = c5 ^ 791621423
	cc = -2139062144
	if (16843008-cb|cb)&cc != cc {
		z = at
		A = a7
		goto g
	}
	cd = 4
	ce = at + cd
	a8 = a7 - cd
	if 3 < uint32(a8) {
		at = ce
		a7 = a8
		goto ax
	}
	cf = ce
	a9 = a8
	goto am
ao:
	ba = au
	goto ap
aq:
	m.StepsLeft = b - 1
	cj = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = cj
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c8 = Fn16630(m, l0, c7, cj, l4, l5)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto m
	}
	m.StepsLeft = b
	return c8
ar:
	m.StepsLeft = b
	return 0
as:
	av = cm
	goto at
Q:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+236)))
	if dh&128 != 0 {
		goto i
	}
	H = bb
	goto b
P:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+236)))
	if dg&128 != 0 {
		H = bb
		goto b
	}
	goto i
	goto i
}
func Fn17574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, q, r, am, C, ba, D, an, E, F, bb, ao, bc, ap, h, s int32
	var aq, i, t, ar, G, bd, H, as, I, J, be, at, bf, au, j, u int32
	var av, aw, ax, v, w, ay, K, bg, L, az, N, O, bh, aA, bi, aB int32
	var k, x, aC, l, g, c, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, y, Q int32
	var n, aZ, bj, o, bk, e, R, a0, S, T, U, z, a1, V, W, X int32
	var a2, Y, Z, aa, A, a3, ab, ac, ad, bl, a4, p, ae, a5, af, ag int32
	var ah, B, a6, ai, aj, a7, f, a8, bm, bn, bo, a9, ak int32
	var bp int64
	_ = bn
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 0 {
		l = l1
		g = al
		goto e
	}
	q = 8807326
	r = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn17662(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[171]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	if D == 0 {
		h = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an == 0 {
		h = r
		goto b
	}
	E = an
	F = D + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bb = Fn17672(m, q, E, C)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap != 0 {
		E = ap
		F = F + 4
		goto n
	}
	h = r
b:
	s = h
q:
	if s != 0 {
		goto r
	}
s:
	i = l0*12 + 12192192
	t = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn17662(m, i, 61)
	a = m.M
	b = m.StepsLeft
	if i == ar {
		goto t
	}
	G = ar - i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	if bd != 0 {
		j = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[172]))
	if H == 0 {
		j = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == 0 {
		j = t
		goto c
	}
	I = as
	J = H + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn17672(m, i, I, G)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		I = au
		J = J + 4
		goto u
	}
	j = t
c:
	u = j
x:
	if u != 0 {
		goto y
	}
z:
	aw = 67
	ax = 8853240
	v = 8813446
	w = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn17662(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[173]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[172]))
	if L == 0 {
		k = w
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		k = w
		goto d
	}
	N = az
	O = L + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bh = Fn17672(m, v, N, K)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 0 {
		N = aB
		O = O + 4
		goto B
	}
	k = w
d:
	x = k
E:
	if x == 0 {
		c = ax
		P = aw
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC == 0 {
		c = ax
		P = aw
		goto g
	}
	l = x
	g = aC
e:
	if g == 47 {
		y = l
		Q = g
		n = 0
		goto F
	}
	c = l
	P = g
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(aD == 0)|base.B2i32(aD == 47) != 0 {
		d = 1
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(aE == 0)|base.B2i32(aE == 47) != 0 {
		d = 2
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if base.B2i32(aF == 0)|base.B2i32(aF == 47) != 0 {
		d = 3
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if base.B2i32(aG == 0)|base.B2i32(aG == 47) != 0 {
		d = 4
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if base.B2i32(aH == 0)|base.B2i32(aH == 47) != 0 {
		d = 5
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(aI == 0)|base.B2i32(aI == 47) != 0 {
		d = 6
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if base.B2i32(aJ == 0)|base.B2i32(aJ == 47) != 0 {
		d = 7
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aK == 0)|base.B2i32(aK == 47) != 0 {
		d = 8
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if base.B2i32(aL == 0)|base.B2i32(aL == 47) != 0 {
		d = 9
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if base.B2i32(aM == 0)|base.B2i32(aM == 47) != 0 {
		d = 10
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if base.B2i32(aN == 0)|base.B2i32(aN == 47) != 0 {
		d = 11
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(aO == 0)|base.B2i32(aO == 47) != 0 {
		d = 12
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if base.B2i32(aP == 0)|base.B2i32(aP == 47) != 0 {
		d = 13
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if base.B2i32(aQ == 0)|base.B2i32(aQ == 47) != 0 {
		d = 14
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if base.B2i32(aR == 0)|base.B2i32(aR == 47) != 0 {
		d = 15
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(aS == 0)|base.B2i32(aS == 47) != 0 {
		d = 16
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if base.B2i32(aT == 0)|base.B2i32(aT == 47) != 0 {
		d = 17
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(aU == 0)|base.B2i32(aU == 47) != 0 {
		d = 18
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if base.B2i32(aV == 0)|base.B2i32(aV == 47) != 0 {
		d = 19
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(aW == 0)|base.B2i32(aW == 47) != 0 {
		d = 20
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if base.B2i32(aX == 0)|base.B2i32(aX == 47) != 0 {
		d = 21
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if base.B2i32(aY == 0)|base.B2i32(aY == 47) != 0 {
		d = 22
		goto a
	}
	d = 23
a:
	y = c
	Q = P
	n = d
F:
	aZ = 8853240
	if Q == 46 {
		o = aZ
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if bj != 0 {
		o = aZ
		goto h
	}
	if Q != 67 {
		e = y
		goto G
	}
	o = y
h:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bk == 0 {
		ad = o
		goto i
	}
	e = o
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8853241
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if z == 0 {
		V = z
		W = U
		goto j
	}
	a1 = 1
	if z == U {
		S = S + a1
		T = T + a1
		goto H
	}
	V = z
	W = U
j:
	if V-W == 0 {
		ad = e
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8778247
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if A == 0 {
		ab = A
		ac = aa
		goto k
	}
	a3 = 1
	if A == aa {
		Y = Y + a3
		Z = Z + a3
		goto I
	}
	ab = A
	ac = aa
k:
	if ab-ac != 0 {
		goto J
	}
	ad = e
i:
	if l0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return 0
m:
	s = 0
	goto q
M:
	h = ao + 1
	goto b
o:
	ao = E + C
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bc == 61 {
		goto M
	}
	goto p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		l = s
		g = aq
		goto e
	}
	goto s
t:
	u = 0
	goto x
N:
	j = at + 1
	goto c
v:
	at = I + G
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bf == 61 {
		goto N
	}
	goto w
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		l = u
		g = av
		goto e
	}
	goto z
A:
	x = 0
	goto E
O:
	k = aA + 1
	goto d
C:
	aA = N + K
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bi == 61 {
		goto O
	}
	goto D
f:
	m.StepsLeft = b
	return ak
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[176]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn17681(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 12191716
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 12191716
		goto f
	}
	goto L
P:
	p = a4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a5) != 0 {
		ai = ae
		aj = a5
		goto l
	}
	af = e + 1
	ag = p + 9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if B == 0 {
		ai = B
		aj = ah
		goto l
	}
	a6 = 1
	if B == ah {
		af = af + a6
		ag = ag + a6
		goto W
	}
	ai = B
	aj = ah
l:
	if ai-aj == 0 {
		ak = p
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if a7 != 0 {
		p = a7
		goto V
	}
	goto Q
R:
	bp = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 30233656
	bo = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[176])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
func Fn17650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, au, d, i, s, S, av, f, aw, ax, T, U, ay, V, az, aA int32
	var aB, aC, t, W, E, X, F, j, G, u, Y, Z, aa, ab, e, k int32
	var g, H, l, v, ac, aD, h, aE, aF, aG, ad, aH, aI, aJ, aK, w int32
	var ae, af, ag, I, n, J, K, x, ah, ai, aj, ak, al, o, p, q int32
	var L, N, y, am, z, an, ao, c, ap, A, aL, r, O, aq, ar, P int32
	var Q, B, as, aM, at, C, D, aN int32
	R = 0
	au = m.G0
	d = au - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(i == R)&base.B2i32(s == 1) != 0 {
		goto e
	}
	S = l6 + l4<<2
	av = *(*int32)(unsafe.Add(b, uint32(S)))
	f = l0 - av
	m.StepsLeft = a - 1
	aw = Fn6256(m, f, l0, l2)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto e
	}
	T = 0
	U = T - l1
	if l5|base.B2i32(l4 < 2) == T {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	W = base.I32_ctz(i)
	if W == 0 {
		goto m
	}
	E = W + 32
n:
	F = E
	j = E - 32
	G = i
	u = R
f:
	Y = l4 + F
	Z = int32(uint32(u) >> (uint(j) % 32))
	aa = 0
	ab = int32(int64(u<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	if base.B2i32(Z == aa)&base.B2i32(ab == 1) == aa {
		goto o
	}
	L = Y
	N = f
	y = 2
p:
	am = d + y<<2
	*(*int32)(unsafe.Add(b, uint32(am))) = d + 240
	if l1 == 0 {
		C = L
		D = N
		goto b
	}
	z = l1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	ao = 256
	if uint32(ao) <= uint32(z) {
		goto r
	}
	c = z
s:
	ap = 0
	A = base.B2i32(c == ap)
	if A == ap {
		goto t
	}
u:
	r = d
	O = an
	aq = y & -2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = r + 4
	P = *(*int32)(unsafe.Add(b, uint32(ar)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(r))) = O + c
	Q = r + 8
	B = *(*int32)(unsafe.Add(b, uint32(Q)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(ar))) = c + P
	as = aq - 2
	if as != 0 {
		r = Q
		O = B
		aq = as
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	at = z - c
	if at != 0 {
		z = at
		goto q
	}
	C = L
	D = N
b:
	m.StepsLeft = a - 1
	Fn17649(m, D, l1, l2, C, l6)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
C:
	m.G0 = d + 496
	m.StepsLeft = a
	return
m:
	X = 0
	F = X
	j = X
	G = s
	u = i
	goto f
c:
	C = l4
	D = l0
	goto b
e:
	if l5 != 0 {
		goto C
	}
	goto c
a:
	m.StepsLeft = a
	return
j:
	ay = *(*int32)(unsafe.Add(b, uint32(S-8)))
	V = l0 + U
	m.StepsLeft = a - 1
	az = Fn6256(m, V, f, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto c
	}
	m.StepsLeft = a - 1
	aB = Fn6256(m, V-ay, f, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto c
	}
	goto k
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	j = t
	G = s
	u = i
	goto f
o:
	e = Y
	k = Z
	g = f
	H = d | 8
	l = 2
	v = ab
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = l6 + e<<2
	aD = *(*int32)(unsafe.Add(b, uint32(ac)))
	h = g - aD
	m.StepsLeft = a - 1
	aE = Fn6256(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto E
	}
	if e < 2 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ac-8)))
	ad = g + U
	m.StepsLeft = a - 1
	aH = Fn6256(m, ad, h, l2)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	m.StepsLeft = a - 1
	aJ = Fn6256(m, ad-aG, h, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto g
	}
	o = e
	p = g
	q = l
d:
	if uint32(q) < 2 {
		C = o
		D = p
		goto b
	}
	L = o
	N = p
	y = q
	goto p
E:
	o = e
	p = g
	q = l
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(H))) = h
	w = base.I32_ctz(v - 1)
	if w == 0 {
		goto G
	}
	ag = 32
	if uint32(ag) <= uint32(w) {
		I = ag
		goto h
	}
	n = w
	J = v
	K = w
	x = k
i:
	ah = 1
	ai = l + ah
	aj = e + K
	ak = int32(int64(x<<(uint(32-n)%32)) | int64(int32(uint32(J)>>(uint(n)%32))))
	al = int32(uint32(x) >> (uint(n) % 32))
	if base.B2i32(ak != ah)|al != 0 {
		e = aj
		k = al
		g = h
		H = H + 4
		l = ai
		v = ak
		goto D
	}
	o = aj
	p = h
	q = ai
	goto d
F:
	o = e
	p = g
	q = l
	goto d
h:
	n = I - 32
	J = k
	K = I
	x = 0
	goto i
G:
	ae = base.I32_ctz(k)
	if ae == 0 {
		af = 0
		n = af
		J = v
		K = af
		x = k
		goto i
	}
	I = ae + 32
	goto h
r:
	c = ao
	goto s
t:
	aL = *(*int32)(unsafe.Add(b, uint32(am)))
	base.MemoryCopy(m, aL, an, c)
	goto u
w:
	base.MemoryCopy(m, O, P, c)
	goto x
y:
	base.MemoryCopy(m, P, B, c)
	goto z
A:
	if A == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(b, uint32(Q))) = B + c
	goto B
H:
	aM = *(*int32)(unsafe.Add(b, uint32(r+12)))
	base.MemoryCopy(m, B, aM, c)
	goto I
}
func Fn17651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var R, ar, a, w, n, S, as, at, T, x, au, av, U, e, V, d int32
	var o, y, i, W, X, aw, z, Y, Z, f, ax, ay, az, aa, ab, aA int32
	var ac, p, A, ad, B, j, q, C, D, E, r, F, aB, ae, af, ag int32
	var g, h, k, s, t, ah, ai, aj, ak, G, al, u, H, I, aC, am int32
	var aD, an, J, aE, aF, aG, K, L, N, l, v, ao, ap, O, P, Q int32
	var aq int32
	_ = aA
	R = 0
	ar = m.G0
	a = ar - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	w = l1 * l2
	if w == R {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	n = a + 16
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = n + 4
	as = *(*int32)(unsafe.Add(b, uint32(S)))
	at = *(*int32)(unsafe.Add(b, uint32(n)))
	T = as + (at + l2)
	*(*int32)(unsafe.Add(b, uint32(n+8))) = T
	if uint32(T) < uint32(w) {
		n = S
		goto f
	}
	x = w - l2
	if x <= 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+12))
	av = *(*int32)(unsafe.Add(b, uint32(a)+8))
	U = 1
	e = U
	V = au
	d = U
	o = R
	y = x
	i = l0
	W = av
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 3
	if e&X == X {
		goto i
	}
	Z = a + 16
	f = d - 1
	ax = *(*int32)(unsafe.Add(b, uint32(Z+f<<2)))
	if uint32(y) <= uint32(ax) {
		goto j
	}
	m.StepsLeft = c - 1
	Fn17649(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	if d == 1 {
		goto l
	}
	aA = base.B2i32(31 < uint32(f))
	if 31 < uint32(f) {
		goto m
	}
	ac = V
n:
	if 31 < uint32(f) {
		goto o
	}
	p = f
p:
	if 31 < uint32(f) {
		goto q
	}
	A = e
r:
	ad = int32(int64(ac<<(uint(p)%32)) | int64(int32(uint32(A)>>(uint(32-p)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ad
	B = A << (uint(p) % 32)
	j = ad
	q = 1
d:
	C = B | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = C
	D = i + l2
	if uint32(D) < uint32(x+l0) {
		e = C
		V = j
		d = q
		o = j
		y = y - l2
		i = D
		W = C
		goto h
	}
	E = j
	r = q
	F = D
s:
	m.StepsLeft = c - 1
	Fn17650(m, F, l2, l3, a+8, r, 0, a+16)
	b = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ae = 1
	af = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if base.B2i32(r != ae)|base.B2i32(af != ae)|E == 0 {
		goto c
	}
	ag = 0 - l2
	g = af
	h = E
	k = r
	s = F + ag
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k <= 1 {
		goto u
	}
	ak = int32(uint32(g) >> 30)
	G = 2
	al = ak | h<<(uint(G)%32)
	u = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(al) >> (uint(u) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g<<(uint(u)%32)&2147483646 | ak<<31 ^ 3
	H = a + 16
	I = k - G
	aC = *(*int32)(unsafe.Add(b, uint32(H+I<<(uint(G)%32))))
	am = a + 8
	m.StepsLeft = c - 1
	Fn17650(m, s-aC, l2, l3, am, k-u, u, H)
	b = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = al&-2 | int32(uint32(an)>>31)
	J = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = an<<(uint(J)%32) | J
	m.StepsLeft = c - 1
	Fn17650(m, s, l2, l3, am, I, J, H)
	b = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(a)+12))
	aG = *(*int32)(unsafe.Add(b, uint32(a)+8))
	O = aG
	P = aF
	Q = I
v:
	aq = 1
	if P|(base.B2i32(Q != aq)|base.B2i32(O != aq)) != 0 {
		g = O
		h = P
		k = Q
		s = s + ag
		goto t
	}
c:
	m.G0 = a + 208
	m.StepsLeft = c
	return
g:
	E = 0
	r = 1
	F = l0
	goto s
i:
	m.StepsLeft = c - 1
	Fn17649(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		z = 2
		Y = int32(uint32(o) >> (uint(z) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = Y
		B = o<<30 | int32(uint32(e)>>(uint(z)%32))
		j = Y
		q = d + z
		goto d
	}
a:
	m.StepsLeft = c
	return
j:
	m.StepsLeft = c - 1
	Fn17650(m, i, l2, l3, a+8, d, 0, Z)
	b = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	aa = 1
	ab = o<<(uint(aa)%32) | int32(uint32(e)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ab
	B = e << (uint(aa) % 32)
	j = ab
	q = 0
	goto d
m:
	ac = W
	goto n
o:
	p = d - 33
	goto p
q:
	A = 0
	goto r
b:
	ao = int32(uint32(v) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ao
	ap = int32(int64(v<<(uint(32-l)%32)) | int64(int32(uint32(L)>>(uint(l)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ap
	O = ap
	P = ao
	Q = k + N
	goto v
e:
	L = h
	N = K
	l = K - 32
	v = 0
	goto b
u:
	t = base.I32_ctz(g - 1)
	if t == 0 {
		goto w
	}
	aj = 32
	if uint32(aj) <= uint32(t) {
		K = aj
		goto e
	}
	L = g
	N = t
	l = t
	v = h
	goto b
w:
	ah = base.I32_ctz(h)
	if ah == 0 {
		ai = 0
		L = g
		N = ai
		l = ai
		v = h
		goto b
	}
	K = ah + 32
	goto e
}
