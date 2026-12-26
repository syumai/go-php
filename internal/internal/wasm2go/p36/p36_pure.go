package p36

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p30"
	"math"
	"unsafe"
)

func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4508(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, g)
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
	t = Fn4978(m, s)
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
	Fn4930(m, t)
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
	ag = Fn4539(m, g, G, i)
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
	at = Fn4767(m, h, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	j = Fn10596(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4978(m, j&-8+24)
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
	aB = Fn10583(m, p+16, c+16, U)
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
	aJ = Fn4537(m, g, d, e+16)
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
	Fn4930(m, d)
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
	Fn4930(m, c)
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
	aw = Fn4485(m, c)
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
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	d = h
	goto c
G:
	m.StepsLeft = b - 1
	aG = Fn4394(m, l0, d, 0)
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
	Z = Fn4542(m, g, d)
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
	Fn10608(m, d)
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
func Fn310(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, i, af, c, ag, C, j, d, ah, f, ai, D, r, aj, E int32
	var F, ak, al, am, an, e, g, s, k, l, G, H, I, ao, ap, J int32
	var K, t, u, L, N, O, P, aq, ar, v, as, Q, R, S, n, T int32
	var U, at, au, w, av, o, x, V, W, X, aw, ax, h, Y, Z, y int32
	var p, z, ay, az, aA, A, B, aa, aB, aC, aD, ab, aE, aF, ac, ad int32
	var aG int32
	_, _, _ = ag, aj, ak
	q = l2
	ae = l3
	i = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = base.B2i32(l1 < i)
	if l1 < i {
		goto d
	}
	C = 2
e:
	if l1 < i {
		goto f
	}
	j = l1
g:
	m.StepsLeft = b - 1
	d = Fn306(m, l0, C, j, c+12, c+11, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 9999 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if am == 1 {
		goto i
	}
	e = l4
j:
	if 0 <= f {
		goto k
	}
	if 4294967292 < uint32(f) {
		goto l
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I - f
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J == 0 {
		goto n
	}
	K = 2
	t = e + K
	u = d + K
	L = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	N = 1
	O = t + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		t = O
		u = u + N
		L = P
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = O
	Y = aq
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ae)
	if Y&1 != 0 {
		goto q
	}
	Z = 43
r:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 10 <= y {
		goto s
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aE)
	aF = y + 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aF)
a:
	ac = d - 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(1) << (uint(ad) % 32)
	m.StepsLeft = b - 1
	Fn295(m, ac)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG == d {
		goto t
	}
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
d:
	C = i
	goto e
f:
	j = 17
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ai != 0 {
		goto v
	}
	D = 8762000
w:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(r == 73)
	if r == 73 {
		goto x
	}
	E = 8762000
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if r == 73 {
		goto z
	}
	F = 8634535
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	ak = Fn10564(m, l4, j+1, 8454672, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
v:
	D = 8686459
	goto w
x:
	E = D
	goto y
z:
	F = 8640224
	goto A
i:
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(an)
	e = l4 + 1
	goto j
n:
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	h = e + 3
	Y = int32(uint32(f) >> 31)
	goto p
B:
	if l == 0 {
		X = g
		goto c
	}
	if k == d {
		goto C
	}
	w = g
D:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + 1
	x = d + av
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		X = o
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	W = 1
	o = o + W
	x = x + W
	goto E
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	ar = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	v = e + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(as)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + R
	S = v + R
	if Q < -1 {
		v = S
		goto F
	}
	n = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + n
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if U != 0 {
		goto H
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	goto a
I:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f - 1
	goto m
k:
	if uint32(j) < uint32(f) {
		goto I
	}
	g = e
	s = f
	k = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == 0 {
		goto B
	}
	if l != 0 {
		goto K
	}
	G = 48
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	H = 1
	g = g + H
	s = s - H
	k = k + base.B2i32(l != 0)
	goto J
K:
	G = l
	goto L
H:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	n = n + 1
	goto G
c:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aw)
	goto a
C:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	w = g + 1
	goto D
q:
	Z = 45
	goto r
s:
	p = h + 2
	z = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 10 <= uint32(z) {
		goto N
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = p
	B = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto a
	}
	aa = 10
	aB = base.I32_rem_s(B, aa)
	aC = aB + 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = base.I32_div_s(aD, aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	A = A - 1
	B = ab
	goto O
N:
	ay = base.I32_div_u_s(z, int32(10))
	p = p + 1
	z = ay
	goto M
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto u
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var a5, a6, c, a7, d, e, S, T, U, f, V, W, g, h, X, Y int32
	var Z, i, aa, ab, a8, j, k, ac, ad, ae, l, af, ag, n, o, ah int32
	var ai, aj, p, ak, al, q, r, am, an, ao, s, ap, aq, t, u, ar int32
	var as, at, v, au, av, w, x, aw, ax, ay, y, az, aA, z, A, aB int32
	var aC, aD, B, aE, aF, C, D, aG, aH, aI, E, aJ, aK, F, G, aL int32
	var aM, aN, H, aO, aP, I, J, aQ, aR, aS, K, aT, aU, L, N, aV int32
	var aW, aX, O, aY, aZ, P, Q, a0, a1, a2, R, a3, a4, a9 int32
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if a5 != 95 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if a6 != 95 {
		goto a
	}
	c = l2 + 16
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch a7 - 5 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = a9 | 1073741824
	m.StepsLeft = a
	return
i:
	P = c
	Q = 8532467
	a0 = 13
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if a1 == a2 {
		goto k
	}
	a4 = a1 - a2
l:
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+236)) = l1
	goto a
m:
	I = c
	J = 8482391
	aQ = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aR == aS {
		goto o
	}
	aU = aR - aS
p:
	if aU == 0 {
		goto q
	}
	L = c
	N = 8532509
	aV = 11
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aW == aX {
		goto s
	}
	aZ = aW - aX
t:
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+232)) = l1
	m.StepsLeft = a
	return
u:
	F = c
	G = 8524836
	aL = 10
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aM == aN {
		goto w
	}
	aP = aM - aN
x:
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+224)) = l1
	m.StepsLeft = a
	return
h:
	C = c
	D = 8605505
	aG = 12
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aH == aI {
		goto z
	}
	aK = aH - aI
A:
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = l1
	m.StepsLeft = a
	return
B:
	w = c
	x = 8421979
	aw = 7
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ax == ay {
		goto D
	}
	aA = ax - ay
E:
	if aA == 0 {
		goto F
	}
	z = c
	A = 8421802
	aB = 7
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aC == aD {
		goto H
	}
	aF = aC - aD
I:
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = l1
	goto b
d:
	t = c
	u = 8510486
	ar = 6
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if as == at {
		goto K
	}
	av = as - at
L:
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = l1
	m.StepsLeft = a
	return
c:
	n = c
	o = 8423604
	ah = 5
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ai == aj {
		goto N
	}
	al = ai - aj
O:
	if al == 0 {
		goto P
	}
	q = c
	r = 8422674
	am = 5
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if an == ao {
		goto R
	}
	aq = an - ao
S:
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l1
	goto b
f:
	j = c
	k = 8424028
	ac = 10
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == ae {
		goto U
	}
	ag = ad - ae
V:
	if ag != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = l1
	m.StepsLeft = a
	return
g:
	g = c
	h = 8424016
	X = 11
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == Z {
		goto X
	}
	ab = Y - Z
Y:
	if ab != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = l1
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = a8 | 2097152
	m.StepsLeft = a
	return
e:
	d = c
	e = 8550133
	S = 7
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if T == U {
		goto aa
	}
	W = T - U
ab:
	if W != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	m.StepsLeft = a
	return
aa:
	f = 1
	V = S - f
	if V != 0 {
		d = d + f
		e = e + f
		S = V
		goto Z
	}
	W = 0
	goto ab
X:
	i = 1
	aa = X - i
	if aa != 0 {
		g = g + i
		h = h + i
		X = aa
		goto W
	}
	ab = 0
	goto Y
U:
	l = 1
	af = ac - l
	if af != 0 {
		j = j + l
		k = k + l
		ac = af
		goto T
	}
	ag = 0
	goto V
N:
	p = 1
	ak = ah - p
	if ak != 0 {
		n = n + p
		o = o + p
		ah = ak
		goto M
	}
	al = 0
	goto O
P:
	*(*int32)(unsafe.Add(b, uint32(l0)+200)) = l1
	goto b
R:
	s = 1
	ap = am - s
	if ap != 0 {
		q = q + s
		r = r + s
		am = ap
		goto Q
	}
	aq = 0
	goto S
K:
	v = 1
	au = ar - v
	if au != 0 {
		t = t + v
		u = u + v
		ar = au
		goto J
	}
	av = 0
	goto L
D:
	y = 1
	az = aw - y
	if az != 0 {
		w = w + y
		x = x + y
		aw = az
		goto C
	}
	aA = 0
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = l1
	goto b
H:
	B = 1
	aE = aB - B
	if aE != 0 {
		z = z + B
		A = A + B
		aB = aE
		goto G
	}
	aF = 0
	goto I
z:
	E = 1
	aJ = aG - E
	if aJ != 0 {
		C = C + E
		D = D + E
		aG = aJ
		goto y
	}
	aK = 0
	goto A
w:
	H = 1
	aO = aL - H
	if aO != 0 {
		F = F + H
		G = G + H
		aL = aO
		goto v
	}
	aP = 0
	goto x
o:
	K = 1
	aT = aQ - K
	if aT != 0 {
		I = I + K
		J = J + K
		aQ = aT
		goto n
	}
	aU = 0
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = l1
	goto b
s:
	O = 1
	aY = aV - O
	if aY != 0 {
		L = L + O
		N = N + O
		aV = aY
		goto r
	}
	aZ = 0
	goto t
k:
	R = 1
	a3 = a0 - R
	if a3 != 0 {
		P = P + R
		Q = Q + R
		a0 = a3
		goto j
	}
	a4 = 0
	goto l
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Q, d, q, e, R, S, T, r, s, t, c, U, V, k, W int32
	var g, X, Y, l, u, Z, v, aa, w, ab, ac, ad, ae, af, x, ag int32
	var n, y, ah, ai, z, aj, ak, al, A, am, an, ao, ap, aq, ar, as int32
	var B, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, f, aE, h int32
	var D, E, aF, o, aG, aH, F, aI, G, aJ, p int32
	var H, I, J, K, L, N, O, P, aK, aL, aM, aN, aO, aP, aQ, i int64
	var aR, aS int64
	_, _ = ac, aH
	j = 0
	Q = m.G0
	d = Q - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = q - 8
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == j {
		goto h
	}
	r = d + 44
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s != 0 {
		goto i
	}
	t = 9192484
j:
	m.StepsLeft = b - 1
	c = Fn1033(m, l1, l2, r, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1125(m, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto e
	}
	if l3 != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(n)+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if y != 0 {
		goto l
	}
	z = 32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_extend8_s(z)
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8460148, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	p = 0
f:
	m.G0 = d + 48
	m.StepsLeft = b
	return p
h:
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn1133(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		p = j
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	t = s
	goto j
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 72
	base.MemoryCopy(m, al+A, c+A, int32(104))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(am)+196)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = 0
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	if H != -9999999 {
		goto n
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I != -9999999 {
		goto p
	}
q:
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if J != -9999999 {
		goto r
	}
s:
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K == -9999999 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = K
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if L != -9999999 {
		goto t
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = O
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = O
d:
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if P != -9999999 {
		goto u
	}
v:
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	if aK != 1970 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aL != 1 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aM != 1 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aN != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if aO != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aQ != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn955(m, az, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn970(m, aC, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = m.G0
	h = aE - 16
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(f)+176))
	D = *(*int32)(unsafe.Add(a, uint32(f)+68))
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch aF - 1 {
	case 0, 1:
		goto w
	case 2:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn952(m, f, i)
	a = m.M
	b = m.StepsLeft
g:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = E
	m.G0 = h + 16
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = G
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryFill(m, aJ+72, G, int32(104))
	p = 1
	goto f
k:
	m.StepsLeft = b - 1
	g = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l)+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = 32
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	if u != 0 {
		goto y
	}
	w = v
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = base.I32_extend8_s(w)
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ac = Fn527(m, ab, 0, 8460142, d+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
y:
	w = u
	goto z
l:
	z = y
	goto m
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = H
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = I
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = J
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = L
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if N == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = N
	goto d
u:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = P
	goto v
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.StepsLeft = b - 1
	aH = Fn949(m, i, aG, h+12, o, o)
	a = m.M
	b = m.StepsLeft
	aR = *(*int64)(unsafe.Add(a, uint32(f)+176))
	aS = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = b - 1
	Fn952(m, f, aR+aS)
	a = m.M
	b = m.StepsLeft
	goto g
w:
	m.StepsLeft = b - 1
	Fn952(m, f, base.I64_extend_i32_s(D*3600)+(i+base.I64_extend_i32_s(E)))
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10345(m, L, 2, 8489525, L)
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
	Fn1133(m, aw)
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
	Fn1133(m, az)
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
	d = Fn975(m, y)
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
	Fn970(m, d, 0)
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
	Fn952(m, d, w)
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
	Fn973(m, bf)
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
	h = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 16
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aF = Fn527(m, aE, 0, 8489519, q)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	c = Fn975(m, y)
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
	Fn970(m, c, 0)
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
	Fn952(m, c, u)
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
	f = Fn978(m, e)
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
	Fn952(m, c, p)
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
	Fn968(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn970(m, c, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn977(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
ad:
	m.StepsLeft = b - 1
	Fn968(m, c)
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
	aT = Fn949(m, u, aS, i+12, z, z)
	a = m.M
	b = m.StepsLeft
	bh = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, bh+bi)
	a = m.M
	b = m.StepsLeft
	goto d
G:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(O*3600)+(u+base.I64_extend_i32_s(P)))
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
	Fn970(m, c, 0)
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
	Fn952(m, c, o)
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
	aY = Fn949(m, o, aX, j+12, A, A)
	a = m.M
	b = m.StepsLeft
	bo = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bp = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, bo+bp)
	a = m.M
	b = m.StepsLeft
	goto f
ae:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(R*3600)+(o+base.I64_extend_i32_s(S)))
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
	a3 = Fn949(m, p, a2, l+12, B, B)
	a = m.M
	b = m.StepsLeft
	bC = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bD = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, bC+bD)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(U*3600)+(p+base.I64_extend_i32_s(V)))
	a = m.M
	b = m.StepsLeft
	goto e
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn956(m, c, a7)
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
	be = Fn949(m, w, bd, n+12, C, C)
	a = m.M
	b = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn952(m, d, bG+bH)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	Fn952(m, d, base.I64_extend_i32_s(X*3600)+(w+base.I64_extend_i32_s(Y)))
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn1505(m *base.Module, l0 int32, l1 int32) {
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
	T = Fn689(m, y, S)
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
	Fn672(m, af, ae, 0, ac, ad)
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
	Fn1497(m, U, ag, q)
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
	be = *(*int32)(unsafe.Add(b, _consts[4]))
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
	Fn671(m, R, R)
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
	a1 = Fn696(m, z, c+12, V)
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
	a5 = Fn696(m, A, c+8, W)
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
	Fn679(m, 2, 8691735, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8691735, 0)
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
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(w-aB*d)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(bn)
	i = ay + aA
	if uint32(d) <= uint32(w) {
		w = aB
		ay = i
		az = F
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn4978(m, i&-8+24)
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
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[5]))))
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
	h = Fn4978(m, g&-8+24)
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
	Fn4474(m, 8603964, f)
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
	bl = *(*int32)(unsafe.Add(b, _consts[4]))
	aC = bl
	goto B
z:
	base.MemoryCopy(m, j+16, F, i)
	goto A
r:
	aD = 6
	goto s
}
func Fn1568(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn689(m, y, L)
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
	P = Fn689(m, z, O)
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
	Fn672(m, S, U, 0, V, T)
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
	n = Fn4978(m, i&-8+24)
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
	Fn1567(m, Y, aa, j)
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
	Fn671(m, K, 2)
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
	aJ = *(*int32)(unsafe.Add(b, _consts[4]))
	o = aJ
	goto c
t:
	base.MemoryCopy(m, ap, e, i)
	goto u
v:
	aq = 6
	goto w
}
func Fn1583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, u, X, p, Y, Z, v, w, aa, c, q, x, y, z, ab int32
	var A, B, C, D, E, F, G, ac, H, I, d, J, ad, K, ae, af int32
	var ag, ah, r, L, N, ai, h, aj, O, P, s, ak, Q, i, j, k int32
	var al, am, f, R, S, an, ao, l, e, ap, aq, T, g, U, ar, V int32
	var as, n, at, au, av, W int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto i
	}
	p = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, p, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto e
	}
	A = p
	B = v
	C = 4
k:
	D = 9
	E = C
	F = A
	G = B
l:
	m.StepsLeft = b - 1
	Fn672(m, D, G, 0, E, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if L == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	O = L + aj
	P = O + 16
	if uint32(P) <= uint32(h) {
		goto n
	}
	s = r + 16
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Q = s + ak
	i = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(i) {
		goto p
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[9]))) = uint8(W)
	i = i + W
	goto o
c:
	r = c
	goto f
g:
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto b
	}
	if J&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, _consts[7])) = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[8])) = ah
	r = I
	goto f
t:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto c
	}
	I = H
	goto g
i:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		D = u
		E = o
		F = o
		G = o
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	if t == 1 {
		goto c
	}
	q = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto t
	}
	if x == 1 {
		goto c
	}
	y = 2
	m.StepsLeft = b - 1
	z = Fn689(m, q, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		I = z
		goto g
	}
	A = q
	B = y
	C = 5
	goto k
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	c = Z
	goto e
q:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	goto s
m:
	N = 0
	m.StepsLeft = b - 1
	Fn10345(m, N, 2, 8489660, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
p:
	j = h
	k = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[9]))))
	if am == 0 {
		goto v
	}
	if k != O-h+15 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	if U&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
y:
	n = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(n) {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[9]))) = uint8(au)
	n = n + 1
	goto z
v:
	f = 17
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = j + f
	S = R - 16
	if uint32(S) < uint32(P) {
		goto B
	}
C:
	l = f - 16
	m.StepsLeft = b - 1
	e = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if l != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(aq)
	*(*int32)(unsafe.Add(a, _consts[7])) = R - 15
	goto y
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[9]))))
	if ao == 0 {
		f = f + 1
		goto A
	}
	goto C
D:
	base.MemoryCopy(m, e+16, k+h, l)
	goto E
w:
	T = 1
	j = j + T
	k = k + T
	goto u
x:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aI = Fn702(m, J, 1)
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
	Fn677(m, 1, 4, J)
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
	Fn4647(m, bp)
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
	aK = Fn702(m, c, 2)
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
	Fn677(m, 2, 4, c)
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
	aL = Fn694(m, l3, 3)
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
	Fn677(m, 3, 2, l3)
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
	H = Fn4978(m, G&-8+24)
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
	F = Fn4978(m, x&-8+24)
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
	Fn4647(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1642(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn689(m, p, B)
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
	Fn672(m, E, D, 0, G, F)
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
	i = Fn4978(m, l&-8+24)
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
	Fn671(m, z, z)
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
	al = Fn10580(m, h+12, 0, 16)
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
	ao = Fn10580(m, P, Q, 8)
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
func Fn1665(m *base.Module, l0 int32, l1 int32) {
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
	aT = Fn689(m, aj, aS)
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
	aV = Fn689(m, al, aU)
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
	bW = Fn696(m, an, d+12, aW)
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
	Fn672(m, bL, bK, 0, bJ, bI)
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
	Fn671(m, 2, 4)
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
	b0 = Fn696(m, ao, d+8, aZ)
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
	Fn684(m, 2)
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
	Fn679(m, 3, 8691262, 0)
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
	Fn679(m, 4, 8691262, 0)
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
func Fn1875(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, W, b, q, z, X, A, r, B, Y, Z, s, C, aa, ab, t int32
	var D, E, ac, u, ad, F, G, ae, af, ag, j, k, l, n, o, ah int32
	var ai, H, aj, ak, al, am, an, I, ao, h, v, ap, aq, J, K, p int32
	var d, w, ar, as, at, x, f, L, N, au, O, av, P, Q, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, R, aG, aH, aI, aJ, g, aK, aL int32
	var i, S, y, aM, T, aN, U, V int32
	_ = az
	e = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	base.MemoryFill(m, b+24, e, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	if uint32(q-4) <= 4294967292 {
		goto i
	}
	r = l0 + 48
	B = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto j
	}
	if q == 1 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 1 {
		goto k
	}
	C = l0 - -64
	m.StepsLeft = c - 1
	aa = Fn707(m, C, b+24, b+4, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t != 0 {
		goto l
	}
	D = 13
m:
	if t != 0 {
		goto n
	}
	E = 9
o:
	j = 2
	k = D
	l = C
	n = E
	o = t
e:
	m.StepsLeft = c - 1
	Fn672(m, n, j, o, k, l)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return
g:
	if 3 <= uint32(H) {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if al == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	am = Fn4505(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		h = e
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if ao == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
h:
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	J = 0
	K = J
	p = J
	d = aq
	w = ap
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ar&4 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = at
	f = as
	L = p
	N = d + 24
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au == 0 {
		goto b
	}
	if I != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	aE = Fn4685(m, d)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	aI = Fn4550(m, R, x, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aK == 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(aL != 10)|base.B2i32(S != 1) == 0 {
		goto z
	}
	U = S
	V = i
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
b:
	K = f
	p = L
	d = N
	w = w - 1
	goto s
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = ai
	goto g
i:
	z = 1
	m.StepsLeft = c - 1
	Fn671(m, z, 3)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		A = 0
		j = A
		k = A
		l = e
		n = z
		o = e
		goto e
	}
a:
	m.StepsLeft = c
	return
j:
	j = 1
	k = 6
	l = r
	n = B
	o = e
	goto e
f:
	m.StepsLeft = c - 1
	Fn708(m, b+4)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q != 3 {
		goto d
	}
	u = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto B
	}
	G = 3
	m.StepsLeft = c - 1
	ae = Fn696(m, u, b+76, G)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = G
	k = 0
	l = u
	n = B
	o = ag
	goto e
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	goto f
l:
	D = 0
	goto m
n:
	E = 11
	goto o
B:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	H = F
	goto g
p:
	m.StepsLeft = c - 1
	Fn679(m, 3, 8638029, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	h = b + 112
	goto h
t:
	x = p
	f = K
	L = p + 1
	N = d + 16
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	m.StepsLeft = c - 1
	az = Fn3203(m, b+24, b+4)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if aB != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aC = Fn1876(m, b+80)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto w
	}
	goto b
C:
	if f == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		goto G
	}
	P = 262
H:
	Q = P
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	if O == 2 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	Q = 4
	goto I
G:
	P = 6
	goto H
x:
	m.StepsLeft = c - 1
	aG = Fn4539(m, R, f, d)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = aG
	goto y
z:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if T&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	U = aN
	V = y
	goto A
}
func Fn1888(m *base.Module, l0 int32) {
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
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn4977(m, j, 4080)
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
	ax = 12711972
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	J = ay - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = J
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	goto m
p:
	m.StepsLeft = b - 1
	Fn4930(m, l0)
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
	Fn4977(m, g, 4088)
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
	Fn4630(m, as)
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
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aL = Fn10583(m, l+16, e+16, T)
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
	aN = 12711956
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aO + 1
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3205(m, W, X, aP, c, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Y = 0
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = base.B2i32(aR == Y) | base.B2i32(aS != Y)
	if Z != 0 {
		goto H
	}
I:
	aU = 12711956
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aV - 1
	m.StepsLeft = b - 1
	Fn4647(m, c)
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
	aG = Fn4485(m, e)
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
	a4 = 12711956
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = 1
	*(*int32)(unsafe.Add(a, _consts[11])) = a5 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+236))
	E = 0
	m.StepsLeft = b - 1
	Fn3205(m, a6, ah, ai, E, ag, c, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = a8 | a9
	if aj != 0 {
		goto O
	}
P:
	F = 0
	bb = 12711956
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bc - 1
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
	Fn4647(m, c)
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
	Fn4646(m, f)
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
	Fn4563(m, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn4975(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var r, s, t, u, ag, v, e, w, ah, x, y, ai, z, A, aj, B int32
	var ak, C, al, D, am, E, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var F, G, ax, f, H, g, j, k, l, h, n, o, p, b, q, I int32
	var J, K, L, ay, N, O, P, Q, az, i, aA, R, aB, aC, aD, S int32
	var aE, aF, aG, aH, T, U, d, V, aI, W, X, aJ, Y, Z, aK, aa int32
	var ab, aL, ac, aM, ad, aN, ae, aO, af, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX int32
	_ = aw
	r = l4 >> 31
	s = 255
	t = 2
	u = l1 & s << (uint(t) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	v = 6
	e = 1020
	w = int32(uint32(l1)>>(uint(v)%32)) & e
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	x = 14
	y = int32(uint32(l1)>>(uint(x)%32)) & e
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	z = 22
	A = int32(uint32(l1)>>(uint(z)%32)) & e
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	B = l0 & s << (uint(t) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	C = int32(uint32(l0)>>(uint(v)%32)) & e
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	D = int32(uint32(l0)>>(uint(x)%32)) & e
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	E = int32(uint32(l0)>>(uint(z)%32)) & e
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	aw = base.B2i32(0 < l4)
	if 0 < l4 {
		F = 76
	} else {
		F = 204
	}
	if 0 < l4 {
		G = 12
	} else {
		G = 140
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	f = ao | (ap | (aq | (ar | (as | (at | (au | av))))))
	H = l5
	g = ag | (ah | (ai | (aj | (ak | (al | (am | an))))))
	j = l4 ^ r - r
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if j != 0 {
			l = f
			n = 0
			p = H
			q = g
			k = l
			h = n
			o = p
			b = q
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if h == 64 {
					break
				}
				I = 4032
				J = 16515072
				K = 258048
				L = int32(uint32(b)>>15)&63 | (int32(uint32(b)>>13)&I | (base.I32_rotl(b, int32(23))&J | int32(uint32(b)>>11)&K))
				ay = *(*int32)(unsafe.Add(a, uint32(h+(l5+G))))
				N = b<<1&62 | (b<<3&I | (b<<7&J | (b<<5&K | int32(uint32(b)>>31))))
				O = (L ^ N) & ax
				P = L ^ ay ^ O
				Q = 4095
				az = int32(*(*uint8)(unsafe.Add(a, uint32(P&Q)+uint32(_consts[32]))))
				i = 2
				aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(i)%32))+uint32(_consts[33])))
				R = 12
				aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32)))+uint32(_consts[34]))))
				aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(i)%32))+uint32(_consts[35])))
				aD = *(*int32)(unsafe.Add(a, uint32(h+(l5+F))))
				S = N ^ aD ^ O
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32)))+uint32(_consts[36]))))
				aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32))+uint32(_consts[37])))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(S&Q)+uint32(_consts[38]))))
				aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[39])))
				T = k ^ (aA | aC | aF | aH)
				l = b
				n = h + 4
				p = T
				q = T
				k = l
				h = n
				o = p
				b = q
				continue
				break
			}
			f = o
			H = o
			g = k
			j = j - 1
			continue
		}
		break
		break
	}
	U = 2
	d = 1020
	V = g << (uint(U) % 32) & d
	aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	W = 6
	X = int32(uint32(g)>>(uint(W)%32)) & d
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	Y = 14
	Z = int32(uint32(g)>>(uint(Y)%32)) & d
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42])))
	aa = 22
	ab = int32(uint32(g)>>(uint(aa)%32)) & d
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	ac = f << (uint(U) % 32) & d
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	ad = int32(uint32(f)>>(uint(W)%32)) & d
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	ae = int32(uint32(f)>>(uint(Y)%32)) & d
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	af = int32(uint32(f)>>(uint(aa)%32)) & d
	aP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI | (aJ | (aK | (aL | (aM | (aN | (aO | aP))))))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51])))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))
	m.StepsLeft = c
	return
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, h, A, g, ah, ai, d, aj, i, j, k, ak, al, am, c int32
	var an, l, n, o, B, C, D, ao, E, ap, F, p, G, H, I, J int32
	var K, L, q, N, aq, r, ar, e, as, at, s, t, u, O, P, Q int32
	var R, S, T, U, V, W, X, Y, au, av, v, Z, aa, ab, ac, f int32
	var w, x, aw, ax, ad, ay, az, aA, ae, aB int32
	var af, ag int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = y + z
	A = 2147483646
	if base.B2i32(uint32(A) < uint32(y))|base.B2i32(uint32(A) < uint32(z)) != 0 {
		goto a
	}
	g = h + 2
	if 1073741823 <= uint32(g) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(af)>>32) == 0) == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn10610(m, ah, base.I32_wrap_i64(af))
	a = m.M
	b = m.StepsLeft
	d = ai
h:
	if d == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	j = i
	k = i<<2 + d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	j = j - 1
	k = k - 4
	goto i
b:
	m.StepsLeft = b
	return -1
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = h - aa
	if uint32(ab) <= uint32(h) {
		goto j
	}
	ac = 0
k:
	f = aa << 2
	w = ac
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ax&64 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad+f)))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az+f)))
	m.StepsLeft = b - 1
	Fn10608(m, aA)
	a = m.M
	b = m.StepsLeft
d:
	f = f + 4
	w = w - 1
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[56])) = 48
	d = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak&64 != 0 {
		goto p
	}
q:
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = q + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if aq != 0 {
		q = N
		goto r
	}
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + ar
	m.StepsLeft = b - 1
	e = Fn10607(m, r)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto s
	}
	s = l0
	t = e
	u = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		Q = 1
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(O)
	P = 1
	if O != 0 {
		s = s + 2
		t = t + P
		u = u - P
		goto t
	}
	Q = 0
u:
	if Q != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 2
	*(*int32)(unsafe.Add(a, uint32(d+T<<(uint(U)%32)+R<<(uint(U)%32)))) = e
	V = T
	W = S
w:
	X = 2
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d+V<<(uint(X)%32)+W<<(uint(X)%32)))) = Y
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if au&32 == Y {
		v = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(av+g<<2) < 65537 {
		v = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	goto b
e:
	if v != 0 {
		goto x
	}
	Z = -1
y:
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(ag)>>32) == 0) == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	am = Fn10610(m, al, base.I32_wrap_i64(ag))
	a = m.M
	b = m.StepsLeft
	c = am
A:
	if c == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	n = l
	o = l<<2 + c - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	n = n - 1
	o = o - 4
	goto B
z:
	*(*int32)(unsafe.Add(a, _consts[56])) = 48
	c = 0
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = ao + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	F = 0
	if base.B2i32(ap&32 == F)|base.B2i32(uint32(E) < 65536) == F {
		goto D
	}
	m.StepsLeft = b - 1
	p = Fn10607(m, 144)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+G<<(uint(H)%32)+I<<(uint(H)%32)))) = p
	if p == 0 {
		goto E
	}
	base.MemoryCopy(m, p, l3, int32(144))
	J = G
	K = I
F:
	L = 2
	*(*int32)(unsafe.Add(a, uint32(c+J<<(uint(L)%32)+K<<(uint(L)%32)+4))) = 0
	goto q
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+B<<(uint(C)%32)+D<<(uint(C)%32)))) = 0
	J = B
	K = D
	goto F
D:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	goto b
E:
	v = 0
	goto e
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = at
	W = as
	goto w
v:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	Z = 0
	goto y
j:
	ac = ab
	goto k
m:
	m.StepsLeft = b - 1
	Fn10608(m, x)
	a = m.M
	b = m.StepsLeft
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ae
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn10608(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	goto b
n:
	aw = *(*int32)(unsafe.Add(a, uint32(x+f)))
	m.StepsLeft = b - 1
	Fn10608(m, aw)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, c, g, h, e, L, N, aw, O, ax, x, s, P, Q, ay, d int32
	var y, R, S, T, az, z, aA, U, A, B, C, t, V, u, f, D int32
	var W, X, Y, Z, aa, aB, i, E, j, v, k, ab, ac, l, ad, n int32
	var o, p, ae, q, aC, af, aD, F, ag, ah, ai, aj, ak, aE, aF, al int32
	var aG, G, am, aH, H, an, aI, I, aJ, r, J, aK, aL, ao, ap, aq int32
	var ar, aM, aN, w, as, aO, aP, K, at, au int32
	_ = aO
	if l3 != 0 {
		goto h
	}
	av = m.G0
	c = av - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[57]))) = c + 4096
	g = l0 + l1<<2
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[58]))) = c
	h = l0
	e = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(g) {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[58])))
	P = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[57])))
	Q = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	y = e - s
	R = l0 + y<<2
	S = base.B2i32(uint32(g) <= uint32(R))
	if S == Q {
		goto j
	}
	aq = s
	ar = y
k:
	m.StepsLeft = a - 1
	aM = Fn2566(m, aq, ar, l2, S)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	w = aM
d:
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if as == c {
		K = w
		goto e
	}
	m.StepsLeft = a - 1
	aO = Fn2325(m, as)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = w
e:
	m.G0 = d + 16
	at = K
l:
	m.G0 = c + 4112
	au = at
m:
	m.StepsLeft = a
	return au
h:
	au = l3
	goto m
i:
	L = *(*int32)(unsafe.Add(b, uint32(h)))
	N = h + 4
	if 127 < uint32(L) {
		h = N
		goto c
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[57])))
	if uint32(e) < uint32(aw) {
		x = e
		goto f
	}
	m.StepsLeft = a - 1
	O = Fn2552(m, c+4108, c+4104, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		x = O
		goto f
	}
	at = 2
	goto l
f:
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(L)
	h = N
	e = x + 1
	goto c
a:
	m.StepsLeft = a
	return 0
b:
	K = 2
	goto e
j:
	if uint32(s) < uint32(e) {
		goto n
	}
	U = e
o:
	A = Q
	B = U
	C = 128
	t = R
	V = 72
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(t) < uint32(g) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	aq = ap
	ar = B - ap
	goto k
n:
	if uint32(P) <= uint32(e) {
		goto r
	}
	z = e
s:
	aA = 45
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(aA)
	U = z + 1
	goto o
r:
	m.StepsLeft = a - 1
	T = Fn2552(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	z = T
	goto s
q:
	u = l0
	f = -1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(g) {
		goto u
	}
	Y = 13
	Z = f - C
	aa = (t-l0)>>2 + 1
	aB = base.I32_div_u_s(A^-1, aa)
	if uint32(aB) < uint32(Z) {
		w = Y
		goto d
	}
	i = l0
	E = B
	j = Z*aa + A
	v = t
	k = V
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(g) {
		goto v
	}
	ao = 1
	A = j + ao
	B = E
	C = f + ao
	t = v
	V = k
	goto p
u:
	D = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(D) < uint32(f) {
		goto w
	}
	W = f
x:
	if uint32(D) < uint32(C) {
		goto y
	}
	X = W
z:
	u = u + 4
	f = X
	goto t
w:
	W = D
	goto x
y:
	X = f
	goto z
v:
	ab = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ab) < uint32(f) {
		goto A
	}
	l = j
B:
	ad = i + 4
	if ab != f {
		i = ad
		j = l
		goto g
	}
	n = l
	o = E
	p = 36
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k+26) <= uint32(p) {
		goto D
	}
	ae = p + (0 - k)
E:
	if uint32(p) <= uint32(k) {
		goto F
	}
	q = ae
