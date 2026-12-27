//go:build !arm64 && !amd64

package p62

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p56"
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
	g = Fn4543(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4551(m, g)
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
	t = Fn5014(m, s)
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
	Fn4966(m, t)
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
	ag = Fn4574(m, g, G, i)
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
	at = Fn4803(m, h, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	j = Fn18585(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn5014(m, j&-8+24)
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
	aB = Fn18572(m, p+16, c+16, U)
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
	aJ = Fn4572(m, g, d, e+16)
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
	Fn4966(m, d)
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
	Fn4966(m, c)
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
	aw = Fn4520(m, c)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	d = h
	goto c
G:
	m.StepsLeft = b - 1
	aG = Fn4429(m, l0, d, 0)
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
	Z = Fn4577(m, g, d)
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
	Fn18598(m, d)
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
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, X, Y, b, Z, z, d, A, aa, ab, o, ac, ad, p, ae, q int32
	var af, ag, f, B, C, ah, ai, D, j, aj, E, ak, g, r, al, am int32
	var s, an, ao, F, t, ap, G, aq, k, h, H, u, I, J, v, e int32
	var ar, K, l, L, as, at, au, N, av, O, w, aw, ax, P, Q, R int32
	var ay, az, aA, aB, n, S, T, x, y, i, U, V, aC int32
	_, _ = X, ap
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	X = Fn719(m, l0, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if l4 != 0 {
		goto h
	}
	z = l2
i:
	if l2 != 0 {
		goto j
	}
	d = z
k:
	A = b + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 2 {
		goto l
	}
	base.MemoryCopy(m, A, l1, int32(92))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au | 4194304
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 71 {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 71
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aw&64 == 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto q
	}
	Q = 0
r:
	if P != 0 {
		goto s
	}
	R = 0
t:
	y = Q
	i = R
u:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if y == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V | 1
	if base.B2i32(i == 0)|V&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
e:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
h:
	z = Z
	goto i
j:
	d = l2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = d
	i = l4
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if T == 0 {
		x = n
		goto d
	}
	base.MemoryFill(m, n, int32(0), T)
	x = n
	goto d
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = c - 1
	az = Fn5014(m, ay)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = az
	S = aB | 67108864
	goto f
l:
	base.MemoryCopy(m, A, l1, int32(156))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab&-4194433 | 4194304
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ac&64 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q&1 != 0 {
		goto z
	}
	f = q
A:
	if l5 == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if D == 0 {
		goto C
	}
	if f != 0 {
		g = f
		goto c
	}
	m.StepsLeft = c - 1
	j = Fn4568(m, D)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if E&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = j
	g = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r&1 != 0 {
		goto E
	}
	s = r
F:
	if s != 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&4194304 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = base.B2i32(t != d)
	if t != d {
		goto H
	}
	G = 0
I:
	if G != 0 {
		goto b
	}
	if t != d {
		goto J
	}
K:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = (aq + 7) & -8
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(k) <= uint32(H-u) {
		goto L
	}
	I = k + 16
	J = H - h
	if uint32(J) < uint32(I) {
		goto M
	}
	v = J
N:
	m.StepsLeft = c - 1
	e = Fn5014(m, v)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + v
	K = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = K + k
	l = K
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = l
	S = at & -67108865
	goto f
v:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto y
z:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+q)))
	f = ag
	goto A
B:
	if f != 0 {
		C = f
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B != 0 {
		C = B
		goto g
	}
	g = 0
	goto c
g:
	m.StepsLeft = c - 1
	ah = Fn4568(m, C)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto c
D:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ak+E))) = j
	g = j
	goto c
E:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+r)))
	s = am
	goto F
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an != d {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ao&4 == 0 {
		x = s
		goto d
	}
	goto b
H:
	G = F & 128
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = u + k
	l = u
	goto O
M:
	v = I
	goto N
P:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as+L))) = l
	goto Q
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	O = av
	goto n
o:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	goto p
q:
	Q = d
	goto r
s:
	R = l4
	goto t
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, aQ, aR, V, aS, W, X, Y, Z, i, aa, ab, ac, p, q int32
	var r, s, aT, aU, ad, ae, t, aV, aW, g, u, af, aX, ag, ah, ai int32
	var v, w, x, y, aY, aZ, aj, ak, z, a0, a1, h, al, am, a2, an int32
	var ao, ap, A, B, C, D, a3, a4, aq, ar, E, a5, j, F, a6, a7 int32
	var G, a8, a9, ba, H, I, J, bb, K, bc, L, bd, as, N, be, at int32
	var bf, f, bg, au, bh, av, aw, bi, bj, l, ax, bk, bl, O, P, bm int32
	var ay, Q, az, n, o, bn, aA, bo, bp, aB, R, aC, S, T, aD, bq int32
	var c, aE, br, bs, bt, aF, aG, aH, aI, aJ, aK, bu, bv, aL, bw, U int32
	var aM, bx, by, bz, bA, bB, bC, bD, bE, aN, aO, bF, bG, bH, bI, bJ int32
	var aP, e int32
	_ = bk
	k = m.G0
	d = k + -64
	m.G0 = d
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aQ&32 != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+260))
	i = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if X == i {
		goto r
	}
	g = X
	u = Y
s:
	af = *(*int32)(unsafe.Add(a, uint32(u)+264))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aX == g {
		goto t
	}
	h = g
	al = u
u:
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a2 != h {
		goto e
	}
	an = 16
	ao = l0 + an
	ap = am + an
	if ao == ap {
		goto v
	}
	A = ao
	B = ap
	C = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto x
	}
	D = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if aq == ar {
		A = A + D
		B = B + D
		C = C - D
		goto w
	}
	E = aq - ar
g:
	if E != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	j = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a6 == 8 {
		goto z
	}
	if F != 0 {
		H = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G != 0 {
		goto A
	}
B:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = ba
	goto y
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
c:
	e = 0
	goto b
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if bg&1 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if au == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(bh+au)))
	if av != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bi = Fn712(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = bi
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		goto E
	}
	O = ax
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P+(bm|O)<<2)))
	if ay == -1 {
		goto k
	}
	Q = ay + P
	az = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if az == l1 {
		S = Q
		goto l
	}
	n = Q
	o = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bn != O) != 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aA != bo {
		goto m
	}
	m.StepsLeft = b - 1
	bp = Fn18572(m, o+16, l1+16, aA)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		S = n
		goto l
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aB == -1 {
		goto k
	}
	R = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aC != l1 {
		n = R
		o = aC
		goto G
	}
	S = R
l:
	T = S
H:
	if T == 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE&1 != 0 {
		goto J
	}
	if aE&4 != 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bt = Fn4455(m, bs, l2)
	a = m.M
	b = m.StepsLeft
	aF = bt
L:
	aG = aF
M:
	if aG == 0 {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv&2 != 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = 0
	if base.B2i32(U&2048 == aM)|(U&16|l3&256) == aM {
		goto P
	}
Q:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE != 11 {
		e = c
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN&128 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN | 128
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn714(m, c, l1, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ & -129
	if bH != 0 {
		goto S
	}
	aP = c
T:
	e = aP
	goto b
e:
	m.StepsLeft = b - 1
	at = Fn3251(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if at == 0 {
		goto c
	}
	f = at
	goto d
q:
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aR) <= uint32(int32(uint32(V-1)>>2)) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aS+V)))
	if W != 0 {
		f = W
		goto d
	}
	goto e
U:
	if l2 == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		f = as
		goto d
	}
	N = 0
	m.StepsLeft = b - 1
	Fn4505(m, N, 8437951, N)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = N
	goto b
W:
	if l2 != 0 {
		f = l2
		goto d
	}
	K = 0
	m.StepsLeft = b - 1
	Fn4505(m, K, 8639088, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = K
	goto b
r:
	aa = 16
	ab = l0 + aa
	ac = Z + aa
	if ab == ac {
		goto X
	}
	p = ab
	q = ac
	r = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto Z
	}
	s = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[4]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[4]))))
	if ad == ae {
		p = p + s
		q = q + s
		r = r - s
		goto Y
	}
	t = ad - ae
n:
	if t == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	g = aV
	u = aW
	goto s
X:
	t = 0
	goto n
Z:
	t = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto n
t:
	ag = 16
	ah = l0 + ag
	ai = af + ag
	if ah == ai {
		goto aa
	}
	v = ah
	w = ai
	x = g
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto ac
	}
	y = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto ab
	}
	z = aj - ak
o:
	if z == 0 {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	h = a0
	al = a1
	goto u
aa:
	z = 0
	goto o
ac:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto o
v:
	E = 0
	goto g
x:
	E = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto g
p:
	if I != 0 {
		f = I
		goto d
	}
	J = 0
	m.StepsLeft = b - 1
	Fn4505(m, J, 8639240, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = J
	goto b
h:
	I = 0
	goto p
ad:
	I = H
	goto p
f:
	goto ad
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a7
	goto f
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a8 != 1 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a9 != 0 {
		H = 0
		goto f
	}
	goto B
a:
	m.StepsLeft = b
	return 0
V:
	L = 0
	m.StepsLeft = b - 1
	Fn4505(m, L, 8638888, L)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = L
	goto b
i:
	l = f + 132
	goto j
C:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		l = aw
		goto j
	}
	goto D
E:
	m.StepsLeft = b - 1
	bk = Fn4520(m, l1)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bl
	goto F
k:
	T = 0
	goto H
I:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aD = 0
	m.StepsLeft = b - 1
	Fn4505(m, aD, 8788926, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = aD
	goto b
J:
	aF = 1
	goto L
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = base.B2i32(br == l2)
	goto M
N:
	if l3&256 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH&4 != 0 {
		goto ae
	}
	aI = 8727657
af:
	if aH&1 != 0 {
		goto ag
	}
	aJ = aI
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aJ
	aK = 0
	m.StepsLeft = b - 1
	Fn4505(m, aK, 8788792, k+-16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = aK
	goto b
ae:
	aI = 8647839
	goto af
ag:
	aJ = 8762428
	goto ah
O:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	aL = 0
	m.StepsLeft = b - 1
	Fn4505(m, aL, 8398113, k+-32)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = aL
	goto b
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by == 2 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn3285(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == 2 {
		goto ak
	}
al:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	if bD != 0 {
		goto c
	}
	goto Q
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U | 16
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC & -17
	goto al
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aO = 0
	m.StepsLeft = b - 1
	Fn4505(m, aO, 8788876, k+-48)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = aO
	goto b
S:
	aP = 0
	goto T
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
	Fn18325(m, L, 2, 8565061, L)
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
	h = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 16
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aF = Fn528(m, aE, 0, 8565055, q)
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
	Fn4966(m, h)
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
func Fn1460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aq, c, ar, as, H, I, at, J, f, q, K, L, g, j, au int32
	var N, O, r, s, P, Q, av, aw, R, k, S, l, T, ax, ay, t int32
	var U, u, V, az, W, X, aA, v, w, x, y, z, aB, aC, e, d int32
	var aD, aE, aF, aG, Y, A, h, i, aH, Z, aI, aa, ab, n, B, aJ int32
	var o, aK, aL, aM, aN, ac, C, aO, ad, ae, af, ag, D, E, aP, aQ int32
	var ah, F, aR, aS, G, aT, ai, aj, aU, ak, al, am, aV, aW, aX, aY int32
	var aZ, an, a0, a1, a2, a3, a4, a5, ao, a6, a7, ap, a8, a9, ba int32
	_, _ = aV, a0
	p = 0
	aq = m.G0
	c = aq - 96
	m.G0 = c
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ar == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-3) <= 4294967293 {
		goto q
	}
	if H == 1 {
		goto r
	}
	f = l0 - -64
	q = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 8 {
		goto s
	}
	t = K
t:
	if t == 6 {
		goto u
	}
	if t != 1 {
		goto v
	}
	U = q
w:
	e = U
	d = 0
c:
	m.StepsLeft = b - 1
	aD = Fn4721(m, l0+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto x
	}
	if e != 0 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if Y != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if A == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn18585(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn5014(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Z = i + 16
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[10])) = 262
	*(*int32)(unsafe.Add(a, _consts[12])) = i
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h+Z))) = uint8(aI)
B:
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	if aa == -1 {
		goto C
	}
	ad = aa
D:
	ae = ad
E:
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	if af != 0 {
		goto F
	}
	ag = 13689600
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	if D == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E != 0 {
		goto I
	}
J:
	ag = D + 32
	goto G
n:
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	if 0 < as {
		goto p
	}
	goto o
i:
	e = L
	d = 0
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	e = q
	d = aC
	goto c
d:
	m.StepsLeft = b - 1
	Fn673(m, w, x, v, z, y)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	I = 1
	m.StepsLeft = b - 1
	Fn672(m, I, 2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		J = 0
		v = J
		w = I
		x = p
		y = p
		z = J
		goto d
	}
a:
	m.StepsLeft = b
	return
r:
	e = 0
	d = p
	goto c
v:
	u = 2
	m.StepsLeft = b - 1
	V = Fn690(m, f, u)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V != 0 {
		e = q
		d = V
		goto c
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	if X == W {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = aA + 16
	w = 6
	x = u
	y = f
	z = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if j == g {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if au&1 != 0 {
		goto L
	}
	R = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(k == g)
	if k == g {
		l = S
		goto e
	}
	if k != 0 {
		R = k
		goto M
	}
	l = S
e:
	T = l
N:
	if T != 0 {
		goto O
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	t = ay
	goto t
L:
	N = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if N == 0 {
		goto P
	}
	O = N + 1
	r = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = O - 1
	P = 0
	Q = base.B2i32(s != P)
	if s == P {
		l = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+r)))
	if aw != g {
		O = s
		r = r + 4
		goto Q
	}
	l = Q
	goto e
P:
	T = 0
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	U = ax
	goto w
K:
	v = W
	w = 9
	x = u
	y = f
	z = 35
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	m.StepsLeft = b - 1
	Fn501(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
j:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aY == 1 {
		goto R
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if a5 != 1 {
		goto f
	}
	if d != 0 {
		goto S
	}
	ao = 8557472
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8740622, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
f:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if a7 == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	if Y == 0 {
		goto j
	}
	goto B
z:
	base.MemoryCopy(m, Z, A, h)
	goto A
C:
	ab = 13689600
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto W
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if B != 0 {
		goto X
	}
Y:
	ab = n + 32
	goto V
Z:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	if aL == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aM != 149 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aN != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	if ac != 0 {
		C = ac
		goto k
	}
g:
	C = o
k:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ad = aO
	goto D
W:
	ae = 0
	goto E
X:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ != 1 {
		goto Z
	}
	goto Y
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+68))
	C = aK
	goto k
l:
	if F == 0 {
		goto ab
	}
	G = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if aT&64 != 0 {
		goto ad
	}
	aj = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	if d == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU&64 != 0 {
		goto ag
	}
	ak = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	al = ai
ai:
	am = c + 16
	m.StepsLeft = b - 1
	aV = Fn3237(m, 0, 13602008, am, al, c+32)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, am)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto j
F:
	ah = af
aj:
	F = ah
	goto l
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	ah = aQ
	goto aj
H:
	F = 0
	goto l
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aP != 1 {
		goto ak
	}
	goto J
ab:
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	G = aS
	goto ac
ad:
	aj = 6
	goto ae
af:
	al = 3
	goto ai
ag:
	ak = 6
	goto ah
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if d != 0 {
		goto al
	}
	an = 0
am:
	m.StepsLeft = b - 1
	a0 = Fn507(m, aZ, an, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if a2 != 1 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Fn502(m, a3, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
al:
	an = d + 16
	goto am
S:
	ao = d + 16
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap != 0 {
		goto an
	}
m:
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
an:
	m.StepsLeft = b - 1
	Fn502(m, ap, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a9 != 0 {
		goto b
	}
	goto m
	goto m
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
	be = *(*int32)(unsafe.Add(b, _consts[22]))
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
	Fn680(m, 2, 8910133, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn680(m, 3, 8910133, 0)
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
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(w-aB*d)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(bn)
	i = ay + aA
	if uint32(d) <= uint32(w) {
		w = aB
		ay = i
		az = F
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn5014(m, i&-8+24)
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
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[23]))))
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
	h = Fn5014(m, g&-8+24)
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
	Fn4509(m, 8759012, f)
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
	bl = *(*int32)(unsafe.Add(b, _consts[22]))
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
	n = Fn5014(m, i&-8+24)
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
	aJ = *(*int32)(unsafe.Add(b, _consts[22]))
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
	Fn4682(m, bp)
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
	H = Fn5014(m, G&-8+24)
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
	F = Fn5014(m, x&-8+24)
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
	Fn4682(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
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
	Fn680(m, 3, 8909336, 0)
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
	Fn680(m, 4, 8909336, 0)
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
func Fn1678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ac, e, v, w, ad, o, ae, af, x, y, ag, d, z, p, ah int32
	var A, B, ai, aj, C, D, E, F, G, H, I, ak, al, q, am, r int32
	var s, an, ao, ap, aq, ar, J, as, c, at, K, au, av, aw, ax, L int32
	var ay, az, N, O, g, h, f, l, t, aA, j, aB, P, aC, aD, Q int32
	var aE, R, S, T, U, V, aF, W, i, k, aG, X, aH, aI, Y, aJ int32
	var Z, aa, ab, n, aK, aL int32
	u = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn690(m, o, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto c
	}
	F = o
	G = 9
	H = x
	I = 4
i:
	m.StepsLeft = b - 1
	Fn673(m, G, H, 0, I, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(s) <= uint32(r) {
		goto j
	}
	J = 1
	as = base.I32_div_u_s(s-J, r)
	m.StepsLeft = b - 1
	c = Fn4544(m, as+J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	K = 1
	m.StepsLeft = b - 1
	au = Fn4548(m, c, K, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = base.I32_div_u_s(ax, L)
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = d + 16
	g = L
	h = az + N<<4
	f = O
	l = N
	t = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = O + aF
	if W != f {
		goto o
	}
	n = l
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL + (n - aK)
	goto b
e:
	if 0 < q {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	Fn680(m, 2, 8896842, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = al
	goto e
f:
	F = C
	G = D
	H = E
	I = 0
	goto i
g:
	m.StepsLeft = b - 1
	Fn672(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		C = u
		D = v
		E = u
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	z = 1
	if w == z {
		r = z
		goto d
	}
	p = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto r
	}
	B = 2
	m.StepsLeft = b - 1
	ai = Fn697(m, p, e+12, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto q
	}
	C = p
	D = 9
	E = B
	goto f
h:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	d = af
	goto c
r:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	q = A
	goto e
j:
	if s == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	an = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn737(m, l1, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	if aA != 0 {
		goto b
	}
	if 2 <= uint32(g) {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[25])))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aE&64 != 0 {
		goto w
	}
	R = 262
x:
	S = Q
	T = R
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h+8))) = T
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = V
	h = h + 16
	f = f + V
	l = l + U
	t = t - U
	goto m
v:
	m.StepsLeft = b - 1
	j = Fn5017(m, g, 1, 24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if g != 0 {
		goto z
	}
A:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+P))) = uint8(aC)
	S = j
	T = 262
	goto y
z:
	base.MemoryCopy(m, P, f, g)
	goto A
w:
	R = 6
	goto x
o:
	i = W - f
	if 2 <= uint32(i) {
		goto B
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[25])))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aJ&64 != 0 {
		goto C
	}
	Z = 262
D:
	aa = Y
	ab = Z
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ab
	n = l + 1
	goto p
B:
	m.StepsLeft = b - 1
	k = Fn5017(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if i != 0 {
		goto F
	}
G:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aH)
	aa = k
	ab = 262
	goto E
F:
	base.MemoryCopy(m, X, f, i)
	goto G
