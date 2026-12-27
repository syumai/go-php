package p83

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p77"
	"math"
	"unsafe"
)

func Fn152(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, g, i, j, k, d, e, l, n, o, p, q int32
	var b int64
	h = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	m.StepsLeft = c - 1
	g = Fn4957(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = c - 1
	j = Fn4984(m, 1792)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 == d {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o << 2
	p = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if p&1 != 0 {
		goto e
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto d
e:
	m.StepsLeft = c - 1
	Fn74(m, 13430956, 44, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, f, e, u, j, k, v, w, x, l, n, o, g, y int32
	var h, z, A, c, p, B, q, r, C, s, D, E, F int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = t
	i = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = f + u + 3
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w != 1 {
		goto b
	}
	o = j
c:
	g = o << 4
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(y-h) < uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h + g
	c = h
	p = k & -262145
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = B << 4
	if q != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s != 0 {
		d = s
		i = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn4936(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	m.StepsLeft = b
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)+60))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(f) {
		goto i
	}
	n = f
j:
	o = x + j - n
	goto c
i:
	n = l
	goto j
d:
	m.StepsLeft = b - 1
	z = Fn3230(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		p = k | 262144
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	r = 48
	base.MemoryCopy(m, c+r, d+r, q)
	goto g
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var at, b, c, au, V, W, v, w, X, x, Y, Z, d, aa, y, ab int32
	var z, o, ac, A, p, ad, B, q, ae, C, k, af, D, E, g, ag int32
	var F, av, ah, ai, e, aj, G, ak, H, r, al, I, s, am, J, t int32
	var an, K, l, ao, L, N, O, aw, u, P, ap, n, ax, Q, h, ay int32
	var R, i, az, S, j, aA, T, U, aq, ar, as int32
	_, _, _, _ = ax, ay, az, aA
	at = m.G0
	b = at - 16
	m.G0 = b
	m.StepsLeft = f - 1
	c = Fn290(m, 1)
	a = m.M
	f = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	v = V & 1048575
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = int32(uint32(W) >> 20)
	if w != 0 {
		goto f
	}
	x = v
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if Y != 0 {
		goto h
	}
	ai = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e&7 != 0 {
		goto i
	}
	ak = e & 65528
	if ak != 0 {
		goto j
	}
	H = 16
k:
	if ak != 0 {
		goto l
	}
	r = int32(uint32(e) >> 16)
m:
	al = r & 255
	if al != 0 {
		goto n
	}
	I = H | 8
o:
	if al != 0 {
		goto p
	}
	s = int32(uint32(r) >> 8)
q:
	am = s & 15
	if am != 0 {
		goto r
	}
	J = I | 4
s:
	if am != 0 {
		goto t
	}
	t = int32(uint32(s) >> 4)
u:
	an = t & 3
	if an != 0 {
		goto v
	}
	K = J | 2
w:
	if an != 0 {
		goto x
	}
	l = int32(uint32(t) >> 2)
y:
	if l&1 != 0 {
		L = l
		N = K
		goto a
	}
	if l == 0 {
		goto z
	}
	ao = 1
	L = int32(uint32(l) >> (uint(ao) % 32))
	N = K + ao
a:
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	u = O + 32
	P = 1
A:
	if w != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - 1074
	ap = 16
	n = *(*int32)(unsafe.Add(a, uint32(P<<2+c+ap)))
	ax = base.B2i32(uint32(n) < 65536)
	if uint32(n) < 65536 {
		goto C
	}
	Q = 0
D:
	if uint32(n) < 65536 {
		goto E
	}
	h = n
F:
	ay = base.B2i32(uint32(h) < 16777216)
	if uint32(h) < 16777216 {
		goto G
	}
	R = Q
H:
	if uint32(h) < 16777216 {
		goto I
	}
	i = h
J:
	az = base.B2i32(uint32(i) < 268435456)
	if uint32(i) < 268435456 {
		goto K
	}
	S = R
L:
	if uint32(i) < 268435456 {
		goto M
	}
	j = i
N:
	aA = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto O
	}
	T = S
P:
	if uint32(j) < 1073741824 {
		goto Q
	}
	U = j
R:
	if uint32(U) < 1073741824 {
		goto S
	}
	aq = T + 1
T:
	if U < 0 {
		goto U
	}
	ar = aq
V:
	as = P<<5 - ar
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	m.G0 = b + 16
	m.StepsLeft = f
	return c
e:
	m.StepsLeft = f
	return 0
f:
	X = v | 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	x = X
	goto g
h:
	Z = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d&7 != 0 {
		goto X
	}
	ab = d & 65528
	if ab != 0 {
		goto Y
	}
	z = 16
Z:
	if ab != 0 {
		goto aa
	}
	o = int32(uint32(d) >> 16)
ab:
	ac = o & 255
	if ac != 0 {
		goto ac
	}
	A = z | 8
ad:
	if ac != 0 {
		goto ae
	}
	p = int32(uint32(o) >> 8)
af:
	ad = p & 15
	if ad != 0 {
		goto ag
	}
	B = A | 4
ah:
	if ad != 0 {
		goto ai
	}
	q = int32(uint32(p) >> 4)
aj:
	ae = q & 3
	if ae != 0 {
		goto ak
	}
	C = B | 2
al:
	if ae != 0 {
		goto am
	}
	k = int32(uint32(q) >> 2)
an:
	if k&1 != 0 {
		D = k
		E = C
		goto c
	}
	if k == 0 {
		goto ao
	}
	af = 1
	D = int32(uint32(k) >> (uint(af) % 32))
	E = C + af
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	g = E
d:
	ag = int32(uint32(x) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	if ag != 0 {
		goto ap
	}
	F = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto ar
	}
	ah = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av | ah
	u = g
	P = F
	goto A
ao:
	g = 32
	goto d
X:
	if d&1 != 0 {
		goto at
	}
	aa = 2
	if d&aa != 0 {
		goto au
	}
	y = aa
av:
	D = int32(uint32(d) >> (uint(y) % 32))
	E = y
	goto c
at:
	g = 0
	goto d
au:
	y = 1
	goto av
Y:
	z = 0
	goto Z
aa:
	o = d
	goto ab
ac:
	A = z
	goto ad
ae:
	p = o
	goto af
ag:
	B = A
	goto ah
ai:
	q = p
	goto aj
ak:
	C = B
	goto al
am:
	k = q
	goto an
ap:
	F = 2
	goto aq
ar:
	ah = x << (uint(32-g) % 32)
	goto as
z:
	O = 32
	goto b
i:
	if e&1 != 0 {
		goto aw
	}
	aj = 2
	if e&aj != 0 {
		goto ax
	}
	G = aj
ay:
	L = int32(uint32(e) >> (uint(G) % 32))
	N = G
	goto a
aw:
	O = 0
	goto b
ax:
	G = 1
	goto ay
j:
	H = 0
	goto k
l:
	r = e
	goto m
n:
	I = H
	goto o
p:
	s = r
	goto q
r:
	J = I
	goto s
t:
	t = s
	goto u
v:
	K = J
	goto w
x:
	l = t
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + w - 1075
	as = 53 - u
	goto W
C:
	Q = ap
	goto D
E:
	h = n << 16
	goto F
G:
	R = Q | 8
	goto H
I:
	i = h << 8
	goto J
K:
	S = R | 4
	goto L
M:
	j = i << 4
	goto N
O:
	T = S | 2
	goto P
Q:
	U = j << 2
	goto R
S:
	aq = 32
	goto T
U:
	ar = T
	goto V
}
func Fn352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, I, r, s, g, h, t, u, J, K, v, d, w, e, x int32
	var i, y, L, z, N, O, A, B, P, j, C, k, D, E, Q, R int32
	var S, T, l, f, n, F, U, G, V, W, o, X, H, Y, Z, aa int32
	var c int32
	p = 1
	if l0 == l1 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q&8 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	if q&131072 == 0 {
		goto g
	}
	z = i
h:
	m.StepsLeft = a - 1
	N = Fn352(m, z, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		c = p
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if A == 0 {
		goto i
	}
	B = 4
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if P&B != 0 {
		goto j
	}
	l = A
	f = 0
	n = B
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = base.B2i32(uint32(f) < uint32(l))
	if uint32(l) <= uint32(f) {
		c = F
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	G = U + n
	V = *(*int32)(unsafe.Add(b, uint32(G-4)))
	W = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	o = Fn3214(m, V, W, 1152)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	H = 0
	if base.B2i32(o == H)|base.B2i32(l0 == o) == H {
		goto l
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	l = aa
	f = f + 1
	n = n + 8
	goto k
a:
	m.StepsLeft = a
	return c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if I&1 != 0 {
		goto m
	}
	v = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(v)+8))
	w = base.B2i32(d == l1)
	if d == l1 {
		e = w
		goto c
	}
	if d != 0 {
		v = d
		goto n
	}
	e = w
c:
	x = e
o:
	c = x
	goto a
m:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if r == 0 {
		goto p
	}
	s = r + 1
	g = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s - 1
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		e = u
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+g)))
	if K != l1 {
		s = h
		g = g + 4
		goto q
	}
	e = u
	goto c
p:
	x = 0
	goto o
g:
	m.StepsLeft = a - 1
	y = Fn3214(m, i, 0, 1152)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	z = y
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	j = 0
	C = -1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = C + 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	E = base.B2i32(uint32(k) < uint32(D))
	if uint32(D) <= uint32(k) {
		c = E
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	m.StepsLeft = a - 1
	S = Fn352(m, R, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		j = j + 4
		C = k
		goto r
	}
	c = E
	goto a
l:
	m.StepsLeft = a - 1
	Y = Fn352(m, o, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		c = F
		goto a
	}
	goto e
	goto e
}
func Fn426(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, g, h, u, i, d, v, j, w, x, k, l, n, o int32
	var y, p, q, z, e, A, r, B, C, D, E, s, F int32
	_ = C
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto g
	}
	if g == 0 {
		goto c
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn704(m, d, c+12, c+8, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
	k = 9
	l = d
	n = j
	o = 28
k:
	m.StepsLeft = b - 1
	Fn673(m, k, n, 0, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = s
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e+16, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if E == 0 {
		goto b
	}
	goto d
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = A
	goto e
f:
	if e != 0 {
		goto l
	}
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = z
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	s = q
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = p
	goto f
g:
	h = 1
	m.StepsLeft = b - 1
	Fn672(m, 0, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		i = 0
		k = h
		l = i
		n = f
		o = i
		goto k
	}
a:
	m.StepsLeft = b
	return
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, J, k, ae, l, n, o, K, L, N, p, O, q int32
	var f, P, r, af, s, t, u, Q, R, S, v, T, w, g, U, x int32
	var ag, y, z, A, V, W, X, B, Y, C, h, Z, D, ah, E, F int32
	var G, aa, ab, ac, H, ad, I, c int32
	d = l2 + 16
	i = l1
	j = l0 + 12
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto b
	}
	P = 1
	if f == l2 {
		c = P
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if r != af {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto c
	}
	t = f + 16
	u = d
	Q = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if R == S {
		goto m
	}
	w = R - S
c:
	if w == 0 {
		c = P
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	U = 1
	if g == l2 {
		c = U
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if x != ag {
		goto d
	}
	y = 0
	if x == y {
		C = y
		goto e
	}
	z = g + 16
	A = d
	V = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if W == X {
		goto o
	}
	C = W - X
e:
	if C == 0 {
		c = U
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto f
	}
	Z = 1
	if h == l2 {
		c = Z
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if D != ah {
		goto f
	}
	E = 0
	if D == E {
		I = E
		goto g
	}
	F = h + 16
	G = d
	aa = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ab == ac {
		goto q
	}
	I = ab - ac
g:
	if I == 0 {
		c = Z
		goto a
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
k:
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if e == 0 {
		goto h
	}
	J = 1
	if l2 == e {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k != ae {
		goto h
	}
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = e + 16
	o = d
	K = k
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L == N {
		goto s
	}
	q = L - N
i:
	if q == 0 {
		c = J
		goto a
	}
h:
	i = i - 1
	j = j + 4
	goto j
s:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto r
	}
	q = l
	goto i
m:
	v = 1
	T = Q - v
	if T != 0 {
		t = t + v
		u = u + v
		Q = T
		goto l
	}
	w = s
	goto c
o:
	B = 1
	Y = V - B
	if Y != 0 {
		z = z + B
		A = A + B
		V = Y
		goto n
	}
	C = y
	goto e
q:
	H = 1
	ad = aa - H
	if ad != 0 {
		F = F + H
		G = G + H
		aa = ad
		goto p
	}
	I = E
	goto g
}
func Fn575(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, g, h, i, j, k, b, l, n, o, p, e, d int32
	switch l0 - 2 {
	case 0:
		b = 248
		goto a
	case 1, 3, 4, 5:
		goto d
	case 2:
		goto e
	case 6:
		goto f
	default:
	}
	switch l0 - 12 {
	case 0:
		goto g
	case 1, 2, 3:
		goto d
	case 4:
		goto h
	default:
	}
	if l0 == 32 {
		goto i
	}
	if l0 == 64 {
		goto j
	}
	if l0 == 128 {
		goto k
	}
	if l0 == 256 {
		goto l
	}
	if l0 == 1022 {
		goto m
	}
	if l0 == 4096 {
		goto n
	}
	if l0 == 16384 {
		goto o
	}
	if l0 == 32768 {
		goto p
	}
	b = 236
a:
	l = *(*int32)(unsafe.Add(c, _consts[8]))
	n = *(*int32)(unsafe.Add(c, uint32(l+b)))
	m.StepsLeft = a - 1
	o = Fn580(m, n)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 1
	d = o
c:
	*(*uint16)(unsafe.Add(c, uint32(d)+2)) = uint16(e)
	m.StepsLeft = a
	return d
f:
	b = 244
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = a - 1
	j = Fn586(m, 1)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 15
	d = j
	goto c
k:
	m.StepsLeft = a - 1
	h = Fn586(m, 1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 7
	d = h
	goto c
n:
	m.StepsLeft = a - 1
	f = Fn586(m, 1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 12
	d = f
	goto c
m:
	b = 252
	goto a
l:
	b = 16
	goto a
o:
	b = 232
	goto a
g:
	b = 212
	goto a
j:
	b = 120
	goto a
i:
	b = 220
	goto a
h:
	b = 216
	goto a
e:
	b = 240
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, o, p, g, b, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, f, d int32
	var O, h, P, Q, i, R, j, S, T, U, V, W, X, k int32
	var Y, Z, aa, ab, ac, ad, ae int64
	_ = B
	l = m.G0
	e = l - 160
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&64 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	b = e + 24
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = 13340816
	Y = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Z
	m.StepsLeft = c - 1
	Fn415(m, w, 4)
	a = m.M
	c = m.StepsLeft
	aa = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	x = 13340852
	ab = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	m.StepsLeft = c - 1
	Fn415(m, x, 8)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ac = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ad
	m.StepsLeft = c - 1
	Fn532(m)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 13433708
	ae = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(ae, int64(32))
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	H = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	L = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	m.StepsLeft = c - 1
	f = Fn17670(m, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	d = Fn4984(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if f != 0 {
		goto f
	}
g:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(P)
	m.StepsLeft = c - 1
	Fn650(m, e+8, d)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn4936(m, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if uint32(l2) <= 2 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	U = Fn648(m, 4)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn639(m, e+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, e+8)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = U
k:
	m.G0 = e + 160
	m.StepsLeft = c
	return k
c:
	k = 0
	goto k
d:
	g = 6
	goto e
a:
	m.StepsLeft = c
	return 0
f:
	base.MemoryCopy(m, h, l1, f)
	goto g
h:
	m.StepsLeft = c - 1
	Fn17682(m, d)
	a = m.M
	c = m.StepsLeft
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, _consts[22])) = T
	goto j
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, d, n, g, o, p, q, h, c, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, i, Q, j, R, S, k, T, U, V int32
	var W, X, Y, Z, aa, ab, ac int64
	_ = C
	l = m.G0
	e = l - 160
	m.G0 = e
	m.StepsLeft = b - 1
	f = Fn17670(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if f != 0 {
		goto c
	}
d:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p&64 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	c = e + 24
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	x = 13340816
	W = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = W
	X = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = X
	m.StepsLeft = b - 1
	Fn415(m, x, 4)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Y
	y = 13340852
	Z = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Z
	m.StepsLeft = b - 1
	Fn415(m, y, 8)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	aa = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ab
	m.StepsLeft = b - 1
	Fn532(m)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
	C = 13433708
	ac = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(ac, int64(32))
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = F
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	H = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H
	I = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = J
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = K
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = L
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = N
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = O
	m.StepsLeft = b - 1
	Fn650(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[22])) = 8
	m.StepsLeft = b - 1
	Fn637(m, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if k != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn639(m, e+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, e+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.G0 = e + 160
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, g, l2, f)
	goto d
e:
	h = 6
	goto f
g:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	m.StepsLeft = b - 1
	Fn4936(m, k)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto i
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, h, i, p, e, d, q, r, s, j, k, t, l int32
	var u, v, w, f int32
	var x float64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	g = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto c
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p < i {
		f = i
		goto d
	}
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 6 {
		goto h
	}
	if uint32(e) <= 2 {
		goto i
	}
	if e == 3 {
		goto j
	}
e:
	f = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	f = 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn4726(m, d, c+12, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q - 4 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
l:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	j = 5
	goto f
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	j = 4
	goto f
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	if e == 1 {
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	m.StepsLeft = b - 1
	v = Fn693(m, 8456448, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto e
	}
	goto g
	goto g
}
func Fn717(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, y, o, z, A, p, g, B, c, d, q, C, h int32
	var r, s, D, t, E, u, v, e, f, w, i, x int32
	var F, G int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == j {
		goto a
	}
	l = l0 + 32
	n = k << 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if y&2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	A = *(*int32)(unsafe.Add(a, uint32(z+o)))
	p = A
c:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 1 {
		goto d
	}
	e = g
	f = l
	w = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	i = 16
	x = w - i
	if x != 0 {
		e = e + i
		f = f + i
		w = x
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	p = l1 + 32
	goto c
d:
	c = g
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+q)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if s&65280 != 0 {
		goto g
	}
h:
	t = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = E
	u = 16
	v = c + u
	if v != g+n {
		c = v
		d = d + u
		goto f
	}
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto h
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, e, r, s, c, l, t, G, u, h, n, H, i, I, v, w int32
	var o, x, p, f, g, q, J, K, y, z, A, j, k, L, N, O int32
	var d, B int32
	var C, P, D, Q, E, R int64
	F = m.G0
	e = F - 32
	m.G0 = e
	r = 24
	s = l0 + l1*r
	c = l0
	l = l0 + r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(s) {
		goto c
	}
	m.G0 = e + 32
	m.StepsLeft = a
	return
a:
	B = 24
	c = c + B
	l = l + B
	goto f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(t)+72))
	if G != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	if u == 0 {
		goto a
	}
	h = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h)+12)))
	switch H - 1 {
	case 0, 2:
		goto h
	default:
	}
i:
	h = h + 16
	goto g
h:
	i = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(i) {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(i)))
	v = i + 24
	w = *(*int32)(unsafe.Add(b, uint32(I)+20))
	o = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if x == o {
		j = w
		k = o
		goto b
	}
	p = n + 1
	f = w
	g = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if q == 0 {
		goto l
	}
	if g == q {
		goto d
	}
	m.StepsLeft = a - 1
	J = Fn17569(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn17569(m, q)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto d
	}
	j = f
	k = g
b:
	m.StepsLeft = a - 1
	L = Fn17569(m, k)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	O = Fn17569(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		i = v
		goto j
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+16))
	d = v - 24
	P = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = P
	D = *(*int64)(unsafe.Add(b, uint32(c)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = Q
	E = *(*int64)(unsafe.Add(b, uint32(c)))
	R = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(d))) = E
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = E
	goto c
e:
	j = z
	k = o
	goto b
l:
	j = f
	k = g
	goto b
d:
	y = 1
	z = f + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if A != 0 {
		p = p + y
		f = z
		g = A
		goto k
	}
	goto e
	goto e
}
func Fn943(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var G, H, I, J, j, e, c, f, aE, aF, aG, g, k, aH, K, aI int32
	var L, aJ, aK, aL, N, l, O, n, o, P, Q, R, S, T, p, U int32
	var V, W, aM, X, Y, Z, q, r, aN, aa, d, ab, h, aO, aP, aQ int32
	var i, s, aR, ac, aS, ad, aT, aU, aV, ae, t, af, u, v, ag, ah int32
	var ai, aj, ak, w, al, am, an, aW, ao, ap, aq, x, y, aX, ar, as int32
	var aY, aZ, at, a0, au, av, aw, a1, ax, a2, ay int32
	var az, z, a3, a4, a5, aA, a6, a7, A, B, aB, a8, a9, C, aC, ba int64
	var bb, D, E, aD, bc, bd, F, be, bf, bg, bh int64
	G = 0
	az = 0
	H = l2 + 8
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = I << 3
	j = H + J
	z = l1 - 1
	a3 = base.I64_div_s(z, int64(4))
	a4 = base.I64_div_s(z, int64(-100))
	a5 = base.I64_div_s(z, int64(400))
	aA = (l1*365+a3+a4+a5)*86400 - 62167132800
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if base.B2i32(l1&3 == az) == G {
		f = G
		goto a
	}
	a6 = base.I64_rem_s(l1, int64(100))
	if base.B2i32(a6 == 0) == 0 {
		f = 1
		goto a
	}
	a7 = base.I64_rem_s(l1, int64(400))
	f = base.B2i32(a7 == 0)
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aE - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		B = az
	}
b:
	aB = B
h:
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = aA + aB + a8 - a9
	d = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ab = 0
	aC = 0
	if base.B2i32(l1&3 == aC) == ab {
		h = ab
		goto c
	}
	ba = base.I64_rem_s(l1, int64(100))
	if base.B2i32(ba == 0) == 0 {
		h = 1
		goto c
	}
	bb = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(bb == 0)
c:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		E = aC
	}
d:
	aD = E
l:
	bc = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	F = aD + aA + bc - bd
	if C < F {
		goto m
	}
	at = 8
	*(*int64)(unsafe.Add(a, uint32(j+at))) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = 3
	av = a0 << (uint(au) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+av))) = F
	aw = l2 + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(a1)+44)))
	*(*int64)(unsafe.Add(a, uint32(av+aw+at))) = bg
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(a2)+40)))
	*(*int64)(unsafe.Add(a, uint32(aw+ax<<(uint(au)%32)))) = bh
	ay = ax
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 2
	m.StepsLeft = b
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = (base.I64_extend_i32_u(f&base.B2i32(59 < aa)) + base.I64_extend_i32_s(aa-1)) * 86400
	goto b
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(g < 3)))
	aH = base.I32_div_s(k, int32(400))
	K = base.I32_rem_s(k, int32(100))
	aI = base.I32_div_s(k, int32(-100))
	L = 1
	aJ = base.I32_rem_s(g+9, int32(12))
	aK = base.I32_div_s(base.I32_extend16_s(aJ*26+24), int32(10))
	aL = base.I32_div_s(base.I32_extend8_s(K), int32(4))
	N = 7
	l = base.I32_rem_s(aH+K+aI<<(uint(L)%32)+base.I32_extend16_s(aK+L)+base.I32_extend8_s(aL), N)
	if l < 0 {
		goto o
	}
	O = l
p:
	n = aG - O
	if n < 0 {
		goto q
	}
	o = n
r:
	P = f*48 + 9055120
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= Q {
		goto s
	}
	S = R
t:
	T = S
	p = o * 86400
	U = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = T - 1
	if V == 0 {
		goto v
	}
	W = U + 7
	aM = *(*int32)(unsafe.Add(a, uint32(P+g<<2-4)))
	if W < aM {
		T = V
		p = p + 604800
		U = W
		goto u
	}
v:
	X = g - 1
	Y = 0
	if Y < X {
		goto w
	}
	Z = Y
x:
	q = Z
	r = P
	A = base.I64_extend_i32_s(p)
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		B = A
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	q = q - 1
	r = r + 4
	A = A + base.I64_extend_i32_s(aN*86400)
	goto y
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_s(aF * 86400)
	goto h
o:
	O = l + N
	goto p
q:
	o = n + 7
	goto r
s:
	S = Q
	goto t
w:
	Z = X
	goto x
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = (base.I64_extend_i32_u(h&base.B2i32(59 < ar)) + base.I64_extend_i32_s(ar-1)) * 86400
	goto d
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	aR = base.I32_div_s(s, int32(400))
	ac = base.I32_rem_s(s, int32(100))
	aS = base.I32_div_s(s, int32(-100))
	ad = 1
	aT = base.I32_rem_s(i+9, int32(12))
	aU = base.I32_div_s(base.I32_extend16_s(aT*26+24), int32(10))
	aV = base.I32_div_s(base.I32_extend8_s(ac), int32(4))
	ae = 7
	t = base.I32_rem_s(aR+ac+aS<<(uint(ad)%32)+base.I32_extend16_s(aU+ad)+base.I32_extend8_s(aV), ae)
	if t < 0 {
		goto z
	}
	af = t
A:
	u = aQ - af
	if u < 0 {
		goto B
	}
	v = u
C:
	ag = h*48 + 9055120
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai <= ah {
		goto D
	}
	aj = ai
E:
	ak = aj
	w = v * 86400
	al = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = ak - 1
	if am == 0 {
		goto G
	}
	an = al + 7
	aW = *(*int32)(unsafe.Add(a, uint32(ag+i<<2-4)))
	if an < aW {
		ak = am
		w = w + 604800
		al = an
		goto F
	}
G:
	ao = i - 1
	ap = 0
	if ap < ao {
		goto H
	}
	aq = ap
I:
	x = aq
	y = ag
	D = base.I64_extend_i32_s(w)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		E = D
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	x = x - 1
	y = y + 4
	D = D + base.I64_extend_i32_s(aX*86400)
	goto J
j:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = base.I64_extend_i32_s(aP * 86400)
	goto l
z:
	af = t + ae
	goto A
B:
	v = u + 7
	goto C
D:
	aj = ah
	goto E
H:
	aq = ao
	goto I
m:
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(j+8))) = F
	as = l2 + J
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aY)+44)))
	*(*int64)(unsafe.Add(a, uint32(as)+56)) = be
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+40)))
	*(*int64)(unsafe.Add(a, uint32(as - -64))) = bf
	ay = I
	goto n
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, d, j, w, k, x, l, y, n, o, p, q, z, c, A int32
	var B, C, D, E, r, s, e, f, t, F, g, G, H, I, J, K int32
	var L, u, N, O int32
	var h, P int64
	_ = N
	i = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto e
	}
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 7 {
		goto f
	}
	n = 9
	o = l
	p = 6
	q = 1
g:
	m.StepsLeft = b - 1
	Fn673(m, n, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn718(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if D == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if E == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 999999999 < uint32(e) {
		goto a
	}
	f = c - 16
	h = base.I64_extend_i32_u(s)
	if 9223372035 < uint64(h) {
		goto h
	}
	if 999999999 < uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	t = 0
	F = (base.B2i32(e != t) | base.B2i32(h != 0)) & base.B2i32(r == 3)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(F)
	g = t
d:
	if g != 0 {
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2147483648 <= uint64(P) {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if I == base.B2i32(J == 3) {
		goto c
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 16
	u = 0
	m.StepsLeft = b - 1
	N = Fn528(m, u, u, 8453616, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
e:
	k = 1
	m.StepsLeft = b - 1
	Fn672(m, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = j
		o = i
		p = i
		q = 0
		goto g
	}
b:
	m.StepsLeft = b
	return
h:
	g = 10
	goto d
i:
	g = 11
	goto d
j:
	m.StepsLeft = b - 1
	Fn1007(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
k:
	m.StepsLeft = b - 1
	Fn1008(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1048(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, e, g, l, h, f, n, o, u, i, v, p, w, c, d, x int32
	var j, q, r, s, y, z int32
	var k, A, B int64
	var C, D float64
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = t + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e-1))))
	l = 58
	if base.B2i32(g == l)|base.B2i32(g == 46)|base.B2i32(245 < uint32((g-l)&255)) == 0 {
		goto c
	}
	h = g
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(base.B2i32(h == 46)|base.B2i32(h == 58) == n)&base.B2i32(9 < uint32((h-48)&255)) == n {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn4992(m, 1, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = f - 1
	if p != 0 {
		goto f
	}
g:
	w = m.G0
	c = w - 128
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	d = c + 16
	k = 0
	*(*int64)(unsafe.Add(b, uint32(d)+88)) = k
	x = *(*int32)(unsafe.Add(b, uint32(d)+40))
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int64)(unsafe.Add(b, uint32(d)+96)) = base.I64_extend_i32_s(x - j)
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(q-j) <= k) != 0 {
		goto h
	}
	r = j + base.I32_wrap_i64(k)
i:
	*(*int32)(unsafe.Add(b, uint32(d)+84)) = r
	s = 1
	m.StepsLeft = a - 1
	Fn1033(m, c, d, s, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(c)))
	B = *(*int64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn17697(m, A, B)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 128
	m.StepsLeft = a - 1
	Fn4936(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17598(m, float64(10), base.F64_convert_i32_s(7-f))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_trunc_sat_f64_s(base.F64_mul(C, D))
c:
	if g == 0 {
		m.StepsLeft = a
		return -9999999
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	e = e + 1
	goto b
e:
	o = e + f
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = u
	f = f + 1
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, i, e, p)
	goto g
h:
	r = q
	goto i
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, A, c, j, k, B, e, C, D, l, n, E, f, g, F, G int32
	var o, H, I, p, q, r, s, t, u, v, J, K, d, L, h, N int32
	var w, O, x, P, Q, y int32
	var R, S, z int64
	i = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn690(m, e, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	p = e
	q = l
	r = 4
h:
	s = 9
	t = r
	u = p
	v = q
i:
	m.StepsLeft = a - 1
	Fn673(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	O = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	x = Fn1112(m, f+16, O, base.I64_extend_i32_s(w), l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	Q = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if Q&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto j
m:
	N = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = N
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	w = h
	goto c
e:
	K = m.G0
	d = K - 16
	m.G0 = d
	m.StepsLeft = a - 1
	L = Fn17487(m, d)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto n
	}
	S = *(*int64)(unsafe.Add(b, uint32(d)))
	z = S
o:
	m.G0 = d + 16
	h = base.I32_wrap_i64(z)
	goto d
f:
	k = 1
	m.StepsLeft = a - 1
	Fn672(m, k, 2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		s = k
		t = 0
		u = i
		v = i
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	if j == 1 {
		goto e
	}
	g = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto p
	}
	o = 2
	m.StepsLeft = a - 1
	H = Fn697(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	p = g
	q = o
	r = 1
	goto h
g:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	f = D
	goto b
p:
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	h = G
	goto d
n:
	m.StepsLeft = a - 1
	R = Fn17491(m, 0)
	b = m.M
	a = m.StepsLeft
	z = R
	goto o
k:
	y = 6
	goto l
}
func Fn1122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, c, y, k, z, d, A, B, l, C, D, e, E, F, n int32
	var G, H, f, I, o, p, J, K, L, g, q, h, i, r, s, t int32
	var u, N int32
	var v, w, O int64
	j = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 3 {
		goto e
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	C = Fn697(m, d, c+12, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		h = d
		i = l
		goto b
	}
g:
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto h
	}
	n = 2
	m.StepsLeft = b - 1
	G = Fn697(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		h = e
		i = n
		goto b
	}
i:
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto j
	}
	p = 3
	m.StepsLeft = b - 1
	J = Fn697(m, f, c+4, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = f
		i = p
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = L
k:
	if 4294934529 <= uint32(g-32768) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn673(m, t, s, u, u, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
e:
	k = 3
	m.StepsLeft = b - 1
	Fn672(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		r = j
		s = j
		t = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	r = h
	s = i
	t = 9
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	g = o
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
l:
	v = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	w = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(uint64(v-13) < 18446744073709551604)|base.B2i32(w <= 0) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	O = Fn966(m, base.I64_extend_i32_u(g), v)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(w <= O)
p:
	if q != 0 {
		goto n
	}
	goto m
o:
	q = 0
	goto p
}
func Fn1179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, d, j, k, l, f, n, o, p, g, c, q, r, s, t int32
	var u, h, v, w, x, y, z, A int32
	var B int64
	i = m.G0
	e = 16
	d = i - e
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	if k == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	n = Fn711(m, j, f, 8802259, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	f = l0 + e
	goto d
b:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn1138(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch t - 1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + A*3600
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
h:
	B = *(*int64)(unsafe.Add(a, uint32(c)+176))
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	h = Fn953(m, B, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b - 1
	Fn986(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, u, j, v, d, w, x, k, y, z, e, A, B, l int32
	var C, D, f, E, F, n, G, H, g, h, o, p, q, r, I, J int32
	var s, K, L, N, O, P int32
	i = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 3 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	y = Fn697(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = k
		goto b
	}
f:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	l = 2
	m.StepsLeft = b - 1
	C = Fn697(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = l
		goto b
	}
h:
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto i
	}
	n = 3
	m.StepsLeft = b - 1
	G = Fn697(m, f, c+4, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	g = f
	h = n
b:
	o = g
	p = h
	q = 9
j:
	r = 0
	m.StepsLeft = b - 1
	Fn673(m, q, p, r, r, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn1071(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1184(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto k
d:
	j = 3
	m.StepsLeft = b - 1
	Fn672(m, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = i
		p = i
		q = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto c
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, q, r, f, g, h, s, t, u, i, j, v, w, x int32
	var y, k, l, z, A, B, C, D, E, d, F, G, n, H, I, o int32
	_ = D
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(e)
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if r == 8 {
		goto c
	}
	h = e
d:
	m.StepsLeft = c - 1
	s = Fn711(m, q, h, 8762131, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	j = i - 8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	l = k - 8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = c - 1
	D = Fn719(m, l1, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	n = Fn1060(m, F, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-16))) = n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if I == 1 {
		goto g
	}
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d-12))) = o
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(o)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	h = l0 + f
	goto d
a:
	m.StepsLeft = c
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = c - 1
	Fn1138(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn1138(m, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 0
	goto h
}
func Fn1396(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, f, o, d, p, g, q, e, r, s, t, u int32
	var v, w, x, y, z, h, A, B, C, D, E, F, i, G, H, I int32
	j = m.G0
	c = j - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if k == 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[40]))
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = x
	m.StepsLeft = a - 1
	Fn1399(m, 1, c - -64)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8573518
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1454(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(b, _consts[40]))
	if G == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	Fn1397(m, 8958794, c+16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if l == 0 {
		goto h
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	o = Fn17670(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn847(m, f, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = d + 16
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(g+q) {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a - 1
	Fn1397(m, 8976624, c+48)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[41]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(s)
	e = e + 1
	goto j
g:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn1397(m, 8969865, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1402(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, b, c, p, q, h, i, j, k, r, s, t, u, e, f, g int32
	var v, l, w, n int32
	o = m.G0
	b = o - 416
	m.G0 = b
	c = b + 26
	p = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(c)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+199)) = uint16(k)
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+263)) = r
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+325)) = h
	switch l0 - 109 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 5:
		goto e
	case 6:
		e = b + 26
		goto a
	case 9:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 286
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 221
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 91
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 26
	m.StepsLeft = d - 1
	t = Fn4452(m, 0, 8505643, b)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	n = t
g:
	m.G0 = b + 416
	m.StepsLeft = d
	return n
a:
	m.StepsLeft = d - 1
	f = Fn17670(m, e)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	g = Fn4984(m, f&-8+24)
	a = m.M
	d = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	l = g + 16
	if f != 0 {
		goto h
	}
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(w)
	n = g
	goto g
e:
	e = b + 156
	goto a
c:
	e = b + 286
	goto a
f:
	e = b + 221
	goto a
d:
	e = b + 91
	goto a
b:
	m.StepsLeft = d
	return 0
h:
	base.MemoryCopy(m, l, e, f)
	goto i
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, e, o, p, q, f, r, g, h, s, t, i, c int32
	var u, d, v int32
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	if j != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	if base.B2i32(l5 == 2)|base.B2i32(l5 == 8)|base.B2i32(l5 == 64) != 0 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn17415(m, h, 8192, 8728254, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = t
f:
	m.StepsLeft = b - 1
	c = Fn4934(m, i+1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(v)
a:
	m.StepsLeft = b
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if k != 0 {
		goto i
	}
j:
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto a
	}
	if base.B2i32(l5 == 2)|base.B2i32(l5 == 8)|base.B2i32(l5 == 64) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[52])) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	f = 262
n:
	*(*int32)(unsafe.Add(a, _consts[50])) = f
	goto a
i:
	m.StepsLeft = b - 1
	Fn4652(m, 13346856)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = 0
		goto j
	}
b:
	m.StepsLeft = b
	return 0
k:
	e = 0
	m.StepsLeft = b - 1
	Fn17415(m, e, 8192, 8728254, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto l
m:
	f = 6
	goto n
c:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	goto a
e:
	i = g
	goto f
g:
	base.MemoryCopy(m, c, l1+16, d)
	goto h
}
func Fn1482(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var x, V, y, W, z, o, X, A, Y, B, C, D, E, Z, i, F int32
	var p, f int32
	var aa, q, j, k, a, G, l, n, H, c, r, I, g, J, K, L float64
	var h, N, O, s, P, Q, R, S, t, b, ab, T, U, u float64
	var v, w int64
	x = 1
	V = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if V != x {
		goto h
	}
	o = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if X == 5 {
		goto i
	}
	A = 1
	m.StepsLeft = d - 1
	q = Fn700(m, o, A)
	e = m.M
	d = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if base.F64_eq(q, q) != 0 {
		j = q
		goto c
	}
	B = A
	C = o
	D = 9
	E = 20
j:
	m.StepsLeft = d - 1
	Fn673(m, D, B, 0, E, C)
	e = m.M
	d = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	k = base.F64_copysign(float64(0.5), j)
	a = base.F64_abs(j)
	v = base.I64_reinterpret_f64(a)
	if uint64(v) <= 4649454526309335039 {
		goto k
	}
	m.StepsLeft = d - 1
	ab = Fn17588(m, base.F64_add(a, float64(-1416.0996898839683)))
	e = m.M
	d = m.StepsLeft
	T = float64(2.247116418577895e+307)
	U = base.F64_mul(base.F64_add(k, k), base.F64_mul(base.F64_mul(ab, T), T))
l:
	u = U
d:
	*(*float64)(unsafe.Add(e, uint32(l1))) = u
	m.StepsLeft = d
	return
h:
	y = 1
	m.StepsLeft = d - 1
	Fn672(m, y, y)
	e = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		z = 0
		B = z
		C = 0
		D = x
		E = z
		goto j
	}
b:
	m.StepsLeft = d
	return
i:
	aa = *(*float64)(unsafe.Add(e, uint32(o)))
	j = aa
	goto c
k:
	w = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if 1078159482 <= uint32(i) {
		goto m
	}
	if uint32(i) < 1071001155 {
		goto n
	}
	if 1072734897 < uint32(i) {
		goto e
	}
	if 0 <= w {
		goto o
	}
	p = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
f:
	H = base.F64_sub(n, l)
	c = H
	f = p
	r = base.F64_sub(base.F64_sub(n, H), l)
p:
	I = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, I)
	J = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	K = base.F64_sub(float64(3), base.F64_mul(J, I))
	L = base.F64_mul(g, base.F64_div(base.F64_sub(J, K), base.F64_sub(float64(6), base.F64_mul(c, K))))
	if f == 0 {
		goto q
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(L, r)), r), g)
	switch f + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	O = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto t
	}
	Q = float64(1)
	R = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto u
	}
	S = base.F64_add(base.F64_sub(c, base.F64_add(h, R)), Q)
v:
	t = base.F64_mul(S, O)
g:
	b = t
a:
	if uint64(v) <= 4607182418800017407 {
		goto w
	}
	u = base.F64_mul(k, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
	goto d
n:
	if uint32(i) < 1016070144 {
		t = a
		goto g
	}
	c = a
	f = 0
	r = float64(0)
	goto p
e:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	G = base.F64_convert_i32_s(F)
	p = F
	l = base.F64_mul(G, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(G, float64(-0.6931471803691238)))
	goto f
m:
	if base.F64_ne(a, a) != 0 {
		t = a
		goto g
	}
	if w < 0 {
		goto x
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
x:
	b = float64(-1)
	goto a
o:
	p = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto f
q:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, L), g))
	goto a
s:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto y
	}
	N = base.F64_sub(c, h)
	b = base.F64_add(base.F64_add(N, N), float64(1))
	goto a
r:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, h), float64(0.5)), float64(-0.5))
	goto a
y:
	b = base.F64_mul(base.F64_sub(h, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
t:
	s = base.F64_add(base.F64_sub(c, h), float64(1))
	if f == 1024 {
		goto z
	}
	P = base.F64_mul(s, O)
A:
	b = base.F64_add(P, float64(-1))
	goto a
z:
	P = base.F64_mul(base.F64_add(s, s), float64(8.98846567431158e+307))
	goto A
u:
	S = base.F64_add(base.F64_sub(Q, R), base.F64_sub(c, h))
	goto v
w:
	if uint64(v) < 4490088828488384512 {
		U = j
		goto l
	}
	u = base.F64_mul(k, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
	goto d
}
func Fn1485(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var s, Q, t, R, u, n, S, v, T, w, x, y, z, U, o, j int32
	var V, p, d, e, W, A, X, B, C, b, D, E, k, F, G, H float64
	var f, I, J, q, K, r, g, L, l, h, N float64
	var O, i, P int64
	s = 1
	Q = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if Q != s {
		goto h
	}
	n = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if S == 5 {
		goto i
	}
	v = 1
	m.StepsLeft = a - 1
	p = Fn700(m, n, v)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if base.F64_eq(p, p) != 0 {
		d = p
		goto d
	}
	w = v
	x = n
	y = 9
	z = 20
j:
	m.StepsLeft = a - 1
	Fn673(m, y, w, 0, z, x)
	c = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	e = base.F64_abs(d)
	O = base.I64_reinterpret_f64(d)
	o = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if 1049 <= uint32(o) {
		goto k
	}
	if 1024 <= uint32(o) {
		goto l
	}
	if uint32(o) < 997 {
		h = e
		goto a
	}
	B = base.F64_mul(d, d)
	C = float64(1)
	b = base.F64_add(e, base.F64_div(B, base.F64_add(base.F64_sqrt(base.F64_add(B, C)), C)))
	D = float64(0)
	i = base.I64_reinterpret_f64(b)
	if i <= 4601133429810003967 {
		goto m
	}
	if uint64(i) <= 9218868437227405311 {
		goto e
	}
	l = b
b:
	h = l
a:
	if O < 0 {
		goto n
	}
	N = h
o:
	*(*float64)(unsafe.Add(c, uint32(l1))) = N
	m.StepsLeft = a
	return
h:
	t = 1
	m.StepsLeft = a - 1
	Fn672(m, t, t)
	c = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		u = 0
		w = u
		x = 0
		y = s
		z = u
		goto j
	}
c:
	m.StepsLeft = a
	return
i:
	V = *(*float64)(unsafe.Add(c, uint32(n)))
	d = V
	goto d
k:
	m.StepsLeft = a - 1
	W = Fn17594(m, e)
	c = m.M
	a = m.StepsLeft
	h = base.F64_add(W, float64(0.6931471805599453))
	goto a
l:
	A = float64(1)
	m.StepsLeft = a - 1
	X = Fn17594(m, base.F64_add(base.F64_add(e, e), base.F64_div(A, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), A))))))
	c = m.M
	a = m.StepsLeft
	h = X
	goto a
f:
	l = L
	goto b
g:
	q = base.F64_div(f, base.F64_add(f, float64(2)))
	K = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	r = base.F64_mul(q, q)
	g = base.F64_mul(r, r)
	L = base.F64_add(base.F64_mul(I, float64(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(q, base.F64_add(K, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), J), K)))
	goto f
e:
	E = float64(1)
	k = base.F64_add(b, E)
	P = base.I64_reinterpret_f64(k)
	j = base.I32_wrap_i64(int64(uint64(P)>>32)) + 614242
	if 1074790399 < uint32(j) {
		goto p
	}
	F = base.F64_sub(b, base.F64_add(k, float64(-1)))
q:
	if uint32(j) <= 1129316351 {
		goto r
	}
	G = float64(0)
s:
	H = base.F64_convert_i32_s(int32(uint32(j)>>20) - 1023)
	f = base.F64_add(base.F64_reinterpret_i64(P&4294967295|base.I64_extend_i32_u(j&1048575+1072079006)<<32), float64(-1))
	I = H
	J = base.F64_add(base.F64_mul(H, float64(1.9082149292705877e-10)), G)
	goto g
m:
	if 13830554455654793216 <= uint64(i) {
		goto t
	}
	if uint32(base.I32_wrap_i64(int64(uint64(i)>>31))) < 2034237440 {
		goto u
	}
	if 13822319959671308288 <= uint64(i) {
		goto e
	}
	f = b
	I = D
	J = D
	goto g
t:
	if base.F64_eq(b, float64(-1)) != 0 {
		L = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	l = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
u:
	l = b
	goto b
p:
	F = base.F64_add(base.F64_sub(b, k), E)
	goto q
r:
	G = base.F64_div(F, k)
	goto s
n:
	N = base.F64_neg(h)
	goto o
}
func Fn1516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, w, h, x, e, y, z, i, A, B, f, C, j, k int32
	var D, E, l, n, o, p, q, r, F, G, d, H, s, I, J, t int32
	var K, u, L, N, O int32
	_, _ = I, L
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	A = Fn697(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = e
		n = i
		goto f
	}
g:
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	D = Fn697(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	l = f
	n = k
f:
	o = l
	p = n
	q = 9
j:
	r = 0
	m.StepsLeft = b - 1
	Fn673(m, q, p, r, r, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if d == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(d != -1)|base.B2i32(t != -2147483648) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = base.I32_div_s(t, d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
	goto c
d:
	h = 2
	m.StepsLeft = b - 1
	Fn672(m, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = g
		p = g
		q = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = j
	goto c
k:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	s = 0
	m.StepsLeft = b - 1
	I = Fn528(m, H, s, 8547466, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, _consts[54]))
	u = 0
	m.StepsLeft = b - 1
	L = Fn528(m, K, u, 8533800, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, C, n, D, E, F, s, G, t, H, I, j, f, g int32
	var e, J, d, o, p, q, r, u, v, K, k, w, L, l, x, N int32
	var O, P, y, z, Q, R, h, A, S int32
	B = m.G0
	c = B - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		j = l1
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if n&65280 != 0 {
		goto d
	}
	s = n
e:
	if s&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn703(m, c, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		j = c
		f = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = c
g:
	m.StepsLeft = b - 1
	Fn4652(m, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	e = Fn4984(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	d = e + 16
	if g != 0 {
		goto i
	}
j:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == o {
		goto k
	}
	q = d + p
	r = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = r + (q - 1)
	if uint32(u) < uint32(d) {
		goto m
	}
	v = r - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K == 47 {
		r = v
		goto l
	}
	k = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = k + q
	if uint32(d) <= uint32(w) {
		goto o
	}
	O = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if j != c {
		goto h
	}
	A = j
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = F
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = c
	f = G
	goto c
a:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, d, f+16, g)
	goto j
k:
	h = 0
	goto b
m:
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(R)
	h = 1
	goto b
p:
	y = p + l
	z = 1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+z))) = uint8(Q)
	h = y + z
	goto b
q:
	P = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	h = 1
	goto b
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L != 47 {
		k = k - 1
		goto n
	}
	l = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l + q
	if uint32(x) < uint32(d) {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != 47 {
		goto p
	}
	l = l - 1
	goto r
}
func Fn1643(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, h, z, e, A, B, i, j, C, c, f, D, E, k, l int32
	var F, n, o, p, q, r, s, G, g, t, H, u, I, J, v, w int32
	var K, L, x int32
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto c
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	j = Fn690(m, e, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		n = e
		o = i
		goto e
	}
	c = j
f:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	l = Fn690(m, f, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = f
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = b - 1
	Fn673(m, s, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u == 0 {
		goto j
	}
	v = 16
	m.StepsLeft = b - 1
	w = Fn1644(m, c+v, t, g+v, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
c:
	h = 2
	m.StepsLeft = b - 1
	Fn672(m, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		p = d
		q = d
		r = d
		s = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = E
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
k:
	x = 6
	goto l
}
func Fn1676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, j, f, w, x, k, l, y, n, o, p int32
	var q, z, g, d, e, A, r, B, C, D, s, E, F int32
	var G int64
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, f, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = k
	o = f
	p = 9
	q = 4
f:
	m.StepsLeft = b - 1
	Fn673(m, p, n, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(B)
	if uint32(d) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9609464
	m.StepsLeft = b - 1
	C = Fn1703(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn1675(m, c, s+16, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x
	goto b
g:
	base.MemoryCopy(m, r, g+16, d)
	goto h
}
func Fn1712(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, c, d, w, x, i, j, y, e, z, A, k, B, C, f int32
	var D, l, n, E, F, G, g, o, H, I, J, p, q, r, s, t int32
	var u, K int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == h {
		goto e
	}
	i = 1
	if base.B2i32(d != i)&base.B2i32(uint32(d) < 3) == 0 {
		goto f
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	B = Fn697(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = e
		q = k
		goto c
	}
h:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	E = Fn697(m, f, c+8, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = f
		q = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = G
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < o {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn1709(m, o, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn1708(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn673(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	j = 2
	m.StepsLeft = b - 1
	Fn672(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = i
	t = h
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8902921, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1779(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, r, N, s, t, O, P, c, u, e, Q, R, S, T, U int32
	var v, w, x, y, z, A, V, d, W, X, B, f, C, Y, i, j int32
	var D, Z, aa, k, l, E, ab, ac, n, o, ad, ae, af, ag, F, g int32
	var G, H, I, ah, p, J, ai, h, aj, K int32
	var ak int64
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto g
	}
	t = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn673(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1776(m, c, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X == 0 {
		goto m
	}
	B = d + 32
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(C) {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+27)))
	if ag == 0 {
		goto p
	}
c:
	F = 0
	m.StepsLeft = b - 1
	g = Fn1778(m, d, F)
	a = m.M
	b = m.StepsLeft
	if g == F {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G&65280 == 0 {
		h = g
		goto d
	}
	if G&255 == 10 {
		goto r
	}
	p = g
s:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	h = p
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ak
	K = aj
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	c = P + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&4 != 0 {
		goto u
	}
	k = f
	l = f*24 - 16
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	E = k - 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	if ac == 0 {
		k = E
		l = l - 24
		goto v
	}
	n = E
f:
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	goto o
e:
	n = C
	goto f
u:
	i = f
	j = f<<4 - 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	D = i - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+j))))
	if aa == 0 {
		i = D
		j = j - 16
		goto w
	}
	n = D
	goto f
q:
	K = 2
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = H + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if ah == 0 {
		h = I
		goto d
	}
	p = I
	goto s
}
func Fn1780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, y, T, z, A, U, V, d, B, h, W, X, Y, Z, aa int32
	var C, D, E, F, G, H, ab, c, ac, ad, I, e, f, n, ae, J int32
	var j, o, af, ag, k, p, ah, ai, g, q, r, K, aj, ak, s, t int32
	var L, al, am, u, v, an, ao, ap, aq, i, N, O, P, ar, w, Q int32
	var as, l, at, R int32
	var au int64
	x = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != x {
		goto j
	}
	A = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 10 {
		goto k
	}
	d = A
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 7 {
		goto m
	}
	D = B
n:
	if D == 8 {
		goto a
	}
	E = 1
	F = d
	G = 9
	H = 6
o:
	m.StepsLeft = b - 1
	Fn673(m, G, E, 0, H, F)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn1776(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == 0 {
		goto p
	}
	I = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(f) < uint32(e) {
		goto q
	}
	n = f
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ae & 4
	if J != 0 {
		goto s
	}
	k = f
	p = f*24 + 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == n {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+p))))
	if ai != 0 {
		g = k
		goto d
	}
	k = k + 1
	p = p + 24
	goto t
j:
	y = 1
	m.StepsLeft = b - 1
	Fn672(m, y, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		z = 0
		E = z
		F = 0
		G = x
		H = z
		goto o
	}
b:
	m.StepsLeft = b
	return
k:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	d = V + 8
	goto l
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(W) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn4538(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 7 {
		goto a
	}
	D = C
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao == 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+27)))
	if aq == 0 {
		goto u
	}
f:
	m.StepsLeft = b - 1
	i = Fn1778(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&65280 == 0 {
		l = i
		goto g
	}
	if N&255 == 10 {
		goto w
	}
	w = i
x:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	l = w
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	R = at
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
u:
	m.StepsLeft = b
	return
q:
	n = e
	goto r
c:
	goto e
d:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if J != 0 {
		goto z
	}
	s = g
	t = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == e-1 {
		goto h
	}
	L = s + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+t))))
	if am == 0 {
		s = L
		t = t + 24
		goto A
	}
	u = L
i:
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	goto e
s:
	j = f
	o = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == n {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+o))))
	if ag != 0 {
		g = j
		goto d
	}
	j = j + 1
	o = o + 16
	goto B
h:
	u = e
	goto i
z:
	q = g
	r = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e-1 {
		goto h
	}
	K = q + 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+r))))
	if ak == 0 {
		q = K
		r = r + 16
		goto C
	}
	u = K
	goto i
v:
	R = 2
	goto y
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = O + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if ar == 0 {
		l = P
		goto g
	}
	w = P
	goto x
}
func Fn1824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, n, o, D, p, q, r, s, E, e, F, f, t int32
	var g, h, G, i, u, v, w, H, c, x, y, z, I, j, A, J int32
	var d, K int32
	var L int64
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto b
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 7 {
		goto c
	}
	p = 6
	q = o
	r = 9
	s = 1
d:
	m.StepsLeft = b - 1
	Fn673(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 1
	t = 8
	g = F<<(uint(f)%32)&t ^ 24
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = G
	u = h + f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v == 0 {
		goto g
	}
	w = i + (0 - g)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+(g*(h-f)+t)))))
	if H == 0 {
		i = w
		u = v
		goto f
	}
	c = w + g*h
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x&65280 == 0 {
		d = c
		goto a
	}
	if x&255 == 10 {
		goto h
	}
	j = c
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	d = j
a:
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
g:
	m.StepsLeft = b
	return
b:
	l = 1
	m.StepsLeft = b - 1
	Fn672(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto d
	}
e:
	m.StepsLeft = b
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if I == 0 {
		d = z
		goto a
	}
	j = z
	goto i
}
func Fn1919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, p, q, d, g, r, s, E, h, F, G, e, t, i, u int32
	var v, H, j, f, w, k, x, l, I, n, J, K, y, L, o, z int32
	var A, B, N, C, O int32
	_ = J
	D = m.G0
	c = D - 32
	m.G0 = c
	p = c + 31
	if l1 < 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(G)
	e = l1
	t = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 10
	v = base.I32_div_u_s(e, u)
	H = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(H)
	if 9 < uint32(e) {
		e = v
		t = i
		goto b
	}
	j = i
c:
	f = p - j
	w = f + 3
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto d
	}
	n = w
e:
	m.StepsLeft = a - 1
	J = Fn5017(m, l0, n, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = L
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	N = 14953
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(N)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	O = 59
	*(*uint8)(unsafe.Add(b, uint32(C+f))) = uint8(O)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l1
	g = c + 30
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	E = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(E)
	h = g - 1
	if 9 < uint32(d) {
		d = s
		g = h
		goto j
	}
	F = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(F)
	j = h
	goto c
d:
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(I) {
		o = k
		z = l
		A = x
		goto g
	}
	n = l
	goto e
f:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, C, j, f)
	goto i
}
func Fn1990(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, j, g, A, o, B, C, c, p, d, D, k, l, h, E, q int32
	var F, G, e, r, H, I, s, J, t, u, v, w, f, i, K, x int32
	var L, N, n, O, P, Q, R int32
	var y int64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if z&2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	B = Fn4992(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
h:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p <= 0 {
		goto i
	}
	d = p
j:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	k = int32(uint32(D&2) >> 1)
	if k != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn4992(m, 1, 48)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
l:
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = I & 2
	if e == 0 {
		goto o
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn4992(m, d, 8)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return -1
g:
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = a - 1
	g = Fn17681(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g-4))))
	o = 0
	if base.B2i32(A&3 == o)|base.B2i32(j == o) != 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), j)
c:
	c = g
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	d = 64
	goto j
k:
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(48)))
	m.StepsLeft = a - 1
	h = Fn17681(m, l)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h-4))))
	q = 0
	if base.B2i32(E&3 == q)|base.B2i32(l == q) != 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), l)
d:
	e = h
	goto l
m:
	if d <= 0 {
		goto s
	}
	r = d
t:
	m.StepsLeft = a - 1
	Fn4509(m, e, r, 0, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(e)+44)) = uint8(k)
	goto n
s:
	r = 64
	goto t
o:
	if s != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
p:
	t = 8
	u = 0
	if d == u {
		f = u
		goto e
	}
	y = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(t)
	v = base.I32_wrap_i64(y)
	if uint32(d|t) < 65536 {
		f = v
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(y)>>32)) != 0 {
		goto v
	}
	w = v
w:
	f = w
e:
	m.StepsLeft = a - 1
	i = Fn17681(m, f)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i-4))))
	x = 0
	if base.B2i32(K&3 == x)|base.B2i32(f == x) != 0 {
		goto f
	}
	base.MemoryFill(m, i, int32(0), f)
f:
	n = i
	goto q
v:
	w = -1
	goto w
r:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1987(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Q&2 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
y:
	goto b
x:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto y
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, o, c, S, T, p, B, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ao, f, ae, af, ap, aq, ar, as, at, au, av, aw, ax, ag int32
	var r, s, t, u, v, w, x, y, C, g, ah, z, h, D, d, E int32
	var A, F, e, G, i, H, j, I, k, J, K, L, N, O, ay, az int32
	var ai, l, aA, aB, P, aj, Q, ak, al, n, am, an int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = R + o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c) < uint32(R) {
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
		p = T
	} else {
		p = S
	}
	B = l0 + 44
	U = 56
	if uint32(o) < uint32(U) {
		q = U
	} else {
		q = 120
	}
	V = q - o
	if V != 0 {
		base.MemoryCopy(m, B+o, int32(9616832), V)
	} else {
	}
	W = B + q
	X = 5
	Y = 65280
	Z = 11
	aa = 16711680
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = int32(uint32(c)>>21)&255 | (int32(uint32(c)>>(uint(X)%32))&Y | (c<<(uint(Z)%32)&aa | c<<27))
	ab = p << 3
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(uint32(p)>>(uint(X)%32))&Y | (p<<(uint(Z)%32)&aa | (ab|int32(uint32(c)>>29))<<(uint(ac)%32)) | int32(uint32(ab)>>(uint(ac)%32))
	ad = q + 8
	ao = m.G0
	f = ao - 256
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	if uint32(af) < uint32(ae) {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + 1
	} else {
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = B
	r = aq
	s = ar
	t = as
	u = at
	v = au
	w = av
	x = aw
	y = ax
	C = int32(uint32(ad) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if C != 0 {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ah = ag + g
				if g == 64 {
					break
				}
				ak = *(*int32)(unsafe.Add(a, uint32(ah)))
				al = 16711935
				*(*int32)(unsafe.Add(a, uint32(g+f))) = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
				g = g + 4
				continue
				break
			}
			z = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if z == 192 {
					break
				}
				l = z + f
				aA = *(*int32)(unsafe.Add(a, uint32(l)))
				aB = *(*int32)(unsafe.Add(a, uint32(l+36)))
				P = *(*int32)(unsafe.Add(a, uint32(l+56)))
				aj = 4
				Q = *(*int32)(unsafe.Add(a, uint32(l+aj)))
				*(*int32)(unsafe.Add(a, uint32(l - -64))) = aA + (aB + (base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10))) + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				z = z + aj
				continue
				break
			}
			D = 0
			E = u
			F = t
			G = y
			H = x
			I = w
			J = s
			L = r
			O = v
			h = D
			d = E
			A = F
			e = G
			i = H
			j = I
			k = J
			K = L
			N = O
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h != 256 {
					ay = *(*int32)(unsafe.Add(a, uint32(h+f)))
					az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
					ai = ay + (az + ((A^k)&d ^ k + K + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
					D = h + 4
					E = ai + N
					F = d
					G = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (i&j ^ e&(i^j)) + ai
					H = e
					I = i
					J = A
					L = k
					O = j
					h = D
					d = E
					A = F
					e = G
					i = H
					j = I
					k = J
					K = L
					N = O
					continue
				}
				break
				break
			}
			ag = ah
			r = r + K
			s = k + s
			t = A + t
			u = d + u
			v = v + N
			w = j + w
			x = i + x
			y = e + y
			C = C - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = f + 256
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != 32 {
			am = *(*int32)(unsafe.Add(a, uint32(l0+n)))
			an = 16711935
			*(*int32)(unsafe.Add(a, uint32(l1+n))) = base.I32_rotr(am&an, int32(8)) | base.I32_rotr(am, int32(24))&an
			n = n + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, l, x, y, k, c, z, h, A, B, n, C, D, f, s int32
	var E, t, d, F, i, o, G, H, g, u, I, v, e, p, w, q int32
	var J int32
	r = 9622240
	if l2 != 0 {
		e = r
		goto a
	}
	if l0 != 0 {
		goto g
	}
	switch l1 {
	case 0, 1:
		e = r
		goto a
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	e = 0
a:
	m.StepsLeft = b
	return e
f:
	if w&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4936(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return q
g:
	j = 0
	if l0 == j {
		k = j
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn4508(m, 13428556, l0)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		k = j
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 13 {
		k = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	k = y
c:
	m.StepsLeft = b
	return k
i:
	m.StepsLeft = b - 1
	d = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7235369726244254305
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if d == i {
		g = i
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4508(m, 13428556, d)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		g = i
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 13 {
		g = i
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	g = H
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		e = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	v = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = g
		goto a
	}
	p = d
	w = u
	q = g
	goto f
h:
	m.StepsLeft = b - 1
	c = Fn4959(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(h)
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = B
	if c == h {
		f = h
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn4508(m, 13428556, c)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		f = h
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C != 13 {
		f = h
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = D
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	t = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = f
		goto a
	}
	p = c
	w = s
	q = f
	goto f
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn17682(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return q
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, g, v, w, x, h, y, i, o, z, p, d, q, j, e int32
	var f, A, k, B, r, s, t, u, l, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto c
	}
	i = n
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto e
	}
	d = o
f:
	if uint32(d) <= uint32(l2) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = d - q
	if uint32(j) < uint32(l2) {
		goto h
	}
	e = l2
i:
	if e != 0 {
		goto j
	}
k:
	if uint32(j) < uint32(l2) {
		goto l
	}
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = B + e
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != s {
		goto m
	}
	t = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(s) <= uint32(u) {
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e + u
	l = k
a:
	m.StepsLeft = c
	return l
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	m.StepsLeft = c
	return 0
c:
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	h = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, g<<(uint(w)%32), g)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		l = g
		goto a
	}
	i = h
	goto d
o:
	m.StepsLeft = c
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = int32(1) << (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
g:
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto b
p:
	base.MemoryCopy(m, i, l1-d, d)
	goto q
h:
	e = j
	goto i
j:
	base.MemoryCopy(m, i+q, l1-l2, e)
	goto k
l:
	f = l2 - e
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryCopy(m, A, l1-f, f)
	goto s
m:
	t = r
	goto n
}
func Fn2165(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, R, S, T, U, d, A, V, W, o, p, X, B, q, C int32
	var g, h, Y, D, Z, aa, E, r, F, s, t, ab, ac, i, G, j int32
	var e, H, ad, ae, u, v, af, I, w, J, k, l, ag, K, ah, ai int32
	var L, x, N, y, z, aj, ak, O, P, al, am, an, ao, ap, aq, ar int32
	var as, Q, at, n int32
	_, _, _, _ = U, V, ad, an
	f = m.G0
	c = f + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + -4
	m.StepsLeft = b - 1
	S = Fn710(m, R, 8795212, f+-16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto j
	}
k:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	U = 13430700
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto l
	}
	o = A
m:
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	X = *(*int32)(unsafe.Add(a, _consts[60]))
	B = *(*int32)(unsafe.Add(a, uint32(p+(X|o)<<2)))
	if B == -1 {
		goto c
	}
	q = B + p
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == d {
		s = q
		goto d
	}
	g = q
	h = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(Y != o) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != Z {
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn17657(m, h+16, d+16, D)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		s = g
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto c
	}
	r = E + p
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F != d {
		g = r
		h = F
		goto n
	}
	s = r
d:
	t = s
o:
	if t == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, _consts[61]))
	if G != 0 {
		goto q
	}
	j = 13430700
r:
	if j != 13430700 {
		goto s
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + 16
	O = 0
	P = 8
	m.StepsLeft = b - 1
	Fn3062(m, i, O, P, P, O, 47, 8655832, f+-48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn4490(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = W
	goto m
c:
	t = 0
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 16
	m.StepsLeft = b - 1
	Fn3059(m, 8703077, 0, 8, 42, 8655792, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 2
	goto b
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	an = Fn3159(m, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aq = Fn3157(m, ap, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		n = 3
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 16
	Q = 2
	m.StepsLeft = b - 1
	Fn3062(m, i, 0, 8, Q, 1, 47, 8529678, f+-32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = Q
	goto b
q:
	j = G
	goto r
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto u
	}
	u = H
v:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v+(af|u)<<2)))
	if I == -1 {
		goto g
	}
	w = I + v
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if J == e {
		y = w
		goto h
	}
	k = w
	l = J
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ag != u) != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != ah {
		goto i
	}
	m.StepsLeft = b - 1
	ai = Fn17657(m, l+16, e+16, K)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		y = k
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == -1 {
		goto g
	}
	x = L + v
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if N != e {
		k = x
		l = N
		goto w
	}
	y = x
h:
	z = y
x:
	if z == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj != i {
		goto f
	}
	goto t
u:
	m.StepsLeft = b - 1
	ad = Fn4490(m, e)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = ae
	goto v
g:
	z = 0
	goto x
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, J, c, y, d, n, aa, K, o, z, p, ab, L, q, A int32
	var r, ac, B, s, C, t, ad, N, O, e, f, j, ae, u, D, af int32
	var P, Q, R, S, E, T, F, g, h, v, U, ag, V, W, w, k int32
	var ah, X, ai, i, l, aj, Y, ak, al, G, H, I int32
	m.StepsLeft = b - 1
	x = Fn2283(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if x == 0 {
		goto h
	}
	J = 1
	c = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c == 0 {
		I = J
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		I = J
		goto d
	}
	d = y - c
	n = 0
	if base.B2i32(c&3 == n)|base.B2i32(d == n) == n {
		goto i
	}
	e = c
	f = d
	j = base.B2i32(d != n)
b:
	if j == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(58 == ae)|base.B2i32(uint32(f) < 4) == 0 {
		goto j
	}
	T = e
	F = f
k:
	if F == 0 {
		goto e
	}
	g = T
	h = F
a:
	v = g
	U = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 58 == ag {
		goto m
	}
	V = 1
	W = U - V
	if W != 0 {
		v = v + V
		U = W
		goto l
	}
e:
	w = 0
n:
	if w|base.B2i32(c == y) == 0 {
		goto o
	}
	if w == 0 {
		goto f
	}
	i = w - c
	if i <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn4984(m, i&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Y = l + 16
	if i != 0 {
		goto p
	}
q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(ak)
	G = l
	H = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	I = H
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return -1
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 58 {
		goto r
	}
	K = 1
	o = d - K
	z = 0
	p = c + K
	if base.B2i32(p&3 == z)|base.B2i32(o == z) != 0 {
		e = p
		f = o
		j = base.B2i32(o != z)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 58 {
		g = p
		h = o
		goto a
	}
	L = 2
	q = d - L
	A = 0
	r = c + L
	if base.B2i32(r&3 == A)|base.B2i32(q == A) != 0 {
		e = r
		f = q
		j = base.B2i32(q != A)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac == 58 {
		g = r
		h = q
		goto a
	}
	B = 3
	s = d - B
	C = 0
	t = c + B
	if base.B2i32(t&B == C)|base.B2i32(s == C) != 0 {
		e = t
		f = s
		j = base.B2i32(s != C)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad == 58 {
		g = t
		h = s
		goto a
	}
	N = 4
	O = d - N
	e = c + N
	f = O
	j = base.B2i32(O != 0)
	goto b
r:
	g = c
	h = d
	goto a
j:
	u = e
	D = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	P = af ^ 976894522
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = u
		h = D
		goto a
	}
	R = 4
	S = u + R
	E = D - R
	if 3 < uint32(E) {
		u = S
		D = E
		goto s
	}
	T = S
	F = E
	goto k
m:
	w = v
	goto n
o:
	m.StepsLeft = b - 1
	k = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if d != 0 {
		goto t
	}
u:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ai)
	G = k
	H = 262
	goto g
t:
	base.MemoryCopy(m, X, c, d)
	goto u
f:
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	G = al
	H = 6
	goto g
p:
	base.MemoryCopy(m, Y, c, i)
	goto q
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, g, h, b, i, t, j, u, k, v, l, w, n, f, o, p int32
	var q, r, x, s, y, d int32
	c = l3
	if uint32(c) <= 127 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 8254 {
		goto c
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + j
	u = 126
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	d = j
a:
	m.StepsLeft = e
	return base.I32_extend8_s(d)
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	d = h
	goto a
d:
	if uint32(l2) < uint32(b+2) {
		d = 254
		goto a
	}
	if uint32(c-65377) <= 62 {
		goto e
	}
	if c == 8722 {
		goto f
	}
	n = c
g:
	m.StepsLeft = e - 1
	f = Fn17856(m, n, -127570, 12929568, 65510, 63785, 12887760, 40865, -16416, 12877648, 8207, -334, 12875760, 939, 167, 13261)
	a = m.M
	e = m.StepsLeft
	if f == 65535 {
		d = 255
		goto a
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + o
	p = 94
	q = base.I32_div_u_s(f&65535, p)
	r = 95
	x = q - r
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + o
	y = f - q*p - r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(y)
h:
	d = 2
	goto a
c:
	if c != 165 {
		goto d
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + i
	t = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	d = i
	goto a
e:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + k
	v = 142
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	w = c - -64
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	goto h
f:
	n = 65293
	goto g
}
func Fn2532(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, h, c, l, i, j, n, o, k, p, q, g, r, s, f, d int32
	var e int32
	_ = l
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = h & 255
	if 0 <= h {
		goto c
	}
	if c&224 == 192 {
		goto d
	}
	if c&240 == 224 {
		goto e
	}
	if c&248 == 240 {
		goto f
	}
	f = a + 1
b:
	d = f
	e = 2097151
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return e
c:
	l = base.B2i32(l1-a <= 0)
	if l1-a <= 0 {
		goto g
	}
	i = a + 1
h:
	if l1-a <= 0 {
		goto i
	}
	j = c
j:
	d = i
	e = j
	goto a
g:
	i = l1
	goto h
i:
	j = 2097151
	goto j
d:
	if l1-a < 2 {
		f = l1
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + 2
	e = c<<6&1984 | n&127
	goto a
e:
	if l1-a < 3 {
		f = l1
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	k = 127
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + 3
	e = o&k | (c<<12&61440 | p&k<<6)
	goto a
f:
	if l1-a < 4 {
		f = l1
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	g = 127
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	d = a + 4
	e = q&g | (c<<18&1835008 | r&g<<12 | s&g<<6)
	goto a
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, t, u, N, v, p, O, P, w, x, Q, y, e, z, q, c int32
	var f, R, A, B, r, s, C, D, S, T, E, g, F, h, G, U int32
	var V, H, I, J, K, W, i, j, k, l, n, X, d, L, Y int32
	o = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	p = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	w = 1
	m.StepsLeft = a - 1
	x = Fn690(m, p, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if x != 0 {
		y = x
		goto e
	}
	i = 0
	j = 9
	k = w
	l = p
	n = 4
c:
	m.StepsLeft = a - 1
	Fn673(m, j, k, i, n, l)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	if d != 0 {
		goto h
	}
	L = 0
i:
	m.StepsLeft = a - 1
	Fn2678(m, l0, l1, y, L, l2, l2, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	u = 1
	m.StepsLeft = a - 1
	Fn672(m, u, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		v = 0
		i = v
		j = u
		k = o
		l = o
		n = v
		goto c
	}
b:
	m.StepsLeft = a
	return
e:
	if t == 1 {
		d = o
		goto a
	}
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 8 {
		goto j
	}
	H = z
k:
	if H == 1 {
		d = 0
		goto a
	}
	I = 0
	J = 2
	K = *(*int32)(unsafe.Add(b, _consts[62]))
	if K == I {
		goto l
	}
	W = *(*int32)(unsafe.Add(b, uint32(K)+4))
	i = W + 16
	j = 4
	k = J
	l = e
	n = 0
	goto c
g:
	P = *(*int32)(unsafe.Add(b, uint32(p)))
	y = P
	goto e
j:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, _consts[62]))
	if c == 0 {
		d = q
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+16))
	if f == c {
		d = q
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if R&1 != 0 {
		goto m
	}
	E = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(g == c)
	if g == c {
		h = F
		goto d
	}
	if g != 0 {
		E = g
		goto n
	}
	h = F
d:
	G = h
o:
	if G != 0 {
		goto p
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	H = V
	goto k
m:
	A = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if A == 0 {
		goto q
	}
	B = A + 1
	r = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = B - 1
	C = 0
	D = base.B2i32(s != C)
	if s == C {
		h = D
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+r)))
	if T != c {
		B = s
		r = r + 4
		goto r
	}
	h = D
	goto d
q:
	G = 0
	goto o
p:
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	d = U
	goto a
l:
	i = I
	j = 9
	k = J
	l = e
	n = 19
	goto c
h:
	L = d - 8
	goto i
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, i, u, d, v, j, w, x, k, y, z, A int32
	var l, n, B, C, o, D, E, F, e, G, p, H, q, r, f, I int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 1 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	y = Fn697(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		q = d
		r = 9
		f = k
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A
h:
	m.StepsLeft = b - 1
	B = m.T0[l2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn794(m, D, o, 8427930, 4, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if p&65280 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn673(m, r, f, 0, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		q = g
		r = h
		f = g
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = l
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn791(m, w, j, 8427930, 4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2792(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, w, c, n, x, o, y, d, z, p, q, A, r, s, e, t int32
	var B, C, h, i, j, k, D, l, E, u, F, G, H, I, v, f int32
	var J int32
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != n {
		goto e
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z != 6 {
		goto f
	}
	r = 0
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s == r {
		l = r
		goto c
	}
	e = s
g:
	t = 16
	B = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	C = Fn17670(m, e+t)
	b = m.M
	a = m.StepsLeft
	if B == C {
		l = e
		goto c
	}
	h = 9
	i = d
	j = 1
	k = t
d:
	m.StepsLeft = a - 1
	Fn673(m, h, j, 0, k, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	E = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if E == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if 4096 <= uint32(G) {
		goto i
	}
	I = m.G0
	v = 16
	f = I - v
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f))) = l + v
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8721552, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = f + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	o = 1
	m.StepsLeft = a - 1
	Fn672(m, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		h = n
		i = g
		j = g
		k = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	p = 1
	m.StepsLeft = a - 1
	q = Fn690(m, d, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto g
	}
	h = 9
	i = d
	j = p
	k = 16
	goto d
h:
	u = 0
	m.StepsLeft = a - 1
	Fn17415(m, u, 2, 8740677, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = 4096
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8474443, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, g, j, r, s, t, e, i, c, k, u, l, v, w, n, x int32
	var y, z, d, o, p, h, A, B, f int32
	q = m.G0
	g = q - 16
	m.G0 = g
	j = l1 + 4
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = s
	i = t
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		m.G0 = g + 16
		m.StepsLeft = a
		return base.B2i32(c != 0)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if k == 0 {
		f = c
		goto a
	}
	if k == 10 {
		goto e
	}
	l = e
f:
	v = *(*int32)(unsafe.Add(b, _consts[64]))
	w = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	n = Fn86(m, l, 8593794, v, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if n == 0 {
		f = c
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn908(m, n, 536870915, g+12, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if d == -1 {
		f = c
		goto a
	}
	if 1023 < d {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = j + o<<2
	h = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = o + 1
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	if B < d {
		goto i
	}
j:
	f = c + 1
a:
	e = e + (r<<1&8 ^ 24)
	i = i - 1
	c = f
	goto d
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	l = u + 8
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if d != A {
		h = h + 4
		goto g
	}
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	goto j
}
func Fn2942(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, c, i, v, j, w, f, x, y, k, l, z, n, o, p int32
	var q, A, g, r, s, B, C, d, e, D, t, E int32
	h = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto c
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn673(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r != 4 {
		goto g
	}
	s = 1
h:
	m.StepsLeft = b - 1
	B = Fn17546(m, s, g+16, c, 40)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(E)
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn672(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y
	goto c
g:
	if r == 16 {
		s = 2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, t, c, d)
	goto k
}
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, B, X, Y, Z, aa, ab, ac, ad, ae, e, k, af, ag, C, h int32
	var ah, ai, l, aj, ak, D, i, E, al, F, G, f, H, am, I, J int32
	var g, K, L, an, ao, ap, n, o, N, aq, O, ar, as, at, P, au int32
	var Q, av, j, p, q, r, aw, ax, ay, az, aA, aB, s, t, u, aC int32
	var R, v, w, x, S, T, U, y, V, z, aD, aE, aF, aG, W, aH int32
	var A, aI, b int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == d {
		goto g
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != Z {
		b = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != ab {
		b = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != ad {
		b = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == ae {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto i
	}
	h = e
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		goto k
	}
	i = 0
l:
	E = 1
	if h != 0 {
		goto m
	}
	G = E
	f = ah
	H = e
n:
	if i != 0 {
		goto o
	}
	J = E
	g = ai
	K = e
p:
	if f == g {
		p = 1
		goto d
	}
	if J&((H|K)&G) == 0 {
		j = e
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L != an {
		j = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao != ap {
		j = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n != o {
		goto q
	}
r:
	if L == 2 {
		goto s
	}
	if h != 0 {
		goto t
	}
	P = f + 56
u:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if i != 0 {
		goto v
	}
	Q = g + 56
w:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = base.B2i32(au == av)
c:
	p = j
d:
	if p != 0 {
		goto b
	}
	b = d
a:
	m.StepsLeft = c
	return b
b:
	W = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aH != W {
		b = W
		goto a
	}
	A = 0
	m.StepsLeft = c - 1
	Fn4475(m, A, 8719334, A)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto x
	}
	b = A
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aw&4 == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if ax&4 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay != az {
		b = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA != aB {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != aC {
		b = d
		goto a
	}
	R = 16
	v = 0
	if u == v {
		z = v
		goto f
	}
	w = s + R
	x = t + R
	S = u
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T == U {
		goto A
	}
	z = T - U
f:
	if z == 0 {
		goto b
	}
	b = d
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X == 0 {
		goto y
	}
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	if af == ag {
		goto B
	}
	C = 0
C:
	h = C
	goto j
B:
	C = k
	goto C
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	if aj == ak {
		goto D
	}
	D = 0
E:
	i = D
	goto l
D:
	D = l
	goto E
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	F = int32(uint32(al) >> 7)
	G = F
	f = h + 48
	H = F
	goto n
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	I = int32(uint32(am) >> 7)
	J = I
	g = i + 48
	K = I
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if N != aq {
		j = e
		goto c
	}
	O = 16
	m.StepsLeft = c - 1
	ar = Fn17657(m, n+O, o+O, N)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		j = e
		goto c
	}
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	p = base.B2i32(as == at)
	goto d
t:
	P = h + 212
	goto u
v:
	Q = i + 212
	goto w
e:
	if q != r {
		b = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aD != aE {
		b = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF != aG {
		b = d
		goto a
	}
	goto b
A:
	y = 1
	V = S - y
	if V != 0 {
		w = w + y
		x = x + y
		S = V
		goto z
	}
	z = v
	goto f
x:
	m.StepsLeft = c
	return 0
}
func Fn3072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, k, w, l, x, y, e, z, A, B, C, n, o, p int32
	var q, f, r, D, E, s, F, G, H, I, t, u, J, K, g, h int32
	var i, j, L int32
	d = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	l = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto e
	}
f:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	if o != 0 {
		goto g
	}
	p = 9
h:
	if o != 0 {
		goto i
	}
	q = 14
j:
	g = p
	h = l
	i = n
	j = q
b:
	m.StepsLeft = b - 1
	Fn673(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = 1
		h = d
		i = d
		j = d
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	F = Fn697(m, f, c+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = 9
		h = f
		i = s
		j = d
		goto b
	}
m:
	m.StepsLeft = b - 1
	Fn3055(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 2
	if k != t {
		goto n
	}
	u = 0
o:
	m.StepsLeft = b - 1
	Fn3071(m, r, I, t, u, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3058(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[65]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	p = n
	goto h
i:
	q = 0
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto m
n:
	u = l0 + 80
	goto o
}
func Fn3114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, c, n, v, o, w, f, x, p, q, y, z, h, r, A int32
	var s, B, i, j, k, l, C, D, E, F, G, d, e, H, t, I int32
	g = 0
	u = m.G0
	c = u - 4096
	m.G0 = c
	n = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != n {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	h = z
f:
	r = 16
	A = *(*int32)(unsafe.Add(b, uint32(h)+12))
	s = h + r
	m.StepsLeft = a - 1
	B = Fn17670(m, s)
	b = m.M
	a = m.StepsLeft
	if A == B {
		goto g
	}
	i = 9
	j = f
	k = 1
	l = r
c:
	m.StepsLeft = a - 1
	Fn673(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	D = Fn1424(m, s, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
d:
	o = 1
	m.StepsLeft = a - 1
	Fn672(m, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		i = n
		j = g
		k = g
		l = g
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	p = 1
	m.StepsLeft = a - 1
	q = Fn690(m, f, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto f
	}
	i = 9
	j = f
	k = p
	l = 16
	goto c
h:
	m.StepsLeft = a - 1
	F = Fn1429(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	d = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4984(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(d+t))) = uint8(I)
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, t, c, d)
	goto k
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, w, x, y, z, g, A, j, B, k, e int32
	var f, n, C, D, c, E, o, p, F, q, l, h, i, G, H, I int32
	var J, K int32
	_ = x
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		g = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if s&1 != 0 {
		g = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if t == u {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, 0, l0+104)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = z
b:
	if g == 9630408 {
		goto d
	}
	j = l2
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	k = l1
	e = l2
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto g
	}
	p = f
h:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (F^B)&8 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l, 8, i, i, i, G, H, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return p
c:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	j = A
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = K + c
	k = k + c
	e = e - c
	f = f + c
	goto f
g:
	if uint32(j) < uint32(e) {
		goto j
	}
	n = e
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if 0 < c {
		goto i
	}
	if f != 0 {
		goto l
	}
	o = c
m:
	p = o
	goto h
j:
	n = j
	goto k
l:
	o = f
	goto m
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4714(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3298(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 0
	goto b
f:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4714(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t ^ 1
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3298(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 1
	goto b
f:
	e = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, g, r, s, c, t, u, h, v, w, x, y, k, z int32
	var f, A, e, B, l, C, D, E, i, F, G, j, H, n, I, o int32
	var J, K, L int32
	var N, O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = p + l0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if r == 12 {
		goto e
	}
	c = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		i = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto g
	}
	f = c
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = N
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4635(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4651(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L + 28
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(i))) = O
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if v != 0 {
		goto j
	}
	k = h + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if z == 0 {
		i = k
		goto c
	}
	f = k
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn3279(m, c, d, 2, int32(uint32(x)>>31))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4651(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, t, u, d, i, j, v, w, e, x, k, y, l, z, A int32
	var g, B, c, n, o, C, D, E, F, G, p, H, I, h, J, q int32
	var K, r, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t == 12 {
		goto e
	}
	d = f
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v == 0 {
		goto g
	}
	e = j
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 8 {
	case 0:
		l = d
		goto c
	default:
	case 2:
		goto i
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4651(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	d = u
	goto f
g:
	m.StepsLeft = b - 1
	Fn3275(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 13434128
		goto h
	}
b:
	m.StepsLeft = b
	return 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	g = Fn4674(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = g
	n = g
k:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 8 {
		goto a
	}
	l = k + 8
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	n = A
	goto k
}
func Fn3972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, v, h, k, w, e, i, l, j, x, d, y, z, A int32
	var B, n, o, C, D, E, p, F, G, H, I, f, J, q, r, s int32
	var g int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t == 0 {
		goto e
	}
	c = l1
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v - 6 {
	case 0:
		goto g
	default:
		g = 0
	case 2:
		goto h
	}
b:
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b - 1
	Fn3268(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 13434128
		goto f
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f < 0 {
		goto i
	}
	s = f
j:
	if uint32(s) < uint32(q) {
		g = 1
		goto b
	}
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, p, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	g = base.B2i32(H != 0)
	goto b
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		goto k
	}
	o = c
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	f = C
	goto d
m:
	m.StepsLeft = b - 1
	D = Fn4665(m, e, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = D
	goto d
k:
	if h == 10 {
		goto n
	}
	e = c
	i = h
o:
	l = i & 255
	if 6 <= uint32(l) {
		goto p
	}
	n = i
q:
	if n&255 != 4 {
		goto m
	}
	o = e
	goto l
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	e = k + 8
	i = w
	goto o
p:
	if l != 6 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < x {
		goto a
	}
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	z = Fn4658(m, j+16, y, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 4 {
		g = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	n = B
	goto q
i:
	r = q + f
	if r < 0 {
		goto a
	}
	s = r
	goto j
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, s, t, u, d, v, w, g, x, j, y, k, z int32
	var A, B, C, e, f, D, l, n, E, o, F, G, H, I, J, p int32
	var K, h int32
	var L int64
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = l0 + 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3294(m, i, s, c+12, t+u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) <= 12 {
		goto f
	}
	l = f - 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) <= uint32(l) {
		goto g
	}
	o = l
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o*20)+11)))
	if G&2 == 0 {
		goto b
	}
i:
	m.StepsLeft = b - 1
	H = Fn3983(m, l0, l1, f, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4651(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = B
	goto c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + J
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	h = l1 + 28
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(D)>>(uint(f<<1)%32))&64 != 0 {
		goto i
	}
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if E&64 == 0 {
		goto b
	}
	o = n
	goto h
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, d, c, i, j, f, k, q, l, r, s, t, u, n, v int32
	var e, w, x, g, y, o, z, A int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = h + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = i - 1
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(k) <= uint32(j) {
		goto d
	}
	l = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+l*20)+11)))
	if s&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	e = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if q&64 == 0 {
		goto a
	}
	l = k
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	goto g
}
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, E, F, c, G, f, H, p, q, j, k, r, s, I int32
	var J, t, g, u, h, v, K, i, d, l, L, w, N, x, O, P int32
	var Q, R, y, S, z, A, T, B, U, C, D, V, W int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E != 8 {
		i = e
		d = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if c == 0 {
		i = e
		d = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c == f {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto g
	}
	t = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto h
	}
	h = u
b:
	v = h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = K
	d = v
a:
	l = l0 + i
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if L == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	x = N - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4651(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	if Q != 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if T != 1 {
		C = A
		goto e
	}
	D = A
m:
	m.StepsLeft = b - 1
	V = Fn3298(m, l0, D)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
f:
	i = e
	d = 1
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto n
	}
	q = p + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		q = k
		j = j + 4
		goto o
	}
	h = s
	goto b
n:
	v = 0
	goto i
d:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
e:
	m.StepsLeft = b
	return C
p:
	if d == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if U == 1 {
		D = B
		goto m
	}
	C = B
	goto e
k:
	if y == 34 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto r
	}
	z = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = z
	m.StepsLeft = b
	return l1 + 28
r:
	z = 3
	goto s
l:
	m.StepsLeft = b
	return l1 + 56
q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, g, u, d, e, v, f int32
	var w, x, h, i, y, z, A, j int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4652(m, b+56)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b+72)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if r&16 != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto f
	}
	h = f
g:
	if h&255 != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i <= y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	l = Fn4106(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn4469(m, 8, 8700343, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	h = x
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto i
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, h, i, j, u, v, e, k, w, d, f int32
	var x, g, y, z, l, n, A, B, C, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if p&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto d
	}
	e = i
	k = j
e:
	if k == 10 {
		goto f
	}
	d = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto h
	}
	l = g
i:
	if l&255 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n <= A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	q = Fn4106(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return q
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn3275(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	e = 13434128
	k = v
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	d = w + 8
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	l = z
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	goto k
}
func Fn4169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, f, i, e, p, q, r, s, t, j, h, u, d, v int32
	var k, w, l, x, y, g, z, A int32
	var B int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&1 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	j = f
	h = c
f:
	if j != 10 {
		d = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	d = u + 8
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		g = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	g = d
a:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn197(m, l0+n, z&-4, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = b
	return l1 + 28
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	g = c
	goto a
d:
	if f == 10 {
		goto h
	}
	if f == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	g = c
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto j
b:
	m.StepsLeft = b
	return 0
e:
	if i&2 != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if s != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	j = t
	h = 13434128
	goto f
}
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, d, i, t, u, v, w, c, e, f, x, j, y, k int32
	var z, A, B, C, l, D, n, o, E, p, F, q, r, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != t {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn4714(m, g, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = u
	e = w
b:
	f = l0 + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if E != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	G = Fn3298(m, l0, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
e:
	c = 0
	e = d
	goto b
f:
	c = 1
	e = d
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if F == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, n, o, D, p, q, r, s, E, F, h, c, G int32
	var H, I, t, J, u, K, v, w, d, L, N, e, x, i, O, P int32
	var f, j, Q, y, z, g, R, S, T, U, V, A, W int32
	_, _ = F, T
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto g
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 8 {
		goto h
	}
	p = 18
	q = 9
	r = o
	s = 1
i:
	m.StepsLeft = b - 1
	Fn673(m, q, s, 0, p, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	F = 13435304
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	c = int32(uint32(h) >> 3)
	G = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if G&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	v = u + (K|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	d = w + u
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == L {
		goto l
	}
m:
	v = d + 12
	goto k
g:
	l = 1
	m.StepsLeft = b - 1
	Fn672(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	T = Fn719(m, l1, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = V - 8
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	m.StepsLeft = b - 1
	Fn4600(m, h, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x & -4
	switch x & 3 {
	case 0:
		g = i
		goto e
	default:
		goto c
	case 2:
		goto o
	}
d:
	goto n
b:
	e = 0
	goto d
j:
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[70]))
	t = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if J != 0 {
		e = t
		goto d
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N == 0 {
		e = d
		goto d
	}
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 8
	m.StepsLeft = b
	return
o:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = P
	j = O * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Q != 0 {
		goto q
	}
f:
	z = 24
	f = f + z
	j = j - z
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&3 == 0 {
		g = y
		goto e
	}
	goto f
	goto f
}
func Fn4676(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, n, o, p, q, r, f, s, t, u, v int32
	var w, x, y, z, A, B, C int32
	var D, E, g, F, h, e float64
	i = m.G0
	d = i - 32
	m.G0 = d
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j - 3 {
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
	default:
	}
	e = float64(0)
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = float64(1)
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, f, d+16, 5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto l
	}
m:
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if B == 5 {
		goto n
	}
	h = float64(1)
o:
	e = h
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r != 0 {
		goto p
	}
	g = float64(0)
q:
	e = g
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn289(m, o+16, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = E
	goto a
f:
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	e = D
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = base.F64_convert_i32_s(l)
	goto a
b:
	m.StepsLeft = b
	return float64(0)
p:
	g = float64(1)
	goto q
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8506613, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto m
n:
	h = F
	goto o
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, z, A, e, V, W, B, X, Y, C, Z, aa, k, D, d int32
	var E, ab, ac, l, n, ad, F, o, G, g, h, ae, H, af, ag, I int32
	var p, J, q, K, ah, ai, L, aj, ak, r, al, am, an, c, s, N int32
	var ao, ap, t, u, aq, O, v, P, i, j, ar, Q, as, at, R, w int32
	var S, x, T, au, av, aw, ax, ay, az, y int32
	_, _, _, _ = ab, ao, aw, ay
	U = m.G0
	f = U - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	B = base.B2i32(V&4 == 0) | int32(uint32(W&32768)>>15)
	if B != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = b - 1
	C = Fn4541(m, A, z, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C == 0 {
		k = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aa
b:
	if k == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn380(m, e, l2, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn4564(m, s, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	y = 0
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return y
k:
	m.StepsLeft = b - 1
	X = Fn4561(m, A, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		k = X
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto p
	}
	l = E
q:
	n = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ad|l)<<2)))
	if F == -1 {
		goto e
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == d {
		q = o
		goto f
	}
	g = o
	h = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ae != l) != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn17657(m, h+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		q = g
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == -1 {
		goto e
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != d {
		g = p
		h = J
		goto r
	}
	q = p
f:
	K = q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn688(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	ab = Fn4490(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = ac
	goto q
e:
	K = 0
	goto s
m:
	m.StepsLeft = b - 1
	Fn390(m, e, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = e
	goto d
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn390(m, r, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = r
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto t
	}
	t = N
u:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u+(aq|t)<<2)))
	if O == -1 {
		goto h
	}
	v = O + u
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P == c {
		x = v
		goto i
	}
	i = v
	j = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ar != t) != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != as {
		goto j
	}
	m.StepsLeft = b - 1
	at = Fn17657(m, j+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		x = i
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == -1 {
		goto h
	}
	w = R + u
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S != c {
		i = w
		j = S
		goto v
	}
	x = w
i:
	T = x
w:
	au = *(*int32)(unsafe.Add(a, _consts[75]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = Fn4561(m, au, T, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	ao = Fn4490(m, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = ap
	goto u
h:
	T = 0
	goto w
}
func Fn4788(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, t, e, l, h, u, n, v, o, w, i, f int32
	var a, p, j, q, b, r, k, s float64
	g = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	switch l - 5 {
	case 0:
		goto e
	default:
		n = l
	case 2:
		f = g
		goto a
	}
f:
	if n != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(d, uint32(l0)))
	m.StepsLeft = c - 1
	o = Fn4726(m, v, 0, e+8)
	d = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if o == 0 {
		f = g
		goto a
	}
	if o != 5 {
		goto b
	}
	b = *(*float64)(unsafe.Add(d, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		i = 0
		goto c
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(b)
c:
	if base.F64_ne(base.F64_convert_i32_s(i), b) != 0 {
		f = g
		goto a
	}
b:
	f = 1
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	a = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		h = 0
		goto d
	}
	if base.F64_lt(a, float64(-2.147483648e+09))|base.F64_gt(a, float64(2.147483647e+09)) != 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_s(a)
d:
	if base.F64_ne(base.F64_convert_i32_s(h), a) != 0 {
		f = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	n = u
	goto f
i:
	p = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(a, base.F64_mul(base.F64_trunc(base.F64_mul(a, float64(2.3283064365386963e-10))), p)), a)
	if base.F64_lt(j, float64(0)) != 0 {
		goto j
	}
	q = j
k:
	h = base.I32_trunc_sat_f64_u(q)
	goto d
j:
	q = base.F64_add(base.F64_ceil(j), p)
	goto k
g:
	m.StepsLeft = c
	return 0
h:
	r = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), r)), b)
	if base.F64_lt(k, float64(0)) != 0 {
		goto l
	}
	s = k
m:
	i = base.I32_trunc_sat_f64_u(s)
	goto c
l:
	s = base.F64_add(base.F64_ceil(k), r)
	goto m
}
func Fn4932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, o, p, i, j, F, G, q, r, s, t, g, k int32
	var H, h, I, J, K, L, u, l, N, v, w, O, P, Q, n, x int32
	var R, S, d, y, T, U, e, f, V, z, A, W, X, B int32
	_ = T
	C = m.G0
	c = C - 1024
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	if D == 0 {
		goto e
	}
f:
	m.G0 = c + 1024
	m.StepsLeft = b
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	if E != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if O == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	n = P
	x = Q
i:
	if n != 0 {
		d = n
		y = x
		goto j
	}
h:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+44))
	d = S
	y = 0
j:
	m.StepsLeft = b - 1
	T = Fn17643(m, c, 1024, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4934(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	z = f + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[80])) = f
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(A)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 == A {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[81])) = y
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	B = 1
	*(*int32)(unsafe.Add(a, _consts[77])) = B
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(B)
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	if o != 0 {
		goto o
	}
	p = 13434448
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto r
	}
s:
	p = i + 32
	goto p
c:
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if s == -1 {
		goto t
	}
	v = s
u:
	w = v
v:
	n = r
	x = w
	goto i
o:
	q = o
w:
	r = q
	goto c
x:
	G = *(*int32)(unsafe.Add(a, uint32(j)+104))
	q = G
	goto w
q:
	r = 0
	goto c
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 1 {
		goto x
	}
	goto s
t:
	t = 13434448
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k != 0 {
		goto A
	}
B:
	t = g + 32
	goto y
C:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	if J == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if K != 149 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if L != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	if u != 0 {
		l = u
		goto d
	}
a:
	l = h
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	v = N
	goto u
z:
	w = 0
	goto v
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		goto C
	}
	goto B
D:
	I = *(*int32)(unsafe.Add(a, uint32(k)+68))
	l = I
	goto d
b:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, z, c, e)
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	goto n
}
func Fn4940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, e, f, h, p, q, r, s, i, t, u, g, v, w int32
	var x, y, j, z, A, k int32
	var l, n int64
	_ = w
	o = m.G0
	d = o - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+148))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if base.B2i32(uint32(f) <= uint32(e))&base.B2i32(uint32(l0) <= uint32(e-f)) == 0 {
		goto d
	}
e:
	l = *(*int64)(unsafe.Add(a, uint32(c)+240))
	if l == 0 {
		goto b
	}
	n = l - 1
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4942(m, c, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	g = Fn17681(m, l0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	w = Fn4555(m, v, int32(uint32(g)>>3), d+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = y + l0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = g
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return k
c:
	k = 0
	goto g
f:
	m.StepsLeft = b - 1
	Fn4944(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4943(m, c, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if base.B2i32(h&1 == 0)&base.B2i32(uint32(p-f) < uint32(l0)) != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4941(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	i = s
j:
	if i != 0 {
		goto c
	}
	goto e
i:
	i = h
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn4984(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, v, w, x, j, d, f, k, g, l, n, y, h, o, p int32
	var q, e, i, z, r, A, s, t, B, C, D, E, F, G, H int32
	c = *(*int32)(unsafe.Add(b, _consts[86]))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u != 0 {
		goto b
	}
	j = 8
	if uint32(l0) <= uint32(j) {
		goto c
	}
	d = l0
d:
	if uint32(l0) <= 3072 {
		goto e
	}
	if uint32(l0) <= 2093056 {
		goto f
	}
	m.StepsLeft = a - 1
	F = Fn4948(m, c, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
b:
	v = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return w
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = j
	goto d
g:
	m.StepsLeft = a - 1
	Fn4933(m, 8722785)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = d - 1
	if uint32(l0) <= 64 {
		goto h
	}
	k = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-k)%32)) - k<<2 + 104
i:
	l = g << 2
	n = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[87])))
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = n + y
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(h) < uint32(o) {
		goto j
	}
	p = h
k:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	q = c + l + 20
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	B = Fn4946(m, c, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
h:
	g = int32(uint32(f) >> 3)
	goto i
j:
	p = o
	goto k
l:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(q))) = i
	m.StepsLeft = a
	return e
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = e + n - 4
	A = *(*int32)(unsafe.Add(b, uint32(r)))
	s = z ^ (A ^ r)
	t = 16711935
	if i != base.I32_rotr(s&t, int32(8))|base.I32_rotr(s, int32(24))&t {
		goto g
	}
	goto n
f:
	m.StepsLeft = a - 1
	D = Fn4947(m, c, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, d, i, f, j, l, n, o, p, c, q, k, r, s, t int32
	var u, g int32
	e = (l1 + 4112) & -4096
	h = e - 17
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = q + 16
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn4986(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
d:
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
b:
	i = 239
	if uint32(l1) <= uint32(i) {
		goto g
	}
	f = h
h:
	j = f&-24 + 24
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn4984(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
j:
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 1
g:
	f = i
	goto h
i:
	m.StepsLeft = a - 1
	l = Fn4996(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	r = Fn5000(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto d
}
func Fn5019(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, k, l, B, C, d, e, n, f, D, g, E, F, o, G int32
	var p, q, r, H, s, t, I, u, h, v, i, J, j, K, L, w int32
	var N, x, y, z, O, P int32
	_, _, _ = B, E, K
	A = m.G0
	c = A - 1088
	m.G0 = c
	k = 1
	if uint32(l2) <= uint32(k) {
		goto c
	}
	l = l2
d:
	m.StepsLeft = b - 1
	B = Fn311(m, l1, l, 46, 69, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = d
f:
	m.StepsLeft = b - 1
	E = Fn5017(m, l0, g, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = g
	q = o
	r = G
g:
	if d != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	if base.B2i32(l3 == 0)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) != 0 {
		goto b
	}
	s = 46
	m.StepsLeft = b - 1
	t = Fn17662(m, c, s)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I == s {
		goto j
	}
	u = 0
k:
	if u != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = v + 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(J) {
		x = h
		y = i
		z = v
		goto m
	}
	j = i
n:
	m.StepsLeft = b - 1
	K = Fn5017(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = w
	y = j
	z = N
m:
	O = 12334
	*(*uint16)(unsafe.Add(a, uint32(x+z)+16)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = y
b:
	m.G0 = c + 1088
	m.StepsLeft = b
	return
c:
	l = k
	goto d
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = n + d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(D) {
		p = f
		q = e
		r = n
		goto g
	}
	g = f
	goto f
h:
	base.MemoryCopy(m, q+r+16, c, d)
	goto i
j:
	u = t
	goto k
l:
	j = 2
	goto n
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, o, p, b, q, f, r, s, t, h, u, g, v, w, x int32
	var y, i, z, A, j, k, l, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	b = m.T0[p].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if b == 0 {
		e = d
		goto a
	}
	f = 0
	base.MemoryFill(m, b+12, f, int32(80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == f {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < h {
		goto g
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = j
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	e = b
a:
	m.StepsLeft = c
	return e
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		e = d
		goto a
	}
	goto d
b:
	m.StepsLeft = c
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	g = m.T0[u].(func(*base.Module, int32) int32)(m, h<<3)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = y << 3
	if i != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = z + A<<2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
j:
	base.MemoryFill(m, g, int32(0), i)
	goto k
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, ac, j, N, k, O, l, P, c, ad, n, ae, af, o, Q, R int32
	var p, q, r, e, S, s, t, u, f, v, T, U, w, x, y, g int32
	var V, z, A, B, h, C, W, X, D, E, F, i, Y, G, H, Z int32
	var aa, d, I, ab, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = ac - 1
	N = j & l4
	k = L + N*20
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto h
	}
	l = 0
	P = O
	c = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != l4|-2147483648 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ad == 0)|base.B2i32(n != l1) != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != l2 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af == l3 {
		goto c
	}
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(o == 0)|base.B2i32(o != Q) != 0 {
		s = o
		t = Q
		goto d
	}
	R = 1
	p = n + R
	q = l1 + R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if e == 0 {
		s = e
		t = r
		goto d
	}
	S = 1
	if e == r {
		p = p + S
		q = q + S
		goto j
	}
	s = e
	t = r
d:
	if s-t != 0 {
		goto a
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(l2 == u)|base.B2i32(f == u) == u {
		goto k
	}
	if l2|f != 0 {
		goto a
	}
l:
	B = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(l3 == B)|base.B2i32(h == B) == B {
		goto m
	}
	if l3|h != 0 {
		goto a
	}
c:
	J = c
	K = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = K
	m.StepsLeft = b
	return J
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	m.StepsLeft = b
	return k
a:
	Z = 0
	aa = l + (N + 1)
	if aa&j != 0 {
		goto n
	}
	d = L
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		J = d
		K = Z
		goto e
	}
	ab = l + 1
	if uint32(ab) <= uint32((aa-I)&j) {
		l = ab
		P = I
		c = d
		goto i
	}
	J = d
	K = Z
	goto e
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(v == 0)|base.B2i32(v != T) != 0 {
		z = v
		A = T
		goto f
	}
	U = 1
	w = f + U
	x = l2 + U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g == 0 {
		z = g
		A = y
		goto f
	}
	V = 1
	if g == y {
		w = w + V
		x = x + V
		goto p
	}
	z = g
	A = y
f:
	if z-A == 0 {
		goto l
	}
	goto a
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if base.B2i32(C == 0)|base.B2i32(C != W) != 0 {
		G = C
		H = W
		goto g
	}
	X = 1
	D = h + X
	E = l3 + X
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if i == 0 {
		G = i
		H = F
		goto g
	}
	Y = 1
	if i == F {
		D = D + Y
		E = E + Y
		goto q
	}
	G = i
	H = F
g:
	if G-H != 0 {
		goto a
	}
	goto c
n:
	d = c + 20
	goto o
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, A, l, n, e, B, o, c, p, C, q, D, E int32
	var r, F, G, s, t, u, v, w, f, H, g, h, I, J, x, K int32
	var y, z, L int32
	i = 0
	if l0 == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = d + j*20
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	if A == 0 {
		goto e
	}
	l = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + 20
	if uint32(n) < uint32(k) {
		goto g
	}
	e = d
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	if B != 0 {
		l = e
		goto f
	}
	o = e
i:
	c = o
	p = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if C == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if q == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, q, l2, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	if G == 0 {
		goto a
	}
	s = D
	t = E
	u = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u != f {
		goto l
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w != t {
		goto m
	}
	if s == g {
		goto a
	}
	h = g
d:
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, v, l2, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	if J != 0 {
		s = h
		t = w
		u = f
		goto k
	}
a:
	x = c + 20
	if uint32(k) <= uint32(x) {
		goto n
	}
	y = x
o:
	z = p + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(z) < uint32(L) {
		c = y
		p = z
		goto j
	}
b:
	m.StepsLeft = a
	return
e:
	o = d
	goto i
g:
	e = n
	goto h
c:
	m.StepsLeft = a
	return
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = H
	goto d
m:
	h = g
	goto d
n:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = K
	goto o
}
func Fn5122(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, C, n, o, e, D, p, c, q, E, r, s, t int32
	var u, F, G, v, w, x, y, g, h, H, i, f, I, J, z, K int32
	var A, B, L int32
	j = 0
	if l0 == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = d + k*20
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	if C == 0 {
		goto e
	}
	n = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n + 20
	if uint32(o) < uint32(l) {
		goto g
	}
	e = d
h:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	if D != 0 {
		n = e
		goto f
	}
	p = e
i:
	c = p
	q = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if E == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6121(m, r, l1, s, t, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	if G == 0 {
		goto a
	}
	v = u
	w = t
	x = s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if y == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != h {
		goto l
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != w {
		goto m
	}
	if i == v {
		goto a
	}
	f = i
d:
	m.StepsLeft = a - 1
	Fn6121(m, y, l1, h, g, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	if J != 0 {
		v = f
		w = g
		x = h
		goto k
	}
a:
	z = c + 20
	if uint32(l) <= uint32(z) {
		goto n
	}
	A = z
o:
	B = q + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(B) < uint32(L) {
		c = A
		q = B
		goto j
	}
b:
	m.StepsLeft = a
	return
e:
	p = d
	goto i
g:
	e = o
	goto h
c:
	m.StepsLeft = a
	return
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = H
	goto d
m:
	f = i
	goto d
n:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = K
	goto o
}
func Fn5160(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, d, o, p, e, q, r, f, s, t, g, u, v, h int32
	var w, x, i, y, z, j, A, B, k, C, D int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
o:
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto t
u:
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, e, f, y, g, h, z, i, j, A, k, l, B int32
	var n, o, C, p, q, D, r, E, s, F, d, t, u, G int32
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	u = 0
e:
	m.StepsLeft = b
	return u
b:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p != 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto r
	}
s:
	u = c
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn5028(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	h = Fn5028(m, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	if h == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = b - 1
	j = Fn5028(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if j == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	l = Fn5028(m, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	if l == 0 {
		goto b
	}
	goto m
n:
	m.StepsLeft = b - 1
	o = Fn5028(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	if o == 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	q = Fn5028(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	if q == 0 {
		goto b
	}
	goto q
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	s = Fn5446(m, r, E, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	d = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto u
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	goto s
u:
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		d = t
		goto t
	}
	goto c
	goto c
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, z, c, i, j, A, e, k, l, n, o, p, q, r, s, B int32
	var C, D, h, E, f, t, F, u, v, w, x, G, y, H, I, J int32
	var K, L, N, O, P, Q, d int32
	g = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if l0 == g {
		d = g
		goto b
	}
	if l2 != 0 {
		goto c
	}
	y = 0
d:
	m.StepsLeft = a - 1
	H = Fn6040(m, l0, y, l1, 2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32))(m, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = H
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn6024(m, l0, 114, 8619667)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	P = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	goto b
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	e = A
h:
	if l2 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	k = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto j
	}
	n = l
k:
	o = n
l:
	if o <= 2000 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn6024(m, l0, 114, 8619667)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	goto b
f:
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if j != 0 {
		e = j
		goto h
	}
	goto g
o:
	m.StepsLeft = a - 1
	C = Fn5175(m, l2, e, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto p
	}
	if h == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	u = Fn17670(m, h)
	b = m.M
	a = m.StepsLeft
	v = 0
	if v < u {
		goto r
	}
	w = v
s:
	x = w
t:
	if 2000 < x {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = G
	goto d
i:
	o = 0
	goto l
j:
	n = k
	goto k
m:
	if e == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	p = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	q = 0
	if q < p {
		goto v
	}
	r = q
w:
	s = r
x:
	if s < 2001 {
		goto o
	}
	goto n
u:
	s = 0
	goto x
v:
	r = p
	goto w
a:
	m.StepsLeft = a
	return 0
p:
	if C < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	f = 0
	t = 1
	m.StepsLeft = a - 1
	Fn6021(m, l0, t, 91, t, l2, f, f, f, 8958283, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
y:
	m.StepsLeft = a - 1
	Fn6019(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	goto b
q:
	x = 0
	goto t
r:
	w = u
	goto s
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var k, v, l, d, a, n, o, c, p, w, x, q, r, y, z, A int32
	var f, g, s, t, u, h, i, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < k {
		goto d
	}
	s = l3
	t = l1
e:
	u = t - l1
	h = s
	i = u
	j = u
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	*(*int32)(unsafe.Add(b, uint32(l4))) = h - l3
	m.StepsLeft = e
	return j
a:
	h = d
	i = a - l1
	j = -3
	goto b
d:
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = l1 + v
	d = l3
	a = l1
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		goto g
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0+n<<1-256))))
	if c == 0 {
		goto h
	}
	p = l - a
	if uint32(c) <= 2047 {
		goto i
	}
	if p < 3 {
		goto a
	}
	q = 63
	r = 128
	y = c&q | r
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(y)
	z = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(z)
	A = int32(uint32(c)>>6)&q | r
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(A)
	f = a + 3
c:
	g = d + 1
	if uint32(g) < uint32(l3+k) {
		d = g
		a = f
		goto f
	}
	s = g
	t = f
	goto e
g:
	if uint32(l) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(o)
	f = a + 1
	goto c
h:
	h = d
	i = a - l1
	j = -2
	goto b
i:
	if p < 2 {
		goto a
	}
	w = c&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(w)
	x = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(x)
	f = a + 2
	goto c
}
func Fn5298(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, j, h, k, l, n, o, p, i, q, r, s, t, A, B, g int32
	var d, u, v, C, D, E, F, w, G, H, e, I, J, K, x, L int32
	var N, f, O, P, Q, y, R, S, c, T, U int32
	_, _, _, _, _, _, _, _, _ = A, C, E, G, I, L, O, R, T
	if l0 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j == 0 {
		goto d
	}
	h = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 34 == k {
		goto h
	}
	l = h + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if n != 0 {
		h = l
		k = n
		goto g
	}
d:
	o = 0
i:
	if o != 0 {
		goto j
	}
	f = 8936864
	m.StepsLeft = a - 1
	O = Fn5266(m, l0, 1, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if l1 == 0 {
		c = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != 0 {
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	if y <= 0 {
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5266(m, l0, y, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = f
a:
	m.StepsLeft = a - 1
	T = Fn5266(m, l0, 1, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
h:
	o = h
	goto i
j:
	if l1 == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p == 0 {
		goto e
	}
	i = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 39 == q {
		goto l
	}
	r = i + 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if s != 0 {
		i = r
		q = s
		goto k
	}
e:
	t = 0
m:
	if t != 0 {
		goto n
	}
	e = 8925498
	m.StepsLeft = a - 1
	I = Fn5266(m, l0, 1, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l1 == 0 {
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	if x <= 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5266(m, l0, x, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = e
	goto a
l:
	t = i
	goto m
n:
	m.StepsLeft = a - 1
	A = Fn5266(m, l0, 1, 8936864)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = l1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = g + d
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if v != 0 {
		goto q
	}
	w = 8936864
	if d == 0 {
		c = w
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5266(m, l0, d, g)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		c = w
		goto a
	}
b:
	m.StepsLeft = a
	return
q:
	if v != 34 {
		d = d + 1
		goto p
	}
	if d != 0 {
		goto r
	}
f:
	m.StepsLeft = a - 1
	E = Fn5266(m, l0, 6, 8847156)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = u + 1
	goto o
r:
	m.StepsLeft = a - 1
	C = Fn5266(m, l0, d, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, p, q, h, k, e, y, l, z, r, A, B, s, t int32
	var i, C, u, D, v, j, f, g, n, E, F, G, o, H, I, J int32
	var d, K, L int32
	w = m.G0
	c = w - 112
	m.G0 = c
	m.StepsLeft = a - 1
	Fn6016(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	p = 0
	if base.B2i32(l0 == p)|base.B2i32(l2 == p) != 0 {
		goto c
	}
	base.MemoryFill(m, c+16, int32(0), int32(96))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	if l4 != 0 {
		goto g
	}
	q = 8853302
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	if l3 != 0 {
		goto i
	}
	h = 32
j:
	k = *(*int32)(unsafe.Add(b, _consts[90]))
	if k == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn17670(m, k)
	b = m.M
	a = m.StepsLeft
	if uint32(e-61) < 4294967236 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = e
	y = base.I32_div_u_s(int32(60), e&255)
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = y
	l = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto l
	}
m:
	r = l + 1
	A = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if r < A {
		l = r
		goto k
	}
d:
	if h&1 != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(b, _consts[91]))
	if B != 0 {
		goto p
	}
	s = h
q:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = s
	if l1 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if t != 0 {
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	v = D
u:
	j = v
v:
	if j == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+56))
	g = *(*int32)(unsafe.Add(b, uint32(j)+52))
	if f|g == 0 {
		d = -1
		goto a
	}
	if g != 0 {
		goto w
	}
x:
	if f != 0 {
		goto y
	}
f:
	d = 0
a:
	if d <= 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5307(m, c+12, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
g:
	q = l4
	goto h
i:
	h = 33
	goto j
l:
	z = *(*int32)(unsafe.Add(b, uint32(c)+104))
	base.MemoryCopy(m, c+36+z*l, k, e)
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	goto o
p:
	s = h | 4
	goto q
e:
	m.StepsLeft = a - 1
	Fn5308(m, c+12, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto c
r:
	j = 0
	goto v
s:
	i = t
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if C == 14 {
		v = i
		goto u
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if u != 0 {
		i = u
		goto z
	}
	goto t
w:
	n = 1
	m.StepsLeft = a - 1
	E = Fn5031(m, g, 8804131)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		d = n
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn5031(m, g, 8804096)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		d = n
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5031(m, g, 8804202)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		d = n
		goto a
	}
	goto x
y:
	o = 1
	m.StepsLeft = a - 1
	H = Fn5031(m, f, 8704455)
	b = m.M
	a = m.StepsLeft
	if H != 0 {
		d = o
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn5031(m, f, 8704403)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		d = o
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn5031(m, f, 8704564)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		d = o
		goto a
	}
	goto f
	goto f
}
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, e, f, r, g, h, s, i, j, t, u, v, w int32
	var x, k, y, z, l, A, B, n, C, D, E int32
	var d int64
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn5440(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn5338(m, v, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		goto p
	}
c:
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn5028(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	h = Fn5028(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	if h == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = b - 1
	j = Fn5339(m, 0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	if j == 0 {
		goto b
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
n:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5081(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, d, e, w, f, l, x, n, o, g, y, z, i, p, A int32
	var q, r, s, t, h, B, C, j, u, c int32
	_, _ = y, B
	k = 0
	v = m.G0
	d = v - 32
	m.G0 = d
	if l0 == k {
		c = k
		goto a
	}
	e = 1
	if l2 <= 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w <= 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+36))
	switch x {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	case 4:
		goto e
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
e:
	i = l1
	p = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = A - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto g
	}
	r = 0
h:
	if r == 0 {
		goto i
	}
	j = 1
	u = p - j
	if u != 0 {
		i = i + j
		p = u
		goto f
	}
	c = j
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	m.StepsLeft = b - 1
	y = Fn5336(m, l0, n, 528, 2, o, g, g, g, 8950127, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
	goto a
c:
	c = 0
	goto a
b:
	m.StepsLeft = b
	return 0
g:
	r = base.B2i32(uint32(q) <= 23)
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	h = 0
	m.StepsLeft = b - 1
	B = Fn5336(m, l0, s, 504, 2, t, h, h, h, 8965890, d+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = h
	goto a
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, s, D, t, E, g, i, j, k, l, u, F, v int32
	var d, G, h, e, n, o, p, q, w, H, x, f, I, y, J, K int32
	var z, L, N, O, P int32
	var r int64
	if l0 != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	c = m.T0[B].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	if l1 != 0 {
		goto j
	}
k:
	if l2 != 0 {
		goto l
	}
m:
	if l0 == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == j {
		goto p
	}
	if i == 0 {
		goto q
	}
	if j == 0 {
		goto r
	}
	k = i
	l = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u != F {
		goto t
	}
	v = 1
	if u != 0 {
		k = k + v
		l = l + v
		goto s
	}
	d = 1
b:
	if d != 0 {
		goto u
	}
v:
	h = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == o {
		goto x
	}
	if n == 0 {
		goto y
	}
	if o == 0 {
		goto z
	}
	p = n
	q = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != H {
		goto B
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto A
	}
	f = 1
c:
	if f == 0 {
		h = e
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == 0 {
		h = e
		goto f
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		goto C
	}
D:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto E
	}
g:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return c
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 1 {
		goto e
	}
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	s = Fn5028(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if s == 0 {
		goto d
	}
	goto k
l:
	m.StepsLeft = b - 1
	t = Fn5028(m, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b
	return c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	m.StepsLeft = b
	return c
p:
	d = 1
	goto b
q:
	d = 0
	goto b
r:
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != 0 {
		goto d
	}
	goto v
x:
	f = 1
	goto c
y:
	f = 0
	goto c
z:
	f = 0
	goto c
B:
	f = 0
	goto c
C:
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto D
E:
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5533(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, q, h, r, i float64
	var s, c, f, g, t, u, v, w, j, x, y, z, d, e, A, B int32
	var C, D, E, F, G int32
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch s {
	case 0:
		goto e
	case 1, 9:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		i = float64(0)
	case 8:
		goto j
	}
k:
	m.StepsLeft = a
	return i
d:
	k = *(*float64)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a
	return k
j:
	r = *(*float64)(unsafe.Add(b, _consts[92]))
	i = r
	goto k
g:
	G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if G != 0 {
		goto l
	}
	h = float64(0)
m:
	m.StepsLeft = a
	return h
h:
	q = *(*float64)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a
	return q
i:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	p = Fn5534(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return p
f:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto n
	}
b:
	m.StepsLeft = a - 1
	t = Fn5028(m, 8986334)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
o:
	if d == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	o = Fn5534(m, d)
	b = m.M
	a = m.StepsLeft
	D = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
e:
	l = *(*float64)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a
	return l
n:
	if 2 <= f {
		goto q
	}
	j = g
r:
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	y = Fn5447(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = y
		goto o
	}
a:
	m.StepsLeft = a
	return float64(0)
q:
	m.StepsLeft = a - 1
	Fn5522(m, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = w
	goto r
p:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+132))
	B = *(*int32)(unsafe.Add(b, uint32(e)+128))
	m.StepsLeft = a - 1
	Fn5490(m, A, 0, B, 12, e+136)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	n = *(*float64)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a
	return n
l:
	h = float64(1)
	goto m
}
func Fn5542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, u, j, k, l, f, h, v, d, w, n, x, o, y int32
	var z, p, A, B, C, D, E, e, q, F, r, G, H, I, J, s int32
	var g int64
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	s = c
e:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
d:
	if l0 == 0 {
		s = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto h
	}
	r = j
i:
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
h:
	l = 0
	f = k
	h = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(v+h)))
	if d == 0 {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 18 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		e = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x == 18 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto m
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = E
b:
	q = l + 1
	if q < e {
		l = q
		f = e
		h = h + 4
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = F
	goto i
k:
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5551(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, f, j, r, s, t, k, u, v, w, x, l, d int32
	var n, g, o, y, z, A, p, B, C, D, E, F, G, H, I, q int32
	var J, K, L, N, O, P, Q int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	if e != 0 {
		goto d
	}
e:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn5108(m, H, 2908)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = q
	J = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5108(m, J, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	L = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn5108(m, L, 2909)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	m.StepsLeft = a - 1
	Fn5492(m, l0+136)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if l != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
f:
	c = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto j
	}
	goto g
k:
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if j != 0 {
		goto m
	}
	k = f
n:
	u = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)+4))
		k = t
		goto n
	}
a:
	m.StepsLeft = a
	return
h:
	d = l
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+24))
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto o
	}
	goto i
p:
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if o != 0 {
		goto r
	}
	p = g
s:
	B = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto q
r:
	y = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+4))
	p = A
	goto s
}
func Fn5606(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, p, q, g, r, s, e, h int32
	var d, i, j float64
	k = m.G0
	c = k - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 3 {
		e = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn5559(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 3 {
		e = g
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, c+32)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
d:
	d = *(*float64)(unsafe.Add(a, uint32(e)+16))
	h = 0
	if base.B2i32(base.F64_ge(d, float64(-0.5)) == h)|base.B2i32(base.F64_lt(d, float64(0.5)) == h) == h {
		goto g
	}
	i = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, i), float64(0.5)) != 0 {
		goto h
	}
	j = i
i:
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = j
	goto a
g:
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_copysign(float64(0), d)
	goto a
h:
	j = base.F64_add(i, float64(1))
	goto i
}
func Fn5610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, r, E, F, e, G, H, I, J, K, L, l, N, O, f int32
	var s, t, P, c, n, Q, u, R, S, g, T, U, V, W, X, Y int32
	var o, Z, aa, h, v, w, ab, x, ac, ad, y, ae, d, p, af, z int32
	var ag, ah, i, ai, aj, ak, al, am, an, q, ao, ap, j, A, B, aq int32
	var C, ar, as, at int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch D - 10 {
	case 0:
		goto g
	case 1:
		goto d
	default:
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != -1 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != -1 {
		goto l
	}
m:
	if f == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+212))
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = at - 1
d:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = F + r*40
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G != 10 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 6 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != 1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = L - 4
	if base.B2i32(9 < uint32(l))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(l)%32))&1 == 0) != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 4999 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = s + 1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = P + t*40
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Q - 10 {
	case 0:
		goto n
	case 1:
		goto e
	default:
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != -1 {
		goto q
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != -1 {
		goto s
	}
t:
	if h == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = ad - 1
e:
	goto k
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == -1 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != -1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	g = S + u*40
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 10 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U != 6 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V != -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W != 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = Y - 4
	if base.B2i32(9 < uint32(o))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(o)%32))&1 == 0) != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 4999 < v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = v + 1
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn5610(m, l0, ab+w*40)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn5610(m, l0, ac+x*40)
	a = m.M
	b = m.StepsLeft
	goto t
l:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ae + y*40
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	switch af - 10 {
	case 0:
		goto u
	case 1:
		goto f
	default:
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B != -1 {
		goto x
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != -1 {
		goto z
	}
A:
	if j == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+212))
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = as - 1
f:
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag != -1 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = ah + z*40
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai != 10 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj != 6 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak != -1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al != 1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = an - 4
	if base.B2i32(9 < uint32(q))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(q)%32))&1 == 0) != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	goto c
v:
	A = *(*int32)(unsafe.Add(a, uint32(j)+212))
	if 4999 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = A + 1
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn5610(m, l0, aq+B*40)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn5610(m, l0, ar+C*40)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn5715(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, d, e, F, c, u, j, G, H, h, I, J, K, k, l int32
	var n, o, v, L, w, f, p, q, r, s, x, N, y, g, z, O int32
	var P, Q, R, S, T, t, U, A, V, W, B, X, Y, C, D, Z int32
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i < E {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b
	return
g:
	d = i
	e = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = F + d*24
	if 4 < e {
		t = e
		goto e
	}
	if d != 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn5716(m, l0, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	t = e + 1
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&1 != 0 {
		goto l
	}
m:
	D = d + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D < Z {
		d = D
		e = t
		goto i
	}
	goto h
j:
	u = d
	j = 20
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = H + j
	I = *(*int32)(unsafe.Add(a, uint32(h-20)))
	if G != I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if J != K {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if k == l {
		goto o
	}
	if k == 0 {
		goto p
	}
	if l == 0 {
		goto q
	}
	n = k
	o = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v != L {
		goto s
	}
	w = 1
	if v != 0 {
		n = n + w
		o = o + w
		goto r
	}
	f = 1
a:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == q {
		goto t
	}
	if p == 0 {
		goto u
	}
	if q == 0 {
		goto v
	}
	r = p
	s = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != N {
		goto x
	}
	y = 1
	if x != 0 {
		r = r + y
		s = s + y
		goto w
	}
	g = 1
b:
	if g != 0 {
		t = e
		goto e
	}
d:
	z = u - 1
	if z != 0 {
		u = z
		j = j + 24
		goto n
	}
	goto k
o:
	f = 1
	goto a
p:
	f = 0
	goto a
q:
	f = 0
	goto a
s:
	f = 0
	goto a
t:
	g = 1
	goto b
u:
	g = 0
	goto b
v:
	g = 0
	goto b
x:
	g = 0
	goto b
c:
	m.StepsLeft = b
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B != 0 {
		goto A
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	goto m
y:
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto z
A:
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, g, q, h, r, s, t, i, u, v, f, w, j int32
	var k, x, l, y, z, A, c, n, B, C, D, E, F int32
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	goto c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = l1
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u < v {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5519(m, d, 4, l0+76, 40)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	c = f
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 171798691840
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	if e != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto j
	}
	h = 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, g, h, s, 19, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i != 0 {
		c = i
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = q
	goto k
i:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto l
	}
	l = j
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, k, l, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = x
	goto m
}
func Fn5803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, f, g, s, h, t, u, v, c, k, w, x, i, q int32
	var y, z, A, r, B, l, n, C, D, j, E, F, G, H, I, J int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != 0 {
		goto f
	}
	f = o
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(g) {
		d = e
		goto a
	}
	if int32(1)<<(uint(g)%32)&408 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+40))
	d = J
a:
	m.StepsLeft = b
	return d
f:
	f = p
	goto g
h:
	if g != 2 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != 3 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b
	return v
i:
	if g != 18 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b
	return s
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto j
	}
	if c == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if x&7 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + (y - i)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = A
k:
	m.StepsLeft = b - 1
	Fn5411(m, r, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	if l == n {
		j = n
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if C&3 != 0 {
		j = n
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	j = D
e:
	if j != 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn5763(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn5132(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn5129(m, 50)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = H
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	k = Fn5129(m, 50)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k
	if k != 0 {
		r = k
		goto k
	}
	d = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn5805(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, F, g, G, t, d, H, o, u, p, q, v, I, w, h int32
	var J, i, x, r, s, y, K, z, j, A, B, L, C, N, O, P int32
	var Q, R, e, k, S, D, T, E, U, l, V, W, X, n int32
	c = 0
	if l0 == c {
		n = c
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		n = c
		goto c
	}
	if f == 0 {
		e = c
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if F == 18 {
		e = c
		goto b
	}
	g = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if G != 1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(g)+44))
	if t == 0 {
		goto f
	}
	d = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if H == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = 8628772
	if o == u {
		goto l
	}
	if o == 0 {
		goto m
	}
	p = o
	q = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if v != I {
		goto o
	}
	w = 1
	if v != 0 {
		p = p + w
		q = q + w
		goto n
	}
	h = 1
d:
	if h == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+36))
	i = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if i == 8702540 {
		goto h
	}
	x = 8702540
	if i == x {
		goto p
	}
	if i == 0 {
		goto q
	}
	r = i
	s = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != K {
		goto s
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto r
	}
	j = 1
e:
	if j != 0 {
		goto h
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if A != 0 {
		d = A
		goto k
	}
f:
	B = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if B != 0 {
		g = B
		goto j
	}
	e = c
b:
	k = e
t:
	if k == 0 {
		n = c
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	D = Fn5512(m, S, k, -1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if D == 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = D
c:
	m.StepsLeft = a
	return n
w:
	L = *(*int32)(unsafe.Add(b, uint32(d)+4))
	C = L - 2
	if C != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	N = Fn5447(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto t
h:
	goto w
l:
	h = 1
	goto d
m:
	h = 0
	goto d
o:
	h = 0
	goto d
p:
	j = 1
	goto e
q:
	j = 0
	goto e
s:
	j = 0
	goto e
y:
	P = *(*int32)(unsafe.Add(b, uint32(d)+48))
	m.StepsLeft = a - 1
	Q = Fn5028(m, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto b
x:
	if C == 14 {
		goto y
	}
	e = c
	goto b
a:
	m.StepsLeft = a
	return 0
u:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if E != 0 {
		goto z
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5490(m, l, l, l, 1, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto v
z:
	m.StepsLeft = a - 1
	Fn6019(m, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, k, l, n, c, o, p, q, r, s, t, e, g int32
	var u, v, w, x, f int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if d&536870912 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d | 536870912
	if d&64 != 0 {
		goto e
	}
	if d&128 != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 1 {
		e = c
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if q&32 != 0 {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn5882(m, l0, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		f = -1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	e = t
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if g&256 != 0 {
		goto h
	}
	if g&64 != 0 {
		goto i
	}
	if g&128 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = x | 128
a:
	f = 0
c:
	m.StepsLeft = b
	return f
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j != 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8666054, 8735560)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return -1
	}
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if l != 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8666054, 8735496)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
g:
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8666054, 8735596)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = u | 256
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = w | 64
	goto a
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, am, an, K, p, q, L, ao, N, f, r, O, s, t, P, ap int32
	var Q, g, R, u, v, S, aq, T, h, w, U, x, y, V, ar, W int32
	var i, X, z, A, Y, as, Z, j, B, aa, C, D, ab, at, ac, k int32
	var ad, E, F, ae, au, af, l, d, ag, G, H, ah, av, ai, n, aj int32
	var I, J, ak, aw, al, o, e, ax, ay int32
	m.StepsLeft = a - 1
	c = Fn5972(m, l0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	if l4 == 0 {
		goto a
	}
	K = 8598500
	if l3 == K {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	p = l3
	q = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if L != ao {
		goto q
	}
	N = 1
	if L != 0 {
		p = p + N
		q = q + N
		goto p
	}
	f = 1
c:
	if f != 0 {
		goto r
	}
	R = 8662809
	if l3 == R {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	u = l3
	v = R
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if S != aq {
		goto v
	}
	T = 1
	if S != 0 {
		u = u + T
		v = v + T
		goto u
	}
	h = 1
d:
	if h != 0 {
		goto w
	}
	X = 8568643
	if l3 == X {
		goto x
	}
	if l3 == 0 {
		goto y
	}
	z = l3
	A = X
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if Y != as {
		goto A
	}
	Z = 1
	if Y != 0 {
		z = z + Z
		A = A + Z
		goto z
	}
	j = 1
e:
	if j != 0 {
		goto B
	}
	ad = 8568658
	if l3 == ad {
		goto C
	}
	if l3 == 0 {
		goto D
	}
	E = l3
	F = ad
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ae != au {
		goto F
	}
	af = 1
	if ae != 0 {
		E = E + af
		F = F + af
		goto E
	}
	l = 1
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l != 0 {
		goto G
	}
	aj = 8891307
	if d == aj {
		goto H
	}
	if d == 0 {
		goto I
	}
	I = d
	J = aj
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if ak != aw {
		goto K
	}
	al = 1
	if ak != 0 {
		I = I + al
		J = J + al
		goto J
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	e = 5
b:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = e
a:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l5
	ax = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = ax | 2
	ay = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if ay != 0 {
		goto L
	}
M:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn5826(m, l0, 8643264, 8914878)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto l
	}
	m.StepsLeft = a
	return -1
n:
	f = 1
	goto c
o:
	f = 0
	goto c
q:
	f = 0
	goto c
r:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	O = 8700969
	if r == O {
		goto N
	}
	if r == 0 {
		goto O
	}
	s = r
	t = O
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if P != ap {
		goto Q
	}
	Q = 1
	if P != 0 {
		s = s + Q
		t = t + Q
		goto P
	}
	g = 1
h:
	if g == 0 {
		goto a
	}
	e = 2
	goto b
N:
	g = 1
	goto h
O:
	g = 0
	goto h
Q:
	g = 0
	goto h
s:
	h = 1
	goto d
t:
	h = 0
	goto d
v:
	h = 0
	goto d
w:
	w = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = 8700969
	if w == U {
		goto R
	}
	if w == 0 {
		goto S
	}
	x = w
	y = U
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if V != ar {
		goto U
	}
	W = 1
	if V != 0 {
		x = x + W
		y = y + W
		goto T
	}
	i = 1
i:
	if i == 0 {
		goto a
	}
	e = 1
	goto b
R:
	i = 1
	goto i
S:
	i = 0
	goto i
U:
	i = 0
	goto i
x:
	j = 1
	goto e
y:
	j = 0
	goto e
A:
	j = 0
	goto e
B:
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = 8700969
	if B == aa {
		goto V
	}
	if B == 0 {
		goto W
	}
	C = B
	D = aa
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ab != at {
		goto Y
	}
	ac = 1
	if ab != 0 {
		C = C + ac
		D = D + ac
		goto X
	}
	k = 1
j:
	if k == 0 {
		goto a
	}
	e = 3
	goto b
V:
	k = 1
	goto j
W:
	k = 0
	goto j
Y:
	k = 0
	goto j
C:
	l = 1
	goto f
D:
	l = 0
	goto f
F:
	l = 0
	goto f
G:
	ag = 8700969
	if d == ag {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	G = d
	H = ag
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ah != av {
		goto ac
	}
	ai = 1
	if ah != 0 {
		G = G + ai
		H = H + ai
		goto ab
	}
	n = 1
k:
	if n == 0 {
		goto a
	}
	e = 4
	goto b
Z:
	n = 1
	goto k
aa:
	n = 0
	goto k
ac:
	n = 0
	goto k
H:
	o = 1
	goto g
I:
	o = 0
	goto g
K:
	o = 0
	goto g
L:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 17
	goto M
}
func Fn5934(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, k, l, c, s, n, f, o, p, q, d, g, r int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	g = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	if r != 0 {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 0 {
		goto g
	}
	d = q
	goto a
h:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if p == 0 {
		goto i
	}
	d = p
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l1
	m.StepsLeft = a
	return
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == 0 {
		goto k
	}
	f = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o != 0 {
		f = o
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l1
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch h - 2 {
	case 0, 16, 19:
		goto h
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto m
	case 2, 3:
		goto n
	case 4, 5, 6, 15, 20, 21, 22, 23:
		goto f
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	default:
	}
	if uint32(h-1000) < 12 {
		goto j
	}
m:
	c = 0
	m.StepsLeft = a - 1
	Fn5854(m, c, 3069, c, c, 8437072, c, c, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto r
	}
	goto d
n:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l == 0 {
		goto b
	}
	d = l
	goto a
q:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k == 0 {
		goto b
	}
	d = k
	goto a
p:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j == 0 {
		goto s
	}
	d = j
	goto a
o:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	d = i
	goto a
s:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = l1
	m.StepsLeft = a
	return
r:
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	m.StepsLeft = a
	return
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var L, al, h, N, O, i, x, l, t, u, am, an, ao, P, ap, y int32
	var aq, Q, ar, as, R, at, S, au, z, n, T, a, U, A, V, W int32
	var B, C, av, aw, o, X, Y, ax, ay, f, Z, az, p, aa, D, e int32
	var E, ab, ac, j, F, q, v, w, aA, aB, aC, ad, aD, G, aE, ae int32
	var aF, aG, af, aH, ag, aI, H, r, c, ah, ai, I, J, aJ, aK, s int32
	var aj, ak, aL, aM, g, K, k int32
	L = 0
	al = m.G0
	h = al - 16
	m.G0 = h
	N = (L - l2&1) & 58
	O = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if O < L {
		goto o
	}
	T = O & 255
	if N == T {
		k = l0
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 1
	a = T
p:
	U = 2
	A = int32(uint32(l2)>>(uint(U)%32)) & 1
	if l2&U != 0 {
		goto q
	}
	if A == 0 {
		goto r
	}
	switch a - 47 {
	case 0, 15:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto s
	default:
	}
	if a == 32 {
		goto h
	}
s:
	if a <= 255 {
		goto t
	}
	m.StepsLeft = d - 1
	az = Fn5053(m, a, 10625828)
	b = m.M
	d = m.StepsLeft
	if az|base.B2i32(a == 12295)|(base.B2i32(uint32(a-19968) < 20902)|base.B2i32(uint32(a-12321) < 9)) != 0 {
		p = 1
		goto i
	}
h:
	p = 0
i:
	aa = p
u:
	if aa == 0 {
		k = l0
		goto e
	}
v:
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(l1) < uint32(D) {
		goto l
	}
	e = l0 + D
	E = l1 - D
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= ab {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 4
	j = h + 12
	F = 0
	if base.B2i32(e == F)|base.B2i32(j == F) == F {
		goto y
	}
	if j == 0 {
		goto z
	}
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
z:
	H = -1
m:
	r = H
j:
	if r < 0 {
		k = e
		goto e
	}
	c = r
A:
	if A == 0 {
		goto B
	}
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	default:
	}
	if c == 32 {
		goto f
	}
C:
	if c <= 255 {
		goto D
	}
	J = 1
	m.StepsLeft = d - 1
	aJ = Fn5053(m, c, 10625828)
	b = m.M
	d = m.StepsLeft
	if aJ|base.B2i32(c == 12295)|(base.B2i32(uint32(c-19968) < 20902)|base.B2i32(uint32(c-12321) < 9)) != 0 {
		g = J
		goto c
	}
	m.StepsLeft = d - 1
	aK = Fn5053(m, c, 10626312)
	b = m.M
	d = m.StepsLeft
	if aK != 0 {
		g = J
		goto c
	}
	s = J
E:
	aj = c - 45
	if int32(1)<<(uint(aj)%32)&8195 != 0 {
		goto F
	}
	ak = 0
G:
	if base.B2i32(c == 95)|ak != 0 {
		g = s
		goto c
	}
	if 256 <= c {
		goto H
	}
	if c == 183 {
		g = s
		goto c
	}
f:
	g = 0
c:
	if g == 0 {
		k = e
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(E) < uint32(K) {
		goto l
	}
	e = e + K
	E = E - K
	goto w
e:
	m.G0 = h + 16
	m.StepsLeft = d
	return k
o:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 4
	i = h + 12
	x = 0
	if base.B2i32(l0 == x)|base.B2i32(i == x) == x {
		goto I
	}
	if i == 0 {
		goto J
	}
b:
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
J:
	z = -1
n:
	n = z
k:
	if 0 <= n {
		a = n
		goto p
	}
	k = l0
	goto e
I:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	t = l & 255
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	if 0 <= l {
		goto K
	}
	if u < 2 {
		goto b
	}
	am = int32(*(*int8)(unsafe.Add(b, uint32(l0)+1)))
	if -65 < am {
		goto b
	}
	if uint32(l) <= 4294967263 {
		goto L
	}
	if u == 2 {
		goto b
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(l0)+2)))
	if -65 < ao {
		goto b
	}
	if uint32(l) <= 4294967279 {
		goto M
	}
	if uint32(u) < 4 {
		goto b
	}
	ar = int32(*(*int8)(unsafe.Add(b, uint32(l0)+3)))
	if -65 < ar {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 4
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	R = t<<18&1835008 | as&63<<12
	if uint32(R-1114112) < 4293918720 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	S = 63
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	n = at&S | au&S<<6 | R
	goto k
K:
	if u <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	n = t
	goto k
L:
	if uint32(l) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 2
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	n = t<<6&1984 | an&63
	goto k
M:
	*(*int32)(unsafe.Add(b, uint32(i))) = 3
	P = t << 12 & 61440
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	y = P | ap&63<<6
	if uint32(y) < 2048 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	Q = y | aq&63
	if uint32(y) < 55296 {
		z = Q
		goto n
	}
	if uint32(P) < 57344 {
		goto b
	}
	z = Q
	goto n
q:
	if A == 0 {
		goto N
	}
	switch a - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto O
	default:
	}
	if a == 32 {
		goto g
	}
O:
	if a <= 255 {
		goto P
	}
	C = 1
	m.StepsLeft = d - 1
	av = Fn5053(m, a, 10625828)
	b = m.M
	d = m.StepsLeft
	if av|base.B2i32(a == 12295)|(base.B2i32(uint32(a-19968) < 20902)|base.B2i32(uint32(a-12321) < 9)) != 0 {
		f = C
		goto d
	}
	m.StepsLeft = d - 1
	aw = Fn5053(m, a, 10626312)
	b = m.M
	d = m.StepsLeft
	if aw != 0 {
		f = C
		goto d
	}
	o = C
Q:
	X = a - 45
	if int32(1)<<(uint(X)%32)&8195 != 0 {
		goto R
	}
	Y = 0
S:
	if base.B2i32(a == 95)|Y != 0 {
		f = o
		goto d
	}
	if 256 <= a {
		goto T
	}
	if a == 183 {
		f = o
		goto d
	}
g:
	f = 0
d:
	if f != 0 {
		goto v
	}
	k = l0
	goto e
N:
	switch a - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto U
	default:
	}
	if a == 32 {
		goto g
	}
U:
	V = 1
	W = 2
	if base.B2i32(uint32(a-48) < 11)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-45) < uint32(W)))|(base.B2i32(a == 183)|base.B2i32(uint32(a-65536) < 917504)|(base.B2i32(uint32(a-65008) < 526)|base.B2i32(uint32(a-63744) < 1232)))|(base.B2i32(uint32(a-12289) < 43007)|base.B2i32(uint32(a-11264) < 1008)|(base.B2i32(uint32(a-8304) < 288)|base.B2i32(uint32(a-8255) < uint32(W)))|(base.B2i32(a&-2 == 8204)|base.B2i32(uint32(a-895) < 7297)|(base.B2i32(uint32(a-248) < 646)|base.B2i32(uint32(a-192) < 23)))) != 0 {
		f = V
		goto d
	}
	if 31 <= uint32(a-216) {
		goto g
	}
	f = V
	goto d
P:
	B = 1
	if base.B2i32(uint32(a-192) < 23)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(uint32(a-48) < 10)|base.B2i32(247 < a)) != 0 {
		f = B
		goto d
	}
	if 31 <= uint32(a-216) {
		o = B
		goto Q
	}
	f = B
	goto d
R:
	Y = base.B2i32(uint32(X) <= 13)
	goto S
T:
	m.StepsLeft = d - 1
	ax = Fn5053(m, a, 10626236)
	b = m.M
	d = m.StepsLeft
	if ax != 0 {
		f = o
		goto d
	}
	m.StepsLeft = d - 1
	ay = Fn5053(m, a, 10626376)
	b = m.M
	d = m.StepsLeft
	if ay != 0 {
		f = o
		goto d
	}
	goto g
r:
	switch a - 47 {
	case 0, 15:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto V
	default:
	}
	if a == 32 {
		goto h
	}
V:
	Z = 1
	if base.B2i32(a == 58)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-65536) < 917504))|(base.B2i32(uint32(a-65008) < 526)|base.B2i32(uint32(a-63744) < 1232)|(base.B2i32(uint32(a-12289) < 43007)|base.B2i32(uint32(a-11264) < 1008)))|(base.B2i32(a&-2 == 8204)|base.B2i32(uint32(a-8304) < 288)|(base.B2i32(uint32(a-895) < 7297)|base.B2i32(uint32(a-880) < 14))|(base.B2i32(uint32(a-248) < 520)|base.B2i32(uint32(a-192) < 23))) != 0 {
		p = Z
		goto i
	}
	if 31 <= uint32(a-216) {
		goto h
	}
	p = Z
	goto i
t:
	if base.B2i32(uint32(a-192) < 23)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(uint32(a-216) < 31)|base.B2i32(247 < a)) != 0 {
		p = 1
		goto i
	}
	aa = base.B2i32(a == 95) | base.B2i32(a == 58)
	goto u
l:
	k = 0
	goto e
x:
	ac = ab & 255
	if N == ac {
		k = e
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 1
	c = ac
	goto A
y:
	q = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	v = q & 255
	w = *(*int32)(unsafe.Add(b, uint32(j)))
	if 0 <= q {
		goto W
	}
	if w < 2 {
		goto a
	}
	aA = int32(*(*int8)(unsafe.Add(b, uint32(e)+1)))
	if -65 < aA {
		goto a
	}
	if uint32(q) <= 4294967263 {
		goto X
	}
	if w == 2 {
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(b, uint32(e)+2)))
	if -65 < aC {
		goto a
	}
	if uint32(q) <= 4294967279 {
		goto Y
	}
	if uint32(w) < 4 {
		goto a
	}
	aF = int32(*(*int8)(unsafe.Add(b, uint32(e)+3)))
	if -65 < aF {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 4
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	af = v<<18&1835008 | aG&63<<12
	if uint32(af-1114112) < 4293918720 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3)))
	ag = 63
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	r = aH&ag | aI&ag<<6 | af
	goto j
W:
	if w <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	r = v
	goto j
X:
	if uint32(q) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 2
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	r = v<<6&1984 | aB&63
	goto j
Y:
	*(*int32)(unsafe.Add(b, uint32(j))) = 3
	ad = v << 12 & 61440
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	G = ad | aD&63<<6
	if uint32(G) < 2048 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	ae = G | aE&63
	if uint32(G) < 55296 {
		H = ae
		goto m
	}
	if uint32(ad) < 57344 {
		goto a
	}
	H = ae
	goto m
B:
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto Z
	default:
	}
	if c == 32 {
		goto f
	}
Z:
	ah = 1
	ai = 2
	if base.B2i32(uint32(c-48) < 11)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(c == 95)|base.B2i32(uint32(c-45) < uint32(ai)))|(base.B2i32(c == 183)|base.B2i32(uint32(c-65536) < 917504)|(base.B2i32(uint32(c-65008) < 526)|base.B2i32(uint32(c-63744) < 1232)))|(base.B2i32(uint32(c-12289) < 43007)|base.B2i32(uint32(c-11264) < 1008)|(base.B2i32(uint32(c-8304) < 288)|base.B2i32(uint32(c-8255) < uint32(ai)))|(base.B2i32(c&-2 == 8204)|base.B2i32(uint32(c-895) < 7297)|(base.B2i32(uint32(c-248) < 646)|base.B2i32(uint32(c-192) < 23)))) != 0 {
		g = ah
		goto c
	}
	if 31 <= uint32(c-216) {
		goto f
	}
	g = ah
	goto c
D:
	I = 1
	if base.B2i32(uint32(c-192) < 23)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(uint32(c-48) < 10)|base.B2i32(247 < c)) != 0 {
		g = I
		goto c
	}
	if 31 <= uint32(c-216) {
		s = I
		goto E
	}
	g = I
	goto c
F:
	ak = base.B2i32(uint32(aj) <= 13)
	goto G
H:
	m.StepsLeft = d - 1
	aL = Fn5053(m, c, 10626236)
	b = m.M
	d = m.StepsLeft
	if aL != 0 {
		g = s
		goto c
	}
	m.StepsLeft = d - 1
	aM = Fn5053(m, c, 10626376)
	b = m.M
	d = m.StepsLeft
	if aM != 0 {
		g = s
		goto c
	}
	goto f
	goto f
}
func Fn6125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var o, p, q, e, G, r, f, k, s, H, t, u, g, v, l, w int32
	var c, d, x, y, z, A, I, h, i, J, B, j, C, D, n, E int32
	var F, K int32
	_ = J
	o = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	p = o - l1
	if 0 < l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = p
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	r = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = r - 1
	k = G + f*20
	s = *(*int32)(unsafe.Add(a, uint32(q+f<<3)))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = u & (g - 1)
	l = t + v<<3
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		goto f
	}
	c = l
	d = 0
	x = v
	y = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 2147483647 {
		goto h
	}
	if y != u {
		h = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q+z<<3)))
	if I == s {
		F = c
		goto i
	}
	h = d
a:
	i = x + 1
	J = base.B2i32(i == g)
	if i == g {
		goto j
	}
	B = i
k:
	if i == g {
		goto l
	}
	j = c + 8
m:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C != 0 {
		c = j
		d = h
		x = B
		y = C
		goto g
	}
	D = j
	n = h
n:
	if n != 0 {
		goto o
	}
	E = D
p:
	F = E
i:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = K
q:
	if p < f {
		r = f
		goto d
	}
	goto c
e:
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	goto q
f:
	D = l
	n = 0
	goto n
h:
	if d != 0 {
		goto r
	}
	A = c
s:
	h = A
	goto a
r:
	A = d
	goto s
j:
	B = 0
	goto k
l:
	j = t
	goto m
o:
	E = n
	goto p
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, h, r, c, s, t, u, v, w, x, f, i, g, y int32
	var j, z, A, k, B, C, l, n, D, o, E, F, G, e, H, I int32
	var J, K int32
	m.StepsLeft = b - 1
	d = Fn6052(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = q & -4097
	m.StepsLeft = b - 1
	h = Fn5270(m, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6042(m, h, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t | 64
	if l2 == 0 {
		e = c
		goto b
	}
	if l3 <= 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	v = Fn5292(m, u, l3, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(x)+16))
	i = 0
	if base.B2i32(f == i)|base.B2i32(c == i) != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + y
g:
	if 0 <= v {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	e = 0
b:
	if e != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn6050(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
h:
	z = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn5271(m, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	H = Fn6061(m, d, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6038(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return d
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, k, d, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, h, i, y, z, j, A, B, C, D int32
	e = m.G0
	c = e + -64
	m.G0 = c
	f = e + -52
	base.MemoryFill(m, f, int32(0), int32(52))
	if l0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	m.StepsLeft = b - 1
	A = Fn5028(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
c:
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	Fn70(m, C, e+-52)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	k = m.G0
	d = k - 16
	m.G0 = d
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(f == g) == g {
		goto e
	}
	j = -1
f:
	m.G0 = d + 16
	if j == 0 {
		goto c
	}
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto g
	}
	i = 0
h:
	m.StepsLeft = b - 1
	y = Fn5495(m, f, x, w, v, u, t, s, r, q, p, o, n, l, i, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
	goto f
g:
	i = 8514042
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn6195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, B, c, C, s, D, i, E, g, t, j, k, l, F, u, v int32
	var n, w, x, G, H, o, y, I, h, p, z, q, J, K, A, r int32
	var L, N, O, P, Q, R, S, T, e, U, V, W, X, d int32
	f = 0
	B = m.G0
	c = B - 160
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	C = Fn17678(m, l0, 8889531)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	i = Fn5169(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		h = l0
		p = f
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	G = Fn5166(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
	y = 1
i:
	m.StepsLeft = a - 1
	Fn5158(m, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		h = o
		p = y
		goto d
	}
	d = 0
b:
	m.G0 = c + 160
	m.StepsLeft = a
	return d
f:
	s = 0
	m.StepsLeft = a - 1
	Fn17415(m, s, 2, 8490366, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	z = 0
	m.StepsLeft = a - 1
	q = Fn3160(m, h, c+12, z)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if base.B2i32(l2 == z)|base.B2i32(q == 0) != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(q)))
	A = *(*int32)(unsafe.Add(b, uint32(K)+12))
	if A == 0 {
		goto c
	}
	r = 0
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	N = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, L, 2, c+16, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto c
	}
	if p == 0 {
		d = r
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = r
	goto b
g:
	t = 8674671
	if base.B2i32(g == t)|0 != 0 {
		goto e
	}
	if g == 0 {
		goto j
	}
	j = g
	k = t
	l = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = F - u
	if v != 0 {
		w = v
		goto l
	}
	if l == 0 {
		goto e
	}
	n = 1
	if u != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto k
	}
e:
	w = 0
l:
	x = w
m:
	if x != 0 {
		o = l0
		y = f
		goto i
	}
	goto h
j:
	x = -1
	goto m
c:
	m.StepsLeft = a - 1
	R = Fn6166(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn3165(m, T, l1, 8, 0, R)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	if p == 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = e
	goto b
n:
	V = *(*int32)(unsafe.Add(b, uint32(e)+84))
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = V | 128
	goto o
}
func Fn6366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, q, C, D, E, f, g, h, F, c, r, G, s, t, i int32
	var H, j, k, l, u, v, w, n, x, o, d int32
	var y, I, z, p, J, K, L, A int64
	B = m.G0
	e = B - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = m.T0[E].(func(*base.Module, int32, int32) int64)(m, C, D)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	z = y & I
	p = z
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.I32_wrap_i64(p) << 6
	h = 3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(F+g+8)))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int64)(unsafe.Add(a, uint32(G+g)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if K == y {
		goto g
	}
h:
	if h != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	A = L & (p + 1)
	if A != z {
		p = A
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
b:
	g = g + 16
	h = h - 1
	goto e
f:
	r = 0
	if q|base.B2i32(h == r) != 0 {
		d = r
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != H {
		d = c
		goto a
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = s
	l = t
	u = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto k
	}
	o = v - w
c:
	if o == 0 {
		d = c
		goto a
	}
	goto h
k:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto j
	}
	o = j
	goto c
i:
	d = 0
	goto a
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var H, d, c, aB, aC, i, j, bh, I, bi, bj, bk, bl, bm, J, aD int32
	var aE, aF, K, bn, aG, aH, bo, L, bp, N, O, aI, bq, br, bs, bt int32
	var bu, k, l, bv, P, bw, bx, by, bz, bA, Q, aJ, aK, aL, R, bB int32
	var aM, aN, bC, S, bD, T, U, aO, bE, bF, bG, bH, n, s, V, aP int32
	var aQ, bI, W, bJ, e, o, bK, X, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var Y, t, Z, u, bT, bU, bV, bW, v, aa, bX, bY, bZ, b0, b1, b2 int32
	var aR, b3, b4, f, p, b5, ab, b6, b7, b8, b9, ca, cb, cc, cd, ac int32
	var w, ad, x, ce, cf, cg, ch, y, ae, ci, cj, ck, cl, cm, cn, aS int32
	var co, cp, g, q, cq, af, cr, cs, ct, cu, cv, cw, cx, cy, ag, z int32
	var ah, A, cz, cA, cB, cC, B, ai, cD, cE, cF, cG, cH, cI, aT, cJ int32
	var cK, cL, h, r, cM, aj, cN, cO, cP, cQ, cR, cS, cT, cU, ak, C int32
	var al, D, cV, cW, cX, cY, E, am, cZ, c0, c1, c2, c3, c4 int32
	var c5, an, c6, em, c7, en, ao, c8, eo, c9, ep, da, db, dc, F, dd int64
	var eq, de, df, dg, er, dh, es, ap, di, et, dj, eu, dk, dl, aq, dm int64
	var ev, dn, ew, ar, do, ex, dp, ey, dq, aU, dr, G, ds, ez, dt, aV int64
	var du, eA, dv, eB, as, dw, eC, dx, eD, dy, dz, aW, dA, at, dB, eE int64
	var eF, dC, eG, eH, au, dD, eI, eJ, dE, eK, eL, dF, aX, aY, aZ, eM int64
	var eN, dG, a0, dH, eO, eP, dI, eQ, dJ, eR, dK, dL, a1, dM, av, dN int64
	var eS, eT, dO, eU, eV, aw, dP, eW, eX, dQ, eY, eZ, dR, a2, a3, a4 int64
	var e0, e1, dS, a5, dT, e2, e3, dU, e4, dV, e5, dW, dX, a6, dY, ax int64
	var dZ, e6, e7, d0, e8, e9, ay, d1, fa, fb, d2, fc, fd, d3, a7, a8 int64
	var a9, fe, ff, d4, ba, d5, fg, fh, d6, fi, d7, fj, d8, d9, bb, ea int64
	var az, eb, fk, fl, ec, fm, fn, aA, ed, fo, fp, ee, fq, fr, ef, bc int64
	var bd, be, fs, ft, eg, bf, eh, fu, fv, ei, fw, ej, fx, ek, el, bg int64
	if l4 <= l2 {
		goto h
	}
	H = l2
	d = l3
	c = l4
	aB = l1
i:
	if H <= 0 {
		goto j
	}
	bt = l0 + c<<2
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	dl = 0
	if c <= 0 {
		goto k
	}
	if 4 <= uint32(c) {
		goto l
	}
	aJ = l0
	aK = d
	aL = c
	dr = dl
m:
	G = base.I64_extend_i32_u(bu)
	R = 0
	ds = dr
	bB = aL
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(aK+R))))
	dt = ez*G + ds
	*(*uint32)(unsafe.Add(a, uint32(aJ+R))) = uint32(dt)
	aM = R + 4
	aV = int64(uint64(dt) >> 32)
	aN = bB - 1
	if aN != 0 {
		R = aM
		ds = aV
		bB = aN
		goto n
	}
	if uint32(aL) < 4 {
		aW = aV
		goto c
	}
	bC = 0
	S = bC
	bD = bC
	du = aV
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + (aJ + aM)
	U = S + (aK + aM)
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	dv = eA*G + du
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(dv)
	aO = 4
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(U+aO))))
	as = 32
	dw = eB*G + int64(uint64(dv)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+aO))) = uint32(dw)
	bE = 8
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(U+bE))))
	dx = eC*G + int64(uint64(dw)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+bE))) = uint32(dx)
	bF = 12
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(U+bF))))
	dy = eD*G + int64(uint64(dx)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+bF))) = uint32(dy)
	dz = int64(uint64(dy) >> (uint(as) % 64))
	bG = bD + aO
	if aN != bG {
		S = S + 16
		bD = bG
		du = dz
		goto o
	}
	aW = dz
c:
	bH = base.I32_wrap_i64(aW)
p:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bH
	if H == 1 {
		goto a
	}
	n = H
	s = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = s + bt
	aP = 4
	aQ = l0 + s
	bI = aQ + aP
	W = s + aB
	bJ = *(*int32)(unsafe.Add(a, uint32(W+aP)))
	dA = 0
	if c <= 0 {
		goto r
	}
	if 4 <= uint32(c) {
		goto s
	}
	t = bI
	Z = d
	u = c
	aY = dA
t:
	aZ = base.I64_extend_i32_u(bJ)
	if u&1 != 0 {
		goto u
	}
	bU = t
	bV = Z
	a0 = aY
	bW = u
v:
	if u == 1 {
		a1 = a0
		goto d
	}
	v = bU
	aa = bV
	bX = bW
	dH = a0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	dI = dH + eO + eP*aZ
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(dI)
	bY = 4
	bZ = v + bY
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	dJ = 32
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(aa+bY))))
	dK = eQ + int64(uint64(dI)>>(uint(dJ)%64)) + eR*aZ
	*(*uint32)(unsafe.Add(a, uint32(bZ))) = uint32(dK)
	dL = int64(uint64(dK) >> (uint(dJ) % 64))
	b0 = 8
	b1 = bX - 2
	if b1 != 0 {
		v = v + b0
		aa = aa + b0
		bX = b1
		dH = dL
		goto w
	}
	a1 = dL
d:
	b2 = base.I32_wrap_i64(a1)
x:
	*(*int32)(unsafe.Add(a, uint32(V+aP))) = b2
	if n == 2 {
		goto a
	}
	aR = 8
	b3 = aQ + aR
	b4 = *(*int32)(unsafe.Add(a, uint32(W+aR)))
	dM = 0
	if c <= 0 {
		goto y
	}
	if 4 <= uint32(c) {
		goto z
	}
	w = b3
	ad = d
	x = c
	a3 = dM
A:
	a4 = base.I64_extend_i32_u(b4)
	if x&1 != 0 {
		goto B
	}
	cf = w
	cg = ad
	a5 = a3
	ch = x
C:
	if x == 1 {
		a6 = a5
		goto e
	}
	y = cf
	ae = cg
	ci = ch
	dT = a5
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	dU = dT + e2 + e3*a4
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(dU)
	cj = 4
	ck = y + cj
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(ck))))
	dV = 32
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(ae+cj))))
	dW = e4 + int64(uint64(dU)>>(uint(dV)%64)) + e5*a4
	*(*uint32)(unsafe.Add(a, uint32(ck))) = uint32(dW)
	dX = int64(uint64(dW) >> (uint(dV) % 64))
	cl = 8
	cm = ci - 2
	if cm != 0 {
		y = y + cl
		ae = ae + cl
		ci = cm
		dT = dX
		goto D
	}
	a6 = dX
e:
	cn = base.I32_wrap_i64(a6)
E:
	*(*int32)(unsafe.Add(a, uint32(V+aR))) = cn
	if uint32(n) < 4 {
		goto a
	}
	aS = 12
	co = aQ + aS
	cp = *(*int32)(unsafe.Add(a, uint32(W+aS)))
	dY = 0
	if c <= 0 {
		goto F
	}
	if 4 <= uint32(c) {
		goto G
	}
	z = co
	ah = d
	A = c
	a8 = dY
H:
	a9 = base.I64_extend_i32_u(cp)
	if A&1 != 0 {
		goto I
	}
	cA = z
	cB = ah
	ba = a8
	cC = A
J:
	if A == 1 {
		bb = ba
		goto f
	}
	B = cA
	ai = cB
	cD = cC
	d5 = ba
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	d6 = d5 + fg + fh*a9
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(d6)
	cE = 4
	cF = B + cE
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	d7 = 32
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+cE))))
	d8 = fi + int64(uint64(d6)>>(uint(d7)%64)) + fj*a9
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(d8)
	d9 = int64(uint64(d8) >> (uint(d7) % 64))
	cG = 8
	cH = cD - 2
	if cH != 0 {
		B = B + cG
		ai = ai + cG
		cD = cH
		d5 = d9
		goto K
	}
	bb = d9
f:
	cI = base.I32_wrap_i64(bb)
L:
	*(*int32)(unsafe.Add(a, uint32(V+aS))) = cI
	if n == 4 {
		goto a
	}
	aT = 16
	cJ = s + aT
	cK = cJ + l0
	cL = *(*int32)(unsafe.Add(a, uint32(W+aT)))
	ea = 0
	if c <= 0 {
		goto M
	}
	if 4 <= uint32(c) {
		goto N
	}
	C = cK
	al = d
	D = c
	bd = ea
O:
	be = base.I64_extend_i32_u(cL)
	if D&1 != 0 {
		goto P
	}
	cW = C
	cX = al
	bf = bd
	cY = D
Q:
	if D == 1 {
		bg = bf
		goto g
	}
	E = cW
	am = cX
	cZ = cY
	eh = bf
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	ei = eh + fu + fv*be
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(ei)
	c0 = 4
	c1 = E + c0
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(c1))))
	ej = 32
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(am+c0))))
	ek = fw + int64(uint64(ei)>>(uint(ej)%64)) + fx*be
	*(*uint32)(unsafe.Add(a, uint32(c1))) = uint32(ek)
	el = int64(uint64(ek) >> (uint(ej) % 64))
	c2 = 8
	c3 = cZ - 2
	if c3 != 0 {
		E = E + c2
		am = am + c2
		cZ = c3
		eh = el
		goto R
	}
	bg = el
g:
	c4 = base.I32_wrap_i64(bg)
S:
	*(*int32)(unsafe.Add(a, uint32(V+aT))) = c4
	if 5 < uint32(n) {
		n = n - 4
		s = cJ
		goto q
	}
a:
	m.StepsLeft = b
	return
h:
	H = l4
	d = l1
	c = l2
	aB = l3
	goto i
j:
	aC = 0
	c5 = 0
	if c <= aC {
		goto b
	}
	if 4 <= uint32(c) {
		goto T
	}
	aD = l0
	aE = d
	aF = c
	dc = c5
U:
	F = base.I64_extend_i32_u(aC)
	K = 0
	dd = dc
	bn = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(aE+K))))
	de = eq*F + dd
	*(*uint32)(unsafe.Add(a, uint32(aD+K))) = uint32(de)
	aG = K + 4
	df = int64(uint64(de) >> 32)
	aH = bn - 1
	if aH != 0 {
		K = aG
		dd = df
		bn = aH
		goto V
	}
	if uint32(aF) < 4 {
		goto b
	}
	bo = 0
	L = bo
	bp = bo
	dg = df
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + (aD + aG)
	O = L + (aE + aG)
	er = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	dh = er*F + dg
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(dh)
	aI = 4
	es = int64(*(*uint32)(unsafe.Add(a, uint32(O+aI))))
	ap = 32
	di = es*F + int64(uint64(dh)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+aI))) = uint32(di)
	bq = 8
	et = int64(*(*uint32)(unsafe.Add(a, uint32(O+bq))))
	dj = et*F + int64(uint64(di)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+bq))) = uint32(dj)
	br = 12
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(O+br))))
	dk = eu*F + int64(uint64(dj)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+br))) = uint32(dk)
	bs = bp + aI
	if aH != bs {
		L = L + 16
		bp = bs
		dg = int64(uint64(dk) >> (uint(ap) % 64))
		goto W
	}
b:
	m.StepsLeft = b
	return
T:
	an = base.I64_extend_i32_u(aC)
	i = l0
	j = d
	bh = c
	c6 = c5
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	c7 = em*an + c6
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(c7)
	I = 4
	en = int64(*(*uint32)(unsafe.Add(a, uint32(j+I))))
	ao = 32
	c8 = en*an + int64(uint64(c7)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+I))) = uint32(c8)
	bi = 8
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(j+bi))))
	c9 = eo*an + int64(uint64(c8)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+bi))) = uint32(c9)
	bj = 12
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(j+bj))))
	da = ep*an + int64(uint64(c9)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+bj))) = uint32(da)
	db = int64(uint64(da) >> (uint(ao) % 64))
	bk = 16
	bl = i + bk
	bm = j + bk
	J = bh - I
	if uint32(I) <= uint32(J) {
		i = bl
		j = bm
		bh = J
		c6 = db
		goto X
	}
	if J == 0 {
		goto b
	}
	aD = bl
	aE = bm
	aF = J
	dc = db
	goto U
k:
	bH = 0
	goto p
l:
	aq = base.I64_extend_i32_u(bu)
	k = l0
	l = d
	bv = c
	dm = dl
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	dn = ev*aq + dm
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(dn)
	P = 4
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(l+P))))
	ar = 32
	do = ew*aq + int64(uint64(dn)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+P))) = uint32(do)
	bw = 8
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(l+bw))))
	dp = ex*aq + int64(uint64(do)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+bw))) = uint32(dp)
	bx = 12
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(l+bx))))
	dq = ey*aq + int64(uint64(dp)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+bx))) = uint32(dq)
	aU = int64(uint64(dq) >> (uint(ar) % 64))
	by = 16
	bz = k + by
	bA = l + by
	Q = bv - P
	if uint32(P) <= uint32(Q) {
		k = bz
		l = bA
		bv = Q
		dm = aU
		goto Y
	}
	if Q == 0 {
		aW = aU
		goto c
	}
	aJ = bz
	aK = bA
	aL = Q
	dr = aU
	goto m
r:
	b2 = 0
	goto x
s:
	at = base.I64_extend_i32_u(bJ)
	e = bI
	o = d
	bK = c
	dB = dA
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	dC = dB + eE + eF*at
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(dC)
	X = 4
	bL = e + X
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(o+X))))
	au = 32
	dD = eG + eH*at + int64(uint64(dC)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(dD)
	bM = 8
	bN = e + bM
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(o+bM))))
	dE = eI + eJ*at + int64(uint64(dD)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bN))) = uint32(dE)
	bO = 12
	bP = e + bO
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(o+bO))))
	dF = eK + eL*at + int64(uint64(dE)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bP))) = uint32(dF)
	aX = int64(uint64(dF) >> (uint(au) % 64))
	bQ = 16
	bR = e + bQ
	bS = o + bQ
	Y = bK - X
	if uint32(X) <= uint32(Y) {
		e = bR
		o = bS
		bK = Y
		dB = aX
		goto Z
	}
	if Y == 0 {
		a1 = aX
		goto d
	}
	t = bR
	Z = bS
	u = Y
	aY = aX
	goto t
u:
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	dG = aY + eM + eN*aZ
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(dG)
	bT = 4
	bU = t + bT
	bV = Z + bT
	a0 = int64(uint64(dG) >> 32)
	bW = u - 1
	goto v
y:
	cn = 0
	goto E
z:
	av = base.I64_extend_i32_u(b4)
	f = b3
	p = d
	b5 = c
	dN = dM
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	dO = dN + eS + eT*av
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(dO)
	ab = 4
	b6 = f + ab
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(b6))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(p+ab))))
	aw = 32
	dP = eU + eV*av + int64(uint64(dO)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(b6))) = uint32(dP)
	b7 = 8
	b8 = f + b7
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(p+b7))))
	dQ = eW + eX*av + int64(uint64(dP)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(dQ)
	b9 = 12
	ca = f + b9
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(ca))))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(p+b9))))
	dR = eY + eZ*av + int64(uint64(dQ)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(ca))) = uint32(dR)
	a2 = int64(uint64(dR) >> (uint(aw) % 64))
	cb = 16
	cc = f + cb
	cd = p + cb
	ac = b5 - ab
	if uint32(ab) <= uint32(ac) {
		f = cc
		p = cd
		b5 = ac
		dN = a2
		goto aa
	}
	if ac == 0 {
		a6 = a2
		goto e
	}
	w = cc
	ad = cd
	x = ac
	a3 = a2
	goto A
B:
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	dS = a3 + e0 + e1*a4
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dS)
	ce = 4
	cf = w + ce
	cg = ad + ce
	a5 = int64(uint64(dS) >> 32)
	ch = x - 1
	goto C
F:
	cI = 0
	goto L
G:
	ax = base.I64_extend_i32_u(cp)
	g = co
	q = d
	cq = c
	dZ = dY
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	d0 = dZ + e6 + e7*ax
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(d0)
	af = 4
	cr = g + af
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+af))))
	ay = 32
	d1 = e8 + e9*ax + int64(uint64(d0)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(d1)
	cs = 8
	ct = g + cs
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(q+cs))))
	d2 = fa + fb*ax + int64(uint64(d1)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(d2)
	cu = 12
	cv = g + cu
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(cv))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(q+cu))))
	d3 = fc + fd*ax + int64(uint64(d2)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(cv))) = uint32(d3)
	a7 = int64(uint64(d3) >> (uint(ay) % 64))
	cw = 16
	cx = g + cw
	cy = q + cw
	ag = cq - af
	if uint32(af) <= uint32(ag) {
		g = cx
		q = cy
		cq = ag
		dZ = a7
		goto ab
	}
	if ag == 0 {
		bb = a7
		goto f
	}
	z = cx
	ah = cy
	A = ag
	a8 = a7
	goto H
I:
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	d4 = a8 + fe + ff*a9
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(d4)
	cz = 4
	cA = z + cz
	cB = ah + cz
	ba = int64(uint64(d4) >> 32)
	cC = A - 1
	goto J
M:
	c4 = 0
	goto S
N:
	az = base.I64_extend_i32_u(cL)
	h = cK
	r = d
	cM = c
	eb = ea
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	ec = eb + fk + fl*az
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(ec)
	aj = 4
	cN = h + aj
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(r+aj))))
	aA = 32
	ed = fm + fn*az + int64(uint64(ec)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cN))) = uint32(ed)
	cO = 8
	cP = h + cO
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(cP))))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(r+cO))))
	ee = fo + fp*az + int64(uint64(ed)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cP))) = uint32(ee)
	cQ = 12
	cR = h + cQ
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(cR))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(r+cQ))))
	ef = fq + fr*az + int64(uint64(ee)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cR))) = uint32(ef)
	bc = int64(uint64(ef) >> (uint(aA) % 64))
	cS = 16
	cT = h + cS
	cU = r + cS
	ak = cM - aj
	if uint32(aj) <= uint32(ak) {
		h = cT
		r = cU
		cM = ak
		eb = bc
		goto ac
	}
	if ak == 0 {
		bg = bc
		goto g
	}
	C = cT
	al = cU
	D = ak
	bd = bc
	goto O
P:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	eg = bd + fs + ft*be
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(eg)
	cV = 4
	cW = C + cV
	cX = al + cV
	bf = int64(uint64(eg) >> 32)
	cY = D - 1
	goto Q
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, h, c, q, j, d, e, f, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, k, g, J int32
	var l, n, o int64
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(p == 1) == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != 0 {
		g = i
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	c = Fn11706(m, 76, 8986334, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	d = c + 4
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = j
	l = 0
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(d))) = l
	e = c + 24
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(e))) = n
	f = c + 44
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(f))) = o
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+64)) = 0
	m.StepsLeft = a - 1
	r = Fn6461(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(x == 1) == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	k = c
i:
	g = k
b:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6466(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if w&1 == 0 {
		g = h
		goto b
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn6466(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if B&1 != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn6466(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6466(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if G&1 != 0 {
		goto j
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = I
	goto i
j:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, e, p, f, q, r, g, s, h, t, u, v, w, c int32
	var d, i, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l < l1 {
		goto d
	}
e:
	m.StepsLeft = a
	return l0
d:
	if 16777216 <= l1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f&2 != 0 {
		goto g
	}
	h = l1 << 2
	if f&8 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	v = Fn11707(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
i:
	if c == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i <= 0 {
		goto c
	}
	j = i << 2
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, c, d, j)
c:
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = x << 2
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if y&8 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11712(m, d, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601336)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 3, 114, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601336)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 3, 105, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	t = Fn6394(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto i
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn6396(m, d, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, i, r, s, t, d, j, e, f, u, v, w, x, y int32
	var k, l, z, A, g, n, o, p, B, C, D, E, F int32
	_, _, _, _, _, _ = s, u, x, z, B, E
	q = m.G0
	c = q - 80
	m.G0 = c
	if 0 < l3 {
		goto c
	}
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	h = 1
	i = l3 - h
	if l3 == h {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = r
	m.StepsLeft = a - 1
	s = Fn6312(m, l0, 8848329, c - -64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
	if i != d {
		goto e
	}
	p = d
f:
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8986334
	m.StepsLeft = a - 1
	B = Fn6312(m, l0, 8501794, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	m.StepsLeft = a - 1
	E = Fn6312(m, l0, 8778836, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = l3 - 2
	e = d
	f = l2 + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = w
	m.StepsLeft = a - 1
	x = Fn6312(m, l0, 8848329, c+32)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e + 1
	if 16 <= k {
		goto j
	}
	g = k
k:
	n = 1
	o = j - n
	if o != 0 {
		j = o
		e = g
		f = f + n
		goto g
	}
	p = g
	goto f
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8986334
	m.StepsLeft = a - 1
	u = Fn6312(m, l0, 8501794, c+48)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	l = 0
	m.StepsLeft = a - 1
	z = Fn6312(m, l0, 8986308, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = l
	goto k
}
func Fn6528(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, e, v, f, g int32
	var w, x, y, h, z, i, A, d int32
	_ = l
	j = m.G0
	c = j - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
g:
	d = l0*24 + 12935264
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
c:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = c
	m.StepsLeft = a - 1
	l = Fn11666(m, 64)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn11721(m, 13436772, 3116)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[96]))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == 1 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8606848)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 8, 786703, e, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	goto b
f:
	if 1486 < uint32(l0) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0*24)+uint32(_consts[97])))
	if k == 0 {
		goto c
	}
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	f = *(*int32)(unsafe.Add(b, _consts[98]))
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn6209(m, f, c+24)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		x = *(*int32)(unsafe.Add(b, uint32(g)+4))
		d = x
		goto b
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, h, 8606848)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 8, 101, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = h
	goto b
	goto e
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, f, p, q, r, s, t, c, g, e, h, u, i, j int32
	var v, w, k, x, y, z, l, A int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch q - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8432455)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 124, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8432455)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(c) < uint32(l2) {
		goto f
	}
	if l2 == c {
		goto b
	}
	e = l2 + d
	h = c - l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if u == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8533776)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 126, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	s = Fn6685(m, l1, l2, d, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
f:
	g = l2 - c
	if g != 0 {
		goto i
	}
j:
	if c != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return 1
i:
	base.MemoryFill(m, l1+c, int32(0), g)
	goto j
k:
	base.MemoryCopy(m, l1, d, c)
	goto l
b:
	if l2 != 0 {
		goto m
	}
n:
	m.StepsLeft = a
	return 1
h:
	i = 1
	j = h - i
	if j != 0 {
		e = e + i
		h = j
		goto g
	}
	goto b
m:
	base.MemoryCopy(m, l1, d, l2)
	goto n
}
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, s, h, t, c, i, u, j, v, k, d, e, w, l int32
	var n, x, y, o, z, A, f, B, C, p, D int32
	if l1|l3 != 0 {
		goto d
	}
	g = 0
e:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l4 != q {
		goto f
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = base.B2i32(c == 0)
	if l3 != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u == 0 {
		goto b
	}
	if l1 == 0 {
		f = 1
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto i
	}
	k = 0
	d = c + (base.B2i32(l4 == 4) | i)
	m.StepsLeft = a - 1
	e = Fn11706(m, d, 8986334, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	l = d
	n = e
j:
	if uint32(l) < uint32(c) {
		goto k
	}
	if i == 0 {
		goto l
	}
m:
	f = 1
c:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601286)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, p, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	g = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601286)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 129, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = v
	n = j
	goto j
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601286)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 116, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	base.MemoryCopy(m, n, A, c)
	goto m
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var J, d, b, f, K, q, L, r, N, s, O, t, P, u, Q, v int32
	var R, w, x, g, y, z, A, B, C, n, o, D, E, F, G, H int32
	var j, k, h, c, i, l, S, I, T, p int32
	J = m.G0
	d = J - 16
	m.G0 = d
	if l1 != 0 {
		goto f
	}
g:
	p = 1
e:
	m.G0 = d + 16
	m.StepsLeft = e
	return p
f:
	b = l0
	f = l1
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	switch l2 - 4097 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
	if f <= 0 {
		goto l
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = x & 255
	if 0 <= x {
		j = g
		k = 1
		goto c
	}
	if g&224 == 192 {
		goto m
	}
	if g&240 == 224 {
		goto n
	}
	if g&248 != 240 {
		goto o
	}
	if uint32(f) < 4 {
		goto p
	}
	o = -3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if D&192 != 128 {
		h = o
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < E {
		h = o
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < F {
		h = o
		goto b
	}
	G = D<<12&258048 | g<<18&1835008
	if uint32(G-1114112) < 4293918720 {
		goto q
	}
	H = 63
	j = F&H | E&H<<6 | G
	k = 4
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	h = k
b:
	c = h
a:
	if c < 0 {
		goto r
	}
	i = f - c
	l = b + c
d:
	if l3 != 0 {
		goto s
	}
t:
	if i != 0 {
		b = l
		f = i
		goto h
	}
	goto g
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = O << 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = P<<16 | t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	v = Q<<8 | u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v | R
	w = 4
	i = f - w
	l = b + w
	goto d
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = L << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r | N
	s = 2
	i = f - s
	l = b + s
	goto d
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	q = 1
	i = f - q
	l = b + q
	goto d
l:
	c = 0
	goto a
m:
	if f == 1 {
		goto u
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if y&192 != 128 {
		goto v
	}
	z = g << 6 & 1984
	if uint32(z) < 128 {
		goto w
	}
	j = y&63 | z
	k = 2
	goto c
u:
	c = -1
	goto a
v:
	c = -3
	goto a
w:
	c = -4
	goto a
n:
	if uint32(f) < 3 {
		goto x
	}
	A = -3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B&192 != 128 {
		h = A
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < C {
		h = A
		goto b
	}
	n = B<<6&4032 | g<<12&61440
	if uint32(n) < 2048 {
		goto y
	}
	if n&63488 != 55296 {
		goto z
	}
	c = -2
	goto a
x:
	c = -1
	goto a
y:
	c = -4
	goto a
z:
	j = n | C&63
	k = 3
	goto c
o:
	c = -2
	goto a
p:
	c = -1
	goto a
q:
	c = -4
	goto a
r:
	p = -1
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = e - 1
	I = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, S, l4)
	a = m.M
	e = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto A
	}
	if I <= 0 {
		p = I
		goto e
	}
	goto t
A:
	m.StepsLeft = e
	return 0
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, F, b, h, i, g, e, G, o, d, p, q, H, r, I, J int32
	var K, L, s, N, t, O, u, P, v, Q, w, x, y, l, j, z int32
	var A, B, k, C, D, R, S, n int32
	var T, U, E, V, W int64
	_ = S
	f = 0
	F = m.G0
	b = F - 320
	m.G0 = b
	h = b + 144
	i = 100
	base.MemoryFill(m, h, f, i)
	g = b + 32
	base.MemoryFill(m, g, f, i)
	e = b + 256
	if base.B2i32(h == f)|i == f {
		goto b
	}
	o = i
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8425709
	d = b + 12
	p = 100
	q = 0
	if base.B2i32(g == q)|p == q {
		goto d
	}
	r = p
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8425692
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = J
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	m.StepsLeft = c - 1
	K = Fn8232(m, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if K == 0 {
		n = f
		goto a
	}
	s = b + 276
	if s == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = base.B2i32(N != -1)
h:
	if t != 0 {
		goto i
	}
	u = b + 256
	if u == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = base.B2i32(P != -1)
k:
	if v == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+272))
	w = b + 144
	x = 1
	y = Q
m:
	if uint32(y) < 2 {
		goto n
	}
	l = w
o:
	j = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = l2 + j
	A = l + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	k = j + 1
	if 79 != k {
		j = k
		goto p
	}
	C = l2 + k
	D = l + k
r:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(R)
	m.StepsLeft = c - 1
	S = Fn17670(m, D)
	a = m.M
	c = m.StepsLeft
	n = x
a:
	m.G0 = b + 320
	m.StepsLeft = c
	return n
b:
	m.StepsLeft = c - 1
	G = Fn17670(m, h)
	a = m.M
	c = m.StepsLeft
	o = G
	goto c
d:
	m.StepsLeft = c - 1
	H = Fn17670(m, g)
	a = m.M
	c = m.StepsLeft
	r = H
	goto e
f:
	m.StepsLeft = c
	return 0
g:
	t = 0
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+292))
	w = g
	x = 2
	y = O
	goto m
j:
	v = 0
	goto k
l:
	n = -2
	goto a
n:
	l = 8814314
	goto o
q:
	C = z
	D = A
	goto r
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, s, k, t, l, f, u, v, w, n, x, c, g, d, e int32
	var y, z, A, h, B, C, D, E, o, F, G, H, p, i, I, j int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8765930)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 150, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
g:
	if l1 == 0 {
		j = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l != 0 {
		c = l
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8192(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f != 0 {
		c = f
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8765930)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q&8 != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return j
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn8229(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn8234(m, d, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(d == h) == h {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8401019)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn8230(m, d, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
j:
	if p != 0 {
		goto k
	}
	i = 0
	if g == i {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	Fn8196(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = e
	m.StepsLeft = a - 1
	Fn6841(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = e
	goto j
h:
	m.StepsLeft = a - 1
	B = Fn8188(m, c, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	goto i
k:
	m.StepsLeft = a
	return 1
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, aR, W, aS, r, h, X, Y, Z, s, aa, ab, t, u int32
	var ac, ad, v, w, ae, x, y, af, z, A, ag, ah, ai, aj, ak, al int32
	var am, an, aT, B, ao, ap, C, aq, D, E, ar, F, G, as, H, I int32
	var at, au, J, aU, aV, aW, av, aX, aY, aw, aZ, a0, K, a1, c, ax int32
	var a2, e, a3, a4, a5, a6, a7, a8, a9, ay, ba, az, bb, bc, bd, be int32
	var bf, bg, bh, bi, aA, aB, bj, bk, bl, bm, g, aC, aD, L, i, bn int32
	var j, aE, k, aF, aG, bo, aH, bp, aI, aJ, l, N, f, aK, bq, aL int32
	var O, br, n, P, o, Q, aM, R, aN, bs, bt, S, T, aO, U, bu int32
	var bv, V, bw, bx, aP, aQ, by int32
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = p - 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aR&4 != 0 {
		goto j
	}
	if p == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(aT+q<<2)))
	ao = 0
	ap = 16
	C = int32(uint32(B) >> (uint(ap) % 32))
	if C != 0 {
		goto l
	}
	aq = ao
m:
	if C != 0 {
		goto n
	}
	D = B
o:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto p
	}
	ar = 0
q:
	if E != 0 {
		goto r
	}
	F = D
s:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto t
	}
	as = 0
u:
	if G != 0 {
		goto v
	}
	H = F
w:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto x
	}
	at = 0
y:
	if I != 0 {
		goto z
	}
	au = H
A:
	J = q<<5 | base.B2i32(B != ao) | aq | ar | as | at + base.B2i32(1 < uint32(au))
d:
	if 3 <= J {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8634779)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aw = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 103, aw, aw)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
D:
	if l4 != 0 {
		c = l4
		ax = d
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	K = Fn6397(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if K != 0 {
		c = K
		ax = K
		goto e
	}
	m.StepsLeft = b
	return 0
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < W {
		goto E
	}
	am = d
F:
	if p != 0 {
		goto G
	}
	an = 0
H:
	J = an
	goto d
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aS
	h = q
	X = d
	Y = W
	Z = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto J
	}
	s = -1
K:
	aa = 0
	ab = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(ab) % 32))
	if u != 0 {
		goto L
	}
	ac = aa
M:
	ad = 0
	if u != 0 {
		goto N
	}
	v = t
O:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto P
	}
	ae = ad
Q:
	if w != 0 {
		goto R
	}
	x = v
S:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto T
	}
	af = 0
U:
	if y != 0 {
		goto V
	}
	z = x
W:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto X
	}
	ag = 0
Y:
	if A != 0 {
		goto Z
	}
	ah = z
aa:
	if h != 0 {
		goto ab
	}
	ai = ac | base.B2i32(t != ad) | ae | af | ag + base.B2i32(1 < uint32(ah))
ac:
	aj = (s^-1)&32 + X + ai
	ak = 1
	al = Y - ak
	if al != 0 {
		r = r + 4
		h = h - ak
		X = aj
		Y = al
		Z = s
		goto I
	}
	am = aj
	goto F
J:
	s = Z
	goto K
L:
	ac = ab
	goto M
N:
	v = u
	goto O
P:
	ae = 8
	goto Q
R:
	x = w
	goto S
T:
	af = 4
	goto U
V:
	z = y
	goto W
X:
	ag = 2
	goto Y
Z:
	ah = A
	goto aa
ab:
	ai = aa
	goto ac
G:
	an = am
	goto H
k:
	J = 0
	goto d
l:
	aq = ap
	goto m
n:
	D = C
	goto o
p:
	ar = 8
	goto q
r:
	F = E
	goto s
t:
	as = 4
	goto u
v:
	H = G
	goto w
x:
	at = 2
	goto y
z:
	au = I
	goto A
B:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aU <= 0 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	av = aW & 1
ae:
	if av != 0 {
		goto D
	}
	goto C
ad:
	av = 0
	goto ae
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	a5 = Fn6471(m, a4, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		f = d
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 0
	m.StepsLeft = b - 1
	a8 = Fn6435(m, e, l2, l1, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ba)+144))
	if az != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bd = Fn6471(m, ay, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		f = d
		goto b
	}
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	bg = Fn6435(m, bf, l3, l1, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		f = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	if aA != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	bl = Fn6447(m, e, 3)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto aj
	}
	aC = 0
ak:
	if aC == 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		goto am
	}
	i = 1
an:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != bn {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE < j {
		l = i
		goto c
	}
	if aE <= j {
		goto ao
	}
ap:
	if L != 0 {
		goto aq
	}
	aJ = -1
ar:
	l = aJ
c:
	N = l
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = base.B2i32(N == 0)
	f = 1
b:
	if c != 0 {
		goto as
	}
g:
	m.StepsLeft = b - 1
	Fn6401(m, ax)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
af:
	m.StepsLeft = b - 1
	bb = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ay, e, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto ag
	}
	f = d
	goto b
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	bj = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aB, aB, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		f = d
		goto b
	}
	goto ai
aj:
	aC = e
	goto ak
al:
	if e != 0 {
		goto at
	}
	aD = base.B2i32(g != 0)
au:
	N = aD
	goto f
at:
	aD = -1
	goto au
am:
	i = -1
	goto an
ao:
	k = j<<2 - 4
	aF = j + 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aF - 1
	if aG <= 0 {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(bo+k)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(bp+k)))
	if uint32(aI) < uint32(aH) {
		l = i
		goto c
	}
	if uint32(aI) <= uint32(aH) {
		k = k - 4
		aF = aG
		goto av
	}
	goto ap
aw:
	N = 0
	goto f
aq:
	aJ = 1
	goto ar
as:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aK != 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = bq - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(br+aL<<2)))
	if uint32(O) <= uint32(n) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = O - n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P - o
	Q = 1
	aM = (P - Q) & 15
	if o&Q == 0 {
		S = o
		T = aM
		goto i
	}
	R = 1
	aN = o - R
	if P&15 != R {
		S = aN
		T = aM - R
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt
	S = aN
	T = 15
i:
	if O == n+Q {
		goto h
	}
	aO = S
	U = T
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto az
	}
	V = U - 1
aA:
	if V != 0 {
		goto aB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bx
	aP = 15
aC:
	aQ = aO - 2
	if aQ != 0 {
		aO = aQ
		U = aP
		goto ay
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	goto g
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aK - 1
	goto g
az:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bv
	V = 15
	goto aA
aB:
	aP = V - 1
	goto aC
}
func Fn7168(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, r, aL, s, aM, U, V, aN, W, d, t, aO, u, aP, X, Y int32
	var aQ, Z, e, v, aR, w, aS, aa, ab, aT, ac, f, x, aU, y, aV int32
	var ad, ae, aW, af, g, z, aX, A, aY, ag, ah, aZ, ai, h, B, a0 int32
	var C, a1, aj, ak, a2, al, i, D, a3, E, a4, am, an, a5, ao, j int32
	var F, a6, G, a7, ap, aq, a8, ar, k, H, a9, I, ba, as, at, bb int32
	var au, l, J, bc, K, bd, av, aw, be, ax, n, L, bf, N, bg, ay int32
	var az, bh, aA, o, O, bi, P, bj, aB, aC, bk, aD, p, Q, bl, R int32
	var bm, aE, aF, bn, aG, q, S, bo, T, bp, aH, aI, bq, aJ, aK int32
	c = 8852123
	r = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	s = Fn6252(m, aL)
	b = m.M
	a = m.StepsLeft
	aM = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	U = Fn6252(m, aM)
	b = m.M
	a = m.StepsLeft
	if s != U {
		W = U
		goto b
	}
	V = 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aN != 0 {
		c = c + V
		r = r + V
		goto a
	}
	W = s
b:
	if s-W == 0 {
		goto c
	}
	d = 8874976
	t = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	u = Fn6252(m, aO)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	X = Fn6252(m, aP)
	b = m.M
	a = m.StepsLeft
	if u != X {
		Z = X
		goto e
	}
	Y = 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aQ != 0 {
		d = d + Y
		t = t + Y
		goto d
	}
	Z = u
e:
	if u-Z == 0 {
		goto f
	}
	e = 8855213
	v = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn6252(m, aR)
	b = m.M
	a = m.StepsLeft
	aS = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	m.StepsLeft = a - 1
	aa = Fn6252(m, aS)
	b = m.M
	a = m.StepsLeft
	if w != aa {
		ac = aa
		goto h
	}
	ab = 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aT != 0 {
		e = e + ab
		v = v + ab
		goto g
	}
	ac = w
h:
	if w-ac == 0 {
		goto i
	}
	f = 8867036
	x = l0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	y = Fn6252(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	ad = Fn6252(m, aV)
	b = m.M
	a = m.StepsLeft
	if y != ad {
		af = ad
		goto k
	}
	ae = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aW != 0 {
		f = f + ae
		x = x + ae
		goto j
	}
	af = y
k:
	if y-af == 0 {
		goto l
	}
	g = 8874884
	z = l0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	A = Fn6252(m, aX)
	b = m.M
	a = m.StepsLeft
	aY = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	ag = Fn6252(m, aY)
	b = m.M
	a = m.StepsLeft
	if A != ag {
		ai = ag
		goto n
	}
	ah = 1
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aZ != 0 {
		g = g + ah
		z = z + ah
		goto m
	}
	ai = A
n:
	if A-ai == 0 {
		goto o
	}
	h = 8860140
	B = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	C = Fn6252(m, a0)
	b = m.M
	a = m.StepsLeft
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	m.StepsLeft = a - 1
	aj = Fn6252(m, a1)
	b = m.M
	a = m.StepsLeft
	if C != aj {
		al = aj
		goto q
	}
	ak = 1
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if a2 != 0 {
		h = h + ak
		B = B + ak
		goto p
	}
	al = C
q:
	if C-al == 0 {
		goto r
	}
	i = 8852133
	D = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	E = Fn6252(m, a3)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	m.StepsLeft = a - 1
	am = Fn6252(m, a4)
	b = m.M
	a = m.StepsLeft
	if E != am {
		ao = am
		goto t
	}
	an = 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if a5 != 0 {
		i = i + an
		D = D + an
		goto s
	}
	ao = E
t:
	if E-ao == 0 {
		goto u
	}
	j = 8874986
	F = l0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	G = Fn6252(m, a6)
	b = m.M
	a = m.StepsLeft
	a7 = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	ap = Fn6252(m, a7)
	b = m.M
	a = m.StepsLeft
	if G != ap {
		ar = ap
		goto w
	}
	aq = 1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if a8 != 0 {
		j = j + aq
		F = F + aq
		goto v
	}
	ar = G
w:
	if G-ar == 0 {
		goto x
	}
	k = 8855223
	H = l0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	I = Fn6252(m, a9)
	b = m.M
	a = m.StepsLeft
	ba = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	m.StepsLeft = a - 1
	as = Fn6252(m, ba)
	b = m.M
	a = m.StepsLeft
	if I != as {
		au = as
		goto z
	}
	at = 1
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bb != 0 {
		k = k + at
		H = H + at
		goto y
	}
	au = I
z:
	if I-au == 0 {
		goto A
	}
	l = 8867046
	J = l0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	K = Fn6252(m, bc)
	b = m.M
	a = m.StepsLeft
	bd = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	av = Fn6252(m, bd)
	b = m.M
	a = m.StepsLeft
	if K != av {
		ax = av
		goto C
	}
	aw = 1
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if be != 0 {
		l = l + aw
		J = J + aw
		goto B
	}
	ax = K
C:
	if K-ax == 0 {
		goto D
	}
	n = 8874894
	L = l0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	N = Fn6252(m, bf)
	b = m.M
	a = m.StepsLeft
	bg = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	m.StepsLeft = a - 1
	ay = Fn6252(m, bg)
	b = m.M
	a = m.StepsLeft
	if N != ay {
		aA = ay
		goto F
	}
	az = 1
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if bh != 0 {
		n = n + az
		L = L + az
		goto E
	}
	aA = N
F:
	if N-aA == 0 {
		goto G
	}
	o = 8887994
	O = l0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	P = Fn6252(m, bi)
	b = m.M
	a = m.StepsLeft
	bj = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	m.StepsLeft = a - 1
	aB = Fn6252(m, bj)
	b = m.M
	a = m.StepsLeft
	if P != aB {
		aD = aB
		goto I
	}
	aC = 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if bk != 0 {
		o = o + aC
		O = O + aC
		goto H
	}
	aD = P
I:
	if P-aD == 0 {
		goto J
	}
	p = 8867260
	Q = l0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	R = Fn6252(m, bl)
	b = m.M
	a = m.StepsLeft
	bm = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	aE = Fn6252(m, bm)
	b = m.M
	a = m.StepsLeft
	if R != aE {
		aG = aE
		goto L
	}
	aF = 1
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if bn != 0 {
		p = p + aF
		Q = Q + aF
		goto K
	}
	aG = R
L:
	if R-aG == 0 {
		goto M
	}
	q = 8855804
	S = l0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	T = Fn6252(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	aH = Fn6252(m, bp)
	b = m.M
	a = m.StepsLeft
	if T != aH {
		aJ = aH
		goto O
	}
	aI = 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bq != 0 {
		q = q + aI
		S = S + aI
		goto N
	}
	aJ = T
O:
	if T-aJ != 0 {
		goto P
	}
	aK = 12978284
Q:
	m.StepsLeft = a
	return aK
c:
	m.StepsLeft = a
	return 12977920
f:
	m.StepsLeft = a
	return 12977948
i:
	m.StepsLeft = a
	return 12977976
l:
	m.StepsLeft = a
	return 12978004
o:
	m.StepsLeft = a
	return 12978032
r:
	m.StepsLeft = a
	return 12978060
u:
	m.StepsLeft = a
	return 12978088
x:
	m.StepsLeft = a
	return 12978116
A:
	m.StepsLeft = a
	return 12978144
D:
	m.StepsLeft = a
	return 12978172
G:
	m.StepsLeft = a
	return 12978200
J:
	m.StepsLeft = a
	return 12978228
M:
	m.StepsLeft = a
	return 12978256
P:
	aK = 0
	goto Q
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, w, d, x, q, i, c, j, y, z, A, h, B, e, C, D int32
	var E, r, F, k, G, H, I, f, s, J, K, L, N, O, t, l int32
	var P, Q, R, S, T, U, u, V, v, W, X, n, o, Y, g int32
	_ = R
	p = 0
	w = m.G0
	d = w - 96
	m.G0 = d
	if l1 == p {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = x
g:
	if 0 < q {
		goto h
	}
	if l2 != 0 {
		g = l2
		goto b
	}
	m.StepsLeft = a - 1
	W = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
b:
	m.G0 = d + 96
	m.StepsLeft = a
	return g
c:
	o = 0
	if l2|base.B2i32(n == o) != 0 {
		g = o
		goto b
	}
	m.StepsLeft = a - 1
	Fn6234(m, n, 3450)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = o
	goto b
f:
	q = -1
	goto g
h:
	i = l2
	c = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(c < j) != 0 {
		h = j
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= c {
		h = 0
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(b, uint32(z+c<<2)))
	h = A
d:
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	e = Fn7447(m, B, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	k = 0
	if base.B2i32(e == k)|base.B2i32(c < k) != 0 {
		f = k
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)))
	if G <= c {
		f = 0
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+4))
	I = *(*int32)(unsafe.Add(b, uint32(H+c<<2)))
	f = I
e:
	s = d + 16
	J = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn6514(m, s, 80, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn17670(m, s)
	b = m.M
	a = m.StepsLeft
	N = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	O = Fn17670(m, N)
	b = m.M
	a = m.StepsLeft
	t = L + O + 4
	m.StepsLeft = a - 1
	l = Fn11706(m, t, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 16
	m.StepsLeft = a - 1
	R = Fn6318(m, l, t, 8513102, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn11710(m, T, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = l
	u = c + 1
	if l1 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = V
m:
	if u < v {
		i = e
		c = u
		goto i
	}
	g = e
	goto b
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8791866)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = i
	goto c
k:
	n = e
	goto c
l:
	v = -1
	goto m
}
func Fn7531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, f, c, J, K, y, e, k, L, N, O, d, g, l, z, n int32
	var o, p, h, A, q, r, P, Q, s, B, t, u, v, i, C, w int32
	var x, R, S, D, T, E, U, V, W, X, F, Y, Z, G, aa, H int32
	var ab, ac, ad, ae, af, ag, j int32
	I = m.G0
	f = I - 16
	m.G0 = f
	m.StepsLeft = a - 1
	c = Fn6557(m, 12984248)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, G, 8791294)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, H, H)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = G
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn6609(m, c, 12984248)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 0
	goto c
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8791294)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = ae
	m.StepsLeft = a - 1
	Fn11704(m, 34, 106, 8514042, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = K
j:
	if 0 < y {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if U != 0 {
		j = c
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	if V != 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8791294)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 151, F, F)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	y = -1
	goto j
k:
	e = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(l2 == k)|base.B2i32(e < k) != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	if L <= e {
		d = 0
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N+e<<2)))
	d = O
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if base.B2i32(l == 0)|base.B2i32(l != z) != 0 {
		q = l
		r = z
		goto e
	}
	n = g + 1
	o = 8405797
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	A = 1
	if h == p {
		n = n + A
		o = o + A
		goto n
	}
	q = h
	r = p
e:
	if q-r == 0 {
		goto o
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[100])))
	if base.B2i32(s == 0)|base.B2i32(s != B) != 0 {
		w = s
		x = B
		goto f
	}
	t = g + 1
	u = 8624771
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto f
	}
	C = 1
	if i == v {
		t = t + C
		u = u + C
		goto p
	}
	w = i
	x = v
f:
	if w-x != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	R = Fn8454(m, d, c+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
q:
	D = e + 1
	if l2 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = T
s:
	if D < E {
		e = D
		goto m
	}
	goto l
o:
	m.StepsLeft = a - 1
	P = Fn8454(m, d, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto q
	}
	goto b
r:
	E = -1
	goto s
}
func Fn7628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, A, q, d, f, l, B, C, D, c, E, r, F, s, g, G int32
	var n, h, o, H, I, J, p, K, L, t, N, O, P, Q, R, S int32
	var T, U, e, V, u, v, w, k, i, x, W, y, z int32
	j = 0
	if l2 == j {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = A
h:
	if 0 < q {
		goto i
	}
	z = j
j:
	m.StepsLeft = a
	return z
g:
	q = -1
	goto h
i:
	d = j
	f = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(f < l) != 0 {
		c = l
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	if B <= f {
		c = 0
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(b, uint32(C+f<<2)))
	c = D
e:
	if l1 == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+132)))
	if E&32 != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if g == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	n = G
o:
	if n <= 0 {
		goto a
	}
	h = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 0
	if base.B2i32(g == o)|base.B2i32(h < o) != 0 {
		p = o
		goto f
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	if H <= h {
		p = 0
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+4))
	J = *(*int32)(unsafe.Add(b, uint32(I+h<<2)))
	p = J
f:
	m.StepsLeft = a - 1
	K = Fn8428(m, p, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		i = d
		goto c
	}
	t = h + 1
	if n != t {
		h = t
		goto p
	}
a:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		i = d
		goto c
	}
	m.StepsLeft = a - 1
	Q = Fn7627(m, l0, c, -1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto q
	}
	if d != 0 {
		goto r
	}
s:
	i = c
c:
	x = f + 1
	if l2 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = W
u:
	if x < y {
		d = i
		f = x
		goto k
	}
	z = i
	goto j
l:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if r == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)))
	s = F
w:
	if s == 1 {
		goto a
	}
	goto m
v:
	s = -1
	goto w
n:
	n = -1
	goto o
b:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a
	return c
r:
	S = *(*int32)(unsafe.Add(b, uint32(c)+36))
	T = *(*int32)(unsafe.Add(b, uint32(d)+36))
	U = m.G0
	e = U - 16
	m.G0 = e
	m.StepsLeft = a - 1
	V = Fn7062(m, e+12, e+8, T, S)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		goto x
	}
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 0 < v {
		k = u
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 0 < w {
		k = u
		goto d
	}
	k = (v | w) >> 31
d:
	m.G0 = e + 16
	if k <= 0 {
		i = d
		goto c
	}
	goto s
x:
	k = -2
	goto d
t:
	y = -1
	goto u
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, c, e, J, K, y, f, k, L, N, O, d, g, l, z, n int32
	var o, p, h, A, q, r, P, Q, s, B, t, u, v, i, C, w int32
	var x, R, S, D, T, E, U, V, F, W, X, Y, Z, aa, ab, G int32
	var ac, H, ad, j int32
	I = m.G0
	c = I - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6557(m, 12989024)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, G, 8791317)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, H, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = G
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = K
i:
	if y <= 0 {
		j = e
		goto b
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(l2 == k)|base.B2i32(f < k) != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	if L <= f {
		d = 0
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N+f<<2)))
	d = O
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[101])))
	if base.B2i32(l == 0)|base.B2i32(l != z) != 0 {
		q = l
		r = z
		goto e
	}
	n = g + 1
	o = 8391275
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	A = 1
	if h == p {
		n = n + A
		o = o + A
		goto k
	}
	q = h
	r = p
e:
	if q-r == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if base.B2i32(s == 0)|base.B2i32(s != B) != 0 {
		w = s
		x = B
		goto f
	}
	t = g + 1
	u = 8583712
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto f
	}
	C = 1
	if i == v {
		t = t + C
		u = u + C
		goto m
	}
	w = i
	x = v
f:
	if w-x != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	R = Fn8454(m, d, e+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
o:
	D = f + 1
	if l2 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = T
q:
	if D < E {
		f = D
		goto j
	}
	j = e
	goto b
h:
	y = -1
	goto i
c:
	m.StepsLeft = a - 1
	Fn6609(m, e, 12989024)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = 0
	goto b
n:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8791317)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 106, F, F)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8846971
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(b, uint32(c))) = 8847020
	m.StepsLeft = a - 1
	Fn11700(m, 4, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = a - 1
	P = Fn8453(m, d, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto o
	}
	goto c
p:
	E = -1
	goto q
}
func Fn7752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, g, t, u, v, d, j, w, k, x, y, z, A int32
	var B, C, D, E, l, f, F, G, h, H, I, J, e, n, K, o int32
	var L, N, O, P, Q, R, S, p, T, q int32
	_, _, _, _, _ = z, C, F, O, R
	r = m.G0
	c = r - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = s
f:
	if i <= 0 {
		goto b
	}
	g = 0
	if base.B2i32(l1 == g)|0 != 0 {
		d = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= g {
		d = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+0)))
	d = v
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k != 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = E
n:
	if l < 2 {
		goto b
	}
	f = 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(f < h) != 0 {
		e = h
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= f {
		e = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+f<<2)))
	e = J
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 0 {
		goto t
	}
u:
	p = f + 1
	if l1 == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = T
w:
	if p < q {
		f = p
		goto o
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
e:
	i = -1
	goto f
g:
	m.StepsLeft = b - 1
	Fn7753(m, l2, j, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn7754(m, l2, 8478103, k, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8986334
	m.StepsLeft = b - 1
	z = Fn6312(m, l2, 8977576, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	C = Fn8468(m, l2, B, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	l = -1
	goto n
p:
	m.StepsLeft = b - 1
	Fn7753(m, l2, n, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn7754(m, l2, 8478103, o, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8986334
	m.StepsLeft = b - 1
	O = Fn6312(m, l2, 8977576, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	R = Fn8468(m, l2, Q, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto u
v:
	q = -1
	goto w
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, C, h, i, f, j, r, D, E, d, l, s, t, n, o int32
	var p, e, k, q, u, F, v, w, G, H, I, J, g, K, x, L int32
	var N, O, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B & -16
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l1
	i = C
	f = 0
	j = l2 - 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < i {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn6293(m, H, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if g <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	i = g
	goto a
f:
	m.StepsLeft = b
	return A
c:
	if j <= 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = h + d
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+(D+E)-s))))
	*(*uint8)(unsafe.Add(a, uint32(l-s))) = uint8(t)
	n = base.B2i32(t == 10)
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n|base.B2i32(o <= d) != 0 {
		p = o
		e = d
		k = l
		q = n
		goto b
	}
	if d < j {
		d = d + 1
		goto h
	}
	p = o
	e = d
	k = l
	q = n
b:
	u = p - e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F + e
	v = e + f
	if q == 0 {
		goto i
	}
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(G)
	m.StepsLeft = b
	return v
g:
	r = 0
	p = i
	e = r
	k = h
	q = r
	goto b
i:
	w = j - e
	if w != 0 {
		h = k
		i = u
		f = v
		j = w
		goto a
	}
	goto j
d:
	m.StepsLeft = b
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(x)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N | O&15
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
	if y < f {
		goto k
	}
	z = g
l:
	if g < 0 {
		goto m
	}
	A = f
n:
	goto f
k:
	z = f
	goto l
m:
	A = z
	goto n
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, d, j, t, u, c, v, w, x, k, y, l, z, n, o int32
	var g, A, B, C, D, p, E, q, h, F, G, H, i, I, r, J int32
	var K, e int32
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	j = Fn7881(m, f, l0, l1, l2, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	m.StepsLeft = a - 1
	c = Fn6630(m, 0, d+12, l2, 12971460)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = w
	if c == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	k = x
e:
	if k == 6 {
		goto f
	}
	if c == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	l = y
h:
	if l == 4 {
		goto i
	}
	if c == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	n = z
k:
	if n != 3 {
		goto l
	}
	o = 0
	m.StepsLeft = a - 1
	g = Fn7853(m, d+12, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6234(m, c, 3428)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	q = 0
	m.StepsLeft = a - 1
	h = Fn7873(m, g, q, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7855(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		e = o
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	if l0 != 0 {
		goto n
	}
o:
	e = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6234(m, c, 3428)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	J = Fn7880(m, i, l0, l1, l2, r, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto b
d:
	k = -1
	goto e
f:
	i = 116
	goto c
g:
	l = -1
	goto h
i:
	i = 408
	goto c
j:
	n = -1
	goto k
l:
	i = 6
	goto c
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8406097)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 167, p, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = o
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	goto o
}
func Fn7940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, e, f, r, s, g, t, u, v, w, x, y, z, A int32
	var B, C, h, i, j, D, c, E, k, F, l, G, n, H, I, o int32
	var J int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn6538(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8594658)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 33, 110, l, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = k
f:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8594658)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 33, 104, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if d == 22 {
		goto g
	}
	goto b
d:
	if d != 22 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8594658)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 33, 122, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	if l2 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	v = Fn6538(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 21 {
		n = l2
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)+20))
	z = *(*int32)(unsafe.Add(b, uint32(y)+20))
	m.StepsLeft = a - 1
	Fn6388(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(b, uint32(B)+20))
	*(*int32)(unsafe.Add(b, uint32(C)+20)) = 0
	m.StepsLeft = a
	return l2
h:
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if f != 0 {
		goto j
	}
	goto i
k:
	m.StepsLeft = a
	return 0
g:
	h = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i == 0 {
		c = h
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		c = h
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)+20))
	c = base.B2i32(D == 0)
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	m.StepsLeft = a
	return c
}
func Fn8091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, b8, b9, ca, d, cb, c, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, f, aM, aN, x, h, cm, i, aO, j, aP, aQ, cn, aR int32
	var co, aS, aT, k, y, cp, cq, g, aU, aV, z, l, cr, n, aW, o int32
	var aX, aY, cs, aZ, ct, a0, a1, p, A, cu, a2, cv, B, C, D, cw int32
	var a3, cx, E, q, a4, a5, a6, F, a7, a8, G, H, a9, ba, I, J int32
	var bb, K, L, bc, N, O, bd, be, bf, bg, bh, bi, bj, bk, cy, P int32
	var bl, bm, Q, bn, R, S, bo, T, U, bp, V, W, bq, br, X, Y int32
	var Z, aa, cz, bs, cA, ab, r, bt, bu, bv, ac, bw, bx, ad, ae, by int32
	var bz, af, ag, bA, ah, ai, bB, aj, ak, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, cB, al, bK, bL, am, bM, an, ao, bN, ap, aq, bO, ar, as, bP int32
	var bQ, at, bR, cC, bS, au, cD, s, av, t, aw, bT, ax, bU, cE, cF int32
	var ay, az, bV, aA, cG, cH, aB, cI, cJ, bW, bX, bY, cK, bZ, aC, cL int32
	var u, aD, v, aE, b0, aF, b1, cM, cN, aG, aH, b2, aI, cO, cP, aJ int32
	var cQ, cR, b3, b4, cS, cT, cU, cV, e, cW, b5, cX, b6, cY, b7 int32
	w = 786690
	if l0 == 0 {
		e = w
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aK == 0 {
		e = w
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		e = w
		goto c
	}
	m.StepsLeft = b - 1
	b8 = Fn8037(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6402(m, l1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6404(m, l1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn6404(m, l1)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cf = Fn8036(m, cd, ce, d, c, l1)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 406 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	a2 = Fn8030(m, cu)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = C - 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cw&4 != 0 {
		goto s
	}
	if C == 0 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(cy+D<<2)))
	bl = 0
	bm = 16
	Q = int32(uint32(P) >> (uint(bm) % 32))
	if Q != 0 {
		goto u
	}
	bn = bl
v:
	if Q != 0 {
		goto w
	}
	R = P
x:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto y
	}
	bo = 0
z:
	if S != 0 {
		goto A
	}
	T = R
B:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto C
	}
	bp = 0
D:
	if U != 0 {
		goto E
	}
	V = T
F:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto G
	}
	bq = 0
H:
	if W != 0 {
		goto I
	}
	br = V
J:
	X = D<<5 | base.B2i32(P != bl) | bn | bo | bp | bq + base.B2i32(1 < uint32(br))
f:
	if a2 < X {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = Z - 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cz&4 != 0 {
		goto K
	}
	if Z == 0 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(cB+aa<<2)))
	bK = 0
	bL = 16
	am = int32(uint32(al) >> (uint(bL) % 32))
	if am != 0 {
		goto M
	}
	bM = bK
N:
	if am != 0 {
		goto O
	}
	an = al
P:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto Q
	}
	bN = 0
R:
	if ao != 0 {
		goto S
	}
	ap = an
T:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto U
	}
	bO = 0
V:
	if aq != 0 {
		goto W
	}
	ar = ap
X:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto Y
	}
	bP = 0
Z:
	if as != 0 {
		goto aa
	}
	bQ = ar
ab:
	at = aa<<5 | base.B2i32(al != bK) | bM | bN | bO | bP + base.B2i32(1 < uint32(bQ))
g:
	if at <= a2 {
		goto h
	}
b:
	if l1 != 0 {
		goto ac
	}
i:
	e = 146
c:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	b5 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, b5, 8605230)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b6 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, e, b6, b6)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	b7 = b5
ad:
	m.StepsLeft = b
	return b7
a:
	m.StepsLeft = b
	return 0
q:
	e = 106
	goto c
h:
	if l1 != 0 {
		goto ae
	}
j:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cU = Fn8035(m, cS, cT, l1)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if 0 < cU {
		b7 = 1
		goto ad
	}
	e = 107
	goto c
r:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ck != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(cl)+40))
	if f != 0 {
		goto af
	}
	aM = 0
ag:
	if aM == 0 {
		goto ah
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto ai
	}
	h = 1
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x != cm {
		k = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aO < i {
		k = h
		goto d
	}
	if aO <= i {
		goto ak
	}
al:
	if x != 0 {
		goto am
	}
	aT = -1
an:
	k = aT
d:
	y = k
k:
	if 0 <= y {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(cq)+40))
	if g != 0 {
		goto ao
	}
	aU = 0
ap:
	if aU == 0 {
		goto aq
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto ar
	}
	l = 1
as:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != cr {
		p = l
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW < n {
		p = l
		goto e
	}
	if aW <= n {
		goto at
	}
au:
	if z != 0 {
		goto av
	}
	a1 = -1
aw:
	p = a1
e:
	A = p
l:
	if 0 <= A {
		goto b
	}
	goto h
af:
	aM = d
	goto ag
ah:
	if d != 0 {
		goto ax
	}
	aN = base.B2i32(f != 0)
ay:
	y = aN
	goto k
ax:
	aN = -1
	goto ay
ai:
	h = -1
	goto aj
ak:
	j = i<<2 - 4
	aP = i + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
	if aQ <= 0 {
		goto aA
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(cn+j)))
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(co+j)))
	if uint32(aS) < uint32(aR) {
		k = h
		goto d
	}
	if uint32(aS) <= uint32(aR) {
		j = j - 4
		aP = aQ
		goto az
	}
	goto al
aA:
	y = 0
	goto k
am:
	aT = 1
	goto an
ao:
	aU = c
	goto ap
aq:
	if c != 0 {
		goto aB
	}
	aV = base.B2i32(g != 0)
aC:
	A = aV
	goto l
aB:
	aV = -1
	goto aC
ar:
	l = -1
	goto as
at:
	o = n<<2 - 4
	aX = n + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX - 1
	if aY <= 0 {
		goto aE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cs+o)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct+o)))
	if uint32(a0) < uint32(aZ) {
		p = l
		goto e
	}
	if uint32(a0) <= uint32(aZ) {
		o = o - 4
		aX = aY
		goto aD
	}
	goto au
aE:
	A = 0
	goto l
av:
	a1 = 1
	goto aw
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < a3 {
		goto aF
	}
	bj = B
aG:
	if C != 0 {
		goto aH
	}
	bk = 0
aI:
	X = bk
	goto f
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	E = cx
	q = D
	a4 = B
	a5 = a3
	a6 = B
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto aK
	}
	F = -1
aL:
	a7 = 0
	a8 = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(a8) % 32))
	if H != 0 {
		goto aM
	}
	a9 = a7
aN:
	ba = 0
	if H != 0 {
		goto aO
	}
	I = G
aP:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto aQ
	}
	bb = ba
aR:
	if J != 0 {
		goto aS
	}
	K = I
aT:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto aU
	}
	bc = 0
aV:
	if L != 0 {
		goto aW
	}
	N = K
aX:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aY
	}
	bd = 0
aZ:
	if O != 0 {
		goto a0
	}
	be = N
a1:
	if q != 0 {
		goto a2
	}
	bf = a9 | base.B2i32(G != ba) | bb | bc | bd + base.B2i32(1 < uint32(be))
a3:
	bg = (F^-1)&32 + a4 + bf
	bh = 1
	bi = a5 - bh
	if bi != 0 {
		E = E + 4
		q = q - bh
		a4 = bg
		a5 = bi
		a6 = F
		goto aJ
	}
	bj = bg
	goto aG
aK:
	F = a6
	goto aL
aM:
	a9 = a8
	goto aN
aO:
	I = H
	goto aP
aQ:
	bb = 8
	goto aR
aS:
	K = J
	goto aT
aU:
	bc = 4
	goto aV
aW:
	N = L
	goto aX
aY:
	bd = 2
	goto aZ
a0:
	be = O
	goto a1
a2:
	bf = a7
	goto a3
aH:
	bk = bj
	goto aI
t:
	X = 0
	goto f
u:
	bn = bm
	goto v
w:
	R = Q
	goto x
y:
	bo = 8
	goto z
A:
	T = S
	goto B
C:
	bp = 4
	goto D
E:
	V = U
	goto F
G:
	bq = 2
	goto H
I:
	br = W
	goto J
K:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < bs {
		goto a4
	}
	bI = Y
a5:
	if Z != 0 {
		goto a6
	}
	bJ = 0
a7:
	at = bJ
	goto g
a4:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = cA
	r = aa
	bt = Y
	bu = bs
	bv = Y
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto a9
	}
	ac = -1
ba:
	bw = 0
	bx = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = int32(uint32(ad) >> (uint(bx) % 32))
	if ae != 0 {
		goto bb
	}
	by = bw
bc:
	bz = 0
	if ae != 0 {
		goto bd
	}
	af = ad
be:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto bf
	}
	bA = bz
bg:
	if ag != 0 {
		goto bh
	}
	ah = af
bi:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto bj
	}
	bB = 0
bk:
	if ai != 0 {
		goto bl
	}
	aj = ah
bm:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto bn
	}
	bC = 0
bo:
	if ak != 0 {
		goto bp
	}
	bD = aj
bq:
	if r != 0 {
		goto br
	}
	bE = by | base.B2i32(ad != bz) | bA | bB | bC + base.B2i32(1 < uint32(bD))
bs:
	bF = (ac^-1)&32 + bt + bE
	bG = 1
	bH = bu - bG
	if bH != 0 {
		ab = ab + 4
		r = r - bG
		bt = bF
		bu = bH
		bv = ac
		goto a8
	}
	bI = bF
	goto a5
a9:
	ac = bv
	goto ba
bb:
	by = bx
	goto bc
bd:
	af = ae
	goto be
bf:
	bA = 8
	goto bg
bh:
	ah = ag
	goto bi
bj:
	bB = 4
	goto bk
bl:
	aj = ai
	goto bm
bn:
	bC = 2
	goto bo
bp:
	bD = ak
	goto bq
br:
	bE = bw
	goto bs
a6:
	bJ = bI
	goto a7
L:
	at = 0
	goto g
M:
	bM = bL
	goto N
O:
	an = am
	goto P
Q:
	bN = 8
	goto R
S:
	ap = ao
	goto T
U:
	bO = 4
	goto V
W:
	ar = aq
	goto X
Y:
	bP = 2
	goto Z
aa:
	bQ = as
	goto ab
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bR != 0 {
		goto bt
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bS = cC - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bS
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(cD+bS<<2)))
	if uint32(au) <= uint32(s) {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = au - s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = av - t
	aw = 1
	bT = (av - aw) & 15
	if t&aw == 0 {
		ay = t
		az = bT
		goto n
	}
	ax = 1
	bU = t - ax
	if av&15 != ax {
		ay = bU
		az = bT - ax
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cF
	ay = bU
	az = 15
n:
	if au == s+aw {
		goto m
	}
	bV = ay
	aA = az
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto bv
	}
	aB = aA - 1
bw:
	if aB != 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	bW = 15
by:
	bX = bV - 2
	if bX != 0 {
		bV = bX
		aA = bW
		goto bu
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	goto i
bt:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bR - 1
	goto i
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cH
	aB = 15
	goto bw
bx:
	bW = aB - 1
	goto by
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bY != 0 {
		goto bz
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bZ = cK - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bZ
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(cL+bZ<<2)))
	if uint32(aC) <= uint32(u) {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = aC - u
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aD - v
	aE = 1
	b0 = (aD - aE) & 15
	if v&aE == 0 {
		aG = v
		aH = b0
		goto p
	}
	aF = 1
	b1 = v - aF
	if aD&15 != aF {
		aG = b1
		aH = b0 - aF
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN
	aG = b1
	aH = 15
p:
	if aC == u+aE {
		goto o
	}
	b2 = aG
	aI = aH
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto bB
	}
	aJ = aI - 1
bC:
	if aJ != 0 {
		goto bD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cR
	b3 = 15
bE:
	b4 = b2 - 2
	if b4 != 0 {
		b2 = b4
		aI = b3
		goto bA
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	goto j
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bY - 1
	goto j
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cP
	aJ = 15
	goto bC
bD:
	b3 = aJ - 1
	goto bE
}
func Fn8111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, j, k, C, D, E, g, l, n int32
	var o, p, e, h, F, G, H, I, J, K, q, f, L, N, O, P int32
	var Q, R, r, S, T, s, t, u, U, V, i, W, v, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	_ = Z
	m.StepsLeft = b - 1
	c = Fn7245(m, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn6630(m, 0, l1, l2, 12999416)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k|C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j|D == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7155(m, c+8, k, B, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	if c == g {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = g
	h = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	m.StepsLeft = b - 1
	G = Fn6485(m, n, F)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	m.StepsLeft = b - 1
	I = Fn6485(m, o, H)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	K = Fn6485(m, p, J)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto c
	}
	f = h*28 + 12977920
e:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	O = Fn5148(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	m.StepsLeft = b - 1
	P = Fn6545(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q + 1
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = R + 1
d:
	r = c + 8
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn7157(m, r, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn11710(m, d, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak & -61441
		al = *(*int32)(unsafe.Add(a, uint32(c)+76))
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = al | 4096
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn7246(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7246(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto j
l:
	f = e + 12977920
	goto e
q:
	f = 0
	goto e
c:
	q = e + 28
	if q != 392 {
		e = q
		h = h + 1
		goto k
	}
	goto q
m:
	m.StepsLeft = b - 1
	N = Fn5083(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 1 < u {
		goto r
	}
	if u != 1 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Z = Fn7163(m, r, X, Y, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn6388(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn6468(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn11710(m, ah, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto p
r:
	i = -1
	goto f
s:
	i = 0
	goto f
}
func Fn8136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, f, k, l, n, c, o, p, q, r, s, e, d int32
	if l0 == 1 {
		goto f
	}
	switch l0 - 4 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
b:
	m.StepsLeft = b - 1
	f = Fn8123(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if f <= 0 {
		d = f
		goto a
	}
	if l0 != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l != 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(n-2) < 4294967293 {
		d = -2
		goto a
	}
d:
	m.StepsLeft = b - 1
	c = Fn8122(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c <= 0 {
		d = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		d = c
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	m.StepsLeft = b
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h == -2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
m:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
c:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	d = e
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if s != 1 {
		d = c
		goto a
	}
	e = c
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r != 1 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	m.StepsLeft = b
	return c
j:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != 1 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(q) < 2 {
		d = c
		goto a
	}
	e = -1
	goto e
}
func Fn8200(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, e, h, t, u, v, w, i, x, y, j, z, A, B, C int32
	var k, l, n, o, D, E, p, f, c, q, r, F, G, H, I, J int32
	var K, L, d int32
	g = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if l0 == g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto c
	}
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		d = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w == 1) == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y == 1) == 0 {
		d = 0
		goto a
	}
	if i != 0 {
		d = i
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	z = Fn8186(m, e+12, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		f = j
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C == 1) == 0 {
		f = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	o = k
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 1 {
		goto h
	}
	p = 0
i:
	f = p
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q - r
	if r < q {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn8191(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6247(m, 17, c, c+48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn11720(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn6234(m, J, 3448)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = f
	goto a
e:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	o = n
	goto g
h:
	p = o
	goto i
}
func Fn8397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, e, f, o, p, g, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, c, E, h, i, F, j, G int32
	_ = u
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k&1024 == 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto j
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if q == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r&2 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if y <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z&4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+44))
	m.StepsLeft = b - 1
	Fn11712(m, A, C, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h - i
	if i < h {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8548(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	m.StepsLeft = b - 1
	Fn6378(m, l0, 36)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8375(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p | 2
	goto e
	goto e
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, i, n, o, p, q, r, s, d, e, f, g, j, t, u int32
	var k, h, v, w, x, y, z int32
	_, _ = r, w
	l = m.G0
	c = l - 96
	m.G0 = c
	i = l1 - 4
	if i != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	m.StepsLeft = a - 1
	r = Fn6318(m, c+48, 40, 8753740, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	y = Fn6265(m, c+48)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return y
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	w = Fn6318(m, c+48, 40, 8831845, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	d = l0
	e = 8
	f = c + 48
	g = 40
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = t | u<<8
	if uint32(j) < uint32(e) {
		goto g
	}
	k = 8778841
h:
	m.StepsLeft = a - 1
	h = Fn6318(m, f, g, k, c+32)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(e) < 2 {
		goto b
	}
	if 0 <= h {
		d = d + 2
		e = e - 1
		f = f + h
		g = g - h
		goto f
	}
	goto b
c:
	if i == 12 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
g:
	k = 8848335
	goto h
}
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, e, k, l, n, h, o, p, q, r, d, c, s, i, t int32
	var u, v, w, x, y, z, A, B, C, D, f int32
	g = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	m.StepsLeft = a - 1
	k = Fn11721(m, 13436976, 4000)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[106]))
	if n == 0 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[107]))
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn6218(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
g:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11707(m, 24, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	i = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6231(m, d, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(e+12)))
	*(*int32)(unsafe.Add(b, _consts[107])) = w
	x = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	Fn11714(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6219(m, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	o = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto g
e:
	m.StepsLeft = a - 1
	Fn6219(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = g
	goto b
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, A, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
c:
	goto e
}
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, e, f, v, w, x, y, z, A, j, l, n, B, C int32
	var D, E, F, G, d, H, o, p, q, I, r, J, K, s, k, L int32
	var N, O, h, i, P, Q, t int32
	var R, S int64
	g = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	f = Fn7024(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	t = g
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn7861(m, e, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if A != 0 {
		goto h
	}
	j = 2
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if l != 0 {
		goto j
	}
	s = j
k:
	m.StepsLeft = b - 1
	k = Fn7034(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	N = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, s, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = k
	i = N
d:
	m.StepsLeft = b - 1
	Fn6855(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7025(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = i
	goto f
c:
	h = 0
	i = g
	goto d
g:
	h = 0
	i = g
	goto d
h:
	j = 3
	goto i
j:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	m.StepsLeft = b - 1
	B = Fn7866(m, l, c+44, c+40, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = c + 12
	if d == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	R = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	o = 1
m:
	if o == 0 {
		goto b
	}
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	p = 1
o:
	if p == 0 {
		goto b
	}
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	q = 1
q:
	if q == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	r = 1
s:
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn7862(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto t
	}
b:
	h = 0
	i = g
	goto d
t:
	s = j | 128
	goto k
l:
	o = 0
	goto m
n:
	p = 0
	goto o
p:
	q = 0
	goto q
r:
	r = 0
	goto s
}
func Fn9267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, e, a4, j, w, x, A, k, h, c, B, C, l, D, E, F int32
	var G, H, n, I, J, o, K, L, N, O, P, Q, R, S, f, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, a5, a6, am, p, an, ao, y, z, ap, q, i, d, aq, ar int32
	var r, as, at, au, av, aw, s, ax, ay, t, az, aA, aB, aC, aD, aE int32
	var aF, aG, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a7, a0, a8, u, a1, a2, v int32
	var a9, ba, bb, bc int64
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	j = a4 & 7
	if l8 != 0 {
		if l2 == 0 {
			v = j
		} else {
			w = l0
			x = l1
			A = l2
			k = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if k == 0 {
					a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
					h = 8
					c = e + h
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					l = 4
					D = 252645135
					E = (B ^ int32(uint32(C)>>(uint(l)%32))) & D
					F = E<<(uint(l)%32) ^ C
					G = 65535
					H = B ^ E
					n = 16
					I = F&G ^ int32(uint32(H)>>(uint(n)%32))
					J = I ^ F
					o = 2
					K = I<<(uint(n)%32) ^ H
					L = 858993459
					N = (int32(uint32(J)>>(uint(o)%32)) ^ K) & L
					O = N ^ K
					P = N<<(uint(o)%32) ^ J
					Q = 16711935
					R = (int32(uint32(O)>>(uint(h)%32)) ^ P) & Q
					S = R ^ P
					f = 1
					T = R<<(uint(h)%32) ^ O
					U = 1431655765
					V = (int32(uint32(S)>>(uint(f)%32)) ^ T) & U
					*(*int32)(unsafe.Add(a, uint32(c))) = V ^ T
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = V<<(uint(f)%32) ^ S
					m.StepsLeft = b - 1
					Fn9241(m, c, l3, f)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9241(m, c, l4, 0)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9241(m, c, l5, f)
					a = m.M
					b = m.StepsLeft
					W = *(*int32)(unsafe.Add(a, uint32(c)))
					X = *(*int32)(unsafe.Add(a, uint32(c)+4))
					Y = (W ^ int32(uint32(X)>>(uint(f)%32))) & U
					Z = Y ^ W
					aa = Y<<(uint(f)%32) ^ X
					ab = (int32(uint32(Z)>>(uint(h)%32)) ^ aa) & Q
					ac = ab ^ aa
					ad = ab<<(uint(h)%32) ^ Z
					ae = (int32(uint32(ac)>>(uint(o)%32)) ^ ad) & L
					af = ae<<(uint(o)%32) ^ ac
					ag = ad ^ ae
					ah = af&G ^ int32(uint32(ag)>>(uint(n)%32))
					ai = ah ^ af
					aj = ah<<(uint(n)%32) ^ ag
					ak = (int32(uint32(ai)>>(uint(l)%32)) ^ aj) & D
					*(*int32)(unsafe.Add(a, uint32(c))) = ak ^ aj
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak<<(uint(l)%32) ^ ai
					ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = ba
				} else {
				}
				al = l6 + k
				a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				am = a5 ^ a6
				*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(am)
				*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
				p = 1
				an = (k + p) & 7
				ao = A - p
				if ao != 0 {
					w = w + p
					x = x + p
					A = ao
					k = an
					continue
				}
				break
				break
			}
			v = an
		}
	} else {
		if l2 == 0 {
			v = j
		} else {
			y = l0
			z = l1
			ap = l2
			q = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if q == 0 {
					bb = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
					i = 8
					d = e + i
					aq = *(*int32)(unsafe.Add(a, uint32(d)))
					ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
					r = 4
					as = 252645135
					at = (aq ^ int32(uint32(ar)>>(uint(r)%32))) & as
					au = at<<(uint(r)%32) ^ ar
					av = 65535
					aw = aq ^ at
					s = 16
					ax = au&av ^ int32(uint32(aw)>>(uint(s)%32))
					ay = ax ^ au
					t = 2
					az = ax<<(uint(s)%32) ^ aw
					aA = 858993459
					aB = (int32(uint32(ay)>>(uint(t)%32)) ^ az) & aA
					aC = aB ^ az
					aD = aB<<(uint(t)%32) ^ ay
					aE = 16711935
					aF = (int32(uint32(aC)>>(uint(i)%32)) ^ aD) & aE
					aG = aF ^ aD
					g = 1
					aH = aF<<(uint(i)%32) ^ aC
					aI = 1431655765
					aJ = (int32(uint32(aG)>>(uint(g)%32)) ^ aH) & aI
					*(*int32)(unsafe.Add(a, uint32(d))) = aJ ^ aH
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ<<(uint(g)%32) ^ aG
					m.StepsLeft = b - 1
					Fn9241(m, d, l3, g)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9241(m, d, l4, 0)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9241(m, d, l5, g)
					a = m.M
					b = m.StepsLeft
					aK = *(*int32)(unsafe.Add(a, uint32(d)))
					aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
					aM = (aK ^ int32(uint32(aL)>>(uint(g)%32))) & aI
					aN = aM ^ aK
					aO = aM<<(uint(g)%32) ^ aL
					aP = (int32(uint32(aN)>>(uint(i)%32)) ^ aO) & aE
					aQ = aP ^ aO
					aR = aP<<(uint(i)%32) ^ aN
					aS = (int32(uint32(aQ)>>(uint(t)%32)) ^ aR) & aA
					aT = aS<<(uint(t)%32) ^ aQ
					aU = aR ^ aS
					aV = aT&av ^ int32(uint32(aU)>>(uint(s)%32))
					aW = aV ^ aT
					aX = aV<<(uint(s)%32) ^ aU
					aY = (int32(uint32(aW)>>(uint(r)%32)) ^ aX) & as
					*(*int32)(unsafe.Add(a, uint32(d))) = aY ^ aX
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY<<(uint(r)%32) ^ aW
					bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = bc
				} else {
				}
				aZ = l6 + q
				a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
				a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
				a8 = a0 ^ a7
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(a8)
				u = 1
				a1 = (q + u) & 7
				a2 = ap - u
				if a2 != 0 {
					y = y + u
					z = z + u
					ap = a2
					q = a1
					continue
				}
				break
				break
			}
			v = a1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = v
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn9613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, E, F, G, H, I, J, k, K, l, d, n, L, o, p, e int32
	var q, N, O, r, P, Q, s, f, t, R, u, v, g, w, S, T int32
	var x, U, V, y, W, X, Y, z, A, h, B, Z, C, D, i, aa int32
	var ab, c int32
	j = 1
	if l1 == 0 {
		c = j
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		c = j
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn9605(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if H == 0 {
		goto h
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	d = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn17663(m, 8408974, n)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto j
	}
	o = d + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		d = o
		n = p
		goto i
	}
c:
	e = 0
k:
	if e != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	f = l1
	t = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn17663(m, 8599861, t)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto o
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto n
	}
d:
	g = 0
p:
	if g != 0 {
		goto q
	}
r:
	y = 0
	W = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11712(m, W, X, 8986334, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = z
	if base.B2i32(l1 == z)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	h = l1
	B = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn17663(m, 8768584, B)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto t
	}
	C = h + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		h = C
		B = D
		goto s
	}
e:
	i = 0
u:
	if i != 0 {
		goto v
	}
f:
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8482689)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 125, k, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	e = d
	goto k
l:
	q = 0
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11710(m, N, 8986334, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = r
	m.StepsLeft = a - 1
	P = Fn6694(m, e, l0+36, r, l0+40)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = q
		goto b
	}
	goto m
o:
	g = f
	goto p
q:
	w = 0
	S = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11710(m, S, 8986334, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = x
	m.StepsLeft = a - 1
	U = Fn6694(m, g, l0+44, x, l0+48)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = w
		goto b
	}
	goto r
t:
	i = h
	goto u
v:
	m.StepsLeft = a - 1
	aa = Fn6694(m, i, l0+52, 0, l0+56)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = y
		goto b
	}
	goto f
	goto f
}
func Fn9652(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x, y, g int32
	var f, e, h, z, A, i, B, C, j, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q int32
	var d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn11707(m, 44, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	p = Fn8853(m, n, o, b+16, b+20)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	t = Fn8853(m, r, s, b+24, b+28)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	x = Fn8853(m, v, w, b+36, b+40)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	g = 4
	f = b + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	j = 1
g:
	if j != 0 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(D)
		m.StepsLeft = c
		return b
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn8846(m, b+4)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn11712(m, G, H, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn11712(m, J, K, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn11712(m, N, O, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	m.StepsLeft = c - 1
	Fn11710(m, b, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = c - 1
	z = Fn8404(m, h)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = A
		goto f
	}
	j = 0
	goto g
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, C, D, E, F, G, H, c, i, j, k, d, I, J, K, L int32
	var e, f, N, O, P, Q, R, S, T, U, g int32
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn6665(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	q = Fn9681(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	if l13 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn9677(m, l0, 3, l13, l14)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	goto b
h:
	m.StepsLeft = a - 1
	l = Fn6663(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l11 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	u = Fn9677(m, l0, 2, l11, l12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
i:
	if l15 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn9678(m, l0, 2, l15)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
j:
	if l9 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn9677(m, l0, 1, l9, l10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
k:
	if l7 != 0 {
		goto l
	}
m:
	if l5 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	C = Fn9676(m, l0, -1, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = a
	return g
l:
	h = 0
	m.StepsLeft = a - 1
	A = Fn9677(m, l0, h, l7, l8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		g = h
		goto c
	}
	goto m
f:
	m.StepsLeft = a - 1
	E = Fn9681(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn9678(m, l0, -1, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l16 == 0 {
		goto n
	}
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == c {
		goto o
	}
	d = i
p:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if I&1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = d + L
g:
	f = e
r:
	*(*int32)(unsafe.Add(b, uint32(l16))) = f
	if f == 0 {
		goto b
	}
n:
	m.StepsLeft = a - 1
	N = Fn9676(m, l0, -1, l3, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn9682(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	R = Fn9682(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn6666(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = base.B2i32(T != 0)
	goto c
o:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		e = c
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if k == 0 {
		e = c
		goto g
	}
	d = k
	goto p
q:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = d + J - K
	goto r
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, p, F, k, q, l, r, G, s, t, d, H, I, J, K int32
	var e, u, n, v, L, w, x, f, N, O, P, Q, y, z, R, S int32
	var T, A, U, V, W, X, Y, Z, aa, o, B, ab, ac, g, ad, C int32
	var D, E, h, ae, af, i int32
	_, _, _, _ = H, N, S, Y
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p == j {
		goto g
	}
	F = *(*int32)(unsafe.Add(b, uint32(p)+4))
	k = F
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	l = l1
	r = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn17663(m, 8496297, r)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto j
	}
	s = l + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		l = s
		r = t
		goto i
	}
d:
	d = 0
k:
	m.StepsLeft = a - 1
	H = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		e = j
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if J != 4 {
		e = j
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = K
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	n = l1
	v = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn17663(m, 8426038, v)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto m
	}
	w = n + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		n = w
		v = x
		goto l
	}
f:
	f = 0
n:
	if f == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if P == 4 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	S = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn8395(m, A)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn8849(m, c, l1, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	i = A
c:
	m.StepsLeft = a
	return i
g:
	k = 0
	goto h
j:
	d = l
	goto k
a:
	m.StepsLeft = a
	return 0
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o != 0 {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ae = Fn9727(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto c
m:
	f = n
	goto n
o:
	m.StepsLeft = a - 1
	N = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn8395(m, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8850(m, c, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if e != 0 {
		goto u
	}
	y = 8443055
v:
	m.StepsLeft = a - 1
	z = Fn8417(m, k, Q, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		goto t
	}
	goto q
u:
	y = e
	goto v
r:
	B = 0
	m.StepsLeft = a - 1
	ab = Fn9728(m, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		i = B
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn8546(m, o)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g <= 0 {
		i = B
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if 32 < uint32(g) {
		goto w
	}
	C = 55
x:
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = C
	D = 256
	E = g << 3 & -64
	if uint32(D) <= uint32(E) {
		goto y
	}
	h = E
z:
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = int32(uint32(h) >> 4)
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = int32(uint32(h) >> 3)
	goto s
w:
	C = 111
	goto x
y:
	h = D
	goto z
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, B, C, g, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, e, D, v, E, F, w, x, y, z, A, c int32
	f = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(l3) {
		c = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(D-v) < uint32(l2) {
		c = f
		goto a
	}
	if l2 != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + l2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return c
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = x<<13 ^ x
	z = int32(uint32(y)>>17) ^ y
	A = z<<5 ^ z
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*uint8)(unsafe.Add(a, uint32(l1+w))) = uint8(A)
	c = g
	goto a
c:
	g = 1
	if l2 == 0 {
		c = g
		goto a
	}
	h = 0
	if l2 == 1 {
		w = h
		goto b
	}
	d = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = 13
	k = i<<(uint(j)%32) ^ i
	l = 17
	n = int32(uint32(k)>>(uint(l)%32)) ^ k
	o = 5
	p = n<<(uint(o)%32) ^ n
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	q = l1 + d
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(p)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = r<<(uint(j)%32) ^ r
	t = int32(uint32(s)>>(uint(l)%32)) ^ s
	u = t<<(uint(o)%32) ^ t
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(u)
	e = d + 2
	if l2&-2 != e {
		d = e
		goto f
	}
	if l2&1 != 0 {
		w = e
		goto b
	}
	m.StepsLeft = b
	return 1
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, l1, E+v, l2)
	goto e
}
func Fn9865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, d, q, f, r, Q, s, t, g, u, R, v, S, T, w, h int32
	var x, U, y, z, i, A, B, V, W, X, Y, Z, j, aa, ab, C int32
	var k, D, ac, E, F, l, ad, ae, af, ag, G, n, H, ah, I, J int32
	var o, ai, aj, e, ak, al, p, K, L, am, an, N, ao, ap, O, aq int32
	var ar, c int32
	P = m.G0
	d = P - 16
	m.G0 = d
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	f = l1
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn17663(m, 8466905, r)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto n
	}
	s = f + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		f = s
		r = t
		goto m
	}
c:
	g = 0
o:
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	R = Fn6465(m, u)
	b = m.M
	a = m.StepsLeft
	v = R
q:
	m.StepsLeft = a - 1
	S = Fn6676(m, g, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	c = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto e
	}
	h = l1
	x = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn17663(m, 8466805, x)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto s
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto r
	}
e:
	i = 0
t:
	if i == 0 {
		goto f
	}
	A = -1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B == 0 {
		j = A
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if V == 0 {
		j = A
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn6465(m, B)
	b = m.M
	a = m.StepsLeft
	X = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Y = Fn6465(m, X)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Z = Fn6493(m, W, Y)
	b = m.M
	a = m.StepsLeft
	j = Z
g:
	m.StepsLeft = a - 1
	aa = Fn6676(m, i, j)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	c = 0
	goto b
n:
	g = f
	goto o
p:
	v = -1
	goto q
a:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C == 0 {
		goto h
	}
	k = l1
	D = C
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn17663(m, 8633717, D)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto v
	}
	E = k + 20
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	if F != 0 {
		k = E
		D = F
		goto u
	}
h:
	l = 0
w:
	if l == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ad = Fn7259(m, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn6676(m, l, ad)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	c = 0
	goto b
s:
	i = h
	goto t
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto j
	}
	n = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn17663(m, 8425709, H)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto y
	}
	I = n + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		n = I
		H = J
		goto x
	}
j:
	o = 0
z:
	if o == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ai = Fn6695(m, o, 8859335)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	c = 0
	goto b
v:
	l = k
	goto w
k:
	e = 0
	m.StepsLeft = a - 1
	ak = Fn7166(m, l0+8, 0, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		c = e
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = p
	if l0 == p {
		c = e
		goto b
	}
	K = d + 8
	L = d + 12
	if K != 0 {
		goto A
	}
B:
	if L != 0 {
		goto C
	}
D:
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if N != 0 {
		goto E
	}
F:
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if O != 0 {
		goto G
	}
l:
	c = 1
	goto b
y:
	o = n
	goto z
A:
	am = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(K))) = am
	goto B
C:
	an = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(L))) = an
	goto D
E:
	m.StepsLeft = a - 1
	ao = Fn7038(m, 0, l1, 8415061, N)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = e
		goto b
	}
	goto F
G:
	m.StepsLeft = a - 1
	aq = Fn7038(m, 0, l1, 8762959, O)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = e
		goto b
	}
	goto l
	goto l
}
func Fn9920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, e, l, f, J, K, c, L, N, y, O, z, P, h, Q int32
	var R, n, S, T, A, o, p, U, V, W, X, g, Y, Z, aa, ab int32
	var ac, B, ad, C, q, ae, i, r, j, s, D, t, E, af, ag, u int32
	var v, F, w, ah, ai, x, aj, ak, G, H, al, k int32
	d = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	if base.B2i32(l1&4 == d)|base.B2i32(l0 == d) != 0 {
		k = d
		goto c
	}
	l = l1 & 3
	if l == 1 {
		k = d
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn7024(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		k = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	c = Fn6397(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn8006(m, O, f, y, c, e+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l == h)|base.B2i32(z == h) == h {
		goto g
	}
	n = base.B2i32(l == y) & base.B2i32(z != h)
h:
	if l1&128 != 0 {
		goto i
	}
	A = n
j:
	o = 0
	if A == o {
		g = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn7034(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		g = o
		goto b
	}
	m.StepsLeft = b - 1
	V = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, p, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6855(m, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = V
b:
	m.StepsLeft = b - 1
	Fn7025(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn11710(m, Z, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn11710(m, ab, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
d:
	m.StepsLeft = b - 1
	Fn6401(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = g
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Q = Fn9921(m, l0, f, 0, l1&1, e+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = Q
	goto h
i:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	S = Fn9922(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = base.B2i32(S != 0)
	goto j
l:
	g = 0
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	if uint32(q) <= uint32(i) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = q - i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r - j
	s = 1
	D = (r - s) & 15
	if j&s == 0 {
		u = j
		v = D
		goto f
	}
	t = 1
	E = j - t
	if r&15 != t {
		u = E
		v = D - t
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	u = E
	v = 15
f:
	if q == i+s {
		goto e
	}
	F = u
	w = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto o
	}
	x = w - 1
p:
	if x != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	G = 15
r:
	H = F - 2
	if H != 0 {
		F = H
		w = G
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B - 1
	goto d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	x = 15
	goto p
q:
	G = x - 1
	goto r
}
func Fn10008(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, f, g, o, h, p, q, i, r, s, t, u int32
	var v, j, w, x, y, k, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if c != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	Fn11710(m, r, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = 0
	m.StepsLeft = b - 1
	Fn6378(m, l0+112, 32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn11710(m, u, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if j != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if k != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = l << 10
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	f = n << 10
	if f == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), f)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	h = o << 10
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, g, int32(0), h)
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	Fn11710(m, p, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = i
	goto f
j:
	base.MemoryFill(m, c, int32(0), d)
	goto k
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	Fn11712(m, j, x, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn11712(m, k, 32, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, X, t, u, d, Y, Z, aa, ab, v, e, w, ac, x int32
	var y, f, ad, ae, af, ag, z, g, A, ah, B, C, h, ai, aj, ak int32
	var al, D, E, F, G, i, H, am, I, J, j, an, ao, K, k, L int32
	var ap, N, O, l, aq, ar, as, at, P, n, Q, au, R, S, o, av int32
	var aw, ax, ay, T, p, U, az, V, W, q, aA, aB int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto f
	}
	c = l1
	s = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	X = Fn17663(m, 8466905, s)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto r
	}
	t = c + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		c = t
		s = u
		goto q
	}
f:
	d = 0
s:
	if d == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)+52))
	m.StepsLeft = a - 1
	aa = Fn6676(m, d, Z<<3)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return 0
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto h
	}
	e = l1
	w = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn17663(m, 8466805, w)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto u
	}
	x = e + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		e = x
		w = y
		goto t
	}
h:
	f = 0
v:
	if f == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	m.StepsLeft = a - 1
	af = Fn6676(m, f, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	goto b
r:
	d = c
	goto s
a:
	m.StepsLeft = a
	return 0
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto j
	}
	g = l1
	A = z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn17663(m, 8633717, A)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto x
	}
	B = g + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		g = B
		A = C
		goto w
	}
j:
	h = 0
y:
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+56))
	m.StepsLeft = a - 1
	ak = Fn6676(m, h, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto k
	}
	goto b
u:
	f = e
	goto v
k:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if F == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto l
	}
	i = l1
	H = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn17663(m, 8743739, H)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto A
	}
	I = i + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		i = I
		H = J
		goto z
	}
l:
	j = 0
B:
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	an = Fn6697(m, j, F, 32)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto c
	}
	goto b
x:
	h = g
	goto y
c:
	if E == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto m
	}
	k = l1
	L = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn17663(m, 8415061, L)
	b = m.M
	a = m.StepsLeft
	if ap == 0 {
		goto D
	}
	N = k + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		k = N
		L = O
		goto C
	}
m:
	l = 0
E:
	if l == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(b, uint32(aq)+48))
	m.StepsLeft = a - 1
	as = Fn6697(m, l, E, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	goto b
A:
	j = i
	goto B
d:
	if D == 0 {
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	if P == 0 {
		goto n
	}
	n = l1
	Q = P
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	au = Fn17663(m, 8762959, Q)
	b = m.M
	a = m.StepsLeft
	if au == 0 {
		goto G
	}
	R = n + 20
	S = *(*int32)(unsafe.Add(b, uint32(R)))
	if S != 0 {
		n = R
		Q = S
		goto F
	}
n:
	o = 0
H:
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(b, uint32(av)+52))
	m.StepsLeft = a - 1
	ax = Fn6697(m, o, D, aw)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto e
	}
	goto b
D:
	l = k
	goto E
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T == 0 {
		goto o
	}
	p = l1
	U = T
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	az = Fn17663(m, 8425692, U)
	b = m.M
	a = m.StepsLeft
	if az == 0 {
		goto J
	}
	V = p + 20
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	if W != 0 {
		p = V
		U = W
		goto I
	}
o:
	q = 0
K:
	if q == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aA = Fn6695(m, q, 8986334)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto p
	}
	goto b
G:
	o = n
	goto H
p:
	m.StepsLeft = a
	return 1
J:
	q = p
	goto K
}
func Fn10068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, t, h, B, d, u, i, j, k, v, l, c, e, w, x, n int32
	var o, y, z, A, C, f, p int32
	var q, r, s, D, E, F, G int64
	g = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if t == g {
		p = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		B = *(*int32)(unsafe.Add(a, uint32(h)+12))
		if l1 != B {
			p = g
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
			u = *(*int32)(unsafe.Add(a, uint32(h)+40))
			if 0 < u {
				i = t
				j = u
				k = l0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					v = 0
					l = v
					c = v
					q = 0
					e = k
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						w = c + 12
						r = int64(*(*uint16)(unsafe.Add(a, uint32(l+i))))
						if c <= 51 {
							s = r<<(uint(base.I64_extend_i32_u(c))%64) | q
							n = e
							o = w
						} else {
							*(*int64)(unsafe.Add(a, uint32(e))) = r<<(uint(base.I64_extend_i32_u(c))%64) | q
							x = e + 8
							if w == 64 {
								s = 0
								n = x
								o = 0
							} else {
								s = int64(uint64(r) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
								n = x
								o = c - 52
							}
						}
						y = 2
						z = l + y
						if uint32(z-y) < 510 {
							l = z
							c = o
							q = s
							e = n
							continue
						}
						break
						break
					}
					A = 1
					if A < j {
						i = i + 512
						j = j - A
						k = k + 384
						continue
					}
					break
					break
				}
			} else {
			}
			C = *(*int32)(unsafe.Add(a, uint32(h)+24))
			f = l0 + C
			D = *(*int64)(unsafe.Add(a, uint32(d)+24))
			*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
			E = *(*int64)(unsafe.Add(a, uint32(d)+16))
			*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
			F = *(*int64)(unsafe.Add(a, uint32(d)+8))
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
			G = *(*int64)(unsafe.Add(a, uint32(d)))
			*(*int64)(unsafe.Add(a, uint32(f))) = G
			p = 1
		}
	}
	m.StepsLeft = b
	return p
}
func Fn10122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, c, f, B, k, g, l, C, n, o, h, D, E, p, F int32
	var G, H, I, q, i, r, J, s, t, j, u, K, L, v, N, O int32
	var w, P, Q, R, S, T, x, U, y, V, W, z, X, Y, d int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	f = 1
	if l1 == e {
		d = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		d = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	g = l1
	l = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn17663(m, 8402159, l)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto f
	}
	n = g + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		g = n
		l = o
		goto e
	}
c:
	h = 0
g:
	if h == 0 {
		d = f
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if D != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	H = Fn6710(m, h, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	i = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn17663(m, 8496297, r)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto k
	}
	s = i + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		i = s
		r = t
		goto j
	}
d:
	j = 0
l:
	if j != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+8))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	if w != Q+S {
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	z = 0
	m.StepsLeft = a - 1
	X = Fn10123(m, l0, W, w, z, z)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	h = g
	goto g
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, p, 8483544)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 57, 178, 8725212, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		d = p
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
k:
	j = i
	goto l
m:
	u = 0
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, K, 8986334, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = v
	m.StepsLeft = a - 1
	N = Fn6692(m, j, l0+4, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = u
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, x, 8483544)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 158, y, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, b, j, n, v, w, o, p, q, e, r, s, x, h, y int32
	var z, A, f, g, i, B, t, C, D, E, k, F int32
	var d, G, H int64
	l = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if n == l4 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = l7
	p = (1 - n) * l6
	q = j
	e = w
	r = l3 + 20
d:
	s = 0
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	h = Fn8373(m, l0, x, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		k = s
		goto b
	}
	m.StepsLeft = c - 1
	z = Fn6865(m, h)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		k = s
		goto b
	}
	f = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l5 + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	D = Fn6866(m, h, r, 5, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = base.B2i32(0 < D)
b:
	m.StepsLeft = c - 1
	Fn8375(m, h)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = b + 96
	m.StepsLeft = c
	return k
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = l6
	p = l4 * l7
	q = v
	e = l
	r = l3 + 16
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	g = b + 12
	i = 0
	if base.B2i32(e == i)|i == i {
		goto g
	}
	t = i
h:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8542079
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H
	goto f
g:
	m.StepsLeft = c - 1
	B = Fn17670(m, e)
	a = m.M
	c = m.StepsLeft
	t = B
	goto h
}
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, t, u, v, l, w, n, x, y, g, z, o, h, p, A int32
	var B, C, D, i, q, E, F, G, c, H, I, J, K, L, N, O int32
	var d, r, P, Q, s, R, j, S, T, e int32
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8637220)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 128, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if n != 0 {
		goto h
	}
	g = 0
i:
	if l1 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if o == 0 {
		e = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if h == 0 {
		e = f
		goto b
	}
	p = 0
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A != 1 {
		i = p
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 1 {
		i = p
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = base.B2i32(D == 0)
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if i|(base.B2i32(q == -1)|base.B2i32(q == int32(uint32(F)>>12)&1)) == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = O
d:
	if uint32(l3) < uint32(g) {
		goto l
	}
	r = g
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	s = Fn8052(m, l1, r, Q, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < s {
		goto n
	}
	j = f
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == S {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn8082(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = j
b:
	m.StepsLeft = b
	return e
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	x = Fn8030(m, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = int32(uint32(x+7) >> 3)
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	m.StepsLeft = b
	return 1
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn8083(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 1 {
		L = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = L & -4097
		N = *(*int32)(unsafe.Add(a, uint32(c)+56))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = N + 1
		d = c
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J | 4096
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K + 1
	d = c
	goto d
l:
	r = l3
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	j = 1
	goto o
}
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, e, k, l, s, t, u, v, n, o, w, x, y int32
	var p, z, d, A, B, q, C, j, D, E, F, r int32
	var f int64
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G0
	c = i + -64
	m.G0 = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if h == g {
		d = g
		goto b
	}
	e = i + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8634269
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if l != 0 {
		goto e
	}
	n = k
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if o == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	w = m.T0[o].(func(*base.Module, int32) int32)(m, i+-48)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto g
	}
	p = 0
h:
	d = p
b:
	m.G0 = c - -64
	if l1 != 0 {
		goto i
	}
	r = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	m.StepsLeft = b
	return 1
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = z
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	t = m.T0[l].(func(*base.Module, int32, int32) int32)(m, s, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	p = y
	goto h
c:
	m.StepsLeft = b
	return 0
i:
	if d == -1 {
		goto l
	}
	if uint32(d) <= uint32(l3) {
		j = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8637441)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, q, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	E = Fn6986(m, D, l1, j, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		goto c
	}
	r = j
	goto j
l:
	j = l3
	goto d
}
func Fn10259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, e, n, o, p, c, q, g, r, s, t, u, h, v int32
	var w, x, y, z, A, B, f, i, C, D int32
	var E, j int64
	m.StepsLeft = b - 1
	d = Fn11707(m, 12, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn11706(m, 8, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	g = base.I32_wrap_i64(j)
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	h = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h != 0 {
		f = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6726(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	if f != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11710(m, d, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C + 1
	m.StepsLeft = b
	return d
}
func Fn10288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, e, f, r, g, d, s, t, u, h, i, j, v, k, l int32
	var w, n, x, o, y, z, A, B, C, D, E, F, G, H, I, J int32
	var p int64
	m.StepsLeft = b - 1
	c = Fn6268(m, l0, 352)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if d != 0 {
		goto g
	}
	h = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if i != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if n == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.StepsLeft = b - 1
	o = Fn6268(m, n, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = o
	if o != 0 {
		m.StepsLeft = b
		return c
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	Fn8400(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn8395(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn11710(m, D, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11710(m, F, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7271(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = r
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	h = u
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = t + 1
	goto o
i:
	m.StepsLeft = b - 1
	j = Fn8413(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = j
	if j == 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = b - 1
	l = Fn6265(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return c
}
func Fn10362(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, f, g, i, t, j, d, u, v, w, k, e, x, y, z int32
	var l, A, h, B, C, D, E, n, o, F, p, G, q, H, I int32
	var r int64
	m.StepsLeft = b - 1
	c = Fn11707(m, 168, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, c, l0, int32(164))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto g
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if p == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	q = Fn6268(m, p, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = q
	if q != 0 {
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn10361(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = i + 1
	if base.B2i32(0 < i) == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = w
	goto h
p:
	v = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = v + 1
	goto q
i:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x == 0 {
		goto r
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = z
	goto j
r:
	y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = y + 1
	goto s
k:
	m.StepsLeft = b - 1
	h = Fn8399(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	D = Fn8414(m, h, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	o = Fn6265(m, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return c
}
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, c, B, o, h, p, C, q, r, f, i, D, E, F, G int32
	var H, I, J, K, s, j, t, L, u, v, k, N, O, P, Q, w int32
	var l, x, R, y, z, n, g, S, T, U, V, W, X, Y, d int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	if l1 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	h = l1
	p = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn17663(m, 8714125, p)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto h
	}
	q = h + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		h = q
		p = r
		goto g
	}
d:
	f = 0
i:
	if f != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	j = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn17663(m, 8633726, t)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto m
	}
	u = j + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		j = u
		t = v
		goto l
	}
e:
	k = 0
n:
	if k != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto f
	}
	l = l1
	x = w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn17663(m, 8426038, x)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto r
	}
	y = l + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		l = y
		x = z
		goto q
	}
f:
	n = 0
s:
	if n == 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	m.StepsLeft = a - 1
	S = Fn6692(m, n, c+8, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	V = Fn10551(m, l0, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11710(m, X, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if V == 0 {
		d = g
		goto a
	}
c:
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
h:
	f = h
	goto i
j:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if D&1 == i {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if E != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn11710(m, H, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = J
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = K
	goto k
t:
	m.StepsLeft = a - 1
	F = Fn6694(m, f, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = e
		goto a
	}
	goto u
b:
	m.StepsLeft = a
	return 0
m:
	k = j
	goto n
o:
	m.StepsLeft = a - 1
	N = Fn6679(m, k, c+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if P != Q {
		d = 0
		goto a
	}
	goto p
v:
	d = 0
	goto a
r:
	n = l
	goto s
}
func Fn10767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, c, z int32
	var A, g, B, f, C, D, E, h, F, d, G, H, e, I, i, J int32
	var K, j, L int32
	_, _, _ = n, r, v
	if l0 == -1 {
		goto e
	}
	m.StepsLeft = a - 1
	n = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn7982(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn7041(m, l0, l4, l6)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	f = Fn10766(m, c, 12994664, l2, l3, l5, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	d = Fn11707(m, 8, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	e = d
c:
	if e != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7994(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
k:
	m.StepsLeft = a
	return i
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410167)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn7046(m, l1, l4, -1, l6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	r = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn7046(m, l1, l4, l0, l6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410167)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411113)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 103, h, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto c
i:
	m.StepsLeft = a - 1
	Fn6388(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	goto c
j:
	i = e
	goto k
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, o, b, g, p, h, q, r, e, d, s, k, t, u, f, v int32
	var l, w, x, y, z, A, i int32
	var B, C, D, E, F, G, n, H, I int64
	j = 0
	o = m.G0
	b = o - 144
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn6988(m, l5, 8814343, l6)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		i = j
		goto b
	}
	m.StepsLeft = c - 1
	h = Fn6984(m, g)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6726(m, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		i = j
		goto b
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8443497
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8470027
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	k = 8884058
	m.StepsLeft = c - 1
	t = Fn17670(m, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8426038
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	f = 0
	if base.B2i32(l6 == f)|f == f {
		goto c
	}
	l = f
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8496297
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	m.StepsLeft = c - 1
	y = Fn6986(m, h, l0, 20, e)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6985(m, h)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = y
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	v = Fn17670(m, l6)
	a = m.M
	c = m.StepsLeft
	l = v
	goto d
}
func Fn11430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, D, l, E, F, n, g, o, G, p, q, e, H, I, J int32
	var r, K, s, L, N, O, P, t, h, u, Q, v, w, f, R, S int32
	var T, x, U, y, V, W, X, Y, z, i, A, Z, B, C, j, aa int32
	var ab, d int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == c {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = D
j:
	m.StepsLeft = a - 1
	E = Fn8849(m, l0+4, l1, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto e
	}
	g = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn17663(m, 8470027, o)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	p = g + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		g = p
		o = q
		goto k
	}
e:
	e = 0
m:
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11712(m, H, I, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	r = l0 + 16
	K = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if K == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if N == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn6694(m, e, r, 0, l0+20)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = c
		goto b
	}
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto f
	}
	h = l1
	u = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn17663(m, 8443497, u)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto p
	}
	v = h + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		h = v
		u = w
		goto o
	}
f:
	f = 0
q:
	if f == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11712(m, R, S, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	x = l0 + 24
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if U == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if W == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	X = Fn6694(m, f, x, 0, l0+28)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = c
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto g
	}
	i = l1
	A = z
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn17663(m, 8527807, A)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto t
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto s
	}
g:
	j = 0
u:
	if j != 0 {
		goto v
	}
h:
	d = 1
b:
	m.StepsLeft = a
	return d
i:
	l = 0
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	e = g
	goto m
n:
	m.StepsLeft = a - 1
	s = Fn11706(m, 1, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = s
	if s != 0 {
		goto c
	}
	d = c
	goto b
p:
	f = h
	goto q
r:
	m.StepsLeft = a - 1
	y = Fn11706(m, 1, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(x))) = y
	if y != 0 {
		goto d
	}
	d = c
	goto b
t:
	j = i
	goto u
v:
	m.StepsLeft = a - 1
	aa = Fn6686(m, j, l0+32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = c
		goto b
	}
	goto h
	goto h
}
func Fn11607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, p, f, q, j, k, r, s, l, t, i, n, g, u, v int32
	var w, x, y, z, A, B, d, o, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	h = Fn8533(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = -1
	if l3 == 0 {
		e = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q == 0 {
		goto f
	}
	if l3&7 == 0 {
		goto d
	}
	if h != 4 {
		e = f
		goto b
	}
d:
	j = 0
	k = l1 - l2
	if base.B2i32(l1 != l2)&base.B2i32(j < l3)&(base.B2i32(uint32(k) < uint32(l3))|base.B2i32(uint32(j-l3) < uint32(k))) != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+248))
	if h == 4 {
		goto i
	}
	if i != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	A = Fn9133(m, c, g, l1, l2, l3, 4193)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	if d != 0 {
		goto k
	}
	o = -1
l:
	e = o
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	if uint32(l3) < 16 {
		e = f
		goto b
	}
	if l3&7 == 0 {
		goto d
	}
	e = f
	goto b
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8533149)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 162, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if i == 0 {
		m.StepsLeft = a
		return l3 - 8
	}
	if h == 4 {
		goto m
	}
	n = l3
n:
	m.StepsLeft = a
	return n + 8
m:
	n = (l3 + 7) & -8
	goto n
i:
	if i != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	w = Fn9135(m, c, g, l1, l2, l3, 4193)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
o:
	m.StepsLeft = a - 1
	u = Fn9134(m, c, g, l1, l2, l3, 4192)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto c
j:
	m.StepsLeft = a - 1
	y = Fn9132(m, c, g, l1, l2, l3, 4192)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
k:
	o = d
	goto l
}
func Fn11608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, aH, aI, aJ, S, aK, e, T, U, f, n, o, p int32
	var V, v, W, w, X, x, y, z, Y, g, aL, l, A, aM, aN, Z int32
	var aO, aP, B, aQ, aa, aR, ab, ac, ad, q, ae, af, ag, ah, r, i int32
	var ai, aj, ak, al, C, h, aS, D, aT, aU, aV, aW, E, F, G, H int32
	var aX, am, an, ao, s, ap, aq, ar, as, t, j, at, au, av, aw, I int32
	var d, aY, J, aZ, a0, a1, a2, K, L, N, k, a3, a4, O, a5, a6 int32
	var a7, ax, a8, ay, a9, az, aA, aB, ba, aC, bb, bc, bd, aD, aE, be int32
	var bf, bg, bh, aF, bi, bj, bk, bl, bm, aG, bn, u int32
	_, _ = ba, bl
	P = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		u = P
		goto c
	}
	if l1 != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if bi != 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+716))
	if aG == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+656))
	base.MemoryCopy(m, bn, l2, aG)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = 1
	u = P
c:
	m.StepsLeft = b
	return u
i:
	Q = 0
	m.StepsLeft = b - 1
	R = Fn8541(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if R <= 0 {
		goto k
	}
	e = R << 3
	T = 0
	if base.B2i32(l1 == T)|base.B2i32(c == T) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto e
	}
	if e == 128 {
		goto l
	}
	if e == 192 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ae = 8
	af = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ad&q, ae) | base.I32_rotr(ad, af)&q
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = base.I32_rotr(ag&q, ae) | base.I32_rotr(ag, af)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	if e == 192 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	ap = 8
	aq = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ao&s, ap) | base.I32_rotr(ao, aq)&s
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = base.I32_rotr(ar&s, ap) | base.I32_rotr(ar, aq)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if e != 256 {
		goto b
	}
	t = -192
	j = as
	at = v
	au = w
	av = p
	aw = x
	I = 10818448
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[112]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[113]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[114]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[115]))))
	K = aY ^ (aZ ^ (a0<<24 ^ av ^ a1<<16 ^ a2<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = at ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ au
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[112]))))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[113]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[114]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[115]))))
	ax = a3 ^ (a4 ^ a5<<24 ^ a6<<16 ^ a7<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = ax
	a8 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	ay = a8 ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+244))) = ay
	a9 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	az = a9 ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+248))) = az
	aA = j ^ az
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aA
	t = t + 32
	j = aA
	at = L
	au = N
	av = K
	aw = k
	I = I + 4
	goto p
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401544)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 130, S, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	aB = c + 248
	m.StepsLeft = b - 1
	ba = Fn8892(m, l1, e, aB)
	a = m.M
	b = m.StepsLeft
	aC = c + 504
	m.StepsLeft = b - 1
	bb = Fn8982(m, aC, c, aB)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		u = Q
		goto c
	}
	if l2 == 0 {
		goto q
	}
	aE = l2
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+716))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	bg = Fn8985(m, aC, aE, be, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 1 {
		u = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = 1
g:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = aF
	m.StepsLeft = b
	return aF
b:
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto f
h:
	goto b
n:
	y = 10818448
	z = -160
	Y = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[113]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[114]))))
	Z = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[115]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[112]))))
	B = aL ^ (aM<<24 ^ Y ^ aN<<(uint(Z)%32) ^ aO<<8 ^ aP)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aQ = *(*int32)(unsafe.Add(a, uint32(g+164)))
	aa = aQ ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ab = aR ^ aa
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ab
	ac = z + Z
	if ac != 0 {
		y = y + 4
		z = ac
		Y = B
		goto s
	}
	goto h
o:
	r = -168
	i = ah
	ai = v
	aj = w
	ak = p
	al = x
	C = 10818448
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[112]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[113]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[114]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[115]))))
	E = aS ^ (aT ^ (aU<<24 ^ ak ^ aV<<16 ^ aW<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ai ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ al
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if r == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+184)))
	am = aX ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = am
	an = i ^ am
	*(*int32)(unsafe.Add(a, uint32(h+212))) = an
	r = r + 24
	i = an
	ai = F
	aj = G
	ak = E
	al = H
	C = C + 4
	goto t
q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+500))
	if bd == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if aD == 0 {
		goto g
	}
	aE = aD
	goto r
j:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+716))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	bl = Fn8985(m, c+504, l2, bj, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11678(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	_, _, _, _, _ = e, i, k, p, r
	m.StepsLeft = a - 1
	Fn7984(m, 13179760)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 12977088)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6371(m, 8861973, 32769, 8862131)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13179892)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13007652)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6371(m, 8883407, 32769, 8884058)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6371(m, 8878449, 32769, 8884036)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180024)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180156)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6371(m, 8710470, 32769, 8888030)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6371(m, 8887977, 32769, 8888030)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13007784)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13007916)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008312)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008444)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008048)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008180)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180288)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180420)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180552)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13180684)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008576)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008708)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008840)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13008972)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13009104)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7984(m, 13009236)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = 1
		*(*uint8)(unsafe.Add(b, _consts[116])) = uint8(J)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, w, x, y, l, z, c, A, B, C, D, n, o, i, d, j int32
	var E, F, G, e, p, H, I, J, k, q, K, L, N, f, r, O int32
	var s, P, t, Q, u, R, g, S, T, U, v, V int32
	_ = B
	m.StepsLeft = a - 1
	h = Fn6749(m, l1, 8540907)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn11741(m, h, 8986334, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn6285(m, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411086)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524297, v, v)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411086)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524320, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	n = D
g:
	if 0 < n {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8411086)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 136, u, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = t
b:
	m.StepsLeft = a - 1
	Fn6234(m, c, 7591)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
f:
	n = -1
	goto g
h:
	o = 0
	i = o
	d = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if base.B2i32(c == j)|base.B2i32(d < j) != 0 {
		e = j
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if E <= d {
		e = 0
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+4))
	G = *(*int32)(unsafe.Add(b, uint32(F+d<<2)))
	e = G
c:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	if p != 0 {
		goto k
	}
	k = i
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if q != 0 {
		goto m
	}
	f = k
n:
	r = d + 1
	if c == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	s = O
p:
	if r < s {
		i = f
		d = r
		goto j
	}
	if f != 0 {
		g = f
		goto b
	}
	goto i
k:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn7590(m, H, p)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		k = i + 1
		goto l
	}
	g = 0
	goto b
m:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	L = Fn7592(m, K, q)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		f = k + 1
		goto n
	}
	g = 0
	goto b
o:
	s = -1
	goto p
}
func Fn11975(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, j, k, l, g, n, o, p, q, c, r, s, t, u, v int32
	var w, x, y, z, A, B, C, d, D, E, e, F, h, G, H, I int32
	var J, K, L int32
	_, _, _, _, _ = p, t, y, B, H
	i = m.G0
	f = i - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = l - 8
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn6284(m, 12976932)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	w = Fn11761(m, c, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn6299(m, c, 3, 0, f+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	e = Fn4984(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto g
	}
h:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+h))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn6285(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = J
	m.StepsLeft = a - 1
	Fn726(m, l1, 8591751, 3, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	p = Fn507(m, o, 8715223, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	t = Fn507(m, s, 8569904, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	y = Fn6285(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	B = Fn507(m, A, 8569904, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, h, E, d)
	goto h
}
func Fn12221(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, c, p, q, r, s, f, t, g, h, u, i, j, d, v int32
	var k, w, x, l, e, y, z, A, B, C, D, E, F int32
	_, _ = B, E
	n = 0
	o = m.G0
	c = o - 8224
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8220
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8216
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 15
	m.StepsLeft = a - 1
	q = Fn710(m, p, 8762123, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if s != 0 {
		goto c
	}
	f = 8
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[118])))
	g = *(*int32)(unsafe.Add(b, _consts[119]))
	if g == 0 {
		goto e
	}
	i = g
f:
	j = 0
	m.StepsLeft = a - 1
	d = Fn12203(m, j, t, 8763226, f, j, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	k = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a - 1
	Fn4519(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	base.MemoryFill(m, c+16, l, int32(8192))
	e = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn3140(m, d, c+16, 8191, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	E = Fn3125(m, d, 3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 8224
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = 9
	goto d
e:
	m.StepsLeft = a - 1
	h = Fn3168(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[119])) = h
	i = h
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
i:
	A = *(*int32)(unsafe.Add(b, _consts[77]))
	if A != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn733(m, l1, e, c+16)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = e + 1
	goto h
j:
	m.StepsLeft = a - 1
	B = Fn3125(m, d, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, s, g, l, c, d, t, u, e, v, n, f, w, x, o, y int32
	var p, q, z, h, A, B, C, D, i, E, F, G, H, I, J, K int32
	var j, L, r int32
	_ = J
	m.StepsLeft = a - 1
	k = Fn12559(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		r = k
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = l1 - -64
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn12521(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	j = 0
j:
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn12533(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = c + 68
	goto f
c:
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
d:
	j = d
	goto j
h:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	v = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if g == v {
		h = e
		goto e
	}
	if e != 37 {
		goto l
	}
	n = 0
m:
	if 36 < uint32(e) {
		goto n
	}
	f = e*40 + 11030048
o:
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if uint32(w) < 37 {
		h = e
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+96))
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if 17 <= uint32(o) {
		goto p
	}
	p = f
q:
	m.StepsLeft = a - 1
	q = Fn12522(m, x, p, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	h = q
e:
	*(*int32)(unsafe.Add(b, uint32(d)+56)) = h
	m.StepsLeft = a - 1
	A = Fn12559(m, d, c, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)+84))
	m.StepsLeft = a - 1
	i = Fn2364(m, D, 8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = i
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+60))
	G = *(*int32)(unsafe.Add(b, uint32(g)+88))
	m.StepsLeft = a - 1
	H = Fn2580(m, i, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	J = Fn12523(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
l:
	n = e
	goto m
n:
	f = n
	goto o
p:
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	p = y
	goto q
k:
	r = 2
	goto c
}
func Fn12612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, n, c, o, p, q, r, g, s, t, u, h, v int32
	var w, x, i, y, z, d, A, B, C, D, E, e int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if k != 0 {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 5
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto d
	}
	if c != 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if o != 1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12590(m, p, q, 14)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s | 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if v&1 != 0 {
		goto k
	}
	i = h
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto m
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
f:
	m.StepsLeft = b
	return l2
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = l
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8148
	m.StepsLeft = b
	return e
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, D, l1, 31)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = l1
	goto b
d:
	e = l1 + 1
	goto b
c:
	if c == 62 {
		e = l1
		goto b
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = x
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto f
}
func Fn12661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, e, n, o, p, f, q, r, d, s int32
	var t, u, v, w int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto d
	}
	if c != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if g != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12590(m, h, i, 16)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return l1 + 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, v, l1, 32)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8180
	m.StepsLeft = b
	return l1
g:
	base.MemoryFill(m, d, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8175
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8180
	goto b
c:
	if c == 62 {
		goto j
	}
	if c == 47 {
		goto i
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8138
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if n&1 != 0 {
		goto m
	}
	f = e
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t == 0 {
		goto h
	}
	goto f
k:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = p
	goto n
}
func Fn12720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, h, o, p, q, i, r, s, t, u, v, j, w, x int32
	var y, z, e, f, A, k, B, C, D, E, F, G, H, I, l, J int32
	var d int32
	n = m.G0
	c = n - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch g - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto c
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	if g != 101 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if u&1 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8233
d:
	d = 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
c:
	l = 0
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
	d = l
	goto b
e:
	m.StepsLeft = b - 1
	H = Fn12749(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F != G {
		goto c
	}
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C == 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = 3
	d = 1
	goto b
h:
	base.MemoryCopy(m, c, l1, int32(48))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + z
	if uint32(y) <= uint32(f) {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = A - 9
	if base.B2i32(23 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&8388627 == 0) != 0 {
		goto f
	}
	e = e + 1
	goto p
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto d
j:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto q
	}
	i = 0
r:
	m.StepsLeft = b - 1
	r = Fn12775(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	goto d
q:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	i = q
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	j = 1
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = j
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto l
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + e
	goto s
f:
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto o
}
func Fn12744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, v, w, x, y, i, z, A, B, C, d, D, E int32
	var j, F, G, k, l, e, g, H, n, o, p, q, I, r, J, K int32
	var s, L, N, O, P, f int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch h - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto d
	case 3:
		goto h
	case 4:
		goto i
	default:
	}
	if h == 101 {
		goto j
	}
	if h != 138 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn12741(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if N == 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = 3
	f = 1
	goto c
b:
	f = 1
	goto c
d:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	d = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+88))
	m.StepsLeft = b - 1
	j = Fn12595(m, l1, d, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	if j != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k
	g = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(g) < uint32(H) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto o
	}
	s = 0
p:
	if s == G {
		goto b
	}
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto b
j:
	i = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if z&i != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	A = Fn12749(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto c
i:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 34)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	w = Fn12775(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8247
	f = i
	goto c
n:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	o = n - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388635 == p) == p {
		goto r
	}
	q = e
s:
	e = q
	g = g + 1
	goto m
r:
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(n)
	q = e + 1
	goto s
o:
	m.StepsLeft = b - 1
	r = Fn12774(m, l0, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	if r != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = K
	goto p
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto l
}
func Fn12771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, i, d, r, j, e, k, s, t, c, u, v, w, x, l, y int32
	var z, f, A, n, B, g, C, D, o, p, E, F, h int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = l2 + 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = l1 - -64
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if t == k {
		goto b
	}
	j = e + 68
	goto h
g:
	m.StepsLeft = b
	return 0
i:
	if e != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	c = Fn12521(m, q)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o != 0 {
		goto n
	}
d:
	m.StepsLeft = b - 1
	Fn12533(m, l1, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	i = d + 28
	goto f
b:
	goto i
c:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
k:
	h = 2
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l != 0 {
		n = l
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	m.StepsLeft = b - 1
	f = Fn2363(m, z, 8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	if f != 0 {
		n = f
		goto e
	}
	g = 2
o:
	if g != 0 {
		h = g
		goto c
	}
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	g = 0
	goto o
n:
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto c
	}
	goto d
	goto d
}
func Fn12890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, H, I, q, f, r, J, K, L, s, N, O, t, P int32
	var Q, l, g, R, S, T, u, U, V, h, n, v, w, W, X, i int32
	var Y, e, j, x, y, k, z, Z, A, B, C, o, aa, p, D, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, E, F, al, am int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn12897(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	s = c + 8
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	t = Fn12854(m, l1, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	Q = 11197440
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l+g-1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[120]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[120]))))
	U = *(*int32)(unsafe.Add(a, _consts[121]))
	V = base.I32_rem_u_s(S*(u*u)+g, U)
	h = V<<4 + 11197456
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == n {
		i = n
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g == w {
		goto l
	}
	if uint32(g) < uint32(w) {
		i = n
		goto b
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h = Q + X<<4
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if r != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = c
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = c
	goto o
c:
	F = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = F
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+51)) = uint8(am)
	m.StepsLeft = b
	return F
j:
	E = t
p:
	m.StepsLeft = b
	return E
q:
	if i != 0 {
		goto r
	}
	e = 0
s:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 11 < uint32(j) {
		p = j
		goto d
	}
	x = int32(1) << (uint(j) % 32)
	if x&2596 != 0 {
		goto t
	}
	if x&1280 == 0 {
		p = j
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(y)+24))
	z = k & -261633
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		o = z | (k&261632 + 512)
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 262144 <= uint32(k) {
		goto u
	}
	B = 512
	if A != 1 {
		goto v
	}
	C = k&511 | B
w:
	o = C
e:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
x:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = aa
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ac = Fn12922(m, l0, l1, e+20, l2, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	goto q
l:
	m.StepsLeft = b - 1
	W = Fn2584(m, v, l, g)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto m
	}
	i = h
	goto b
r:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = Y
	goto s
f:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	E = ak
	goto p
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ah = Fn12851(m, af, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	goto f
u:
	if A != 1 {
		goto x
	}
	o = z | 512
	goto e
v:
	C = B
	goto w
}
func Fn12958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, f, e, c, o, v, R, S, h, T, i, w, x, y, p, z int32
	var d, A, B, C, D, j, q, r, s, E, g, F, G, H, I, t int32
	var J, K, L, k, l, U, N, V, W, X, Y, Z, n, O, aa, ab int32
	var u, ac, ad, P int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 8
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l2
	e = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) <= uint32(c) {
		n = c
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o != 92 {
		goto m
	}
	h = c + 1
	if uint32(l3) <= uint32(h) {
		n = h
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	i = h
	w = T
n:
	if base.I32_extend8_s(w) < 0 {
		goto o
	}
	c = i + 1
	goto e
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return P
b:
	P = 0
	goto g
c:
	m.StepsLeft = a - 1
	ac = Fn12928(m, l0, l1, u)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	P = ac
	goto g
h:
	u = c + 1
	goto c
p:
	O = n - e
	if O <= 0 {
		u = n
		goto c
	}
	m.StepsLeft = a - 1
	aa = Fn12926(m, l0, e, O)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	u = n
	goto c
f:
	goto p
m:
	if o != 41 {
		i = c
		w = o
		goto n
	}
	v = c - e
	if v <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	R = Fn12926(m, l0, e, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	goto b
a:
	m.StepsLeft = a
	return 0
o:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = i
	x = f + 12
	y = 1
	p = *(*int32)(unsafe.Add(b, uint32(x)))
	z = p + y
	d = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32(d) <= 223 {
		goto q
	}
	if uint32(d) <= 239 {
		goto r
	}
	if 244 < uint32(d) {
		goto i
	}
	if d == 244 {
		goto s
	}
	C = 191
t:
	if d == 240 {
		goto u
	}
	D = 128
v:
	j = 3
	q = C
	r = D
	s = 7
j:
	E = s & d
	g = z
	F = j
	G = q
	H = r
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 2097151
	if uint32(l3) <= uint32(g) {
		k = I
		l = g
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(uint32(t) < uint32(H))|base.B2i32(uint32(G) < uint32(t)) != 0 {
		k = I
		l = g
		goto d
	}
	J = t&63 | E<<6
	K = 1
	L = F - K
	if L != 0 {
		E = J
		g = g + K
		F = L
		G = 191
		H = 128
		goto w
	}
	k = J
	l = p + j + 1
d:
	*(*int32)(unsafe.Add(b, uint32(x))) = l
	if k != 2097151 {
		goto x
	}
	N = i - e
	if 0 < N {
		goto y
	}
k:
	m.StepsLeft = a - 1
	X = Fn12926(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	e = Z
	goto l
i:
	k = 2097151
	l = z
	goto d
q:
	if uint32(d) < 194 {
		goto i
	}
	j = y
	q = 191
	r = 128
	s = 31
	goto j
r:
	if d == 237 {
		goto z
	}
	A = 191
A:
	if d == 224 {
		goto B
	}
	B = 128
C:
	j = 2
	q = A
	r = B
	s = 15
	goto j
z:
	A = 159
	goto A
B:
	B = 160
	goto C
s:
	C = 143
	goto t
u:
	D = 144
	goto v
x:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = U
	goto e
y:
	m.StepsLeft = a - 1
	V = Fn12926(m, l0, e, N)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	goto k
	goto k
}
func Fn13003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, d, j, w, k, x, g, y, z, l, n, A, o, p, q int32
	var r, B, h, c, e, s, C, D, E, t, F, f, G, u, H, I int32
	var J, K, L int32
	i = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	n = Fn690(m, g, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		h = n
		goto c
	}
	o = 9
	p = g
	q = l
	r = 4
f:
	m.StepsLeft = b - 1
	Fn673(m, o, q, 0, r, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 16
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	f = Fn12995(m, e, t, h+16, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I == 18 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13446(m, f, l1, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	k = 1
	m.StepsLeft = b - 1
	Fn672(m, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = j
		p = i
		q = i
		r = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z
	goto c
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if u == 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if H == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	m.StepsLeft = b - 1
	Fn13505(m, t, f, l1, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13012(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, s, e, f, t, u, v, w, x, y int32
	var z, A, d, B, g, C, D, E, F, G, h, H, i, I, J, K int32
	var j, L, k, N int32
	_ = y
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	o = Fn710(m, n, 8801437, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	y = Fn719(m, l1, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4509(m, d, g, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(e-12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+25)))
	m.StepsLeft = b - 1
	Fn12431(m, d, D+16, base.B2i32(F<<8 == 256))
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = A - 16
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12461(m, f, h, j, j, j, 11027728)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8619116, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12461(m, f, h, i, i, i, 11027872)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4568(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4981(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13037(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, e, u, i, v, l, c, w, x, y, z, g, j, n, A int32
	var d, B, C, o, D, E, p, F, q, G, H, h, I, r, J, k int32
	var s, K, L, N, O, P int32
	_ = O
	t = m.G0
	f = t - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if u&8 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l - 16
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto f
	}
	if e != 0 {
		goto g
	}
	g = 0
h:
	j = 0
	if c == j {
		d = j
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		d = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	d = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	if E&255 == 2 {
		goto k
	}
	p = 13448976
l:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F
m:
	m.StepsLeft = b - 1
	G = Fn13079(m, g, e, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = I + 1
	if r == 0 {
		k = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = J
d:
	m.StepsLeft = b - 1
	s = Fn13068(m, k, d, g, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	O = Fn13073(m, L, s, d, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	i = 0
	m.StepsLeft = b - 1
	Fn673(m, 10, e, i, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	g = l0 + 48
	goto h
i:
	m.StepsLeft = b - 1
	Fn13078(m, c, g, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	q = D
	goto m
k:
	p = 13449024
	goto l
n:
	k = 0
	goto d
}
func Fn13044(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, Y, B, Z, f, c, aa, o, g, ab, C, D, p, q, E, F int32
	var ac, ad, G, h, H, i, I, ae, r, j, d, af, ag, ah, k, ai int32
	var J, K, s, t, L, N, aj, ak, O, l, P, n, Q, al, u, R int32
	var am, an, v, S, T, U, ao, V, W, X, w, x, y, z, A, ap int32
	var aq int32
	e = 0
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 2 {
		goto h
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[124]))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aa == 8 {
		goto i
	}
	v = c
j:
	S = 1
	if v != 0 {
		goto k
	}
	T = S
	U = f
l:
	w = 18
	x = T
	y = U
	z = e
	A = 9
d:
	m.StepsLeft = a - 1
	Fn673(m, A, x, z, w, y)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn13042(m, l0, l1, ag, j)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	m.StepsLeft = a
	return
h:
	B = 2
	m.StepsLeft = a - 1
	Fn672(m, B, B)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		w = e
		x = e
		y = e
		z = e
		A = 1
		goto d
	}
e:
	m.StepsLeft = a
	return
f:
	w = 0
	x = V
	y = W
	z = X
	A = 3
	goto d
k:
	ao = *(*int32)(unsafe.Add(b, uint32(v)+4))
	V = S
	W = f
	X = ao + 16
	goto f
i:
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		r = o
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if g == c {
		r = o
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ab&1 != 0 {
		goto m
	}
	G = g
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(G)+8))
	H = base.B2i32(h == c)
	if h == c {
		i = H
		goto b
	}
	if h != 0 {
		G = h
		goto n
	}
	i = H
b:
	I = i
o:
	if I == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	r = ae
g:
	j = l0 - -64
	d = *(*int32)(unsafe.Add(b, _consts[125]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if af == 8 {
		goto q
	}
	u = d
r:
	R = 2
	if u == 0 {
		T = R
		U = j
		goto l
	}
	am = *(*int32)(unsafe.Add(b, uint32(u)+4))
	V = R
	W = j
	X = am + 16
	goto f
p:
	an = *(*int32)(unsafe.Add(b, _consts[124]))
	v = an
	goto j
m:
	C = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if C == 0 {
		goto s
	}
	D = C + 1
	p = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = D - 1
	E = 0
	F = base.B2i32(q != E)
	if q == E {
		i = F
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(g)+288))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+p)))
	if ad != c {
		D = q
		p = p + 4
		goto t
	}
	i = F
	goto b
s:
	I = 0
	goto o
q:
	ag = *(*int32)(unsafe.Add(b, uint32(r-8)))
	if d == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(j)))
	k = *(*int32)(unsafe.Add(b, uint32(ah)+16))
	if k == d {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if ai&1 != 0 {
		goto u
	}
	O = k
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(O)+8))
	P = base.B2i32(l == d)
	if l == d {
		n = P
		goto c
	}
	if l != 0 {
		O = l
		goto v
	}
	n = P
c:
	Q = n
w:
	if Q != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, _consts[125]))
	u = al
	goto r
u:
	J = *(*int32)(unsafe.Add(b, uint32(k)+272))
	if J == 0 {
		goto x
	}
	K = J + 1
	s = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = K - 1
	L = 0
	N = base.B2i32(t != L)
	if t == L {
		n = N
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(k)+288))
	ak = *(*int32)(unsafe.Add(b, uint32(aj+s)))
	if ak != d {
		K = t
		s = s + 4
		goto y
	}
	n = N
	goto c
x:
	Q = 0
	goto w
}
func Fn13094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, s, c, j, e, t, u, v, w, k, l, n, o, p, q, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, r, N int32
	var O, f, P, g, Q, R, S, T, U, V, W, X, Y, Z, aa, d int32
	var ab, h int32
	_, _, _, _, _, _, _ = v, A, D, H, K, U, Z
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	j = i
f:
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	v = Fn5297(m, u, 8945671)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	n = Fn17670(m, l)
	b = m.M
	a = m.StepsLeft
	o = 0
	if o < n {
		goto i
	}
	p = o
j:
	q = p
k:
	if q <= 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	A = Fn5297(m, x, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	D = Fn5297(m, C, 8848558)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	H = Fn5297(m, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	K = Fn5297(m, J, 8934764)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 1
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	f = Fn5413(m, N, O, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
c:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Z = Fn5297(m, Y, 8936864)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = r
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
e:
	j = l0
	goto f
g:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn13084(m, l1, e, 115, e, 8950502, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = i
		goto d
	}
a:
	m.StepsLeft = a
	return 0
h:
	q = 0
	goto k
i:
	p = n
	goto j
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = 2
	d = 0
	m.StepsLeft = a - 1
	Fn5490(m, d, d, d, 21, d)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = 0
	goto d
l:
	m.StepsLeft = a - 1
	g = Fn13091(m, f, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	U = Fn5297(m, T, g)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, d, p, G, q, H, g, I, J, r, s, K, t, u, v int32
	var w, L, h, x, y, N, O, P, Q, e, R, z, f, S, A, i int32
	var B, C, T, j, k, l, n, D, U, E, c int32
	o = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn690(m, g, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto e
	}
	t = 9
	u = g
	v = r
	w = 4
i:
	m.StepsLeft = b - 1
	Fn673(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch R - 9 {
	case 0, 4:
		goto k
	default:
		B = e
	}
l:
	m.StepsLeft = b - 1
	C = Fn5471(m, B, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	k = h + 16
	if j == k {
		goto m
	}
	if j == 0 {
		goto n
	}
	if k == 0 {
		goto o
	}
	l = j
	n = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != U {
		goto q
	}
	E = 1
	if D != 0 {
		l = l + E
		n = n + E
		goto p
	}
	c = 1
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn672(m, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		t = p
		u = o
		v = o
		w = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	h = J
	goto e
j:
	N = *(*int32)(unsafe.Add(a, uint32(x)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto f
	}
	f = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S == 1 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if A != 0 {
		f = A
		goto r
	}
f:
	i = 0
t:
	if i != 0 {
		B = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	i = f
	goto t
m:
	c = 1
	goto c
n:
	c = 0
	goto c
o:
	c = 0
	goto c
q:
	c = 0
	goto c
}
func Fn13237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, p, q, r, g, f, h, s, t, u, v, i, j, w int32
	var x, y, e, z, A, k, B, C, D, E, l, F, G, n, H int32
	o = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -5
	m.StepsLeft = b - 1
	q = Fn710(m, p, 8762132, d+-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = g - 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch z - 9 {
	case 0, 4:
		goto f
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if k == B {
		n = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	m.StepsLeft = b - 1
	l = Fn13478(m, D+8, e, k, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, d+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn12408(m, 9, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn13446(m, n, l1, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13396(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, j, k, B, C, D, l, E, d, n, o, F int32
	var p, G, e, q, r, s, f, t, g, H, u, v, h, w, I, i int32
	var J, K int32
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	z = Fn710(m, y, 8514062, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l == n)|(base.B2i32(8 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&408 == n)) != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	p = Fn5041(m, F, l, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(e == 0)|base.B2i32(e == d+44) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == 0 {
		i = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if r == 0 {
		i = e
		goto d
	}
	s = -1
	if e == 0 {
		h = s
		goto e
	}
	f = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		h = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t != 0 {
		goto i
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v != 0 {
		f = v
		goto h
	}
	h = 0
e:
	w = h
j:
	if w != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i = I
d:
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
i:
	g = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(g+20) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(uint32(H) < uint32(e)) {
		w = 1
		goto j
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != 0 {
		g = u
		goto k
	}
	goto f
	goto f
}
func Fn13566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32) int32 {
	a := m.M
	var B, b, e, f, g, h, i, j, c, C, d, D, k, E, F, l int32
	var G, H, n, I, J, o, p, q, r, s, t, u, v, w, x, y int32
	var z int32
	var A float32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if B != 0 {
		b = 255
		e = 24
		f = 127
		g = 8
		h = 16
		o = int32(uint32(l2)>>(uint(h)%32)) & b
		p = l2 & b
		q = l1 & b
		r = int32(uint32(l1)>>(uint(g)%32)) & b
		s = int32(uint32(l2)>>(uint(e)%32)) & f
		t = int32(uint32(l1)>>(uint(e)%32)) & f
		u = int32(uint32(l2)>>(uint(g)%32)) & b
		v = int32(uint32(l1)>>(uint(h)%32)) & b
	} else {
		i = l0 + 6200
		j = 2
		c = l2 << (uint(j) % 32)
		C = *(*int32)(unsafe.Add(a, uint32(i+c)))
		d = l1 << (uint(j) % 32)
		D = *(*int32)(unsafe.Add(a, uint32(i+d)))
		k = l0 + 2064
		E = *(*int32)(unsafe.Add(a, uint32(k+c)))
		F = *(*int32)(unsafe.Add(a, uint32(d+k)))
		l = l0 + 1040
		G = *(*int32)(unsafe.Add(a, uint32(l+c)))
		H = *(*int32)(unsafe.Add(a, uint32(d+l)))
		n = l0 + 16
		I = *(*int32)(unsafe.Add(a, uint32(n+c)))
		J = *(*int32)(unsafe.Add(a, uint32(n+d)))
		o = I
		p = E
		q = F
		r = H
		s = C
		t = D
		u = G
		v = J
	}
	A = base.F32_div(l3, float32(100))
	w = r - u
	x = v - o
	y = q - p
	z = (t - s) << 1
	return base.B2i32(w*w+x*x+y*y+z*z <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(A, A), float32(260100))))
}
func Fn13593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, n, d, b, i, y, o, p, j, q, r, k, z, s, t, l int32
	var u, v, e, f, w, x, g int32
	h = *(*int32)(unsafe.Add(c, uint32(l0)+uint32(_consts[127])))
	if 2 <= h {
		n = int32(uint32(h) >> 1)
		d = l1 + h + (n ^ -1)
		b = l1 - n
		if base.B2i32(l2 != l3)|base.B2i32(d != b) == 0 {
			m.StepsLeft = a - 1
			Fn13585(m, l0, l3, b, l4)
			c = m.M
			a = m.StepsLeft
		} else {
			if d < b {
				i = b
			} else {
				i = d
			}
			y = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			o = y - 1
			if i < o {
				p = i
			} else {
				p = o
			}
			if b < d {
				j = b
			} else {
				j = d
			}
			q = 0
			if q < j {
				r = j
			} else {
				r = q
			}
			if l3 < l2 {
				k = l2
			} else {
				k = l3
			}
			z = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			s = z - 1
			if k < s {
				t = k
			} else {
				t = s
			}
			if l2 < l3 {
				l = l2
			} else {
				l = l3
			}
			u = 0
			if u < l {
				v = l
			} else {
				v = u
			}
			e = v
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if t < e {
					break
				}
				f = r
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f <= p {
						m.StepsLeft = a - 1
						Fn13585(m, l0, e, f, l4)
						c = m.M
						a = m.StepsLeft
						f = f + 1
						continue
					}
					break
					break
				}
				e = e + 1
				continue
				break
			}
		}
	} else {
		if l3 < l2 {
			w = l3
		} else {
			w = l2
		}
		if l2 < l3 {
			x = l3
		} else {
			x = l2
		}
		g = w
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if x < g {
				break
			}
			m.StepsLeft = a - 1
			Fn13585(m, l0, g, l1, l4)
			c = m.M
			a = m.StepsLeft
			g = g + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn13678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, u, i, j, k, l, d, v, w, x, e, y, z int32
	var n, o, A, B, p, q, r, s, C, D, t int32
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+208))
	if base.B2i32(g == f)|base.B2i32(g <= f) == f {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+204))
	c = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+16))))
	if l2&u == 0 {
		goto a
	}
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(c == i) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+724))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+728))
	l = 5
	d = k + j*l - l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	if v == w {
		goto h
	}
	if uint32(k) < uint32(d) {
		d = d - 5
		goto g
	}
b:
	e = 0
i:
	if e == 1 {
		goto a
	}
	if e == 3 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+3))))
	if y&32 != 0 {
		goto c
	}
	if e != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+720))
	if z != 3 {
		goto a
	}
c:
	n = c + 12
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 0 {
		goto j
	}
	p = o
k:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	r = 16711935
	s = 8
	C = *(*int32)(unsafe.Add(b, uint32(c+s)))
	m.StepsLeft = a - 1
	Fn13682(m, l0, base.I32_rotr(q&r, s)|base.I32_rotr(q, int32(24))&r, C, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto l
	}
a:
	t = c + 20
	if uint32(t) < uint32(h+g*20) {
		c = t
		goto f
	}
	goto e
h:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d+4))))
	e = x
	goto i
j:
	m.StepsLeft = a - 1
	Fn13647(m, l0, 8603805)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(b, uint32(n)))
		p = B
		goto k
	}
l:
	m.StepsLeft = a
	return
}
func Fn13815(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		goto a
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		goto d
	}
	if base.F64_lt(l0, float64(2)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_sub(float64(5), l0)), float64(-8))), float64(4)), float64(0.5))
	}
a:
	return float64(0)
b:
	return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(l0, float64(5))), float64(8))), float64(4)), float64(0.5))
c:
	return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-3)), float64(-5))), float64(2)), float64(0.5))
d:
	return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(3)), float64(-5))), float64(2)), float64(0.5))
}
func Fn13911(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, g, v, d, w, x, h, y, z, e, A, B, i int32
	var C, D, j, k, l, n, o, p, E, q, F, r, G, s, H, I int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn697(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	C = Fn697(m, e, c+8, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = e
	k = i
f:
	l = j
	n = k
	o = 9
i:
	p = 0
	m.StepsLeft = a - 1
	Fn673(m, o, n, p, p, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q-2147483647) <= 2147483649 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(r-2147483647) <= 2147483649 {
		goto k
	}
	m.StepsLeft = a - 1
	s = Fn13572(m, q, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn13898(m, l1, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	g = 2
	m.StepsLeft = a - 1
	Fn672(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	goto c
j:
	m.StepsLeft = a - 1
	Fn680(m, 1, 8891160, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn680(m, 2, 8891160, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn13930(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, g, v, d, w, x, h, y, z, e, A, B, i int32
	var C, D, j, k, l, n, o, p, E, q, F, r, G, s, H, I int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn697(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	C = Fn697(m, e, c+8, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = e
	k = i
f:
	l = j
	n = k
	o = 9
i:
	p = 0
	m.StepsLeft = a - 1
	Fn673(m, o, n, p, p, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q-2147483647) <= 2147483649 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(r-2147483647) <= 2147483649 {
		goto k
	}
	m.StepsLeft = a - 1
	s = Fn13571(m, q, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn13898(m, l1, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	g = 2
	m.StepsLeft = a - 1
	Fn672(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	goto c
j:
	m.StepsLeft = a - 1
	Fn680(m, 1, 8891160, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn680(m, 2, 8891160, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn14059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, s, a, l, t, b, e, f, g, n, c, h, i, o, j, p int32
	var q, r, u int32
	_ = t
	k = l0 + l2&-8
	s = *(*int32)(unsafe.Add(d, uint32(k)))
	a = l2 & 7
	l = a << 3
	t = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	*(*int32)(unsafe.Add(d, uint32(k))) = s ^ (n&65535 | p<<(uint(q)%32))
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = u ^ (p&-65536 | int32(uint32(n)>>(uint(q)%32)))
	return
}
func Fn14155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, s, t, u, v, w, x, j, y, k, e, f, g, h, i, c int32
	var l, z, n, o, p, q, r, A int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		j = base.I32_rotl(t, int32(7)) + base.I32_rotl(u, int32(1)) + base.I32_rotl(v, int32(12)) + base.I32_rotl(w, int32(18))
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		j = x + 374761393
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = l1 + 24
	e = k
	f = d & 15
	g = j + y
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(f) <= 3 {
			break
		}
		r = 4
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		e = e + r
		f = f - r
		g = base.I32_rotl(A*-1028477379+g, int32(17)) * 668265263
		continue
		break
	}
	h = k + d&12
	i = d & 3
	c = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 0 {
			l = 1
			z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			h = h + l
			i = i - l
			c = base.I32_rotl(z*374761393+c, int32(11)) * -1640531535
			continue
		}
		break
		break
	}
	n = (int32(uint32(c)>>15) ^ c) * -2048144777
	o = (int32(uint32(n)>>13) ^ n) * -1028477379
	p = int32(uint32(o)>>16) ^ o
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(p&q, int32(8)) | base.I32_rotr(p, int32(24))&q
	m.StepsLeft = b
	return
}
func Fn14195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, n, o, x, y, z, e, f, i, A, p, B, C, D, E int32
	var q, r, F, s, t, G, H, I, c, j, J, K, k, L, N, O int32
	var P, g, h, l, Q, u, R, S, T, U, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	o = 2
	x = int32(uint32(n) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	z = y<<3&56 | n<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(z)
	e = d + 8
	f = l1 + 32
	i = o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto c
	}
	r = 118
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = int32(uint32(F)>>3) & 127
	if uint32(s) < uint32(r) {
		goto d
	}
	t = 246
e:
	m.StepsLeft = b - 1
	Fn14187(m, l1, 11298560, t-s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14187(m, l1, d+6, 10)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = 15
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I + c&j
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + int32(uint32(c)>>27)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = 31
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + int32(uint32(c)>>4)&k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L + int32(uint32(c)>>9)&j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N + int32(uint32(c)>>13)&k
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + int32(uint32(c)>>18)&j
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + int32(uint32(c)>>22)&k
	g = l0
	h = l1
	l = 7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	p = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(E)
	q = 4
	e = e + q
	f = f + q
	i = i - p
	goto b
d:
	t = r
	goto e
a:
	m.StepsLeft = b
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	u = 1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(U)
	v = 4
	g = g + v
	h = h + v
	l = l - u
	goto f
}
func Fn14388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	c := m.M
	var j, v, f, b, g, k, d, a, l, n, o, w, p, q, r, s int32
	var t, u, h, i int32
	_ = w
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	v = *(*int32)(unsafe.Add(c, uint32(l1)))
	f = j + v
	b = j
	g = 0
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(f) <= uint32(b) {
		goto b
	}
	k = l2 + g
	if uint32(l2+l3<<2) <= uint32(k) {
		goto b
	}
	d = b + 1
	a = int32(*(*int8)(unsafe.Add(c, uint32(b))))
	l = a & 255
	if 0 <= a {
		h = d
		i = l
		goto a
	}
	if 12 <= uint32((a+95)&255) {
		goto e
	}
	if uint32(d) < uint32(f) {
		goto c
	}
	u = d
f:
	h = u
	i = -1
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = i
	b = h
	g = g + 4
	goto d
c:
	n = b + 2
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if 93 < uint32((o+95)&255) {
		u = n
		goto f
	}
	w = base.B2i32(uint32(a) < 4294967239)
	if uint32(a) < 4294967239 {
		goto g
	}
	p = 11565472
h:
	if uint32(a) < 4294967239 {
		goto i
	}
	q = 188
j:
	if uint32(a) < 4294967239 {
		goto k
	}
	r = -37734
l:
	s = int32(*(*uint16)(unsafe.Add(c, uint32(p+q*l+o<<1+r))))
	if s != 0 {
		goto m
	}
	t = -1
n:
	h = n
	i = t
	goto a
b:
	*(*int32)(unsafe.Add(c, uint32(l1))) = f - b
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	m.StepsLeft = e
	return g >> 2
e:
	if base.B2i32(a == -55)|base.B2i32(77 < uint32((a+80)&255))|base.B2i32(uint32(f) <= uint32(d)) != 0 {
		h = d
		i = -1
		goto a
	}
	goto c
g:
	p = 11538864
	goto h
i:
	q = 380
	goto j
k:
	r = -49150
	goto l
m:
	t = s
	goto n
}
func Fn14603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, k, l, h, n, v, o, p, f, d, i, w, g, x, q int32
	var j, y, z, A, r, s, B, t, e, C, D, E, F int32
	var G int64
	u = m.G0
	b = u - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	G = *(*int64)(unsafe.Add(a, _consts[128]))
	k = l1 - l2
	if uint32(l3) < uint32(k) {
		goto c
	}
	l = k
d:
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	h = 0
f:
	m.StepsLeft = c - 1
	n = Fn4984(m, h+17)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(G, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = n + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + h
	p = l1
	f = l2
	d = l3
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = 0
	if base.B2i32(p == i)|base.B2i32(d == i) == i {
		goto h
	}
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C - e - 16
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(t)
	if l4 != 11973904 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 4 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F | 512
b:
	m.G0 = b + 560
	m.StepsLeft = c
	return e
c:
	l = l3
	goto d
e:
	h = l
	goto f
a:
	m.StepsLeft = c
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	m.StepsLeft = c - 1
	g = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+556, b+552, b+32, 128, b+28)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if uint32(g) <= uint32(f) {
		goto i
	}
	q = g - f
	if uint32(q) < uint32(d) {
		goto j
	}
	j = d
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	m.StepsLeft = c - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, b+32+f<<2, j, b, base.B2i32(y == 0)|base.B2i32(uint32(d) <= uint32(g)))
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = d - j
	s = 0
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+552))
	p = B
	f = s
	d = r
	goto g
i:
	r = d
	s = f - g
	goto l
j:
	j = q
	goto k
}
func Fn14647(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, D, i, E, F, n, o, G, H, d, e, k, p, q, r int32
	var I, s, t, u, v, w, x, y, J, K, f, g, h, l, L, N int32
	var O, z, P, Q, A, B, R, S, C int32
	c = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(j) {
		goto d
	}
	if j == 0 {
		f = c
		g = c
		h = c
		goto b
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch E - 1 {
	case 0:
		d = c
		e = c
		goto c
	default:
	case 5:
		goto e
	case 6:
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn690(m, i, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o != 0 {
		d = c
		e = o
		goto c
	}
	s = i
	t = n
	u = 27
g:
	v = s
	w = u
	x = t
	y = 9
h:
	m.StepsLeft = a - 1
	Fn673(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	l = Fn14581(m, h, 2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
k:
	K = *(*int32)(unsafe.Add(b, uint32(k)))
	f = d
	g = e
	h = K
	goto b
d:
	m.StepsLeft = a - 1
	Fn672(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
c:
	if j != 2 {
		f = d
		g = e
		h = c
		goto b
	}
	k = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if p == 6 {
		goto k
	}
	if p == 1 {
		f = d
		g = e
		h = c
		goto b
	}
	q = 2
	m.StepsLeft = a - 1
	r = Fn690(m, k, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		f = d
		g = e
		h = r
		goto b
	}
	s = k
	t = q
	u = 5
	goto g
e:
	H = *(*int32)(unsafe.Add(b, uint32(i)))
	d = c
	e = H
	goto c
f:
	F = *(*int32)(unsafe.Add(b, uint32(i)))
	d = F
	e = c
	goto c
i:
	if f != 0 {
		goto l
	}
	if g != 0 {
		goto m
	}
	B = 0
	m.StepsLeft = a - 1
	Fn17415(m, B, 8192, 8726600, B)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[129]))
	if S != 0 {
		goto n
	}
	C = 3
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	goto j
l:
	m.StepsLeft = a - 1
	N = Fn14648(m, f, l)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	z = 2
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z
	m.StepsLeft = a
	return
p:
	z = 3
	goto q
m:
	m.StepsLeft = a - 1
	P = Fn14649(m, g, l)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto r
	}
	A = 2
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = A
	m.StepsLeft = a
	return
r:
	A = 3
	goto s
n:
	C = 2
	goto o
}
func Fn14694(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, q, r, s, t, u, v, w, x, i, y, d, z, j int32
	var A, B, C, D, E, F, e, G, H, I, f, g, h, o, J, K int32
	var p, L, N, k int32
	_, _, _, _ = r, u, E, H
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l&16777216 != 0 {
		goto g
	}
	if l&33554432 != 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if x == 7 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(y) < 1073741824 {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4383(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(D) < 1073741824 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn4386(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
c:
	g = f + 24
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(o) < 2 {
		k = g
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if J&64 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = o - 1
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	p = K
l:
	m.StepsLeft = a - 1
	L = Fn4538(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = L
	k = g
d:
	m.StepsLeft = a
	return k
g:
	n = c + 56
	q = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if 1073741824 <= uint32(q) {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if t != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn4388(m, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return c + 80
m:
	m.StepsLeft = a - 1
	r = Fn4386(m, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
h:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	c = w - 56
	goto f
i:
	m.StepsLeft = a
	return c
b:
	G = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if G != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn4388(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = e
	goto c
j:
	j = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if A != 0 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = B
	m.StepsLeft = a
	return j
k:
	p = h
	goto l
}
func Fn14756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, f, g, h, r, s, i, t, u, v, j, w, x, y int32
	var z, d, A, B, k, C, D, l, E, n, F, G, o, H, I, J int32
	var c, K, L, N int32
	_ = A
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto e
	}
	f = l0 + 44
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	m.StepsLeft = b - 1
	Fn100(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4652(m, t+i*40+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = 0
	m.StepsLeft = b - 1
	A = Fn115(m, y, z, f, 8582654, 11, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4475(m, e, 8736447, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	k = Fn4985(m, g, 40)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if n != 0 {
		goto i
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	m.StepsLeft = b - 1
	Fn3210(m, o, I, J, c, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(L)
	m.StepsLeft = b - 1
	Fn14757(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	if w == x {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14765(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, e, t, u, v, w, x, i, f, y, j, k, l, z, n int32
	var g, o, p, q, A, h, r, B, d, C int32
	var D int64
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	m.StepsLeft = c - 1
	v = Fn710(m, u, 8937242, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if x == 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= f {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if k == 0 {
		goto h
	}
	n = k + j*40
	g = n + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o&65280 == 0 {
		d = g
		goto d
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	d = h
d:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = i
	goto c
f:
	y = *(*int32)(unsafe.Add(a, uint32(e-84)))
	if f <= y {
		j = f
		goto c
	}
	goto g
h:
	l = 0
	m.StepsLeft = c - 1
	Fn4475(m, l, 8736447, l)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		d = q
		goto d
	}
	h = q
	goto j
}
func Fn14873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, s, f, t, c, g, u, h, n, d, v, w, x, y, e int32
	var z, A, o, B, C, p, D, i, q, E, F, G, H, j, I, r int32
	var J, K, L int32
	k = 0
	l = 13435352
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[132])) = s
	f = l0 - 88
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto a
	}
	c = k
	g = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-84)))
	if u < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[132]))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if v != 0 {
		goto d
	}
	i = h
	q = n
e:
	E = *(*int32)(unsafe.Add(a, uint32(q+c)))
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	if F == i {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	I = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = I + 16
	c = c + 40
	g = g + 1
	goto c
a:
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (J - r) >> 4
	m.StepsLeft = b - 1
	K = Fn4390(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
d:
	w = *(*int32)(unsafe.Add(a, _consts[133]))
	if w == h {
		goto h
	}
	e = h
i:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(d+o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	C = *(*int32)(unsafe.Add(a, _consts[132]))
	p = C + o
	*(*int32)(unsafe.Add(a, _consts[132])) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	i = p
	q = D
	goto e
h:
	m.StepsLeft = b - 1
	Fn4648(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[132]))
		e = y
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4648(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[132]))
	j = H
	goto g
}
func Fn14887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, j, t, k, h, i, o, u, v, l, n, p, c, f int32
	var w, q, x, d, y, z, g int32
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 9630608 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	h = e + 12
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if o == 0 {
		goto d
	}
	if h == 0 {
		n = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+56))
	p = v
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if c != 0 {
		goto g
	}
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(x)
	g = f
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		g = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	g = d
	goto a
c:
	p = n
	goto e
d:
	l = 0
	if h == l {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l
	goto c
f:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, q, p, c)
	goto h
i:
	g = 0
	goto a
}
func Fn14963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, f, p, g, h, i, q, r, s, j, d, t, u int32
	var v, w, x, e, y, k, z int32
	_ = r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if o == 0 {
		goto e
	}
	g = c - 4096
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto f
	}
	d = h
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c-4144))))
	if t&8 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8716521, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(c-4112)))
	y = *(*int32)(unsafe.Add(a, uint32(c-4108)))
	k = *(*int32)(unsafe.Add(a, uint32(c-4104)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if k&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	m.StepsLeft = b
	return
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto k
	}
	goto a
f:
	i = c - 4104
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn14957(m, l0+16, c-4168)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto l
	}
	d = j
	goto g
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if u != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn15010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, f, o, p, c, q, g, r, i, s, t, d, u, v int32
	var j, w, h, x, k int32
	var y int64
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn4560(m, l0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	d = Fn4959(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	k = d
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn4652(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = c
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if i&65280 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if j&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto b
}
func Fn15056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, d, y, e, z, A, B, k, C, l, D, n, o int32
	var f, E, F, g, p, q, c, G, H, I, r, s, h, J, K, L int32
	var N, O, P, Q, R, S, T, i int32
	var j, U, t float64
	if l1 == 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if v&1 == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	w = Fn4421(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
h:
	d = l0 + -64
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (D|e)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == E {
		goto k
	}
l:
	n = f + 12
	goto j
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
m:
	if g == 0 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	p = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch G - 3 {
	case 0:
		goto a
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		p = c
		goto n
	default:
		goto d
	}
e:
	goto m
c:
	g = 0
	goto e
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(e) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = B + e<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		g = k
		goto e
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F == 0 {
		g = f
		goto e
	}
	goto l
a:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return i
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i = base.B2i32(T != 0)
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4692(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 1 < uint32(s) {
		goto a
	}
	h = 0
	if s == h {
		i = h
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if J != 48 {
		goto a
	}
	i = h
	goto f
p:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto u
	}
	t = j
v:
	if base.F64_eq(t, float64(0)) != 0 {
		goto d
	}
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
u:
	m.StepsLeft = b - 1
	Fn4668(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	t = U
	goto v
}
func Fn15093(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, o, I, J, K, d, p, L, N, O, u, P, v, Q, w int32
	var x, j, R, S, e, f, q, T, U, V, y, W, z, X, A, B int32
	var k, Y, Z, g, h, r, aa, ab, ac, C, ad, D, ae, E, F, l int32
	var af, ag, i, ah, ai, aj, ak, al, am, G, an, s, ao, ap, aq, n int32
	var t, ar, as, at, au, av int32
	_ = al
	H = m.G0
	c = H - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	J = Fn710(m, I, 8617408, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L&4 != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + (Q|p)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto d
	}
	j = x + v
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p == R {
		goto m
	}
n:
	w = j + 12
	goto l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	G = 24
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o-12))) = an
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	n = ap
	t = aq
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn718(m, o, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	ak = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	al = Fn507(m, ak, 8767276, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T&4 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = z + (X|q)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto e
	}
	k = B + z
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if q == Y {
		goto u
	}
v:
	A = k + 12
	goto t
f:
	goto r
d:
	e = 0
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(N) <= uint32(p) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = O + 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if P != 0 {
		e = u
		goto f
	}
	goto d
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S == 0 {
		e = j
		goto f
	}
	goto n
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aa&4 != 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = D + (ae|r)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto g
	}
	l = F + D
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == af {
		goto z
	}
A:
	E = l + 12
	goto y
h:
	goto w
e:
	g = 0
	goto h
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(U) <= uint32(q) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = V + 16
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if W != 0 {
		g = y
		goto h
	}
	goto e
u:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Z == 0 {
		g = k
		goto h
	}
	goto v
B:
	if base.B2i32(e == 0)|base.B2i32(g == 0)|base.B2i32(i == 0) != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah != 4 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 7 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 7 {
		goto o
	}
	goto b
i:
	goto B
g:
	i = 0
	goto i
x:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ab) <= uint32(r) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = ac + 32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ad != 0 {
		i = C
		goto i
	}
	goto g
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ag == 0 {
		i = l
		goto i
	}
	goto A
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ar != 0 {
		goto C
	}
j:
	n = n + (ao<<1&8 ^ G)
	t = t - 1
	goto p
C:
	as = *(*int32)(unsafe.Add(a, uint32(o-G)))
	m.StepsLeft = b - 1
	Fn15065(m, as, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn15116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, f, t, i, u, c, v, w, x, j, k, d, e, y int32
	var g, z, A, B, l, n, o, C, D, p, E, q, F int32
	var G int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = h - 12
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = h - 16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = Fn4513(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4519(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 0
	d = k
	e = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= e {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	l = B + d
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	n = d + (x + j<<4)
	o = 8
	C = *(*int32)(unsafe.Add(a, uint32(l+o)))
	*(*int32)(unsafe.Add(a, uint32(n+o))) = C
	*(*int64)(unsafe.Add(a, uint32(n))) = G
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if E != 0 {
		goto f
	}
g:
	d = d + 16
	e = e + 1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = e + j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + (A - z)
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	goto g
}
func Fn15241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, c, q, r, C, g, D, E, s, F, G, t, u, v, w int32
	var H, d, x, I, J, K, L, e, N, O, h, y, P, Q, i, z int32
	var j, k, l, f, A, n, o, R, S, T, U int32
	p = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(q) {
		goto f
	}
	if q == 0 {
		goto b
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	F = Fn697(m, g, c+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	t = 9
	u = g
	v = s
h:
	w = 0
	m.StepsLeft = b - 1
	Fn673(m, t, v, w, w, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = d - 24
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I == 0 {
		goto i
	}
	e = d - 80
	N = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(N)
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	h = d - 88
	y = 0
	m.StepsLeft = b - 1
	P = Fn15237(m, h, y, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15238(m, h, l1, T, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
f:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, 0, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		t = r
		u = 0
		v = p
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if base.B2i32(i == 0)|base.B2i32(i != z) != 0 {
		n = i
		o = z
		goto d
	}
	j = e + 1
	k = 8889517
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		n = f
		o = l
		goto d
	}
	A = 1
	if f == l {
		j = j + A
		k = k + A
		goto k
	}
	n = f
	o = l
d:
	if n-o != 0 {
		goto l
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn15286(m, R, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15258(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, x, d, o, y, z, A, B, c, C, D, p, E, q int32
	var F, G, H, I, J, K, L, N, r, O, P, f, Q, R, S, T int32
	var U, h, s, i, j, k, g, t, l, n, V, W, u, X, Y int32
	v = m.G0
	e = v - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = d - 24
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		goto g
	}
	c = d - 88
	m.StepsLeft = b - 1
	C = Fn15229(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if E == 0 {
		goto c
	}
	f = d - 80
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = *(*int32)(unsafe.Add(a, uint32(p)+40))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	u = d - 74
	X = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	Y = X & 65534
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K != 0 {
		goto i
	}
j:
	r = d - 74
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	P = O & 65534
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	m.StepsLeft = b - 1
	L = Fn15257(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	goto j
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if base.B2i32(h == 0)|base.B2i32(h != s) != 0 {
		l = h
		n = s
		goto d
	}
	i = f + 1
	j = 8889517
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto d
	}
	t = 1
	if g == k {
		i = i + t
		j = j + t
		goto k
	}
	l = g
	n = k
d:
	if l-n != 0 {
		goto l
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn15286(m, V, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, g, j, d, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, A, B, C, D, e int32
	_, _, _, _ = o, r, y, C
	i = m.G0
	c = i - 192
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	f = 420
f:
	g = 20480
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d < 0 {
		goto g
	}
	if 2 < uint32(d) {
		goto h
	}
	if base.B2i32(l1&g != g) == 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a - 1
	Fn15322(m, 28, 8754561, c+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 8596551, 67108864, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto b
	}
	e = -1
c:
	m.G0 = c + 192
	m.StepsLeft = a
	return e
e:
	f = l2
	goto f
h:
	if l2 != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	A = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = A | 1
	m.StepsLeft = a - 1
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 2, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
g:
	l = *(*int32)(unsafe.Add(b, _consts[140]))
	if l == 27 {
		goto b
	}
	e = d
	goto c
i:
	n = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	x = *(*int32)(unsafe.Add(b, _consts[142]))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, i, aE, l, aF, aG, aH, e, G, n, s, aI, H, I, t, aJ int32
	var J, K, u, aK, L, v, aL, N, O, w, aM, P, Q, x, aN, R int32
	var y, aO, S, T, U, z, aP, V, f, g, aQ, aR, j, aS, A, o int32
	var W, B, X, d, C, Y, Z, aa, ab, ac, ad, ae, af, ag, aT, ah int32
	var aU, aV, D, h, aW, aX, p, E, ai, aj, ak, aY, al, q, am, aZ int32
	var a0, an, ao, ap, a1, aq, F, ar int32
	var k, r, as, at, au, av, aw, ax, ay, az, aA, aB, c, aC int64
	aD = m.G0
	i = aD - 16
	m.G0 = i
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 246 <= uint32((aE-58)&255) {
		goto h
	}
	m.StepsLeft = b - 1
	aV = Fn17670(m, l0)
	a = m.M
	b = m.StepsLeft
	D = aV & 1073741823
	h = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))))
	if D != aW {
		goto e
	}
	if D == 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))))
	p = l0
	E = aX + 12138064
	ai = D + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj != 0 {
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[145]))))
	an = 0
	ao = a0
l:
	if an != ao {
		goto e
	}
f:
	if 4294967293 < uint32(h|-8) {
		goto m
	}
	ap = 0
n:
	if ap != 0 {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))))
	F = a1
g:
	m.G0 = i + 16
	m.StepsLeft = b
	return F & 255
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 45 {
		goto o
	}
	switch l - 43 {
	case 0:
		goto p
	default:
		A = l0
		o = l
		as = k
	case 5:
		goto q
	}
r:
	if uint32((o-58)&255) < 246 {
		goto c
	}
	if o&255 == 48 {
		goto s
	}
	d = A
	C = o
t:
	if 10 <= uint32((C-48)&255) {
		c = k
		goto a
	}
	at = base.I64_extend_i32_u(C) & 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((Y-48)&255) {
		c = at
		goto a
	}
	au = at*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((Z-48)&255) {
		c = au
		goto a
	}
	av = au*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 9 < uint32((aa-48)&255) {
		c = av
		goto a
	}
	aw = av*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 9 < uint32((ab-48)&255) {
		c = aw
		goto a
	}
	ax = aw*10 + base.I64_extend_i32_u(ab)&15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 < uint32((ac-48)&255) {
		c = ax
		goto a
	}
	ay = ax*10 + base.I64_extend_i32_u(ac)&15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 < uint32((ad-48)&255) {
		c = ay
		goto a
	}
	az = ay*10 + base.I64_extend_i32_u(ad)&15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 < uint32((ae-48)&255) {
		c = az
		goto a
	}
	aA = az*10 + base.I64_extend_i32_u(ae)&15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 9 < uint32((af-48)&255) {
		c = aA
		goto a
	}
	aB = aA*10 + base.I64_extend_i32_u(af)&15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 < uint32((ag-48)&255) {
		c = aB
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if uint32((aT-48)&255) < 10 {
		goto c
	}
	c = aB*10 + base.I64_extend_i32_u(ag)&15
a:
	if 2147483647 < c+as {
		goto c
	}
	if l == 45 {
		goto u
	}
	aC = c
v:
	ah = base.I32_wrap_i64(aC)
w:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ah
c:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = base.B2i32(aU != 0)
	goto g
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = j
	o = aS
	as = r
	goto r
o:
	j = l0 + 1
	r = -1
	goto d
p:
	j = l0 + 1
	r = k
	goto d
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aF|32 != 120 {
		j = l0
		r = k
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[147]))))
	if aH&8 == 0 {
		j = l0
		r = k
		goto d
	}
	e = l0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = e + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if n == 48 {
		e = G
		goto x
	}
	s = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))))
	if aI&8 == s {
		f = s
		g = s
		goto b
	}
	H = 1
	I = (int32(uint32(base.I32_extend8_s(n<<(uint(H)%32)))>>7)&9 + n) & 15
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[147]))))
	if aJ&8 == 0 {
		f = I
		g = H
		goto b
	}
	J = 4
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15 | I<<(uint(J)%32)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[147]))))
	if aK&8 == 0 {
		goto y
	}
	L = (int32(uint32(base.I32_extend8_s(u<<1))>>7)&9+u)&15 | K<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[147]))))
	if aL&8 == 0 {
		f = L
		g = 3
		goto b
	}
	N = 4
	O = (int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15 | L<<(uint(N)%32)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	if aM&8 == 0 {
		f = O
		g = N
		goto b
	}
	P = 7
	Q = (int32(uint32(base.I32_extend8_s(w<<1))>>(uint(P)%32))&9+w)&15 | O<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[147]))))
	if aN&8 == 0 {
		goto z
	}
	R = (int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15 | Q<<4
	ar = 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+ar))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[147]))))
	if aO&ar == 0 {
		f = R
		g = 6
		goto b
	}
	S = 7
	T = 9
	U = (int32(uint32(base.I32_extend8_s(y<<1))>>(uint(S)%32))&T+y)&15 | R<<4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+T))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[147]))))
	if aP&8 == 0 {
		f = U
		g = S
		goto b
	}
	V = U << 4
	if V < 0 {
		goto c
	}
	f = V | (int32(uint32(base.I32_extend8_s(z<<1))>>7)&9+z)&15
	g = 8
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+G+1))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[147]))))
	if aR&8 == 0 {
		ah = f
		goto w
	}
	goto c
y:
	f = K
	g = 2
	goto b
z:
	f = Q
	g = 5
	goto b
s:
	W = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if X == 48 {
		W = B
		goto A
	}
	d = B
	C = X
	goto t
u:
	aC = 0 - c
	goto v
B:
	F = l2
	goto g
e:
	aq = h + 1
	if aq != 8 {
		h = aq
		goto i
	}
	goto B
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[145]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[145]))))
	if ak != al {
		an = ak
		ao = al
		goto l
	}
	q = 1
	am = ai - q
	if uint32(q) < uint32(am) {
		p = p + q
		E = E + q
		ai = am
		goto j
	}
	goto f
m:
	ap = l1
	goto n
}
func Fn15459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, e, f, g, n, o, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _ = r, y, A
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	switch i {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn15388(m, q, 8629379, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	if base.B2i32(l1 == 12117600)|base.B2i32(l2 != 2) == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn15453(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == e {
		goto h
	}
	m.StepsLeft = b - 1
	Fn15451(m, l0, g, f, 16, 10044)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
g:
	d = 0
	m.StepsLeft = b - 1
	Fn15451(m, l0, 8986334, d, 16, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15343(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn15451(m, l0, g, f, 1, -1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn15343(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	if u != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
i:
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 13453036
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = z - w
	A = 13453072
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = B - 1
	goto j
}
func Fn15558(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, q, r, h, e, i, j, k, l, s, t, u, n int32
	var v, f, w, x, y, z, A, B, C, D, E, F int32
	var d int64
	_, _ = A, C
	o = m.G0
	c = o - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= g {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	goto c
a:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if i == 0 {
		goto h
	}
	k = i
i:
	if uint32(e) <= 76 {
		goto j
	}
	l = 0
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[154]))))
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	u = Fn17571(m, s+12189400, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	if h != 0 {
		goto l
	}
	n = 8986334
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8650629
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 44229
	m.StepsLeft = b - 1
	Fn15322(m, 4106, 8513139, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	j = 30233424
	*(*int32)(unsafe.Add(a, _consts[153])) = j
	k = j
	goto i
j:
	l = e
	goto k
l:
	n = h
	goto m
d:
	w = *(*int32)(unsafe.Add(a, _consts[148]))
	if w != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
n:
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 13453036
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = B - y
	C = 13453072
	D = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = D - 1
	goto o
}
func Fn15607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var r, B, C, s, D, t, E, u int64
	var v, j, F, d, w, x, k, e, y, l, z, n, o, f, g, p int32
	var h, q, i, c, A int32
	r = l3 + base.I64_extend_i32_s(l2)
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if r <= B {
		goto c
	}
	A = 522
d:
	m.StepsLeft = b
	return A
c:
	if base.B2i32(l3 == 0) == 0 {
		goto e
	}
f:
	v = l0 + 12
	s = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == 0 {
		goto h
	}
	D = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	t = s + D
	if t <= l3 {
		v = j
		s = t
		goto g
	}
	d = j
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = base.I64_rem_s(l3, base.I64_extend_i32_s(w))
	x = base.I32_wrap_i64(E)
	k = w - x
	if l2 < k {
		goto i
	}
	e = k
j:
	if e != 0 {
		goto k
	}
l:
	y = 0
	l = l2 - k
	if l < y {
		c = d
		goto a
	}
	z = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(l == z)|base.B2i32(n == z) != 0 {
		c = n
		goto a
	}
	o = l1 + e
	f = l
	g = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < p {
		goto n
	}
	h = p
o:
	if h != 0 {
		goto p
	}
q:
	q = f - p
	if q < 0 {
		c = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		c = i
		goto a
	}
	if i != 0 {
		o = o + h
		f = q
		g = i
		goto m
	}
	c = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		goto r
	}
	u = 0
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	A = y
	goto d
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = F
	goto b
e:
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if C == l3 {
		goto t
	}
	goto f
h:
	d = 0
	goto b
i:
	e = l2
	goto j
k:
	base.MemoryCopy(m, l1, d+x+4, e)
	goto l
n:
	h = f
	goto o
p:
	base.MemoryCopy(m, o, g+4, h)
	goto q
r:
	u = r
	goto s
}
func Fn15628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, g, t, d, u, h, e, v, w, x, i, y, z, j int32
	var k, A, B, l, n, C, o, D, E, F, p, q, G, H, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn15630(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d != 0 {
		r = d
		goto d
	}
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto f
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D == 0 {
		goto h
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = H
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	e = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = x + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	j = v + w&(y<<8|z)
	k = c + 12
	m.StepsLeft = b - 1
	Fn15631(m, l0, l0, j, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B == 0 {
		goto j
	}
k:
	o = e + 2
	if h<<1 != o {
		e = o
		goto i
	}
	goto g
j:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 16711935
	m.StepsLeft = b - 1
	Fn15629(m, g, base.I32_rotr(l&n, int32(8))|base.I32_rotr(l, int32(24))&n, 5, f, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	p = *(*int32)(unsafe.Add(a, uint32(E+F)+8))
	q = 16711935
	m.StepsLeft = b - 1
	Fn15629(m, g, base.I32_rotr(p&q, int32(8))|base.I32_rotr(p, int32(24))&q, 5, f, c+12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15648(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, d int32
	var C int64
	_, _ = w, y
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn15347(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b - 1
	c = Fn15348(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = c
e:
	m.StepsLeft = b
	return d
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(e) <= uint32(l1) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(l1) {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(g) {
		goto b
	}
	C = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	if uint64(C) < uint64(l2) {
		goto b
	}
	m.StepsLeft = b
	return l1
f:
	if 129 <= uint64(l2) {
		goto b
	}
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(k) <= uint32(l1) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(l1) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if !(uint32(l1) < uint32(o)) {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		*(*int32)(unsafe.Add(a, uint32(l1))) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
		m.StepsLeft = b
		return 0
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if q != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 13453036
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = x - u
	y = 13453072
	z = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = z - 1
	goto k
}
func Fn15704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, c, Q, f, k, u, R, l, S, v, w, x, y, z, A int32
	var B, n, C, g, D, T, U, V, i, o, p, q, r, E, F, G int32
	var s, H, j, W, X, Y, Z, aa, ab, ac, h int32
	var I, t, J, K, L, N, O, ad, e int64
	P = m.G0
	d = P - 16
	m.G0 = d
	c = l1 + 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	f = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= 11 {
		goto h
	}
	if f&1 == 0 {
		goto d
	}
	g = int32(uint32(f-12) >> 1)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l0 < g+D {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i < g {
		goto j
	}
	o = g
k:
	p = 0
	if o == p {
		j = p
		goto e
	}
	q = l1 + D
	r = V
	E = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F == G {
		goto m
	}
	j = F - G
e:
	if 0 < j {
		goto d
	}
	if j < 0 {
		goto b
	}
	if g == i {
		goto n
	}
	if g <= i {
		goto b
	}
d:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	h = ab
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	h = ac
	goto c
h:
	if 0 <= f {
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	u = k & 255
	if 0 <= k {
		goto o
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= l {
		goto p
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	I = base.I64_extend_i32_u(v) & 255
	if 0 <= v {
		e = I
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = 255
	J = base.I64_extend_i32_u(w)&t ^ (base.I64_extend_i32_u(k)&t<<14 ^ base.I64_extend_i32_u(l)&t<<7 ^ I<<21) ^ 270548992
	if 0 <= w {
		e = J
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	K = base.I64_extend_i32_u(x)&255 ^ J<<7 ^ 16384
	if 0 <= x {
		e = K
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	L = base.I64_extend_i32_u(y)&255 ^ K<<7 ^ 16384
	if 0 <= y {
		e = L
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	N = base.I64_extend_i32_u(z)&255 ^ L<<7 ^ 16384
	if 0 <= z {
		e = N
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	O = base.I64_extend_i32_u(A)&255 ^ N<<7 ^ 16384
	if 0 <= A {
		e = O
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = ad | O<<8 ^ 32768
a:
	if 4294967296 <= uint64(e) {
		goto q
	}
	B = base.I32_wrap_i64(e)
r:
	n = B
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 11 < C {
		f = C
		goto g
	}
	goto b
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = R&127<<7 | u
	goto f
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = l&255 | (u<<7&16256 | S&127<<14)
	goto f
q:
	B = -1
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 94083
	*(*int32)(unsafe.Add(a, uint32(d))) = 8555764
	m.StepsLeft = b - 1
	Fn15322(m, 11, 8774127, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		U = 11
		*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(U)
		h = 0
		goto c
	}
s:
	m.StepsLeft = b
	return 0
j:
	o = i
	goto k
m:
	s = 1
	H = E - s
	if H != 0 {
		q = q + s
		r = r + s
		E = H
		goto l
	}
	j = p
	goto e
n:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if !(2 <= uint32(W)) {
		Z = 1
		*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(Z)
		aa = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
		h = aa
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn15676(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto s
	}
	h = X
	goto c
}
func Fn15717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, j, k, l, n, d, e, c, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E int32
	var h int64
	_, _ = z, B
	f = 0
	if l2 == f {
		e = f
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn17670(m, l2)
	a = m.M
	b = m.StepsLeft
	g = i + 1
	h = base.I64_extend_i32_u(g)
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn15333(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
g:
	if d == 0 {
		e = f
		goto c
	}
	if g != 0 {
		goto h
	}
i:
	e = d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	j = Fn15347(m, l1, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, d, l2, g)
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = b
	return
j:
	if l1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if uint32(o) <= uint32(c) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	if uint32(p) <= uint32(c) {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if uint32(c) < uint32(r) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+344)) = c
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	if v != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+536))
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15327(m, l1, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+352)) = c
	goto b
m:
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 13453036
	A = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = A - x
	B = 13453072
	C = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = C - 1
	goto n
}
func Fn15838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, f, p, b, q, r, s, h, t, i, e, u, j, k, g int32
	var v, l, w, x, y, z, A int32
	var d int64
	n = l1
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn15347(m, p, 52)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
c:
	if l3 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn15328(m, z, l3)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	r = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if l3 != 0 {
		goto g
	}
	i = 0
	e = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == 0 {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i | u&4194824
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if j < e {
		g = e
		goto d
	}
	k = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	g = k
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if g <= l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = c - 1
	Fn15384(m, l0, 8906771, f)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = s & 4194824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	i = h
	e = t + 1
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn15328(m, x, l2)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, i, l, j, v, c, w, n, k, x, e, f, g, o, p int32
	var y, q, r, s, z, h, t, A, B int32
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = l1 + u*48 - 40
	l = 1
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == l {
		goto d
	}
	if j != 0 {
		goto c
	}
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = h
	t = 2
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+13)))
	B = A | t
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(B)
b:
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn15347(m, v, base.I64_extend_i32_u(d)+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(n)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[147]))))
	if n <= x {
		h = c
		goto a
	}
	if k == 91 {
		goto j
	}
	e = k
k:
	f = 1
	g = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if e == o {
		goto m
	}
	q = f
	r = o
n:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(r)
	s = 1
	f = q + s
	g = g + s
	goto l
d:
	if j == 0 {
		t = l
		goto e
	}
	goto c
f:
	m.StepsLeft = b
	return
g:
	h = 0
	goto a
h:
	base.MemoryCopy(m, c, j, d)
	goto i
j:
	e = 93
	goto k
o:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	h = c
	goto a
m:
	p = f + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	if y != e {
		goto o
	}
	q = p
	r = e
	goto n
}
func Fn15896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, l, n, o, p, d, h, e, j, q, r, s, t, k int32
	var f, u, v, w, x int32
	i = l1
	c = l6
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = p + g*20
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(h)
	e = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto f
	}
	k = e
g:
	f = s + k*20
	if c < 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn15489(m, l0, f, l5, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	n = Fn15499(m, l0, i, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto d
	}
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
e:
	if c == -12 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15503(m, j, c, l5)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = t - 1
	goto g
j:
	if c == -3 {
		goto k
	}
	if l5 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l5
	if c != -12 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = x + 1
	goto a
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if u == 0 {
		goto j
	}
	goto i
k:
	w = 253
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l5
	m.StepsLeft = b
	return e
}
func Fn15911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, g, r, s, e, i, c, t, j, k, u, v int32
	var w, x, y, z, A, B, l, C, D, f int32
	var n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if p <= h {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n&-69 | 64
	g = 0
	m.StepsLeft = b - 1
	Fn15941(m, l0, l1, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		f = g
		goto b
	}
	e = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if i != 0 {
		e = i
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn15347(m, d, 80)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto b
	}
	j = c + 4
	k = 0
	base.MemoryFill(m, j, k, int32(76))
	u = 200
	*(*uint16)(unsafe.Add(a, uint32(c)+38)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn16101(m, l0, v, c+34, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16102(m, l0, c, e, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if z != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D - 1
	f = c
b:
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8545310, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if A == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	Fn15324(m, d, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	if l != 0 {
		f = 0
		goto b
	}
	goto c
	goto c
}
func Fn16005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, i, f, j, k, l, g, d, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, h, G int32
	_, _ = y, A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn15984(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if j != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+104))
	F = *(*int32)(unsafe.Add(a, uint32(e)+108))
	h = E + F*20
	*(*int32)(unsafe.Add(a, uint32(h-4))) = c
	G = 247
	*(*uint8)(unsafe.Add(a, uint32(h-19))) = uint8(G)
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if !(uint32(c) < uint32(q)) {
		r = *(*int32)(unsafe.Add(a, uint32(d)+344))
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
		m.StepsLeft = b
		return
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	if u != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn15327(m, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 13453036
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = z - w
	A = 13453072
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = B - 1
	goto h
}
func Fn16038(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var z, r, A, d, s, h, t, B, i, b, u, e, f, j, k, C int32
	var g, v, D, w, l, n, o, p, q, E, F, x, y int32
	var G, H int64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if z == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if r <= 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			d = A + 4
			s = r + 1
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				h = *(*int32)(unsafe.Add(a, uint32(d)))
				if h != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(h)+4))
					B = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
					i = 1
					b = *(*int32)(unsafe.Add(a, uint32(t)))
					u = 0
					G = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
					H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					e = base.I32_wrap_i64(G | H&56)
					f = e & 7
					if f == i {
						j = 0
						l = j
						n = j
						o = i
						p = u
						q = j
					} else {
						k = 0
						C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
						if C != 0 {
							l = k
							n = k
							o = i
							p = u
							q = k
						} else {
							if e&8 != 0 {
								g = 3
							} else {
								g = 2
							}
							if e&16 != 0 {
								v = 12
							} else {
								v = g << 2
							}
							D = base.B2i32(2 < uint32(f))
							if 2 < uint32(f) {
								w = g
							} else {
								w = 0
							}
							l = g
							n = v | w
							o = 0
							p = D
							q = base.B2i32(f == 4)
						}
					}
					*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
					*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(l)
					*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(q)
					*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(o)
					E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
					F = base.B2i32(e&32 == 0) | E&254
					*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(F)
				} else {
				}
				x = 1
				y = s - x
				if uint32(x) < uint32(y) {
					d = d + 16
					s = y
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn16064(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, j, b, k, l, n, o, h, p, q, r, s, t, u, d, v int32
	var w, x, f int32
	var i, e int64
	_, _ = l, q
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10058
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k)
	if l1 == g {
		f = g
		goto b
	}
	m.StepsLeft = c - 1
	l = Fn15485(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if o != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(h) {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn15328(m, s, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	d = Fn15347(m, u, 52)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(w)
	x = 122
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	f = d
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	f = l1
	goto b
d:
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(p)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10084
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.StepsLeft = c - 1
	q = Fn15485(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(h)
	goto e
f:
	f = 0
	goto b
}
func Fn16083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, h, o, g, p, i, q, r, f, s, t, u, v, w int32
	var j, k, x, y, z, A, B, C, D, l, E, F, e int32
	n = m.G0
	c = n - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h == 176 {
		goto d
	}
	g = h
e:
	if g != 177 {
		goto f
	}
	i = d
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&16 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == f {
		goto i
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8756104, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = k
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	g = o
	goto e
f:
	if g != 139 {
		f = 1
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = p
	goto g
c:
	if f == 1 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if z&16 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8729978, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
l:
	e = 1
	goto a
i:
	e = 0
	goto a
b:
	m.StepsLeft = b
	return 0
j:
	e = 0
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8756104, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = l
	goto a
}
func Fn16111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, g, n, f, o, p, b, q, r, s, h, i, t, j, u, k int32
	var v, d int32
	var e int64
	l = m.G0
	g = l - 16
	m.G0 = g
	if l2 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	n = Fn17670(m, l2)
	a = m.M
	c = m.StepsLeft
	f = n & 1073741823
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn15347(m, p, base.I64_extend_i32_u(f+53))
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	r = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(r)
	s = 114
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	h = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if f != 0 {
		goto g
	}
h:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8704
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if j < k {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = c - 1
	Fn15384(m, l0, 8906771, g)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = b
a:
	m.G0 = g + 16
	m.StepsLeft = c
	return d
c:
	d = l1
	goto a
d:
	d = l1
	goto a
e:
	d = l1
	goto a
b:
	m.StepsLeft = c
	return 0
f:
	d = l1
	goto a
g:
	base.MemoryCopy(m, h, l2, f)
	goto h
}
func Fn16275(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, n, p, q, j, r, s, e, t, k, f, u, v, w, x, y int32
	var z, o, g, A, l, h, B, d, i, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n != 168 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if v != w {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if x&3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y != z {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+300))
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 == A {
		d = g
		i = o + 300
		goto b
	}
	l = g
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != l1 {
		l = h
		goto d
	}
	if b == 0 {
		goto a
	}
	d = h
	i = l + 12
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = d
a:
	m.StepsLeft = c
	return 0
c:
	if n != 78 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if p != q {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+116))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != s {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+300))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == t {
		d = e
		i = j + 300
		goto b
	}
	k = e
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != l1 {
		k = f
		goto e
	}
	if b == 0 {
		goto a
	}
	d = f
	i = k + 12
	goto b
}
func Fn16330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, e, g, c, d, y, z, A, l, n, o, i, j, p, q, r int32
	var s, k, f, t, B, C, u, v, D, w, h int32
	x = m.G0
	e = x - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	g = l0
	c = l1
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[155]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n == 48 {
		goto c
	}
	o = n - 49
	i = g
	j = o
	p = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((q-58)&255) < 246 {
		h = d
		goto a
	}
	r = 1
	s = p*10 + q - 48
	if j&255 != 0 {
		i = i + r
		j = j - r
		p = s
		goto d
	}
	k = g + o&255 + 1
	f = s
e:
	if base.B2i32(f < base.I32_extend8_s(y-48))|base.B2i32(A < f) != 0 {
		h = d
		goto a
	}
	if l == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != C {
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + v
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	w = 1
	g = k + w
	c = c + v
	d = d + w
	goto b
g:
	m.StepsLeft = b
	return h
a:
	goto g
c:
	k = g
	f = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 4
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	h = d + 1
	goto a
}
func Fn16336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, j, e, r, k, s, t, u, v, w, l, x, y int32
	var z, n, A, f, B, C, D int32
	var g, d, E, h, F, i int64
	o = m.G0
	b = o - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	p = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(p)
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(q)
	if l1 <= 0 {
		i = g
		goto c
	}
	j = l1
	e = l2
	d = g
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = r + base.I32_wrap_i64(d)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if s&223 == 91 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(E) <= uint64(d) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d + 1
	u = 44
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
a:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	Fn16337(m, b, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = j - 1
	if l != 0 {
		j = l
		e = e + 4
		d = h
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(h) < uint64(F) {
		i = h
		goto c
	}
	m.StepsLeft = c - 1
	Fn15819(m, b, 93)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
f:
	n = 0
	m.StepsLeft = c - 1
	Fn15823(m, b, n, n)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 74
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(B)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	D = C | 2048
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(D)
	m.G0 = b + 128
	m.StepsLeft = c
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 93
	*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(i)))) = uint8(z)
	goto f
e:
	m.StepsLeft = c - 1
	Fn15819(m, b, 44)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
}
func Fn16356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, C, D, E, F, c, k, l, n, s, t, e, u, o, h int32
	var f, v, i, d, g, j, w, x, y, G, H int32
	var p, z, A, B int64
	q = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(b, uint32(r)+16)))
	if q <= C {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)+8))
	c = F
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	D = Fn15468(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = D
		goto d
	}
	m.StepsLeft = a
	return
e:
	p = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if uint64(p) < 2 {
		goto b
	}
	k = 1
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	n = l + k
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if s == 44 {
		x = k
		A = 1
		goto g
	}
	t = 0
	e = k
	u = t
	o = t
	h = s
	f = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 92 {
		goto i
	}
	i = e + 1
	d = u
	g = f
a:
	j = i + 1
	z = base.I64_extend_i32_u(j)
	if uint64(p) <= uint64(z) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j+l))))
	if g|(d|base.B2i32(w != 44)) != 0 {
		e = j
		u = d
		o = d
		h = w
		f = g
		goto h
	}
	x = j
	A = z
g:
	B = p - A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = B
	y = base.I32_wrap_i64(B) - 1
	if y != 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(l+G))) = uint8(H)
	goto f
b:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 1
	m.StepsLeft = a
	return
l:
	if o != 0 {
		i = e
		d = 1
		g = f
		goto a
	}
	v = h & 223
	i = e
	d = 0
	g = f + base.B2i32(v == 91) - base.B2i32(v == 93)
	goto a
i:
	if h != 34 {
		goto l
	}
	i = e
	d = (o ^ -1) & 1
	g = f
	goto a
j:
	base.MemoryCopy(m, n, x+n, y)
	goto k
}
func Fn16372(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, c, p, h, i, d, q, j, r, s, t, f, k, l int32
	var u, v, w, x, y, z, g, A, B, C, D, E, F, G, H, I int32
	var J int32
	_, _ = E, G
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(n) <= uint32(o) {
		goto b
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+48))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if p != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q - j
	r = *(*int32)(unsafe.Add(a, uint32(d)+56))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f = r + s&(t-j)<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = k + 16
	if c != k {
		f = l
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v - 1
	m.StepsLeft = b - 1
	Fn16375(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(y) < uint32(x) {
		goto d
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	if A != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13453036
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = F - C
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = H - 1
	goto g
}
func Fn16569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, f, s, t, d, u, g, v, w, x, y int32
	var h, e, z, i, A, j, B, k, C, l, D, E int32
	_, _ = v, D
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn710(m, p, 8937242, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f-t)))
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if x == 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 4096 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&4096 != 0 {
		goto f
	}
	j = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn528(m, u, g, 8454005, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y&61440 != 0 {
		goto h
	}
	h = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
h:
	h = 3
	goto i
j:
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	l = 0
	m.StepsLeft = b - 1
	D = Fn528(m, C, l, 8742415, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&8192 != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
e:
	if e == 8192 {
		goto k
	}
	if e != 9021976 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z&61440 != 0 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
n:
	i = 3
	goto o
f:
	j = 3
	goto g
l:
	k = 3
	goto m
}
func Fn16754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, g, i, t, u, j, v, c, w, k, l, h, n, o int32
	var x, f, d, e, y, p, z, A, B int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if g == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&12582912 == 4194304 {
		goto a
	}
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	n = h - 1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		h = n
		goto f
	}
	f = o
h:
	if f == 0 {
		goto a
	}
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(z)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4475(m, j, 8454132, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if t == u {
		goto c
	}
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
g:
	f = 0
	goto h
i:
	base.MemoryCopy(m, p, f+1, d)
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn16892(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, i, j, v, w, k, x, c, y, l, n, z, A, g int32
	var B, C, D, E, h, d, o, F, e, f, G, p, q, r, H, I int32
	var J, K, L, N, O int32
	_ = L
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if i == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&16 != 0 {
		goto i
	}
	if n&512 != 0 {
		h = 0
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+32))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	h = D + (E-32)&-16
b:
	d = h
j:
	if d == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto c
	}
	if o == 10 {
		goto k
	}
	e = d
l:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if p&65280 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&15 != 8 {
		goto m
	}
	r = 0
n:
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4656(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	L = Fn3206(m, l1, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8461454, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 0 {
		goto p
	}
q:
	k = 0
	m.StepsLeft = b - 1
	Fn4475(m, k, 8454132, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[157]))
	if v == w {
		goto e
	}
	goto q
h:
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8461454, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)+36))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	g = z + A<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 12 {
		h = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = C
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = F + 8
	goto l
m:
	r = q & 128
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto d
}
func Fn17081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, g, d, r, h, s, t, u, v, w, i, e, x, j, y, z int32
	var A, k, B, l, n, o, f, C, D, p, c int32
	q = m.G0
	g = 16
	d = q - g
	m.G0 = d
	if l5 != g {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if r&1 == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	Fn4475(m, h, 8585420, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	t = *(*int32)(unsafe.Add(b, _consts[158]))
	if t == 2 {
		goto h
	}
	if l5 == 8 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
	if v&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn17024(m, 8436248)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn17026(m, 2, 8635587)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = -1
	goto a
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if i == 0 {
		goto c
	}
	e = l1 + 16
	m.StepsLeft = a - 1
	x = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	if x != i {
		goto c
	}
	j = 0
	m.StepsLeft = a - 1
	y = Fn4726(m, l1, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn17665(m, e, 8945685)
	b = m.M
	a = m.StepsLeft
	k = A + e
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B != 0 {
		goto i
	}
	l = 0
j:
	if l == 0 {
		goto k
	}
c:
	n = -1
	o = 2
	switch l5 - 1 {
	case 0, 3:
		f = o
		goto f
	case 1, 2:
		goto l
	default:
	}
	if l5 == 16 {
		f = o
		goto f
	}
l:
	f = 1
f:
	if l5 == 8 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn17415(m, 0, f, 8934779, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = n
	goto a
k:
	if l1 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if D != 0 {
		goto g
	}
	p = -1
m:
	c = p
	goto a
i:
	l = k
	goto j
g:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	p = 0
	goto m
}
func Fn17082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, d, o, j, p, q, r, s, t, g, e, h, u, v, f int32
	var w, k, x, y, l, z, A, B, c int32
	_ = A
	n = m.G0
	i = 16
	d = n - i
	m.G0 = d
	if l5 != i {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if o&1 == 0 {
		goto c
	}
	j = 0
	m.StepsLeft = a - 1
	Fn4475(m, j, 8585420, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	q = *(*int32)(unsafe.Add(b, _consts[158]))
	if q == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
	if s&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17024(m, 8436248)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn17026(m, 2, 8635587)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = -1
	goto a
d:
	if l5 == 16 {
		goto g
	}
	g = 1
h:
	e = -128
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[161])))
	if h != 0 {
		goto k
	}
l:
	e = e + 4
	goto i
g:
	g = 2
	goto h
m:
	w = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	if f|base.B2i32(w != 1) == 0 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if y|base.B2i32(f != 12168472) == 0 {
		goto o
	}
	A = 13454364
	B = *(*int32)(unsafe.Add(b, _consts[164]))
	*(*int32)(unsafe.Add(b, _consts[165])) = B
	*(*int32)(unsafe.Add(b, _consts[164])) = f
	c = 0
	goto a
e:
	goto m
j:
	f = 0
	goto e
k:
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	v = Fn17659(m, l1+16, u)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		f = h
		goto e
	}
	goto l
n:
	k = -1
	if l5 == 8 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn17415(m, 0, g, 8708084, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = k
	goto a
o:
	l = 0
	m.StepsLeft = a - 1
	Fn17415(m, l, g, 8912844, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = -1
	goto a
}
func Fn17192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, l, n, h, g, o, p, c, q, i, r, s, t, d, u int32
	var j, v, e int32
	_ = s
	k = m.G0
	f = k - 16
	m.G0 = f
	if l1 == 1 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4998(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if l1 != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(v)
	e = d
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[166])))
	e = n
	goto a
c:
	e = 0
	goto a
e:
	m.StepsLeft = b - 1
	h = Fn4506(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn4998(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l1 != 0 {
		goto i
	}
j:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	s = Fn4544(m, l2, c, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = c
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if o&64 != 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	e = g
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	base.MemoryCopy(m, i, l0, l1)
	goto j
f:
	base.MemoryCopy(m, j, l0, l1)
	goto g
}
func Fn17314(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, c, s, t, u, v, f, d, w, x, g, h, y, z, A int32
	var B, C, i, j, D, k, l, E, n, F, o, G, p, H, I, q int32
	var J int32
	e = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	u = Fn710(m, s, 8938333, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f != 0 {
		goto c
	}
	i = 0
	j = e
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if k != 0 {
		goto e
	}
	q = 0
	m.StepsLeft = b - 1
	Fn4475(m, q, 8628327, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = d - x
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(h)))
		C = *(*int32)(unsafe.Add(a, uint32(B)+32))
		i = g
		j = C
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8788935, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	m.StepsLeft = b - 1
	l = Fn5762(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn5454(m, l, j, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn13446(m, o, l1, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	n = 0
	m.StepsLeft = b - 1
	Fn17415(m, n, 2, 8628364, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	p = 0
	m.StepsLeft = b - 1
	Fn17415(m, p, 8, 8662247, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn17396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, n, o, p, d, q, r, s, h, t, i, u, e int32
	var v, j, w, x, f, y int32
	k = m.G0
	c = k - 4128
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4124
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8546494, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	if g == 8 {
		goto d
	}
	d = 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	m.StepsLeft = b - 1
	h = Fn17397(m, s, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn17322(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if g == 8 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	f = Fn1068(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
b:
	m.G0 = c + 4128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p - 8
	goto e
f:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	i = 0
	m.StepsLeft = b - 1
	Fn17415(m, i, 2, 8612829, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn17323(m, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17489(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, b, Z, p, q, r, aa, d, j, s, ab, g, ac, t, u int32
	var v, ad, ae, af, w, x int32
	var e, f, y, h, z, A, k, B, C, D, i, E, F, G, H, I int64
	var J, ag, K, L, N, ah, ai, l, O, n, P, Q, R, S, T, U int64
	var V, W, o int64
	X = 0
	e = 0
	Y = m.G0
	b = Y - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(X)
	Z = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 999999999 < uint32(p) {
		x = 28
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		o = e
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = b + 20
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if f|int64(-9223372036854775807-1) == 0 {
		goto b
	}
	if uint64(f) < 2 {
		goto c
	}
	j = 16
	s = d + j
	ab = m.G0
	g = ab - j
	m.G0 = g
	ac = m.G0
	t = ac - j
	m.G0 = t
	y = 3087900671
	h = 3671234140
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(h) {
		goto f
	}
	k = h
g:
	B = -4 - k*-1266874889709551616
	C = 4000000000
	D = base.I64_div_u_s(B, C)
	i = D
	E = B - D*C
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(i) {
		goto i
	}
	H = i
j:
	I = H + k<<32
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	J = 9223372036
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	u = 16
	m.G0 = t + u
	*(*int64)(unsafe.Add(a, uint32(s))) = I
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = J
	m.G0 = g + u
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	K = *(*int64)(unsafe.Add(a, uint32(d)+24))
	L = 0
	if K == L {
		goto k
	}
	v = base.B2i32(uint64(K) < uint64(L))
l:
	if v != 0 {
		goto b
	}
c:
	N = 0
	m.StepsLeft = c - 1
	Fn17700(m, d, 1000000000, N, f, N)
	a = m.M
	c = m.StepsLeft
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	m.G0 = d + 48
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 0
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = l - O&1
	if ad|base.B2i32(n^O != l)|base.B2i32(n < l) != 0 {
		o = -1
		goto a
	}
	P = -1
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	R = Q + base.I64_extend_i32_u(p)
	S = 0
	T = base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))) + n
	U = S - T&1
	if U < S {
		goto m
	}
	V = R
n:
	if U^T != 0 {
		goto o
	}
	W = V
p:
	o = W
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	m.StepsLeft = c - 1
	ae = Fn17504(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ae|af)&65535 != 0 {
		goto q
	}
	w = 0
r:
	x = w
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto c
f:
	z = h - 1
	A = y + 4000000000
	if uint64(A) < 4294967296 {
		y = A
		h = z
		goto e
	}
	k = z
	goto g
i:
	F = i - 1
	G = E + 4000000000
	if uint64(G) < 4294967296 {
		i = F
		E = G
		goto h
	}
	H = F
	goto j
k:
	v = base.B2i32(uint64(ag) < uint64(f))
	goto l
m:
	V = P
	goto n
o:
	W = P
	goto p
q:
	w = 58
	goto r
}
func Fn17507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, g, h, i, j, q, r, k, s, d int32
	var e, l, n, o int64
	p = m.G0
	c = p - 32
	m.G0 = c
	f = int32(uint32(l2&503316480-33554432) >> 25)
	if uint32(f) <= 9 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[140])) = 28
	d = -1
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = Fn17499(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto e
	}
	i = -1
	j = 4095
	o = *(*int64)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	q = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^i)>>24)&1, l1, q, int32(uint32(l2)>>12)&j, n&o, o, l2&j, c+4)
	b = m.M
	a = m.StepsLeft
	k = r & 65535
	if k != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = s
	goto a
g:
	if l2&67108864 != 0 {
		goto h
	}
	e = -4211012
i:
	if l2&268435456 != 0 {
		goto j
	}
	l = e
k:
	n = l
	goto b
c:
	g = int32(1) << (uint(f) % 32)
	if g&642 != 0 {
		goto g
	}
	if g&9 != 0 {
		n = -4211012
		goto b
	}
	goto d
h:
	e = -4194626
	goto i
j:
	l = e | 4194625
	goto k
e:
	*(*int32)(unsafe.Add(b, _consts[140])) = h
	d = -1
	goto a
f:
	*(*int32)(unsafe.Add(b, _consts[140])) = k
	d = i
	goto a
}
func Fn17535(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, N, h, O, i, P, Q, j, R, c, t, S, u, T, U, V int32
	var v, w, W, x, X, k, Y, d, l, Z, az, aa, y, aA, n, ab int32
	var e, z, o, aB, aC, p, A, ac, ad, aD, f, ae, af, B, C, ag int32
	var ah, ai, D, q, E, F, aj, ak, G, al, am, an, ao, ap, aq, aE int32
	var ar, as, at, au, g, H, av, I, aw, J, K, r, ax, ay, L int32
	s = 0
	if l0&3 == 0 {
		c = l0
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N == 0 {
		goto j
	}
	if N != 61 {
		goto k
	}
	l = l0
d:
	if l0 != l {
		goto l
	}
m:
	m.StepsLeft = a - 1
	aa = Fn17662(m, l0, 61)
	b = m.M
	a = m.StepsLeft
	if l0 != aa {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, _consts[140])) = 28
	ad = -1
p:
	m.StepsLeft = a
	return ad
q:
	aD = *(*int32)(unsafe.Add(b, _consts[170]))
	if aD == -1 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(b, _consts[170]))
	if f == 0 {
		g = s
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	if ae == 0 {
		g = s
		goto e
	}
	af = Z + 1
	B = ae
	C = f
	ag = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af == 0 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ah == 0 {
		goto v
	}
	ai = 1
	D = l0 + ai
	q = B
	E = af - ai
	F = ah
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(E == aj)|(base.B2i32(F != ak)|base.B2i32(ak == aj)) != 0 {
		an = q
		ao = F
		goto x
	}
	G = 1
	al = q + G
	am = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am != 0 {
		D = D + G
		q = al
		E = E - G
		F = am
		goto w
	}
	an = al
	ao = 0
x:
	ap = an
	aq = ao
y:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	ar = aq - aE
z:
	if ar == 0 {
		goto A
	}
	as = ag + 1
	at = C + 4
	au = *(*int32)(unsafe.Add(b, uint32(at)))
	if au != 0 {
		B = au
		C = at
		ag = as
		goto t
	}
	g = as
e:
	H = g << 2
	av = H + 8
	I = *(*int32)(unsafe.Add(b, _consts[171]))
	if I == f {
		goto B
	}
	m.StepsLeft = a - 1
	J = Fn17681(m, av)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto f
	}
	K = 0
	if base.B2i32(g == K)|base.B2i32(H == K) == K {
		goto C
	}
D:
	m.StepsLeft = a - 1
	Fn17682(m, I)
	b = m.M
	a = m.StepsLeft
	r = J
E:
	*(*int32)(unsafe.Add(b, _consts[171])) = r
	*(*int32)(unsafe.Add(b, _consts[170])) = r
	ax = r + g<<2
	*(*int32)(unsafe.Add(b, uint32(ax))) = l0
	ay = 0
	*(*int32)(unsafe.Add(b, uint32(ax+4))) = ay
	L = ay
g:
	m.StepsLeft = a
	return L
b:
	l = d
	goto d
a:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	S = -2139062144
	if (16843008-t|t)&S != S {
		x = c
		goto h
	}
	u = c
	T = t
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T ^ 1027423549
	V = -2139062144
	if (16843008-U|U)&V != V {
		x = u
		goto h
	}
	v = u + 4
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	W = -2139062144
	if (16843008-w|w)&W == W {
		u = v
		T = w
		goto F
	}
	x = v
h:
	X = x - 1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = X + 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y == 0 {
		d = k
		goto b
	}
	if Y != 61 {
		X = k
		goto G
	}
	d = k
	goto b
k:
	h = l0 + 1
	if h&3 == 0 {
		goto H
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(O == 0)|base.B2i32(O == 61) != 0 {
		d = h
		goto b
	}
	i = l0 + 2
	if i&3 == 0 {
		goto I
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(P == 0)|base.B2i32(P == 61) != 0 {
		d = i
		goto b
	}
	Q = 3
	j = l0 + Q
	if j&Q == 0 {
		goto J
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(R == 0)|base.B2i32(R == 61) != 0 {
		d = j
		goto b
	}
	c = l0 + 4
	goto a
j:
	l = l0
	goto d
H:
	c = h
	goto a
I:
	c = i
	goto a
J:
	c = j
	goto a
l:
	Z = l - l0
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0+Z))))
	if az != 0 {
		goto q
	}
	goto m
K:
	m.StepsLeft = a - 1
	Fn17513(m)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if n == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if ab == 0 {
		goto c
	}
	e = n
	z = n
	o = ab
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aB = Fn17672(m, l0, o, y)
	b = m.M
	a = m.StepsLeft
	if aB != 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(o+y))))
	if aC != 61 {
		goto i
	}
	p = e
M:
	A = z + 4
	ac = *(*int32)(unsafe.Add(b, uint32(A)))
	if ac != 0 {
		e = p
		z = A
		o = ac
		goto L
	}
	if p == A {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
c:
	ad = 0
	goto p
n:
	y = aa - l0
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l0+y))))
	if aA == 0 {
		goto K
	}
	goto o
i:
	if e != z {
		goto N
	}
O:
	p = e + 4
	goto M
N:
	*(*int32)(unsafe.Add(b, uint32(e))) = o
	goto O
r:
	m.StepsLeft = a - 1
	Fn17514(m)
	b = m.M
	a = m.StepsLeft
	goto s
u:
	ar = 0
	goto z
v:
	ap = B
	aq = 0
	goto y
A:
	*(*int32)(unsafe.Add(b, uint32(C))) = l0
	L = 0
	goto g
f:
	m.StepsLeft = a - 1
	Fn17682(m, 0)
	b = m.M
	a = m.StepsLeft
	L = -1
	goto g
B:
	m.StepsLeft = a - 1
	aw = Fn17684(m, I, av)
	b = m.M
	a = m.StepsLeft
	if aw != 0 {
		r = aw
		goto E
	}
	goto f
C:
	base.MemoryCopy(m, J, f, H)
	goto D
}
func Fn17610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, k, l, n, x, f, o, y, p, z, d, i, q, A int32
	var r, e, s, B, t, u, g, C, v, D, j int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		x = m.G0
		f = x - 16
		m.G0 = f
		m.StepsLeft = c - 1
		o = Fn17500(m, n, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if o != 0 {
			*(*int32)(unsafe.Add(a, _consts[140])) = o
			p = -1
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(f)+12))
			p = y
		}
		m.G0 = f + 16
		e = p
	} else {
		z = m.G0
		d = z - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		m.StepsLeft = c - 1
		i = Fn17500(m, n, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i != 0 {
			if i == 76 {
				q = 8
			} else {
				q = i
			}
			*(*int32)(unsafe.Add(a, _consts[140])) = q
			r = -1
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(d)+4))
			r = A
		}
		m.G0 = d + 16
		e = r
	}
	s = 0
	if e <= s {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = B | t
		j = s
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(e) <= uint32(u) {
			j = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + (e - u)
			C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if C != 0 {
				v = 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + v
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2-v))) = uint8(D)
			} else {
			}
			j = l2
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn17613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, c, r, H, s, t, I, J, e, u, K, k, v, d, f int32
	var l, w, x, L, N, g, O, y, i, z, A, P, B, C, Q, D int32
	var R, n, S, h, E, F, T, j, o, U, p int32
	G = m.G0
	q = 16
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = H - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = m.G0
	e = J - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	u = Fn17502(m, I, c, t, e+12)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = K
d:
	m.G0 = e + 16
	v = l2 + s
	if k != v {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + U
	p = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
c:
	*(*int32)(unsafe.Add(a, _consts[140])) = u
	k = -1
	goto d
e:
	d = k
	f = c
	l = t
	w = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto i
	}
	y = 0
j:
	i = f + y
	if uint32(g) < uint32(d) {
		goto k
	}
	z = 0
l:
	A = d - z
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + P
	if uint32(g) < uint32(d) {
		goto m
	}
	B = 4
n:
	C = f + B
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q - A
	D = w - d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = l - O
	S = m.G0
	h = S - 16
	m.G0 = h
	E = -1
	if n < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	F = Fn17502(m, R, i, n, h+12)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = T
b:
	m.G0 = h + 16
	if D != j {
		d = j
		f = i
		l = n
		w = D
		goto g
	}
	goto f
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L | 32
	if l == 2 {
		p = x
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - N
	goto a
i:
	y = 8
	goto j
k:
	z = g
	goto l
m:
	B = 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[140])) = 28
	j = E
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[140])) = F
	j = E
	goto b
}