G:
	if uint32(q) <= uint32(n) {
		goto H
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(aF) <= uint32(o) {
		goto I
	}
	G = o
J:
	if uint32(n) < 26 {
		goto K
	}
	am = 0
L:
	aH = n + am + 22
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(aH)
	H = 1
	an = (v - l0) >> 2
	aI = base.I32_div_u_s(l, int32(700))
	if an == y {
		goto M
	}
	I = int32(uint32(l) >> (uint(H) % 32))
N:
	aJ = base.I32_div_u_s(I, an+H)
	r = I + aJ
	J = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 456 <= uint32(r) {
		goto P
	}
	aL = base.I32_div_u_s(r*36&65532, (r+38)&65535)
	i = ad
	E = G + H
	j = 0
	v = v + 4
	k = J + aL
	goto g
A:
	ac = j + 1
	if ac == 0 {
		w = Y
		goto d
	}
	l = ac
	goto B
D:
	ae = 26
	goto E
F:
	q = 1
	goto G
H:
	aC = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(aC) <= uint32(o) {
		goto Q
	}
	F = o
R:
	ag = n - q
	ah = 36 - q
	ai = base.I32_div_u_s(ag, ah)
	aj = q + (ag - ai*ah)
	if uint32(aj) < 26 {
		goto S
	}
	ak = 0
T:
	aE = aj + ak + 22
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(aE)
	n = ai
	o = F + 1
	p = p + 36
	goto C
Q:
	m.StepsLeft = a - 1
	af = Fn2552(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	F = af
	goto R
S:
	ak = 75
	goto T
I:
	m.StepsLeft = a - 1
	al = Fn2552(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	G = al
	goto J
K:
	am = 75
	goto L
M:
	I = aI
	goto N
P:
	aK = base.I32_div_u_s(r, int32(35))
	r = aK
	J = J + 36
	goto O
}
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[59]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[60]))) = c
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
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
	m.StepsLeft = a - 1
	aM = Fn2565(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn2325(m, at)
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
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[59])))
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
	X = Fn2554(m, c+16396, c+16392, c)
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
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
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
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[59])))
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
	al = Fn2554(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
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
	aZ = Fn2550(m, av)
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
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn2596(m, f, g)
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
	af = Fn2596(m, r, q)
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
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[61]))))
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
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[62]))))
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
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[62]))))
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
func Fn2739(m *base.Module, l0 int32, l1 int32) {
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
	U = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn672(m, u, w, t, x, v)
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
	d = Fn2284(m)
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
	aL = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	aM = Fn506(m, aL, 8551778, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn2250(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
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
	Fn671(m, I, H)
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
	f = *(*int32)(unsafe.Add(a, _consts[63]))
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
	aT = Fn2292(m, d, y, e)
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
	aV = Fn2293(m, d, z, e)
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
	aX = Fn2280(m, d, X)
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
	aZ = Fn2294(m, d, aa, e)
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
	a1 = Fn2295(m, d, A, e)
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
	a3 = Fn2296(m, d, ad, e)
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
	a5 = Fn2297(m, d, af, e)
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
	a7 = Fn2282(m, o, d, B, ai)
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
	a9 = Fn2226(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2250(m, d)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	aR = Fn506(m, aQ, 8404820, 0)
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
	be = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	bf = Fn718(m, l1, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = p
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 9406776
	goto H
}
func Fn2854(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn689(m, u, L)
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
	Fn672(m, l, k, 0, n, j)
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
	Fn2853(m, C, c+8, R, T, 0, D, S, aM)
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
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn671(m, I, 4)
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
	ar = Fn696(m, x, c+y, y)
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
	Q = Fn689(m, w, P)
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
	Fn10345(m, Y, 8192, 8598004, Y)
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
		X = 8510066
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
	aC = Fn667(m, A)
	a = m.M
	b = m.StepsLeft
	t = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn678(m, 1, 8498599, c)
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
	X = 8535465
	goto k
C:
	t = 8542427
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
	o = Fn4983(m, d, 1, e, 24)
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
	g = Fn4978(m, e&-8+24)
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
func Fn2879(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, y, X, z, Y, q, Z, aa, A, B, ab, C, D, E, F, ac int32
	var r, o, ad, G, ae, H, d, af, s, i, g, c, f, I, t, J int32
	var h, ag, ah, ai, u, e, K, aj, L, v, N, O, ak, al, P, Q int32
	var am, an, w, R, ao, j, ap, aq, k, ar, as, l, at, S, au, av int32
	var n, T, aw, ax, ay, U, V, x, az, W int32
	p = 0
	y = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != y {
		goto h
	}
	q = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto i
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn689(m, q, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto b
	}
	C = q
	D = 9
	E = A
	F = 4
j:
	m.StepsLeft = b - 1
	Fn672(m, D, E, 0, F, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if o == 0 {
		goto k
	}
	G = 3
	ae = base.I32_div_u_s(o*G, int32(66))
	H = ae + o + 1
	m.StepsLeft = b - 1
	d = Fn4981(m, G, H, 24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	i = o
	g = r + 16
	c = s
	f = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto l
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ao)
	j = c - s
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn4983(m, d, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as & -513
	x = k
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az&64 != 0 {
		goto n
	}
	W = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		C = p
		D = y
		E = p
		F = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	m.StepsLeft = b
	return
e:
	i = J
	g = t
	c = V
	f = U
	goto c
f:
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ay)
	U = T
	V = n + 3
	goto e
p:
	n = c
	T = O
	goto f
l:
	I = 1
	t = g + I
	J = i - I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(J == 0)|base.B2i32(h != 13) != 0 {
		goto q
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 10 {
		ah = 13
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ai)
		u = 2
		i = i - u
		g = g + u
		c = c + u
		f = 0
		goto c
	}
q:
	e = base.I32_extend8_s(h)
	K = 0
	if base.B2i32(h == 127)|base.B2i32(uint32(h) < 32)|base.B2i32(e == 127)|(base.B2i32(e == 61)|base.B2i32(e < K)) == K {
		goto r
	}
s:
	L = 224
	v = -77
	N = 255
	O = f + 3
	if base.B2i32(base.B2i32(e&240 == L)&base.B2i32(uint32(f-67) <= uint32(v))|(base.B2i32(uint32((e+11)&N) < 203)&base.B2i32(76 <= uint32(O))|base.B2i32(e&L == 192)&base.B2i32(uint32(f-70) <= uint32(v))) == 0)&(base.B2i32(uint32(v) < uint32(f+-64))|base.B2i32(4 < uint32((e+16)&N))) != 0 {
		goto p
	}
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ak)
	al = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	P = 3
	n = c + P
	T = P
	goto f
g:
	Q = f + 1
	if 76 <= uint32(Q) {
		goto t
	}
	w = c
	R = Q
u:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	U = R
	V = w + 1
	goto e
r:
	if e != 32 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj != 13 {
		goto g
	}
	goto s
t:
	am = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	an = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(an)
	w = c + 3
	R = 1
	goto u
d:
	m.StepsLeft = b - 1
	l = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	S = j + 1
	if S != 0 {
		goto v
	}
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto x
	}
y:
	x = l
	goto m
v:
	base.MemoryCopy(m, l+16, s, S)
	goto w
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av - 1
	goto y
n:
	W = 6
	goto o
}
func Fn3069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, c, k, y, ad, p, ae, z, A, af, B, q, C, ag, ah int32
	var D, E, F, ai, G, H, I, aj, d, J, K, r, L, l, t, N int32
	var ak, al, am, an, O, P, Q, u, ao, R, ap, aq, f, g, h, i int32
	var ar, S, as, T, at, n, o, v, U, au, av, aw, ax, V, W, ay int32
	var j, e, az, aA, aB, X, aC, aD, w, Y, Z, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, x, aM, aN, aa, aO, ab, aP, aQ, aR int32
	_, _, _ = aC, aG, aP
	s = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-6) <= 4294967290 {
		goto l
	}
	p = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B != 0 {
		q = B
		goto e
	}
	D = 0
n:
	E = 1
	if k == E {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai - 2 {
	case 0:
		goto p
	case 1:
		d = E
		goto f
	default:
	}
	G = 2
	H = l0 - -64
	m.StepsLeft = b - 1
	I = Fn693(m, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if I == 2 {
		goto q
	}
	d = base.B2i32(I != 0)
f:
	J = 3
	if uint32(k) < uint32(J) {
		goto r
	}
	K = l0 + 80
	r = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == r {
		goto s
	}
	if L != 1 {
		goto t
	}
	l = 0
u:
	if k == 3 {
		n = l
		o = d
		goto b
	}
	t = l0 + 96
	N = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == N {
		goto v
	}
	m.StepsLeft = b - 1
	am = Fn696(m, t, c+12, 4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	O = t
	P = N
	Q = r
w:
	f = 0
	g = O
	h = P
	i = Q
c:
	m.StepsLeft = b - 1
	Fn672(m, i, h, 0, f, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if v != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	if V != 0 {
		j = V
		goto i
	}
	m.StepsLeft = b - 1
	W = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = W
	j = W
i:
	m.StepsLeft = b - 1
	e = Fn3160(m, D+16, 8608286, U|8, 0, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB == 12485836 {
		goto z
	}
A:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto j
	}
	Y = 0
	if w <= Y {
		goto B
	}
	Z = Y
C:
	m.StepsLeft = b - 1
	aE = Fn3139(m, e, w, Z)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 0 <= aE {
		goto j
	}
	m.StepsLeft = b - 1
	aG = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8507789, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	v = n
	U = o
	goto h
k:
	if 0 <= T {
		v = l
		U = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn679(m, 5, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
D:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = as
	goto k
E:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	T = S
	goto k
g:
	if k != 5 {
		n = l
		o = d
		goto b
	}
	u = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ao - 1 {
	case 0:
		n = l
		o = d
		goto b
	default:
	case 3:
		goto E
	}
	R = 5
	m.StepsLeft = b - 1
	ap = Fn696(m, u, c+8, R)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto D
	}
	f = 1
	g = u
	h = R
	i = r
	goto c
l:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 5)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		O = s
		P = s
		Q = y
		goto w
	}
a:
	m.StepsLeft = b
	return
e:
	C = 16
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	ah = Fn10596(m, q+C)
	a = m.M
	b = m.StepsLeft
	if ag == ah {
		D = q
		goto n
	}
	f = C
	g = p
	h = 1
	i = 9
	goto c
m:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, p, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		q = A
		goto e
	}
	f = 16
	g = p
	h = z
	i = 9
	goto c
o:
	F = 0
	n = F
	o = F
	goto b
p:
	d = 0
	goto f
q:
	f = 2
	g = H
	h = G
	i = 9
	goto c
r:
	n = 0
	o = d
	goto b
s:
	l = K
	goto u
t:
	f = 15
	g = K
	h = J
	i = r
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	goto g
x:
	av = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	aw = Fn85(m, v, 8403716, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = aw
	goto i
y:
	m.StepsLeft = b - 1
	Fn3051(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
z:
	X = 0
	m.StepsLeft = b - 1
	aC = Fn3129(m, e, 2, X, X)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto A
j:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	x = Fn3145(m, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if x != 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	ab = 6
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	m.StepsLeft = b - 1
	aP = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, j)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
B:
	Z = 2
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aN&64 != 0 {
		goto H
	}
	aa = 262
I:
	ab = aa
	goto G
H:
	aa = 6
	goto I
}
func Fn3105(m *base.Module, l0 int32, l1 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn672(m, f, i, 0, g, h)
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
	ab = Fn3102(m, x, 5)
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
	Fn679(m, 2, 8604362, c)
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
	Fn679(m, 3, 8470330, 0)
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
	Fn679(m, 4, 8470330, 0)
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
	Fn671(m, C, 5)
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
	at = Fn696(m, o, c+12, L)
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
	O = Fn689(m, r, N)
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
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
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
	T = Fn689(m, v, S)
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
	R = Fn689(m, t, Q)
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
	Fn3050(m)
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
	B = Fn4978(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3135(m, d, B, aQ+1, c+8)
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
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, d)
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
	ah = Fn3106(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, d)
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
	af = Fn3135(m, d, ae, ae, c+8)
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
	Fn3053(m, d)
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
	aY = Fn3107(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(b, _consts[70]))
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
	aL = 12485824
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
	j = 12712460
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
	A = 8665106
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
	a8 = *(*int32)(unsafe.Add(b, _consts[70]))
	if a8 == 0 {
		goto B
	}
	if f != 0 {
		d = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[14]))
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
	bd = Fn10583(m, x+16, s+16, aH)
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
	Fn3057(m, 12485824, aK, l2, 2, 1, 15, 8490812, aK)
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
	bh = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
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
	Fn10345(m, 0, 2, 8678328, c+32)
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
	ag = Fn4501(m, j, l0, e)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	u = Fn4988(m, l0, e)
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
	ah = Fn4501(m, j, u, e)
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
	Fn10345(m, D, 2, 8648413, c+48)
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
	Fn4930(m, u)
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
	al = 8555876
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
	aY = Fn10497(m, L)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	a0 = Fn10497(m, aZ)
	b = m.M
	a = m.StepsLeft
	as = aY - a0
U:
	if as != 0 {
		goto F
	}
	at = 8680763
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
	a3 = Fn10497(m, S)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	m.StepsLeft = a - 1
	a5 = Fn10497(m, a4)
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
	Fn3057(m, 12485824, aB, l2, 2, 1, 44, 8460833, c)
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
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[72]))))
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
	aW = Fn10497(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn10497(m, I)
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
	a1 = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn10497(m, P)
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
	d = 12485824
	goto a
f:
	X = 0
	goto D
E:
	be = *(*int32)(unsafe.Add(b, uint32(X)))
	d = be
	goto a
G:
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	if (bi|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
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
	Fn10345(m, 0, 2, 8678464, c+16)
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
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, k, Q, l, R, S, c, d, h, T, q, U, r, V, W, s int32
	var i, X, t, Y, u, Z, aa, v, w, ab, x, ac, y, f, ad, ae int32
	var z, af, A, B, ag, C, ah, ai, D, E, g, aj, F, n, ak, G int32
	var al, H, am, an, I, ao, ap, aq, J, j, ar, as, at, au, av, o int32
	var aw, K, ax, L, ay, az, aA, p, aB, N, aC, O, aD, aE, aF, e int32
	var aG int32
	_ = at
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 6 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = w & ab & 512
	if w&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 1 {
		goto e
	}
	if uint32(-25-i) < uint32(h) {
		goto k
	}
	y = i + h
	m.StepsLeft = b - 1
	f = Fn4983(m, d, 1, y, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = ae & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = af + 1
	if A != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z | x
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		e = l1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		j = c
		goto c
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
k:
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8492072, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	at = Fn4694(m, l0+as, l, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aF
	goto a
c:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = l1
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + T
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		goto n
	}
	r = 262
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		e = l1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		j = d
		goto c
	}
	e = l1
	goto a
n:
	r = 6
	goto o
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + X
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y&64 != 0 {
		goto p
	}
	u = 262
q:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		e = l1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		j = c
		goto c
	}
	e = l1
	goto a
p:
	u = 6
	goto q
e:
	E = i + h
	m.StepsLeft = b - 1
	g = Fn4978(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	F = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = ak + 1
	if G != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + al
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&64 != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		e = l1
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = l1
		goto a
	}
	j = c
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	B = 16
	base.MemoryCopy(m, f+h+B, c+B, A)
	goto m
r:
	base.MemoryCopy(m, F, d+16, n)
	goto s
t:
	base.MemoryCopy(m, n+F, c+16, G)
	goto u
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3460(m)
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
	Fn4646(m, aQ)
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
	ao = Fn4533(m, k)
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
	Fn3270(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 12715888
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
	Fn4565(m, e)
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
	Fn3458(m, f, 0, p, l1, l0)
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
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn3270(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 12715888
	goto f
o:
	m.StepsLeft = b - 1
	Fn3469(m)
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
	Y = Fn3267(m, C)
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
	g = Fn4505(m)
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
	Fn3252(m)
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
	Fn4565(m, g)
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
	h = Fn4551(m, aA, K)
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
	Fn3260(m)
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
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, x, y, z, c, q, h, O, A, B, P, C int32
	var Q, R, S, D, T, U, V, W, E, X, Y, Z, aa, ab, i, ac int32
	var ad, ae, af, ag, F, ah, ai, d, j, aj, G, ak, al, am, an, r int32
	var ao, e, ap, p, aq, ar, s, as, at, au, av, aw, H, ax, t, ay int32
	var f, u, az, I, aA, n, aB, v, aC, aD, w, J, aE, k, aF, K int32
	var aG, aH, aI, aJ, aK, aL int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3460(m)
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
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aL + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = G
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3461(m, r, ao, l0)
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
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto q
	}
	t = e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if I&65280 == 0 {
		n = f
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if J&65280 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if P == A {
		goto t
	}
	C = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, B+C, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	D = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	C = 16
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn3267(m, E)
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
	i = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto v
	}
	H = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = H
		goto g
	}
	t = H
	goto r
v:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3273(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto h
s:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, o, y, z, S, p, i, A, B, C, q, d, T, D, U, E int32
	var V, c, W, X, Y, Z, aa, F, ab, ac, ad, g, e, ae, G, af int32
	var ag, ah, ai, h, aj, j, ak, k, r, H, al, am, f, an, s, I int32
	var ao, ap, l, aq, ar, as, at, n, au, t, av, aw, u, J, ax, ay int32
	var az, v, aA, K, aB, L, aC, aD, aE, aF, w, aG, N, aH, O, aI int32
	var aJ, aK, aL, aM, x, aN, P, aO, Q, aP, aQ, aR int32
	_ = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + R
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3528(m, d, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aE&6 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aG == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aH - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aN == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aO - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aR + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = S
	i = z
	goto l
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3529(m, h, aj, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto q
	}
	if r != 8 {
		goto r
	}
	H = l0 + k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if al != 0 {
		f = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 12715888
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if an != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = s + 8
	ao = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ao == 0 {
		l = I
		goto i
	}
	m.StepsLeft = b - 1
	Fn3520(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = I
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + aw
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if J&65280 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ay&6 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aA == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ae) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	G = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		h = G
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if U == 1 {
		goto u
	}
	E = 0
v:
	m.StepsLeft = b - 1
	Fn3527(m, T, D+E, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	E = 16
	goto v
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if X != 2 {
		h = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
t:
	h = e
	goto c
q:
	f = l0 + k
	goto d
r:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[75])))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l
	goto s
}
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3528(m, d, l0+ad, l1, l0)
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
	Fn4646(m, aJ)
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
	Fn4646(m, aQ)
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
	Fn4646(m, aV)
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
	j = Fn3531(m, h, l0+ak, l0)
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
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 12715888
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
	Fn3520(m, s, f, l1, l0)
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
	Fn4646(m, aD)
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
	F = Fn4533(m, e)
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
	Fn3527(m, U, l0+V, l1, l0)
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
	c = Fn4505(m)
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
	Fn3252(m)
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
	Fn4565(m, c)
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
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[75])))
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
func Fn3533(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 12715888
r:
	m.StepsLeft = b - 1
	Fn3528(m, d, G, l1, l0)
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
	Fn4646(m, aK)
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
	Fn4646(m, aR)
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
	j = Fn3531(m, h, l0+al, l0)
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
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 12715888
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
	Fn3520(m, s, f, l1, l0)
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
	Fn4646(m, aE)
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
	H = Fn4533(m, e)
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
	Fn3527(m, U, l0+V, l1, l0)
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
	c = Fn4505(m)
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
	Fn3252(m)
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
	Fn4565(m, c)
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
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[75])))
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
func Fn3541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, d, O, l, P, Q, g, R, i, n, z, S, T, c, j int32
	var U, A, V, B, o, W, X, p, Y, Z, aa, ab, e, q, ac, ad int32
	var k, ae, C, r, D, af, ag, ah, ai, f, s, aj, ak, al, am, an int32
	var ao, h, ap, t, aq, ar, u, E, as, at, au, av, F, aw, ax, ay int32
	var v, az, G, aA, H, aB, aC, aD, w, aE, I, aF, J, aG, aH, aI int32
	var x, aJ, K, aK, L, aL, aM, aN int32
	_ = an
	y = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if P == 12 {
		goto m
	}
	g = l
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto o
	}
	if n != 8 {
		goto p
	}
	z = l0 + i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if S != 0 {
		c = z
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 12715888
d:
	j = l0 + R
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch U - 8 {
	case 0:
		B = g
		goto g
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3488(m, g, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ax&6 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if az == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aE == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aJ == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aK - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aN + 56
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	g = Q
	goto n
o:
	c = l0 + i
	goto d
p:
	if n != 1 {
		c = y
		goto d
	}
	c = i
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	m.StepsLeft = b - 1
	k = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3540(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W == 6 {
		goto t
	}
	m.StepsLeft = b - 1
	p = Fn4668(m, j)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if p != 0 {
		e = p
		q = p
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
q:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if V != 8 {
		goto r
	}
	B = A + 8
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	q = X
	goto j
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 15 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 1
	goto c
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ar
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if E&65280 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aj&33554431 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3539(m, s, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = f
	goto f
u:
	if C != 10 {
		f = k
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	D = r + 8
	af = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if af == 0 {
		f = D
		goto k
	}
	m.StepsLeft = b - 1
	Fn3520(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = D
	goto f
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[75])))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = f
	goto f
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, I, j, o, J, t, K, e, u, v, L, k, N, O, P int32
	var p, Q, w, R, x, S, T, f, U, y, V, W, q, X, z, Y int32
	var c, g, Z, aa, ab, l, r, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, n, am, an, ao, ap, aq, ar, B, as, C, at, au, D, av int32
	var aw, ax, ay, az, h, aA, aB, aC, aD, aE, E int32
	var aF, aG int64
	var d, F, s, G float64
	_, _ = ay, aC
	H = m.G0
	i = H - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J&1 != 0 {
		goto h
	}
	if o != 10 {
		c = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto i
	}
	q = f + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if X == 0 {
		c = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	c = q
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Z - 1 {
	case 0:
		goto j
	case 1:
		h = 0
		goto c
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		D = g
		goto e
	default:
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	Fn3718(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aE + 28
o:
	m.G0 = i + 16
	m.StepsLeft = b
	return E
h:
	if o == 12 {
		goto p
	}
	e = j
	u = o
q:
	if u&255 == 10 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149698
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if Q == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	x = R - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = e
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	e = t
	u = K
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto s
a:
	m.StepsLeft = b
	return 0
i:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = aG
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
	goto b
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	m.StepsLeft = b - 1
	aC = Fn4553(m, aB, h, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	ay = Fn4537(m, aw, ax, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn3261(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	h = ap
	goto c
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(n)) != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = n
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	if af == 0 {
		D = 12714048
		goto e
	}
	if r&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aj
	goto o
k:
	h = 1
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto w
t:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), F)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	G = s
y:
	n = base.I32_trunc_sat_f64_u(G)
	goto f
x:
	G = base.F64_add(base.F64_ceil(s), F)
	goto y
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, g, X, e, Y, q, C, D, E, F, u, G, Z, aa, r, H int32
	var I, ab, ac, ad, J, ae, K, af, ag, k, h, ah, L, ai, aj, ak int32
	var al, d, am, f, v, w, an, s, N, l, ao, x, y, O, P, i int32
	var t, ap, aq, Q, j, ar, as, at, au, av, aw, n, ax, ay, az, R int32
	var aA, aB, aC, o, aD, aE, aF, aG, aH, aI, p, z, aJ, aK, aL, A int32
	var aM, S, aN, T, aO, aP, aQ int32
	var c, U, B, V float64
	_, _ = aD, aJ
	W = m.G0
	g = W - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + Y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		k = q
		goto g
	default:
		u = C
		G = q
	case 3:
		goto l
	}
m:
	if u == 0 {
		goto n
	}
	r = u
	H = G
o:
	switch r - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 3 <= uint32(r) {
		goto r
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aM == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aN - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	L = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = L
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	d = al
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am - 1 {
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
	case 5:
		goto y
	default:
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	Fn3729(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		k = E
		goto g
	}
	u = F
	G = E
	goto m
n:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
		r = aa
		H = 12715888
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	J = 0
	m.StepsLeft = b - 1
	Fn4470(m, J, 8434307, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, I, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4470(m, K, 8558634, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aJ = Fn4562(m, d, z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	z = p
	goto f
z:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	p = aH
	goto e
v:
	p = 1
	goto e
u:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aD = Fn4559(m, d, o)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	o = aC
	goto d
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 == 0 {
		goto A
	}
B:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto C
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	R = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
y:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		o = f
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto G
	}
H:
	s = f + 16
	N = g + 12
	l = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = base.B2i32(ao == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(s+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		j = l
		goto c
	}
	O = w - x
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= y) != 0 {
		j = l
		goto c
	}
	i = y - 48
	t = x + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	if w == t {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	Q = (aq - 48) & 255
	if 9 < uint32(Q) {
		j = l
		goto c
	}
	i = i*10 + Q
	t = t + 1
	goto I
G:
	if v != 45 {
		o = f
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		o = f
		goto d
	}
	goto H
K:
	if j == 0 {
		o = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = ar
	goto f
c:
	goto K
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap == 45 {
		goto L
	}
	if i < 0 {
		j = l
		goto c
	}
M:
	j = 1
	goto c
L:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - i
	goto M
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
	goto B
C:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = 0
	goto j
D:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), U)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto N
	}
	V = B
O:
	n = base.I32_trunc_sat_f64_u(V)
	goto j
N:
	V = base.F64_add(base.F64_ceil(B), U)
	goto O
E:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
k:
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if aB == 0 {
		z = n
		goto f
	}
	goto b
	goto b
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, t, X, q, C, D, E, F, G, H, Y, u, Z, aa int32
	var I, v, J, ab, ac, ad, K, ae, L, af, ag, l, h, ah, N, ai int32
	var aj, ak, al, d, e, am, f, w, x, an, r, O, n, ao, y, z int32
	var P, Q, i, s, ap, aq, R, j, ar, as, at, au, av, aw, ax, o int32
	var ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, aL int32
	var p, A, aM, aN, aO int32
	var c, T, B, U float64
	_, _ = aJ, aM
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + X
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		l = q
		goto g
	default:
		G = q
		H = C
	case 3:
		goto k
	}
l:
	if H == 0 {
		goto m
	}
	u = G
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Z == 0 {
		goto o
	}
	I = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch v - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(v) {
		goto s
	}
	if v != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aO + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = N
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
h:
	e = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am {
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
	Fn3729(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		l = E
		goto g
	}
	G = E
	H = F
	goto l
m:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		u = 12715888
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = 12715888
	goto p
q:
	K = 0
	m.StepsLeft = b - 1
	Fn4470(m, K, 8434307, K)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, J, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8558634, L)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto h
f:
	m.StepsLeft = b - 1
	aM = Fn4562(m, d, A)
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
c:
	m.StepsLeft = b - 1
	aJ = Fn4559(m, d, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aI
	goto c
C:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	p = aG
	goto e
y:
	p = 1
	goto e
x:
	p = 0
	goto e
w:
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aD
	goto c
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto E
	}
F:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto G
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	e = at + 8
	goto u
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
B:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		k = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto K
	}
L:
	r = f + 16
	O = g + 12
	n = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(ao == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = n
		goto d
	}
	P = x - y
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= z) != 0 {
		j = n
		goto d
	}
	i = z - 48
	s = y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if x == s {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	R = (aq - 48) & 255
	if 9 < uint32(R) {
		j = n
		goto d
	}
	i = i*10 + R
	s = s + 1
	goto M
K:
	if w != 45 {
		k = f
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		k = f
		goto c
	}
	goto L
O:
	if j == 0 {
		k = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = ar
	goto f
d:
	goto O
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap == 45 {
		goto P
	}
	if i < 0 {
		j = n
		goto d
	}
Q:
	j = 1
	goto d
P:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto Q
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto F
G:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	goto i
H:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto R
	}
	U = B
S:
	o = base.I32_trunc_sat_f64_u(U)
	goto i
R:
	U = base.F64_add(base.F64_ceil(B), T)
	goto S
I:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
j:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if aC == 0 {
		A = o
		goto f
	}
	goto b
	goto b
}
func Fn3811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, c, q, ag, r, G, H, ah, l, I, J, ai, K, d int32
	var aj, f, ak, s, g, al, e, L, N, am, t, an, ao, ap, aq, ar int32
	var u, as, v, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var w, j, x, S, aB, T, y, U, n, o, aC, V, aD, aE, W, z int32
	var X, A, B, Y, aF, aG, C, aH, aI, aJ, i, aK, aL, p, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aa, aT, D, aU, ab, aV, k, aW, E, F int32
	var aX, ac, aY, aZ, a0 int32
	var a1 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + af
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G == 12 {
		goto l
	}
	l = r
	I = G
m:
	switch I - 8 {
	case 0:
		K = l
		goto d
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3488(m, l, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aT == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = aU - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if ac&65280 == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
f:
	m.StepsLeft = b - 1
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ad + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	m.StepsLeft = b - 1
	C = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 2, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aQ != 15 {
		Z = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	l = H
	I = ah
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= s {
		goto r
	}
	if 0 < s {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto s
	}
	w = h
t:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(S|aB)<<2)))
	if T == -1 {
		goto h
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == j {
		A = y
		goto i
	}
	n = y
	o = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aC != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn10583(m, o+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		A = n
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == -1 {
		goto h
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != j {
		n = z
		o = X
		goto u
	}
	A = z
i:
	B = A
v:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
r:
	g = s + d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 0 {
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
		goto w
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 8 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	if N == 0 {
		goto B
	}
	t = N
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == an {
		goto D
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn4392(m, aq, t)
	a = m.M
	b = m.StepsLeft
	u = ar
k:
	if u != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	am = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	t = am
	goto C
D:
	u = 1
	goto k
E:
	u = 0
	goto k
y:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if O&65280 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	goto a
z:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return 0
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
G:
	m.StepsLeft = b - 1
	R = Fn4533(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	w = R
	goto t
F:
	Q = h
	goto G
h:
	B = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	i = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if c == i {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	if aP == 0 {
		Z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
H:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM != 1 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	m.StepsLeft = b - 1
	Fn4974(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4646(m, C)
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
	aF = Fn10583(m, n+16, j+16, V)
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
	Fn3236(m, e, 8395837)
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
	N = *(*int32)(unsafe.Add(a, _consts[77]))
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
	as = Fn4392(m, ar, s)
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
	an = Fn3199(m)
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
	Fn3234(m, e)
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
	R = Fn4533(m, Q)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, n, ap, i, aq, q, ar, f, as, c, w, x, at, r, L, o int32
	var au, y, z, N, O, j, s, av, aw, P, k, ax, Q, p, ay, az int32
	var aA, R, aB, S, aC, T, U, t, aD, aE, A, aF, aG, aH, V, aI int32
	var aJ, B, C, aK, W, D, X, u, v, aL, Y, aM, aN, Z, E, aa int32
	var F, ab, h, ac, aO, G, ad, aP, aQ, d, aR, aS, aT, ae, af, H int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var g, e, ba, I, bb, ag, bc, ah, bd, be, bf, J, bg, ai, bh, aj int32
	var bi, bj, bk, bl, ak, bm, al, am, bn, bo, bp, l int32
	var K, bq, an float64
	_ = aI
	ao = m.G0
	n = ao - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ar == 7 {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a5&1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a8 = Fn3968(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a8
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bb == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4646(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if bg == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4646(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	if bk != 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto t
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if bn != 1 {
		l = am
		goto e
	}
	m.StepsLeft = b - 1
	bo = Fn3293(m, l0, am)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = bo
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
c:
	e = g ^ 1
	goto b
f:
	g = 1
	goto c
q:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch as - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn3966(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	if aH == 0 {
		h = aF
		goto h
	}
	e = 0
	goto b
h:
	ac = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aO&ac == 0 {
		goto x
	}
	if h == 0 {
		e = ac
		goto b
	}
	d = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aR - 3 {
	case 0:
		goto f
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	g = 0
	goto c
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto H
	}
	B = V
I:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C+(aK|B)<<2)))
	if W == -1 {
		goto m
	}
	D = W + C
	X = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if X == c {
		F = D
		goto n
	}
	u = D
	v = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aL != B) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aM {
		goto o
	}
	m.StepsLeft = b - 1
	aN = Fn10583(m, v+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		F = u
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto m
	}
	E = Z + C
	aa = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aa != c {
		u = E
		v = aa
		goto J
	}
	F = E
n:
	ab = F
K:
	h = ab
	goto h
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay&4 != 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S + (aC|p)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto i
	}
	t = U + S
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aD {
		goto N
	}
O:
	T = t + 12
	goto M
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	p = Q
	goto p
w:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < w {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w <= 47 {
		goto P
	}
Q:
	r = c + 16
	L = n + 12
	o = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		k = o
		goto d
	}
	N = x - y
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= z) != 0 {
		k = o
		goto d
	}
	j = z - 48
	s = y + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	if x == s {
		goto S
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	P = (aw - 48) & 255
	if 9 < uint32(P) {
		k = o
		goto d
	}
	j = j*10 + P
	s = s + 1
	goto R
P:
	if w != 45 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((at-58)&255) < 246 {
		goto g
	}
	goto Q
T:
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = ax
	goto p
d:
	goto T
S:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 45 {
		goto U
	}
	if j < 0 {
		k = o
		goto d
	}
V:
	k = 1
	goto d
U:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - j
	goto V
W:
	h = A
	goto h
j:
	goto W
i:
	A = 0
	goto j
L:
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(az) <= uint32(p) {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = aA + p<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aB != 0 {
		A = R
		goto j
	}
	goto i
N:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aE == 0 {
		A = t
		goto j
	}
	goto O
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	aI = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aJ
	goto I
m:
	ab = 0
	goto K
x:
	G = 0
	if h == G {
		e = G
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ad) < 2 {
		e = G
		goto b
	}
	if ad != 10 {
		e = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	e = base.B2i32(aQ != 1)
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a4 + 8
	goto y
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	g = base.B2i32(a3 != 0)
	goto c
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if aZ == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn4686(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = a0
	goto c
C:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	g = base.B2i32(aW != 0)
	goto c
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 1 < uint32(af) {
		goto f
	}
	H = 0
	if af == H {
		g = H
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if aU == 48 {
		g = H
		goto c
	}
	goto f
A:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(K, K) != 0 {
		goto X
	}
	an = K
Y:
	if base.F64_ne(an, float64(0)) != 0 {
		goto f
	}
	goto G
z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(aS != 0)
	goto c
X:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(d)))
	an = bq
	goto Y
r:
	m.StepsLeft = b - 1
	a6 = Fn3967(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = a6
	goto b
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bl
	goto e
Z:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto u
t:
	if ak == 34 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto aa
	}
	al = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = al
	l = l1 + 28
	goto e
aa:
	al = 3
	goto ab
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, j, L, c, N, O, e, P, f, u, Q, o, R, S, T, p int32
	var U, V, W, k, X, Y, Z, aa, ab, ac, ad, g, ae, h, i, v int32
	var af, ag, ah, w, ai, aj, ak, al, l, am, an, x, ao, ap, aq, ar int32
	var y, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, z, aD, A int32
	var aE, aF, aG, B, aH, C, D, aI, E, r, aJ, aK, aL, aM, F, n int32
	var aN, aO, G, aP, aQ, s, aR, H, aS, I, aT, aU, aV, J, aW, t int32
	var aX, aY, aZ, d int32
	var a0, a1 int64
	_ = aa
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch N - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto m
	}
	E = c
	r = C
n:
	switch r {
	case 0:
		F = 8510066
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aM = Fn667(m, r)
	a = m.M
	b = m.StepsLeft
	n = aM
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, j)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+12)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aR == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	if aV != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aW != 1 {
		d = J
		goto b
	}
	t = J
g:
	m.StepsLeft = b - 1
	aX = Fn3293(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aZ
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+256))
	if Y == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	az = Fn3746(m, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aD - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	if aG != 0 {
		goto c
	}
	if az != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	u = l0 + O
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(Q) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	o = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		p = o
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T - 1
	p = o
i:
	m.StepsLeft = b - 1
	U = Fn4529(m, p, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+W)+12)) = U
		d = l1 + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	p = f
	goto i
r:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741824 <= uint32(Z) {
		goto u
	}
	g = k
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ae
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(v) < 2 {
		l = g
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v - 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	w = ah
x:
	m.StepsLeft = b - 1
	ai = Fn4533(m, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = ai
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	l = al
j:
	am = *(*int32)(unsafe.Add(a, uint32(l)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	m.StepsLeft = b - 1
	x = m.T0[an].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+12)) = -1
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	if ar != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if as == 1 {
		t = y
		goto g
	}
	d = y
	goto b
y:
	m.StepsLeft = b - 1
	av = Fn4529(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = av
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay + 28
	goto b
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	aa = Fn4378(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if ac != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ad
	goto v
w:
	w = i
	goto x
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aH == 1 {
		t = B
		goto g
	}
	d = B
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	r = aI
	goto n
e:
	n = F
	goto d
p:
	F = 8535465
	goto e
o:
	n = 8542427
	goto d
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	n = aL + 16
	goto d
}
func Fn4016(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4978(m, h&-8+24)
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
	g = Fn3219(m, c, F, 512)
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
	d = Fn4978(m, j&-8+24)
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
	al = Fn4429(m, g, d, 0)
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
	Fn4930(m, c)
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
	Fn4930(m, d)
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
	Fn3282(m, e)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(aQ-l) < uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = l + y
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
	R = Fn3280(m, l0)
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
	Fn4470(m, S, 8701685, n)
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
	Fn4930(m, c)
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
	an = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn4930(m, c)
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
	Fn4930(m, d)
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
	Fn3257(m, g, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	m.StepsLeft = b - 1
	Fn3258(m, e)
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
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4422(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = v
	goto b
v:
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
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
	z = Fn3225(m, y)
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
func Fn4021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, c, G, H, I, J, f, j, K, h, L, N, p, O, q int32
	var P, r, Q, R, S, T, U, V, s, W, X, Y, t, g, u, Z int32
	var v, aa, w, ab, ac, x, k, ad, ae, af, d, l, ag, ah, ai, y int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, e, ax int32
	var z, ay, A, az, B, aA, C, D, aB, aC, n, aD, E, o int32
	_, _, _, _, _ = af, ak, am, aq, as
	F = m.G0
	i = F - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[82])) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I != 0 {
		goto h
	}
	f = i
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if K&260 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if h == 0 {
		goto d
	}
	if h&1 != 0 {
		goto j
	}
	p = h
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 1 {
		goto l
	}
	q = 12620864
m:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	r = p + P<<2
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if Q == 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn142(m, c, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(G)+56))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	if U == c {
		goto n
	}
o:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if X == 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[82])) = l0
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k&134479872 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = c
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aw == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	z = ax - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 26 {
		goto v
	}
	C = e
	D = A
w:
	if D&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, C)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if aC != 0 {
		goto x
	}
	o = l1 + 28
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + J
	goto i
j:
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	N = *(*int32)(unsafe.Add(a, uint32(L+h)))
	p = N
	goto k
l:
	q = 12620868
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if V != 0 {
		goto y
	}
	s = f
z:
	m.StepsLeft = b - 1
	Fn146(m, c, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
y:
	s = 0
	goto z
p:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	g = c + 48
	u = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if Z == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	x = u - 1
	if x != 0 {
		g = g + 16
		u = x
		goto A
	}
	goto s
t:
	if k&134217728 != 0 {
		goto B
	}
C:
	if k&262144 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	goto c
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto C
D:
	af = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[80])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = ah
	*(*int32)(unsafe.Add(a, _consts[84])) = l
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = ai - d
	if y == 16384 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[85]))
	if 31 < uint32(ao) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	if y == ap {
		aq = 12717308
		ar = *(*int32)(unsafe.Add(a, _consts[87]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
		*(*int32)(unsafe.Add(a, _consts[87])) = d
		as = 12717312
		at = *(*int32)(unsafe.Add(a, _consts[85]))
		*(*int32)(unsafe.Add(a, _consts[85])) = at + 1
		goto c
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
E:
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	if 31 < uint32(aj) {
		goto g
	}
	ak = 12717316
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	am = 12717320
	an = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = an + 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if az&2 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	D = aA
	goto w
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aD == 149 {
		o = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = n
	E = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	o = E
	goto e
}
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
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
	*(*int32)(unsafe.Add(a, _consts[80])) = c
b:
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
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
	*(*int32)(unsafe.Add(a, _consts[82])) = c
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aq == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[82])) = l0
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
	*(*int32)(unsafe.Add(a, _consts[82])) = c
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
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto u
o:
	m.StepsLeft = b - 1
	Fn3279(m, c)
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
	Fn4646(m, au)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	ay = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[80])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = aA
	*(*int32)(unsafe.Add(a, _consts[84])) = q
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = aB - e
	if R == 16384 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[85]))
	if 31 < uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	if R == aI {
		aJ = 12717308
		aK = *(*int32)(unsafe.Add(a, _consts[87]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int32)(unsafe.Add(a, _consts[87])) = e
		aL = 12717312
		aM = *(*int32)(unsafe.Add(a, _consts[85]))
		*(*int32)(unsafe.Add(a, _consts[85])) = aM + 1
		goto b
	}
h:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aC = *(*int32)(unsafe.Add(a, _consts[88]))
	if 31 < uint32(aC) {
		goto h
	}
	aD = 12717316
	aE = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	aF = 12717320
	aG = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aG + 1
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aP == 149 {
		T = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	S = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.StepsLeft = b
	return S
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	z = *(*int32)(unsafe.Add(a, uint32(ag+y)))
	if z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ah = Fn711(m, d)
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
	am = Fn10583(m, k+16, f+16, E)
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
	aq = Fn4420(m, ap, H)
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
	aJ = Fn714(m, d)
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
	Fn4470(m, 0, 8619709, e)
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
	Fn4651(m, n)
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
	Fn3235(m, x)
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
	N = 8581714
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
	Fn4470(m, 0, 8619575, e+32)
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
	N = 8540116
	goto E
F:
	O = 8606182
	goto G
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, e+16)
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
	Fn3250(m, c, f)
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
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aP = Fn713(m, c, f, aO)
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
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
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
	aU = Fn4702(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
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
	a3 = Fn3293(m, l0, e)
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
	av = Fn10583(m, l+16, g+16, J)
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
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	i = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aN = Fn10583(m, r+16, i+16, ac)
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
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
func Fn4443(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4522(m, l0)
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
	Fn4522(m, l0)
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
	Fn4519(m, l0)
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
	ay = Fn4978(m, P)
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
	Fn4930(m, S)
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
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, 2768)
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
	Fn4930(m, d)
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
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	N = 2769
	goto n
y:
	m.StepsLeft = b - 1
	aw = Fn4928(m, P)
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
	Fn10608(m, S)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn4655(m, c, g+15)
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
	Fn4675(m, 8388871, c, d)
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
	h = Fn4978(m, k&-8+24)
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
	Fn4930(m, aB)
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
	Fn4930(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[91])))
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
	am = Fn4655(m, d, g+14)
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
	Fn4675(m, 8388871, c, d)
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
	Fn4647(m, l0)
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
func Fn4721(m *base.Module, l0 int32) {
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
	Fn4464(m, 2, 8632402, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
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
		B = 8510066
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
	ay = Fn667(m, g)
	a = m.M
	c = m.StepsLeft
	f = ay
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = c - 1
	Fn4472(m, 8455722, d)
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
	Fn4647(m, b)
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
	Fn4464(m, 2, 8632314, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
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
	I = Fn4720(m, j, d+28, d+8)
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
	Fn4464(m, 8192, 8586203, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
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
	Fn4464(m, 8192, 8605849, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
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
	Fn4930(m, R)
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
	Fn4930(m, N)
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
	Fn4930(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn10608(m, e)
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
	B = 8535465
	goto f
s:
	f = 8542427
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn4761(m *base.Module, l0 int32, l1 int32) int32 {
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
	be = Fn4763(m, bd, l1)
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
	bU = *(*int32)(unsafe.Add(a, _consts[14]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4764(m, af, bV, 0)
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
	T = Fn4498(m, 8648743, 1, f, e)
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
	Fn4930(m, c)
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
	a1 = Fn4762(m, aw, a0, aw)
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
	n = Fn4763(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4764(m, x, n, 0)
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
	Fn4930(m, n)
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
	a6 = Fn4762(m, x, a5, 1)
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
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	m.StepsLeft = b - 1
	bj = Fn4764(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[14]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[82]))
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
	bu = Fn4764(m, o, z, 0)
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
	bw = *(*int32)(unsafe.Add(a, _consts[14]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+224))
	m.StepsLeft = b - 1
	by = Fn4764(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4764(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	m.StepsLeft = b - 1
	bG = Fn4764(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[14]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	m.StepsLeft = b - 1
	bK = Fn4764(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+216))
	m.StepsLeft = b - 1
	bO = Fn4764(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[14]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+220))
	m.StepsLeft = b - 1
	bS = Fn4764(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+232))
	m.StepsLeft = b - 1
	b0 = Fn4764(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[14]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+236))
	m.StepsLeft = b - 1
	b4 = Fn4764(m, ai, b3, 0)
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
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+248))
	m.StepsLeft = b - 1
	cp = Fn4764(m, c, co, 0)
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
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, bg, al, g, am, x, y, an, bh, ao, h, z, ap, A, B, aq int32
	var bi, ar, i, d, C, as, j, at, bj, au, av, aw, bk, bl, ax, D int32
	var bm, bn, E, ay, F, G, az, bo, aA, k, bp, bq, br, H, l, bs int32
	var I, aB, J, aC, aD, bt, bu, aE, n, aF, K, L, aG, bv, aH, o int32
	var N, aI, O, P, aJ, bw, aK, p, Q, aL, R, S, aM, bx, aN, q int32
	var r, aO, s, by, aP, bz, aQ, t, u, aR, T, U, bA, bB, aS, bC int32
	var aT, aU, aV, aW, V, aX, W, X, bD, bE, aY, bF, aZ, a0, a1, a2 int32
	var v, Y, bG, bH, w, c, bI, a3, a4, bJ, bK, Z, aa, ab, ac, ad int32
	var a5, bL, a6, e, a7, bM, a8, ae, af, ag, ah, ai, a9, bN, ba, f int32
	var bb, aj, bc, bO, bd, bP, be, bQ, bR, bf, bS, bT int32
	ak = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ak == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if bg != 0 {
		goto a
	}
	if 2 <= uint32(l3) {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if g == 0 {
		goto o
	}
	am = 8509412
	if g == am {
		goto v
	}
	if g == 0 {
		goto w
	}
	x = g
	y = am
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if an != bh {
		goto y
	}
	ao = 1
	if an != 0 {
		x = x + ao
		y = y + ao
		goto x
	}
	h = 1
h:
	if h != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ap = 8602613
	if z == ap {
		goto z
	}
	if z == 0 {
		goto A
	}
	A = z
	B = ap
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aq != bi {
		goto C
	}
	ar = 1
	if aq != 0 {
		A = A + ar
		B = B + ar
		goto B
	}
	i = 1
i:
	if i == 0 {
		H = l1
		l = l2
		goto D
	}
o:
	if l2 <= 0 {
		goto a
	}
	d = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	if base.B2i32(C != 32)&(base.B2i32(C == 11)|base.B2i32(uint32((C-14)&255) < 251)) != 0 {
		goto F
	}
	as = d + 1
	if l2 != as {
		d = as
		goto E
	}
	j = l2
G:
	at = *(*int32)(unsafe.Add(b, uint32(l0)))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bj == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(b, uint32(at)+68))
	if av == 0 {
		goto p
	}
	aw = av
I:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, bk, l1, j)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
p:
	ax = l1 + j
	D = l2 - j
J:
	if D <= 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if bm&67117056 != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(b, _consts[93]))
	if bn == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ay = 8602613
	if E == ay {
		goto K
	}
	if E == 0 {
		goto L
	}
	F = E
	G = ay
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if az != bo {
		goto N
	}
	aA = 1
	if az != 0 {
		F = F + aA
		G = G + aA
		goto M
	}
	k = 1
j:
	if k != 0 {
		goto O
	}
P:
	m.StepsLeft = a - 1
	Fn5222(m, l0, 8480821)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
q:
	br = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if 1 < br {
		goto a
	}
	H = ax
	l = D
D:
	if l3 != 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bs != 0 {
		goto k
	}
	if 0 < l {
		goto Q
	}
R:
	bt = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if aE == 0 {
		goto b
	}
	if aE != 60 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if n == 0 {
		goto b
	}
	aF = 8509412
	if n == aF {
		goto S
	}
	if n == 0 {
		goto T
	}
	K = n
	L = aF
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aG != bv {
		goto V
	}
	aH = 1
	if aG != 0 {
		K = K + aH
		L = L + aH
		goto U
	}
	o = 1
l:
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aI = 8602613
	if N == aI {
		goto W
	}
	if N == 0 {
		goto X
	}
	O = N
	P = aI
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if aJ != bw {
		goto Z
	}
	aK = 1
	if aJ != 0 {
		O = O + aK
		P = P + aK
		goto Y
	}
	p = 1
m:
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aL = 8396716
	if Q == aL {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	R = Q
	S = aL
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aM != bx {
		goto ad
	}
	aN = 1
	if aM != 0 {
		R = R + aN
		S = S + aN
		goto ac
	}
	q = 1
n:
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if r == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if aO != 0 {
		goto af
	}
ag:
	bz = *(*int32)(unsafe.Add(b, uint32(r)+44))
	aQ = bz
ah:
	t = aQ
ai:
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)+52))
	if u == 0 {
		goto e
	}
	aR = 8634455
	if u != aR {
		goto aj
	}
ak:
	aV = 0
al:
	aW = aV
am:
	if aW == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(t)+52))
	aX = 8634432
	if V != aX {
		goto an
	}
ao:
	a1 = 0
ap:
	a2 = a1
aq:
	if a2 == 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if v == 0 {
		goto c
	}
	Y = 0
	if v == Y {
		w = Y
		goto r
	}
	bG = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if bG == 18 {
		w = Y
		goto r
	}
	bH = *(*int32)(unsafe.Add(b, uint32(v)+16))
	w = bH
r:
	if w != 0 {
		goto ar
	}
as:
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	bJ = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	if bJ != 1 {
		goto at
	}
au:
	Z = -212
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ab = *(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[94])))
	if aa == ab {
		goto aw
	}
	if aa == 0 {
		goto ax
	}
	if ab == 0 {
		goto ay
	}
	ac = aa
	ad = ab
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a5 != bL {
		goto aA
	}
	a6 = 1
	if a5 != 0 {
		ac = ac + a6
		ad = ad + a6
		goto az
	}
	e = 1
f:
	if e != 0 {
		goto c
	}
	a7 = Z + 4
	if a7 != 0 {
		Z = a7
		goto av
	}
	aj = 1
s:
	bc = aj
aB:
	if bc <= 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	bd = *(*int32)(unsafe.Add(b, uint32(bO)+72))
	if bd == 0 {
		goto a
	}
	bf = bd
aC:
	bS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, bS, H, l)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
aD:
	bQ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, bQ, l1, l2)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	goto a
t:
	al = *(*int32)(unsafe.Add(b, uint32(ak)+100))
	if al != 0 {
		goto aD
	}
	goto u
v:
	h = 1
	goto h
w:
	h = 0
	goto h
y:
	h = 0
	goto h
z:
	i = 1
	goto i
A:
	i = 0
	goto i
C:
	i = 0
	goto i
F:
	if d == 0 {
		ax = l1
		D = l2
		goto J
	}
	j = d
	goto G
H:
	au = *(*int32)(unsafe.Add(b, uint32(at)+72))
	if au != 0 {
		aw = au
		goto I
	}
	goto p
d:
	m.StepsLeft = a
	return
K:
	k = 1
	goto j
L:
	k = 0
	goto j
N:
	k = 0
	goto j
O:
	m.StepsLeft = a - 1
	Fn5221(m, l0, 8480821)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	goto P
k:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)))
	be = *(*int32)(unsafe.Add(b, uint32(bP)+68))
	if be == 0 {
		goto a
	}
	bf = be
	goto aC
c:
	bc = 0
	goto aB
Q:
	I = H
	aB = l
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if J != 32 {
		goto aF
	}
aG:
	aC = 1
	aD = aB - aC
	if aD != 0 {
		I = I + aC
		aB = aD
		goto aE
	}
	goto R
aF:
	if base.B2i32(J == 11)|base.B2i32(uint32((J-14)&255) < 251) != 0 {
		aj = -1
		goto s
	}
	goto aG
b:
	aj = 1
	goto s
S:
	o = 1
	goto l
T:
	o = 0
	goto l
V:
	o = 0
	goto l
W:
	p = 1
	goto m
X:
	p = 0
	goto m
Z:
	p = 0
	goto m
aa:
	q = 1
	goto n
ab:
	q = 0
	goto n
ad:
	q = 0
	goto n
ae:
	t = 0
	goto ai
af:
	s = aO
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if by == 14 {
		aQ = s
		goto ah
	}
	aP = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if aP != 0 {
		s = aP
		goto aH
	}
	goto ag
aj:
	if u == 0 {
		goto aI
	}
	T = u
	U = aR
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[95]))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aS)+uint32(_consts[95]))))
	aT = bB - bC
	if aT != 0 {
		aV = aT
		goto al
	}
	aU = 1
	if aS != 0 {
		T = T + aU
		U = U + aU
		goto aJ
	}
	goto ak