C:
	Z = 6
	goto D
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
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn5013(m, j, 4080)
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
	ax = 13685364
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn4966(m, l0)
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
	Fn5013(m, g, 4088)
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
	Fn4665(m, as)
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
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aL = Fn18572(m, l+16, e+16, T)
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
	aN = 13685348
	aO = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3240(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 13685348
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aV - 1
	m.StepsLeft = b - 1
	Fn4682(m, c)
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
	aG = Fn4520(m, e)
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
	a4 = 13685348
	a5 = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[26])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn3240(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 13685348
	bc = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bc - 1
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
	Fn4682(m, c)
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
	Fn4681(m, f)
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
	Fn4598(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn5011(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30]))) = c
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
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30])))
	m.StepsLeft = a - 1
	aM = Fn2600(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn2360(m, at)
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
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29])))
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
	X = Fn2589(m, c+16396, c+16392, c)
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
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30])))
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
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29])))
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
	al = Fn2589(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30])))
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
	aZ = Fn2585(m, av)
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
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn2631(m, f, g)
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
	af = Fn2631(m, r, q)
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
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[31]))))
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
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[32]))))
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
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[32]))))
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
func Fn2774(m *base.Module, l0 int32, l1 int32) {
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
	U = *(*int32)(unsafe.Add(a, _consts[33]))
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
	d = Fn2319(m)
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
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aM = Fn507(m, aL, 8670817, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn2285(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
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
	f = *(*int32)(unsafe.Add(a, _consts[33]))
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
	aT = Fn2327(m, d, y, e)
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
	aV = Fn2328(m, d, z, e)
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
	aX = Fn2315(m, d, X)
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
	aZ = Fn2329(m, d, aa, e)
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
	a1 = Fn2330(m, d, A, e)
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
	a3 = Fn2331(m, d, ad, e)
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
	a5 = Fn2332(m, d, af, e)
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
	a7 = Fn2317(m, o, d, B, ai)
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
	a9 = Fn2261(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2285(m, d)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aR = Fn507(m, aQ, 8421606, 0)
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
	be = *(*int32)(unsafe.Add(a, _consts[33]))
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
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 9638776
	goto H
}
func Fn3140(m *base.Module, l0 int32, l1 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ab = Fn3137(m, x, 5)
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
	Fn680(m, 2, 8759648, c)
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
	Fn680(m, 3, 8531136, 0)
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
	Fn680(m, 4, 8531136, 0)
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
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[36]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8701848, 0)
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
	Fn3085(m)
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
	B = Fn5014(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3170(m, d, B, aQ+1, c+8)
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
	Fn4966(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3088(m, d)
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
	ah = Fn3141(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3088(m, d)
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
	af = Fn3170(m, d, ae, ae, c+8)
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
	Fn3088(m, d)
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
	aY = Fn3142(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(b, _consts[37]))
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
	aL = 13187376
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
	j = 13685852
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
	A = 8853372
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
	a8 = *(*int32)(unsafe.Add(b, _consts[37]))
	if a8 == 0 {
		goto B
	}
	if f != 0 {
		d = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[3]))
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
	bd = Fn18572(m, x+16, s+16, aH)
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
	Fn3092(m, 13187376, aK, l2, 2, 1, 15, 8568029, aK)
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
	bh = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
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
	Fn18325(m, 0, 2, 8892922, c+32)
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
	ag = Fn4536(m, j, l0, e)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	u = Fn5024(m, l0, e)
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
	ah = Fn4536(m, j, u, e)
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
	Fn18325(m, D, 2, 8835658, c+48)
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
	Fn4966(m, u)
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
	al = 8677848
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
	aY = Fn18479(m, L)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	a0 = Fn18479(m, aZ)
	b = m.M
	a = m.StepsLeft
	as = aY - a0
U:
	if as != 0 {
		goto F
	}
	at = 8896977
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
	a3 = Fn18479(m, S)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	m.StepsLeft = a - 1
	a5 = Fn18479(m, a4)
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
	Fn3092(m, 13187376, aB, l2, 2, 1, 44, 8515370, c)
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
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[4]))))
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
	aW = Fn18479(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn18479(m, I)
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
	a1 = Fn18479(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn18479(m, P)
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
	d = 13187376
	goto a
f:
	X = 0
	goto D
E:
	be = *(*int32)(unsafe.Add(b, uint32(X)))
	d = be
	goto a
G:
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if (bi|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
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
	Fn18325(m, 0, 2, 8893058, c+16)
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
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3495(m)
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
	Fn4681(m, aQ)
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
	ao = Fn4568(m, k)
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
	Fn3305(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 13689280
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
	Fn4600(m, e)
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
	Fn3493(m, f, 0, p, l1, l0)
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
	Fn4404(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn3305(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 13689280
	goto f
o:
	m.StepsLeft = b - 1
	Fn3504(m)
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
	Y = Fn3302(m, C)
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
	g = Fn4540(m)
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
	Fn3287(m)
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
	Fn4600(m, g)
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
	h = Fn4586(m, aA, K)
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
	Fn3295(m)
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
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, y, z, A, c, q, h, O, P, Q, R, S int32
	var B, T, U, V, W, C, X, Y, Z, aa, ab, i, ac, ad, ae, af int32
	var ag, D, ah, ai, d, j, aj, E, ak, al, am, an, r, ao, e, ap int32
	var p, aq, ar, s, as, at, au, av, aw, F, ax, t, ay, f, u, az int32
	var G, aA, n, aB, v, aC, aD, w, H, aE, k, aF, I, aG, aH, aI int32
	var aJ, aK, aL, x, aM, J, aN, K, aO, aP, aQ int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto k
	}
	if o == 10 {
		goto l
	}
	c = l
	q = o
m:
	switch q - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(q) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3495(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aM == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aN - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4681(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4568(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = E
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3500(m, r, l0+ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto r
	}
	t = e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if G&65280 == 0 {
		n = f
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if H&65280 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	q = A
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3494(m, c, l0+U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3493(m, h, l0+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4404(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	if o != 10 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn3302(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ad != 2 {
		d = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	m.StepsLeft = b - 1
	Fn3287(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4600(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
q:
	r = j
	goto g
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto u
	}
	F = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = F
		goto h
	}
	t = F
	goto s
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3308(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto i
t:
	m.StepsLeft = b - 1
	Fn4681(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3563(m, d, l0+ad, l1, l0)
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
	Fn4681(m, aJ)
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
	Fn4681(m, aQ)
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
	Fn4681(m, aV)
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
	j = Fn3566(m, h, l0+ak, l0)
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
	Fn3305(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 13689280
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
	Fn3555(m, s, f, l1, l0)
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
	Fn4681(m, aD)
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
	F = Fn4568(m, e)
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
	Fn3562(m, U, l0+V, l1, l0)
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
	c = Fn4540(m)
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
	Fn3287(m)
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
	Fn4600(m, c)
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
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[41])))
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
func Fn3765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, ab, e, ac, u, E, F, ad, v, q, G, H, I, r, J int32
	var K, ae, af, ag, L, ah, N, ai, aj, k, h, ak, O, al, am, an int32
	var ao, d, ap, f, w, x, aq, s, P, l, ar, y, z, Q, R, i int32
	var t, as, at, S, j, au, av, aw, ax, ay, az, n, aA, aB, aC, T int32
	var aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, p, A, aM, aN, aO, B int32
	var aP, U, aQ, V, aR, aS, aT, C, aU, W, aV, X, aW, aX, aY int32
	var c, Y, D, Z float64
	_, _ = aG, aM
	aa = m.G0
	g = aa - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + ac
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto m
	}
	v = E
	q = u
n:
	switch v - 7 {
	case 0:
		k = q
		goto g
	default:
		r = v
		J = q
	case 3:
		goto o
	}
p:
	switch r - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(r) {
		goto s
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3287(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aP == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4681(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aU == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aV - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4681(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aY + 28
m:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	v = ad
	q = F
	goto n
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ak) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	O = Fn4568(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 != 0 {
		d = O
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an - 1
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ao
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ap - 1 {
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
	default:
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	Fn3764(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = G + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if I == 7 {
		k = H
		goto g
	}
	r = I
	J = H
	goto p
q:
	L = 0
	m.StepsLeft = b - 1
	Fn4505(m, L, 8468478, L)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, K, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	N = 0
	m.StepsLeft = b - 1
	Fn4505(m, N, 8681503, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto j
f:
	m.StepsLeft = b - 1
	aM = Fn4597(m, d, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
A:
	m.StepsLeft = b - 1
	Fn3296(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
w:
	p = 1
	goto e
v:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aG = Fn4594(m, d, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aF
	goto d
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 == 0 {
		goto B
	}
C:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto D
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto E
	}
	n = base.I32_trunc_sat_f64_s(c)
k:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4600(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	p = av
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		o = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto H
	}
I:
	s = f + 16
	P = g + 12
	l = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(ar == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = l
		goto c
	}
	Q = x - y
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= z) != 0 {
		j = l
		goto c
	}
	i = z - 48
	t = y + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if x == t {
		goto K
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	S = (at - 48) & 255
	if 9 < uint32(S) {
		j = l
		goto c
	}
	i = i*10 + S
	t = t + 1
	goto J
H:
	if w != 45 {
		o = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((aq-58)&255) < 246 {
		o = f
		goto d
	}
	goto I
L:
	if j == 0 {
		o = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = au
	goto f
c:
	goto L
K:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if as == 45 {
		goto M
	}
	if i < 0 {
		j = l
		goto c
	}
N:
	j = 1
	goto c
M:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto N
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	goto C
D:
	m.StepsLeft = b - 1
	Fn4691(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	goto k
E:
	m.StepsLeft = b - 1
	Fn4691(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto O
	}
	Z = D
P:
	n = base.I32_trunc_sat_f64_u(Z)
	goto k
O:
	Z = base.F64_add(base.F64_ceil(D), Y)
	goto P
F:
	m.StepsLeft = b - 1
	Fn4692(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
l:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	if aE == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5014(m, h&-8+24)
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
	g = Fn3254(m, c, F, 512)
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
	d = Fn5014(m, j&-8+24)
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
	al = Fn4464(m, g, d, 0)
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
	Fn3317(m, e)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[42]))
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(aQ-l) < uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = l + y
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
	R = Fn3315(m, l0)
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
	Fn4505(m, S, 8923116, n)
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
	Fn4966(m, c)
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
	an = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
	Fn3292(m, g, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	m.StepsLeft = b - 1
	Fn3293(m, e)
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
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4457(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = v
	goto b
v:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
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
	z = Fn3260(m, y)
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
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, f, p, q, K, L, r, N, s, O, P, Q, d, R, S int32
	var c, i, t, T, U, V, u, W, X, Y, Z, aa, ab, v, ac, g int32
	var w, x, y, j, ad, ae, af, k, z, ag, ah, ai, aj, ak, l, al int32
	var am, n, A, an, B, e, ao, C, D, ap, aq, ar, as, E, at, F int32
	var au, av, aw, G, ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH int32
	var I, aI, aJ, aK, aL, o int32
	var aM int64
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto i
	}
	r = q
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if N&2 != 0 {
		goto k
	}
	d = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch R - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	}
p:
	H = 0
	m.StepsLeft = b - 1
	Fn4505(m, H, 8497193, H)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aL
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
i:
	m.StepsLeft = b - 1
	Fn3305(m, p, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 13689280
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	s = 0
	m.StepsLeft = b - 1
	Fn4505(m, s, 8521143, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = 1
	goto d
m:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = aM
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aH != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	Fn204(m, f, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
n:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if t == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == i {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, d, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C != 0 {
		goto w
	}
	D = e
x:
	if D == 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = E
	at = *(*int32)(unsafe.Add(a, uint32(e)+64))
	F = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if F == E {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4665(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto l
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if V == 0 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if aa == 0 {
		goto B
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + am
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
g:
	o = l1 + 28
	goto d
A:
	u = 0
	m.StepsLeft = b - 1
	Fn4505(m, u, 8641508, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ab == 0 {
		k = c
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if v == 0 {
		goto C
	}
	j = v
D:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ad != 0 {
		k = j
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn206(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = ae
h:
	if k != f {
		goto u
	}
	z = 0
	m.StepsLeft = b - 1
	Fn4505(m, z, 8555683, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if w != 0 {
		g = w
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if x != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	j = g
	goto D
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = y
	goto G
w:
	D = B
	goto x
y:
	if C == 0 {
		goto H
	}
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8520644, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
z:
	m.StepsLeft = b - 1
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto r
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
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
	am = Fn18572(m, k+16, f+16, E)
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
	aq = Fn4455(m, ap, H)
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
	Fn4505(m, 0, 8788926, e)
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
	Fn4686(m, n)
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
	Fn3270(m, x)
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
	N = 8727657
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
	Fn4505(m, 0, 8788792, e+32)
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
	N = 8647839
	goto E
F:
	O = 8762428
	goto G
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8398113, e+16)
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
	Fn3285(m, c, f)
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
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn4478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, j, z, W, X, Y, Z, aa, k, A, c, l, f, n, o, B int32
	var ab, p, q, ac, C, ad, D, E, r, s, e, ae, af, F, t, ag int32
	var ah, G, H, ai, aj, u, I, ak, J, g, v, al, w, d, K, am int32
	var L, an, ao, N, ap, O, aq, ar, as, at, P, au, Q, av, aw, ax int32
	var ay, az, R, S, T, aA, h, x, i, aB, U, aC, aD, aE, aF, V int32
	var aG int32
	var aH, aI, aJ, aK int64
	y = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 1 < uint32(j) {
		goto b
	}
	z = 0
	if base.B2i32(l3 == z)|base.B2i32(j == z) != 0 {
		goto c
	}
	if l1 != 152 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4294967296
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Y&4 != 0 {
		goto f
	}
	k = j
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != A {
		goto h
	}
	r = k
	s = 12
	e = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(e) {
		F = r
		t = e
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+s))) = e
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = af
	s = s + 24
	e = e + 1
	goto i
f:
	m.StepsLeft = b - 1
	Fn4557(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = aa
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ag&4 == 0 {
		goto j
	}
	u = F
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao&4 != 0 {
		goto m
	}
	N = 631
n:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 == O {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4557(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	F = c
	t = c
	goto e
h:
	c = 0
	l = 8
	f = y
	n = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(f) {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = o + l
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab != 0 {
		goto r
	}
	D = c
	E = n
s:
	c = D
	l = l + 24
	f = f + 1
	n = E
	goto q
r:
	if c != f {
		goto t
	}
	C = o
u:
	*(*int32)(unsafe.Add(a, uint32(C+c*24)+12)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = c + 1
	E = ad
	goto s
t:
	p = o + c*24
	q = B - 8
	aH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aJ
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ac
	goto u
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = ah << 2
	H = 0 - G
	if H != 0 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = aj
	goto k
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ai+G, int32(255), H)
	goto w
o:
	m.StepsLeft = b - 1
	Fn4554(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as&4 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = at<<4 | 8
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if av&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ay = Fn5014(m, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = ay
z:
	S = au<<2 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	T = R + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA | 20
	h = Q
	x = 0
	i = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) < uint32(aB) {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aD&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4966(m, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(aF-8))) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aG-4))) = V
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, 2775)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	v = 20
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == t {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = al + v
	*(*int32)(unsafe.Add(a, uint32(w-4))) = g
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d != 0 {
		goto F
	}
G:
	g = g + 1
	v = v + 24
	goto E
F:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	L = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	if K&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto G
H:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	N = 2776
	goto n
y:
	m.StepsLeft = b - 1
	aw = Fn4964(m, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = aw
	goto z
B:
	aK = *(*int64)(unsafe.Add(a, uint32(h)))
	U = 8
	aC = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = aC
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	h = h + 24
	x = x + 1
	i = i + 16
	goto A
C:
	m.StepsLeft = b - 1
	Fn18598(m, S)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn4665(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, o, p, D, i, E, F, d, q, G, r, s, H, I, J int32
	var K, L, N, O, P, e, Q, t, u, v, R, f, w, x, g, S int32
	var T, U, j, V, y, W, X, k, Y, z, Z, l, aa, ab, n, ac int32
	var c, ad, ae, A, B, af, ag int32
	_, _ = H, af
	C = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if J != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if K&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 100 <= O {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	f = R
k:
	if 999999999 < uint32(f) {
		goto b
	}
	w = 999990000
	if uint32(w) <= uint32(f) {
		goto l
	}
	x = f
m:
	g = x + 10000
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(g) <= uint32(S) {
		j = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn4666(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(U) < uint32(g) {
		goto b
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, _consts[50])) = j
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(X) {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = *(*int32)(unsafe.Add(a, _consts[52]))
	if l != aa {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4666(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = *(*int32)(unsafe.Add(a, _consts[52]))
	if n == ac {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = n + 1
	c = n
f:
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 524288
	if uint32(A) <= uint32(c) {
		goto q
	}
	B = c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae&1023 | B<<10 - 1073741824
	af = 13688768
	ag = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ag + 1
c:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(E) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = i + 1
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	d = i
	q = F
t:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 524288
	if uint32(r) <= uint32(d) {
		goto u
	}
	s = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G&1023 | s<<10 - 1073741824
	H = 13688768
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = I + 1
	goto h
s:
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	p = 2
	D = *(*int32)(unsafe.Add(a, uint32(o+h<<(uint(p)%32))))
	*(*int32)(unsafe.Add(a, _consts[46])) = int32(uint32(D) >> (uint(p) % 32))
	d = h
	q = o
	goto t
u:
	s = d&524287 | r
	goto v
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(e) <= uint32(Q) {
		f = e
		goto k
	}
	if uint32(e) < 10002 {
		goto b
	}
	t = 10001
	u = e - 10000
	if uint32(u) <= uint32(t) {
		goto w
	}
	v = u
x:
	j = v
	goto e
w:
	v = t
	goto x
l:
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4681(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	z = 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[46])) = int32(uint32(Z) >> (uint(z) % 32))
	c = k
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[49])) = l + 1
	c = l
	goto f
q:
	B = c&524287 | A
	goto r
}
func Fn4757(m *base.Module, l0 int32) {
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
	Fn4499(m, 2, 8805378, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4682(m, b)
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
		B = 8599186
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
	Fn4507(m, 8507315, d)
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
	Fn4682(m, b)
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
	Fn4499(m, 2, 8805290, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4682(m, b)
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
	I = Fn4756(m, j, d+28, d+8)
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
	Fn4499(m, 8192, 8732503, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4682(m, b)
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
	Fn4499(m, 8192, 8762024, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b)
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
	Fn4966(m, R)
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
	Fn4966(m, N)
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
	Fn4966(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn18598(m, e)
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
	B = 8641412
	goto f
s:
	f = 8654103
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn5562(m *base.Module, l0 int32, l1 int32) {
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
	Fn5559(m, l1)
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
	aV = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ai = *(*int32)(unsafe.Add(a, _consts[55]))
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
	as = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[55]))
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
	az = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn5586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, v, af, w, ag, ah, ai, aj, ak, x, o int32
	var y, z, A, al, B, C, am, q, an, h, D, E, F, G, ao, H int32
	var ap, I, aq, r, s, t, u, J, ar, K, k, as, at, L, p, N int32
	var O, P, au, Q, R, av, g, aw, S, T, U, V, b, c, d, ax int32
	var ay, az, aA int32
	var W, X, Y, Z, l, i, n, j float64
	f = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aa - 2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		b = l1
		c = l2
		d = f
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = e - 1
	Fn5562(m, ax, b)
	a = m.M
	e = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = e - 1
	Fn5562(m, az, c)
	a = m.M
	e = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = e
	return d
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ao - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ah - 2 {
	case 0:
		goto k
	case 1:
		h = l2
		goto d
	case 2:
		goto l
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ab - 2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if v != 0 {
		goto o
	}
	w = 0
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l1
	c = l2
	d = base.B2i32(w == ag)
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	X = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ae == base.F64_gt(W, X)|base.F64_lt(W, X))
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(ac == ad)
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = base.B2i32(af != 0)
	goto p
d:
	l = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(l, l) != 0 {
		b = l1
		c = h
		d = f
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(i, i) != 0 {
		b = l1
		c = h
		d = f
		goto a
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto q
	}
	D = -1
r:
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	E = 0
t:
	switch E + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto w
	}
	F = -1
x:
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto y
	}
	G = 0
z:
	switch G + 1 {
	case 0, 2:
		b = l1
		c = h
		d = f
		goto a
	default:
	}
	b = l1
	c = h
	d = base.F64_eq(i, l)
	goto a
l:
	m.StepsLeft = e - 1
	Fn5561(m, l0, l2)
	a = m.M
	e = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn5589(m, l0, 1)
	a = m.M
	e = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x < o {
		goto A
	}
	q = x
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		h = q
		goto d
	}
	b = l1
	c = q
	d = f
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	Z = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ai == base.F64_gt(Y, Z)|base.F64_lt(Y, Z))
	goto a
b:
	m.StepsLeft = e
	return 0
A:
	y = 1
	z = o - y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != y {
		goto C
	}
	B = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	C = A + z<<2
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	q = am
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(A+o<<2-8)))
	B = al
	goto D
u:
	b = l1
	c = h
	d = base.F64_eq(i, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
v:
	b = l1
	c = h
	d = base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
q:
	D = 1
	goto r
s:
	E = D
	goto t
w:
	F = 1
	goto x
y:
	G = F
	goto z
i:
	m.StepsLeft = e - 1
	Fn5561(m, l0, l1)
	a = m.M
	e = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn5589(m, l0, 1)
	a = m.M
	e = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	L = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L < p {
		goto E
	}
	g = L
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(n, n) != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	if base.F64_ne(j, j) != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	if base.F64_gt(n, float64(0)) != 0 {
		goto G
	}
	S = -1
H:
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	T = 0
J:
	switch T + 1 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto M
	}
	U = -1
N:
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	V = 0
P:
	switch V + 1 {
	case 0, 2:
		b = g
		c = l2
		d = f
		goto a
	default:
	}
	b = g
	c = l2
	d = base.F64_eq(j, n)
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if r == s {
		goto Q
	}
	if r == 0 {
		goto R
	}
	if s == 0 {
		goto S
	}
	t = r
	u = s
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J != ar {
		goto U
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto T
	}
	k = 1
c:
	b = l1
	c = l2
	d = k
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H != 0 {
		goto V
	}
	I = 0
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(I == aq)
	goto a
V:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = base.B2i32(ap != 0)
	goto W
Q:
	k = 1
	goto c
R:
	k = 0
	goto c
S:
	k = 0
	goto c
U:
	k = 0
	goto c
E:
	N = 1
	O = p - N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != N {
		goto X
	}
	Q = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = P + O<<2
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	g = av
	goto F
X:
	au = *(*int32)(unsafe.Add(a, uint32(P+p<<2-8)))
	Q = au
	goto Y
K:
	b = g
	c = l2
	d = base.F64_eq(j, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
L:
	b = g
	c = l2
	d = base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
G:
	S = 1
	goto H
I:
	T = S
	goto J
M:
	U = 1
	goto N
O:
	V = U
	goto P
}
func Fn5663(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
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
	au = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn6084(m *base.Module, l0 int32, l1 int32) {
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
	an = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn5520(m, ab, aa, av, 1, l0+384)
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
	Fn5520(m, V, U, ar, 1, l0+384)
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
func Fn6137(m *base.Module, l0 int32) {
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
	X = Fn6056(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8972133
	i = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 74, 3, i, i, i, i, 8515931, d+16)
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
	q = Fn6138(m, l0, ah)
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
	af = Fn6056(m, l0)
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
	am = Fn6056(m, l0)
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
	as = Fn6056(m, l0)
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
	az = Fn6056(m, l0)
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
	Fn6054(m, l0, 73, 0)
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
	u = 8680015
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 76, 3, F, u, v, v, 8963955, d)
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
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	oH = Fn6437(m, l0, x, t, oG)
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
	oJ = Fn6436(m, bZ+bY, x, t, oI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+bY))) = oJ
	if y == 2 {
		goto a
	}
	b0 = 8
	oK = *(*int32)(unsafe.Add(a, uint32(aj+b0)))
	m.StepsLeft = b - 1
	oL = Fn6436(m, bZ+b0, x, t, oK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai+b0))) = oL
	if uint32(y) < 4 {
		goto a
	}
	b1 = 12
	oM = *(*int32)(unsafe.Add(a, uint32(aj+b1)))
	m.StepsLeft = b - 1
	oN = Fn6436(m, bZ+b1, x, t, oM)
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
	oP = Fn6436(m, f8+l0, x, t, oO)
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
	oF = Fn6437(m, l0, x, t, 0)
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
	Fn6449(m, l0, l1, l2, s, aw, aw, eH)
	a = m.M
	b = m.StepsLeft
	eI = l0 + l3<<2
	m.StepsLeft = b - 1
	Fn6449(m, eI, c, d, s, l4, l5, eH)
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
	Fn6449(m, l6+l3<<(uint(id)%32), l6, l6+s<<(uint(id)%32), s, ie, ie, ig)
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
	Fn6448(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6448(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = ak
	goto b
B:
	m.StepsLeft = b - 1
	Fn6448(m, l6, l1, c, q, u)
	a = m.M
	b = m.StepsLeft
	gM = 0
	m.StepsLeft = b - 1
	Fn6448(m, l6+z, l2, d, r, gM-l5)
	a = m.M
	b = m.StepsLeft
	A = gM
	goto b
A:
	m.StepsLeft = b - 1
	Fn6448(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6448(m, l6+z, d, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn6448(m, l6, c, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6448(m, l6+z, l2, d, r, 0-l5)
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
func Fn7157(m *base.Module, l0 int32, l1 int32) int32 {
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
	be = 8853197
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, cF, 8806198)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 107, cG, cG)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8806198)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 105, cH, cH)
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
	cM = 8992979
	cN = m.G0
	j = cN - 32
	C = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(j))) = C
	O = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if O == g {
		goto w
	}
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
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
	cU = 8992979
	cV = m.G0
	l = cV - 32
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l))) = D
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if Y == 0 {
		goto z
	}
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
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
	bA = 8827153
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8806198)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 106, bQ, bQ)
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
	P = 8992980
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
	da = 8952350
	db = m.G0
	o = db - 32
	F = 0
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(o))) = F
	av = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	if av == 0 {
		goto L
	}
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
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
	bY = 8852906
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
	dl = 8992979
	dm = m.G0
	q = dm - 32
	G = 0
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(q))) = G
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if aI == 0 {
		goto T
	}
	dn = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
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
	dr = 8903280
	ds = m.G0
	f = ds - 32
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if aR != 0 {
		goto W
	}
X:
	m.StepsLeft = a - 1
	du = Fn18577(m, h, base.I32_extend8_s(aR))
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
	r = Fn8015(m, h)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dx)
	dA = 8992979
	dB = m.G0
	s = dB - 32
	I = 0
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+16)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(s))) = I
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if aX == 0 {
		goto Y
	}
	dC = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, cs, 8806198)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 130, ct, ct)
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
	Z = 8992980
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
	c1 = 8992897
	c2 = m.G0
	n = c2 - 32
	E = 0
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(n))) = E
	am = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if am == 0 {
		goto ah
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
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
	an = 8992898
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
	aw = 8952351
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8806198)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bX = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 112, bX, bX)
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
	aJ = 8992980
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
	aS = 8903281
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
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	if dt != 0 {
		goto aq
	}
	goto X
Y:
	a5 = 0
	goto j
Z:
	aY = 8992980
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8806198)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cp = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 114, cp, cp)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, cq, 8806198)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 129, cr, cr)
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
	dU = *(*int32)(unsafe.Add(b, uint32(cy<<2)+uint32(_consts[65])))
	ba = dU
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8415795)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cz = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 103, cz, cz)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cE = 0
	goto az
}
func Fn7532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8993003
	m.StepsLeft = c - 1
	F = Fn6342(m, l0, 8412492, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8853619
	m.StepsLeft = c - 1
	K = Fn6342(m, l0, 8412492, b+16)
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
	P = Fn6342(m, l0, 8778188, b)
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
	z = 8993003
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = b + 80 + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar<<8 | as
	m.StepsLeft = c - 1
	at = Fn6342(m, l0, 8503694, b - -64)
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
	av = Fn6330(m, l0, 8853619)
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
	X = Fn6342(m, l0, 8757309, b+48)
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
	ax = Fn6330(m, l0, 8853619)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	az = Fn6330(m, l0, 8853619)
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
	z = 8853619
	goto z
}
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	m.StepsLeft = b - 1
	K = Fn6342(m, l2, 8852873, c+176)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8993003
	h = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	m.StepsLeft = b - 1
	N = Fn6342(m, l2, 8951636, c+160)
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
	V = Fn6342(m, l2, 8916111, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8993003
	m.StepsLeft = b - 1
	X = Fn6342(m, l2, 8951671, c+112)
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
	Fn6540(m, l2, n, Z, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	m.StepsLeft = b - 1
	ac = Fn6342(m, l2, 8951573, c+96)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	f = Fn6420(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8993003
	m.StepsLeft = b - 1
	at = Fn6342(m, l2, 8950120, c - -64)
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
	Fn6540(m, l2, n, ax, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8993003
	m.StepsLeft = b - 1
	az = Fn6342(m, l2, 8951601, c+48)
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
	aH = Fn6561(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	m.StepsLeft = b - 1
	aJ = Fn6342(m, l2, 8515931, c+32)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	m.StepsLeft = b - 1
	aL = Fn6342(m, l2, 8952290, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn6540(m, l2, n, aN, aO)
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
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8993003
	u = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u
	m.StepsLeft = b - 1
	Q = Fn6342(m, l2, 8503599, c+144)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn6540(m, l2, u, S, T)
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
	ag = Fn7085(m, f, 0, base.I32_wrap_i64(D), af)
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
	aj = Fn6348(m, o, 20, 8778478, c+80)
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
	am = Fn18585(m, o)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	m.StepsLeft = b - 1
	an = Fn7089(m, p, e)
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
	Fn6418(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
z:
	m.StepsLeft = b - 1
	ao = Fn6414(m, f, e)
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
	aq = Fn7086(m, l2, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto C
n:
	m.StepsLeft = b - 1
	av = Fn6342(m, l2, 8667882, 0)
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
	aF = Fn6342(m, l2, 8782659, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8992977
	m.StepsLeft = b - 1
	aR = Fn6342(m, l2, 8515931, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = Fn8576(m, l3)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8888199)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 136, ab, ab)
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
	Fn8430(m, f)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11742(m, h, g, 8993003, 0)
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
	ba = Fn6495(m, a9)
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
	x = Fn11736(m, c, 8993003, 0)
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
	bh = Fn8522(m, bg, x, c, 0)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8888199)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 110, aE, aE)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8888199)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 110, a0, a0)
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
	d = Fn8429(m)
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
	bk = Fn8436(m, d, l3, 0)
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
	bm = Fn8437(m, d, 10818576, 8)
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
	bo = Fn8437(m, d, l2, k)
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
	bs = Fn8439(m, d, aJ, 0)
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
	bu = Fn8642(m, n, aI, aJ, k, aK)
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
	bq = Fn8437(m, d, e, c)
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
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn11737(m, 72, 8993003, k)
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
	Fn11732(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11733(m, 8993003, 0, 8591598)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = d - 1
	Fn11734(m, 6, 524294, n, n)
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
	o = Fn6744(m, l1)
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
	x = Fn11494(m, l2)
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
	Fn11740(m, b, 8993003, 0)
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
	Fn11732(m)
	a = m.M
	d = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11733(m, 8993003, 0, 8591598)
	a = m.M
	d = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = d - 1
	Fn11734(m, 6, 193, s, s)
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
	Fn11740(m, ak, 8993003, 0)
	a = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	Fn11491(m, am)
	a = m.M
	d = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11740(m, b, 8993003, 0)
	a = m.M
	d = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8410(m *base.Module, l0 int32) int32 {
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
	b = Fn11737(m, 92, 8993003, p)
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
	Fn8405(m, b)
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
	t = Fn6295(m, s)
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
	Fn7580(m, ag)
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
	Fn7580(m, al)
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
	Fn7580(m, aq)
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
	Fn7580(m, av)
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
	aD = Fn8220(m, S, aB, d+12, aC)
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
	Fn8254(m, aG)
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
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = 10826144
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = w + l2
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1020
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&X)+uint32(_consts[69]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&X)+uint32(_consts[66]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&X)+uint32(_consts[67]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[68]))))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[69]))))
	bp = *(*int32)(unsafe.Add(a, uint32(e+208)))
	ab = 1020
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&ab)+uint32(_consts[66]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&ab)+uint32(_consts[67]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&ab)+uint32(_consts[68]))))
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&d)+uint32(_consts[69]))))
	c = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(c)%32))+uint32(_consts[70])))
	B = 22
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(B)%32))&d)+uint32(_consts[69]))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(c)%32))+uint32(_consts[71])))
	C = 6
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&d)+uint32(_consts[69]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<(uint(c)%32))+uint32(_consts[72])))
	D = 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z&D<<(uint(c)%32))+uint32(_consts[69]))))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<(uint(c)%32))+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(i))) = bF ^ bH ^ bJ ^ bL
	a2 = i + 4
	E = *(*int32)(unsafe.Add(a, uint32(a2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(A)%32))&d)+uint32(_consts[69]))))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<(uint(c)%32))+uint32(_consts[70])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(B)%32))&d)+uint32(_consts[69]))))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<(uint(c)%32))+uint32(_consts[71])))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(C)%32))&d)+uint32(_consts[69]))))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<(uint(c)%32))+uint32(_consts[72])))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E&D<<(uint(c)%32))+uint32(_consts[69]))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(c)%32))+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN ^ bP ^ bR ^ bT
	a3 = i + 8
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&d)+uint32(_consts[69]))))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(c)%32))+uint32(_consts[70])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(B)%32))&d)+uint32(_consts[69]))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(c)%32))+uint32(_consts[71])))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&d)+uint32(_consts[69]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<(uint(c)%32))+uint32(_consts[72])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(F&D<<(uint(c)%32))+uint32(_consts[69]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(c)%32))+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV ^ bX ^ bZ ^ b1
	a4 = i + 12
	G = *(*int32)(unsafe.Add(a, uint32(a4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(A)%32))&d)+uint32(_consts[69]))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(c)%32))+uint32(_consts[70])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(B)%32))&d)+uint32(_consts[69]))))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(c)%32))+uint32(_consts[71])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(C)%32))&d)+uint32(_consts[69]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<(uint(c)%32))+uint32(_consts[72])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G&D<<(uint(c)%32))+uint32(_consts[69]))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<(uint(c)%32))+uint32(_consts[73])))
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
	L = 10826144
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
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&O)+uint32(_consts[66]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&O)+uint32(_consts[67]))))
	am = 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[68]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&O)+uint32(_consts[69]))))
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
	Q = 10826144
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = u + l2
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&R)+uint32(_consts[69]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&R)+uint32(_consts[66]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&R)+uint32(_consts[67]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[68]))))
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
func Fn9116(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn9110(m, s)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8484536)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, f, N, N)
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
	aK = Fn6712(m, c, int32(uint32(aJ)>>3)&1)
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
	aq = Fn6727(m, c, l0+181, x)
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
	am = Fn6712(m, c, al)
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
	ag = Fn6727(m, c, e, w)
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
	aj = Fn6733(m, c, e, ai)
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
	Z = Fn6727(m, c, e, v)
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
	ac = Fn6733(m, c, e, ab)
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
	V = Fn6712(m, c, u)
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
	T = Fn6712(m, c, S)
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
	Q = Fn6712(m, c, P)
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
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn9271(m, g, l5, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, g, l4, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, g, l3, cF)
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
	Fn9271(m, d, l3, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, d, l5, i)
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
	Fn9271(m, e, l3, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, e, l5, j)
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
	Fn9271(m, f, l5, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, f, l4, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9271(m, f, l3, b1)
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
func Fn9667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = Fn9668(m, l0, l3)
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
	k = Fn8576(m, E)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640392)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, u, H, H)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640388)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 130, B, B)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640388)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 131, C, C)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640392)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, F, F)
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
	l = Fn8660(m)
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
	ay = Fn8657(m, l, ap, ao, E, 0)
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
	c = Fn8660(m)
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
	aB = Fn8662(m, c, l)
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
	aD = Fn8658(m, c, an, D)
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
	aF = Fn8658(m, c, g+12, 4)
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
	aH = Fn8659(m, c, J, 0)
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
	Fn8661(m, d)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8661(m, l)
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
	aJ = Fn8662(m, c, l)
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
	aL = Fn8658(m, c, N, k)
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
	aN = Fn8659(m, c, N, 0)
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
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn6506(m, l0, l1, y)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579027)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 524291, ag, ag)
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
	Fn7004(m, H)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, G)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586763)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, V, aA, aA)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, U)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, T)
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
	Fn6431(m, f)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8047(m, aB)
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
	aL = Fn7006(m, w, x+12)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ae, 8579027)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 786690, af, af)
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
	u = Fn8050(m, q)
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
	c = Fn6427(m, aV)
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
	Fn6432(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6434(m, c)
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
	e = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6253(m, 1)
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
	a4 = Fn6908(m, p, o, c)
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
	a8 = Fn6901(m, p, a7)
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
	ba = Fn8071(m, q, u, p, al, al, c)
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
	bc = Fn8066(m, q, u, ak, 0, c)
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
	be = Fn6466(m, e, s, ak, o, c)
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
	bh = Fn6464(m, l, o, e)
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
	bk = Fn6901(m, l, bj)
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
	bx = Fn6461(m, d, I, 13188376)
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
	bz = Fn8073(m, q, d, d, c)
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
	bB = Fn6488(m, l, e, t, c)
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
	bD = Fn6484(m, l, l, I, t, c)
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
	bF = Fn6469(m, l, p, l, o)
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
	bH = Fn6488(m, l, l, t, c)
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
	bJ = Fn6483(m, d, l, d, t, c)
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
	r = Fn6370(m)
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
	bR = Fn6908(m, p, o, c)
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
	Fn6496(m, bN)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	Fn6496(m, bP)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aJ, 8579027)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 786691, aK, aK)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579027)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 786691, aM, aM)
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
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn8406(m, af, ag, ah)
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
	aj = Fn8273(m, i, 8192)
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
	Fn8405(m, i)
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
	e = Fn8406(m, aC, aD, aE)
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
	f = Fn8222(m)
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
	aI = Fn8215(m, f, aH)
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
	aK = Fn8244(m, f, l3+aA*G, aB)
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
	aM = Fn8270(m, e)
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
	aO = Fn8271(m, e, f)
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
	aQ = Fn8272(m, e, l1+G<<5, c+28)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8648641)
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
	Fn11734(m, 57, 786691, 8416852, c)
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
	Fn6408(m, l1, a2+32)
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
	Fn8405(m, N)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8226(m, L)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, s, 8648641)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 128, t, t)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, v, 8648641)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, 8599810, 0)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, w, 8648641)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	m.StepsLeft = b - 1
	Fn11734(m, 57, 251, 8416721, c+16)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8648680)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 151, B, B)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8648680)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 150, D, D)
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
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	au = 37
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	av = 45
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	aw = 53
	Z = 56
	vH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	bU = base.I32_wrap_i64(a4)
	j = 6
	u = 16320
	vI = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&u)+uint32(_consts[77])))
	bV = base.I32_wrap_i64(a3)
	aa = 2
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	bW = base.I32_wrap_i64(a2)
	ab = 10
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	bX = base.I32_wrap_i64(a1)
	ac = 18
	vL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	gO = vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ (vK ^ vL))))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[74])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[75])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[76])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[81])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[77])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[78])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[80])))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vT = *(*int64)(unsafe.Add(a, uint32(mJ<<(uint(j)%32))+uint32(_consts[79])))
	gP = gO ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ (vS ^ vT)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	bY = base.I32_wrap_i64(a8)
	vU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	vV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	vW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	vX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	vY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	vZ = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&u)+uint32(_consts[77])))
	v0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	gQ = vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ (v0 ^ v1))))))
	v2 = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[80])))
	v3 = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[74])))
	v4 = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[75])))
	v5 = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[76])))
	v6 = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[81])))
	v7 = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[77])))
	v8 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[79])))
	v9 = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[78])))
	gR = gQ ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ (v8 ^ v9)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gR
	wa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	bZ = base.I32_wrap_i64(a7)
	wb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	wc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	wd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	we = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	wf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	wg = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&u)+uint32(_consts[77])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	gS = wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ (wg ^ wh))))))
	wi = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[79])))
	wj = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[80])))
	wk = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[74])))
	wl = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[75])))
	wm = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[76])))
	wn = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[81])))
	wo = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[78])))
	wp = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[77])))
	gT = gS ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ (wo ^ wp)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gT
	wq = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&u)+uint32(_consts[77])))
	wr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	b0 = base.I32_wrap_i64(a6)
	ws = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	b1 = base.I32_wrap_i64(a5)
	wt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	wu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	wv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	ww = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	wx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	gU = wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ (ww ^ wx))))))
	wy = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[77])))
	wz = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[78])))
	wA = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[79])))
	wB = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[80])))
	wC = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[74])))
	wD = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[75])))
	wE = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[81])))
	wF = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[76])))
	gV = gU ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ (wE ^ wF)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gV
	wG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	wH = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&u)+uint32(_consts[77])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	wK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	wN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	gW = wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ (wM ^ wN))))))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[81])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[77])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[78])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[79])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[80])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[74])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[76])))
	wV = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[75])))
	gX = gW ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ (wU ^ wV)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gX
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	wX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	wY = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&u)+uint32(_consts[77])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	w1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	w3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	gY = wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ (w2 ^ w3))))))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[76])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[81])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[77])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[78])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[79])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[80])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[75])))
	xb = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[74])))
	gZ = gY ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ (xa ^ xb)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gZ
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	xe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	xf = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(j)%32)&u)+uint32(_consts[77])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	xi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	xj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	g0 = xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ (xi ^ xj))))))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[75])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[76])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[81])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[77])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[78])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[79])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[74])))
	xr = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[80])))
	g1 = g0 ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ (xq ^ xr)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g1
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&u)+uint32(_consts[78])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&u)+uint32(_consts[79])))
	xu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ac)%32))&u)+uint32(_consts[80])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[74])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[75])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[76])))
	xy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[77])))
	xz = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[77])))
	xA = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&u)+uint32(_consts[77])))
	g2 = xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ (xz ^ xA)))))))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[78])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[79])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[80])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[74])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[75])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[76])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[77])))
	xI = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[81])))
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
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	aq = 37
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	ar = 45
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	as = 53
	V = 56
	td = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	bJ = base.I32_wrap_i64(aW)
	i = 6
	s = 16320
	te = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&s)+uint32(_consts[77])))
	bK = base.I32_wrap_i64(aV)
	W = 2
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&s)+uint32(_consts[78])))
	bL = base.I32_wrap_i64(aU)
	X = 10
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&s)+uint32(_consts[79])))
	bM = base.I32_wrap_i64(aT)
	Y = 18
	th = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	f1 = ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ (tg ^ th))))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[74])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[75])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[76])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[81])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[77])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[78])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[80])))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	tp = *(*int64)(unsafe.Add(a, uint32(lv<<(uint(i)%32))+uint32(_consts[79])))
	f2 = f1 ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ (to ^ tp)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f2
	bN = base.I32_wrap_i64(a0)
	tq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	tr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	ts = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	tt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	tu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	tv = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&s)+uint32(_consts[77])))
	tw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&s)+uint32(_consts[78])))
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&s)+uint32(_consts[79])))
	f3 = tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ (tw ^ tx))))))
	ty = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[80])))
	tz = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[74])))
	tA = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[75])))
	tB = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[76])))
	tC = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[81])))
	tD = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[77])))
	tE = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[79])))
	tF = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[78])))
	f4 = f3 ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ (tE ^ tF)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f4
	tG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&s)+uint32(_consts[79])))
	bO = base.I32_wrap_i64(aZ)
	tH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	tI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	tJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	tK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	tL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	tM = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&s)+uint32(_consts[77])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&s)+uint32(_consts[78])))
	f5 = tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ (tM ^ tN))))))
	tO = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[79])))
	tP = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[80])))
	tQ = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[74])))
	tR = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[75])))
	tS = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[76])))
	tT = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[81])))
	tU = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[78])))
	tV = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[77])))
	f6 = f5 ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ (tU ^ tV)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f6
	tW = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&s)+uint32(_consts[77])))
	tX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&s)+uint32(_consts[78])))
	bP = base.I32_wrap_i64(aY)
	tY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&s)+uint32(_consts[79])))
	bQ = base.I32_wrap_i64(aX)
	tZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	t0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	t1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	t2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	t3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	f7 = tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ (t2 ^ t3))))))
	t4 = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[77])))
	t5 = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[78])))
	t6 = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[79])))
	t7 = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[80])))
	t8 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[74])))
	t9 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[75])))
	ua = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[81])))
	ub = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[76])))
	f8 = f7 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ (ua ^ ub)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f8
	uc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	ud = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&s)+uint32(_consts[77])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&s)+uint32(_consts[78])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(X)%32))&s)+uint32(_consts[79])))
	ug = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	uj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	f9 = uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ (ui ^ uj))))))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[81])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[77])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[78])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[79])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[80])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[74])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[76])))
	ur = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[75])))
	ga = f9 ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ (uq ^ ur)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ga
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	ut = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	uu = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&s)+uint32(_consts[77])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(W)%32))&s)+uint32(_consts[78])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&s)+uint32(_consts[79])))
	ux = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	uz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	gb = us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ (uy ^ uz))))))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[76])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[81])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[77])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[78])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[79])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[80])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[75])))
	uH = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[74])))
	gc = gb ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ (uG ^ uH)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gc
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	uK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	uL = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(i)%32)&s)+uint32(_consts[77])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&s)+uint32(_consts[78])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&s)+uint32(_consts[79])))
	uO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	uP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	gd = uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ (uO ^ uP))))))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[75])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[76])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[81])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[77])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[78])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[79])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[74])))
	uX = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[80])))
	ge = gd ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ (uW ^ uX)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ge
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&s)+uint32(_consts[78])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&s)+uint32(_consts[79])))
	u0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(Y)%32))&s)+uint32(_consts[80])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[74])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[75])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[76])))
	u4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[77])))
	u5 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	u6 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&s)+uint32(_consts[77])))
	gf = uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ (u5 ^ u6)))))))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[78])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[79])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[80])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[74])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[75])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[76])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[77])))
	ve = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[81])))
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
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	ai = 37
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	aj = 45
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	ak = 53
	N = 56
	of = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	bs = base.I32_wrap_i64(aG)
	g = 6
	o = 16320
	og = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&o)+uint32(_consts[77])))
	bt = base.I32_wrap_i64(aF)
	O = 2
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&o)+uint32(_consts[78])))
	bu = base.I32_wrap_i64(aE)
	P = 10
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&o)+uint32(_consts[79])))
	bv = base.I32_wrap_i64(aD)
	Q = 18
	oj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	et = oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ (oi ^ oj))))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[74])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[75])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[76])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[81])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[77])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[78])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[80])))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	or = *(*int64)(unsafe.Add(a, uint32(i3<<(uint(g)%32))+uint32(_consts[79])))
	eu = et ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ (oq ^ or)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	bw = base.I32_wrap_i64(aK)
	os = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	ot = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	ou = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	ov = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	ow = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	ox = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&o)+uint32(_consts[77])))
	oy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&o)+uint32(_consts[78])))
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&o)+uint32(_consts[79])))
	ev = os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ (oy ^ oz))))))
	oA = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[80])))
	oB = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[74])))
	oC = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[75])))
	oD = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[76])))
	oE = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[81])))
	oF = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[77])))
	oG = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[79])))
	oH = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[78])))
	ew = ev ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ (oG ^ oH)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	oI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&o)+uint32(_consts[79])))
	bx = base.I32_wrap_i64(aJ)
	oJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	oK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	oL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	oM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	oN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	oO = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&o)+uint32(_consts[77])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&o)+uint32(_consts[78])))
	ex = oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ (oO ^ oP))))))
	oQ = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[79])))
	oR = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[80])))
	oS = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[74])))
	oT = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[75])))
	oU = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[76])))
	oV = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[81])))
	oW = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[78])))
	oX = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[77])))
	ey = ex ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ (oW ^ oX)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	oY = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&o)+uint32(_consts[77])))
	oZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&o)+uint32(_consts[78])))
	by = base.I32_wrap_i64(aI)
	o0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&o)+uint32(_consts[79])))
	bz = base.I32_wrap_i64(aH)
	o1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	o2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	o3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	o4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	o5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	ez = oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ (o4 ^ o5))))))
	o6 = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[77])))
	o7 = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[78])))
	o8 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[79])))
	o9 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[80])))
	pa = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[74])))
	pb = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[75])))
	pc = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[81])))
	pd = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[76])))
	eA = ez ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ (pc ^ pd)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	pe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	pf = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&o)+uint32(_consts[77])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&o)+uint32(_consts[78])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(P)%32))&o)+uint32(_consts[79])))
	pi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	pl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	eB = pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ (pk ^ pl))))))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[81])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[77])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[78])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[79])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[80])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[74])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[76])))
	pt = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[75])))
	eC = eB ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ (ps ^ pt)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	pv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	pw = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&o)+uint32(_consts[77])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(O)%32))&o)+uint32(_consts[78])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&o)+uint32(_consts[79])))
	pz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	pB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	eD = pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ (pA ^ pB))))))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[76])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[81])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[77])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[78])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[79])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[80])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[75])))
	pJ = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[74])))
	eE = eD ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ (pI ^ pJ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	pM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	pN = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(g)%32)&o)+uint32(_consts[77])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&o)+uint32(_consts[78])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&o)+uint32(_consts[79])))
	pQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	pR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	eF = pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ (pQ ^ pR))))))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[75])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[76])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[81])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[77])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[78])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[79])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[74])))
	pZ = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[80])))
	eG = eF ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ (pY ^ pZ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&o)+uint32(_consts[78])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&o)+uint32(_consts[79])))
	p2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(Q)%32))&o)+uint32(_consts[80])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[74])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[75])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[76])))
	p6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[77])))
	p7 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[77])))
	p8 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&o)+uint32(_consts[77])))
	eH = p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ (p7 ^ p8)))))))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[78])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[79])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[80])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[74])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[75])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[76])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[77])))
	qg = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[81])))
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
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	am = 37
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	an = 45
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	ao = 53
	R = 56
	qJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	bB = base.I32_wrap_i64(aO)
	h = 6
	q = 16320
	qK = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&q)+uint32(_consts[77])))
	bC = base.I32_wrap_i64(aN)
	S = 2
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&q)+uint32(_consts[78])))
	bD = base.I32_wrap_i64(aM)
	T = 10
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&q)+uint32(_consts[79])))
	bE = base.I32_wrap_i64(aL)
	U = 18
	qN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(U)%32))&q)+uint32(_consts[80])))
	ff = qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ (qM ^ qN))))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[74])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[75])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[76])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[81])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[77])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[78])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[80])))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qV = *(*int64)(unsafe.Add(a, uint32(ki<<(uint(h)%32))+uint32(_consts[79])))
	fg = ff ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ (qU ^ qV)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	bF = base.I32_wrap_i64(aS)
	qW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(U)%32))&q)+uint32(_consts[80])))
	qX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	qY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	qZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	q0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	q1 = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&q)+uint32(_consts[77])))
	q2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&q)+uint32(_consts[78])))
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&q)+uint32(_consts[79])))
	fh = qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ (q2 ^ q3))))))
	q4 = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[80])))
	q5 = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[74])))
	q6 = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[75])))
	q7 = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[76])))
	q8 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[81])))
	q9 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[77])))
	ra = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[79])))
	rb = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[78])))
	fi = fh ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ (ra ^ rb)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fi
	rc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&q)+uint32(_consts[79])))
	bG = base.I32_wrap_i64(aR)
	rd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(U)%32))&q)+uint32(_consts[80])))
	re = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	rf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	rg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	rh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	ri = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&q)+uint32(_consts[77])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&q)+uint32(_consts[78])))
	fj = rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ (ri ^ rj))))))
	rk = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[79])))
	rl = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[80])))
	rm = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[74])))
	rn = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[75])))
	ro = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[76])))
	rp = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[81])))
	rq = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[78])))
	rr = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[77])))
	fk = fj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ (rq ^ rr)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	rs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&q)+uint32(_consts[77])))
	rt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&q)+uint32(_consts[78])))
	bH = base.I32_wrap_i64(aQ)
	ru = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&q)+uint32(_consts[79])))
	bI = base.I32_wrap_i64(aP)
	rv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(U)%32))&q)+uint32(_consts[80])))
	rw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	rx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	ry = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	rz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	fl = rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ (ry ^ rz))))))
	rA = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[77])))
	rB = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[78])))
	rC = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[79])))
	rD = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[80])))
	rE = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[74])))
	rF = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[75])))
	rG = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[81])))
	rH = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[76])))
	fm = fl ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ (rG ^ rH)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fm
	rI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	rJ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&q)+uint32(_consts[77])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&q)+uint32(_consts[78])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(T)%32))&q)+uint32(_consts[79])))
	rM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(U)%32))&q)+uint32(_consts[80])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	rP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	fn = rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ (rO ^ rP))))))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[81])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[77])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[78])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[79])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[80])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[74])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[76])))
	rX = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[75])))
	fo = fn ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ (rW ^ rX)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fo
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	rZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	r0 = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&q)+uint32(_consts[77])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(S)%32))&q)+uint32(_consts[78])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&q)+uint32(_consts[79])))
	r3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(U)%32))&q)+uint32(_consts[80])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	r5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	fp = rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ (r4 ^ r5))))))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[76])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[81])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[77])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[78])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[79])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[80])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[75])))
	sd = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[74])))
	fq = fp ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ (sc ^ sd)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fq
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	sg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	sh = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(h)%32)&q)+uint32(_consts[77])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&q)+uint32(_consts[78])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&q)+uint32(_consts[79])))
	sk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(U)%32))&q)+uint32(_consts[80])))
	sl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	fr = se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ (sk ^ sl))))))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[75])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[76])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[81])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[77])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[78])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[79])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[74])))
	st = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[80])))
	fs = fr ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ (ss ^ st)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fs
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&q)+uint32(_consts[78])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&q)+uint32(_consts[79])))
	sw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(U)%32))&q)+uint32(_consts[80])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[74])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[75])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[76])))
	sA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[77])))
	sB = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[77])))
	sC = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&q)+uint32(_consts[77])))
	ft = su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ (sB ^ sC)))))))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[78])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[79])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[80])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[74])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[75])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[76])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[77])))
	sK = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[81])))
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
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	ay = 37
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	az = 45
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	aA = 53
	ad = 56
	yb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	b2 = base.I32_wrap_i64(bc)
	k = 6
	w = 16320
	yc = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&w)+uint32(_consts[77])))
	b3 = base.I32_wrap_i64(bb)
	ae = 2
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	b4 = base.I32_wrap_i64(ba)
	af = 10
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&w)+uint32(_consts[79])))
	b5 = base.I32_wrap_i64(a9)
	ag = 18
	yf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	hA = x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ (ye ^ yf))))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[74])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[75])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[76])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[81])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[77])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[78])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[80])))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	yn = *(*int64)(unsafe.Add(a, uint32(nU<<(uint(k)%32))+uint32(_consts[79])))
	hB = hA ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ (ym ^ yn)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hB
	b6 = base.I32_wrap_i64(bg)
	yo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	yp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	yq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	yr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	ys = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	yt = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&w)+uint32(_consts[77])))
	yu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&w)+uint32(_consts[79])))
	hC = yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ (yu ^ yv))))))
	yw = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[80])))
	yx = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[74])))
	yy = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[75])))
	yz = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[76])))
	yA = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[81])))
	yB = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[77])))
	yC = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[79])))
	yD = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[78])))
	hD = hC ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ (yC ^ yD)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
	yE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&w)+uint32(_consts[79])))
	b7 = base.I32_wrap_i64(bf)
	yF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	yG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	yH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	yI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	yJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	yK = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&w)+uint32(_consts[77])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	hE = yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ (yK ^ yL))))))
	yM = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[79])))
	yN = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[80])))
	yO = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[74])))
	yP = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[75])))
	yQ = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[76])))
	yR = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[81])))
	yS = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[78])))
	yT = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[77])))
	hF = hE ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ (yS ^ yT)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	yU = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&w)+uint32(_consts[77])))
	yV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	b8 = base.I32_wrap_i64(be)
	yW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&w)+uint32(_consts[79])))
	b9 = base.I32_wrap_i64(bd)
	yX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	yY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	yZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	y0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	y1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	hG = yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ (y0 ^ y1))))))
	y2 = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[77])))
	y3 = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[78])))
	y4 = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[79])))
	y5 = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[80])))
	y6 = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[74])))
	y7 = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[75])))
	y8 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[81])))
	y9 = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[76])))
	hH = hG ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ (y8 ^ y9)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hH
	za = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	zb = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&w)+uint32(_consts[77])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(af)%32))&w)+uint32(_consts[79])))
	ze = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	zh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	hI = za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ (zg ^ zh))))))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[81])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[77])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[78])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[79])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[80])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[74])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[76])))
	zp = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[75])))
	hJ = hI ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ (zo ^ zp)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hJ
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	zr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	zs = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&w)+uint32(_consts[77])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&w)+uint32(_consts[79])))
	zv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	zx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	hK = zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ (zw ^ zx))))))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[76])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[81])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[77])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[78])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[79])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[80])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[75])))
	zF = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[74])))
	hL = hK ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ (zE ^ zF)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hL
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	zI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	zJ = *(*int64)(unsafe.Add(a, uint32(b9<<(uint(k)%32)&w)+uint32(_consts[77])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&w)+uint32(_consts[79])))
	zM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	zN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	hM = zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ (zM ^ zN))))))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[75])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[76])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[81])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[77])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[78])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[79])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[74])))
	zV = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[80])))
	hN = hM ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ (zU ^ zV)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hN
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&w)+uint32(_consts[78])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&w)+uint32(_consts[79])))
	zY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ag)%32))&w)+uint32(_consts[80])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[74])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[75])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[76])))
	z2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[77])))
	z3 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[77])))
	z4 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&w)+uint32(_consts[77])))
	hO = zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ (z3 ^ z4)))))))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[78])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[79])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[80])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[74])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[75])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[76])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[77])))
	Ac = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[81])))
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
func Fn11809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, P, c, d, Q, w, R, q, x, S, y, T, U, V, z, W int32
	var A, l, X, Y, B, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h int32
	var aj, ak, s, al, am, an, t, n, f, e, C, D, ao, ap, o, aq int32
	var ar, g, E, as, at, u, F, au, G, av, aw, H, ax, I, ay, az int32
	var aA, J, aB, K, aC, aD, aE, aF, L, aG, aH, aI, aJ, aK, i, j int32
	var r, N, aL, aM, aN, aO, v, O, aP, aQ, aR, aS, p int32
	k = 0
	P = m.G0
	c = P - 4288
	m.G0 = c
	base.MemoryFill(m, c+4144, k, int32(144))
	m.StepsLeft = a - 1
	d = Fn11737(m, 80, 8993003, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	A = 0
k:
	h = A
l:
	if h == 0 {
		goto m
	}
	if l0 == 0 {
		r = k
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if ak != 7 {
		r = k
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	al = *(*int32)(unsafe.Add(b, uint32(s)+8))
	am = *(*int32)(unsafe.Add(b, uint32(s)+16))
	an = *(*int32)(unsafe.Add(b, uint32(s)+20))
	t = an
	n = am
	f = k
	e = k
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto o
	}
	if f != 0 {
		v = e
		goto g
	}
	r = e
f:
	m.StepsLeft = a - 1
	N = Fn7618(m, h, 13446464)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = r
g:
	if v != 0 {
		p = h
		goto d
	}
	m.StepsLeft = a - 1
	O = Fn7618(m, h, 13446512)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if O != 0 {
		goto r
	}
h:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	p = h
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return p
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414768)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, l, B, B)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn7575(m, aa)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn6249(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn6249(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d)+76))
	m.StepsLeft = a - 1
	Fn11750(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		h = 0
		goto l
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	w = Fn6253(m, 3555)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = w
	q = 524303
	if w == 0 {
		l = q
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	m.StepsLeft = a - 1
	x = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = x
	if x == 0 {
		l = q
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn7574(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = y
	if y == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	U = Fn6274(m, 4, d, d - -64)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		l = q
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = z
	if z == 0 {
		l = q
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	A = d
	goto k
s:
	l = 524299
	goto c
m:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 0
	goto d
o:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n+8))))
	if C != 6 {
		goto t
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o)+4)))
	if aq&64 != 0 {
		g = o
		goto i
	}
	ar = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = ar + 1
	g = o
i:
	E = 0
	m.StepsLeft = a - 1
	as = Fn11804(m, g, c+48, l1, E, 1, E)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+4))
	F = u & 64
	if as == 0 {
		goto u
	}
	if F != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(b, uint32(g)))
	H = aw - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	if H != 0 {
		goto e
	}
	if u&128 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn4966(m, g)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	I = c + 48
	m.StepsLeft = a - 1
	ay = Fn18774(m, I, c+4144, 0)
	b = m.M
	a = m.StepsLeft
	if ay == -1 {
		goto w
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))))
	if aA&128 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	L = Fn7618(m, h, 13446512)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if L != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 48
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8507214, c+16)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = f
	j = e
b:
	t = t - 1
	n = n + (al<<1&8 ^ 24)
	f = i
	e = j
	goto n
t:
	if C == 0 {
		i = f
		j = e
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn4704(m, n)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto i
	}
	m.StepsLeft = a - 1
	Fn7616(m, h)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = 0
	goto d
u:
	if F != 0 {
		i = f
		j = e
		goto b
	}
	au = *(*int32)(unsafe.Add(b, uint32(g)))
	G = au - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = G
	if G != 0 {
		i = f
		j = e
		goto b
	}
	if u&128 != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Fn4966(m, g)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = f
	j = e
	goto b
A:
	m.StepsLeft = a - 1
	Fn18598(m, g)
	b = m.M
	a = m.StepsLeft
	i = f
	j = e
	goto b
v:
	m.StepsLeft = a - 1
	Fn18598(m, g)
	b = m.M
	a = m.StepsLeft
	goto e
w:
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8507369, c)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	i = f
	j = e
	goto b
x:
	m.StepsLeft = a - 1
	J = Fn7618(m, h, 13446464)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if J != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 48
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8510176, c+32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = f
	j = e
	goto b
D:
	i = f + 1
	j = e
	goto b
B:
	K = 1
	m.StepsLeft = a - 1
	aC = Fn7614(m, J, K, c+48, K)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto D
	}
	goto C
E:
	i = f
	j = e + 1
	goto b
y:
	m.StepsLeft = a - 1
	aH = Fn7614(m, L, 2, c+48, 1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto E
	}
	goto z
p:
	m.StepsLeft = a - 1
	aM = Fn7614(m, N, 1, 0, 3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		v = r
		goto g
	}
	goto q
r:
	m.StepsLeft = a - 1
	aQ = Fn7614(m, O, 2, 0, 3)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		p = h
		goto d
	}
	goto h
	goto h
}
func Fn12038(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn11805(m, u, h, 1)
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
	x = Fn11815(m, l0+80, ad, 8993003, ad, 3)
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
	aF = Fn8466(m, w, x)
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
	G = Fn4536(m, aI, 8671835, 13)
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
	ag = Fn4536(m, aL, 8463286, 10)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		H = y
		z = f
		goto j
	}
	m.StepsLeft = a - 1
	ah = Fn11811(m, ag)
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
	I = Fn11985(m, aa+16, H, x, w, z)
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
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	Fn11810(m, z)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn8226(m, x)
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
	Fn7802(m, w)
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
	X = *(*int32)(unsafe.Add(b, _consts[83]))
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
	e = *(*int32)(unsafe.Add(b, _consts[83]))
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
	Fn18325(m, ac, 2, 8722692, ac)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