aI:
	aW = -1
	goto am
an:
	if V == 0 {
		goto aK
	}
	W = V
	X = aX
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[95]))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(aY)+uint32(_consts[95]))))
	aZ = bE - bF
	if aZ != 0 {
		a1 = aZ
		goto ap
	}
	a0 = 1
	if aY != 0 {
		W = W + a0
		X = X + a0
		goto aL
	}
	goto ao
aK:
	a2 = -1
	goto aq
aM:
	if c == 0 {
		goto aN
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	a8 = base.B2i32(bM == 3)
aO:
	if a8 != 0 {
		goto c
	}
	ae = -212
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(ae)+uint32(_consts[94])))
	if af == ag {
		goto aQ
	}
	if af == 0 {
		goto aR
	}
	if ag == 0 {
		goto aS
	}
	ah = af
	ai = ag
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if a9 != bN {
		goto aU
	}
	ba = 1
	if a9 != 0 {
		ah = ah + ba
		ai = ai + ba
		goto aT
	}
	f = 1
g:
	if f != 0 {
		goto c
	}
	bb = ae + 4
	if bb != 0 {
		ae = bb
		goto aP
	}
	goto b
ar:
	c = w
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 8 {
		goto aM
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if a3 != 0 {
		c = a3
		goto aV
	}
	goto as
at:
	bK = *(*int32)(unsafe.Add(b, uint32(a4)+40))
	if bK != 0 {
		goto c
	}
	goto au
aw:
	e = 1
	goto f
ax:
	e = 0
	goto f
ay:
	e = 0
	goto f
aA:
	e = 0
	goto f
aN:
	a8 = 0
	goto aO
aQ:
	f = 1
	goto g
aR:
	f = 0
	goto g
aS:
	f = 0
	goto g
aU:
	f = 0
	goto g
}
func Fn5526(m *base.Module, l0 int32, l1 int32) {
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
	Fn5523(m, l1)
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
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ai = *(*int32)(unsafe.Add(a, _consts[96]))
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
	as = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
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
	az = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn5627(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[97]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ay = *(*int32)(unsafe.Add(a, _consts[96]))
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
	au = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aY = *(*int32)(unsafe.Add(a, _consts[96]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, S, d, T, U, c, V, W, f, X, Y, u, Z, aa, ab, v int32
	var ac, ad, h, ae, i, af, ag, ah, w, x, ai, aj, j, ak, al, y int32
	var z, am, an, A, ao, B, C, ap, aq, ar, as, e, D, E, F, at int32
	var k, g, G, H, au, I, l, av, J, K, aw, n, ax, o, p, L int32
	var N, q, O, ay, az, aA, P, r, aB, Q, R, aC, s, aD, aE, aF int32
	t = 0
	S = m.G0
	d = S - 16
	m.G0 = d
	if l3 == t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 1
	if l2 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab != 4 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ae != 1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if w == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	x = Fn5048(m, w, 2968, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5708(m, l3, x)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn5712(m, l3, h)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if y != 0 {
		goto m
	}
	C = j
n:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	m.StepsLeft = b - 1
	ap = Fn5714(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto o
	}
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	m.StepsLeft = b - 1
	Fn5715(m, l3, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	if aD != -1 {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if aE&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5709(m, l3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = al
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	T = *(*int32)(unsafe.Add(a, _consts[98]))
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	V = Fn5494(m, c, T, U, c, c, 19, 1, 2, c, l1, c, c, c, 8727951, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 19, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 35 {
		goto b
	}
	u = 0
	m.StepsLeft = b - 1
	Fn5711(m, l3, u, 1, 8741414, l1, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if aa == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto r
h:
	v = 0
	m.StepsLeft = b - 1
	Fn5711(m, l3, v, 1, 8729061, l1, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if ad == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto t
i:
	i = 0
	m.StepsLeft = b - 1
	Fn5706(m, l3, 23, i, i, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ag&1 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
u:
	m.StepsLeft = b - 1
	Fn5709(m, l3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+108)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if e == 0 {
		goto c
	}
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < F {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = E | 1
	m.StepsLeft = b - 1
	Fn5716(m, l3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if ax <= 0 {
		Q = n
		R = D
		goto z
	}
	o = n
	p = D
e:
	L = 0
	N = L
	q = L
	O = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(O)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay+q)))
	m.StepsLeft = b - 1
	Fn5715(m, l3, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = N + 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if P < aB {
		N = P
		q = q + 4
		O = r
		goto A
	}
	Q = r
	R = p
z:
	m.StepsLeft = b - 1
	Fn5717(m, l3, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = s
	if z|base.B2i32(R == s) == s {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = E
	goto c
m:
	m.StepsLeft = b - 1
	z = Fn5713(m, l3, y)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if z != 0 {
		goto D
	}
E:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if B == 0 {
		goto w
	}
	C = B
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = 0
	m.StepsLeft = b - 1
	Fn5706(m, l3, 24, an, A, A)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto p
x:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(at+k<<2)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = g
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H <= G {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	I = H
	l = au
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av != 0 {
		goto I
	}
	J = I - 1
	if J != 0 {
		I = J
		l = l + 4
		goto H
	}
	o = e
	p = 0
	goto e
G:
	o = e
	p = 0
	goto e
I:
	K = k + 1
	if K != F {
		k = K
		goto F
	}
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto C
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5822(m, l0, 1851, p, K, 8487680, o, p, p, p)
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
	a7 = Fn5036(m, aa, 8695286)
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
	Fn5832(m, c+12, l0, W)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	X = Fn5036(m, aY, 8491402)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	m.StepsLeft = a - 1
	Y = Fn5036(m, X, 8756649)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	j = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, 1852, j, j, Y, V, j, j, j)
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
	aV = Fn5036(m, U, 8695286)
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
	Fn5820(m, l0, 8491623, 8706507)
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
	h = Fn6067(m, g, -1, q)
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
	r = Fn6067(m, E, -1, D)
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
	v = Fn5383(m, e, c+8)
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
	al = Fn5506(m, I, v, -1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[96]))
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
	k = Fn5825(m, l0, ap)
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
	ar = *(*int32)(unsafe.Add(b, _consts[96]))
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
	at = Fn5983(m, 21)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn5822(m, l0, 1824, 0, at, 8549438, e, w, w, w)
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
	af = Fn5983(m, 21)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5828(m, l0, 1824, 0, e, af)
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
	aj = Fn5506(m, I, e, -1)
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
	x = Fn5867(m, aw, f, k)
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
	aL = Fn5956(m, l0, x, P, Q)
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
	aN = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn5036(m, aN, S)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn5036(m, aP, 8388869)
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
	aS = Fn5036(m, T, n)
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
	K = Fn5983(m, 21)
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
	aB = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn5036(m, aB, k)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5036(m, aD, 8388869)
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
	aG = Fn5036(m, L, f)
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
	Fn5822(m, l0, 1851, l, K, 8487680, f, l, l, l)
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
	a2 = *(*int32)(unsafe.Add(b, _consts[96]))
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
	a4 = *(*int32)(unsafe.Add(b, _consts[96]))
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
	ba = *(*int32)(unsafe.Add(b, _consts[96]))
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
func Fn6048(m *base.Module, l0 int32, l1 int32) {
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
	an = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn5484(m, ab, aa, av, 1, l0+384)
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
	Fn5484(m, V, U, ar, 1, l0+384)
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
func Fn6101(m *base.Module, l0 int32) {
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
	X = Fn6020(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8742948
	i = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 74, 3, i, i, i, i, 8461360, d+16)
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
	q = Fn6102(m, l0, ah)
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
	af = Fn6020(m, l0)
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
	am = Fn6020(m, l0)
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
	as = Fn6020(m, l0)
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
	az = Fn6020(m, l0)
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
	Fn6018(m, l0, 73, 0)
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
	u = 8557571
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 76, 3, F, u, v, v, 8735080, d)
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
func Fn6331(m *base.Module, l0 int32) int32 {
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
	Fn6326(m, l0, -2, 8410209)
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
	aD = Fn6332(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = r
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
	t = Fn10429(m, aq, c+8, 1, c+4)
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
	o = Fn10607(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	m.StepsLeft = b - 1
	p = Fn10607(m, n<<1)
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
	Q = Fn2092(m, h, 31)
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
	Fn10608(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn10608(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
z:
	m.StepsLeft = b - 1
	Fn6326(m, l0, -4, 8393314)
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
	af = Fn6333(m, l0)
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
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10608(m, o)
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
	ai = Fn2091(m, h)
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
	V = Fn6333(m, l0)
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
	ac = Fn2091(m, h)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = F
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
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	if v == 6 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, _consts[100]))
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
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[101]))))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	ax = Fn10499(m, av+11740984, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6326(m, l0, -1, ax)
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
	H = 29503808
	*(*int32)(unsafe.Add(a, _consts[100])) = H
	I = H
	goto L
M:
	J = v
	goto N
}
func Fn7081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = W<<2 + 9408364
	aE = W<<3 + 9408392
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
	fr = Fn2349(m, c, u-c, cw+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(eR)
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fr
	m.StepsLeft = a - 1
	eS = Fn7083(m, l0, l1, cv-1, l3)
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
	eC = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(b, uint32(aK)+8)) = eC
	fi = *(*int64)(unsafe.Add(b, uint32(aM)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(aK))) = fi
	eD = int32(*(*int16)(unsafe.Add(b, uint32(aM)+uint32(_consts[104]))))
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
	fs = Fn2349(m, c, u-c, 0+v)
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
	db = Fn7076(m, l0, bW, am, l3)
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
	a4 = ai<<2 + 9408364
	a5 = ai<<3 + 9408392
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
	aS = ae<<2 + 9408364
	aT = ae<<3 + 9408392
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
	fo = Fn2349(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fo
	m.StepsLeft = a - 1
	eH = Fn7083(m, l0, l1, w, l3)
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
	eJ = Fn7066(m, l0, w, cn)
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
	fp = Fn2349(m, c, u-c, 0+v)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l1)+24)) = uint8(base.B2i32(k == 46))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(b, uint32(l1)+16)) = fp
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	eL = Fn7070(m, l0)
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
	fq = Fn2349(m, c, u-c, ct+v)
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
	e0 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(b, uint32(aZ)+8)) = e0
	fk = *(*int64)(unsafe.Add(b, uint32(a1)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(aZ))) = fk
	e1 = int32(*(*int16)(unsafe.Add(b, uint32(a1)+uint32(_consts[104]))))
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
	fb = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(b, uint32(bb)+8)) = fb
	fm = *(*int64)(unsafe.Add(b, uint32(bd)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(bb))) = fm
	fc = int32(*(*int16)(unsafe.Add(b, uint32(bd)+uint32(_consts[104]))))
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
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, q, j, G, H, r, I, J, c, K, k, L, N, h, O int32
	var i, P, e, s, Q, t, R, S, T, u, U, v, V, W, X, Y int32
	var Z, aa, ab, w, ac, x, ad, ae, af, y, ag, ah, z, ai, aj, f int32
	var A, ak, B, al, am, an, C, ao, D, ap, aq, ar, as, at, au, av int32
	var l, aw, g int32
	var E, n, o, p int64
	F = m.G0
	d = F - 80
	m.G0 = d
	if l6 != 0 {
		goto d
	}
	q = 0
e:
	if q == 0 {
		goto f
	}
	if uint32(l3) <= 2 {
		goto g
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l
	m.StepsLeft = b - 1
	Fn7224(m, l, l, 115, l, 8728909, d - -64)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return g
d:
	q = l0
	goto e
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn7224(m, j, j, 115, j, 8728909, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		g = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if H != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	c = m.T0[J].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967296
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	h = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	m.StepsLeft = b - 1
	Fn5484(m, i, i, i, 21, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8727983
	w = 0
	m.StepsLeft = b - 1
	Fn7224(m, w, l0, 1950, w, 8461360, d+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8728177
	r = 0
	m.StepsLeft = b - 1
	Fn7224(m, r, l0, 1951, r, 8461360, d+48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = -1
	goto b
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l3 == 1 {
		goto n
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn7225(m, c, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7226(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = -1
	goto b
i:
	k = 0
	m.StepsLeft = b - 1
	Fn5484(m, k, k, k, 21, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u != 0 {
		goto r
	}
s:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	Y = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
p:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = Q << 2
	if t != 0 {
		goto t
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
t:
	base.MemoryFill(m, s, int32(0), t)
	goto u
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = U << 2
	if v != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
v:
	base.MemoryFill(m, u, int32(0), v)
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l4
	goto o
c:
	m.StepsLeft = b - 1
	y = Fn5268(m, l6)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y < 0 {
		goto x
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if f != 0 {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = y
	goto b
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8473304
	z = 0
	m.StepsLeft = b - 1
	Fn7224(m, c, z, ah, z, 8461360, d+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7226(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = -1
	goto b
y:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		goto C
	}
D:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	as = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = ak << 2
	if B != 0 {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto B
E:
	base.MemoryFill(m, A, int32(0), B)
	goto F
C:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = ao << 2
	if D != 0 {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto D
G:
	base.MemoryFill(m, C, int32(0), D)
	goto H
}
func Fn7240(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	J = Fn6526(m, c, I)
	a = m.M
	b = m.StepsLeft
	q = J
f:
	o = q
c:
	m.StepsLeft = b - 1
	w = Fn7238(m, c, o)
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
	Fn6548(m, 11, 1)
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
	l = Fn10596(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4978(m, l&-8+24)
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
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	m.StepsLeft = b
	return 0
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	h = Fn4953(m)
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
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(af)
	goto b
p:
	m.StepsLeft = b - 1
	d = Fn4955(m)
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
	am = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(ab)
	goto b
n:
	m.StepsLeft = b - 1
	g = Fn4954(m)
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
	al = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = al
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Y)
	goto b
m:
	m.StepsLeft = b - 1
	k = Fn4954(m)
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
	f = Fn4954(m)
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
	aj = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(f)+22)) = ak
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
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
	N = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn7237(m, N, r, 5, 8443007)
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
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	B = Fn4501(m, l1, l5, l6)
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
	k = Fn4963(m)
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
	Fn3205(m, s, an, ao, c - -64, l4, l3, D, D)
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
	Fn4664(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn5543(m, aP+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l2, aQ)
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
	Fn4930(m, aV)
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
	Fn4470(m, 0, 8589392, c)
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
	h = Fn4978(m, l6&-8+24)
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
	ac = Fn3203(m, c+16, z)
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
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	if ah == 0 {
		goto j
	}
	e = -1
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8589300, x)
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
	Fn4472(m, 8493402, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
	goto b
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn5525(m, l2, d)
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
	au = *(*int32)(unsafe.Add(a, _consts[116]))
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
	aB = Fn4552(m, R, c - -64)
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
	aF = Fn5535(m, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l2, aF)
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
	G = 12720360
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
	G = 12720408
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
	Q = Fn4505(m)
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
func Fn7814(m *base.Module, l0 int32, l1 int32) {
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
func Fn8118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, c, aP, W, aQ, p, l, aR, aS, q, aT, X, Y, A, B int32
	var Z, aa, aU, aV, ab, r, ac, s, ad, aW, C, ae, D, aX, aY, af int32
	var aZ, a0, a1, E, a2, a3, ag, a4, a5, F, ah, a6, a7, a8, a9, G int32
	var ba, bb, ai, bc, bd, H, be, aj, ak, bf, bg, g, h, i, j, k int32
	var bh, bi, n, bj, o, al, t, bk, am, d, bl, e, an, ao, ap, aq int32
	var bm, I, ar, as, at, au, av, bn, J, aw, ax, ay, K, u, L, N int32
	var O, az, aA, aB, aC, aD, P, v, aE, w, x, y int32
	var aF, aG, Q, R, aH, z, S, T, U, V, aI, aJ, aK, aL, aM, aN int64
	f = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP != 6 {
		goto m
	}
	p = l0 + 48
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aR == 8 {
		goto n
	}
	C = l
o:
	ae = 1
	if C != 0 {
		goto p
	}
	g = 18
	h = ae
	i = p
	j = f
	k = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, k, h, j, g, i)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	o = *(*int32)(unsafe.Add(a, uint32(bj-40)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 1
	d = bk >> (uint(am) % 32)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = bl >> (uint(am) % 32)
	an = 0
	if d|e|e < an {
		goto r
	}
	ao = 0
	ap = base.B2i32(e == ao)
	if ap|(base.B2i32(d == ao)|ap) != 0 {
		I = an
		goto g
	}
	aq = base.I32_div_u_s(int32(2147483647), e)
	if aq < d {
		I = 1
		goto g
	}
	bm = base.I32_div_u_s(aq, e)
	I = base.B2i32(bm < d)
g:
	ar = I
s:
	if ar != 0 {
		goto c
	}
	as = 0
	if e|d|d < as {
		goto t
	}
	at = 0
	au = base.B2i32(d == at)
	if au|(base.B2i32(e == at)|au) != 0 {
		J = as
		goto h
	}
	av = base.I32_div_u_s(int32(2147483647), d)
	if av < e {
		J = 1
		goto h
	}
	bn = base.I32_div_u_s(av, d)
	J = base.B2i32(bn < e)
h:
	aw = J
u:
	if aw != 0 {
		goto c
	}
	ax = d + al
	m.StepsLeft = b - 1
	Fn7725(m, o, ax, t, n)
	a = m.M
	b = m.StepsLeft
	ay = al - d
	m.StepsLeft = b - 1
	Fn7725(m, o, ay, t, n)
	a = m.M
	b = m.StepsLeft
	aF = base.I64_extend_i32_s(e)
	aG = aF * aF
	Q = 1
	R = base.I64_extend_i32_s(d)
	aH = R * aG
	K = t
	u = d
	L = t
	N = ay
	O = ax
	z = aH
	S = aH << (uint(Q) % 64)
	T = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= 0 {
		goto c
	}
	if 0 < z {
		goto w
	}
	aC = K
	aD = L
	aI = z
	aJ = T
x:
	P = 1
	aK = S - aG<<(uint(Q)%64)
	v = aC
	aE = u - P
	w = aD
	x = N + P
	y = O - P
	aL = aI + aK
	aM = aK
	aN = aJ
y:
	m.StepsLeft = b - 1
	Fn7725(m, o, x, v, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, o, x, w, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, o, y, v, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, o, y, w, n)
	a = m.M
	b = m.StepsLeft
	K = v
	u = aE
	L = w
	N = x
	O = y
	z = aL
	S = aM
	T = aN
	goto v
z:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = bi
	goto f
m:
	W = 6
	m.StepsLeft = b - 1
	Fn671(m, W, W)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		g = 0
		h = f
		i = f
		j = f
		k = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
i:
	E = l0 + 80
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a2 == 4 {
		goto A
	}
	ag = 3
	m.StepsLeft = b - 1
	a4 = Fn696(m, E, c+24, ag)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto j
	}
	g = 0
	h = ag
	i = E
	j = f
	k = 9
	goto a
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = 0
	h = ae
	i = p
	j = a1 + 16
	k = 3
	goto a
d:
	D = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX == 4 {
		goto B
	}
	af = 2
	m.StepsLeft = b - 1
	aZ = Fn696(m, D, c+28, af)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto i
	}
	g = 0
	h = af
	i = D
	j = f
	k = 9
	goto a
n:
	if l == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if q == l {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if aT&1 != 0 {
		goto C
	}
	ab = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(r == l)
	if r == l {
		s = ac
		goto e
	}
	if r != 0 {
		ab = r
		goto D
	}
	s = ac
e:
	ad = s
E:
	if ad != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[117]))
	C = aW
	goto o
C:
	X = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if X == 0 {
		goto F
	}
	Y = X + 1
	A = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Y - 1
	Z = 0
	aa = base.B2i32(B != Z)
	if B == Z {
		s = aa
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+A)))
	if aV != l {
		Y = B
		A = A + 4
		goto G
	}
	s = aa
	goto e
F:
	ad = 0
	goto E
B:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY
	goto i
j:
	F = l0 + 96
	ah = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a6 == ah {
		goto H
	}
	m.StepsLeft = b - 1
	a8 = Fn696(m, F, c+20, 4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto k
	}
	g = 0
	h = ah
	i = F
	j = f
	k = 9
	goto a
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	goto j
k:
	G = l0 + 112
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ba == 4 {
		goto I
	}
	ai = 5
	m.StepsLeft = b - 1
	bc = Fn696(m, G, c+16, ai)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		goto l
	}
	g = 0
	h = ai
	i = G
	j = f
	k = 9
	goto a
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	goto k
l:
	H = l0 + 128
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if be == 4 {
		goto J
	}
	ak = 6
	m.StepsLeft = b - 1
	bf = Fn696(m, H, c+12, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 0 {
		goto z
	}
	g = 0
	h = ak
	i = H
	j = f
	k = 9
	goto a
I:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	goto l
J:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	n = aj
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto q
r:
	ar = 1
	goto s
t:
	aw = 1
	goto u
w:
	az = 1
	aA = L - az
	aB = K + az
	U = R*R<<(uint(Q)%64) + T
	V = z - U
	if 0 < V {
		v = aB
		aE = u
		w = aA
		x = N
		y = O
		aL = V
		aM = S
		aN = U
		goto y
	}
	aC = aB
	aD = aA
	aI = V
	aJ = U
	goto x
}
func Fn8125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, au, c, R, av, w, h, aw, ax, x, ay, S, T, F, G, U int32
	var V, az, aA, W, y, X, z, Y, aB, H, Z, aC, r, I, aD, J int32
	var aE, aF, aa, aG, aH, K, aI, ab, aJ, aK, j, k, l, n, o, aL int32
	var ac, aM, A, ad, aN, ae, aO, L, aP, aQ, aR, aS, aT, af, N, O int32
	var d, aU, aV, ag, aW, aX, aY, f, g, aZ, i, B, P, a0, s, t int32
	var C, a1, a2, a3, ah, a4, ai, a5, aj, ak, D, a6, a7, p, a8, a9 int32
	var ba, bb, al, u, bc, bd, be, am, bf, an, bg, ao, ap, E, bh, bi int32
	var q, aq, bj, bk, bl, bm, ar, v, Q, bn, bo, as, bp, bq, br, bs int32
	var at, bt, bu, bv, bw int32
	e = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-5) <= 4294967293 {
		goto p
	}
	w = l0 + 48
	h = *(*int32)(unsafe.Add(a, _consts[117]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 8 {
		goto q
	}
	H = h
r:
	Z = 1
	if H == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = e
	k = aC + 16
	l = 3
	n = w
	o = Z
b:
	m.StepsLeft = b - 1
	Fn672(m, l, o, k, j, n)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	if d <= 2 {
		goto t
	}
	ag = 1
	if N < d<<(uint(ag)%32) {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(aY-40)))
	m.StepsLeft = b - 1
	g = Fn4981(m, d, 8, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = ag
	B = g
	P = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	C = i - 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if a1&4 != 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aj = ai + (a5|C)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto d
	}
	D = ak + ai
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if C == a6 {
		goto z
	}
A:
	aj = D + 12
	goto y
l:
	L = 0
	m.StepsLeft = b - 1
	Fn10345(m, L, 8192, 8584745, L)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = L
	N = aR
	O = aS
	d = aT
	goto k
B:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ad = 1
	if A&ad != 0 {
		goto C
	}
	ae = A >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = ad
	N = A
	O = ac
	d = ae
	goto k
p:
	m.StepsLeft = b - 1
	Fn671(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		j = e
		k = e
		l = 1
		n = e
		o = e
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	r = l0 - -64
	I = 9
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD != 7 {
		goto D
	}
	J = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE == 4 {
		goto E
	}
	aa = 3
	m.StepsLeft = b - 1
	aG = Fn696(m, J, c+12, aa)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto n
	}
	j = e
	k = e
	l = I
	n = J
	o = aa
	goto b
q:
	if h == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if x == h {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ay&1 != 0 {
		goto F
	}
	W = x
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(y == h)
	if y == h {
		z = X
		goto f
	}
	if y != 0 {
		W = y
		goto G
	}
	z = X
f:
	Y = z
H:
	if Y != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[117]))
	H = aB
	goto r
F:
	S = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if S == 0 {
		goto I
	}
	T = S + 1
	F = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = T - 1
	U = 0
	V = base.B2i32(G != U)
	if G == U {
		z = V
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(az+F)))
	if aA != h {
		T = G
		F = F + 4
		goto J
	}
	z = V
	goto f
I:
	Y = 0
	goto H
s:
	j = 18
	k = e
	l = 9
	n = w
	o = Z
	goto b
D:
	j = 6
	k = e
	l = I
	n = r
	o = 2
	goto b
n:
	if R == 3 {
		goto m
	}
	K = l0 + 96
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aI - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto B
	}
	ab = 4
	m.StepsLeft = b - 1
	aJ = Fn696(m, K, c+8, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto l
	}
	j = 1
	k = e
	l = I
	n = K
	o = ab
	goto b
E:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	goto n
C:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8432774, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
t:
	if af != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8672419, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
K:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8431460, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aW = base.I32_div_s(N, int32(2))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	m.StepsLeft = b - 1
	Fn4474(m, 8431407, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
L:
	m.StepsLeft = b - 1
	Fn7739(m, f, g, d, s)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
M:
	if 0 < d {
		goto N
	}
O:
	goto g
P:
	if d <= 0 {
		goto o
	}
	v = g
	Q = d - 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(v+4)))
	as = v + 8
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	bq = *(*int32)(unsafe.Add(a, uint32(v+12)))
	m.StepsLeft = b - 1
	Fn7730(m, f, bn, bo, bp, bq, s)
	a = m.M
	b = m.StepsLeft
	v = as
	Q = Q - 1
	goto Q
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	if a0 != 0 {
		goto R
	}
	s = O
S:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto L
	default:
		goto P
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120]))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = 1
	s = -7
	goto S
T:
	if p != 0 {
		goto U
	}
V:
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bc&4 != 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ao = an + (bg|i)<<2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto h
	}
	E = ap + an
	bh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if i == bh {
		goto Y
	}
Z:
	ao = E + 12
	goto X
i:
	goto T
d:
	p = 0
	goto i
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(a2) <= uint32(C) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ah = a3 + C<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if a4 != 0 {
		p = ah
		goto i
	}
	goto d
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if a7 == 0 {
		p = D
		goto i
	}
	goto A
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a8 == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	ba = Fn4660(m, p, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = ba
ab:
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	goto V
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	al = a9
	goto ab
ac:
	if q != 0 {
		goto ad
	}
ae:
	i = i + 2
	B = B + 8
	P = P - 1
	goto v
j:
	goto ac
h:
	q = 0
	goto j
W:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(bd) <= uint32(i) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = be + i<<4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bf != 0 {
		q = am
		goto j
	}
	goto h
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bi == 0 {
		q = E
		goto j
	}
	goto Z
ad:
	aq = 4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bj == aq {
		goto af
	}
	m.StepsLeft = b - 1
	bl = Fn4660(m, q, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ar = bl
ag:
	*(*int32)(unsafe.Add(a, uint32(B+aq))) = ar
	goto ae
af:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = bk
	goto ag
o:
	goto g
N:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = g + d<<3
	bt = *(*int32)(unsafe.Add(a, uint32(at-8)))
	bu = *(*int32)(unsafe.Add(a, uint32(at-4)))
	m.StepsLeft = b - 1
	Fn7730(m, f, br, bs, bt, bu, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7750(m, f, g, d, s)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn8167(m *base.Module, l0 int32, l1 int32) {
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
	al = Fn696(m, z, c+-52, P)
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
	H = Fn699(m, e, Q)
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
	Fn679(m, 1, 8546258, 0)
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
	Fn672(m, C, D, V, V, B)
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
	Fn671(m, O, O)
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
		U = 8510066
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
	at = Fn667(m, A)
	a = m.M
	b = m.StepsLeft
	r = at
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn678(m, 2, 8498252, d)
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
	U = 8535465
	goto h
u:
	r = 8542427
	goto e
w:
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = as + 16
	goto e
x:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8396314, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8396334, 0)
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
	X = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4514(m, X)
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
	Fn730(m, l1, u, a1)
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
	Fn678(m, 2, 8476919, 0)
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
	s = Fn4501(m, n, 8399585, 1)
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
	aQ = Fn4670(m, s)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = aQ
F:
	m.StepsLeft = b - 1
	t = Fn4501(m, n, 8398554, 1)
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
	aS = Fn4670(m, t)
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
	Fn678(m, 2, 8559432, 0)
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
	aa = Fn10511(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aa
	m.StepsLeft = b - 1
	ab = Fn10530(m, Z)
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
	aG = Fn10509(m, l, p)
	a = m.M
	b = m.StepsLeft
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	a0 = Fn10531(m, aY, aZ, aG&1)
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
	aE = Fn10509(m, k, o)
	a = m.M
	b = m.StepsLeft
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	aW = Fn10531(m, aU, aV, aE&1)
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
	aT = Fn10531(m, k, float64(0), 0)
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
	aX = Fn10531(m, l, float64(0), 0)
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
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
				Fn10625(m, j, ay, ax, az, ax)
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
			Fn10625(m, o, aK, aJ, aL, aJ)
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
					Fn10625(m, r, aN, aM, aO, aM)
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
				Fn10625(m, l, aC, aB, aD, aB)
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
				Fn10625(m, n, aF, aE, aG, aE)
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
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn8421(m, l2, b+12, b+8, l1+4)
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
	ah = Fn8421(m, l2, b+12, b+8, 1)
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
	B = Fn8421(m, l2, b+12, b+8, l1)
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[121]))))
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
	ac = Fn8421(m, l2, b+12, b+8, f+2)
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[122]))))
	e = D
	goto c
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[123]))))
	e = E
	goto c
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[124]))))
	e = F
	goto c
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[125]))))
	e = G
	goto c
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[126]))))
	e = H
	goto c
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[127]))))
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
	Fn8668(m, d, 4536, l2)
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
	Q = Fn8421(m, l2, b+12, b+8, f)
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
	U = Fn8421(m, l2, b+12, b+8, f+2)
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
	Y = Fn8421(m, l2, b+12, b+8, f+3)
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
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	X = Fn8421(m, l2, d+12, d+8, z)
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
	A = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(c) < uint32(A) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(ac) <= uint32(c) {
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((c-A)<<1)+uint32(_consts[130]))))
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
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[131]))))
	e = 0
	h = Z
	goto b