t:
	aD = *(*int32)(unsafe.Add(b, _consts[7]))
	if aD != 0 {
		goto c
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn18325(m, ae, 2, 8878173, ae)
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
	Fn18325(m, af, 2, 8429562, af)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
v:
	m.StepsLeft = a - 1
	A = Fn6314(m, 13230068)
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
	aP = Fn8002(m, A, I)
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
	aR = Fn6329(m, A, 115, 0, g+12)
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
	Fn4683(m, o+8)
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
	q = Fn5014(m, p&-8+24)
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
	a2 = Fn6315(m, A)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7995(m, I)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto w
g:
	m.StepsLeft = a - 1
	Fn12019(m)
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
func Fn12222(m *base.Module, l0 int32) int32 {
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
	Fn12217(m, l0, -2, 8431574)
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
	aD = Fn12223(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = r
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
	t = Fn18410(m, aq, c+8, 1, c+4)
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
	o = Fn18597(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	m.StepsLeft = b - 1
	p = Fn18597(m, n<<1)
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
	Q = Fn2127(m, h, 31)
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
	Fn18598(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn18598(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
z:
	m.StepsLeft = b - 1
	Fn12217(m, l0, -4, 8395119)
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
	af = Fn12224(m, l0)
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
	Fn18598(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18598(m, o)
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
	ai = Fn2126(m, h)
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
	V = Fn12224(m, l0)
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
	ac = Fn2126(m, h)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = F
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
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	if v == 6 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, _consts[85]))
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
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[86]))))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	ax = Fn18481(m, av+12303128, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12217(m, l0, -1, ax)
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
	H = 30490640
	*(*int32)(unsafe.Add(a, _consts[85])) = H
	I = H
	goto L
M:
	J = v
	goto N
}
func Fn12971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = W<<2 + 9640364
	aE = W<<3 + 9640392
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
	fr = Fn2384(m, c, u-c, cw+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eR)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fr
	m.StepsLeft = a - 1
	eS = Fn12973(m, l0, l1, cv-1, l3)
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
	eC = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(b, uint32(aK)+8)) = eC
	fi = *(*int64)(unsafe.Add(b, uint32(aM)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(aK))) = fi
	eD = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[89]))))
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
	fs = Fn2384(m, c, u-c, 0+v)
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
	db = Fn12966(m, l0, bW, am, l3)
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
	a4 = ai<<2 + 9640364
	a5 = ai<<3 + 9640392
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
	aS = ae<<2 + 9640364
	aT = ae<<3 + 9640392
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
	fo = Fn2384(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fo
	m.StepsLeft = a - 1
	eH = Fn12973(m, l0, l1, w, l3)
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
	eJ = Fn12956(m, l0, w, cn)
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
	fp = Fn2384(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fp
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	eL = Fn12960(m, l0)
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
	fq = Fn2384(m, c, u-c, ct+v)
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
	e0 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(b, uint32(aZ)+8)) = e0
	fk = *(*int64)(unsafe.Add(b, uint32(a1)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(aZ))) = fk
	e1 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[89]))))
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
	fb = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(b, uint32(bb)+8)) = fb
	fm = *(*int64)(unsafe.Add(b, uint32(bd)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(bb))) = fm
	fc = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[89]))))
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
func Fn13130(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	J = Fn12417(m, c, I)
	a = m.M
	b = m.StepsLeft
	q = J
f:
	o = q
c:
	m.StepsLeft = b - 1
	w = Fn13128(m, c, o)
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
	Fn12438(m, 11, 1)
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
	l = Fn18585(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn5014(m, l&-8+24)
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
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	m.StepsLeft = b
	return 0
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	h = Fn4989(m)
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
	ae = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(af)
	goto b
p:
	m.StepsLeft = b - 1
	d = Fn4991(m)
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
	am = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(ab)
	goto b
n:
	m.StepsLeft = b - 1
	g = Fn4990(m)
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
	al = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = al
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Y)
	goto b
m:
	m.StepsLeft = b - 1
	k = Fn4990(m)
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
	f = Fn4990(m)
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
	aj = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(f)+22)) = ak
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	i = Fn18585(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5014(m, i&-8+24)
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
	N = Fn18585(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn13127(m, N, r, 5, 8482406)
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
func Fn13342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	B = Fn4536(m, l1, l5, l6)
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
	k = Fn4999(m)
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
	Fn3240(m, s, an, ao, c - -64, l4, l3, D, D)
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
	Fn4700(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn5579(m, aP+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l2, aQ)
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
	Fn4966(m, aV)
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
	Fn4505(m, 0, 8736409, c)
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
	h = Fn5014(m, l6&-8+24)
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
	ac = Fn3238(m, c+16, z)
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
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if ah == 0 {
		goto j
	}
	e = -1
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	Fn4505(m, x, 8736317, x)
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
	Fn4507(m, 8573054, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
	goto b
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[100]))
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
	Fn5561(m, l2, d)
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
	au = *(*int32)(unsafe.Add(a, _consts[101]))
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
	aB = Fn4587(m, R, c - -64)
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
	aF = Fn5571(m, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l2, aF)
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
	G = 13704128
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
	G = 13704176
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
	Q = Fn4540(m)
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
func Fn13381(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 20688
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 20692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20696
	m.StepsLeft = c - 1
	R = Fn710(m, Q, 8943673, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	m.StepsLeft = c - 1
	U = Fn13382(m, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 8391686
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 4294967297
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	X = int32(uint32(W)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = l
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = N
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if Y&32 != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn6206(m)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[112]))
	ab = *(*int32)(unsafe.Add(a, _consts[113]))
	n = int32(uint32((aa|ab)&2) >> 1)
d:
	if n != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = b + 20648
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = x
	d = b + 40
	ac = m.G0
	o = ac - 16
	m.G0 = o
	m.StepsLeft = c - 1
	h = Fn2619(m, 27)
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if y != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn13388(m, b+20616, b+20692, b+40, b+20648)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
t:
	m.StepsLeft = c - 1
	f = Fn12823(m, 0)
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
	ap = Fn12828(m, f)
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if i != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	au = Fn13390(m, b+20628, f, r, b+40, b+20624, b+20620)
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
	aw = Fn12829(m, f)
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
	s = Fn12428(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	m.StepsLeft = c - 1
	t = Fn12832(m, f, b+36, int32(uint32(G&65536)>>16), int32(uint32(G^-1)>>31), s)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+45)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aE
	if t != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn12826(m, f)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	m.StepsLeft = c - 1
	Fn13392(m, aL, aM, b+20636)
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
	J = 8858368
x:
	m.StepsLeft = c - 1
	aP = Fn5058(m, J)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = aP
	aR = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = c - 1
	u = Fn13516(m, l1, aR, K, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 11208940
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 8382
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 8381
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8388638
	goto q
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	p = 0
	if z == p {
		g = p
		goto h
	}
	m.StepsLeft = c - 1
	A = Fn2618(m, 10561312, y, z)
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
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 11208956
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	am = base.B2i32(g == q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	if g == q {
		goto B
	}
	C = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = C
	if g == q {
		goto D
	}
	D = B
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = D
	goto t
y:
	m.StepsLeft = c - 1
	Fn680(m, 3, 8629946, 0)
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
	Fn12826(m, f)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12438(m, 11, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = i - j
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	m.StepsLeft = c - 1
	as = Fn13389(m, b+20628, f, r, b+20616, ar+j, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = j + F
	goto g
F:
	j = E
	goto G
v:
	m.StepsLeft = c - 1
	Fn12431(m, s)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if uint32(t) <= 4 {
		goto H
	}
	H = 8523106
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	m.StepsLeft = c - 1
	Fn6201(m, 0, 8509222, b)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12826(m, f)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[127])))
	H = aG
	goto I
w:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = aO
	goto x
}
func Fn13724(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cZ, c, c0, c1, c2, c3, aO, c4, aP, aQ, ad, c5, ae, aR, c6 int32
	var c7, aS, c8, c9, aT, da, L, db, af, dc, dd, de, df, ag, aU, s int32
	var dg, A, dh, ah, di, dj, aV, aW, d, dk, aX, h, dl, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, dm, N, dn, a6, do, a7, a8, B, a9, ai, dp int32
	var dq, ba, bb, bc, t, u, O, dr, ds, dt, bd, be, P, bf, bg, Q int32
	var j, du, bh, dv, bi, bj, dw, aj, ak, bk, k, bl, C, dx, dy, dz int32
	var bm, bn, bo, bp, D, bq, br, dA, v, e, R, bs, dB, bt, al, bu int32
	var o, am, bv, bw, p, bx, by, bz, dC, S, bA, dD, bB, dE, bC, dF int32
	var an, bD, bE, bF, bG, bH, bI, T, bJ, bK, dG, bL, bM, bN, ao, ap int32
	var dH, bO, dI, aq, ar, as, bP, bQ, E, U, bR, bS, dJ, bT, dK, dL int32
	var at, au, bU, av, dM, bV, dN, dO, aw, bW, w, dP, F, dQ, ax, dR int32
	var dS, bX, bY, f, dT, bZ, i, dU, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var dV, V, dW, b8, dX, b9, ca, G, cb, ay, dY, dZ, cc, cd, ce, x int32
	var y, W, d0, d1, d2, cf, cg, X, ch, ci, Y, l, d3, cj, d4, ck int32
	var cl, d5, az, aA, cm, n, cn, H, d6, d7, d8, co, cp, cq, cr, I int32
	var cs, ct, d9, z, g, Z, cu, ea, cv, aB, cw, q, aC, cx, cy, r int32
	var cz, cA, cB, eb, aa, cC, ec, cD, ed, cE, ee, aD, cF, cG, cH, cI int32
	var cJ, cK, ab, cL, cM, ef, cN, cO, cP, aE, aF, eg, cQ, eh, aG, aH int32
	var aI, cR, cS, J, ac, cT, cU, ei, cV, ej, ek, aJ, aK, cW, aL, el int32
	var em, en, eo, ep, eq, aM, er, es, et, eu, ev, ew, aN, ex, ey, ez int32
	var eA, cX, eB, eC, cY, eD int64
	K = 0
	cZ = m.G0
	c = cZ - 7680
	m.G0 = c
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	base.MemoryFill(m, c+976|4, K, int32(2756))
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[128])))
	aO = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if c4 == K {
		goto a
	}
	aP = aO
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = aQ + 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c5 == 32 {
		aQ = ad
		goto q
	}
	ae = c + 16
	m.StepsLeft = b - 1
	aR = Fn13725(m, ad, l0, c+12, ae)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1 < uint32(c7) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c8 = Fn13601(m, l1, aS, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+110)))
	if da == 0 {
		goto a
	}
	L = 0
	base.MemoryFill(m, ae, L, int32(952))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 281474976776192
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+3724)) = L
	db = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+3732)) = ae
	af = c + 976
	m.StepsLeft = b - 1
	dc = Fn13731(m, af, aT+108)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	de = Fn13743(m, af, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	if de != 0 {
		goto a
	}
	ag = 0
	aU = c + 1028
	s = *(*int32)(unsafe.Add(a, uint32(c+976)+60))
	if s != 0 {
		goto r
	}
	A = ag
s:
	dh = *(*int32)(unsafe.Add(a, uint32(af)+2756))
	ah = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	di = base.I32_div_s(ah, int32(256))
	if uint32(s) < uint32(A) {
		goto t
	}
u:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if bb != 0 {
		goto v
	}
	bg = ag
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	Q = c + 8
	j = l0 + 60
	du = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bh = base.I32_div_u_s(du, int32(100))
	dv = m.G0
	bi = dv - 16
	bj = 1
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch dw {
	case 0:
		av = bj
		goto f
	case 1:
		goto x
	default:
	}
	aj = -1
	ak = j
	bk = 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ak
	bl = aj
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = k + 12
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if dx < dy {
		goto A
	}
B:
	bo = 1
	bp = bk + bo
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bp) < uint32(D) {
		aj = aj - bo
		ak = ak + 12
		bk = bp
		goto y
	}
	if uint32(D) < 2 {
		av = bj
		goto f
	}
	bq = 1
	br = D - bq
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	v = bq
	e = 0
	R = dA
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = base.B2i32(v == br)
	dB = *(*int32)(unsafe.Add(a, uint32(j+v*12)))
	bt = dB - R
	if bs|base.B2i32(bh < bt) == 0 {
		goto D
	}
	al = 0
	bu = bs & base.B2i32(bt <= bh)
	o = v + bu
	if uint32(o) <= uint32(e) {
		ao = al
		ap = e
		goto g
	}
	am = v + bu - e
	bv = 3
	bw = am & bv
	if uint32(bv) <= uint32(am-1) {
		goto E
	}
	bG = al
	bH = e
F:
	bI = 12
	T = j + bH*bI
	bJ = bG
	bK = bw * bI
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	bL = 12
	bM = bJ + dG
	bN = bK - bL
	if bN != 0 {
		T = T + bL
		bJ = bM
		bK = bN
		goto G
	}
	ao = bM
	ap = o
g:
	dH = base.I32_div_s(ao, ap)
	*(*int32)(unsafe.Add(a, uint32(j+e*12))) = dH
	if uint32(br) <= uint32(o) {
		aq = o
		ar = e
		as = R
		goto h
	}
	bO = o + 1
	dI = *(*int32)(unsafe.Add(a, uint32(j+bO*12)))
	aq = o
	ar = bO
	as = dI
h:
	bP = aq + 1
	if uint32(bP) < uint32(D) {
		v = bP
		e = ar
		R = as
		goto C
	}
	bQ = 1
	E = l0 + 72
	U = bQ
	bR = bQ
	bS = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dJ != 0 {
		goto I
	}
	at = U
	au = bS
J:
	bU = bR + 1
	if uint32(bU) < uint32(au) {
		E = E + 12
		U = at
		bR = bU
		bS = au
		goto H
	}
	av = at
f:
	*(*int32)(unsafe.Add(a, uint32(Q))) = av
x:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dM
	bV = c + 976
	m.StepsLeft = b - 1
	dN = Fn13743(m, bV, 1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	if dN != 0 {
		goto a
	}
	aw = 0
	bW = c + 2376
	w = *(*int32)(unsafe.Add(a, uint32(c+2324)+60))
	if w != 0 {
		goto K
	}
	F = aw
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+2756))
	ax = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dR = base.I32_div_s(ax, int32(256))
	if uint32(w) < uint32(F) {
		goto M
	}
N:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+2376))
	if cd != 0 {
		goto O
	}
	ci = aw
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	Y = c + 8
	l = l0 + 512
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = base.I32_div_u_s(d3, int32(100))
	d4 = m.G0
	ck = d4 - 16
	cl = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch d5 {
	case 0:
		aL = cl
		goto i
	case 1:
		goto Q
	default:
	}
	az = -1
	aA = l
	cm = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = aA
	cn = az
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = n + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d6 < d7 {
		goto T
	}
U:
	cq = 1
	cr = cm + cq
	I = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(cr) < uint32(I) {
		az = az - cq
		aA = aA + 12
		cm = cr
		goto R
	}
	if uint32(I) < 2 {
		aL = cl
		goto i
	}
	cs = 1
	ct = I - cs
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	z = cs
	g = 0
	Z = d9
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = base.B2i32(z == ct)
	ea = *(*int32)(unsafe.Add(a, uint32(l+z*12)))
	cv = ea - Z
	if cu|base.B2i32(cj < cv) == 0 {
		goto W
	}
	aB = 0
	cw = cu & base.B2i32(cv <= cj)
	q = z + cw
	if uint32(q) <= uint32(g) {
		aE = aB
		aF = g
		goto j
	}
	aC = z + cw - g
	cx = 3
	cy = aC & cx
	if uint32(cx) <= uint32(aC-1) {
		goto X
	}
	cI = aB
	cJ = g
Y:
	cK = 12
	ab = l + cJ*cK
	cL = cI
	cM = cy * cK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	cN = 12
	cO = cL + ef
	cP = cM - cN
	if cP != 0 {
		ab = ab + cN
		cL = cO
		cM = cP
		goto Z
	}
	aE = cO
	aF = q
j:
	eg = base.I32_div_s(aE, aF)
	*(*int32)(unsafe.Add(a, uint32(l+g*12))) = eg
	if uint32(ct) <= uint32(q) {
		aG = q
		aH = g
		aI = Z
		goto k
	}
	cQ = q + 1
	eh = *(*int32)(unsafe.Add(a, uint32(l+cQ*12)))
	aG = q
	aH = cQ
	aI = eh
k:
	cR = aG + 1
	if uint32(cR) < uint32(I) {
		z = cR
		g = aH
		Z = aI
		goto V
	}
	cS = 1
	J = l0 + 524
	ac = cS
	cT = cS
	cU = I
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if ei != 0 {
		goto ab
	}
	aJ = ac
	aK = cU
ac:
	cW = cT + 1
	if uint32(cW) < uint32(aK) {
		J = J + 12
		ac = aJ
		cT = cW
		cU = aK
		goto aa
	}
	aL = aJ
i:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
Q:
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = el
a:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if en != 0 {
		goto ad
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eq = base.I32_div_s(ep*50, int32(2048))
	aM = eq
ae:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aM
	es = base.I32_div_s(aM, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if et != 0 {
		goto af
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ew = base.I32_div_s(ev*50, int32(2048))
	aN = ew
ag:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+712)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = aN
	ey = base.I32_div_s(aN, int32(5))
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = ey
	m.StepsLeft = b - 1
	Fn13746(m, c+976)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez == 0 {
		m.G0 = c + 7680
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if em != 0 {
		aP = aR
		goto p
	}
	goto a
r:
	dg = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = s + dg*44
	goto s
t:
	dj = base.I32_div_s(ah*6000, int32(2048))
	if uint32(ah+255) < 511 {
		goto ah
	}
	aV = di
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	d = s
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if dk == aW {
		goto ak
	}
al:
	a8 = d + 44
	if uint32(a8) < uint32(A) {
		d = a8
		goto aj
	}
	B = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = B + 20
	ai = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ai == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if B == dp {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	*(*int32)(unsafe.Add(a, uint32(B+24))) = dq
l:
	ba = B + 44
	if uint32(ba) < uint32(A) {
		B = ba
		goto am
	}
	goto u
ah:
	aV = 1
	goto ai
ak:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	h = s
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	if aW != 0-dl {
		goto c
	}
	aY = int32(*(*int16)(unsafe.Add(a, uint32(h+2))))
	if aY <= aX {
		goto c
	}
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(h+8))))
	if aZ < a0 {
		goto ao
	}
	a1 = a0
ap:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(h+6))))
	if a3 < a2 {
		goto aq
	}
	a4 = a3
ar:
	a5 = a1 - a4
	if a5 < aV {
		goto c
	}
	dm = base.I32_div_s(dj, a5)
	N = aY - aX + dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if N < dn {
		goto as
	}
at:
	a6 = h + 28
	do = *(*int32)(unsafe.Add(a, uint32(a6)))
	if do <= N {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = d
	*(*int32)(unsafe.Add(a, uint32(a6))) = N
c:
	a7 = h + 44
	if uint32(a7) < uint32(A) {
		h = a7
		goto an
	}
	goto al
ao:
	a1 = aZ
	goto ap
aq:
	a4 = a2
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	goto at
v:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	t = ag
	u = bc
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if base.B2i32(O == 0)|base.B2i32(uint32(O) <= uint32(u)) != 0 {
		P = t
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if base.B2i32(u != dr)|base.B2i32(15 < uint32(t)) != 0 {
		P = t
		goto m
	}
	ds = int32(*(*int16)(unsafe.Add(a, uint32(u+2))))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(O)+2)))
	bd = ds - dt
	be = bd >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+60+t*12))) = bd ^ be - be
	P = t + 1
m:
	bf = u + 44
	if uint32(bf) < uint32(bc+bb*44) {
		t = P
		u = bf
		goto au
	}
	bg = P
	goto w
A:
	eA = *(*int64)(unsafe.Add(a, uint32(k)))
	cX = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cX
	*(*int64)(unsafe.Add(a, uint32(C))) = eA
	dz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(bi))) = cX
	bn = bl + 1
	if bn != 0 {
		k = k - 12
		bl = bn
		goto z
	}
	goto B
D:
	aq = v
	ar = e
	as = R
	goto h
E:
	p = j + e*12
	bx = al
	by = am & -4
	bz = e
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	bA = p + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = S
	bB = p + 24
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	bC = p + 36
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = S
	an = dF + (dE + (dD + (bx + dC)))
	bD = 4
	bE = bz + bD
	bF = by - bD
	if bF != 0 {
		p = p + 48
		bx = an
		by = bF
		bz = bE
		goto av
	}
	if bw == 0 {
		ao = an
		ap = o
		goto g
	}
	bG = an
	bH = bE
	goto F
I:
	bT = j + U*12
	dK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dK
	eB = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = eB
	dL = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = U + 1
	au = dL
	goto J
K:
	dP = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = w + dP*44
	goto L
M:
	dS = base.I32_div_s(ax*6000, int32(2048))
	if uint32(ax+255) < 511 {
		goto aw
	}
	bX = dR
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	f = w
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if dT == bY {
		goto az
	}
aA:
	ca = f + 44
	if uint32(ca) < uint32(F) {
		f = ca
		goto ay
	}
	G = w
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = G + 20
	ay = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ay == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if G == dY {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(G+24))) = dZ
n:
	cc = G + 44
	if uint32(cc) < uint32(F) {
		G = cc
		goto aB
	}
	goto N
aw:
	bX = 1
	goto ax
az:
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(f)+2)))
	i = w
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	if bY != 0-dU {
		goto d
	}
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(i+2))))
	if b0 <= bZ {
		goto d
	}
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(i+8))))
	if b1 < b2 {
		goto aD
	}
	b3 = b2
aE:
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+6)))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(i+6))))
	if b5 < b4 {
		goto aF
	}
	b6 = b5
aG:
	b7 = b3 - b6
	if b7 < bX {
		goto d
	}
	dV = base.I32_div_s(dS, b7)
	V = b0 - bZ + dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if V < dW {
		goto aH
	}
aI:
	b8 = i + 28
	dX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dX <= V {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = V
d:
	b9 = i + 44
	if uint32(b9) < uint32(F) {
		i = b9
		goto aC
	}
	goto aA
aD:
	b3 = b1
	goto aE
aF:
	b6 = b4
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	goto aI
O:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	x = aw
	y = ce
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if base.B2i32(W == 0)|base.B2i32(uint32(W) <= uint32(y)) != 0 {
		X = x
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if base.B2i32(y != d0)|base.B2i32(15 < uint32(x)) != 0 {
		X = x
		goto o
	}
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(y+2))))
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(W)+2)))
	cf = d1 - d2
	cg = cf >> 31
	*(*int32)(unsafe.Add(a, uint32(l0+512+x*12))) = cf ^ cg - cg
	X = x + 1
o:
	ch = y + 44
	if uint32(ch) < uint32(ce+cd*44) {
		x = X
		y = ch
		goto aJ
	}
	ci = X
	goto P
T:
	eC = *(*int64)(unsafe.Add(a, uint32(n)))
	cY = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cY
	*(*int64)(unsafe.Add(a, uint32(H))) = eC
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(ck))) = cY
	cp = cn + 1
	if cp != 0 {
		n = n - 12
		cn = cp
		goto S
	}
	goto U
W:
	aG = z
	aH = g
	aI = Z
	goto k
X:
	r = l + g*12
	cz = aB
	cA = aC & -4
	cB = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	cC = r + 12
	ec = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aa
	cD = r + 24
	ed = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aa
	cE = r + 36
	ee = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aa
	aD = ee + (ed + (ec + (cz + eb)))
	cF = 4
	cG = cB + cF
	cH = cA - cF
	if cH != 0 {
		r = r + 48
		cz = aD
		cA = cH
		cB = cG
		goto aK
	}
	if cy == 0 {
		aE = aD
		aF = q
		goto j
	}
	cI = aD
	cJ = cG
	goto Y
ab:
	cV = l + ac*12
	ej = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = ej
	eD = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = eD
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	aJ = ac + 1
	aK = ek
	goto ac
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aM = eo
	goto ae
af:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	aN = eu
	goto ag
}
func Fn13771(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, x, l, aj, ak, al, e, F, y, z, G, am, n, A, an, g int32
	var H, k, B, I, h, ao, ap, C, J, aq, ar, as, b, K, L, at int32
	var N, o, O, D, P, Q, p, R, au, av, aw, ax, S, ay, az, aA int32
	var aB, q, c, T, U, V, W, X, Y, r, Z, aa, ab, ac, ad, ae int32
	var f, s, af, ag, ah, t, u, i, v, w, ai, aC, aD, j int32
	E = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	e = aj
	F = E
	y = E
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = F + 1
	m.StepsLeft = d - 1
	G = Fn13609(m, x, z)
	a = m.M
	d = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if G != 0 {
		j = G
		goto a
	}
	n = 21
	A = e + 4
	if uint32(l) < uint32(A) {
		j = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+88))
	g = an + y
	H = 8
	k = g + H
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = B | I<<(uint(H)%32)
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(h)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+304)))
	C = 0
	if base.B2i32(ap == C)|base.B2i32(I&32 == C) == C {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = A
	K = e + 3
	L = as << 8
h:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = L | at
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if al <= N {
		j = n
		goto a
	}
	if B&1 != 0 {
		goto i
	}
	o = 2
j:
	O = h & 8
	if O != 0 {
		D = o + 2
		goto d
	}
	if h&64 != 0 {
		D = o + 4
		goto d
	}
	D = int32(uint32(h)>>4)&8 | o
d:
	if uint32(l) < uint32(D+b) {
		j = n
		goto a
	}
	P = h & 1
	if h&2 != 0 {
		goto k
	}
	if P != 0 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = aB
	c = b + 2
b:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	if O != 0 {
		goto m
	}
	if h&64 != 0 {
		goto n
	}
	if h&128 == 0 {
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	f = 8
	s = 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t = base.I32_extend16_s(af<<(uint(f)%32)|int32(uint32(af)>>(uint(f)%32))) << (uint(s) % 32)
	u = base.I32_extend16_s(ag<<(uint(f)%32)|int32(uint32(ag)>>(uint(f)%32))) << (uint(s) % 32)
	i = c + f
	v = base.I32_extend16_s(ae<<(uint(f)%32)|int32(uint32(ae)>>(uint(f)%32))) << (uint(s) % 32)
	w = base.I32_extend16_s(ah<<(uint(f)%32)|int32(uint32(ah)>>(uint(f)%32))) << (uint(s) % 32)
c:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = v
	*(*int32)(unsafe.Add(a, uint32(g+24))) = u
	*(*int32)(unsafe.Add(a, uint32(g+20))) = t
	*(*int32)(unsafe.Add(a, uint32(g+16))) = w
	ai = 32
	if B&ai != 0 {
		e = i
		F = z
		y = y + ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = z
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aD + i - l
	j = 0
a:
	m.StepsLeft = d
	return j
f:
	m.StepsLeft = d
	return 0
g:
	J = e + 5
	if uint32(l) < uint32(J) {
		j = n
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = J
	K = A
	L = aq<<8 | ar<<16
	goto h
i:
	o = 4
	goto j
k:
	if P == 0 {
		au = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(k))) = au
		av = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		q = av
		c = b + 2
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_extend16_s(Q<<(uint(p)%32) | int32(uint32(Q)>>(uint(p)%32)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	q = base.I32_extend16_s(R<<(uint(p)%32) | int32(uint32(R)>>(uint(p)%32)))
	c = b + 4
	goto b
l:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = aw | ax<<(uint(S)%32)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = ay | az<<(uint(S)%32)
	c = b + 4
	goto b
m:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	U = 2
	V = 0
	W = 8
	X = base.I32_extend16_s(T<<(uint(W)%32)|int32(uint32(T)>>(uint(W)%32))) << (uint(U) % 32)
	t = V
	u = V
	i = c + U
	v = X
	w = X
	goto c
n:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	r = 8
	Z = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ab = 0
	t = ab
	u = ab
	i = c + 4
	v = base.I32_extend16_s(Y<<(uint(r)%32)|int32(uint32(Y)>>(uint(r)%32))) << (uint(Z) % 32)
	w = base.I32_extend16_s(aa<<(uint(r)%32)|int32(uint32(aa)>>(uint(r)%32))) << (uint(Z) % 32)
	goto c
o:
	ac = 0
	ad = 65536
	t = ac
	u = ac
	i = c
	v = ad
	w = ad
	goto c
}
func Fn13928(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, u, B, C, c, d, n, D, E, F, e, G, H, o, I, J int32
	var K, f, L, N, p, O, P, Q, g, R, S, q, T, U, V, h int32
	var W, X, Y, r, s, v, Z, aa, w, ab, ac, ad, ae, x, af, ag int32
	var ah, ai, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF, z, aG, aH int32
	var i, j, k, l int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if u != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if c != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if z != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 0
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+1240))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+1204))
	if q != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if Y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	af = *(*int32)(unsafe.Add(a, uint32(c)+1192))
	m.StepsLeft = b - 1
	Fn13604(m, x, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+1188))
	m.StepsLeft = b - 1
	Fn13604(m, x, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1188)) = 0
	m.StepsLeft = b - 1
	Fn13930(m, c+3108, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13929(m, d, c+1372)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+3056))
	if al != 0 {
		goto t
	}
u:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3052)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+3048)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+3060)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(c)+3088))
	m.StepsLeft = b - 1
	Fn13604(m, d, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3088)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1348))
	m.StepsLeft = b - 1
	Fn13604(m, d, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1348)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+1352))
	m.StepsLeft = b - 1
	Fn13604(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1352)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	m.StepsLeft = b - 1
	Fn13604(m, d, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	m.StepsLeft = b - 1
	Fn13604(m, d, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+3104))
	if y != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	m.StepsLeft = b - 1
	Fn13604(m, d, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	Fn13604(m, A, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = 0
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(n)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if E != 0 {
		goto x
	}
y:
	e = c + 108
	G = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn13604(m, D, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	goto k
x:
	m.StepsLeft = b - 1
	Fn13686(m, n, c+140)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto y
l:
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	if J != 0 {
		goto z
	}
A:
	f = c + 1240
	L = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	m.StepsLeft = b - 1
	Fn13604(m, I, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	goto m
z:
	m.StepsLeft = b - 1
	Fn13686(m, o, c+1272)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto A
n:
	O = *(*int32)(unsafe.Add(a, uint32(p)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if P != 0 {
		goto B
	}
C:
	g = c + 36
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn13604(m, O, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	goto o
B:
	m.StepsLeft = b - 1
	Fn13686(m, p, c+68)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto C
p:
	T = *(*int32)(unsafe.Add(a, uint32(q)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if U != 0 {
		goto D
	}
E:
	h = c + 1204
	W = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	m.StepsLeft = b - 1
	Fn13604(m, T, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(h))) = l
	goto q
D:
	m.StepsLeft = b - 1
	Fn13686(m, q, c+1236)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto E
r:
	r = c + 2024
	s = r
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn13929(m, d, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = v + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if uint32(w) < uint32(ab) {
		s = s + 4
		v = w
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn13604(m, d, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn13686(m, am, c+3056)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	Fn13604(m, d, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3100)) = 0
	goto w
i:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+72))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13992(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a5, n, X, F, b, Y, y, Z, a6, a7, a8, a9, aa, G, H, I int32
	var ab, ac, ad, J, ae, K, af, ba, bb, g, j, bc, ag, bd, be, bf int32
	var ah, bg, ai, s, o, aj, ak, al, am, an, bh, bi, d, bj, bk, bl int32
	var bm, bn, ao, bo, ap, L, aq, z, bp, t, A, bq, ar, B, br, as int32
	var at, C, N, au, D, av, aw, E, O, bs, ax, bt, e, k, bu, bv int32
	var bw, bx, by, bz, u, p, ay, az, aA, aB, aC, aD, aE, aF, bA, aG int32
	var bB, h, aH, P, Q, bC, R, aI, S, T, bD, f, l, bE, bF, bG int32
	var bH, bI, bJ, v, q, aJ, aK, aL, aM, aN, aO, aP, aQ, bK, aR, bL int32
	var i, aS, U, aT, aU, aV, aW, bM, aX, w, bN, V, r, bO, aY, bP int32
	var aZ, bQ, a0, bR, a1, a2, bS, a3, bT, W, bU, x int32
	var bV, a4 int64
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	X = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		x = X
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(F)+364))
	if b == 0 {
		x = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+584))
	y = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Z = *(*int32)(unsafe.Add(a, uint32(F)+360))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if a6 == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if a7 != Z {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if a8 != y {
		goto e
	}
	if y == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aa = y << 2
	G = 0
	if aa == G {
		K = G
		goto h
	}
	H = Y
	I = a9
	ab = aa
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ac == ad {
		goto n
	}
	K = ac - ad
h:
	if K == 0 {
		goto g
	}
e:
	m.StepsLeft = c - 1
	af = Fn13981(m, b+552, Z, y, Y)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto i
	}
	if af != 0 {
		x = af
		goto d
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != 255 {
		goto o
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ah = 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ai = 16
	d = ((be|(bf<<(uint(ah)%32)|bg<<(uint(ai)%32)))<<(uint(ah)%32) + 32768) >> (uint(ai) % 32)
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bj) < uint32(d) {
		x = 3
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+556))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = (bm - bn - 4) >> 2
	bo = *(*int32)(unsafe.Add(a, uint32(b)+572))
	ap = bo * d
	if uint32(ao) < uint32(ap) {
		W = 161
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+596))
	z = d * 5
	if uint32(aq+z) <= uint32(L) {
		D = aq
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+592))
	t = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.StepsLeft = c - 1
	A = Fn13660(m, bl, 1, L, L+z, t, n+12)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ar != 0 {
		W = ar
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = A + B
	br = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = br + z
	if base.B2i32(t == 0)|base.B2i32(t == A) != 0 {
		D = B
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) <= uint32(as) {
		D = B
		goto f
	}
	C = as
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(uint32(N) < uint32(t))|base.B2i32(uint32(bp) <= uint32(N)) == 0 {
		goto q
	}
r:
	au = C + 4
	if uint32(au) < uint32(at) {
		C = au
		goto p
	}
	D = B
f:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = z + D
	av = ao - ap
	aw = av + d
	if d != 0 {
		goto s
	}
	a3 = 0
t:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bT + aw<<2
	W = a3
j:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+553)) = uint8(bU)
	x = W
d:
	m.G0 = n + 16
	m.StepsLeft = c
	return x
n:
	J = 1
	ae = ab - J
	if ae != 0 {
		H = H + J
		I = I + J
		ab = ae
		goto m
	}
	K = G
	goto h
i:
	m.StepsLeft = c
	return 0
u:
	s = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch j - 28 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if uint32(j) <= 246 {
		goto x
	}
	an = base.B2i32(uint32(o) < uint32(s)) | base.B2i32(uint32(g+2) <= uint32(o))
	if uint32(j) <= 250 {
		goto y
	}
	if an == 0 {
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d = 64148 - (bi | j<<8)
	goto a
o:
	if j != 30 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = 0
	m.StepsLeft = c - 1
	bd = Fn13984(m, g, bc, ag, ag)
	a = m.M
	c = m.StepsLeft
	d = bd >> 16
	goto a
w:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+5) <= uint32(o)) == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+1))
	am = 16711935
	d = base.I32_rotr(al&am, int32(8)) | base.I32_rotr(al, int32(24))&am
	goto a
v:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+3) <= uint32(o)) != 0 {
		aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
		ak = 8
		d = base.I32_extend16_s(aj<<(uint(ak)%32) | int32(uint32(aj)>>(uint(ak)%32)))
		goto a
	}
	d = 0
	goto a
A:
	d = 0
	goto a
x:
	d = j - 139
	goto a
y:
	if an != 0 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		d = bh | j<<8 - 63124
		goto a
	}
	d = 0
	goto a
z:
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(C))) = N + (A - t)
	goto r
s:
	E = aw
	O = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+576))
	ax = (O + av) << 2
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ax+bt)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 255 {
		goto C
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	P = bw<<24 | (bx | by<<16 | bz<<8)
k:
	Q = P
D:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if 2 <= uint32(bC) {
		goto E
	}
	aX = E
	w = Q
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(bN+ax))) = V
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = V + r
	bO = 255
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bO)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aY + r
	bP = int32(uint32(w) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bP)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aZ + r
	bQ = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bQ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a0 + r
	bR = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bR)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a1 + r
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(w)
	a2 = O + r
	if a2 != d {
		E = aX
		O = a2
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = bS
	goto t
G:
	u = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch k - 28 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if uint32(k) <= 246 {
		h = k - 139
		goto b
	}
	aE = base.B2i32(uint32(p) < uint32(u)) | base.B2i32(uint32(e+2) <= uint32(p))
	if uint32(k) <= 250 {
		goto J
	}
	aG = 0
	if aE == aG {
		h = aG
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = 64148 - (bB | k<<8)
b:
	if 32767 < h {
		P = 2147483647
		goto k
	}
	if h < -32767 {
		goto K
	}
	aH = h << 16
L:
	P = aH
	goto k
C:
	if k != 30 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bv = Fn13984(m, e, bu, 0, 0)
	a = m.M
	c = m.StepsLeft
	Q = bv
	goto D
I:
	aB = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+5) <= uint32(p)) == aB {
		h = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+1))
	aD = 16711935
	h = base.I32_rotr(aC&aD, int32(8)) | base.I32_rotr(aC, int32(24))&aD
	goto b
H:
	ay = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+3) <= uint32(p)) == ay {
		h = ay
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	aA = 8
	h = base.I32_extend16_s(az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32)))
	goto b
J:
	aF = 0
	if aE == aF {
		h = aF
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = bA | k<<8 - 63124
	goto b
K:
	aH = -2147483647
	goto L
E:
	R = E << 2
	aI = Q
	S = 0
	T = bs + 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(bD+R)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 255 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = bG<<24 | (bH | bI<<16 | bJ<<8)
l:
	aT = U
O:
	bV = int64(*(*int32)(unsafe.Add(a, uint32(T))))
	a4 = bV * base.I64_extend_i32_s(aT)
	aU = aI + base.I32_wrap_i64(int64(uint64(a4+a4>>63+32768)>>16))
	aV = 4
	aW = S + 1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if uint32(S+2) < uint32(bM) {
		R = R + aV
		aI = aU
		S = aW
		T = T + aV
		goto M
	}
	aX = E + aW
	w = aU
	goto F
P:
	v = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l - 28 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if uint32(l) <= 246 {
		i = l - 139
		goto c
	}
	aP = base.B2i32(uint32(q) < uint32(v)) | base.B2i32(uint32(f+2) <= uint32(q))
	if uint32(l) <= 250 {
		goto S
	}
	aR = 0
	if aP == aR {
		i = aR
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = 64148 - (bL | l<<8)
c:
	if 32767 < i {
		U = 2147483647
		goto l
	}
	if i < -32767 {
		goto T
	}
	aS = i << 16
U:
	U = aS
	goto l
N:
	if l != 30 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bF = Fn13984(m, f, bE, 0, 0)
	a = m.M
	c = m.StepsLeft
	aT = bF
	goto O
R:
	aM = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+5) <= uint32(q)) == aM {
		i = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+1))
	aO = 16711935
	i = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
	goto c
Q:
	aJ = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+3) <= uint32(q)) == aJ {
		i = aJ
		goto c
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	aL = 8
	i = base.I32_extend16_s(aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32)))
	goto c
S:
	aQ = 0
	if aP == aQ {
		i = aQ
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = bK | l<<8 - 63124
	goto c
T:
	aS = -2147483647
	goto U
}
func Fn14240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, d, I, aC, J, q, c, t, K, u, k, v, L, r, N, O int32
	var w, f, P, x, Q, l, R, y, z, S, aD, aE, T, A, U, B int32
	var V, aF, aG, C, n, e, o, g, aH, aI, W, D, X, Y, aJ, aK int32
	var aL, Z, i, aa, ab, ac, s, E, ad, aM, aN, aO, F, ae, af, ag int32
	var ah, ai, aj, h, j, ak, aP, aQ, aR, al, am, aS, aT, aU, an, ao int32
	var aV, aW, aX, ap, aq, aY, aZ, a0, G, ar, as, at, au, H, av, a1 int32
	var aw, ax, ay, p, az, aA int32
	var a2, a3, a4, a5 int64
	aB = m.G0
	d = aB - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto f
	}
g:
	aA = 0
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return aA
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aC+I<<(uint(J)%32)-J))) = l1
	goto e
f:
	t = q - 1
	u = q
	v = q
	c = t
	K = u
	k = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K - 2
	if uint32(c) <= uint32(L) {
		p = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = r + c<<4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	w = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f = L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = r + f<<4
	x = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(O) < uint32(Q) {
		goto k
	}
	l = Q
l:
	if uint32(l) < 8 {
		goto m
	}
	R = int32(uint32(l-8)>>3) + 1
	y = x
	z = w
	S = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aD&aE != 0 {
		goto o
	}
	T = 1
	A = S - 8
	if 7 < uint32(A) {
		y = y + T
		z = z + T
		S = A
		goto n
	}
	U = x + R
	B = A
	V = w + R
p:
	if B == 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(aF&aG) <= uint32(int32(base.Ui32(int32(255))>>(uint(B)%32))) {
		goto c
	}
o:
	if uint32(f) < uint32(c) {
		goto q
	}
	C = c
r:
	if uint32(c) < uint32(f) {
		goto s
	}
	n = c
t:
	if base.B2i32(uint32(n) <= uint32(C))|base.B2i32(uint32(k) <= uint32(n)) != 0 {
		p = k
		goto a
	}
	e = r + n<<4
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto b
	}
	g = r + C<<4
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(o) <= uint32(aH) {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	W = 3
	D = int32(uint32(o+7) >> (uint(W) % 32))
	X = int32(uint32(aI) >> (uint(W) % 32))
	if uint32(X) < uint32(D) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	i = D
x:
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = i & 3
	if ac == 0 {
		goto y
	}
	s = ab
	E = aa
	ad = ac
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = aM | aN
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aO)
	F = 1
	ae = E + F
	af = s + F
	ag = ad - F
	if ag != 0 {
		s = af
		E = ae
		ad = ag
		goto z
	}
	ah = af
	ai = ae
	aj = i & 536870908
A:
	if uint32(i) < 4 {
		goto b
	}
	h = ah
	j = ai
	ak = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aR = aP | aQ
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aR)
	al = 1
	am = h + al
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j+al))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aU = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aU)
	an = 2
	ao = h + an
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j+an))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aX = aV | aW
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aX)
	ap = 3
	aq = h + ap
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+ap))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a0 = aY | aZ
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a0)
	G = 4
	ar = ak - G
	if ar != 0 {
		h = h + G
		j = j + G
		ak = ar
		goto B
	}
b:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = at + (n ^ -1)
	if au != 0 {
		goto C
	}
	aw = at
D:
	ax = aw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax
	p = ax
a:
	az = c - 1
	if uint32(az) < uint32(p) {
		t = az
		u = c
		v = p
		c = t
		K = u
		k = v
		goto i
	}
	goto g
E:
	p = k
	goto a
c:
	ay = f - 1
	if uint32(ay) < uint32(c) {
		f = ay
		goto j
	}
	goto E
k:
	l = O
	goto l
m:
	U = x
	B = l
	V = w
	goto p
q:
	C = f
	goto r
s:
	n = f
	goto t
u:
	i = int32(uint32(o+7) >> 3)
	goto x
v:
	Y = (D + 7) & 1073741816
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	aK = Fn13607(m, l2, 1, X, Y, aJ, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 0 {
		aA = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y << 3
	goto w
F:
	m.StepsLeft = b
	return 0
y:
	ah = ab
	ai = aa
	aj = i
	goto A
C:
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a3
	H = au << 4
	if H != 0 {
		goto G
	}
H:
	av = H + e
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(av))) = a5
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = a1
	goto D
G:
	base.MemoryCopy(m, e, e+16, H)
	goto H
}
func Fn14581(m *base.Module, l0 int32, l1 int32) {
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
func Fn15083(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
				Fn18616(m, j, ay, ax, az, ax)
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
			Fn18616(m, o, aK, aJ, aL, aJ)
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
					Fn18616(m, r, aN, aM, aO, aM)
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
				Fn18616(m, l, aC, aB, aD, aB)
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
				Fn18616(m, n, aF, aE, aG, aE)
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
func Fn15147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, d, T, U, V, W, c, X, Y, Z, aa, ab, ac, o, ad int32
	var B, C, ae, e, af, ag, ah, ai, f, aj, l, D, ak, E, al, am int32
	var j, an, F, ao, ap, aq, p, q, r, ar, as, s, at, au, G, H int32
	var k, av, I, aw, h, ax, ay, t, J, az, K, i, L, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, u, N, aJ, aK, aL, aM, aN, aO, aP, v int32
	var w, x, aQ, aR, y, aS, aT, aU, z, O, A, P, Q, R, aV, aW int32
	var aX, aY, aZ, a0, a1, S int32
	n = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g+-32))) = g + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -12
	m.StepsLeft = b - 1
	U = Fn710(m, T, 8795788, g+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	c = Fn15121(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8592559, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if o < 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto j
	}
	C = B * 255
	if o <= C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.StepsLeft = b - 1
	Fn680(m, 3, 8707648, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Y&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn685(m, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	e = Fn15131(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	f = Fn5014(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l != 0 {
		goto k
	}
	D = 8993003
l:
	if l != 0 {
		goto m
	}
	E = 0
n:
	m.StepsLeft = b - 1
	Fn15135(m, f, c, e, D, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	j = Fn5014(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn15136(m, j, c, e, f, F+16, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = f
	q = f
	r = aq
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn15136(m, j, c, e, f, j, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	k = Fn5014(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	h = Fn5014(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = base.I32_div_u_s(ay-t, J)
	K = az + t
	i = t
	L = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(K) {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q != 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if R != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15132(m, c, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	goto c
k:
	D = l + 16
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = ak
	goto n
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = ar ^ 106
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(as)
	s = 1
	p = p + s
	q = q + s
	r = r - s
	goto o
q:
	base.MemoryFill(m, f, int32(0), G)
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(i)
	m.StepsLeft = b - 1
	Fn15135(m, f, c, e, j, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, e, f, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if u == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if N == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, e, u+16, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, e, g+-21, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, h, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = f
	w = f
	x = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn15136(m, h, c, e, f, h, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = z * (i - 1)
	if i == K {
		goto G
	}
	A = z
H:
	if A != 0 {
		goto I
	}
J:
	i = i + 1
	L = z
	goto s
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, e, h, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aR = aQ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	y = 1
	v = v + y
	w = w + y
	x = x - y
	goto E
G:
	A = aU - O
	goto H
I:
	base.MemoryCopy(m, O+I, h, A)
	goto J
u:
	base.MemoryFill(m, f, int32(0), P)
	goto v
w:
	base.MemoryFill(m, h, int32(0), Q)
	goto x
y:
	base.MemoryFill(m, j, int32(0), R)
	goto z
A:
	S = 6
	goto B
}
func Fn15268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn15192(m, l2, b+12, b+8, l1+4)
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
	ah = Fn15192(m, l2, b+12, b+8, 1)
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
	B = Fn15192(m, l2, b+12, b+8, l1)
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[129]))))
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
	ac = Fn15192(m, l2, b+12, b+8, f+2)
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[130]))))
	e = D
	goto c
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[131]))))
	e = E
	goto c
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[132]))))
	e = F
	goto c
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[133]))))
	e = G
	goto c
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[134]))))
	e = H
	goto c
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[135]))))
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
	Fn15439(m, d, 9927, l2)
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
	Q = Fn15192(m, l2, b+12, b+8, f)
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
	U = Fn15192(m, l2, b+12, b+8, f+2)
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
	Y = Fn15192(m, l2, b+12, b+8, f+3)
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
func Fn15371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var bc, g, bd, ah, ai, aj, be, h, ak, c, b, i, Y, Q, p, al int32
	var am, an, A, Z, ao, bf, ap, q, aq, ar, as, B, at, au, r, av int32
	var aw, ax, C, D, s, R, ay, aa, l, az, bg, aA, bh, aB, e, bi int32
	var S, t, aC, aD, aE, E, ab, aF, bj, aG, u, aH, aI, aJ, F, aK int32
	var aL, v, aM, aN, aO, G, H, aP, w, T, aQ, ac, n, aR, bk, aS int32
	var bl, aT, f, bm, I, ad, J, K, U, aU, aV, bn, V, x, aW, aX int32
	var aY, L, ae, aZ, bo, a0, y, a1, a2, a3, N, a4, z, W, a5, af int32
	var o, a6, bp, a7, bq, a8, O, P, ag, a9, br, X, ba, j, k, bb int32
	bc = m.G0
	g = bc - 16
	m.G0 = g
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = 1
	be = int32(uint32(ai) >> (uint(aj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(be)
	h = bd + ah
	ak = l2 + l3<<2 - 4
	c = l2
	b = ah
	i = ai & aj
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(h) <= uint32(b))|base.B2i32(uint32(ak) <= uint32(c)) != 0 {
		J = b
		K = c
		U = i
		goto p
	}
	if i == 0 {
		goto r
	}
	Y = 1
	if ak-c < 16 {
		J = b
		K = c
		U = Y
		goto p
	}
	Q = b + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = p - 65
	if uint32(al&255) < 26 {
		A = al
		goto c
	}
	if uint32((p-97)&255) <= 25 {
		goto s
	}
	am = 255
	if uint32((p-48)&am) <= 9 {
		goto t
	}
	an = p - 43
	if 2 < uint32(an&255) {
		A = am
		goto c
	}
	A = int32(base.Ui32(int32(16531262)) >> (uint(an<<3&248) % 32))
c:
	Z = A & 255
	if 252 <= uint32(Z) {
		goto u
	}
	if Q == h {
		X = c
		goto n
	}
	ap = b + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aq = q - 65
	if uint32(aq&255) < 26 {
		B = aq
		goto d
	}
	if uint32((q-97)&255) <= 25 {
		goto v
	}
	ar = 255
	if uint32((q-48)&ar) <= 9 {
		goto w
	}
	as = q - 43
	if 2 < uint32(as&255) {
		B = ar
		goto d
	}
	B = int32(base.Ui32(int32(16531262)) >> (uint(as<<3&248) % 32))
d:
	at = B & 255
	if base.B2i32(h == ap)|base.B2i32(251 < uint32(at)) != 0 {
		j = c
		k = ap
		goto a
	}
	au = b + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = r - 65
	if uint32(av&255) < 26 {
		C = av
		goto e
	}
	if uint32((r-97)&255) <= 25 {
		goto x
	}
	aw = 255
	if uint32((r-48)&aw) <= 9 {
		goto y
	}
	ax = r - 43
	if 2 < uint32(ax&255) {
		C = aw
		goto e
	}
	C = int32(base.Ui32(int32(16531262)) >> (uint(ax<<3&248) % 32))
e:
	D = C & 255
	if 252 <= uint32(D) {
		j = c
		k = au
		goto a
	}
	s = at<<4 | Z<<10 | int32(uint32(D)>>2)
	R = g + 14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aa = s & 64512
	l = c
	az = base.B2i32(ay == 0)
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if az == 0 {
		goto A
	}
	if aa != 56320 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = l + 4
f:
	if au == h {
		goto C
	}
	S = b + 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = t - 65
	if uint32(aC&255) < 26 {
		E = aC
		goto g
	}
	if uint32((t-97)&255) <= 25 {
		goto D
	}
	aD = 255
	if uint32((t-48)&aD) <= 9 {
		goto E
	}
	aE = t - 43
	if 2 < uint32(aE&255) {
		E = aD
		goto g
	}
	E = int32(base.Ui32(int32(16531262)) >> (uint(aE<<3&248) % 32))
g:
	ab = E & 255
	if 252 <= uint32(ab) {
		goto F
	}
	if S == h {
		X = e
		goto n
	}
	aG = b + 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aH = u - 65
	if uint32(aH&255) < 26 {
		F = aH
		goto h
	}
	if uint32((u-97)&255) <= 25 {
		goto G
	}
	aI = 255
	if uint32((u-48)&aI) <= 9 {
		goto H
	}
	aJ = u - 43
	if 2 < uint32(aJ&255) {
		F = aI
		goto h
	}
	F = int32(base.Ui32(int32(16531262)) >> (uint(aJ<<3&248) % 32))
h:
	aK = F & 255
	if base.B2i32(h == aG)|base.B2i32(251 < uint32(aK)) != 0 {
		j = e
		k = aG
		goto a
	}
	aL = b + 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aM = v - 65
	if uint32(aM&255) < 26 {
		G = aM
		goto i
	}
	if uint32((v-97)&255) <= 25 {
		goto I
	}
	aN = 255
	if uint32((v-48)&aN) <= 9 {
		goto J
	}
	aO = v - 43
	if 2 < uint32(aO&255) {
		G = aN
		goto i
	}
	G = int32(base.Ui32(int32(16531262)) >> (uint(aO<<3&248) % 32))
i:
	H = G & 255
	if 252 <= uint32(H) {
		j = e
		k = aL
		goto a
	}
	aP = 14
	w = (ab<<8 | D<<(uint(aP)%32) | aK<<2 | int32(uint32(H)>>4)) & 65535
	T = g + aP
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	ac = w & 64512
	n = e
	aR = base.B2i32(aQ == 0)
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if aR == 0 {
		goto L
	}
	if ac != 56320 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = n + 4
j:
	if aL != h {
		goto N
	}
	if H&15 != 0 {
		I = f
		goto o
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bm == 0 {
		ad = f
		goto q
	}
	I = f
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = -1
	ad = I + 4
q:
	J = h
	K = ad
	U = Y
p:
	aU = 0
	if base.B2i32(U == aU)|base.B2i32(J != h) == aU {
		goto O
	}
	aV = K
P:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn<<1 + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - J
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = g + 16
	m.StepsLeft = d
	return (aV - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(bb)
	c = j + 4
	b = k
	i = bb
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ba)
	c = X + 4
	b = h
	i = ba
	goto b
r:
	P = b + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag == 38 {
		goto Q
	}
	if uint32((ag-32)&255) <= 94 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
S:
	c = c + 4
	b = P
	i = 0
	goto b
N:
	V = b + 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aW = x - 65
	if uint32(aW&255) < 26 {
		L = aW
		goto k
	}
	if uint32((x-97)&255) <= 25 {
		goto T
	}
	aX = 255
	if uint32((x-48)&aX) <= 9 {
		goto U
	}
	aY = x - 43
	if 2 < uint32(aY&255) {
		L = aX
		goto k
	}
	L = int32(base.Ui32(int32(16531262)) >> (uint(aY<<3&248) % 32))
k:
	ae = L & 255
	if 252 <= uint32(ae) {
		goto V
	}
	if V == h {
		X = f
		goto n
	}
	a0 = b + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a1 = y - 65
	if uint32(a1&255) < 26 {
		N = a1
		goto l
	}
	if uint32((y-97)&255) <= 25 {
		goto W
	}
	a2 = 255
	if uint32((y-48)&a2) <= 9 {
		goto X
	}
	a3 = y - 43
	if 2 < uint32(a3&255) {
		N = a2
		goto l
	}
	N = int32(base.Ui32(int32(16531262)) >> (uint(a3<<3&248) % 32))
l:
	a4 = N & 255
	if 252 <= uint32(a4) {
		j = f
		k = a0
		goto a
	}
	z = (ae<<6 | H<<12 | a4) & 65535
	W = g + 14
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	af = z & 64512
	o = f
	a6 = base.B2i32(a5 == 0)
Y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if a6 == 0 {
		goto Z
	}
	if af != 56320 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = o + 4
m:
	c = O
	b = a0
	i = Y
	goto b
s:
	A = p - 71
	goto c
t:
	A = p + 4
	goto c
u:
	if Z == 255 {
		j = c
		k = Q
		goto a
	}
	ao = 0
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bf == ao {
		b = Q
		i = ao
		goto b
	}
	j = c
	k = Q
	goto a
v:
	B = q - 71
	goto d
w:
	B = q + 4
	goto d
x:
	C = r - 71
	goto e
y:
	C = r + 4
	goto e
A:
	if aa == 56320 {
		aA = 1023
		*(*int32)(unsafe.Add(a, uint32(c))) = s&aA | ay&aA<<10 + 65536
		bh = 0
		*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bh)
		e = c + 4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bg)
	l = l + 4
	az = 1
	goto z
ab:
	aB = l + 4
	if base.B2i32(s == 38)|base.B2i32(94 < uint32((s-32)&65535)) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	e = aB
	goto f
B:
	if aa != 55296 {
		goto ab
	}
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(s)
	e = l
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = aB
	goto f
C:
	if D&3 != 0 {
		I = e
		goto o
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bi != 0 {
		I = e
		goto o
	}
	ad = e
	goto q
D:
	E = t - 71
	goto g
E:
	E = t + 4
	goto g
F:
	if D&3|base.B2i32(ab == 255) != 0 {
		j = e
		k = S
		goto a
	}
	aF = 0
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bj == aF {
		c = e
		b = S
		i = aF
		goto b
	}
	j = e
	k = S
	goto a
G:
	F = u - 71
	goto h
H:
	F = u + 4
	goto h
I:
	G = v - 71
	goto i
J:
	G = v + 4
	goto i
L:
	if ac == 56320 {
		aS = 1023
		*(*int32)(unsafe.Add(a, uint32(e))) = w&aS | aQ&aS<<10 + 65536
		bl = 0
		*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bl)
		f = e + 4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bk)
	n = n + 4
	aR = 1
	goto K
ad:
	aT = n + 4
	if base.B2i32(w == 38)|base.B2i32(94 < uint32((w-32)&65535)) == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	f = aT
	goto j
M:
	if ac != 55296 {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(w)
	f = n
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = aT
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	aV = K + 4
	goto P
T:
	L = x - 71
	goto k
U:
	L = x + 4
	goto k
V:
	if H&15|base.B2i32(ae == 255) != 0 {
		j = f
		k = V
		goto a
	}
	aZ = 0
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bo == aZ {
		c = f
		b = V
		i = aZ
		goto b
	}
	j = f
	k = V
	goto a
W:
	N = y - 71
	goto l
X:
	N = y + 4
	goto l
Z:
	if af == 56320 {
		a7 = 1023
		*(*int32)(unsafe.Add(a, uint32(f))) = z&a7 | a5&a7<<10 + 65536
		bq = 0
		*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bq)
		O = f + 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bp)
	o = o + 4
	a6 = 1
	goto Y
af:
	a8 = o + 4
	if base.B2i32(z == 38)|base.B2i32(94 < uint32((z-32)&65535)) == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	O = a8
	goto m
aa:
	if af != 55296 {
		goto af
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(z)
	O = o
	goto m
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = a8
	goto m
Q:
	a9 = 1
	if uint32(h) <= uint32(P) {
		b = P
		i = a9
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if br != 45 {
		b = P
		i = a9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 38
	c = c + 4
	b = b + 2
	i = 0
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	goto S
}
func Fn16028(m *base.Module, l0 int32, l1 int32) {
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
	ab = Fn710(m, aa, 8765737, c)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[136]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[137]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn528(m, aO, X, 8727679, X)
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
	am = Fn16021(m, c+16, E)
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
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn528(m, aj, D, 8459524, D)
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
	ay = Fn16021(m, c+16, o)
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
func Fn16218(m *base.Module, l0 int32, l1 int32) {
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
	S = Fn710(m, R, 8903492, f+-48)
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
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ae != 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	G = c + 72
	m.StepsLeft = b - 1
	ak = Fn16205(m, l1, aj, G)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if base.B2i32(x == 0)|base.B2i32(x != O) != 0 {
		B = x
		C = O
		goto d
	}
	y = c + 33
	z = 8894990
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
	Fn4682(m, l1)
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
	Fn4505(m, 0, 8719778, d)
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
	Fn4665(m, j)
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
	Fn4404(m, j)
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
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if az == 0 {
		goto v
	}
w:
	aF = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[139]))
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
	aO = Fn16136(m, e)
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
	Fn16206(m, e, l1, I, 0)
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if base.B2i32(r == K)|base.B2i32(r != L) != 0 {
		v = r
		w = L
		goto i
	}
	s = i + 1
	t = 8894990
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
	Fn16197(m, aY, e)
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
	aD = Fn16165(m, e, aA, 2, aB, aC)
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
	Fn16206(m, e, l1, I, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn16197(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16277(m *base.Module, l0 int32, l1 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[140]))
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	if ac&61440 != 40960 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 1
	if 201 <= w {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[142]))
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
	Fn16277(m, l0, c+112)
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
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	if W == 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8677538
	m.StepsLeft = b - 1
	Fn16233(m, 14, 8777808, c+96)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	r = *(*int32)(unsafe.Add(a, _consts[85]))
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
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[86]))))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	aa = Fn18481(m, Y+12303128, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aa
	if e != 0 {
		goto u
	}
	v = 8993003
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8457614
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	m.StepsLeft = b - 1
	Fn16233(m, 14, 8515028, c - -64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
q:
	s = 30490640
	*(*int32)(unsafe.Add(a, _consts[85])) = s
	t = s
	goto r
s:
	u = l
	goto t
u:
	v = e
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 8677538
	m.StepsLeft = b - 1
	Fn16233(m, 14, 8777808, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8677538
	m.StepsLeft = b - 1
	Fn16233(m, 14, 8777808, c+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	y = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[86]))))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	aj = Fn18481(m, ah+12303128, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aj
	if e != 0 {
		goto A
	}
	C = 8993003
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8606566
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	m.StepsLeft = b - 1
	Fn16233(m, 14, 8515028, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
w:
	z = 30490640
	*(*int32)(unsafe.Add(a, _consts[85])) = z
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
func Fn16341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[143]))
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
	w = Fn16529(m, l0, l2, c+47, c+40)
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
	A = Fn16508(m, l0, l2, c+32)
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
	j = Fn16530(m, l0, c+28, c+36, B, C)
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
	Fn16289(m, g)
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
	J = Fn16532(m, l0, I, x, aD, p, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16531(m, I)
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
	aG = *(*int32)(unsafe.Add(a, _consts[143]))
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
	X = *(*int32)(unsafe.Add(a, _consts[143]))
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
	z = Fn16530(m, l0, c+32, c+36, l2, 1)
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
	Fn16531(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 78222
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	y = 11
	m.StepsLeft = b - 1
	Fn16233(m, y, 8777808, c+16)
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
	Fn16289(m, f)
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
	Fn16289(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 78274
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	G = 11
	m.StepsLeft = b - 1
	Fn16233(m, G, 8777808, c)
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
func Fn16467(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, D, b, o, d, j, E, F, G, H, p, I, q, J, K, L int32
	var N, O, r, P, Q, h, e, R, S, T, U, s, V, t, W, X int32
	var Y, Z, aa, u, ab, ac, v, ad, i, ae, af, ag, ah, w, ai, x int32
	var aj, ak, al, am, an, y, z, k, ao, l, n, ap, A, aq, ar, as int32
	var f int32
	var B, C int64
	g = l1
	D = m.G0
	b = D - 160
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o <= g {
		f = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(o) {
		goto i
	}
j:
	if g == 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(g)
	f = 0
b:
	m.G0 = b + 160
	m.StepsLeft = c
	return f
c:
	as = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	f = 2058
	goto b
d:
	ar = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	f = 2314
	goto b
i:
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	if g != 1 {
		h = j
		e = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	B = base.I64_extend_i32_s(j + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if E&3 == 1 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	L = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, K, 13, b+80)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = N
n:
	if r != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[143]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = P
	e = Q
e:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(h)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if R&3 == 1 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	Y = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, X, 13, b+48)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = Z
p:
	if u != 0 {
		goto c
	}
q:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ab)
	goto j
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if F != 0 {
		h = j
		e = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	p = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, 13, b - -64)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(q)
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J + q
	r = p
	goto n
a:
	m.StepsLeft = c
	return 0
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if S != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(h + 2)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	s = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, T, 13, b+32)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s < 0 {
		goto c
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(t)
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W + t
	u = s
	goto p
k:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	if v != 0 {
		goto r
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ad&3 == 1 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	al = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, ak, 13, b+16)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = am
t:
	if y != 0 {
		goto f
	}
u:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(z)
	l = z
	n = 1
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	A = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	if A == 0 {
		goto v
	}
h:
	if n == 0 {
		f = l
		goto b
	}
	goto l
r:
	l = 0
	n = 1
	goto g
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
	ao = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	l = 2058
	n = k
	goto g
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	if ae != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	af = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(af + 2)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	ah = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	w = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ag, 13, b)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w < 0 {
		goto f
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+29)) = uint8(x)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj + x
	y = w
	goto t
v:
	m.StepsLeft = c - 1
	Fn16468(m, l0)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn16644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = Fn18585(m, l1)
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
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	if y <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[146]))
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12232328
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
	az = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	v = d
	goto f