r:
	g = 0
	f = 126
	goto a
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[132]))))
	e = 0
	h = aa
	goto b
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[133]))))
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
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[134]))))
	if uint32(c) < uint32(H) {
		goto F
	}
	if uint32(H) < uint32(c) {
		goto G
	}
	r = G + 10972962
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[135]))))
	if uint32(c) < uint32(J) {
		goto K
	}
	if uint32(J) < uint32(c) {
		goto L
	}
	v = I + 10974834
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
	Fn8668(m, c, 4543, l2)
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
	ak = Fn8421(m, l2, d+12, d+8, l)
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
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, y, W, X, i, j, k, c, Y, Z, aa, z, ab int32
	var ac, A, l, B, C, f, g, D, ad, e, E, n, o, p, F, G int32
	var q, r, s, t, H, I, u, J, K, L, N, O, ae, af, ag, ah int32
	var ai, aj, ak, P, al, am, h, v, w, Q, R, S, an, x int32
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	y = l1 << 1
	m.StepsLeft = b - 1
	W = Fn8421(m, l2, d+12, d+8, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W != 0 {
		goto e
	}
	i = l0
	j = l1
	k = y - 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = am
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	i = i + 4
	j = j - 1
	k = k - 2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = h & 255
	if h&256 != 0 {
		goto m
	}
	Q = w + 126
n:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(Q)
	R = int32(uint32(h)>>8) & 255
	if uint32(R) < 95 {
		goto o
	}
	S = 177
p:
	an = int32(uint32(R+511)>>1) + S
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	x = v + 2
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c) <= 1119 {
		goto q
	}
	if uint32(c+-8192) <= 4351 {
		goto r
	}
	if uint32(c-19968) <= 20991 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(c) < uint32(z) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(ab) <= uint32(c) {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32((c-z)<<1)+uint32(_consts[130]))))
	f = 0
	g = ac
b:
	switch c - 65504 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if c == 0 {
		goto w
	}
	if c == 165 {
		e = 8559
		goto a
	}
	if c != 8741 {
		goto x
	}
	e = 8514
a:
	if f|base.B2i32(uint32(e) < 32896) != 0 {
		goto y
	}
	E = 0
z:
	if E == 0 {
		goto A
	}
	if 255 < uint32(e) {
		h = e
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e)
	x = P + 1
	goto d
q:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[131]))))
	f = 0
	g = Y
	goto b
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[132]))))
	f = 0
	g = Z
	goto b
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[133]))))
	f = 0
	g = aa
	goto b
h:
	A = 0
	l = c - 57344
	if 1879 < uint32(l) {
		f = A
		g = A
		goto b
	}
	B = 94
	C = base.I32_div_u_s(l&65535, B)
	f = 1
	g = C<<8 | (l - C*B) + 32545
	goto b
B:
	e = g & 65535
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ad)
	x = D + 1
	goto d
v:
	e = 8780
	goto a
u:
	e = 8562
	goto a
t:
	e = 8561
	goto a
C:
	e = 8541
	goto a
x:
	if c == 65293 {
		goto C
	}
	if c != 65340 {
		goto B
	}
	e = 8512
	goto a
y:
	E = e
	goto z
A:
	n = 84
	o = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= o {
		goto D
	}
	p = (n + o) >> 1
	F = p << 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[134]))))
	if uint32(c) < uint32(G) {
		goto E
	}
	if uint32(G) < uint32(c) {
		goto F
	}
	q = F + 10972962
G:
	if q != 0 {
		goto H
	}
	r = 388
	s = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r <= s {
		goto I
	}
	t = (r + s) >> 1
	H = t << 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[135]))))
	if uint32(c) < uint32(I) {
		goto J
	}
	if uint32(I) < uint32(c) {
		goto K
	}
	u = H + 10974834
L:
	if u == 0 {
		goto M
	}
	J = u
	K = 37665
N:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	N = 94
	O = base.I32_div_u_s(L, N)
	h = O<<8 + (L-O*N+K)&65535
	goto g
M:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = af
	m.StepsLeft = b - 1
	Fn8668(m, c, 4543, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	m.StepsLeft = b - 1
	aj = Fn8421(m, l2, d+12, d+8, k)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj == 0 {
		goto f
	}
	goto e
D:
	q = 0
	goto G
E:
	n = p
	goto i
F:
	o = p + 1
	goto i
H:
	J = q
	K = 11553
	goto N
I:
	u = 0
	goto L
J:
	r = t
	goto j
K:
	s = t + 1
	goto j
m:
	Q = w - base.B2i32(uint32(w) < 96) + 32
	goto n
o:
	S = 113
	goto p
}
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.StepsLeft
	e := m.M
	var s, F, p, l, i, q, f, o, t, c, d, u, v, w, x, y int32
	var G, j, z, r, k, A, n, H, B, C, I, D, J, g, E, a int32
	var b int32
	s = *(*int32)(unsafe.Add(e, uint32(l0)))
	F = *(*int32)(unsafe.Add(e, uint32(l1)))
	p = s + F
	l = l2
	i = s
f:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if base.B2i32(uint32(p) <= uint32(i))|base.B2i32(uint32(l2+l3<<2) <= uint32(l)) != 0 {
		*(*int32)(unsafe.Add(e, uint32(l1))) = p - i
		*(*int32)(unsafe.Add(e, uint32(l0))) = i
		m.StepsLeft = h
		return (l - l2) >> 2
	}
	q = i + 1
	f = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	o = base.I32_extend8_s(f)
	if 0 <= o {
		goto g
	}
	t = -1
	if base.B2i32(f == 128)|base.B2i32(f == 255)|base.B2i32(uint32(p) <= uint32(q)) != 0 {
		a = t
		b = q
		goto a
	}
	c = i + 2
	d = int32(*(*uint8)(unsafe.Add(e, uint32(i)+1)))
	u = d + 95
	v = 255
	w = d + -64
	if base.B2i32(93 < uint32(u&v))&base.B2i32(63 <= uint32(w&v)) != 0 {
		a = t
		b = c
		goto a
	}
	if uint32(d) < 127 {
		goto h
	}
	x = -98
i:
	y = f*157 + d + x - 25277
	if uint32(y) <= 13972 {
		goto j
	}
	j = 0
k:
	z = 255
	if base.B2i32(1 < uint32((o+57)&z))&base.B2i32(167 <= uint32((o+6)&z)) == 0 {
		goto l
	}
	switch f - 161 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if base.B2i32(f != 198)|base.B2i32(uint32(d) < 161) != 0 {
		g = j
		goto b
	}
m:
	r = f<<8 | d
	k = 0
	A = o
n:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if k == 40 {
		goto o
	}
	n = int32(*(*uint16)(unsafe.Add(e, uint32(k)+uint32(_consts[136]))))
	if uint32(n) <= uint32(r) {
		goto p
	}
q:
	k = k + 8
	A = n
	goto n
a:
	*(*int32)(unsafe.Add(e, uint32(l))) = a
	l = l + 4
	i = b
	goto f
g:
	a = f
	b = q
	goto a
h:
	x = -64
	goto i
j:
	G = int32(*(*uint16)(unsafe.Add(e, uint32(y<<1)+uint32(_consts[137]))))
	j = G
	goto k
b:
	if g != 0 {
		goto r
	}
	E = -1
s:
	a = E
	b = c
	goto a
t:
	J = int32(*(*uint16)(unsafe.Add(e, uint32(k)+uint32(_consts[138]))))
	g = J + (r - n)
	goto b
d:
	switch w {
	case 0:
		a = 65340
		b = c
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3, 4, 5:
		g = j
		goto b
	case 6:
		goto w
	case 7:
		goto x
	default:
	}
	switch d - 204 {
	case 0:
		goto y
	default:
		g = j
		goto b
	case 2:
		goto z
	}
c:
	switch d - 194 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		g = j
		goto b
	case 3:
		goto C
	default:
	}
	switch d - 242 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if d == 69 {
		goto F
	}
	if d == 254 {
		goto G
	}
	if d != 90 {
		goto H
	}
	a = 9588
	b = c
	goto a
l:
	if uint32(u&255) < 222 {
		goto m
	}
	switch f - 161 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		g = j
		goto b
	}
e:
	I = int32(*(*uint16)(unsafe.Add(e, uint32(B))))
	if 160 < uint32(d) {
		goto I
	}
	D = -64
J:
	g = I + (D + d + (f-int32(uint32(C)>>8))*157)
	goto b
K:
	if n&255 != 64 {
		goto t
	}
	B = k + 11556576
	C = n
	goto e
o:
	B = 11556616
	C = A
	goto e
p:
	H = int32(*(*uint16)(unsafe.Add(e, uint32(k)+uint32(_consts[139]))))
	if uint32(r) <= uint32(H) {
		goto K
	}
	goto q
I:
	D = -98
	goto J
G:
	a = 65295
	b = c
	goto a
E:
	a = 8857
	b = c
	goto a
D:
	a = 8853
	b = c
	goto a
L:
	a = 65374
	b = c
	goto a
C:
	a = 717
	b = c
	goto a
B:
	a = 65507
	b = c
	goto a
A:
	a = 175
	b = c
	goto a
F:
	a = 8231
	b = c
	goto a
H:
	if d == 227 {
		goto L
	}
	if d != 78 {
		g = j
		goto b
	}
	a = 65105
	b = c
	goto a
z:
	a = 21317
	b = c
	goto a
y:
	a = 21313
	b = c
	goto a
x:
	a = 65505
	b = c
	goto a
w:
	a = 65504
	b = c
	goto a
v:
	a = 65128
	b = c
	goto a
u:
	a = 8725
	b = c
	goto a