g:
	m.StepsLeft = b
	return 7
b:
	ah = *(*int32)(unsafe.Add(a, _consts[148]))
	if ah != 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[149]))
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
	c = Fn16244(m, base.I64_extend_i32_u(j+59))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	ax = int64(*(*int32)(unsafe.Add(a, _consts[145])))
	m.StepsLeft = b - 1
	s = Fn16246(m, U, ax<<2+4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s == 0 {
		goto p
	}
	ag = 13710520
	F = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(s+F<<2))) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, _consts[146])) = s
	G = 1
	*(*int32)(unsafe.Add(a, _consts[145])) = F + G
	H = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	ay = *(*int64)(unsafe.Add(a, _consts[147]))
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
	W = *(*int32)(unsafe.Add(a, _consts[148]))
	if W != 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[150]))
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
	X = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 13710252
	ab = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = ab - Y
	ac = 13710288
	ad = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ad - 1
	goto t
q:
	base.MemoryCopy(m, H, l1, I)
	goto r
o:
	ai = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	J = m.T0[ai].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(ak) <= 55 {
		goto u
	}
v:
	L = *(*int64)(unsafe.Add(a, _consts[156]))
	if L <= 0 {
		goto i
	}
	N = int64(*(*uint32)(unsafe.Add(a, _consts[152])))
	O = base.I64_extend_i32_s(J)
	if L-O <= N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = 0
i:
	al = *(*int32)(unsafe.Add(a, _consts[149]))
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
	an = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[152]))
	t = ao + aq
	*(*int32)(unsafe.Add(a, _consts[152])) = t
	ar = *(*int32)(unsafe.Add(a, _consts[158]))
	if uint32(ar) < uint32(t) {
		goto x
	}
y:
	as = 13710288
	at = *(*int32)(unsafe.Add(a, _consts[153]))
	u = at + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = u
	au = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(u) <= uint32(au) {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = u
	d = i
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[155])) = 56
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[157])) = 1
	P = *(*int64)(unsafe.Add(a, _consts[160]))
	if base.B2i32(P == 0)|base.B2i32(N < P-O) != 0 {
		goto i
	}
	goto h
x:
	*(*int32)(unsafe.Add(a, _consts[158])) = t
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 | 128
	goto n
}
func Fn16747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10731
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10732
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
	L = Fn16396(m, c+16, l1)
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
	Fn16295(m, l0, 8443164, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[161]))))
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[161]))))
	if X&n != 0 {
		l = l - n
		y = h
		B = C
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn16258(m, d, C)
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
	aa = Fn16828(m, d, c+16, 1, 0)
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
	Fn16820(m, l0, g, t, aa)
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
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10756
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	if l1 == z {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn16396(m, c+68, l1)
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
	Fn16295(m, l0, 8577279, 0)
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
	aj = *(*int32)(unsafe.Add(a, _consts[148]))
	if aj != 0 {
		goto u
	}
v:
	ar = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn16238(m, d, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
u:
	ak = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 13710252
	ao = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = ao - al
	ap = 13710288
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aq - 1
	goto v
i:
	ay = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(ay)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10757
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10758
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	if l1 != 0 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(A)
	goto j
w:
	m.StepsLeft = b - 1
	az = Fn16396(m, c+16, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn16239(m, d, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16844(m *base.Module, l0 int32, l1 int32) {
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
	K = 13710644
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[162]))))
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
	X = 8528869
u:
	m.StepsLeft = b - 1
	ay = Fn16809(m, l0, 9, X, 0, T)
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
	Fn16825(m, l0, 8927183, f)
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
	Fn16400(m, d, aX+ae*20, aQ, 0)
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
	au = Fn16809(m, l0, U, as, at, T)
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
	X = 8528850
	goto u
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aA == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Z = Fn16397(m, l0)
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
	aN = Fn16410(m, g, 101, c, 1, ab)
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
	aS = Fn16410(m, d, 158, c, ad, ad)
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
func Fn16927(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = 13710644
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
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[162]))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[162]))))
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
	a2 = Fn16957(m, l0, l1, C, f+12, av)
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
func Fn17056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	I = Fn16397(m, l0)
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
	d = Fn16905(m, K, f, 1)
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
	w = Fn16431(m, l0, N)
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
	U = Fn16410(m, c, 91, l3, l2, f)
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
	ah = *(*int32)(unsafe.Add(a, _consts[148]))
	if ah != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn16238(m, e, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 13710252
	am = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = am - aj
	an = 13710288
	ao = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ao - 1
	goto x
n:
	m.StepsLeft = b - 1
	av = Fn16410(m, c, 14, h, l4, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn16410(m, c, 81, l2, l3, C)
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
	aD = Fn16410(m, c, 9, D, l4, D)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn17122(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aK = Fn16422(m, l, B, r, q)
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
	aj = Fn16357(m, g, 1)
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
	an = Fn16299(m, am, 8410046, -1, D, -1)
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
	av = Fn16299(m, au, 8531118, -1, K, -1)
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
	ar = Fn16251(m, i, 1)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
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
	aE = Fn16251(m, k, 1)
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
	aI = Fn16251(m, n, 1)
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
	Fn16298(m, s, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, mx, p, av, gD, gE, my, mz, mA, mB, w, aw, gF, gG, mC, mD int32
	var mE, mF, cv, cw, bd, i, c, ax, mG, gH, cx, mH, gI, mI, mJ, gJ int32
	var cy, mK, mL, mM, gK, be, gL, mN, gM, mO, mP, mQ, mR, mS, gN, mT int32
	var gO, mU, gP, gQ, mV, mW, mX, cz, cA, mY, cB, gR, cC, mZ, gS, gT int32
	var cD, m0, cE, bf, gU, m1, m2, gV, m3, m4, cF, gW, m5, m6, m7, gX int32
	var gY, gZ, bg, cG, m8, m9, na, cH, cI, nb, nc, g0, g1, nd, ne, g2 int32
	var cJ, g3, nf, cK, cL, g4, ng, nh, cM, ni, nj, bh, ay, az, g5, g6 int32
	var nk, g7, cN, aA, g8, cO, cP, cQ, cR, g9, cS, ha, aB, hb, hc, hd int32
	var nl, cT, cU, aC, nm, cV, nn, no, np, bi, he, hf, cW, j, d, aD int32
	var nq, hg, cX, nr, hh, ns, nt, hi, cY, nu, nv, nw, hj, bj, hk, nx int32
	var hl, ny, nz, nA, nB, nC, hm, nD, hn, nE, ho, hp, nF, nG, nH, cZ int32
	var c0, nI, c1, hq, c2, nJ, hr, hs, c3, nK, c4, bk, ht, nL, nM, hu int32
	var nN, nO, c5, hv, nP, nQ, nR, hw, hx, hy, bl, c6, nS, nT, nU, c7 int32
	var c8, nV, nW, hz, hA, nX, nY, hB, c9, hC, nZ, da, db, hD, n0, n1 int32
	var dc, n2, n3, bm, aE, aF, hE, hF, n4, hG, dd, aG, hH, de, df, dg int32
	var dh, hI, di, hJ, aH, hK, hL, hM, n5, dj, dk, aI, n6, dl, n7, n8 int32
	var dm, bn, dn, bo, k, e, aJ, n9, hN, do, oa, hO, ob, oc, hP, dp int32
	var od, oe, of, hQ, bp, hR, og, hS, oh, oi, oj, ok, ol, hT, om, hU int32
	var on, hV, hW, oo, op, oq, dq, dr, or, ds, hX, dt, os, hY, hZ, du int32
	var ot, dv, bq, h0, ou, ov, h1, ow, ox, dw, h2, oy, oz, oA, h3, h4 int32
	var h5, br, dx, oB, oC, oD, dy, dz, oE, oF, h6, h7, oG, oH, h8, dA int32
	var h9, oI, dB, dC, ia, oJ, oK, dD, oL, oM, bs, aK, aL, ib, ic, oN int32
	var id, dE, aM, ie, dF, dG, dH, dI, ig, dJ, ih, aN, ii, ij, ik, oO int32
	var dK, dL, aO, oP, dM, oQ, oR, dN, il, dO, bt, im, bu, in, dP, io int32
	var bv, ip, l, f, aP, oS, iq, dQ, oT, ir, oU, oV, is, dR, oW, oX int32
	var oY, it, bw, iu, oZ, iv, o0, o1, o2, o3, o4, iw, o5, ix, o6, iy int32
	var iz, o7, o8, o9, dS, dT, pa, dU, iA, dV, pb, iB, iC, dW, pc, dX int32
	var bx, iD, pd, pe, iE, pf, pg, dY, iF, ph, pi, pj, iG, iH, iI, by int32
	var dZ, pk, pl, pm, d0, d1, pn, po, iJ, iK, pp, pq, iL, d2, iM, pr int32
	var d3, d4, iN, ps, pt, d5, pu, pv, bz, aQ, aR, iO, iP, pw, iQ, d6 int32
	var aS, iR, d7, d8, d9, ea, iS, eb, iT, aT, iU, iV, iW, px, ec, ed int32
	var aU, py, ee, pz, pA, pB, iX, iY, ef, eg, n, g, aV, pC, iZ, eh int32
	var pD, i0, pE, pF, i1, ei, pG, pH, pI, i2, bA, i3, pJ, i4, pK, pL int32
	var pM, pN, pO, i5, pP, i6, pQ, i7, i8, pR, pS, pT, ej, ek, pU, el int32
	var i9, em, pV, ja, jb, en, pW, eo, bB, jc, pX, pY, jd, pZ, p0, ep int32
	var je, p1, p2, p3, jf, jg, jh, bC, eq, p4, p5, p6, er, es, p7, p8 int32
	var ji, jj, p9, qa, jk, et, jl, qb, eu, ev, jm, qc, qd, ew, qe, qf int32
	var bD, aW, aX, jn, jo, qg, jp, ex, aY, jq, ey, ez, eA, eB, jr, eC int32
	var js, aZ, jt, ju, jv, qh, eD, eE, a0, qi, eF, qj, qk, eG, bE, eH int32
	var bF, o, h, a1, ql, jw, eI, qm, jx, qn, qo, jy, eJ, qp, qq, qr int32
	var jz, bG, jA, qs, jB, qt, qu, qv, qw, qx, jC, qy, jD, qz, jE, jF int32
	var qA, qB, qC, eK, eL, qD, eM, jG, eN, qE, jH, jI, eO, qF, eP, bH int32
	var jJ, qG, qH, jK, qI, qJ, eQ, jL, qK, qL, qM, jM, jN, jO, bI, eR int32
	var qN, qO, qP, eS, eT, qQ, qR, jP, jQ, qS, qT, jR, eU, jS, qU, eV int32
	var eW, jT, qV, qW, eX, qX, qY, bJ, a2, a3, jU, jV, qZ, jW, eY, a4 int32
	var jX, eZ, e0, e1, e2, jY, e3, jZ, a5, j0, j1, j2, q0, e4, e5, a6 int32
	var q1, e6, q2, q3, e7, bK, j3, e8, bL, bM, e9, q4, q5, q6, bN, q7 int32
	var q8, bO, q9, ra, rb, rc int32
	var bP, a7, j4, j5, fa, j6, bQ, j7, j8, fb, bR, j9, fc, fd, fe, ka int64
	var kb, kc, D, W, ff, kd, ke, kf, fg, fh, bS, fi, kg, kh, x, rd int64
	var re, rf, rg, ki, kj, kk, bT, kl, fj, km, kn, E, ko, kp, bU, fk int64
	var fl, kq, fm, X, fn, F, kr, ks, Y, bV, fo, Z, q, bW, a8, kt int64
	var ku, fp, kv, bX, kw, kx, fq, bY, ky, fr, fs, ft, kz, kA, kB, G int64
	var aa, fu, kC, kD, kE, fv, fw, bZ, fx, kF, kG, y, rh, ri, rj, rk int64
	var kH, kI, kJ, b0, kK, fy, kL, kM, H, kN, kO, b1, fz, fA, kP, fB int64
	var ab, fC, I, kQ, kR, ac, b2, fD, ad, r, b3, a9, kS, kT, fE, kU int64
	var b4, kV, kW, fF, b5, kX, fG, fH, fI, kY, kZ, k0, J, ae, fJ, k1 int64
	var k2, k3, fK, fL, b6, fM, k4, k5, z, rl, rm, rn, ro, k6, k7, k8 int64
	var b7, k9, fN, la, lb, K, lc, ld, b8, fO, fP, le, fQ, af, fR, L int64
	var lf, lg, ag, b9, fS, ah, s, ca, ba, lh, li, fT, lj, cb, lk, ll int64
	var fU, cc, lm, fV, fW, fX, ln, lo, lp, N, ai, fY, lq, lr, ls, fZ int64
	var f0, cd, f1, lt, lu, A, rp, rq, rr, rs, lv, lw, lx, ce, ly, f2 int64
	var lz, lA, O, lB, lC, cf, f3, f4, lD, f5, aj, f6, P, lE, lF, ak int64
	var cg, f7, al, t, ch, bb, lG, lH, f8, lI, ci, lJ, lK, f9, cj, lL int64
	var ga, gb, gc, lM, lN, lO, Q, am, gd, lP, lQ, lR, ge, gf, ck, gg int64
	var lS, lT, B, rt, ru, rv, rw, lU, lV, lW, cl, lX, gh, lY, lZ, R int64
	var l3, l4, cm, gi, gj, l5, gk, an, gl, S, l6, l7, ao, cn, gm, ap int64
	var u, co, bc, l8, l9, gn, ma, cp, mb, mc, gp, cq, md, gq, gr, gs int64
	var me, mf, mg, T, aq, gt, mh, mi, mj, gu, gv, cr, gw, mk, ml, C int64
	var rx, ry, rz, rA, mm, mn, mo, cs, mp, gx, mq, mr, U, ms, mt, ct int64
	var gy, gz, mu, gA, ar, gB, V, mv, mw, as, cu, gC, at, v int64
	au = 0
	mx = m.G0
	p = mx - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av == au {
		w = au
		goto ae
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(av)+16)))
	gE = 514
	if gD&gE != gE {
		goto as
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	if my != 1 {
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w = mz
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aw == 0 {
		goto m
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	gG = 514
	if gF&gG != gG {
		goto at
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	if mC != 1 {
		goto at
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cv = mD
bq:
	if base.B2i32(w == 0)|base.B2i32(cv == 0) != 0 {
		goto m
	}
	cw = 0
	bd = au
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cw == 186)|base.B2i32(cw == 22) == 0 {
		goto bs
	}
	bi = bd
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = he
	hf = bi + w
	cW = he
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = cW + hf
	d = p + 12
	bW = 0
	a8 = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[164]))))
	switch nq {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2, 27:
		H = a8
		goto t
	case 3:
		goto av
	case 4, 5:
		goto bw
	case 6:
		goto bx
	case 7:
		goto by
	case 8:
		goto bz
	case 9:
		goto bA
	case 10:
		goto bB
	case 11:
		goto bC
	case 12:
		goto bD
	case 13:
		goto bE
	case 14:
		goto bF
	case 15:
		goto bG
	case 16:
		goto bH
	case 17:
		goto bI
	case 18:
		goto bJ
	case 19:
		goto bK
	case 20:
		goto bL
	case 21:
		goto bM
	case 22:
		goto bN
	case 23:
		goto bO
	case 24:
		goto bP
	case 25:
		goto bQ
	case 26:
		goto bR
	default:
	case 29:
		goto bS
	case 30:
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
a:
	ac = 1
F:
	r = ac
g:
	dm = cW + base.I32_wrap_i64(r)
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bn&-2 == 184 {
		cW = dm
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	if bn == 22 {
		goto bU
	}
	bu = bn
	in = dm
bV:
	dP = in + bi
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	if bu != 120 {
		goto bW
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = io
	bv = io
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ip
	l = bv + (dP + w)
	f = p + 12
	ca = 0
	ba = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[164]))))
	switch oS {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2, 27:
		O = ba
		goto u
	case 3:
		goto aw
	case 4, 5:
		goto b0
	case 6:
		goto b1
	case 7:
		goto b2
	case 8:
		goto b3
	case 9:
		goto b4
	case 10:
		goto b5
	case 11:
		goto b6
	case 12:
		goto b7
	case 13:
		goto b8
	case 14:
		goto b9
	case 15:
		goto ca
	case 16:
		goto cb
	case 17:
		goto cc
	case 18:
		goto cd
	case 19:
		goto ce
	case 20:
		goto cf
	case 21:
		goto cg
	case 22:
		goto ch
	case 23:
		goto ci
	case 24:
		goto cj
	case 25:
		goto ck
	case 26:
		goto cl
	default:
	case 29:
		goto cm
	case 30:
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
b:
	ak = 1
G:
	t = ak
h:
	pB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 4294967293 < uint32(pB-186) {
		bv = base.I32_wrap_i64(t) + bv
		goto bX
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = iX
	iY = bv + dP
	ef = w + iY
	eg = iX
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = eg + ef
	g = p + 12
	ch = 0
	bb = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[164]))))
	switch pC {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2, 27:
		R = bb
		goto v
	case 3:
		goto ax
	case 4, 5:
		goto cr
	case 6:
		goto cs
	case 7:
		goto ct
	case 8:
		goto cu
	case 9:
		goto cv
	case 10:
		goto cw
	case 11:
		goto cx
	case 12:
		goto cy
	case 13:
		goto cz
	case 14:
		goto cA
	case 15:
		goto cB
	case 16:
		goto cC
	case 17:
		goto cD
	case 18:
		goto cE
	case 19:
		goto cF
	case 20:
		goto cG
	case 21:
		goto cH
	case 22:
		goto cI
	case 23:
		goto cJ
	case 24:
		goto cK
	case 25:
		goto cL
	case 26:
		goto cM
	default:
	case 29:
		goto cN
	case 30:
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
c:
	ao = 1
H:
	u = ao
i:
	eG = eg + base.I32_wrap_i64(u)
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bE&-2 == 184 {
		eg = eG
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bE
	if bE != 22 {
		bM = bE
		e9 = eG
		goto ay
	}
	eH = eG
	bF = 1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = eH + ef
	h = p + 12
	co = 0
	bc = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[164]))))
	switch ql {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2, 27:
		U = bc
		goto w
	case 3:
		goto az
	case 4, 5:
		goto cS
	case 6:
		goto cT
	case 7:
		goto cU
	case 8:
		goto cV
	case 9:
		goto cW
	case 10:
		goto cX
	case 11:
		goto cY
	case 12:
		goto cZ
	case 13:
		goto c0
	case 14:
		goto c1
	case 15:
		goto c2
	case 16:
		goto c3
	case 17:
		goto c4
	case 18:
		goto c5
	case 19:
		goto c6
	case 20:
		goto c7
	case 21:
		goto c8
	case 22:
		goto c9
	case 23:
		goto da
	case 24:
		goto db
	case 25:
		goto dc
	case 26:
		goto dd
	default:
	case 29:
		goto de
	case 30:
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
d:
	as = 1
I:
	v = as
j:
	e7 = eH + base.I32_wrap_i64(v)
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch bK - 22 {
	case 0:
		goto dg
	case 1:
		goto dh
	default:
	}
	if bK != 186 {
		e8 = bK
		bL = bF
		goto af
	}
	bM = bK
	e9 = e7
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bM
	m.StepsLeft = b - 1
	q4 = Fn17199(m, l0, bM, ef, e9, cv, p+4)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto R
	}
	if q4 != 0 {
		goto m
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q6 != 0 {
		bi = iY
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+17)))
	if q7&144 == 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn16298(m, bN, 1)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto R
	}
m:
	m.G0 = p + 16
	m.StepsLeft = b
	return
as:
	if gD&1 != 0 {
		w = au
		goto ae
	}
	m.StepsLeft = b - 1
	mA = Fn16251(m, av, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB == 0 {
		w = mA
		goto ae
	}
R:
	m.StepsLeft = b
	return
at:
	if gF&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	mE = Fn16251(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto R
	}
	cv = mE
	goto bq
bs:
	i = bd + w
	c = p + 8
	bP = 0
	a7 = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[164]))))
	switch mG {
	case 0:
		goto dj
	case 1:
		goto dk
	case 2, 27:
		E = a7
		goto x
	case 3:
		goto aA
	case 4, 5:
		goto dl
	case 6:
		goto dm
	case 7:
		goto dn
	case 8:
		goto do
	case 9:
		goto dp
	case 10:
		goto dq
	case 11:
		goto dr
	case 12:
		goto ds
	case 13:
		goto dt
	case 14:
		goto du
	case 15:
		goto dv
	case 16:
		goto dw
	case 17:
		goto dx
	case 18:
		goto dy
	case 19:
		goto dz
	case 20:
		goto dA
	case 21:
		goto dB
	case 22:
		goto dC
	case 23:
		goto dD
	case 24:
		goto dE
	case 25:
		goto dF
	case 26:
		goto dG
	default:
	case 29:
		goto dH
	case 30:
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
e:
	Y = 1
J:
	q = Y
k:
	np = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cw = np
	bd = bd + base.I32_wrap_i64(q)
	goto br
n:
	q = 2
	goto k
y:
	q = Z
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	Z = fo
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	Z = bV
	goto y
K:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[161]))))
	if nm&70 == 0 {
		Y = F
		goto J
	}
	cV = base.I32_wrap_i64(F) + i + 1
	kr = F
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ks = kr + 1
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[161]))))
	if no&70 != 0 {
		cV = cV + 1
		kr = ks
		goto dJ
	}
	Y = ks
	goto J
ah:
	bh = 0
	ay = gQ
	az = gP
	bU = bP
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ay-58)&255) <= 245 {
		goto dL
	}
	g6 = az
dM:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bh+(i+1)))))
	bh = bh + 1
	ay = nk
	az = g6
	bU = bU + 1
	goto dK
x:
	cM = i + base.I32_wrap_i64(E)
	ko = E - 1
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = ko + 1
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni)+uint32(_consts[161]))))
	if nj&70 != 0 {
		cM = cM + 1
		ko = kp
		goto dN
	}
	fo = kp
	goto ag
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto e
dH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = 0
	goto k
dI:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ng != 187 {
		E = a7
		goto x
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nh != 191 {
		E = a7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = 3
	goto k
dj:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ne != 39 {
		E = a7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	g2 = i + 1
	kk = 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = kk + 1
	cJ = g2 + 1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[161]))))
	if nf&8 != 0 {
		g2 = cJ
		kk = bT
		goto dO
	}
	if g3 == 39 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cK = cJ
	fj = bT
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	g4 = 0
	if base.B2i32(cL == g4)|base.B2i32(cL == 39) == g4 {
		goto dS
	}
	km = fj
	kn = base.I64_extend_i32_u(base.B2i32(cL != 0))
dT:
	q = kn + km
	goto k
dk:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+uint32(_consts[164]))))
	if 2 < uint32(m4) {
		E = a7
		goto x
	}
	cF = i + 2
	kh = 1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = kh + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[164]))))
	if uint32(m5) < 3 {
		cF = cF + 1
		kh = x
		goto dU
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[161]))))
	if m6&70 != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[162]))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	re = int64(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[162]))))
	rf = base.I64_rem_s(rd*3^re<<2^x, int64(127))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rf))+uint32(_consts[165]))))
	if gY != 0 {
		goto dW
	}
aC:
	q = x
	goto k
dl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gS == 0 {
		goto dX
	}
	gT = gS
	D = 1
	W = bP
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = gT & 255
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[161]))))
	if m0&70 != 0 {
		goto dZ
	}
	if base.B2i32(cD != 40)|base.B2i32(W <= 0) == 0 {
		goto d0
	}
	if cD != 58 {
		bS = D
		fi = W
		goto aD
	}
	ke = D + 1
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(ke)))))
	if m2 != 58 {
		bS = D
		fi = W
		goto aD
	}
	kf = ke
	fg = W
d1:
	fh = kf + 1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fh)))))
	if gV != 0 {
		gT = gV
		D = fh
		W = fg
		goto dY
	}
	bS = fh
	fi = fg
aD:
	if fi != 0 {
		Y = bS
		goto J
	}
	kg = bS
d2:
	bV = kg
	goto S
dm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cC = i + 1
	kb = bP
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = kb + 1
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if 246 <= uint32((mZ-58)&255) {
		cC = cC + 1
		kb = kc
		goto d3
	}
	Y = kc
	goto J
d4:
	cB = i + 1
	fe = 1
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gR == 0 {
		bV = fe
		goto S
	}
	ka = fe + 1
	if gR != 93 {
		cB = cB + 1
		fe = ka
		goto d5
	}
	fo = ka
	goto ag
aA:
	gP = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gQ != 48 {
		goto ah
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mV|32 != 120 {
		goto ah
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[161]))))
	if mX&8 == 0 {
		goto ah
	}
	cz = i + 3
	fd = 3
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[161]))))
	if mY&8 == 0 {
		goto d7
	}
d8:
	cz = cz + 1
	fd = fd + 1
	goto d6
dG:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((mU-58)&255) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto e
d9:
	gN = gH
	fb = 1
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN == ax {
		goto eb
	}
	j9 = fb
ec:
	fc = j9 + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fc)))))
	if gO != 0 {
		gN = gO
		fb = fc
		goto ea
	}
	bV = fc
	goto S
dF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto e
dE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto e
dD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto e
dq:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mS != 124 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto n
dv:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mR != 61 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
dt:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch mQ - 61 {
	case 0:
		goto ef
	case 1:
		goto eg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto e
ds:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch mP - 60 {
	case 0:
		goto eh
	case 1:
		goto ei
	case 2:
		goto ej
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto e
du:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mO == 61 {
		goto ek
	}
	j8 = 1
el:
	q = j8
	goto k
dC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto e
dw:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mM != 42 {
		goto aB
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if gK == 0 {
		goto aB
	}
	be = i + 3
	gL = gK
	bQ = 3
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL == 42 {
		goto en
	}
eo:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gM == 0 {
		j7 = bQ
		goto aE
	}
	be = be + 1
	gL = gM
	bQ = bQ + 1
	goto em
dB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto e
dA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto e
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto e
dy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto e
dr:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	gJ = mJ - 45
	if gJ != 0 {
		goto ep
	}
	cy = i + 2
	fa = 2
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	switch mK {
	case 0, 10:
		goto er
	default:
	}
	cy = cy + 1
	fa = fa + 1
	goto eq
dn:
	cx = i + 1
	j4 = bP
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = j4 + 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	gI = 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+uint32(_consts[161]))))
	if mI&gI != 0 {
		cx = cx + gI
		j4 = j5
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	Z = j5
	goto y
do:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gH != 0 {
		goto d9
	}
	bV = 1
	goto S
dp:
	if ax != 93 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = 1
	goto k
et:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto e
eu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if mL == 62 {
		goto ev
	}
	j6 = 2
ew:
	q = j6
	goto k
ep:
	if gJ == 17 {
		goto eu
	}
	goto et
er:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	Z = fa
	goto y
ev:
	j6 = 3
	goto ew
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	Z = j7
	goto y
ex:
	j7 = bQ + 1
	goto aE
en:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if mN == 47 {
		goto ex
	}
	goto eo
ek:
	j8 = 2
	goto el
eh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto n
ej:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto n
ei:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto n
eg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto n
ef:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto n
ee:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto e
ed:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto e
ey:
	if ax == 39 {
		goto ez
	}
	fo = bR
	goto ag
eb:
	bR = fb + 1
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bR)))))
	if mT != ax {
		goto ey
	}
	j9 = bR
	goto ec
ez:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	Z = bR
	goto y
d7:
	if cA != 95 {
		aC = cA
		F = fd
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto d8
dX:
	kg = 1
	goto d2
dZ:
	kf = D
	fg = W + 1
	goto d1
d0:
	cE = i + base.I32_wrap_i64(D) + 1
	ff = D + 1
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if bf == 0 {
		goto eB
	}
	kd = ff + 1
	if bf != 41 {
		goto eC
	}
eD:
	if bf == 41 {
		Y = kd
		goto J
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ff
	goto k
eC:
	gU = 1
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[161]))))
	if m1&gU == 0 {
		cE = cE + gU
		ff = kd
		goto eA
	}
	goto eD
dV:
	E = x + 1
	goto x
aF:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nd
	goto aC
dW:
	gZ = gY
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = gZ & 255
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[167]))))
	if x != rg {
		goto T
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[168]))))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[169]))))
	if gX&223 != m8 {
		goto T
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[170]))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m9 != na&223 {
		goto T
	}
	if x < 3 {
		goto aF
	}
	cH = i + 2
	cI = cG + 12230130
	ki = x - 2
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if nb != nc&223 {
		goto T
	}
	g0 = 1
	kj = ki - 1
	if base.B2i32(kj == 0) == 0 {
		cH = cH + g0
		cI = cI + g0
		ki = kj
		goto eF
	}
	goto aF
T:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[171]))))
	if g1 != 0 {
		gZ = g1
		goto eE
	}
	goto aC
dP:
	kl = 1
	if bT&kl == 0 {
		km = bT
		kn = kl
		goto dT
	}
	goto dQ
dS:
	cK = cK + 1
	fj = fj + 1
	goto dR
aG:
	if aB|32 != 101 {
		aC = aB
		F = X
		goto K
	}
	hc = i + ha
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+1))))
	if uint32((hd-58)&255) <= 245 {
		goto eG
	}
eH:
	if hb == 156 {
		goto eI
	}
eJ:
	cT = base.I32_wrap_i64(X) + i + 2
	fn = X + 2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if uint32((cU-58)&255) <= 245 {
		goto eL
	}
eM:
	cT = cT + 1
	fn = fn + 1
	goto eK