r:
	E = g
	goto s
}
func Fn9257(m *base.Module, l0 int32, l1 int32) {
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
	ab = Fn709(m, aa, 8607206, c)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	aK = Fn718(m, l1, aJ)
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
	aO = *(*int32)(unsafe.Add(a, _consts[141]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn527(m, aO, X, 8581736, X)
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
	am = Fn9250(m, c+16, E)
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
	aj = *(*int32)(unsafe.Add(a, _consts[141]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn527(m, aj, D, 8428437, D)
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
	ay = Fn9250(m, c+16, o)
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
func Fn9348(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, c, aU, aV, aW, Z, F, G, aX, aa, ab, H, aY, aZ, ac, q int32
	var a0, ad, ae, af, ag, a1, ah, s, ai, a2, a3, a4, a5, a6, e, k int32
	var I, a7, a8, a9, aj, ak, ba, l, J, d, bb, al, bc, f, g, t int32
	var bd, am, u, K, v, be, an, w, L, x, bf, N, y, O, z, bg int32
	var ao, ap, i, j, r, bh, A, P, bi, aq, ar, as, at, Q, au, R int32
	var n, o, B, av, bj, aw, ax, C, bk, ay, S, az, bl, bm, bn, bo int32
	var T, bp, aA, bq, h, aB, br, bs, bt, bu, bv, bw, p, bx, by, aC int32
	var bz, bA, aD, bB, bC, bD, bE, bF, aE, aF, bG, bH, U, V, bI, aG int32
	var W, aH, D, E, bJ, aI, bK, bL, aJ, X, aK, Y, aL, aM, bM, aN int32
	var bN, aO, bO, aP, aQ, aR, bP, aS, bQ int32
	_ = bG
	aT = m.G0
	c = aT - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	m.StepsLeft = b - 1
	aV = Fn709(m, aU, 8719252, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != 0 {
		G = Z
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 0 {
		G = F
		goto g
	}
	aa = 9
	ab = 8480235
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aY == 92 {
		goto o
	}
	m.StepsLeft = b - 1
	a5 = Fn4729(m, H, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = a5
p:
	k = ab
	I = aa
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a7 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a8 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = 44
	m.StepsLeft = b - 1
	ak = Fn10588(m, k, aj)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ba == aj {
		goto r
	}
	l = 0
s:
	if l != 0 {
		goto t
	}
	J = I
u:
	m.StepsLeft = b - 1
	d = Fn4498(m, e+16, a9, k, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = d + 16
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = al
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = al + bc - f
	t = 0
	if base.B2i32(f&3 == t)|base.B2i32(g == t) == t {
		goto w
	}
	i = f
	j = g
	r = base.B2i32(g != t)
e:
	if r == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(92 == bh)|base.B2i32(uint32(j) < 4) == 0 {
		goto x
	}
	au = i
	R = j
y:
	if R == 0 {
		goto h
	}
	n = au
	o = R
c:
	B = n
	av = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 92 == bj {
		goto A
	}
	aw = 1
	ax = av - aw
	if ax != 0 {
		B = B + aw
		av = ax
		goto z
	}
h:
	C = 0
B:
	if C != 0 {
		goto C
	}
	ay = 40
	S = c + ay
	az = 0
	base.MemoryFill(m, S, az, ay)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 == az {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = d
	m.StepsLeft = b - 1
	bn = Fn10347(m, S, 129)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if T != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA&64 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	h = d
	aB = aA
I:
	if aB&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	m.StepsLeft = b - 1
	bs = Fn4536(m, 12716100, h, c+80)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto L
	}
	p = 0
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bx&64 != 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = by - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bA = *(*int32)(unsafe.Add(a, _consts[143]))
	aD = c + 24
	m.StepsLeft = b - 1
	Fn3294(m, p, aD)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = bA
	m.StepsLeft = b - 1
	Fn159(m, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, p)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[144]))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF == 0 {
		goto N
	}
	U = aF
O:
	V = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V+(bI|U)<<2)))
	if aG == -1 {
		goto k
	}
	W = aG + V
	aH = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aH == e {
		Y = W
		goto l
	}
	D = W
	E = aH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(bJ != U) != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aI != bK {
		goto m
	}
	m.StepsLeft = b - 1
	bL = Fn10583(m, E+16, e+16, aI)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		Y = D
		goto l
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aJ == -1 {
		goto k
	}
	X = aJ + V
	aK = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aK != e {
		D = X
		E = aK
		goto P
	}
	Y = X
l:
	aL = Y
Q:
	aM = base.B2i32(aL != 0)
R:
	m.StepsLeft = b - 1
	Fn555(m, c+40)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN&64 != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = bN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto f
	}
	if aN&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	if aM != 0 {
		goto d
	}
	if l != 0 {
		goto T
	}
	aP = 0
U:
	if l != 0 {
		goto V
	}
	aQ = 0
W:
	k = aP
	I = aQ
	goto q
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aa = aX
	ab = G + 16
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = aZ - 1
	m.StepsLeft = b - 1
	q = Fn4978(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ae = q + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = af + 17
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = a1 - 1
	s = ad
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = ag + s
	if !(uint32(ai) < uint32(ag+ah)) {
		a4 = 0
		*(*uint8)(unsafe.Add(a, uint32(ae+ah))) = uint8(a4)
		e = q
		goto p
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+s))) = uint8(a3)
	s = s + 1
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR&64 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = bP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto b
	}
	if aR&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
d:
	goto Y
r:
	l = ak
	goto s
t:
	J = l - k
	goto u
w:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bd == 92 {
		goto aa
	}
	am = 1
	u = g - am
	K = 0
	v = f + am
	if base.B2i32(v&3 == K)|base.B2i32(u == K) != 0 {
		i = v
		j = u
		r = base.B2i32(u != K)
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if be == 92 {
		n = v
		o = u
		goto c
	}
	an = 2
	w = g - an
	L = 0
	x = f + an
	if base.B2i32(x&3 == L)|base.B2i32(w == L) != 0 {
		i = x
		j = w
		r = base.B2i32(w != L)
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 92 {
		n = x
		o = w
		goto c
	}
	N = 3
	y = g - N
	O = 0
	z = f + N
	if base.B2i32(z&N == O)|base.B2i32(y == O) != 0 {
		i = z
		j = y
		r = base.B2i32(y != O)
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bg == 92 {
		n = z
		o = y
		goto c
	}
	ao = 4
	ap = g - ao
	i = f + ao
	j = ap
	r = base.B2i32(ap != 0)
	goto e
aa:
	n = f
	o = g
	goto c
x:
	A = i
	P = j
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = bi ^ 1549556828
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		n = A
		o = P
		goto c
	}
	as = 4
	at = A + as
	Q = P - as
	if 3 < uint32(Q) {
		A = at
		P = Q
		goto ab
	}
	au = at
	R = Q
	goto y
A:
	C = B
	goto B
C:
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bk)
	f = C
	goto v
D:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
	goto E
i:
	aM = 0
	goto R
F:
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h = T
	aB = bp
	goto I
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
	goto H
J:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
	goto K
L:
	bu = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c+40, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	p = bv
	goto M
N:
	m.StepsLeft = b - 1
	bG = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = bH
	goto O
k:
	aL = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
T:
	aP = l + 1
	goto U
V:
	aQ = I + (J ^ -1)
	goto W
Z:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9445(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn709(m, z, 8619159, c+48)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if H != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if I&128 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[148]))
	n = 0
	m.StepsLeft = b - 1
	K = Fn527(m, J, n, 8523714, n)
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
	E = *(*int32)(unsafe.Add(a, _consts[146]))
	l = 0
	m.StepsLeft = b - 1
	F = Fn527(m, E, l, 8424986, l)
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
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	q = c - -64
	m.StepsLeft = b - 1
	P = Fn719(m, g, O, 2, q, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	S = Fn719(m, c+152, R, 1, g, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, g)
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
	Y = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	Z = Fn719(m, c+136, Y, 2, q, 0)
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
	ab = Fn4505(m)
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
	i = Fn3022(m, w)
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
	aq = Fn9380(m, d)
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
	Fn4647(m, c+152)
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
	au = Fn3120(m, i, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	az = Fn527(m, ay, 0, 8539552, c+32)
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
	Fn4647(m, c+152)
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
	Fn4647(m, v)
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
	al = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	am = Fn527(m, al, 0, 8555575, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4647(m, u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
e:
	m.StepsLeft = b - 1
	aB = Fn9002(m, h, 5277, c+112)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+152)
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
	aR = Fn3120(m, aQ, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn4647(m, c+136)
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
	aI = Fn9547(m, aH, c+188)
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
	aK = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	aL = Fn527(m, aK, 0, 8461360, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn4930(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4647(m, c+136)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = b - 1
	Fn4647(m, c+136)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9463(m *base.Module, l0 int32, l1 int32) {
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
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
	P = Fn704(m, O, 8508349, c+112)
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
	aE = Fn709(m, aD, 8627875, c+96)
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
	aH = Fn9380(m, d)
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
	aK = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	aL = Fn527(m, aK, 0, 8539552, c+80)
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
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	i = 0
	m.StepsLeft = b - 1
	E = Fn527(m, D, i, 8424986, i)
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
	H = *(*int32)(unsafe.Add(a, _consts[148]))
	l = 0
	m.StepsLeft = b - 1
	I = Fn527(m, H, l, 8395038, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if j&64 != 0 {
		goto k
	}
	n = 8535030
l:
	m.StepsLeft = b - 1
	L = Fn527(m, K, 0, n, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	n = 8534676
	goto l
j:
	m.StepsLeft = b - 1
	e = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586659, c+48)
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
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	q = Fn86(m, W, 8508221, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[148]))
	v = 0
	m.StepsLeft = b - 1
	aB = Fn527(m, aA, v, 8507498, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn10608(m, e)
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
	ac = Fn9380(m, d)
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
	ag = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	ah = Fn527(m, ag, 0, 8539552, c+32)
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
	f = Fn3145(m, q, s)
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
	aq = Fn9548(m, ap, f, 0, c+140)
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
	Fn4930(m, f)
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
	am = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	an = Fn527(m, am, 0, 8715410, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	av = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	aw = Fn527(m, av, 0, 8461360, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4930(m, ay)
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
	aO = Fn9548(m, y, aN, 0, c+140)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	aR = Fn527(m, aQ, 0, 8461360, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4930(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, c, E, F, o, h, p, i, q, G, ab, ac, r, H, I int32
	var J, s, t, ad, ae, af, K, ag, u, ah, L, N, d, ai, O, aj int32
	var ak, al, f, am, j, an, ao, ap, P, aq, v, ar, as, at, Q, au int32
	var av, w, x, aw, R, y, S, l, n, ax, T, ay, az, U, z, V int32
	var A, B, aA, k, aB, aC, aD, aE, W, aF, aG, C, aH, aI, X, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Y, aX, aY int32
	var D, aZ, a0, Z, a1, a2, e int32
	_, _, _ = at, au, aQ
	g = 0
	aa = m.G0
	c = aa - 112
	m.G0 = c
	E = 8682340
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if F != 0 {
		goto m
	}
	J = E
n:
	s = J
	t = 0
f:
	m.StepsLeft = b - 1
	ad = Fn10497(m, t)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	m.StepsLeft = b - 1
	af = Fn10497(m, ae)
	a = m.M
	b = m.StepsLeft
	if ad-af != 0 {
		e = g
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if K == 97 {
		goto o
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = u
	m.StepsLeft = b - 1
	ah = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	L = 2
	if K == 119 {
		goto p
	}
	N = u
q:
	m.StepsLeft = b - 1
	d = Fn9563(m, l2, ah, c+104, L, N, c+100)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	f = Fn4986(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1918986352
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	ap = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ap
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if P != 119 {
		goto s
	}
t:
	v = 0
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if ar != 1 {
		k = v
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if as&8 != 0 {
		k = v
		goto d
	}
	at = 12724104
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto u
	}
	w = Q
v:
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	aw = *(*int32)(unsafe.Add(a, _consts[156]))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aw|w)<<2)))
	if R == -1 {
		goto g
	}
	y = R + x
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == d {
		A = y
		goto h
	}
	l = y
	n = S
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ax != w) != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != ay {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, n+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		A = l
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto g
	}
	z = U + x
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != d {
		l = z
		n = V
		goto w
	}
	A = z
h:
	B = A
x:
	if B == 0 {
		k = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	k = aA
d:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if aB != 1 {
		goto j
	}
	if k != 0 {
		goto y
	}
z:
	if l4&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 37, 8394369, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn836(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return e
m:
	o = l2 + 1
	h = E
	p = 6
	i = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	G = 0
	if base.B2i32(q == G)|base.B2i32(p == G) != 0 {
		s = h
		t = i
		goto f
	}
	if i != q {
		goto B
	}
C:
	r = 1
	H = h + r
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if I != 0 {
		o = o + r
		h = H
		p = p - r
		i = I
		goto A
	}
	J = H
	goto n
B:
	m.StepsLeft = b - 1
	ab = Fn10497(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn10497(m, q)
	a = m.M
	b = m.StepsLeft
	if ab != ac {
		s = h
		t = i
		goto f
	}
	goto C
o:
	if l4&2 != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 36, 8580013, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		e = g
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	N = L
	goto q
r:
	if l4&2 != 0 {
		e = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if O == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aj != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 19, 8690505, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 61, 8709796, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = g
	goto b
D:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if D == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 16, 8461360, c+32)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Z = a0
F:
	m.StepsLeft = b - 1
	Fn4930(m, Z)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
e:
	e = f
	goto b
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = 0
	m.StepsLeft = b - 1
	aX = Fn9537(m, d+16, aW, Y, l4, Y, c+108)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto D
	}
	goto e
s:
	if P != 114 {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if aq != 43 {
		goto l
	}
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = av
	goto v
g:
	B = 0
	goto x
j:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = 0
	m.StepsLeft = b - 1
	aF = Fn9555(m, aE, W, W, l4, c+96, c+108)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == -1 {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+237)))
	if aL&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aM = Fn9380(m, c+96)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aO == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aP + 16
	m.StepsLeft = b - 1
	aQ = Fn4445(m, c+108, 0, 8592637, c+80)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto H
	}
I:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	Fn4930(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if aC&128 != 0 {
		goto j
	}
	goto z
G:
	C = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if C == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	m.StepsLeft = b - 1
	Fn3059(m, l0, 0, l4, 21, 8461360, c+48)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	X = aI
K:
	m.StepsLeft = b - 1
	Fn4930(m, X)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
J:
	X = C
	goto K
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	m.StepsLeft = b - 1
	Fn3059(m, l0, l1, l4, 21, 8461360, c - -64)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto I
E:
	Z = D
	goto F
}
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn9559(m)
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
	cE = *(*int32)(unsafe.Add(a, _consts[157]))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if cE|bq&1 == 0 {
		goto d
	}
	if l6 != 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, _consts[159]))
	cH = *(*int32)(unsafe.Add(a, _consts[155]))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[160]))
	cK = *(*int32)(unsafe.Add(a, _consts[161]))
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
	cB = Fn4501(m, 12724152, l0, aE)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if cC != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	cD = Fn4501(m, 12724380, l0, aE)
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
	br = Fn4501(m, 12724104, l0, l1)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		B = l1
		C = br
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if cF != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	bs = Fn4501(m, 12724424, l0, l1)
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
	db = Fn9560(m, l0, da, ck, l4, l5)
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
	cm = Fn10588(m, c+1, cl)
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
	cj = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = cj
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c8 = Fn9560(m, l0, c7, cj, l4, l5)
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
func Fn9806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, l, B, an, C, ao, D, f, ap, E, F, G, H, aq, I, d int32
	var J, ar, as, K, at, L, g, s, h, au, N, O, t, u, P, Q int32
	var av, aw, R, n, S, o, T, U, ax, v, V, ay, W, i, az, X int32
	var Y, Z, aA, w, aa, aB, p, aC, q, aD, aE, ab, aF, ac, aG, x int32
	var j, aH, aI, aJ, aK, ad, aL, aM, aN, aO, ae, aP, aQ, aR, c, aS int32
	var af, ag, ah, aT, y, ai, aU, aV, k, aj, aW, aX, z, A, aY, ak int32
	var aZ, e, a0, a1, a2, a3, al, a4, r, a5, a6, a7, a8 int32
	var a9, ba, bb int64
	_, _, _ = aJ, aM, a7
	am = m.G0
	l = am - 16
	m.G0 = l
	B = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != B {
		goto i
	}
	f = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto j
	}
	E = 1
	F = 9
	G = f
	H = 18
k:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if d == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	s = I - 12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if g != h {
		goto m
	}
	v = L
	V = g
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V != ay {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W < 16 {
		goto d
	}
	i = W + v
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&65280 == 0 {
		p = i
		goto f
	}
	if X&255 == 10 {
		goto o
	}
	w = i
p:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
	p = w
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a9
	goto b
i:
	C = 1
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		D = 0
		E = D
		F = B
		G = 0
		H = D
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J != 0 {
		goto q
	}
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4470(m, K, 8425164, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[162]))
	if ar == as {
		goto b
	}
	goto r
s:
	a6 = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	a7 = Fn506(m, a6, 8496625, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aE == ab {
		x = q
		goto g
	}
	if q != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	ac = Fn4503(m, ab+88, aD)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = aG
g:
	j = x
w:
	if j == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&16 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ad == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		goto y
	}
h:
	aM = 12716212
	aN = *(*int32)(unsafe.Add(a, _consts[77]))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[77])) = aO
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	m.StepsLeft = b - 1
	c = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ae, aP, 0, d+8, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = aN
	if c != l {
		goto z
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 10 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj - 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ak&65280 == 0 {
		e = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	e = c
c:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	goto b
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if au&1 != 0 {
		goto B
	}
	R = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(n == h)
	if n == h {
		o = S
		goto e
	}
	if n != 0 {
		R = n
		goto C
	}
	o = S
e:
	T = o
D:
	if T == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+16))
	v = U
	V = ax
	goto n
B:
	N = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if N == 0 {
		goto E
	}
	O = N + 1
	t = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O - 1
	P = 0
	Q = base.B2i32(u != P)
	if u == P {
		o = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != h {
		O = u
		t = t + 4
		goto F
	}
	o = Q
	goto e
E:
	T = 0
	goto D
o:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if aA == 0 {
		p = Z
		goto f
	}
	w = Z
	goto p
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a2 = Fn4423(m, j, 0, a1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	r = 0
	m.StepsLeft = b - 1
	Fn3205(m, a2, al, a4, l1, r, r, r, r)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aF&4 != 0 {
		x = q
		goto g
	}
	goto u
v:
	j = 0
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	aJ = Fn506(m, aI, 8451061, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af&65280 == 0 {
		e = c
		goto c
	}
	if af&255 == 10 {
		goto G
	}
	y = c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU + 1
	e = y
	goto c
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aT == 0 {
		e = ah
		goto c
	}
	y = ah
	goto H
A:
	ba = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn9949(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, aA, I, l, X, aB, aC, aD, aE, Y, n, J, v, aF, aG int32
	var aH, Z, d, aa, ab, aI, aJ, ac, aK, ad, aL, aM, aN, w, x, K int32
	var ae, L, aO, N, aP, aQ, af, aR, O, ag, ah, s, o, g, y, aS int32
	var z, P, A, aT, B, Q, C, aU, ai, D, R, E, aV, aj, h, i int32
	var t, aW, F, S, aX, ak, al, am, an, T, ao, U, p, q, G, ap int32
	var aY, aq, ar, as, aZ, a0, at, a1, au, a2, a3, a4, a5, H, a6, a7 int32
	var a8, a9, av, ba, bb, bc, bd, be, bf, V, W, bg, e, j, bh, bi int32
	var bj, u, bk, bl, r, bm, aw, ax, ay, az, bn, bo, bp, k int32
	_, _ = aP, a7
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	Fn9943(m, f+-12)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[163]))
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	X = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	if X&65280 != 0 {
		goto j
	}
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Y = 0
	n = aE
	J = aD
	v = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4647(m, f+-32)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1918(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if V != 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	k = bp
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	goto k
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aF&4 != 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Z = aH
	d = aG
	aa = v
	ab = n + 24
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aI == 0 {
		goto e
	}
	if d == 0 {
		goto q
	}
	ac = 0
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if aK != 10 {
		w = ac
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[163]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if aL != 7 {
		w = ac
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	aN = Fn4503(m, aM, d)
	a = m.M
	b = m.StepsLeft
	w = aN
f:
	if w == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if K != 0 {
		goto r
	}
	N = x
s:
	m.StepsLeft = b - 1
	aP = Fn5011(m, f+-8, N, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	O = N
	ag = af
	ah = aR
t:
	s = d + 16
	if x != 0 {
		goto u
	}
v:
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = 0
	if base.B2i32(s&3 == y)|base.B2i32(g == y) == y {
		goto w
	}
	h = s
	i = g
	t = base.B2i32(g != y)
d:
	if t == 0 {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(124 == aW)|base.B2i32(uint32(i) < 4) == 0 {
		goto x
	}
	ao = h
	U = i
y:
	if U == 0 {
		goto g
	}
	p = ao
	q = U
c:
	G = p
	ap = q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 124 == aY {
		goto A
	}
	aq = 1
	ar = ap - aq
	if ar != 0 {
		G = G + aq
		ap = ar
		goto z
	}
g:
	as = 0
B:
	if as != 0 {
		goto C
	}
	H = O + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(a6) <= uint32(H) {
		goto D
	}
	av = o
E:
	ba = 124
	*(*uint8)(unsafe.Add(a, uint32(av+H+15))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = H
	m.StepsLeft = b - 1
	Fn1909(m, f+-8, w, f+-12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
e:
	Y = d
	n = ab
	J = J - 1
	v = aa
	goto l
o:
	Z = v
	d = Y
	aa = v + 1
	ab = n + 16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8603306, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
r:
	ae = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ae + x
	aO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(L) < uint32(aO) {
		O = L
		ag = K
		ah = ae
		goto t
	}
	N = L
	goto s
u:
	base.MemoryCopy(m, ag+ah+16, s, x)
	goto v
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aS == 124 {
		goto F
	}
	z = g - 1
	P = 0
	A = d + 17
	if base.B2i32(A&3 == P)|base.B2i32(z == P) != 0 {
		h = A
		i = z
		t = base.B2i32(z != P)
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aT == 124 {
		p = A
		q = z
		goto c
	}
	B = g - 2
	Q = 0
	C = d + 18
	if base.B2i32(C&3 == Q)|base.B2i32(B == Q) != 0 {
		h = C
		i = B
		t = base.B2i32(B != Q)
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU == 124 {
		p = C
		q = B
		goto c
	}
	ai = 3
	D = g - ai
	R = 0
	E = d + 19
	if base.B2i32(E&ai == R)|base.B2i32(D == R) != 0 {
		h = E
		i = D
		t = base.B2i32(D != R)
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aV == 124 {
		p = E
		q = D
		goto c
	}
	aj = g - 4
	h = d + 20
	i = aj
	t = base.B2i32(aj != 0)
	goto d
F:
	p = s
	q = g
	goto c
x:
	F = h
	S = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = aX ^ 2088533116
	al = -2139062144
	if (16843008-ak|ak)&al != al {
		p = F
		q = S
		goto c
	}
	am = 4
	an = F + am
	T = S - am
	if 3 < uint32(T) {
		F = an
		S = T
		goto G
	}
	ao = an
	U = T
	goto y
A:
	as = G
	goto B
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aZ&64 != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	at = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	au = 0
	m.StepsLeft = b - 1
	Fn10345(m, au, 2, 8715225, f+-48)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, f+-32)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1918(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = au
	goto b
D:
	m.StepsLeft = b - 1
	a7 = Fn5011(m, f+-8, H, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = a9
	goto E
n:
	W = 0
	bg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*uint8)(unsafe.Add(a, uint32(V+bg)+16)) = uint8(W)
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e == W {
		k = W
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bh) <= uint32(j) {
		goto H
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bi&64 != 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	u = Fn4983(m, e, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bl & -513
	k = u
	goto b
H:
	k = e
	goto b
i:
	m.StepsLeft = b - 1
	r = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) < uint32(aw) {
		goto I
	}
	ax = aw
J:
	ay = ax + 1
	if ay != 0 {
		goto K
	}
L:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bn&64 != 0 {
		k = r
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo - 1
	k = r
	goto b
I:
	ax = j
	goto J
K:
	az = 16
	base.MemoryCopy(m, r+az, e+az, ay)
	goto L
}
func Fn9999(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, d, h, e, i, o, j, z, p, V, q, W, X, A, Y int32
	var B, r, C, D, k, Z, aa, ab, ac, E, ad, F, G, H, s, l int32
	var I, t, ae, u, af, ag, J, ah, K, v, L, N, n, ai, aj, ak int32
	var al, O, am, P, w, an, ao, x, ap, aq, ar, as, f, at, au, Q int32
	var av, aw, y, ax, ay, az, R, aA, g, aB, aC, S, aD, aE, aF, aG int32
	var T int64
	_, _, _, _ = W, aa, af, aj
	U = m.G0
	b = U - 96
	m.G0 = b
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	d = 0
	h = -128
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	if H == 0 {
		w = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if s == 0 {
		w = d
		goto b
	}
	m.StepsLeft = c - 1
	l = Fn10596(m, s)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto g
	}
	u = l
h:
	m.StepsLeft = c - 1
	af = Fn5011(m, b+88, u, 0)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = J
	v = u
	L = ah
i:
	if l != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = v
	n = v + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(ai) <= uint32(n) {
		goto l
	}
	O = N
m:
	am = 32
	*(*uint8)(unsafe.Add(a, uint32(O+n+15))) = uint8(am)
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	w = P
b:
	d = w
	h = h + 4
	goto e
n:
	m.StepsLeft = c - 1
	Fn1393(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8408856
	m.StepsLeft = c - 1
	Fn1396(m, 2, b - -64)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8550114
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8439356
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+32)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8550114
	*(*int32)(unsafe.Add(a, uint32(b))) = 8439325
	m.StepsLeft = c - 1
	Fn1396(m, 2, b)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
r:
	m.StepsLeft = c - 1
	Fn1395(m)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1449(m, l0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.G0 = b + 96
	m.StepsLeft = c
	return
f:
	e = 0
	i = -384
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	if o != 0 {
		goto t
	}
	G = e
u:
	e = G
	i = i + 12
	goto s
t:
	m.StepsLeft = c - 1
	j = Fn10596(m, o)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto v
	}
	q = j
w:
	m.StepsLeft = c - 1
	W = Fn5011(m, b+80, q, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	r = q
	C = Y
x:
	if j != 0 {
		goto y
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	k = r + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(Z) <= uint32(k) {
		goto A
	}
	E = D
B:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(E+k+15))) = uint8(ad)
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	G = F
	goto u
v:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = z + j
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(p) < uint32(V) {
		B = e
		r = p
		C = z
		goto x
	}
	q = p
	goto w
a:
	m.StepsLeft = c
	return
y:
	base.MemoryCopy(m, B+C+16, o, j)
	goto z
A:
	m.StepsLeft = c - 1
	aa = Fn5011(m, b+80, k, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = ac
	goto B
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = I + l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(t) < uint32(ae) {
		K = d
		v = t
		L = I
		goto i
	}
	u = t
	goto h
j:
	base.MemoryCopy(m, K+L+16, s, l)
	goto k
l:
	m.StepsLeft = c - 1
	aj = Fn5011(m, b+88, n, 0)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	O = al
	goto m
o:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ap)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8439356
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 16
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+48)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto p
C:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = au - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4930(m, f)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto D
q:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(y+ax)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8439325
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + R
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+R)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto r
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aB&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aC - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4930(m, g)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto F
}
func Fn10097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, a5, h, aq, v, a6, F, a7, ar, as, i, at, G, w, au, c int32
	var av, aw, H, a8, a9, n, ax, ba, bb, bc, o, j, ay, I, az, bd int32
	var J, be, bf, aA, bg, bh, aB, K, aC, aD, aE, p, L, N, aF, aG int32
	var aH, O, bi, aI, aJ, aK, aL, e, P, Q, bj, R, S, T, aM, bk int32
	var aN, q, U, bl, V, W, X, aO, bm, aP, r, Y, bn, x, aQ, bo int32
	var aR, bp, aS, bq, y, k, l, br, Z, bs, aa, ab, ac, aT, bt, aU int32
	var s, ad, bu, z, aV, bv, aW, bw, aX, bx, A, by, ae, bz, bA, bB int32
	var bC, af, B, aY, bD, f, g, ag, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var t, bM, ah, ai, aj, bN, bO, d, C, bP, ak, bQ, al, am, an, aZ int32
	var bR, a0, u, ao, bS, D, a1, bT, a2, bU, a3, bV, E, bW, bX, a4 int32
	var bY int32
	ap = 0
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aq - 4 {
	case 0, 2:
		i = l1
		at = aq
		G = l1 + 8
		w = ap
		au = ap
		goto u
	default:
	}
	m.StepsLeft = b - 1
	v = Fn4668(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	F = 6
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = int32(uint32(a7&64) >> (uint(F) % 32))
	if ar != 0 {
		goto v
	}
	as = 262
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	i = h
	at = F
	G = h + 8
	w = v
	au = ar
u:
	c = l0 - 72
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != 0 {
		goto x
	}
y:
	H = 0
	m.StepsLeft = b - 1
	Fn4470(m, H, 8576524, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	n = H
	ax = a9
z:
	if ax&255 != 4 {
		o = l2
		j = n
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	switch ba - 2 {
	case 0:
		goto A
	case 1:
		o = l2
		j = n
		goto k
	default:
	}
	o = 0
	j = n
k:
	ay = 1
	I = l0 - 56
	az = l0 - 44
	bd = *(*int32)(unsafe.Add(a, uint32(az)))
	switch bd - 2 {
	case 0:
		aB = o
		K = j
		aC = 0
		aD = ay
		goto p
	case 1:
		goto B
	default:
	}
	m.StepsLeft = b - 1
	J = Fn10029(m, c, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)+44))
	aE = o
	p = J
	L = bf
	N = ay
C:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if O == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aI = bi + 1
	if aI == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aI
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE == 1 {
		goto D
	}
	if aJ != 4 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	if bA == 2 {
		goto F
	}
	af = p
G:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bD != 0 {
		goto H
	}
	if B != 0 {
		ai = aY
		goto I
	}
	ah = af
q:
	ai = ah
I:
	if ai == 0 {
		goto b
	}
	aj = ai
r:
	m.StepsLeft = b - 1
	Fn10105(m, aj)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
b:
	if au|base.B2i32(i != h) != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = bX - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, w)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
v:
	as = F
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		n = aw
		ax = at
		goto z
	}
	goto y
A:
	m.StepsLeft = b - 1
	bb = Fn10029(m, c, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = 0
	j = bb
	goto k
p:
	if K == 0 {
		goto b
	}
	aE = aB
	p = K
	L = aC
	N = aD
	goto C
B:
	m.StepsLeft = b - 1
	aA = Fn10029(m, c, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = 1
	K = aA
	aC = aA
	aD = base.B2i32(bh == 0)
	goto p
E:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = bO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bP == 3 {
		d = C
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bQ + 16
	if ak == al {
		goto J
	}
	if ak == 0 {
		goto K
	}
	if al == 0 {
		goto L
	}
	am = ak
	an = al
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aZ != bR {
		goto N
	}
	a0 = 1
	if aZ != 0 {
		am = am + a0
		an = an + a0
		goto M
	}
	u = 1
e:
	if u == 0 {
		d = C
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ao == 0 {
		goto O
	}
	if D == 0 {
		goto P
	}
Q:
	if bS != 0 {
		goto R
	}
	a2 = 8
S:
	bU = *(*int32)(unsafe.Add(a, uint32(D+a2)))
	if ao != 0 {
		goto T
	}
	a3 = 0
U:
	m.StepsLeft = b - 1
	bV = Fn5025(m, bU, a3)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		E = 1
		goto l
	}
P:
	E = 0
l:
	if E == 0 {
		d = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn10105(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = C
	goto d
D:
	aK = l0 - 48
	aL = l0 - 52
	if aJ != 4 {
		goto V
	}
	k = 0
	l = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if br < k {
		goto b
	}
	if N == 0 {
		goto X
	}
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(aL)))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if ad == 0 {
		goto Z
	}
	if z == 0 {
		goto aa
	}
ab:
	if bu != 0 {
		goto ac
	}
	aW = 8
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(z+aW)))
	if ad != 0 {
		goto ae
	}
	aX = 0
af:
	m.StepsLeft = b - 1
	bx = Fn5025(m, bw, aX)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		A = 1
		goto m
	}
aa:
	A = 0
m:
	if A == 0 {
		ae = k
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by == k {
		goto ag
	}
	ae = k + 1
s:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	k = ae
	l = bz
	goto W
V:
	e = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N == 0 {
		goto ah
	}
ai:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	V = bl + 16
	if U == V {
		goto aj
	}
	if U == 0 {
		goto ak
	}
	if V == 0 {
		goto al
	}
	W = U
	X = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aO != bm {
		goto an
	}
	aP = 1
	if aO != 0 {
		W = W + aP
		X = X + aP
		goto am
	}
	r = 1
f:
	if r == 0 {
		e = P
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Y == 0 {
		goto ao
	}
	if x == 0 {
		goto ap
	}
aq:
	if bn != 0 {
		goto ar
	}
	aR = 8
as:
	bp = *(*int32)(unsafe.Add(a, uint32(x+aR)))
	if Y != 0 {
		goto at
	}
	aS = 0
au:
	m.StepsLeft = b - 1
	bq = Fn5025(m, bp, aS)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		y = 1
		goto o
	}
ap:
	y = 0
o:
	if y == 0 {
		e = P
		goto n
	}
	aj = e
	goto r
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	R = bj + 16
	if Q == R {
		goto av
	}
	if Q == 0 {
		goto aw
	}
	if R == 0 {
		goto ax
	}
	S = Q
	T = R
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aM != bk {
		goto az
	}
	aN = 1
	if aM != 0 {
		S = S + aN
		T = T + aN
		goto ay
	}
	q = 1
g:
	if q == 0 {
		e = P
		goto n
	}
	goto ai
av:
	q = 1
	goto g
aw:
	q = 0
	goto g
ax:
	q = 0
	goto g
az:
	q = 0
	goto g
aj:
	r = 1
	goto f
ak:
	r = 0
	goto f
al:
	r = 0
	goto f
an:
	r = 0
	goto f
ao:
	aQ = 1
	if x == 0 {
		y = aQ
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bo != 0 {
		goto aq
	}
	y = aQ
	goto o
ar:
	aR = 12
	goto as
at:
	aS = Y + 16
	goto au
X:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = bs + 16
	if Z == aa {
		goto aA
	}
	if Z == 0 {
		goto aB
	}
	if aa == 0 {
		goto aC
	}
	ab = Z
	ac = aa
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aT != bt {
		goto aE
	}
	aU = 1
	if aT != 0 {
		ab = ab + aU
		ac = ac + aU
		goto aD
	}
	s = 1
h:
	if s == 0 {
		ae = k
		goto s
	}
	goto Y
aA:
	s = 1
	goto h
aB:
	s = 0
	goto h
aC:
	s = 0
	goto h
aE:
	s = 0
	goto h
Z:
	aV = 1
	if z == 0 {
		A = aV
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bv != 0 {
		goto ab
	}
	A = aV
	goto m
ac:
	aW = 12
	goto ad
ae:
	aX = ad + 16
	goto af
ag:
	aj = l
	goto r
F:
	m.StepsLeft = b - 1
	bB = Fn10029(m, c, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	af = bB
	goto G
H:
	f = af
	g = aY
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	if base.B2i32(f == ag)|base.B2i32(base.B2i32(B < ag)|base.B2i32(g <= B) == ag) != 0 {
		ah = f
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != 1 {
		t = g
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn10030(m, f, bF, bG)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		t = g
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch bI - 1 {
	case 0:
		goto aG
	case 1:
		goto t
	default:
		t = g
	}
i:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f = bM
	g = t
	goto aF
t:
	if B == g {
		goto aH
	}
	t = g + 1
	goto i
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bL = Fn5025(m, bJ, bK+16)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		t = g
		goto i
	}
	goto t
aH:
	ah = f
	goto q
J:
	u = 1
	goto e
K:
	u = 0
	goto e
L:
	u = 0
	goto e
N:
	u = 0
	goto e
O:
	a1 = 1
	if D == 0 {
		E = a1
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bT != 0 {
		goto Q
	}
	E = a1
	goto l
R:
	a2 = 12
	goto S
T:
	a3 = ao + 16
	goto U
}
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = 8635914
	r = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn10588(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[167]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[168]))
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
	bb = Fn10598(m, q, E, C)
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
	i = l0*12 + 11743776
	t = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn10588(m, i, 61)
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
	H = *(*int32)(unsafe.Add(a, _consts[168]))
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
	be = Fn10598(m, i, I, G)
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
	ax = 8666599
	v = 8639947
	w = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn10588(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[169]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[168]))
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
	bh = Fn10598(m, v, N, K)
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
	aZ = 8666599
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8666600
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
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8615497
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
	a4 = *(*int32)(unsafe.Add(a, _consts[172]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn10607(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 11743300
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 11743300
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
	bp = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 29503944
	bo = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
func Fn10519(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, ad, z, ae, aV, i int64
	var af, ag, ah, ai, aj, j, A, B, C, ak, aW, aX, al, D, am, o int64
	var E, F, an, ao, aY, aZ, G, p, H, ap, aq, ar, I, J, K, a0 int64
	var a1, g, h int64
	var a2, b, as, at, au, av, k, aw, ax, ay, az, L, aA, aB, aC, aD int32
	var aE, N, l, aF, aG, aH, aI, aJ, O, n, aK, q, r, aL, aM, P int32
	var aN, aO, s, aP int32
	f = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	t = l4 & 9223372036854775807
	Q = 9223090561878065152
	if t == Q {
		goto i
	}
	as = base.B2i32(uint64(Q) < uint64(t))
j:
	if as != 0 {
		av = 1
		goto k
	}
	if l3|f|(t|0) == 0 {
		goto l
	}
	if 0 <= l4&f {
		goto m
	}
	if l4 == f {
		goto n
	}
	au = base.B2i32(f < l4)
o:
	if au != 0 {
		goto p
	}
	av = base.B2i32(l3^f|(l4^f) != 0)
k:
	k = av
b:
	if k == 0 {
		goto e
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto q
	}
	aw = base.B2i32(uint64(S) < uint64(R))
r:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto s
	}
	ax = base.B2i32(uint64(U) < uint64(T))
t:
	if aw|ax != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto u
	}
e:
	m.StepsLeft = a - 1
	Fn10620(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn10616(m, b, V, W, V, W)
	c = m.M
	a = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(c, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(c, uint32(b)))
	g = aQ
	h = aR
a:
	*(*int64)(unsafe.Add(c, uint32(l0))) = h
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = g
	m.G0 = b + 128
	m.StepsLeft = a
	return
u:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto v
	}
	aB = base.B2i32(uint64(X) < uint64(v))
w:
	if aB != 0 {
		N = aA
		goto f
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto x
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
y:
	if aC != 0 {
		N = aA
		goto f
	}
	if l1|l3|(v|w) == 0 {
		goto z
	}
	if 0 <= d&e {
		goto A
	}
	if d == e {
		goto B
	}
	aE = base.B2i32(e < d)
C:
	if aE != 0 {
		goto D
	}
	N = base.B2i32(l1^l3|(d^e) != 0)
f:
	l = N
c:
	if l <= 0 {
		goto E
	}
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn10620(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) - 120
	ad = ac
	z = aU
G:
	if aK == 0 {
		goto H
	}
	i = l3
	r = aK
	af = e
I:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if r < q {
		goto J
	}
	o = z
	P = q
	E = aj
K:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if F < 0 {
		goto L
	}
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto g
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn10620(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
i:
	as = base.B2i32(l3 != f)
	goto j
l:
	k = 0
	goto b
m:
	if l4 == f {
		goto M
	}
	at = base.B2i32(l4 < f)
N:
	if at != 0 {
		goto O
	}
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
M:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto N
O:
	k = -1
	goto b
n:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto o
p:
	k = -1
	goto b
q:
	aw = base.B2i32(l3 != 0)
	goto r
s:
	ax = base.B2i32(l3 != 0)
	goto t
v:
	aB = base.B2i32(l1 != 0)
	goto w
x:
	aC = base.B2i32(l3 != 0)
	goto y
z:
	l = 0
	goto c
A:
	if d == e {
		goto P
	}
	aD = base.B2i32(d < e)
Q:
	if aD != 0 {
		goto R
	}
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
P:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto Q
R:
	l = -1
	goto c
B:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto C
D:
	l = -1
	goto c
E:
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto S
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
T:
	if aG != 0 {
		O = aF
		goto h
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto U
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
V:
	if aH != 0 {
		O = aF
		goto h
	}
	if l1|l3|(x|y) == 0 {
		goto W
	}
	if 0 <= d&e {
		goto X
	}
	if d == e {
		goto Y
	}
	aJ = base.B2i32(e < d)
Z:
	if aJ != 0 {
		goto aa
	}
	O = base.B2i32(l1^l3|(d^e) != 0)
h:
	n = O
d:
	if n != 0 {
		goto ab
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn10620(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
S:
	aG = base.B2i32(l1 != 0)
	goto T
U:
	aH = base.B2i32(l3 != 0)
	goto V
W:
	n = 0
	goto d
X:
	if d == e {
		goto ac
	}
	aI = base.B2i32(d < e)
ad:
	if aI != 0 {
		goto ae
	}
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
ac:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto ad
ae:
	n = -1
	goto d
Y:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto Z
aa:
	n = -1
	goto d
ab:
	g = l2
	h = l1
	goto a
F:
	q = L
	ad = d
	z = l1
	goto G
H:
	m.StepsLeft = a - 1
	Fn10620(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) - 120
	af = ae
	goto I
J:
	j = z
	aL = q
	A = aj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if 0 <= B {
		goto ag
	}
	al = j
	D = A<<1 | int64(uint64(j)>>63)
ah:
	am = al << 1
	aM = aL - 1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto af
	}
	o = am
	P = r
	E = D
	goto K
ag:
	C = j - i
	if B|C != 0 {
		al = C
		D = B<<1 | int64(uint64(C)>>63)
		goto ah
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn10620(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
g:
	if uint64(p) <= 281474976710655 {
		goto ai
	}
	J = G
	s = P
	K = p
aj:
	aP = ay & 32768
	if s <= 0 {
		goto ak
	}
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
L:
	G = o
	p = E
	goto g
ai:
	H = G
	aN = P
	ap = p
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN - 1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto al
	}
	J = ar
	s = aO
	K = I
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn10620(m, b - -64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
}
func Fn10576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn10574(m, i, l2, l3, d, a+16)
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
	Fn10575(m, F, l2, l3, a+8, r, 0, a+16)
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
	Fn10575(m, s-aC, l2, l3, am, k-u, u, H)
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
	Fn10575(m, s, l2, l3, am, I, J, H)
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
	Fn10574(m, i, l2, l3, d, a+16)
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
	Fn10575(m, i, l2, l3, a+8, d, 0, Z)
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