aH:
	aA = g7
	cO = az
	cQ = 154
	fl = bU
	cN = aA
	g8 = cO
	cP = cQ
	fk = fl
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 0 {
		goto eN
	}
	cR = base.I32_wrap_i64(fk)
	kq = fk
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = cR + 1
	fm = kq + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+(i+1)))))
	if 245 < uint32((cS-58)&255) {
		cR = g9
		kq = fm
		goto eO
	}
	if cS != 95 {
		ha = g9
		aB = cS
		hb = g8
		X = fm
		goto aG
	}
	aA = 0
	cQ = 183
	fl = fm
	cN = aA
	cP = cQ
	fk = fl
	goto aI
eP:
	g7 = 1
	goto aH
dL:
	if ay == 95 {
		g5 = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = g5
		g6 = g5
		goto dM
	}
	if ay != 46 {
		ha = bh
		aB = ay
		hb = az
		X = bU
		goto aG
	}
	if az != 156 {
		goto eP
	}
	g7 = 0
	goto aH
eN:
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	aA = 1
	cO = cP
	cN = aA
	g8 = cO
	goto aI
eG:
	switch hd - 43 {
	case 0, 2:
	default:
		aC = aB
		F = X
		goto K
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(hc+2))))
	if uint32((nl-58)&255) < 246 {
		aC = aB
		F = X
		goto K
	}
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto eJ
eL:
	if cU == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto eM
	}
	aC = cU
	F = fn
	goto K
di:
	rc = 4
	*(*uint16)(unsafe.Add(a, uint32(bN)+16)) = uint16(rc)
	*(*int64)(unsafe.Add(a, uint32(bN))) = 1
	goto m
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+17)))
	if q9&144 != 0 {
		goto eQ
	}
	rb = 4
	*(*uint16)(unsafe.Add(a, uint32(bO)+16)) = uint16(rb)
	*(*int64)(unsafe.Add(a, uint32(bO))) = 0
	goto m
o:
	r = 2
	goto g
z:
	r = ad
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	ad = fD
	goto z
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	ad = b2
	goto z
L:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[161]))))
	if n6&70 == 0 {
		ac = I
		goto F
	}
	dl = base.I32_wrap_i64(I) + j + 1
	kQ = I
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	kR = kQ + 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+uint32(_consts[161]))))
	if n8&70 != 0 {
		dl = dl + 1
		kQ = kR
		goto eR
	}
	ac = kR
	goto F
aj:
	bm = 0
	aE = hp
	aF = ho
	b1 = bW
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aE-58)&255) <= 245 {
		goto eT
	}
	hF = aF
eU:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+(j+1)))))
	bm = bm + 1
	aE = n4
	aF = hF
	b1 = b1 + 1
	goto eS
t:
	dc = j + base.I32_wrap_i64(H)
	kN = H - 1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = kN + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(n2)+uint32(_consts[161]))))
	if n3&70 != 0 {
		dc = dc + 1
		kN = kO
		goto eV
	}
	fD = kO
	goto ai
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = 0
	goto g
bT:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n0 != 187 {
		H = a8
		goto t
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if n1 != 191 {
		H = a8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = 3
	goto g
bu:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nY != 39 {
		H = a8
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hB = j + 1
	kJ = 1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = kJ + 1
	c9 = hB + 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[161]))))
	if nZ&8 != 0 {
		hB = c9
		kJ = b0
		goto eW
	}
	if hC == 39 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	da = c9
	fy = b0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	hD = 0
	if base.B2i32(db == hD)|base.B2i32(db == 39) == hD {
		goto e0
	}
	kL = fy
	kM = base.I64_extend_i32_u(base.B2i32(db != 0))
e1:
	r = kM + kL
	goto g
bv:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[164]))))
	if 2 < uint32(nO) {
		H = a8
		goto t
	}
	c5 = j + 2
	kG = 1
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = kG + 1
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[164]))))
	if uint32(nP) < 3 {
		c5 = c5 + 1
		kG = y
		goto e2
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[161]))))
	if nQ&70 != 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(nR)+uint32(_consts[162]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ri = int64(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[162]))))
	rj = base.I64_rem_s(rh*3^ri<<2^y, int64(127))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rj))+uint32(_consts[165]))))
	if hx != 0 {
		goto e4
	}
aL:
	r = y
	goto g
bw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hr == 0 {
		goto e5
	}
	hs = hr
	G = 1
	aa = bW
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = hs & 255
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[161]))))
	if nK&70 != 0 {
		goto e7
	}
	if base.B2i32(c3 != 40)|base.B2i32(aa <= 0) == 0 {
		goto e8
	}
	if c3 != 58 {
		bZ = G
		fx = aa
		goto aM
	}
	kD = G + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kD)))))
	if nM != 58 {
		bZ = G
		fx = aa
		goto aM
	}
	kE = kD
	fv = aa
e9:
	fw = kE + 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hu != 0 {
		hs = hu
		G = fw
		aa = fv
		goto e6
	}
	bZ = fw
	fx = fv
aM:
	if fx != 0 {
		ac = bZ
		goto F
	}
	kF = bZ
fa:
	b2 = kF
	goto U
bx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	c2 = j + 1
	kA = bW
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = kA + 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if 246 <= uint32((nJ-58)&255) {
		c2 = c2 + 1
		kA = kB
		goto fb
	}
	ac = kB
	goto F
fc:
	c1 = j + 1
	ft = 1
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if hq == 0 {
		b2 = ft
		goto U
	}
	kz = ft + 1
	if hq != 93 {
		c1 = c1 + 1
		ft = kz
		goto fd
	}
	fD = kz
	goto ai
av:
	ho = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hp != 48 {
		goto aj
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nF|32 != 120 {
		goto aj
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(nG)+uint32(_consts[161]))))
	if nH&8 == 0 {
		goto aj
	}
	cZ = j + 3
	fs = 3
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[161]))))
	if nI&8 == 0 {
		goto ff
	}
fg:
	cZ = cZ + 1
	fs = fs + 1
	goto fe
bR:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((nE-58)&255) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto a
fh:
	hm = hg
	fq = 1
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hm == aD {
		goto fj
	}
	ky = fq
fk:
	fr = ky + 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hn != 0 {
		hm = hn
		fq = fr
		goto fi
	}
	b2 = fr
	goto U
bQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto a
bB:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nC != 124 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto o
bG:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nB != 61 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
bE:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nA - 61 {
	case 0:
		goto fn
	case 1:
		goto fo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto a
bD:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nz - 60 {
	case 0:
		goto fp
	case 1:
		goto fq
	case 2:
		goto fr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ny == 61 {
		goto fs
	}
	kx = 1
ft:
	r = kx
	goto g
bN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto a
bH:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nw != 42 {
		goto aK
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hj == 0 {
		goto aK
	}
	bj = j + 3
	hk = hj
	bX = 3
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hk == 42 {
		goto fv
	}
fw:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hl == 0 {
		kw = bX
		goto aN
	}
	bj = bj + 1
	hk = hl
	bX = bX + 1
	goto fu
bM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto a
bC:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	hi = nt - 45
	if hi != 0 {
		goto fx
	}
	cY = j + 2
	fp = 2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	switch nu {
	case 0, 10:
		goto fz
	default:
	}
	cY = cY + 1
	fp = fp + 1
	goto fy
by:
	cX = j + 1
	kt = bW
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = kt + 1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	hh = 1
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr)+uint32(_consts[161]))))
	if ns&hh != 0 {
		cX = cX + hh
		kt = ku
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	ad = ku
	goto z
bz:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hg != 0 {
		goto fh
	}
	b2 = 1
	goto U
bA:
	if aD != 93 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = 1
	goto g
fB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto a
fC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if nv == 62 {
		goto fD
	}
	kv = 2
fE:
	r = kv
	goto g
fx:
	if hi == 17 {
		goto fC
	}
	goto fB
fz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ad = fp
	goto z
fD:
	kv = 3
	goto fE
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	ad = kw
	goto z
fF:
	kw = bX + 1
	goto aN
fv:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if nx == 47 {
		goto fF
	}
	goto fw
fs:
	kx = 2
	goto ft
fp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto o
fr:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto o
fq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto o
fo:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto o
fn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto o
fm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto a
fl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto a
fG:
	if aD == 39 {
		goto fH
	}
	fD = bY
	goto ai
fj:
	bY = fq + 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bY)))))
	if nD != aD {
		goto fG
	}
	ky = bY
	goto fk
fH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	ad = bY
	goto z
ff:
	if c0 != 95 {
		aI = c0
		I = fs
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto fg
e5:
	kF = 1
	goto fa
e7:
	kE = G
	fv = aa + 1
	goto e9
e8:
	c4 = j + base.I32_wrap_i64(G) + 1
	fu = G + 1
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if bk == 0 {
		goto fJ
	}
	kC = fu + 1
	if bk != 41 {
		goto fK
	}
fL:
	if bk == 41 {
		ac = kC
		goto F
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = fu
	goto g
fK:
	ht = 1
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[161]))))
	if nL&ht == 0 {
		c4 = c4 + ht
		fu = kC
		goto fI
	}
	goto fL
e3:
	H = y + 1
	goto t
aO:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = nX
	goto aL
e4:
	hy = hx
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = hy & 255
	rk = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[167]))))
	if y != rk {
		goto V
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[168]))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[169]))))
	if hw&223 != nS {
		goto V
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[170]))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nT != nU&223 {
		goto V
	}
	if y < 3 {
		goto aO
	}
	c7 = j + 2
	c8 = c6 + 12230130
	kH = y - 2
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if nV != nW&223 {
		goto V
	}
	hz = 1
	kI = kH - 1
	if base.B2i32(kI == 0) == 0 {
		c7 = c7 + hz
		c8 = c8 + hz
		kH = kI
		goto fN
	}
	goto aO
V:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[171]))))
	if hA != 0 {
		hy = hA
		goto fM
	}
	goto aL
eX:
	kK = 1
	if b0&kK == 0 {
		kL = b0
		kM = kK
		goto e1
	}
	goto eY
e0:
	da = da + 1
	fy = fy + 1
	goto eZ
aP:
	if aH|32 != 101 {
		aI = aH
		I = ab
		goto L
	}
	hL = j + hJ
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL+1))))
	if uint32((hM-58)&255) <= 245 {
		goto fO
	}
fP:
	if hK == 156 {
		goto fQ
	}
fR:
	dj = base.I32_wrap_i64(ab) + j + 2
	fC = ab + 2
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if uint32((dk-58)&255) <= 245 {
		goto fT
	}
fU:
	dj = dj + 1
	fC = fC + 1
	goto fS
aQ:
	aG = hG
	de = aF
	dg = 154
	fA = b1
	dd = aG
	hH = de
	df = dg
	fz = fA
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd == 0 {
		goto fV
	}
	dh = base.I32_wrap_i64(fz)
	kP = fz
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = dh + 1
	fB = kP + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+(j+1)))))
	if 245 < uint32((di-58)&255) {
		dh = hI
		kP = fB
		goto fW
	}
	if di != 95 {
		hJ = hI
		aH = di
		hK = hH
		ab = fB
		goto aP
	}
	aG = 0
	dg = 183
	fA = fB
	dd = aG
	df = dg
	fz = fA
	goto aR
fX:
	hG = 1
	goto aQ
eT:
	if aE == 95 {
		hE = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hE
		hF = hE
		goto eU
	}
	if aE != 46 {
		hJ = bm
		aH = aE
		hK = aF
		ab = b1
		goto aP
	}
	if aF != 156 {
		goto fX
	}
	hG = 0
	goto aQ
fV:
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	aG = 1
	de = df
	dd = aG
	hH = de
	goto aR
fO:
	switch hM - 43 {
	case 0, 2:
	default:
		aI = aH
		I = ab
		goto L
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(hL+2))))
	if uint32((n5-58)&255) < 246 {
		aI = aH
		I = ab
		goto L
	}
	goto fP
fQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto fR
fT:
	if dk == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto fU
	}
	aI = dk
	I = fC
	goto L
bU:
	dn = dm
	bo = 1
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = dn + hf
	e = p + 12
	b3 = 0
	a9 = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[164]))))
	switch n9 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2, 27:
		K = a9
		goto A
	case 3:
		goto aS
	case 4, 5:
		goto f1
	case 6:
		goto f2
	case 7:
		goto f3
	case 8:
		goto f4
	case 9:
		goto f5
	case 10:
		goto f6
	case 11:
		goto f7
	case 12:
		goto f8
	case 13:
		goto f9
	case 14:
		goto ga
	case 15:
		goto gb
	case 16:
		goto gc
	case 17:
		goto gd
	case 18:
		goto ge
	case 19:
		goto gf
	case 20:
		goto gg
	case 21:
		goto gh
	case 22:
		goto gi
	case 23:
		goto gj
	case 24:
		goto gk
	case 25:
		goto gl
	case 26:
		goto gm
	default:
	case 29:
		goto gn
	case 30:
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
f:
	ag = 1
M:
	s = ag
l:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch dN - 22 {
	case 0:
		goto gq
	case 1:
		goto gr
	default:
	}
	if dN == 186 {
		goto aJ
	}
	dO = dN
	bt = bo
aT:
	im = dn + base.I32_wrap_i64(s)
	if 0 < bt {
		dn = im
		bo = bt
		goto fY
	}
	bu = dO
	in = im
	goto bV
p:
	s = 2
	goto l
B:
	s = ah
	goto l
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	ah = fS
	goto B
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	ah = b9
	goto B
N:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[161]))))
	if oP&70 == 0 {
		ag = L
		goto M
	}
	dM = base.I32_wrap_i64(L) + k + 1
	lf = L
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	lg = lf + 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(oQ)+uint32(_consts[161]))))
	if oR&70 != 0 {
		dM = dM + 1
		lf = lg
		goto gs
	}
	ag = lg
	goto M
al:
	bs = 0
	aK = hW
	aL = hV
	b8 = b3
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aK-58)&255) <= 245 {
		goto gu
	}
	ic = aL
gv:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(k+1)))))
	bs = bs + 1
	aK = oN
	aL = ic
	b8 = b8 + 1
	goto gt
A:
	dD = k + base.I32_wrap_i64(K)
	lc = K - 1
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = lc + 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+uint32(_consts[161]))))
	if oM&70 != 0 {
		dD = dD + 1
		lc = ld
		goto gw
	}
	fS = ld
	goto ak
aU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto f
gn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = 0
	goto l
gp:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oJ != 187 {
		K = a9
		goto A
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oK != 191 {
		K = a9
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = 3
	goto l
fZ:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oH != 39 {
		K = a9
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	h8 = k + 1
	k8 = 1
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = k8 + 1
	dA = h8 + 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[161]))))
	if oI&8 != 0 {
		h8 = dA
		k8 = b7
		goto gx
	}
	if h9 == 39 {
		goto gy
	}
gz:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dB = dA
	fN = b7
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	ia = 0
	if base.B2i32(dC == ia)|base.B2i32(dC == 39) == ia {
		goto gB
	}
	la = fN
	lb = base.I64_extend_i32_u(base.B2i32(dC != 0))
gC:
	s = lb + la
	goto l
f0:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[164]))))
	if 2 < uint32(ox) {
		K = a9
		goto A
	}
	dw = k + 2
	k5 = 1
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = k5 + 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[164]))))
	if uint32(oy) < 3 {
		dw = dw + 1
		k5 = z
		goto gD
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[161]))))
	if oz&70 != 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	rl = int64(*(*uint8)(unsafe.Add(a, uint32(oA)+uint32(_consts[162]))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rm = int64(*(*uint8)(unsafe.Add(a, uint32(h3)+uint32(_consts[162]))))
	rn = base.I64_rem_s(rl*3^rm<<2^z, int64(127))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rn))+uint32(_consts[165]))))
	if h4 != 0 {
		goto gF
	}
aV:
	s = z
	goto l
f1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if hY == 0 {
		goto gG
	}
	hZ = hY
	J = 1
	ae = b3
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = hZ & 255
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[161]))))
	if ot&70 != 0 {
		goto gI
	}
	if base.B2i32(du != 40)|base.B2i32(ae <= 0) == 0 {
		goto gJ
	}
	if du != 58 {
		b6 = J
		fM = ae
		goto aW
	}
	k2 = J + 1
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(k2)))))
	if ov != 58 {
		b6 = J
		fM = ae
		goto aW
	}
	k3 = k2
	fK = ae
gK:
	fL = k3 + 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fL)))))
	if h1 != 0 {
		hZ = h1
		J = fL
		ae = fK
		goto gH
	}
	b6 = fL
	fM = fK
aW:
	if fM != 0 {
		ag = b6
		goto M
	}
	k4 = b6
gL:
	b9 = k4
	goto W
f2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dt = k + 1
	kZ = b3
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = kZ + 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if 246 <= uint32((os-58)&255) {
		dt = dt + 1
		kZ = k0
		goto gM
	}
	ag = k0
	goto M
gN:
	ds = k + 1
	fI = 1
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hX == 0 {
		b9 = fI
		goto W
	}
	kY = fI + 1
	if hX != 93 {
		ds = ds + 1
		fI = kY
		goto gO
	}
	fS = kY
	goto ak
aS:
	hV = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if hW != 48 {
		goto al
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oo|32 != 120 {
		goto al
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op)+uint32(_consts[161]))))
	if oq&8 == 0 {
		goto al
	}
	dq = k + 3
	fH = 3
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[161]))))
	if or&8 == 0 {
		goto gQ
	}
gR:
	dq = dq + 1
	fH = fH + 1
	goto gP
gm:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((on-58)&255) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto f
gS:
	hT = hN
	fF = 1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hT == aJ {
		goto gU
	}
	kX = fF
gV:
	fG = kX + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fG)))))
	if hU != 0 {
		hT = hU
		fF = fG
		goto gT
	}
	b9 = fG
	goto W
gl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto f
gk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto f
gj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto f
f6:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ol != 124 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	goto p
gb:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ok != 61 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
f9:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oj - 61 {
	case 0:
		goto gY
	case 1:
		goto gZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto f
f8:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oi - 60 {
	case 0:
		goto g0
	case 1:
		goto g1
	case 2:
		goto g2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto f
ga:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oh == 61 {
		goto g3
	}
	kW = 1
g4:
	s = kW
	goto l
gi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto f
gc:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if of != 42 {
		goto aU
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if hQ == 0 {
		goto aU
	}
	bp = k + 3
	hR = hQ
	b4 = 3
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR == 42 {
		goto g6
	}
g7:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hS == 0 {
		kV = b4
		goto aX
	}
	bp = bp + 1
	hR = hS
	b4 = b4 + 1
	goto g5
gh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto f
gg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto f
gf:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
ge:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto f
gd:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto f
f7:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	hP = oc - 45
	if hP != 0 {
		goto g8
	}
	dp = k + 2
	fE = 2
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	switch od {
	case 0, 10:
		goto ha
	default:
	}
	dp = dp + 1
	fE = fE + 1
	goto g9
f3:
	do = k + 1
	kS = b3
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = kS + 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hO = 1
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(oa)+uint32(_consts[161]))))
	if ob&hO != 0 {
		do = do + hO
		kS = kT
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	ah = kT
	goto B
f4:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if hN != 0 {
		goto gS
	}
	b9 = 1
	goto W
f5:
	if aJ != 93 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = 1
	goto l
hc:
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto f
hd:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oe == 62 {
		goto he
	}
	kU = 2
hf:
	s = kU
	goto l
g8:
	if hP == 17 {
		goto hd
	}
	goto hc
ha:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ah = fE
	goto B
he:
	kU = 3
	goto hf
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	ah = kV
	goto B
hg:
	kV = b4 + 1
	goto aX
g6:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if og == 47 {
		goto hg
	}
	goto g7
g3:
	kW = 2
	goto g4
g0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	goto p
g2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto p
g1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	goto p
gZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	goto p
gY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	goto p
gX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto f
gW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto f
hh:
	if aJ == 39 {
		goto hi
	}
	fS = b5
	goto ak
gU:
	b5 = fF + 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(b5)))))
	if om != aJ {
		goto hh
	}
	kX = b5
	goto gV
hi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	ah = b5
	goto B
gQ:
	if dr != 95 {
		aO = dr
		L = fH
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto gR
gG:
	k4 = 1
	goto gL
gI:
	k3 = J
	fK = ae + 1
	goto gK
gJ:
	dv = k + base.I32_wrap_i64(J) + 1
	fJ = J + 1
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if bq == 0 {
		goto hk
	}
	k1 = fJ + 1
	if bq != 41 {
		goto hl
	}
hm:
	if bq == 41 {
		ag = k1
		goto M
	}
hk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fJ
	goto l
hl:
	h0 = 1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[161]))))
	if ou&h0 == 0 {
		dv = dv + h0
		fJ = k1
		goto hj
	}
	goto hm
gE:
	K = z + 1
	goto A
aY:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = oG
	goto aV
gF:
	h5 = h4
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = h5 & 255
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[167]))))
	if z != ro {
		goto X
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[168]))))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[169]))))
	if h3&223 != oB {
		goto X
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[170]))))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oC != oD&223 {
		goto X
	}
	if z < 3 {
		goto aY
	}
	dy = k + 2
	dz = dx + 12230130
	k6 = z - 2
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oE != oF&223 {
		goto X
	}
	h6 = 1
	k7 = k6 - 1
	if base.B2i32(k7 == 0) == 0 {
		dy = dy + h6
		dz = dz + h6
		k6 = k7
		goto ho
	}
	goto aY
X:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[171]))))
	if h7 != 0 {
		h5 = h7
		goto hn
	}
	goto aV
gy:
	k9 = 1
	if b7&k9 == 0 {
		la = b7
		lb = k9
		goto gC
	}
	goto gz
gB:
	dB = dB + 1
	fN = fN + 1
	goto gA
aZ:
	if aN|32 != 101 {
		aO = aN
		L = af
		goto N
	}
	ij = k + ih
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+1))))
	if uint32((ik-58)&255) <= 245 {
		goto hp
	}
hq:
	if ii == 156 {
		goto hr
	}
hs:
	dK = base.I32_wrap_i64(af) + k + 2
	fR = af + 2
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if uint32((dL-58)&255) <= 245 {
		goto hu
	}
hv:
	dK = dK + 1
	fR = fR + 1
	goto ht
a0:
	aM = id
	dF = aL
	dH = 154
	fP = b8
	dE = aM
	ie = dF
	dG = dH
	fO = fP
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == 0 {
		goto hw
	}
	dI = base.I32_wrap_i64(fO)
	le = fO
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = dI + 1
	fQ = le + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+(k+1)))))
	if 245 < uint32((dJ-58)&255) {
		dI = ig
		le = fQ
		goto hx
	}
	if dJ != 95 {
		ih = ig
		aN = dJ
		ii = ie
		af = fQ
		goto aZ
	}
	aM = 0
	dH = 183
	fP = fQ
	dE = aM
	dG = dH
	fO = fP
	goto a1
hy:
	id = 1
	goto a0
gu:
	if aK == 95 {
		ib = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = ib
		ic = ib
		goto gv
	}
	if aK != 46 {
		ih = bs
		aN = aK
		ii = aL
		af = b8
		goto aZ
	}
	if aL != 156 {
		goto hy
	}
	id = 0
	goto a0
hw:
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	aM = 1
	dF = dG
	dE = aM
	ie = dF
	goto a1
hp:
	switch ik - 43 {
	case 0, 2:
	default:
		aO = aN
		L = af
		goto N
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(ij+2))))
	if uint32((oO-58)&255) < 246 {
		aO = aN
		L = af
		goto N
	}
	goto hq
hr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto hs
hu:
	if dL == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto hv
	}
	aO = dL
	L = fR
	goto N
gr:
	il = 22
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = il
	dO = il
	bt = bo - 1
	goto aT
gq:
	dO = 22
	bt = bo + 1
	goto aT
bW:
	if bu != 186 {
		bi = dP
		goto au
	}
	goto aJ
q:
	t = 2
	goto h
C:
	t = al
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	al = f7
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	al = cg
	goto C
O:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[161]))))
	if py&70 == 0 {
		ak = P
		goto G
	}
	ee = base.I32_wrap_i64(P) + l + 1
	lE = P
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	lF = lE + 1
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz)+uint32(_consts[161]))))
	if pA&70 != 0 {
		ee = ee + 1
		lE = lF
		goto hz
	}
	ak = lF
	goto G
an:
	bz = ip
	aQ = iz
	aR = iy
	cf = ca
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aQ-58)&255) <= 245 {
		goto hB
	}
	iP = aR
hC:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(bz+(l+1)))))
	bz = bz + 1
	aQ = pw
	aR = iP
	cf = cf + 1
	goto hA
u:
	d5 = l + base.I32_wrap_i64(O)
	lB = O - 1
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = lB + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+uint32(_consts[161]))))
	if pv&70 != 0 {
		d5 = d5 + 1
		lB = lC
		goto hD
	}
	f7 = lC
	goto am
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto b
cm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = 0
	goto h
cn:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ps != 187 {
		O = ba
		goto u
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pt != 191 {
		O = ba
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = 3
	goto h
bY:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pq != 39 {
		O = ba
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iL = l + 1
	lx = 1
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = lx + 1
	d2 = iL + 1
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[161]))))
	if pr&8 != 0 {
		iL = d2
		lx = ce
		goto hE
	}
	if iM == 39 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	d3 = d2
	f2 = ce
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	iN = 0
	if base.B2i32(d4 == iN)|base.B2i32(d4 == 39) == iN {
		goto hI
	}
	lz = f2
	lA = base.I64_extend_i32_u(base.B2i32(d4 != 0))
hJ:
	t = lA + lz
	goto h
bZ:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[164]))))
	if 2 < uint32(pg) {
		O = ba
		goto u
	}
	dY = l + 2
	lu = 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = lu + 1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[164]))))
	if uint32(ph) < 3 {
		dY = dY + 1
		lu = A
		goto hK
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[161]))))
	if pi&70 != 0 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(pj)+uint32(_consts[162]))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rq = int64(*(*uint8)(unsafe.Add(a, uint32(iG)+uint32(_consts[162]))))
	rr = base.I64_rem_s(rp*3^rq<<2^A, int64(127))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rr))+uint32(_consts[165]))))
	if iH != 0 {
		goto hM
	}
a3:
	t = A
	goto h
b0:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iB == 0 {
		goto hN
	}
	iC = iB
	N = 1
	ai = ca
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = iC & 255
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[161]))))
	if pc&70 != 0 {
		goto hP
	}
	if base.B2i32(dW != 40)|base.B2i32(ai <= 0) == 0 {
		goto hQ
	}
	if dW != 58 {
		cd = N
		f1 = ai
		goto a4
	}
	lr = N + 1
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lr)))))
	if pe != 58 {
		cd = N
		f1 = ai
		goto a4
	}
	ls = lr
	fZ = ai
hR:
	f0 = ls + 1
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(f0)))))
	if iE != 0 {
		iC = iE
		N = f0
		ai = fZ
		goto hO
	}
	cd = f0
	f1 = fZ
a4:
	if f1 != 0 {
		ak = cd
		goto G
	}
	lt = cd
hS:
	cg = lt
	goto Y
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	dV = l + 1
	lo = ca
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = lo + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if 246 <= uint32((pb-58)&255) {
		dV = dV + 1
		lo = lp
		goto hT
	}
	ak = lp
	goto G
hU:
	dU = l + 1
	fX = 1
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if iA == 0 {
		cg = fX
		goto Y
	}
	ln = fX + 1
	if iA != 93 {
		dU = dU + 1
		fX = ln
		goto hV
	}
	f7 = ln
	goto am
aw:
	iy = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iy
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iz != 48 {
		goto an
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o7|32 != 120 {
		goto an
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(o8)+uint32(_consts[161]))))
	if o9&8 == 0 {
		goto an
	}
	dS = l + 3
	fW = 3
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[161]))))
	if pa&8 == 0 {
		goto hX
	}
hY:
	dS = dS + 1
	fW = fW + 1
	goto hW
cl:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((o6-58)&255) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto b
hZ:
	iw = iq
	fU = 1
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iw == aP {
		goto h1
	}
	lm = fU
h2:
	fV = lm + 1
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fV)))))
	if ix != 0 {
		iw = ix
		fU = fV
		goto h0
	}
	cg = fV
	goto Y
ck:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto b
b5:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o4 != 124 {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	goto q
ca:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o3 != 61 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
b8:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch o2 - 61 {
	case 0:
		goto h5
	case 1:
		goto h6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto b
b7:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch o1 - 60 {
	case 0:
		goto h7
	case 1:
		goto h8
	case 2:
		goto h9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if o0 == 61 {
		goto ia
	}
	ll = 1
ib:
	t = ll
	goto h
ch:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto b
cb:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if oY != 42 {
		goto a2
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if it == 0 {
		goto a2
	}
	bw = l + 3
	iu = it
	cb = 3
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iu == 42 {
		goto id
	}
ie:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if iv == 0 {
		lk = cb
		goto a5
	}
	bw = bw + 1
	iu = iv
	cb = cb + 1
	goto ic
cg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto b
b6:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	is = oV - 45
	if is != 0 {
		goto ig
	}
	dR = l + 2
	fT = 2
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	switch oW {
	case 0, 10:
		goto ii
	default:
	}
	dR = dR + 1
	fT = fT + 1
	goto ih
b2:
	dQ = l + 1
	lh = ca
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = lh + 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	ir = 1
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(oT)+uint32(_consts[161]))))
	if oU&ir != 0 {
		dQ = dQ + ir
		lh = li
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	al = li
	goto C
b3:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iq != 0 {
		goto hZ
	}
	cg = 1
	goto Y
b4:
	if aP != 93 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = 1
	goto h
ik:
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto b
il:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if oX == 62 {
		goto im
	}
	lj = 2
in:
	t = lj
	goto h
ig:
	if is == 17 {
		goto il
	}
	goto ik
ii:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	al = fT
	goto C
im:
	lj = 3
	goto in
a5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	al = lk
	goto C
io:
	lk = cb + 1
	goto a5
id:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if oZ == 47 {
		goto io
	}
	goto ie
ia:
	ll = 2
	goto ib
h7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	goto q
h9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto q
h8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	goto q
h6:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	goto q
h5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	goto q
h4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto b
h3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto b
ip:
	if aP == 39 {
		goto iq
	}
	f7 = cc
	goto am
h1:
	cc = fU + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(cc)))))
	if o5 != aP {
		goto ip
	}
	lm = cc
	goto h2
iq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	al = cc
	goto C
hX:
	if dT != 95 {
		aU = dT
		P = fW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto hY
hN:
	lt = 1
	goto hS
hP:
	ls = N
	fZ = ai + 1
	goto hR
hQ:
	dX = l + base.I32_wrap_i64(N) + 1
	fY = N + 1
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if bx == 0 {
		goto is
	}
	lq = fY + 1
	if bx != 41 {
		goto it
	}
iu:
	if bx == 41 {
		ak = lq
		goto G
	}
is:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fY
	goto h
it:
	iD = 1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[161]))))
	if pd&iD == 0 {
		dX = dX + iD
		fY = lq
		goto ir
	}
	goto iu
hL:
	O = A + 1
	goto u
a6:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = pp
	goto a3
hM:
	iI = iH
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = iI & 255
	rs = int64(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[167]))))
	if A != rs {
		goto Z
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[168]))))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[169]))))
	if iG&223 != pk {
		goto Z
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[170]))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pl != pm&223 {
		goto Z
	}
	if A < 3 {
		goto a6
	}
	d0 = l + 2
	d1 = dZ + 12230130
	lv = A - 2
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if pn != po&223 {
		goto Z
	}
	iJ = 1
	lw = lv - 1
	if base.B2i32(lw == 0) == 0 {
		d0 = d0 + iJ
		d1 = d1 + iJ
		lv = lw
		goto iw
	}
	goto a6
Z:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[171]))))
	if iK != 0 {
		iI = iK
		goto iv
	}
	goto a3
hF:
	ly = 1
	if ce&ly == 0 {
		lz = ce
		lA = ly
		goto hJ
	}
	goto hG
hI:
	d3 = d3 + 1
	f2 = f2 + 1
	goto hH
a7:
	if aT|32 != 101 {
		aU = aT
		P = aj
		goto O
	}
	iV = l + iT
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+1))))
	if uint32((iW-58)&255) <= 245 {
		goto ix
	}
iy:
	if iU == 156 {
		goto iz
	}
iA:
	ec = base.I32_wrap_i64(aj) + l + 2
	f6 = aj + 2
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if uint32((ed-58)&255) <= 245 {
		goto iC
	}
iD:
	ec = ec + 1
	f6 = f6 + 1
	goto iB
a8:
	aS = iQ
	d7 = aR
	d9 = 154
	f4 = cf
	d6 = aS
	iR = d7
	d8 = d9
	f3 = f4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d6 == 0 {
		goto iE
	}
	ea = base.I32_wrap_i64(f3)
	lD = f3
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = ea + 1
	f5 = lD + 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+(l+1)))))
	if 245 < uint32((eb-58)&255) {
		ea = iS
		lD = f5
		goto iF
	}
	if eb != 95 {
		iT = iS
		aT = eb
		iU = iR
		aj = f5
		goto a7
	}
	aS = 0
	d9 = 183
	f4 = f5
	d6 = aS
	d8 = d9
	f3 = f4
	goto a9
iG:
	iQ = 1
	goto a8
hB:
	if aQ == 95 {
		iO = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iO
		iP = iO
		goto hC
	}
	if aQ != 46 {
		iT = bz
		aT = aQ
		iU = aR
		aj = cf
		goto a7
	}
	if aR != 156 {
		goto iG
	}
	iQ = 0
	goto a8
iE:
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	aS = 1
	d7 = d8
	d6 = aS
	iR = d7
	goto a9
ix:
	switch iW - 43 {
	case 0, 2:
	default:
		aU = aT
		P = aj
		goto O
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(iV+2))))
	if uint32((px-58)&255) < 246 {
		aU = aT
		P = aj
		goto O
	}
	goto iy
iz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto iA
iC:
	if ed == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto iD
	}
	aU = ed
	P = f6
	goto O
r:
	u = 2
	goto i
D:
	u = ap
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	ap = gm
	goto D
aa:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	ap = cn
	goto D
P:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[161]))))
	if qi&70 == 0 {
		ao = S
		goto H
	}
	eF = base.I32_wrap_i64(S) + n + 1
	l6 = S
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	l7 = l6 + 1
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[161]))))
	if qk&70 != 0 {
		eF = eF + 1
		l6 = l7
		goto iH
	}
	ao = l7
	goto H
ap:
	bD = 0
	aW = i8
	aX = i7
	cm = ch
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aW-58)&255) <= 245 {
		goto iJ
	}
	jo = aX
iK:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bD+(n+1)))))
	bD = bD + 1
	aW = qg
	aX = jo
	cm = cm + 1
	goto iI
v:
	ew = n + base.I32_wrap_i64(R)
	l3 = R - 1
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = l3 + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[161]))))
	if qf&70 != 0 {
		ew = ew + 1
		l3 = l4
		goto iL
	}
	gm = l4
	goto ao
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto c
cN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = 0
	goto i
cO:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qc != 187 {
		R = bb
		goto v
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qd != 191 {
		R = bb
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = 3
	goto i
cp:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qa != 39 {
		R = bb
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jk = n + 1
	lW = 1
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = lW + 1
	et = jk + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[161]))))
	if qb&8 != 0 {
		jk = et
		lW = cl
		goto iM
	}
	if jl == 39 {
		goto iN
	}
iO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eu = et
	gh = cl
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	jm = 0
	if base.B2i32(ev == jm)|base.B2i32(ev == 39) == jm {
		goto iQ
	}
	lY = gh
	lZ = base.I64_extend_i32_u(base.B2i32(ev != 0))
iR:
	u = lZ + lY
	goto i
cq:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ)+uint32(_consts[164]))))
	if 2 < uint32(p0) {
		R = bb
		goto v
	}
	ep = n + 2
	lT = 1
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = lT + 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[164]))))
	if uint32(p1) < 3 {
		ep = ep + 1
		lT = B
		goto iS
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[161]))))
	if p2&70 != 0 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(p3)+uint32(_consts[162]))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ru = int64(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[162]))))
	rv = base.I64_rem_s(rt*3^ru<<2^B, int64(127))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rv))+uint32(_consts[165]))))
	if jg != 0 {
		goto iU
	}
bb:
	u = B
	goto i
cr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ja == 0 {
		goto iV
	}
	jb = ja
	Q = 1
	am = ch
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = jb & 255
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[161]))))
	if pW&70 != 0 {
		goto iX
	}
	if base.B2i32(en != 40)|base.B2i32(am <= 0) == 0 {
		goto iY
	}
	if en != 58 {
		ck = Q
		gg = am
		goto bc
	}
	lQ = Q + 1
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(lQ)))))
	if pY != 58 {
		ck = Q
		gg = am
		goto bc
	}
	lR = lQ
	ge = am
iZ:
	gf = lR + 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gf)))))
	if jd != 0 {
		jb = jd
		Q = gf
		am = ge
		goto iW
	}
	ck = gf
	gg = ge
bc:
	if gg != 0 {
		ao = ck
		goto H
	}
	lS = ck
i0:
	cn = lS
	goto aa
cs:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	em = n + 1
	lN = ch
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = lN + 1
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if 246 <= uint32((pV-58)&255) {
		em = em + 1
		lN = lO
		goto i1
	}
	ao = lO
	goto H
i2:
	el = n + 1
	gc = 1
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if i9 == 0 {
		cn = gc
		goto aa
	}
	lM = gc + 1
	if i9 != 93 {
		el = el + 1
		gc = lM
		goto i3
	}
	gm = lM
	goto ao
ax:
	i7 = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = i7
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i8 != 48 {
		goto ap
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pR|32 != 120 {
		goto ap
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+uint32(_consts[161]))))
	if pT&8 == 0 {
		goto ap
	}
	ej = n + 3
	gb = 3
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[161]))))
	if pU&8 == 0 {
		goto i5
	}
i6:
	ej = ej + 1
	gb = gb + 1
	goto i4
cM:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((pQ-58)&255) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto c
i7:
	i5 = iZ
	f9 = 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i5 == aV {
		goto i9
	}
	lL = f9
ja:
	ga = lL + 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ga)))))
	if i6 != 0 {
		i5 = i6
		f9 = ga
		goto i8
	}
	cn = ga
	goto aa
cL:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto c
cJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto c
cw:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pO != 124 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	goto r
cB:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pN != 61 {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
cz:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch pM - 61 {
	case 0:
		goto jd
	case 1:
		goto je
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto c
cy:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch pL - 60 {
	case 0:
		goto jf
	case 1:
		goto jg
	case 2:
		goto jh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto c
cA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pK == 61 {
		goto ji
	}
	lK = 1
jj:
	u = lK
	goto i
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto c
cC:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if pI != 42 {
		goto ba
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if i2 == 0 {
		goto ba
	}
	bA = n + 3
	i3 = i2
	ci = 3
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i3 == 42 {
		goto jl
	}
jm:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if i4 == 0 {
		lJ = ci
		goto bd
	}
	bA = bA + 1
	i3 = i4
	ci = ci + 1
	goto jk
cH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto c
cG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto c
cx:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	i1 = pF - 45
	if i1 != 0 {
		goto jn
	}
	ei = n + 2
	f8 = 2
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	switch pG {
	case 0, 10:
		goto jp
	default:
	}
	ei = ei + 1
	f8 = f8 + 1
	goto jo
ct:
	eh = n + 1
	lG = ch
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = lG + 1
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	i0 = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+uint32(_consts[161]))))
	if pE&i0 != 0 {
		eh = eh + i0
		lG = lH
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	ap = lH
	goto D
cu:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if iZ != 0 {
		goto i7
	}
	cn = 1
	goto aa
cv:
	if aV != 93 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = 1
	goto i
jr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto c
js:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if pH == 62 {
		goto jt
	}
	lI = 2
ju:
	u = lI
	goto i
jn:
	if i1 == 17 {
		goto js
	}
	goto jr
jp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	ap = f8
	goto D
jt:
	lI = 3
	goto ju
bd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	ap = lJ
	goto D
jv:
	lJ = ci + 1
	goto bd
jl:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if pJ == 47 {
		goto jv
	}
	goto jm
ji:
	lK = 2
	goto jj
jf:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	goto r
jh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto r
jg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	goto r
je:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	goto r
jd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	goto r
jc:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto c
jb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto c
jw:
	if aV == 39 {
		goto jx
	}
	gm = cj
	goto ao
i9:
	cj = f9 + 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(cj)))))
	if pP != aV {
		goto jw
	}
	lL = cj
	goto ja
jx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	ap = cj
	goto D
i5:
	if ek != 95 {
		a0 = ek
		S = gb
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto i6
iV:
	lS = 1
	goto i0
iX:
	lR = Q
	ge = am + 1
	goto iZ
iY:
	eo = n + base.I32_wrap_i64(Q) + 1
	gd = Q + 1
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if bB == 0 {
		goto jz
	}
	lP = gd + 1
	if bB != 41 {
		goto jA
	}
jB:
	if bB == 41 {
		ao = lP
		goto H
	}
jz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = gd
	goto i
jA:
	jc = 1
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[161]))))
	if pX&jc == 0 {
		eo = eo + jc
		gd = lP
		goto jy
	}
	goto jB
iT:
	R = B + 1
	goto v
be:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = p9
	goto bb
iU:
	jh = jg
jC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = jh & 255
	rw = int64(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[167]))))
	if B != rw {
		goto ab
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[168]))))
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[169]))))
	if jf&223 != p4 {
		goto ab
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[170]))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p5 != p6&223 {
		goto ab
	}
	if B < 3 {
		goto be
	}
	er = n + 2
	es = eq + 12230130
	lU = B - 2
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if p7 != p8&223 {
		goto ab
	}
	ji = 1
	lV = lU - 1
	if base.B2i32(lV == 0) == 0 {
		er = er + ji
		es = es + ji
		lU = lV
		goto jD
	}
	goto be
ab:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[171]))))
	if jj != 0 {
		jh = jj
		goto jC
	}
	goto bb
iN:
	lX = 1
	if cl&lX == 0 {
		lY = cl
		lZ = lX
		goto iR
	}
	goto iO
iQ:
	eu = eu + 1
	gh = gh + 1
	goto iP
bf:
	if aZ|32 != 101 {
		a0 = aZ
		S = an
		goto P
	}
	ju = n + js
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+1))))
	if uint32((jv-58)&255) <= 245 {
		goto jE
	}
jF:
	if jt == 156 {
		goto jG
	}
jH:
	eD = base.I32_wrap_i64(an) + n + 2
	gl = an + 2
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if uint32((eE-58)&255) <= 245 {
		goto jJ
	}
jK:
	eD = eD + 1
	gl = gl + 1
	goto jI
bg:
	aY = jp
	ey = aX
	eA = 154
	gj = cm
	ex = aY
	jq = ey
	ez = eA
	gi = gj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ex == 0 {
		goto jL
	}
	eB = base.I32_wrap_i64(gi)
	l5 = gi
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = eB + 1
	gk = l5 + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+(n+1)))))
	if 245 < uint32((eC-58)&255) {
		eB = jr
		l5 = gk
		goto jM
	}
	if eC != 95 {
		js = jr
		aZ = eC
		jt = jq
		an = gk
		goto bf
	}
	aY = 0
	eA = 183
	gj = gk
	ex = aY
	ez = eA
	gi = gj
	goto bh
jN:
	jp = 1
	goto bg
iJ:
	if aW == 95 {
		jn = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = jn
		jo = jn
		goto iK
	}
	if aW != 46 {
		js = bD
		aZ = aW
		jt = aX
		an = cm
		goto bf
	}
	if aX != 156 {
		goto jN
	}
	jp = 0
	goto bg
jL:
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	aY = 1
	ey = ez
	ex = aY
	jq = ey
	goto bh
jE:
	switch jv - 43 {
	case 0, 2:
	default:
		a0 = aZ
		S = an
		goto P
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(ju+2))))
	if uint32((qh-58)&255) < 246 {
		a0 = aZ
		S = an
		goto P
	}
	goto jF
jG:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto jH
jJ:
	if eE == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto jK
	}
	a0 = eE
	S = gl
	goto P
jO:
	bM = e8
	e9 = e7
	goto ay
s:
	v = 2
	goto j
E:
	v = at
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	at = gC
	goto E
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	at = cu
	goto E
Q:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[161]))))
	if q1&70 == 0 {
		as = V
		goto I
	}
	e6 = base.I32_wrap_i64(V) + o + 1
	mv = V
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	mw = mv + 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+uint32(_consts[161]))))
	if q3&70 != 0 {
		e6 = e6 + 1
		mv = mw
		goto jP
	}
	as = mw
	goto I
ar:
	bJ = 0
	a2 = jF
	a3 = jE
	ct = co
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a2-58)&255) <= 245 {
		goto jR
	}
	jV = a3
jS:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+(o+1)))))
	bJ = bJ + 1
	a2 = qZ
	a3 = jV
	ct = ct + 1
	goto jQ
w:
	eX = o + base.I32_wrap_i64(U)
	ms = U - 1
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = ms + 1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[161]))))
	if qY&70 != 0 {
		eX = eX + 1
		ms = mt
		goto jT
	}
	gC = mt
	goto aq
bi:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto d
de:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = 0
	goto j
df:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qV != 187 {
		U = bc
		goto w
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if qW != 191 {
		U = bc
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	v = 3
	goto j
cQ:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qT != 39 {
		U = bc
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	jR = o + 1
	mo = 1
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = mo + 1
	eU = jR + 1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[161]))))
	if qU&8 != 0 {
		jR = eU
		mo = cs
		goto jU
	}
	if jS == 39 {
		goto jV
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	eV = eU
	gx = cs
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	jT = 0
	if base.B2i32(eW == jT)|base.B2i32(eW == 39) == jT {
		goto jY
	}
	mq = gx
	mr = base.I64_extend_i32_u(base.B2i32(eW != 0))
jZ:
	v = mr + mq
	goto j
cR:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[164]))))
	if 2 < uint32(qJ) {
		U = bc
		goto w
	}
	eQ = o + 2
	ml = 1
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = ml + 1
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[164]))))
	if uint32(qK) < 3 {
		eQ = eQ + 1
		ml = C
		goto j0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[161]))))
	if qL&70 != 0 {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(C)-1))))
	rx = int64(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[162]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ry = int64(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[162]))))
	rz = base.I64_rem_s(rx*3^ry<<2^C, int64(127))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rz))+uint32(_consts[165]))))
	if jN != 0 {
		goto j2
	}
bj:
	v = C
	goto j
cS:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jH == 0 {
		goto j3
	}
	jI = jH
	T = 1
	aq = co
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = jI & 255
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[161]))))
	if qF&70 != 0 {
		goto j5
	}
	if base.B2i32(eO != 40)|base.B2i32(aq <= 0) == 0 {
		goto j6
	}
	if eO != 58 {
		cr = T
		gw = aq
		goto bk
	}
	mi = T + 1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(mi)))))
	if qH != 58 {
		cr = T
		gw = aq
		goto bk
	}
	mj = mi
	gu = aq
j7:
	gv = mj + 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gv)))))
	if jK != 0 {
		jI = jK
		T = gv
		aq = gu
		goto j4
	}
	cr = gv
	gw = gu
bk:
	if gw != 0 {
		as = cr
		goto I
	}
	mk = cr
j8:
	cu = mk
	goto ac
cT:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	eN = o + 1
	mf = co
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = mf + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if 246 <= uint32((qE-58)&255) {
		eN = eN + 1
		mf = mg
		goto j9
	}
	as = mg
	goto I
ka:
	eM = o + 1
	gs = 1
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if jG == 0 {
		cu = gs
		goto ac
	}
	me = gs + 1
	if jG != 93 {
		eM = eM + 1
		gs = me
		goto kb
	}
	gC = me
	goto aq
az:
	jE = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = jE
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jF != 48 {
		goto ar
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qA|32 != 120 {
		goto ar
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+uint32(_consts[161]))))
	if qC&8 == 0 {
		goto ar
	}
	eK = o + 3
	gr = 3
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[161]))))
	if qD&8 == 0 {
		goto kd
	}
ke:
	eK = eK + 1
	gr = gr + 1
	goto kc
dd:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((qz-58)&255) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto d
kf:
	jC = jw
	gp = 1
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jC == a1 {
		goto kh
	}
	md = gp
ki:
	gq = md + 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(gq)))))
	if jD != 0 {
		jC = jD
		gp = gq
		goto kg
	}
	cu = gq
	goto ac
dc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto d
db:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto d
da:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto d
cX:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qx != 124 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	goto s
c2:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qw != 61 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
c0:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qv - 61 {
	case 0:
		goto kl
	case 1:
		goto km
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto d
cZ:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch qu - 60 {
	case 0:
		goto kn
	case 1:
		goto ko
	case 2:
		goto kp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto d
c1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qt == 61 {
		goto kq
	}
	mc = 1
kr:
	v = mc
	goto j
c9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto d
c3:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qr != 42 {
		goto bi
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if jz == 0 {
		goto bi
	}
	bG = o + 3
	jA = jz
	cp = 3
ks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jA == 42 {
		goto kt
	}
ku:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if jB == 0 {
		mb = cp
		goto bl
	}
	bG = bG + 1
	jA = jB
	cp = cp + 1
	goto ks
c8:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto d
c7:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto d
c6:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto d
cY:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	jy = qo - 45
	if jy != 0 {
		goto kv
	}
	eJ = o + 2
	gn = 2
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	switch qp {
	case 0, 10:
		goto kx
	default:
	}
	eJ = eJ + 1
	gn = gn + 1
	goto kw
cU:
	eI = o + 1
	l8 = co
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = l8 + 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	jx = 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[161]))))
	if qn&jx != 0 {
		eI = eI + jx
		l8 = l9
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	at = l9
	goto E
cV:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jw != 0 {
		goto kf
	}
	cu = 1
	goto ac
cW:
	if a1 != 93 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	v = 1
	goto j
kz:
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto d
kA:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if qq == 62 {
		goto kB
	}
	ma = 2
kC:
	v = ma
	goto j
kv:
	if jy == 17 {
		goto kA
	}
	goto kz
kx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	at = gn
	goto E
kB:
	ma = 3
	goto kC
bl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	at = mb
	goto E
kD:
	mb = cp + 1
	goto bl
kt:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if qs == 47 {
		goto kD
	}
	goto ku
kq:
	mc = 2
	goto kr
kn:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	goto s
kp:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto s
ko:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	goto s
km:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	goto s
kl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	goto s
kk:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto d
kj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto d
kE:
	if a1 == 39 {
		goto kF
	}
	gC = cq
	goto aq
kh:
	cq = gp + 1
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(cq)))))
	if qy != a1 {
		goto kE
	}
	md = cq
	goto ki
kF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	at = cq
	goto E
kd:
	if eL != 95 {
		a6 = eL
		V = gr
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto ke
j3:
	mk = 1
	goto j8
j5:
	mj = T
	gu = aq + 1
	goto j7
j6:
	eP = o + base.I32_wrap_i64(T) + 1
	gt = T + 1
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if bH == 0 {
		goto kH
	}
	mh = gt + 1
	if bH != 41 {
		goto kI
	}
kJ:
	if bH == 41 {
		as = mh
		goto I
	}
kH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	v = gt
	goto j
kI:
	jJ = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[161]))))
	if qG&jJ == 0 {
		eP = eP + jJ
		gt = mh
		goto kG
	}
	goto kJ
j1:
	U = C + 1
	goto w
bm:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[166]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = qS
	goto bj
j2:
	jO = jN
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = jO & 255
	rA = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[167]))))
	if C != rA {
		goto ad
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[168]))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[169]))))
	if jM&223 != qN {
		goto ad
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[170]))))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if qO != qP&223 {
		goto ad
	}
	if C < 3 {
		goto bm
	}
	eS = o + 2
	eT = eR + 12230130
	mm = C - 2
kL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if qQ != qR&223 {
		goto ad
	}
	jP = 1
	mn = mm - 1
	if base.B2i32(mn == 0) == 0 {
		eS = eS + jP
		eT = eT + jP
		mm = mn
		goto kL
	}
	goto bm
ad:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[171]))))
	if jQ != 0 {
		jO = jQ
		goto kK
	}
	goto bj
jV:
	mp = 1
	if cs&mp == 0 {
		mq = cs
		mr = mp
		goto jZ
	}
	goto jW
jY:
	eV = eV + 1
	gx = gx + 1
	goto jX
bn:
	if a5|32 != 101 {
		a6 = a5
		V = ar
		goto Q
	}
	j1 = o + jZ
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j1+1))))
	if uint32((j2-58)&255) <= 245 {
		goto kM
	}
kN:
	if j0 == 156 {
		goto kO
	}
kP:
	e4 = base.I32_wrap_i64(ar) + o + 2
	gB = ar + 2
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if uint32((e5-58)&255) <= 245 {
		goto kR
	}
kS:
	e4 = e4 + 1
	gB = gB + 1
	goto kQ
bo:
	a4 = jW
	eZ = a3
	e1 = 154
	gz = ct
	eY = a4
	jX = eZ
	e0 = e1
	gy = gz
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		goto kT
	}
	e2 = base.I32_wrap_i64(gy)
	mu = gy
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = e2 + 1
	gA = mu + 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+(o+1)))))
	if 245 < uint32((e3-58)&255) {
		e2 = jY
		mu = gA
		goto kU
	}
	if e3 != 95 {
		jZ = jY
		a5 = e3
		j0 = jX
		ar = gA
		goto bn
	}
	a4 = 0
	e1 = 183
	gz = gA
	eY = a4
	e0 = e1
	gy = gz
	goto bp
kV:
	jW = 1
	goto bo
jR:
	if a2 == 95 {
		jU = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = jU
		jV = jU
		goto jS
	}
	if a2 != 46 {
		jZ = bJ
		a5 = a2
		j0 = a3
		ar = ct
		goto bn
	}
	if a3 != 156 {
		goto kV
	}
	jW = 0
	goto bo
kT:
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	a4 = 1
	eZ = e0
	eY = a4
	jX = eZ
	goto bp
kM:
	switch j2 - 43 {
	case 0, 2:
	default:
		a6 = a5
		V = ar
		goto Q
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(j1+2))))
	if uint32((q0-58)&255) < 246 {
		a6 = a5
		V = ar
		goto Q
	}
	goto kN
kO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto kP
kR:
	if e5 == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto kS
	}
	a6 = e5
	V = gB
	goto Q
af:
	if 0 < bL {
		eH = e7
		bF = bL
		goto cP
	}
	goto jO
dh:
	j3 = 22
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j3
	e8 = j3
	bL = bF - 1
	goto af
dg:
	e8 = 22
	bL = bF + 1
	goto af
eQ:
	m.StepsLeft = b - 1
	Fn16298(m, bO, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto R
	}
	goto m
	goto m
}
func Fn17425(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn710(m, z, 8788376, c+48)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if H != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if I&128 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[174]))
	n = 0
	m.StepsLeft = b - 1
	K = Fn528(m, J, n, 8623054, n)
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
	E = *(*int32)(unsafe.Add(a, _consts[172]))
	l = 0
	m.StepsLeft = b - 1
	F = Fn528(m, E, l, 8455263, l)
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
	O = *(*int32)(unsafe.Add(a, _consts[175]))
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
	R = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	S = Fn720(m, c+152, R, 1, g, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, g)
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
	Y = *(*int32)(unsafe.Add(a, _consts[177]))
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
	ab = Fn4540(m)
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
	i = Fn3057(m, w)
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
	aq = Fn17360(m, d)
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
	Fn4682(m, c+152)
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
	au = Fn3155(m, i, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	az = Fn528(m, ay, 0, 8646865, c+32)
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
	Fn4682(m, c+152)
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
	Fn4682(m, v)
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
	al = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	am = Fn528(m, al, 0, 8677309, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4682(m, u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
e:
	m.StepsLeft = b - 1
	aB = Fn15773(m, h, 11141, c+112)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+152)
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
	aR = Fn3155(m, aQ, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn4682(m, c+136)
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
	aI = Fn17527(m, aH, c+188)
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
	aK = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aL = Fn528(m, aK, 0, 8515931, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn4966(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4682(m, c+136)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = b - 1
	Fn4682(m, c+136)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17443(m *base.Module, l0 int32, l1 int32) {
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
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
	P = Fn705(m, O, 8596199, c+112)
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
	aE = Fn710(m, aD, 8799523, c+96)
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
	aH = Fn17360(m, d)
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
	aK = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aL = Fn528(m, aK, 0, 8646865, c+80)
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
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	i = 0
	m.StepsLeft = b - 1
	E = Fn528(m, D, i, 8455263, i)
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
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	l = 0
	m.StepsLeft = b - 1
	I = Fn528(m, H, l, 8399041, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[174]))
	if j&64 != 0 {
		goto k
	}
	n = 8640956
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
	n = 8640602
	goto l
j:
	m.StepsLeft = b - 1
	e = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8733054, c+48)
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
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	q = Fn86(m, W, 8596055, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[174]))
	v = 0
	m.StepsLeft = b - 1
	aB = Fn528(m, aA, v, 8595322, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn18598(m, e)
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
	ac = Fn17360(m, d)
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
	ag = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	ah = Fn528(m, ag, 0, 8646865, c+32)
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
	f = Fn3180(m, q, s)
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
	aq = Fn17528(m, ap, f, 0, c+140)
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
	Fn4966(m, f)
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
	am = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	an = Fn528(m, am, 0, 8940491, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	av = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aw = Fn528(m, av, 0, 8515931, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4966(m, ay)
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
	aO = Fn17528(m, y, aN, 0, c+140)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aR = Fn528(m, aQ, 0, 8515931, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4966(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn17539(m)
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
	cE = *(*int32)(unsafe.Add(a, _consts[179]))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if cE|bq&1 == 0 {
		goto d
	}
	if l6 != 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, _consts[181]))
	cH = *(*int32)(unsafe.Add(a, _consts[182]))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[183]))
	cK = *(*int32)(unsafe.Add(a, _consts[184]))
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
	cB = Fn4536(m, 13710980, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if cC != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	cD = Fn4536(m, 13711208, l0, aE)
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
	br = Fn4536(m, 13710932, l0, l1)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		B = l1
		C = br
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if cF != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	bs = Fn4536(m, 13711252, l0, l1)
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
	db = Fn17540(m, l0, da, ck, l4, l5)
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
	cm = Fn18577(m, c+1, cl)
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
	cj = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = cj
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c8 = Fn17540(m, l0, c7, cj, l4, l5)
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
func Fn18565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	aw = Fn6286(m, f, l0, l2)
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
	Fn18564(m, D, l1, l2, C, l6)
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
	az = Fn6286(m, V, f, l2)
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
	aB = Fn6286(m, V-ay, f, l2)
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
	aE = Fn6286(m, h, l0, l2)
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
	aH = Fn6286(m, ad, h, l2)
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
	aJ = Fn6286(m, ad-aG, h, l2)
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
func Fn18566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn18564(m, i, l2, l3, d, a+16)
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
	Fn18565(m, F, l2, l3, a+8, r, 0, a+16)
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
	Fn18565(m, s-aC, l2, l3, am, k-u, u, H)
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
	Fn18565(m, s, l2, l3, am, I, J, H)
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
	Fn18564(m, i, l2, l3, d, a+16)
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
	Fn18565(m, i, l2, l3, a+8, d, 0, Z)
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
