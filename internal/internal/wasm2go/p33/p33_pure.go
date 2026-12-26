package p33

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p32"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, T, x, U, V, W, y, z int64
	var X, c, A, B, C, h, Y, j, Z, aa, o, p, ab, ac, k, l int32
	var ad, f, ae, D, af, E, q, ag, ah, ai, d, aj, ak, al, am, an int32
	var ao, i, F, G, ap, aq, ar, as, H, at, r, e, au, av, I, J int32
	var aw, K, L, ax, n, ay, N, az, O, aA, aB, aC, g, s, P, Q int32
	var R, S, t, aD, aE, aF, u, aG, aH, aI int32
	_, _ = V, ay
	v = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v
	A = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	B = l0
	C = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(B) {
		goto c
	}
	h = c + 48
	Y = m.G0
	j = Y - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aa) <= uint32(Z) {
		p = 0
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn48(m, h, j+8)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		p = o
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(j)+8))
	T = int64(uint64(w) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(T)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_wrap_i64(w) & 7
	p = o
d:
	m.G0 = j + 16
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ab != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn41(m, c+36, c+48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = c + 64
	l = c + 36
	ad = m.G0
	f = ad - 32
	m.G0 = f
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if -1 < ae {
		goto i
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	m.StepsLeft = b - 1
	Fn59(m, k, f)
	a = m.M
	b = m.StepsLeft
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	U = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = U
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(E)
	m.G0 = f + 32
	q = c + 36
	ag = int32(*(*int8)(unsafe.Add(a, uint32(q)+11)))
	if -1 < ag {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	Fn6919(m, ah, ai&2147483647)
	a = m.M
	b = m.StepsLeft
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = aq
	C = ap
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if as < 0 {
		goto j
	}
	H = c + 64
k:
	m.StepsLeft = b - 1
	Fn61(m, c+36, H)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	r = c + 24
	m.StepsLeft = b - 1
	e = Fn44(m, c+12, c+36)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if I < 0 {
		goto l
	}
	J = I
m:
	if J == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn51(m, r, 1, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if K < 0 {
		goto o
	}
	L = K
p:
	m.StepsLeft = b - 1
	Fn52(m, r, base.I64_extend_i32_u(L))
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	ay = base.B2i32(n < 0)
	if n < 0 {
		goto q
	}
	N = e
r:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n < 0 {
		goto s
	}
	O = n
t:
	m.StepsLeft = b - 1
	Fn53(m, r, N, O)
	a = m.M
	b = m.StepsLeft
n:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if -1 < aA {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn6919(m, aB, aC&2147483647)
	a = m.M
	b = m.StepsLeft
u:
	g = c + 24
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P != 0 {
		goto v
	}
	if s == 0 {
		y = 0
		goto f
	}
	m.StepsLeft = b - 1
	Fn7238(m, s)
	a = m.M
	b = m.StepsLeft
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	z = 0
w:
	R = c + 24
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7238(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
x:
	t = c + 36
	aD = int32(*(*int8)(unsafe.Add(a, uint32(t)+11)))
	if -1 < aD {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	Fn6919(m, aE, aF&2147483647)
	a = m.M
	b = m.StepsLeft
y:
	u = c + 64
	aG = int32(*(*int8)(unsafe.Add(a, uint32(u)+11)))
	if -1 < aG {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	Fn6919(m, aH, aI&2147483647)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = c + 80
	m.StepsLeft = b
	return z
h:
	d = c + 48
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch aj {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	case 5:
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ao
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	F = i
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(F) <= uint32(G) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
F:
	goto e
a:
	m.StepsLeft = b
	return 0
D:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	i = an + 4
	goto b
C:
	m.StepsLeft = b - 1
	W = Fn49(m, d)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	i = am + base.I32_wrap_i64(W)
	goto b
B:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	i = al + 8
	goto b
A:
	m.StepsLeft = b - 1
	V = Fn49(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ak
	goto E
j:
	H = ar
	goto k
l:
	J = av
	goto m
o:
	L = aw
	goto p
q:
	N = ax
	goto r
s:
	O = az
	goto t
f:
	z = y
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	y = base.I64_extend_i32_u(s)<<32 | base.I64_extend_i32_u(P)
	goto f
}
func Fn59(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	var f int64
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if -1 < c {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b - 1
		Fn6918(m, d)
		a = m.M
		b = m.StepsLeft
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var as, b, c, at, V, W, v, w, X, x, Y, Z, d, aa, y, ab int32
	var z, o, ac, A, p, ad, B, q, ae, C, k, af, D, E, g, ag int32
	var F, au, ah, ai, e, aj, G, ak, H, r, al, I, s, am, J, t int32
	var an, K, l, ao, L, N, O, av, u, P, n, aw, Q, h, ax, R int32
	var i, ay, S, j, az, T, U, ap, aq, ar int32
	_, _, _, _ = aw, ax, ay, az
	as = m.G0
	b = as - 16
	m.G0 = b
	m.StepsLeft = f - 1
	c = Fn144(m, 1)
	a = m.M
	f = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	v = V & 1048575
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = int32(uint32(W) >> 20)
	if w == 0 {
		x = v
		goto f
	}
	X = v | 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	x = X
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if Y == 0 {
		goto g
	}
	Z = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d&7 == 0 {
		goto h
	}
	if d&1 == 0 {
		goto i
	}
	g = 0
c:
	ag = int32(uint32(x) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	if ag != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto l
	}
	ah = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au | ah
	u = g
	P = F
n:
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + u + -1075
	ar = 53 - u
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	m.G0 = b + 16
	m.StepsLeft = f
	return c
e:
	m.StepsLeft = f
	return 0
g:
	ai = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e&7 == 0 {
		goto q
	}
	if e&1 == 0 {
		goto r
	}
	O = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	u = O + 32
	P = 1
	goto n
s:
	g = 32
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	g = E
	goto c
h:
	ab = d & 65528
	if ab != 0 {
		goto t
	}
	z = 16
u:
	if ab != 0 {
		goto v
	}
	o = int32(uint32(d) >> 16)
w:
	ac = o & 255
	if ac != 0 {
		goto x
	}
	A = z | 8
y:
	if ac != 0 {
		goto z
	}
	p = int32(uint32(o) >> 8)
A:
	ad = p & 15
	if ad != 0 {
		goto B
	}
	B = A | 4
C:
	if ad != 0 {
		goto D
	}
	q = int32(uint32(p) >> 4)
E:
	ae = q & 3
	if ae != 0 {
		goto F
	}
	C = B | 2
G:
	if ae != 0 {
		goto H
	}
	k = int32(uint32(q) >> 2)
I:
	if k&1 != 0 {
		D = k
		E = C
		goto a
	}
	if k == 0 {
		goto s
	}
	af = 1
	D = int32(uint32(k) >> (uint(af) % 32))
	E = C + af
	goto a
i:
	aa = 2
	if d&aa == 0 {
		y = aa
		goto J
	}
	y = 1
J:
	D = int32(uint32(d) >> (uint(y) % 32))
	E = y
	goto a
t:
	z = 0
	goto u
v:
	o = d
	goto w
x:
	A = z
	goto y
z:
	p = o
	goto A
B:
	B = A
	goto C
D:
	q = p
	goto E
F:
	C = B
	goto G
H:
	k = q
	goto I
j:
	F = 2
	goto k
l:
	ah = x << (uint(32-g) % 32)
	goto m
K:
	O = 32
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	O = N
	goto d
q:
	ak = e & 65528
	if ak != 0 {
		goto L
	}
	H = 16
M:
	if ak != 0 {
		goto N
	}
	r = int32(uint32(e) >> 16)
O:
	al = r & 255
	if al != 0 {
		goto P
	}
	I = H | 8
Q:
	if al != 0 {
		goto R
	}
	s = int32(uint32(r) >> 8)
S:
	am = s & 15
	if am != 0 {
		goto T
	}
	J = I | 4
U:
	if am != 0 {
		goto V
	}
	t = int32(uint32(s) >> 4)
W:
	an = t & 3
	if an != 0 {
		goto X
	}
	K = J | 2
Y:
	if an != 0 {
		goto Z
	}
	l = int32(uint32(t) >> 2)
aa:
	if l&1 != 0 {
		L = l
		N = K
		goto b
	}
	if l == 0 {
		goto K
	}
	ao = 1
	L = int32(uint32(l) >> (uint(ao) % 32))
	N = K + ao
	goto b
r:
	aj = 2
	if e&aj == 0 {
		G = aj
		goto ab
	}
	G = 1
ab:
	L = int32(uint32(e) >> (uint(G) % 32))
	N = G
	goto b
L:
	H = 0
	goto M
N:
	r = e
	goto O
P:
	I = H
	goto Q
R:
	s = r
	goto S
T:
	J = I
	goto U
V:
	t = s
	goto W
X:
	K = J
	goto Y
Z:
	l = t
	goto aa
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + -1074
	n = *(*int32)(unsafe.Add(a, uint32(c+20+P<<2+-4)))
	aw = base.B2i32(uint32(n) < 65536)
	if uint32(n) < 65536 {
		goto ac
	}
	Q = 0
ad:
	if uint32(n) < 65536 {
		goto ae
	}
	h = n
af:
	ax = base.B2i32(uint32(h) < 16777216)
	if uint32(h) < 16777216 {
		goto ag
	}
	R = Q
ah:
	if uint32(h) < 16777216 {
		goto ai
	}
	i = h
aj:
	ay = base.B2i32(uint32(i) < 268435456)
	if uint32(i) < 268435456 {
		goto ak
	}
	S = R
al:
	if uint32(i) < 268435456 {
		goto am
	}
	j = i
an:
	az = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto ao
	}
	T = S
ap:
	if uint32(j) < 1073741824 {
		goto aq
	}
	U = j
ar:
	if uint32(U) < 1073741824 {
		goto as
	}
	ap = T + 1
at:
	if U < 0 {
		goto au
	}
	aq = ap
av:
	ar = P<<5 - aq
	goto p
ac:
	Q = 16
	goto ad
ae:
	h = n << 16
	goto af
ag:
	R = Q | 8
	goto ah
ai:
	i = h << 8
	goto aj
ak:
	S = R | 4
	goto al
am:
	j = i << 4
	goto an
ao:
	T = S | 2
	goto ap
aq:
	U = j << 2
	goto ar
as:
	ap = 32
	goto at
au:
	aq = T
	goto av
}
func Fn149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, E, d, F, n, s, t, c, G, e, H, o, f, u, v int32
	var w, p, g, h, q, i, I, x, y, j, z, r, A int32
	var B, J, K, C, D int64
	_ = E
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = base.B2i32(k < l)
	if k < l {
		goto a
	}
	d = l0
b:
	F = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if k < l {
		goto c
	}
	n = l1
d:
	s = *(*int32)(unsafe.Add(b, uint32(n)+16))
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = s + t
	G = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	e = Fn144(m, F+base.B2i32(G < c))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	o = e + 20
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o+c<<2) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	f = f + 4
	goto f
a:
	d = l1
	goto b
c:
	n = l0
	goto d
e:
	m.StepsLeft = a
	return 0
g:
	u = 20
	v = n + u
	w = 2
	p = d + u
	g = o
	h = v
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(v+s<<(uint(w)%32)) {
		goto i
	}
	q = c<<2 + e + 16
	i = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i < 1 {
		x = c >> 31 & c
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(q)))
	if I == 0 {
		goto l
	}
	x = i
k:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = x
	m.StepsLeft = a
	return e
i:
	y = *(*int32)(unsafe.Add(b, uint32(h)))
	if y == 0 {
		goto m
	}
	j = 0
	B = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = g + j
	J = int64(*(*uint32)(unsafe.Add(b, uint32(z))))
	K = int64(*(*uint32)(unsafe.Add(b, uint32(p+j))))
	C = B + J + K*base.I64_extend_i32_u(y)
	*(*uint32)(unsafe.Add(b, uint32(z))) = uint32(C)
	D = int64(uint64(C) >> 32)
	r = j + 4
	if uint32(p+r) < uint32(p+t<<(uint(w)%32)) {
		j = r
		B = D
		goto n
	}
	*(*uint32)(unsafe.Add(b, uint32(g+r))) = uint32(D)
m:
	A = 4
	g = g + A
	h = h + A
	goto h
l:
	q = q + -4
	i = i + -1
	goto j
}
func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, h, i, C, D, j, k, q, l, E, r, s, d, e, c, F int32
	var t, n, f, G, u, v, w, g, x, H, I, o, p, y, z, A int32
	var J int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = l1 >> 5
	i = B + h
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = C
	k = D
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(i < j) {
		q = 1
		j = j << (uint(q) % 32)
		k = k + q
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn144(m, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	r = 0
	if r < h {
		goto d
	}
	s = r
e:
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l + 20 + d
	if s<<2 == d {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = d + 4
	goto f
c:
	m.StepsLeft = a
	return 0
d:
	s = h
	goto e
g:
	c = l0 + 20
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = c + F<<2
	n = l1 & 31
	if n != 0 {
		goto h
	}
	f = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(c+f)))
	*(*int32)(unsafe.Add(b, uint32(e+f))) = G
	u = f + 4
	if uint32(c+u) < uint32(t) {
		f = u
		goto i
	}
	y = i
j:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = y
	if l0 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if z < 8 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7238(m, l0)
	b = m.M
	a = m.StepsLeft
l:
	m.StepsLeft = a
	return l
h:
	v = 0
	w = v
	g = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = c + g
	H = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(e+g))) = int32(int64(H<<(uint(n)%32)) | int64(w))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	o = int32(uint32(I) >> (uint(32-n) % 32))
	p = g + 4
	if uint32(c+p) < uint32(t) {
		w = o
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(e+p))) = o
	y = i + base.B2i32(o != 0)
	goto j
a:
	goto l
k:
	A = z << 2
	J = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[0]))) = l0
	goto a
}
func Fn152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, k, l, e, n, o, p, q, c, r, G, H, f, I, g, J int32
	var h, K, s, t, u, d, v, i, w, x, y, j, z, L int32
	var A, N, O, B, C, D, P, E int64
	_ = H
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = F - k
	if l != 0 {
		q = l
		goto a
	}
	e = k<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	o = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if n == o {
		goto d
	}
	if uint32(n) < uint32(o) {
		goto e
	}
	p = 1
f:
	c = p
g:
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	r = Fn144(m, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(r)+16)) = 1
	m.StepsLeft = a
	return r
h:
	H = base.B2i32(c < 0)
	if c < 0 {
		goto i
	}
	f = l0
j:
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	g = Fn144(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = int32(uint32(c) >> 31)
	if c < 0 {
		goto k
	}
	h = l1
l:
	K = *(*int32)(unsafe.Add(b, uint32(h)+16))
	s = 20
	t = f + s
	u = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = 20
	A = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int64(*(*uint32)(unsafe.Add(b, uint32(f+d))))
	O = int64(*(*uint32)(unsafe.Add(b, uint32(h+d))))
	B = N - (A + O)
	*(*uint32)(unsafe.Add(b, uint32(g+d))) = uint32(B)
	C = int64(uint64(B)>>32) & 1
	v = d + 4
	if uint32(h+v) < uint32(h+K<<2+s) {
		d = v
		A = C
		goto m
	}
	i = d + -16
	D = C
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = g + i
	x = t + i
	if uint32(x) < uint32(t+u<<2) {
		goto o
	}
	y = u + 1
	j = w + 16
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = y + -1
	L = *(*int32)(unsafe.Add(b, uint32(j)))
	if L == 0 {
		y = z
		j = j + -4
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = z
	m.StepsLeft = a
	return g
a:
	c = q
	goto g
q:
	q = 0
	goto a
d:
	if 24 < e+4 {
		e = e + -4
		goto c
	}
	goto q
e:
	p = -1
	goto f
b:
	m.StepsLeft = a
	return 0
i:
	f = l1
	goto j
k:
	h = l0
	goto l
o:
	P = int64(*(*uint32)(unsafe.Add(b, uint32(x))))
	E = P - D
	*(*uint32)(unsafe.Add(b, uint32(w+20))) = uint32(E)
	i = i + 4
	D = int64(uint64(E)>>32) & 1
	goto n
}
func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, t, u, T, v, j, w, U, V, W, X, x, k, y, l int32
	var z, Y, Z, aa, ab, A, n, ac, ad, ae, f, af, g, ag, B, h int32
	var ah, o, d, C, D, E, F, p, G, H, I, q, J, K, ai, e int32
	var L, N, aj, O, r, ak, al, am, an, P, Q, R, i, ao, ap, aq int32
	var s int32
	S = m.G0
	c = S - 4112
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 47 {
		goto d
	}
	if t != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn5388(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = v
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn7217(m, j)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = w
		goto e
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	k = U
f:
	if k != 0 {
		goto m
	}
	y = l0
n:
	r = y
g:
	m.StepsLeft = b - 1
	ak = Fn267(m, c+4104, r, 0, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 0
h:
	m.G0 = c + 4112
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b - 1
	N = Fn5388(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = O
	r = l0
	goto g
k:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	z = Fn7217(m, l)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = z
		goto i
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	n = Y
j:
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn5425(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = ac
	if c&3 == 0 {
		d = c
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae != 0 {
		goto q
	}
	L = c - c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = L
	r = l0
	goto g
a:
	m.StepsLeft = b
	return 0
e:
	k = x
	goto f
l:
	m.StepsLeft = b - 1
	V = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	if !(uint32(V+1) <= 4096) {
		W = 0
		*(*int32)(unsafe.Add(a, _consts[4])) = 68
		k = W
		goto f
	}
	m.StepsLeft = b - 1
	X = Fn7215(m, c, j)
	a = m.M
	b = m.StepsLeft
	x = X
	goto e
m:
	y = c
	goto n
i:
	n = A
	goto j
p:
	m.StepsLeft = b - 1
	Z = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	if !(uint32(Z+1) <= 4096) {
		aa = 0
		*(*int32)(unsafe.Add(a, _consts[4])) = 68
		n = aa
		goto j
	}
	m.StepsLeft = b - 1
	ab = Fn7215(m, c, l)
	a = m.M
	b = m.StepsLeft
	A = ab
	goto i
c:
	L = e - c
	goto r
b:
	C = d + -5
	D = d + -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	p = D + E
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = p
		goto s
	}
	I = F
	q = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != 0 {
		I = K
		q = q + J
		goto t
	}
	e = K
	goto c
q:
	f = c + 1
	if f&3 == 0 {
		d = f
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if af == 0 {
		e = f
		goto c
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag == 0 {
		e = g
		goto c
	}
	B = 3
	h = c + B
	if h&B == 0 {
		d = h
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ah == 0 {
		e = h
		goto c
	}
	o = c + 4
	if o&3 != 0 {
		e = o
		goto c
	}
	d = o
	goto b
o:
	if l1 == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	R = 4095
	if uint32(Q) < uint32(R) {
		goto v
	}
	i = R
w:
	if i == 0 {
		goto x
	}
	base.MemoryCopy(m, l1, P, i)
x:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(ao)
	m.StepsLeft = b - 1
	Fn5416(m, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = l1
	goto h
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	s = aq
	goto h
v:
	i = Q
	goto w
}
func Fn302(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, c, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q int32
	_, _, _, _, _, _, _ = g, l, r, z, E, J, P
	d = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, 8521746, 4, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4909(m, e, 0, 26)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8520318, 5, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4909(m, j, 0, 27)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8532216, 7, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn4909(m, p, 0, 28)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(b, _consts[6]))
	v = *(*int32)(unsafe.Add(b, uint32(u)+288))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if w != 1 {
		c = t
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[8]))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[9])))
	c = base.B2i32(x != 0) | (y ^ 1)
b:
	m.StepsLeft = a - 1
	z = Fn4909(m, v, c&1, 29)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, _consts[6]))
	C = *(*int32)(unsafe.Add(b, uint32(B)+292))
	D = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	m.StepsLeft = a - 1
	E = Fn4909(m, C, D, 30)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[6]))
	H = *(*int32)(unsafe.Add(b, uint32(G)+296))
	I = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	m.StepsLeft = a - 1
	J = Fn4909(m, H, I, 31)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, 8522910, 6, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn4909(m, N, 0, 32)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn308(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var x, i, r, y, s, z, t, l, k, b, c, d, j, A, B, u int32
	var v, w, n, o, p, q, C, D, f, g, h int32
	_ = A
	x = m.G0
	i = x - 16
	m.G0 = i
	m.StepsLeft = a - 1
	r = Fn5200(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[10]))
	z = *(*int32)(unsafe.Add(e, _consts[11]))
	if s != 0 {
		goto g
	}
	t = z
h:
	l = 0
	k = t
	b = l
	c = l
	d = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	switch j + -67 {
	case 0:
		goto d
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto e
	default:
	}
	switch j + -99 {
	case 0:
		goto d
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto e
	default:
	}
	if j == 80 {
		goto f
	}
	if j == 112 {
		goto f
	}
	if j != 0 {
		f = b
		g = c
		h = d
		goto a
	}
j:
	m.StepsLeft = a - 1
	A = Fn5226(m, 11252608, l0, i)
	e = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = i + 16
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
g:
	t = s
	goto h
a:
	k = k + 1
	b = f
	c = g
	d = h
	goto i
b:
	C = *(*int32)(unsafe.Add(e, uint32(q)))
	m.StepsLeft = a - 1
	Fn311(m, r, C)
	e = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = n
	g = o
	h = p
	goto a
d:
	w = 1
	if b&255 != 0 {
		f = w
		g = c
		h = d
		goto a
	}
	n = w
	o = c
	p = d
	q = 11257264
	goto b
f:
	v = 1
	if c&255 == 0 {
		n = b
		o = v
		p = d
		q = 11257232
		goto b
	}
	f = b
	g = v
	h = d
	goto a
e:
	u = 1
	if d&255 == 0 {
		n = b
		o = c
		p = u
		q = 11257248
		goto b
	}
	f = b
	g = c
	h = u
	goto a
}
func Fn352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, i, s, f, t, c, u, v, w, j, k, g int32
	var x, y, z, A, B, C, D, E, F, G, H, d, I, l int32
	var h, J, n float64
	o = m.G0
	e = o - 16
	m.G0 = e
	if l0 != 0 {
		goto d
	}
	l = -1
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(p)+240))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn4818(m, r, i, s, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u + -3 {
	case 0:
		goto b
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
n:
	d = 0
a:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		l = d + -1
		goto e
	}
c:
	m.StepsLeft = b
	return 0
b:
	d = 1
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = D
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	g = 0
	if k == g {
		d = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		d = g
		goto a
	}
	goto b
h:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(h, h) != 0 {
		n = h
		goto o
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	n = J
o:
	if base.F64_ne(n, float64(0)) != 0 {
		goto b
	}
	goto n
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(v != 0)
	goto a
}
func Fn376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, bq, br, w, ay, H, az, aA, I, q, bs, r, B, k, J, K int32
	var g, c, x, aB, l, bt, bu, bv, bw, bx, by, bz, bA, s, bB, aC int32
	var L, bC, aD, N, bD, aE, O, bE, aF, P, bF, aG, Q, bG, aH, aI int32
	var bH, R, aJ, bI, aK, aL, C, bJ, S, bK, bL, T, bM, aM, U, V int32
	var aN, h, d, y, aO, n, bN, bO, bP, bQ, bR, bS, bT, bU, t, bV int32
	var aP, W, bW, aQ, X, bX, aR, Y, bY, aS, Z, bZ, aT, aa, b0, aU int32
	var aV, b1, ab, aW, b2, aX, aY, D, b3, ac, b4, b5, ad, b6, aZ, E int32
	var ae, af, i, e, z, a0, o, b7, b8, b9, ca, cb, cc, cd, ce, u int32
	var cf, a1, ag, cg, a2, ah, ch, a3, ai, ci, a4, aj, cj, a5, ak, ck int32
	var a6, a7, cl, al, a8, cm, a9, ba, F, cn, am, co, cp, an, cq, bb int32
	var ao, ap, bc, j, f, A, bd, p, cr, cs, ct, cu, cv, cw, cx, cy int32
	var v, cz, be, aq, cA, bf, ar, cB, bg, as, cC, bh, at, cD, bi, au int32
	var cE, bj, bk, cF, av, bl, cG, bm, bn, G, cH, aw, cI, cJ, ax, cK int32
	var bo int32
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bp != 1 {
		goto I
	}
	m.StepsLeft = b - 1
	bq = Fn5420(m, 16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto e
	}
	r = bq
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = r
	B = 0
	k = l1 + 40
	J = 8407841
	K = 9
	g = 5381
	c = B
	x = B
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = K + x
	if uint32(aB) < 8 {
		goto K
	}
	l = 33
	bt = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	g = (((((((g*l+bt)*l+bu)*l+bv)*l+bw)*l+bx)*l+by)*l+bz)*l + bA
	c = c + 8
	x = x + -8
	goto J
I:
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ay-H) < 16 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 16
	r = H
	goto f
e:
	m.StepsLeft = b
	return 0
L:
	az = ay - w
	aA = 32
	if uint32(aA) < uint32(az) {
		goto M
	}
	I = aA
N:
	m.StepsLeft = b - 1
	q = Fn5415(m, I)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[20])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + I
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 32
	r = q + 16
	goto f
M:
	I = az
	goto N
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	U = 8412316
	V = 12
	aN = 0
	h = 5381
	d = aN
	y = aN
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = V + y
	if uint32(aO) < 8 {
		goto P
	}
	n = 33
	bN = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	h = (((((((h*n+bN)*n+bO)*n+bP)*n+bQ)*n+bR)*n+bS)*n+bT)*n + bU
	d = d + 8
	y = y + -8
	goto O
Q:
	if T == 0 {
		aM = B
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = bM
	goto g
K:
	s = J - x
	switch aB {
	default:
		R = g
	case 1:
		goto R
	case 2:
		aG = g
		Q = s
		goto h
	case 3:
		goto S
	case 4:
		aE = g
		O = s
		goto i
	case 5:
		goto T
	case 6:
		aC = g
		L = s
		goto j
	case 7:
		goto U
	}
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = aJ + (bI|R)<<2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != -1 {
		goto X
	}
	T = 0
Y:
	goto Q
k:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	R = aH*33 + bH
	goto V
h:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aH = aG*33 + bG
	aI = Q + 1
	goto k
l:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aG = aF*33 + bF
	Q = P + 1
	goto h
i:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = aE*33 + bE
	P = O + 1
	goto l
m:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aE = aD*33 + bD
	O = N + 1
	goto i
j:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aD = aC*33 + bC
	N = L + 1
	goto m
U:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	aC = g*33 + bB
	L = J - x + 1
	goto j
R:
	aH = g
	aI = s
	goto k
S:
	aF = g
	P = s
	goto l
T:
	aD = g
	N = s
	goto m
X:
	C = aJ + aL
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bJ != R|-2147483648 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S == 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bK != K {
		goto a
	}
	m.StepsLeft = b - 1
	bL = Fn7207(m, S+16, J, K)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		T = C
		goto Y
	}
a:
	aK = C + 12
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aZ
	E = 0
	ae = 8406978
	af = 9
	i = 5381
	e = E
	z = E
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = af + z
	if uint32(a0) < 8 {
		goto aa
	}
	o = 33
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	i = (((((((i*o+b7)*o+b8)*o+b9)*o+ca)*o+cb)*o+cc)*o+cd)*o + ce
	e = e + 8
	z = z + -8
	goto Z
ab:
	if ad == 0 {
		aZ = B
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aZ = b6
	goto n
P:
	t = U - y
	switch aO {
	default:
		ab = h
	case 1:
		goto ac
	case 2:
		aT = h
		aa = t
		goto o
	case 3:
		goto ad
	case 4:
		aR = h
		Y = t
		goto p
	case 5:
		goto ae
	case 6:
		aP = h
		W = t
		goto q
	case 7:
		goto af
	}
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = aW + (b2|ab)<<2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != -1 {
		goto ai
	}
	ad = 0
aj:
	goto ab
r:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ab = aU*33 + b1
	goto ag
o:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aU = aT*33 + b0
	aV = aa + 1
	goto r
s:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aT = aS*33 + bZ
	aa = Z + 1
	goto o
p:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aS = aR*33 + bY
	Z = Y + 1
	goto s
t:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aR = aQ*33 + bX
	Y = X + 1
	goto p
q:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aQ = aP*33 + bW
	X = W + 1
	goto t
af:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	aP = h*33 + bV
	W = U - y + 1
	goto q
ac:
	aU = h
	aV = t
	goto r
ad:
	aS = h
	Z = t
	goto s
ae:
	aQ = h
	X = t
	goto t
ai:
	D = aW + aY
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b3 != ab|-2147483648 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ac == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if b4 != V {
		goto b
	}
	m.StepsLeft = b - 1
	b5 = Fn7207(m, ac+16, U, V)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		ad = D
		goto aj
	}
b:
	aX = D + 12
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bb
	ao = 8407085
	ap = 11
	bc = 0
	j = 5381
	f = bc
	A = bc
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = ap + A
	if uint32(bd) < 8 {
		goto al
	}
	p = 33
	cr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	j = (((((((j*p+cr)*p+cs)*p+ct)*p+cu)*p+cv)*p+cw)*p+cx)*p + cy
	f = f + 8
	A = A + -8
	goto ak
am:
	if an == 0 {
		bb = E
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	bb = cq
	goto u
aa:
	u = ae - z
	switch a0 {
	default:
		al = i
	case 1:
		goto an
	case 2:
		a5 = i
		ak = u
		goto v
	case 3:
		goto ao
	case 4:
		a3 = i
		ai = u
		goto w
	case 5:
		goto ap
	case 6:
		a1 = i
		ag = u
		goto x
	case 7:
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = a8 + (cm|al)<<2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != -1 {
		goto at
	}
	an = 0
au:
	goto am
y:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	al = a6*33 + cl
	goto ar
v:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	a6 = a5*33 + ck
	a7 = ak + 1
	goto y
z:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	a5 = a4*33 + cj
	ak = aj + 1
	goto v
w:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a4 = a3*33 + ci
	aj = ai + 1
	goto z
A:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a3 = a2*33 + ch
	ai = ah + 1
	goto w
x:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a2 = a1*33 + cg
	ah = ag + 1
	goto A
aq:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	a1 = i*33 + cf
	ag = ae - z + 1
	goto x
an:
	a6 = i
	a7 = u
	goto y
ao:
	a4 = i
	aj = u
	goto z
ap:
	a2 = i
	ah = u
	goto A
at:
	F = a8 + ba
	cn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cn != al|-2147483648 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if am == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if co != af {
		goto c
	}
	m.StepsLeft = b - 1
	cp = Fn7207(m, am+16, ae, af)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		an = F
		goto au
	}
c:
	a9 = F + 12
	goto as
B:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bo
	m.StepsLeft = b
	return 0
av:
	if ax == 0 {
		bo = E
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ax)))
	bo = cK
	goto B
al:
	v = ao - A
	switch bd {
	default:
		av = j
	case 1:
		goto aw
	case 2:
		bi = j
		au = v
		goto C
	case 3:
		goto ax
	case 4:
		bg = j
		as = v
		goto D
	case 5:
		goto ay
	case 6:
		be = j
		aq = v
		goto E
	case 7:
		goto az
	}
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = bl + (cG|av)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != -1 {
		goto aC
	}
	ax = 0
aD:
	goto av
F:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	av = bj*33 + cF
	goto aA
C:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bj = bi*33 + cE
	bk = au + 1
	goto F
G:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bi = bh*33 + cD
	au = at + 1
	goto C
D:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bh = bg*33 + cC
	at = as + 1
	goto G
H:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bg = bf*33 + cB
	as = ar + 1
	goto D
E:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bf = be*33 + cA
	ar = aq + 1
	goto H
az:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	be = j*33 + cz
	aq = ao - A + 1
	goto E
aw:
	bj = j
	bk = v
	goto F
ax:
	bh = j
	at = v
	goto G
ay:
	bf = j
	ar = v
	goto H
aC:
	G = bl + bn
	cH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cH != av|-2147483648 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aw == 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cI != ap {
		goto d
	}
	m.StepsLeft = b - 1
	cJ = Fn7207(m, aw+16, ao, ap)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		ax = G
		goto aD
	}
d:
	bm = G + 12
	goto aB
}
func Fn398(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, f, i, j, k, d, l, n, o, p, q, e, r, s int32
	var t int32
	g = 0
	h = m.G0
	c = h - 336
	m.G0 = c
	f = 8
	base.MemoryFill(m, c+f, g, int32(328))
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8461076, f, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 8584160
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn3530(m, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 77
	n = 0
	base.MemoryFill(m, c+8, n, int32(328))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8461115, 10, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 8584224
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	m.StepsLeft = b - 1
	e = Fn3530(m, c+8)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn3528(m, e, 1, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = 0
		*(*int32)(unsafe.Add(a, _consts[46])) = e
		*(*int32)(unsafe.Add(a, uint32(e)+248)) = 78
		base.MemoryCopy(m, int32(11164436), int32(10147600), int32(104))
		*(*int32)(unsafe.Add(a, _consts[47])) = 79
		*(*int32)(unsafe.Add(a, _consts[48])) = t
		m.G0 = c + 336
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, d, E, g, F, h, G, p, i, H, j, e, q, r, s int32
	var t, k, u, v, w, l, x, y, I, f, z, J, K, L, c, N int32
	var O, n, P, Q, A, R, S, T, B, C, U, V, W, X, Y, Z int32
	var aa int32
	_ = X
	o = 0
	D = m.G0
	d = D - 336
	m.G0 = d
	base.MemoryFill(m, d+8, o, int32(328))
	if l0&3 == o {
		e = l0
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E != 0 {
		goto e
	}
	z = l0 - l0
f:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	m.StepsLeft = b - 1
	c = Fn3529(m, d+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l1
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O | 268435456
	if l1 != 0 {
		goto g
	}
	B = 11164428
	C = 8583968
h:
	m.StepsLeft = b - 1
	Fn410(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+76)))
	m.StepsLeft = b - 1
	X = Fn3508(m, c, C, c+40, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	m.StepsLeft = b - 1
	Fn3528(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = d + 336
	m.StepsLeft = b
	return c
c:
	z = f - l0
	goto f
b:
	q = e + -5
	r = e + -4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto i
	}
	w = t
	l = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto j
	}
	f = y
	goto c
e:
	g = l0 + 1
	if g&3 == 0 {
		e = g
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		f = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		e = h
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 0 {
		f = h
		goto c
	}
	p = 3
	i = l0 + p
	if i&p == 0 {
		e = i
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H == 0 {
		f = i
		goto c
	}
	j = l0 + 4
	if j&3 != 0 {
		f = j
		goto c
	}
	e = j
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	n = Fn5420(m, 44)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, n, 0, 80, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if A == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R != 2 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	T = *(*int32)(unsafe.Add(a, uint32(S+A)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
k:
	B = 11164432
	C = 8584032
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = n
	goto k
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, G, H, I, p, J, c, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var i, aj, j, ak, q, k, al, l, f, r, s, t, u, n, v, w int32
	var x, o, y, z, am, h, g, d, an, A, B, ao, ap, C, aq, D int32
	var ar, as, at, au, av, aw, E int32
	var ax, ay, az, aA, aB, aC, aD int64
	_ = P
	F = m.G0
	e = F - 160
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto e
	}
	E = 0
f:
	m.G0 = e + 160
	m.StepsLeft = b
	return E
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 != 0 {
		p = 6
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	J = 24
	c = e + J
	K = 8
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	P = 20
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	ax = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ay
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	az = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aA
	m.StepsLeft = b - 1
	Fn91(m, 11164616, K)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	aB = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aC
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W
	aD = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(aD, int64(32))
	X = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag
	*(*int32)(unsafe.Add(a, _consts[66])) = V
	ah = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ah
	if l1&3 == 0 {
		f = l1
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai != 0 {
		goto h
	}
	g = l1 - l1
i:
	m.StepsLeft = b - 1
	d = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	B = d + 16
	if g == A {
		goto j
	}
	base.MemoryCopy(m, B, l1, g)
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(ao)
	m.StepsLeft = b - 1
	Fn494(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	if C&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	if 2 < uint32(l2) {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, _consts[64])) = as
l:
	m.StepsLeft = b - 1
	at = Fn492(m, 4)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn483(m, e+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, e+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = at
	goto f
c:
	g = h - l1
	goto i
b:
	r = f + -5
	s = f + -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto m
	}
	x = u
	o = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if am != 0 {
		x = z
		o = o + y
		goto n
	}
	h = z
	goto c
h:
	i = l1 + 1
	if i&3 == 0 {
		f = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj == 0 {
		h = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		f = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		h = j
		goto c
	}
	q = 3
	k = l1 + q
	if k&q == 0 {
		f = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		h = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		h = l
		goto c
	}
	f = l
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, G, i, H, j, I, p, k, J, l, f, q, r, s, t int32
	var n, u, v, w, o, x, y, K, h, g, d, L, z, A, N, O int32
	var P, B, Q, c, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, C, ap, D, aq int32
	var ar, E, as, at, au int32
	var av, aw, ax, ay, az, aA, aB int64
	_ = V
	F = m.G0
	e = F - 160
	m.G0 = e
	if l2&3 == 0 {
		f = l2
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G != 0 {
		goto e
	}
	g = l2 - l2
f:
	m.StepsLeft = b - 1
	d = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if g == z {
		goto g
	}
	base.MemoryCopy(m, A, l2, g)
g:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(A+g))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 != 0 {
		B = 6
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
	B = 262
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	Q = 24
	c = e + Q
	R = 8
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	U = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = 20
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	X = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	av = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	ax = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	m.StepsLeft = b - 1
	Fn91(m, 11164616, R)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	az = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ac
	aB = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(aB, int64(32))
	ad = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = al
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = am
	*(*int32)(unsafe.Add(a, _consts[66])) = ab
	an = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = an
	m.StepsLeft = b - 1
	Fn494(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	if C&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	m.StepsLeft = b - 1
	Fn477(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	if E == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
j:
	m.StepsLeft = b - 1
	Fn483(m, e+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, e+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = e + 160
	m.StepsLeft = b
	return
c:
	g = h - l2
	goto f
b:
	q = f + -5
	r = f + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto k
	}
	w = t
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 0 {
		w = y
		o = o + x
		goto l
	}
	h = y
	goto c
e:
	i = l2 + 1
	if i&3 == 0 {
		f = i
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H == 0 {
		h = i
		goto c
	}
	j = l2 + 2
	if j&3 == 0 {
		f = j
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if I == 0 {
		h = j
		goto c
	}
	p = 3
	k = l2 + p
	if k&p == 0 {
		f = k
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J == 0 {
		h = k
		goto c
	}
	l = l2 + 4
	if l&3 != 0 {
		h = l
		goto c
	}
	f = l
	goto b
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn600(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, k, g, l, n, h, c, o, i, u int32
	var v, w, e, x, y, z, A, B, p, q, r, C, s, t int64
	j = 0
	if l0&3 != 0 {
		d = j
		goto a
	}
	v = base.I64_rem_s(l0, int64(100))
	if v != 0 {
		d = 1
		goto a
	}
	w = base.I64_rem_s(l0, int64(400))
	d = base.B2i32(w == 0)
a:
	e = l0 + -1
	if e&3 != 0 {
		f = j
		goto b
	}
	x = base.I64_rem_s(e, int64(100))
	if x != 0 {
		f = 1
		goto b
	}
	y = base.I64_rem_s(e, int64(400))
	f = base.B2i32(y == 0)
b:
	if l0&3 != 0 {
		goto f
	}
	z = base.I64_rem_s(l0, int64(400))
	k = 8643424
	A = base.I64_rem_s(l0, int64(100))
	if A != 0 {
		g = k
		goto c
	}
	if z == 0 {
		g = k
		goto c
	}
f:
	g = 8643488
c:
	B = int64(*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(l1)<<2))))
	p = 1
	m.StepsLeft = b - 1
	q = Fn596(m, l0, p, p, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn596(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto g
	}
	l = 1
h:
	if 2 < l1 {
		goto i
	}
	n = 1
j:
	h = n + base.I32_wrap_i64(l2+B+-1)
	if q == 0 {
		goto k
	}
	c = base.I32_wrap_i64(q)
l:
	if c < 5 {
		goto d
	}
	if 8-c < h {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = e
	if c == 5 {
		goto m
	}
	if f&base.B2i32(c == 6) == 0 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 53
e:
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	if C != l0 {
		goto o
	}
	if d != 0 {
		goto p
	}
	o = 365
q:
	if r == 0 {
		goto r
	}
	i = base.I32_wrap_i64(r)
s:
	if 4-i <= o-h {
		goto t
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0 + s
	t = s
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = t
o:
	m.StepsLeft = b
	return
g:
	l = 2
	goto h
i:
	n = l
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0
	goto e
k:
	c = 7
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 52
	goto e
t:
	u = base.I32_div_s(h+c-i+6, int32(7))
	t = base.I64_extend_i32_s(u) - base.I64_extend_i32_u(base.B2i32(4 < c))
	goto u
p:
	o = 367
	goto q
r:
	i = 7
	goto s
}
func Fn613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, d, ai, A, aj, e, j, ak, B, C, k, al, l, am, an int32
	var n, ao, ap, D, aq, o, i, f, p, ar, E, F, q, as, r, at int32
	var au, s, G, av, t, u, H, aw, I, ax, J, ay, az, aA, aB, v int32
	var K, L, N, O, P, Q, R, S, T, U, V, w, x, g, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, y, z, h int64
	ah = m.G0
	c = ah - 16
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn5424(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	m.StepsLeft = b - 1
	A = Fn614(m, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		goto a
	}
	e = c + 12
	K = 4294967296
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ak + -43 {
	case 0:
		L = K
		goto e
	default:
		N = K
		C = j
	case 2:
		goto k
	}
l:
	O = -9999999
	m.StepsLeft = b - 1
	P = Fn617(m, e)
	a = m.M
	b = m.StepsLeft
	if P == O {
		g = O
		goto c
	}
	Q = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 58 {
		goto m
	}
	w = Q
	n = k
	x = 0
f:
	if C == n {
		g = -9999999
		goto c
	}
	g = N * (x + P*4294963696 - w) >> 32
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	if g == -9999999 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap == 0 {
		v = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g + 3600
	m.StepsLeft = b - 1
	D = Fn614(m, c+12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	if D == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if i == 0 {
		t = i
		u = o
		goto h
	}
	if i == 44 {
		t = i
		u = o
		goto h
	}
	f = c + 12
	W = 4294967296
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ar + -43 {
	case 0:
		X = W
		goto i
	default:
		Y = W
		F = p
	case 2:
		goto n
	}
o:
	Z = -9999999
	m.StepsLeft = b - 1
	aa = Fn617(m, f)
	a = m.M
	b = m.StepsLeft
	if aa == Z {
		h = Z
		goto d
	}
	ab = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 58 {
		goto p
	}
	y = ab
	s = q
	z = 0
j:
	if F == s {
		h = -9999999
		goto d
	}
	h = Y * (z + aa*4294963696 - y) >> 32
d:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	if h == -9999999 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	t = av
	u = G
h:
	if t&255 != 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	m.StepsLeft = b - 1
	H = Fn616(m, c+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ax != 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + 1
	m.StepsLeft = b - 1
	J = Fn616(m, c+12)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J
	if J == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA == 0 {
		v = d
		goto g
	}
a:
	m.StepsLeft = b - 1
	Fn612(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	v = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
b:
	m.StepsLeft = b
	return 0
e:
	B = j + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	N = L
	C = B
	goto l
k:
	L = -4294967296
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	R = -9999999
	m.StepsLeft = b - 1
	S = Fn617(m, e)
	a = m.M
	b = m.StepsLeft
	if S == R {
		g = R
		goto c
	}
	T = S * 4294967236
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am != 58 {
		w = Q
		n = l
		x = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	U = -9999999
	m.StepsLeft = b - 1
	V = Fn617(m, e)
	a = m.M
	b = m.StepsLeft
	if V == U {
		g = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	w = V
	n = an
	x = T
	goto f
i:
	E = p + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	Y = X
	F = E
	goto o
n:
	X = -4294967296
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	ac = -9999999
	m.StepsLeft = b - 1
	ad = Fn617(m, f)
	a = m.M
	b = m.StepsLeft
	if ad == ac {
		h = ac
		goto d
	}
	ae = ad * 4294967236
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at != 58 {
		y = ab
		s = r
		z = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	af = -9999999
	m.StepsLeft = b - 1
	ag = Fn617(m, f)
	a = m.M
	b = m.StepsLeft
	if ag == af {
		h = af
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ag
	s = au
	z = ae
	goto j
}
func Fn616(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, az, c, aA, E, F, e, G, H, f, n, I, J, K, aB, L int32
	var o, aC, N, g, O, P, h, p, Q, R, S, aD, T, q, aE, U int32
	var i, V, W, j, r, X, Y, Z, aF, aa, ab, aG, ac, ad, k, ae int32
	var af, l, s, ag, ah, ai, aH, aj, t, aI, u, aJ, ak, al, v, aK int32
	var w, aL, aM, x, am, aN int32
	var y, z, A, B, an, ao, ap, aq, ar, as, at, au, av, aw, ax, C int64
	var D, d int64
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	m.StepsLeft = b - 1
	c = Fn618(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az != 77 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == 48 {
		goto i
	}
	f = e
	n = 0
	I = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = (I + -48) & 255
	if 9 < uint32(J) {
		goto k
	}
	K = E + 2 + f
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	f = f + 1
	n = n*10 + J
	I = aB
	goto j
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aI != 47 {
		goto l
	}
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	an = 4294967296
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch aJ + -43 {
	case 0:
		ao = an
		goto e
	default:
		ap = an
		al = u
	case 2:
		goto m
	}
n:
	aq = -9999999
	m.StepsLeft = b - 1
	ar = Fn617(m, l0)
	a = m.M
	b = m.StepsLeft
	if ar == aq {
		d = aq
		goto b
	}
	as = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aK == 58 {
		goto o
	}
	C = as
	x = v
	D = 0
f:
	if al == x {
		d = -9999999
		goto b
	}
	d = ap * (D + ar*4294963696 - C) >> 32
b:
	am = base.I32_wrap_i64(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	if d == -9999999 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0 - am
l:
	m.StepsLeft = b
	return c
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aG != 74 {
		goto p
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + ac
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 48 {
		goto r
	}
	l = k
	s = 0
	ag = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = (ag + -48) & 255
	if 9 < uint32(ah) {
		goto t
	}
	ai = ad + 1 + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	l = l + 1
	s = s*10 + ah
	ag = aH
	goto s
u:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(y)
	if y == -9999999 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aC != 46 {
		goto a
	}
	N = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N + g
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == 48 {
		goto w
	}
	h = g
	p = 0
	Q = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = (Q + -48) & 255
	if 9 < uint32(R) {
		goto y
	}
	S = o + 2 + h
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	h = h + 1
	p = p*10 + R
	Q = aD
	goto x
i:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + L
	e = e + L
	goto h
k:
	if f != 0 {
		goto z
	}
	y = -9999999
A:
	goto u
z:
	y = base.I64_extend_i32_s(n)
	goto A
B:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(z)
	if z == -9999999 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aE != 46 {
		goto a
	}
	U = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	i = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W == 48 {
		goto D
	}
	j = i
	r = 0
	X = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = (X + -48) & 255
	if 9 < uint32(Y) {
		goto F
	}
	Z = q + 2 + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	j = j + 1
	r = r*10 + Y
	X = aF
	goto E
w:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + T
	g = g + T
	goto v
y:
	if h != 0 {
		goto G
	}
	z = -9999999
H:
	goto B
G:
	z = base.I64_extend_i32_s(p)
	goto H
I:
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(A)
	if A != -9999999 {
		goto d
	}
	goto a
D:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + aa
	i = i + aa
	goto C
F:
	if j != 0 {
		goto J
	}
	A = -9999999
K:
	goto I
J:
	A = base.I64_extend_i32_s(r)
	goto K
L:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(B)
	if B == -9999999 {
		goto a
	}
	goto d
r:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae + aj
	k = k + aj
	goto q
t:
	if l != 0 {
		goto M
	}
	B = -9999999
N:
	goto L
M:
	B = base.I64_extend_i32_s(s)
	goto N
e:
	ak = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	ap = ao
	al = ak
	goto n
m:
	ao = -4294967296
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	at = -9999999
	m.StepsLeft = b - 1
	au = Fn617(m, l0)
	a = m.M
	b = m.StepsLeft
	if au == at {
		d = at
		goto b
	}
	av = au * 4294967236
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aL != 58 {
		C = as
		x = w
		D = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	aw = -9999999
	m.StepsLeft = b - 1
	ax = Fn617(m, l0)
	a = m.M
	b = m.StepsLeft
	if ax == aw {
		d = aw
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = ax
	x = aM
	D = av
	goto f
}
func Fn622(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, B, aB, aC, aD, aE, C, aF, aG, d, n, D, E, aH, aI int32
	var aJ, e, F, G, H, o, j, I, J, K, aK, aL, L, aM, N, O int32
	var P, aN, Q, aO, R, f, S, T, U, p, k, V, W, X, aP, aQ int32
	var Y, aR, Z, aa, ab, aS, ac, aT, ad, g, ae, af, ag, q, l, ah int32
	var ai, aj, aU, aV, ak, aW, al, am, an, aX, ao, aY, ap, aq, ar, as int32
	var h, r, aZ, a0, s int32
	var a1, at, au, av, aw, i, t, ax, a2, a3, a4, u, a5, a6, a7, v int64
	var a8, a9, ba, bb, ay, bc, bd, be, w, bf, bg, bh, x, bi, bj, bk int64
	var bl, y, az, bm, bn, bo, z, bp, bq, br, A, bs, bt, bu, bv, bw int64
	var bx int64
	aA = m.G0
	c = aA - 336
	m.G0 = c
	base.MemoryFill(m, c+8, int32(0), int32(104))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if aB != 0 {
		goto b
	}
	if l2 == 0 {
		C = B
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int64)(unsafe.Add(a, uint32(aC+aD<<3+-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	C = aE
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+40))
	s = aF + aG*20
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return s
b:
	d = c + 112
	n = 0
	m.StepsLeft = b - 1
	Fn605(m, l1, d, c+120, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	at = 86400
	au = base.I64_rem_s(l1, at)
	av = au>>63&at + au
	D = base.I32_wrap_i64(av)
	E = 60
	aH = base.I32_rem_u_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(aH)
	aI = base.I32_div_u_s(D, int32(3600))
	aw = base.I64_extend_i32_u(aI)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	aJ = base.I32_div_s(base.I32_wrap_i64(aw*4294963696+av), E)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_s(aJ)
	i = *(*int64)(unsafe.Add(a, uint32(c)+112))
	t = i + -1
	e = c + 8
	F = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G << 3
	o = F + H
	m.StepsLeft = b - 1
	ax = Fn619(m, t)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = b - 1
	a2 = Fn621(m, I, t)
	a = m.M
	b = m.StepsLeft
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(I)+16)))
	a4 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	u = ax + a2 + a3 - a4
	J = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	a5 = Fn621(m, J, t)
	a = m.M
	b = m.StepsLeft
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(J)+16)))
	a7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	v = ax + a5 + a6 - a7
	if v <= u {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = u
	*(*int64)(unsafe.Add(a, uint32(o+8))) = v
	K = e + H
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(aK)+44)))
	*(*int64)(unsafe.Add(a, uint32(K)+56)) = a8
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(aL)+40)))
	*(*int64)(unsafe.Add(a, uint32(K+64))) = a9
	R = G
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 2
	f = c + 8
	S = c + 16
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = T << 3
	p = S + U
	m.StepsLeft = b - 1
	ay = Fn619(m, i)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	V = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	bc = Fn621(m, V, i)
	a = m.M
	b = m.StepsLeft
	bd = int64(*(*int32)(unsafe.Add(a, uint32(V)+16)))
	be = *(*int64)(unsafe.Add(a, uint32(k)+8))
	w = ay + bc + bd - be
	W = *(*int32)(unsafe.Add(a, uint32(k)+36))
	m.StepsLeft = b - 1
	bf = Fn621(m, W, i)
	a = m.M
	b = m.StepsLeft
	bg = int64(*(*int32)(unsafe.Add(a, uint32(W)+16)))
	bh = *(*int64)(unsafe.Add(a, uint32(k)+24))
	x = ay + bf + bg - bh
	if x <= w {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = w
	*(*int64)(unsafe.Add(a, uint32(p+8))) = x
	X = f + U
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aP)+44)))
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = bi
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(aQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(X+64))) = bj
	ad = T
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 2
	y = i + 1
	g = c + 8
	ae = c + 16
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = af << 3
	q = ae + ag
	m.StepsLeft = b - 1
	az = Fn619(m, y)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	bm = Fn621(m, ah, y)
	a = m.M
	b = m.StepsLeft
	bn = int64(*(*int32)(unsafe.Add(a, uint32(ah)+16)))
	bo = *(*int64)(unsafe.Add(a, uint32(l)+8))
	z = az + bm + bn - bo
	ai = *(*int32)(unsafe.Add(a, uint32(l)+36))
	m.StepsLeft = b - 1
	bp = Fn621(m, ai, y)
	a = m.M
	b = m.StepsLeft
	bq = int64(*(*int32)(unsafe.Add(a, uint32(ai)+16)))
	br = *(*int64)(unsafe.Add(a, uint32(l)+24))
	A = az + bp + bq - br
	if A <= z {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = z
	*(*int64)(unsafe.Add(a, uint32(q+8))) = A
	aj = g + ag
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bs = int64(*(*int32)(unsafe.Add(a, uint32(aU)+44)))
	*(*int64)(unsafe.Add(a, uint32(aj)+56)) = bs
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bt = int64(*(*int32)(unsafe.Add(a, uint32(aV)+40)))
	*(*int64)(unsafe.Add(a, uint32(aj+64))) = bt
	ap = af
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = 1
	if uint32(ar) < uint32(aq) {
		goto j
	}
	as = ar
k:
	h = c + 64
	r = as + -1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto m
	}
	s = 0
	goto a
d:
	L = 8
	*(*int64)(unsafe.Add(a, uint32(o+L))) = u
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 3
	O = aM << (uint(N) % 32)
	*(*int64)(unsafe.Add(a, uint32(F+O))) = v
	P = c + 64
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ba = int64(*(*int32)(unsafe.Add(a, uint32(aN)+44)))
	*(*int64)(unsafe.Add(a, uint32(P+O+L))) = ba
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(aO)+40)))
	*(*int64)(unsafe.Add(a, uint32(P+Q<<(uint(N)%32)))) = bb
	R = Q
	goto e
f:
	Y = 8
	*(*int64)(unsafe.Add(a, uint32(p+Y))) = w
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = 3
	aa = aR << (uint(Z) % 32)
	*(*int64)(unsafe.Add(a, uint32(S+aa))) = x
	ab = c + 64
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(aS)+44)))
	*(*int64)(unsafe.Add(a, uint32(ab+aa+Y))) = bk
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bl = int64(*(*int32)(unsafe.Add(a, uint32(aT)+40)))
	*(*int64)(unsafe.Add(a, uint32(ab+ac<<(uint(Z)%32)))) = bl
	ad = ac
	goto g
h:
	ak = 8
	*(*int64)(unsafe.Add(a, uint32(q+ak))) = z
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	al = 3
	am = aW << (uint(al) % 32)
	*(*int64)(unsafe.Add(a, uint32(ae+am))) = A
	an = c + 64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(aX)+44)))
	*(*int64)(unsafe.Add(a, uint32(an+am+ak))) = bu
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(aY)+40)))
	*(*int64)(unsafe.Add(a, uint32(an+ao<<(uint(al)%32)))) = bv
	ap = ao
	goto i
j:
	as = aq
	goto k
m:
	bw = *(*int64)(unsafe.Add(a, uint32(h+-40)))
	if bw <= l1 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	bx = *(*int64)(unsafe.Add(a, uint32(h+-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bx
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	s = aZ + a0*20
	goto a
n:
	h = h + 8
	r = r + -1
	goto l
}
func Fn633(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, J, K, L, v, k, N, l, O, P, Q int64
	var f, R, S, c, w, T, U, V, n, x, y, z, h, o, W, X int32
	var p, Y, Z, A, e, i, q, aa, B, C, ab, ac, d, D, ad, ae int32
	var af, ag, E, ah, ai, r, F, G, H, g, s, aj, ak, t, al, am int32
	var an, ao, ap, aq, ar, I int32
	_ = aa
	u = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		goto e
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	S = m.G0
	c = S - 336
	m.G0 = c
	base.MemoryFill(m, c+8, int32(0), int32(104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if T != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(w)+40))
	p = U + V*20
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b
	return I
e:
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	if L <= l1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return Z
f:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if K != 1 {
		I = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return Y
g:
	m.StepsLeft = b - 1
	Fn606(m, c+112, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(c)+112))
	n = c + 8
	m.StepsLeft = b - 1
	Fn620(m, l0, j+-1, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn620(m, l0, j, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn620(m, l0, j+1, n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = 1
	if uint32(y) < uint32(x) {
		goto i
	}
	z = y
j:
	h = c + 64
	o = z + -1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto l
	}
	p = 0
	goto a
i:
	z = x
	goto j
l:
	J = *(*int64)(unsafe.Add(a, uint32(h+-40)))
	if !(J <= l1) {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		X = *(*int32)(unsafe.Add(a, uint32(h)))
		p = W + X*20
		goto a
	}
	h = h + 8
	o = o + -1
	goto k
h:
	A = base.I32_wrap_i64(u) + -1
	v = *(*int64)(unsafe.Add(a, uint32(f+A<<3)))
	if v <= l1 {
		goto m
	}
	e = 0
	i = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto o
	}
	q = int32(uint32(i+e) >> 1)
	k = *(*int64)(unsafe.Add(a, uint32(f+q<<3)))
	aa = base.B2i32(l1 < k)
	if l1 < k {
		goto p
	}
	B = i
q:
	if l1 < k {
		goto r
	}
	C = q
s:
	e = C
	i = B
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(f+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+e))))
	I = ap + ar*20
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ab == 0 {
		goto t
	}
	ac = m.G0
	d = ac - 336
	m.G0 = d
	base.MemoryFill(m, d+8, int32(0), int32(104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if ad != 0 {
		goto u
	}
	if l2 == 0 {
		E = D
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int64)(unsafe.Add(a, uint32(ae+af<<3+-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = ag
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+40))
	t = ah + ai*20
c:
	m.G0 = d + 336
	m.StepsLeft = b
	return t
p:
	B = q
	goto q
r:
	C = e
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am+an+-1))))
	m.StepsLeft = b
	return al + ao*20
u:
	m.StepsLeft = b - 1
	Fn606(m, d+112, l1)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(d)+112))
	r = d + 8
	m.StepsLeft = b - 1
	Fn620(m, l0, l+-1, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn620(m, l0, l, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn620(m, l0, l+1, r)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = 1
	if uint32(G) < uint32(F) {
		goto w
	}
	H = G
x:
	g = d + 64
	s = H + -1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto z
	}
	t = 0
	goto c
w:
	H = F
	goto x
z:
	O = *(*int64)(unsafe.Add(a, uint32(g+-40)))
	if O <= l1 {
		goto A
	}
	if l2 == 0 {
		goto B
	}
	P = *(*int64)(unsafe.Add(a, uint32(g+-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	t = aj + ak*20
	goto c
A:
	g = g + 8
	s = s + -1
	goto y
}
func Fn743(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, h, i, j, z, d, e, A, B, k, C, D, f, E, l int32
	var n, F, G, o, p, q, r, s, t, u, H, I, g, J, v, w int32
	var K, L, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = -3
	if uint32(i) < uint32(h+i) {
		goto d
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	r = j
	s = d
	t = d
	u = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, r, t, 0, s, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = 0
	m.StepsLeft = b - 1
	w = Fn731(m, J, v, g, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto g
	}
	x = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = I
	goto b
d:
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
k:
	if h != 1 {
		goto l
	}
	g = 11
	goto b
a:
	m.StepsLeft = b
	return
c:
	r = 9
	s = o
	t = p
	u = q
	goto e
j:
	k = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	o = 4
	p = k
	q = e
	goto c
l:
	f = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		g = l
		goto b
	}
	n = 2
	m.StepsLeft = b - 1
	F = Fn3446(m, f, c+8, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
	o = 0
	p = n
	q = f
	goto c
g:
	x = 6
	goto h
}
func Fn752(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, f, Y, Z, aa, q, y, i, z, r, ab, c, ac, ad, ae, af int32
	var j, ag, k, ah, A, l, ai, s, d, B, C, D, E, t, F, G int32
	var H, u, I, J, aj, g, K, ak, al, am, an, ao, n, ap, o, aq int32
	var L, p, ar, v, e, N, O, P, Q, w, R, S, T, x, U, V int32
	var as, h, W, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _ = Z, ad, ak, am, at, av, ax, aA
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l1
	Y = *(*int32)(unsafe.Add(b, _consts[79]))
	if Y != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Z = Fn2725(m, 8549942, 14)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	q = 0
	if q < l0 {
		goto h
	}
	y = q
i:
	i = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == i {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = z + 4
	r = *(*int32)(unsafe.Add(b, uint32(z)))
	if r == 0 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != 0 {
		c = r
		goto m
	}
l:
	c = 8570557
m:
	ac = *(*int32)(unsafe.Add(b, _consts[79]))
	if ac != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ad = Fn2725(m, 8534813, 4)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if af != 0 {
		goto o
	}
	K = c - c
p:
	m.StepsLeft = a - 1
	ak = Fn2725(m, c, K)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn2725(m, 8534818, 5)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	i = i + 1
	goto j
a:
	m.StepsLeft = a
	return
h:
	y = l0
	goto i
k:
	az = *(*int32)(unsafe.Add(b, _consts[79]))
	if az != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	aA = Fn2725(m, 8573431, 6)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
q:
	m.G0 = f + 16
	m.StepsLeft = a
	return
n:
	if c&3 == 0 {
		e = c
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ao != 0 {
		goto r
	}
	W = c - c
s:
	m.StepsLeft = a - 1
	at = Fn2725(m, c, W)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l0+-1 <= i {
		goto t
	}
	m.StepsLeft = a - 1
	av = Fn2725(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
d:
	K = g - c
	goto p
b:
	B = d + -5
	C = d + -4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto u
	}
	H = E
	u = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aj != 0 {
		H = J
		u = u + I
		goto v
	}
	g = J
	goto d
o:
	j = c + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		g = j
		goto d
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ah == 0 {
		g = k
		goto d
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ai == 0 {
		g = l
		goto d
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto d
	}
	d = s
	goto b
e:
	W = h - c
	goto s
c:
	N = e + -5
	O = e + -4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto w
	}
	T = Q
	x = w
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	as = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if as != 0 {
		T = V
		x = x + U
		goto x
	}
	h = V
	goto e
r:
	n = c + 1
	if n&3 == 0 {
		e = n
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ap == 0 {
		h = n
		goto e
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aq == 0 {
		h = o
		goto e
	}
	L = 3
	p = c + L
	if p&L == 0 {
		e = p
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ar == 0 {
		h = p
		goto e
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto e
	}
	e = v
	goto c
t:
	m.StepsLeft = a - 1
	ax = Fn2725(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn757(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, I, b, e, J, K, q, r, s, t, L, N, O, P, d, Q int32
	var j, R, k, S, u, l, T, n, f, v, w, x, y, o, z, A int32
	var B, p, C, D, U, h, g, i, V, E, F, W, G int32
	_ = H
	H = 0
	I = m.G0
	b = I - 416
	m.G0 = b
	e = b + 26
	J = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e)+65)) = q
	r = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = r
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+130)) = s
	t = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(e)+134)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(e)+195)) = s
	*(*uint16)(unsafe.Add(a, uint32(e)+199)) = uint16(t)
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(e)+263)) = L
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+325)) = q
	switch l0 + -109 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 5:
		goto g
	case 6:
		d = b + 26
		goto a
	case 9:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 286
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 221
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 91
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 26
	m.StepsLeft = c - 1
	O = Fn5314(m, 0, 8430117, b)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	G = O
i:
	m.G0 = b + 416
	m.StepsLeft = c
	return G
a:
	if d&3 == 0 {
		f = d
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q != 0 {
		goto j
	}
	g = d - d
k:
	m.StepsLeft = c - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	E = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if g == E {
		goto l
	}
	base.MemoryCopy(m, F, d, g)
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(W)
	G = i
	goto i
g:
	d = b + 156
	goto a
e:
	d = b + 286
	goto a
h:
	d = b + 221
	goto a
f:
	d = b + 91
	goto a
d:
	m.StepsLeft = c
	return 0
c:
	g = h - d
	goto k
b:
	v = f + -5
	w = f + -4
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto m
	}
	B = y
	p = o
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = 1
	D = B + C
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if U != 0 {
		B = D
		p = p + C
		goto n
	}
	h = D
	goto c
j:
	j = d + 1
	if j&3 == 0 {
		f = j
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		h = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		f = k
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		h = k
		goto c
	}
	u = 3
	l = d + u
	if l&u == 0 {
		f = l
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		h = l
		goto c
	}
	n = d + 4
	if n&3 != 0 {
		h = n
		goto c
	}
	f = n
	goto b
}
func Fn772(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, e, f, g, x, h, d, y, i, j, z, A, k, l, n int32
	var o, B, p, q, C, D, r, s, t, E, u, F, G, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) < 2 {
		goto e
	}
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn3420(m, g, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	k = f
	l = h
	n = h
	o = g
f:
	m.StepsLeft = a - 1
	Fn3421(m, k, o, 0, l, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	t = s + -97
	if 21 < uint32(t) {
		goto g
	}
	if int32(1)<<(uint(t)%32)&2502657 != 0 {
		goto h
	}
g:
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8565011, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	C = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if C != 1 {
		goto i
	}
	r = q + 16
	goto c
e:
	if e != 0 {
		goto j
	}
	r = 8518471
	goto c
a:
	m.StepsLeft = a
	return
j:
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		p = d
		goto d
	}
	i = c + 12
	j = 1
	m.StepsLeft = a - 1
	z = Fn3453(m, d, i, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		p = i
		goto d
	}
	k = 9
	l = 4
	n = d
	o = j
	goto f
i:
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8441848, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	u = Fn757(m, base.I32_extend8_s(s))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	G = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if G&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = v
	goto b
k:
	v = 6
	goto l
}
func Fn775(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, h, P, i, Q, w, j, R, o, e, x, y, z, A, p, B int32
	var C, D, q, E, F, S, f, r, k, T, G, H, g, c, l, d int32
	var s, t, I, J, K, U, V, n, u, W, L, v, X, N, Y int32
	if l0&3 == 0 {
		e = l0
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O != 0 {
		goto i
	}
	r = l0 - l0
j:
	m.StepsLeft = a - 1
	k = Fn5419(m, r, 2, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	if r == 0 {
		N = k
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(G)
	H = 1
	g = l0 + H
	c = k + H
	l = G
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	s = d & 255
	if s == 0 {
		N = c
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+-1))))
	switch s + -43 {
	case 0, 2:
		goto m
	case 1:
		goto e
	default:
	}
	if s != 95 {
		goto e
	}
m:
	if t&255 == 46 {
		v = c
		goto f
	}
n:
	W = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(W)
	L = c
o:
	v = L + 1
f:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	g = g + 1
	c = v
	l = X
	goto l
b:
	r = f - l0
	goto j
a:
	x = e + -5
	y = e + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	p = y + z
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = p
		goto p
	}
	D = A
	q = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	S = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if S != 0 {
		D = F
		q = q + E
		goto q
	}
	f = F
	goto b
i:
	h = l0 + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if P == 0 {
		f = h
		goto b
	}
	i = l0 + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Q == 0 {
		f = i
		goto b
	}
	w = 3
	j = l0 + w
	if j&w == 0 {
		e = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if R == 0 {
		f = j
		goto b
	}
	o = l0 + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	e = o
	goto a
k:
	m.StepsLeft = a
	return 0
d:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(N))) = uint8(Y)
	m.StepsLeft = a
	return k
e:
	I = -48
	J = d + I
	K = base.I32_extend8_s(l) + I
	if uint32(K) < 10 {
		goto g
	}
	if l&255 == 46 {
		goto g
	}
	if uint32(J) < 10 {
		goto r
	}
g:
	if 9 < uint32(K) {
		goto c
	}
	if l&255 == 46 {
		goto c
	}
	if d == 46 {
		goto c
	}
	if uint32(J) < 10 {
		goto c
	}
r:
	if t&255 == 46 {
		n = c
		u = d
		goto h
	}
	U = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = c + 1
	u = V
h:
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(u)
	L = n
	goto o
c:
	if base.B2i32(uint32(d+-48) < 10)|base.B2i32(uint32(d|32+-97) < 26) != 0 {
		n = c
		u = d
		goto h
	}
	if t&255 != 46 {
		goto n
	}
	v = c
	goto f
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, j, k, C, e, f, D, E, l, F, G, g, H, I int32
	var n, J, K, o, p, q, r, s, t, u, L, v, N, d, O, h int32
	var P, w, x, Q, y, R, S, z int32
	var T, U, A int64
	B = m.G0
	c = B - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = -3
	if uint32(j) < uint32(i+j) {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	r = k
	s = e
	t = e
	u = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, r, t, 0, s, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	y = Fn879(m, x+16, Q, base.I64_extend_i32_s(w), l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	S = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if S&64 != 0 {
		goto h
	}
	z = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto g
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = P
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = h
	goto b
d:
	v = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	m.StepsLeft = b - 1
	O = Fn6931(m, d, v)
	a = m.M
	b = m.StepsLeft
	if O == v {
		goto k
	}
	m.StepsLeft = b - 1
	T = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	A = T
l:
	m.G0 = d + 16
	h = base.I32_wrap_i64(A)
	goto c
e:
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
n:
	if i == 1 {
		goto d
	}
	g = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H + -1 {
	case 0:
		goto d
	default:
	case 3:
		goto o
	}
	n = 2
	m.StepsLeft = b - 1
	J = Fn3446(m, g, c+8, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto j
	}
	o = 1
	p = n
	q = g
p:
	r = 9
	s = o
	t = p
	u = q
	goto f
a:
	m.StepsLeft = b
	return
m:
	l = 1
	m.StepsLeft = b - 1
	F = Fn3453(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	o = 4
	p = l
	q = f
	goto p
o:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto c
k:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	A = U
	goto l
h:
	z = 6
	goto i
}
func Fn890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, A, l, d, B, C, n, D, E, e, F, G, o int32
	var H, I, f, J, p, q, K, L, N, g, r, h, i, j, s, t int32
	var u, v, O int32
	var w, x, P int64
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 3 {
		goto e
	}
	k = 3
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	s = 1
	t = l
	u = l
f:
	v = 0
	m.StepsLeft = b - 1
	Fn3421(m, s, t, v, v, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 4 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
h:
	e = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
j:
	f = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J != 4 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	g = p
l:
	if uint32(g+-32768) < 4294934529 {
		goto m
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	r = 0
	if uint64(w+-13) < 18446744073709551604 {
		h = r
		goto d
	}
	if x < 1 {
		h = r
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn599(m, base.I64_extend_i32_u(g), w)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(x <= P)
d:
	if h != 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	m.StepsLeft = b
	return
b:
	s = 9
	t = i
	u = j
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	D = Fn3446(m, d, c+12, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = n
		j = d
		goto b
	}
	goto h
i:
	o = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, e, c+8, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		i = o
		j = e
		goto b
	}
	goto j
k:
	q = 3
	m.StepsLeft = b - 1
	K = Fn3446(m, f, c+4, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		i = q
		j = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = N
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn900(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, y, z, A, f, o, d, p, q, r, B, C, D, k, l int32
	var E, n int32
	var e, g, h, i, s, j, t, u, v float64
	var w int64
	x = m.G0
	c = x - 32
	m.G0 = c
	e = base.F64_trunc(l1)
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) == 0 {
		goto g
	}
a:
	*(*int64)(unsafe.Add(b, uint32(c))) = 9223372034707292160
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = l1
	y = 0
	z = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn3435(m, z, 1, 8459126, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = y
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return n
g:
	f = base.I32_trunc_sat_f64_s(e)
	g = base.F64_mul(base.F64_copysign(base.F64_sub(l1, e), l1), float64(1e+06))
	w = base.I64_reinterpret_f64(g)
	o = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if 1074 < uint32(o) {
		u = g
		goto d
	}
	if 1021 < uint32(o) {
		goto h
	}
	v = base.F64_mul(g, float64(0))
i:
	d = base.I32_trunc_sat_f64_s(v)
	p = d >> 31
	if d^p-p != 1000000 {
		goto j
	}
	q = 1
	if d < q {
		goto k
	}
	r = q
l:
	k = 0
	l = r + f
e:
	m.StepsLeft = a - 1
	Fn899(m, l0, l, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		n = 1
		goto c
	}
b:
	m.StepsLeft = a
	return 0
j:
	if -1 < d {
		k = d
		l = f
		goto e
	}
	if f != -2147483648 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 9223372034707292160
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = l1
	B = 0
	C = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn3435(m, C, 1, 8459126, c+16)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = B
	goto c
d:
	v = u
	goto i
h:
	h = base.F64_abs(g)
	i = base.F64_sub(base.F64_add(base.F64_add(h, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), h)
	if base.F64_gt(i, float64(0.5)) == 0 {
		goto n
	}
	j = base.F64_add(base.F64_add(h, i), float64(-1))
f:
	if w < 0 {
		goto o
	}
	t = j
p:
	u = t
	goto d
n:
	s = base.F64_add(h, i)
	if base.F64_le(i, float64(-0.5)) == 0 {
		j = s
		goto f
	}
	j = base.F64_add(s, float64(1))
	goto f
o:
	t = base.F64_neg(j)
	goto p
k:
	r = -1
	goto l
m:
	k = d + 1000000
	l = f + -1
	goto e
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, F, G, H, c, I, J, i, K, j, L, q, k, N int32
	var l, f, r, s, t, u, n, v, w, x, o, y, z, O, h, g int32
	var e, P, A, B, Q, C, R, S, T, U, V, W, D, X, Y, Z int32
	var aa, ab, ac, ad int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn4906(m, l1, d+12, d+8, d+4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 42 {
		goto f
	}
	if c&3 == 0 {
		f = c
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto g
	}
	g = c - c
h:
	m.StepsLeft = b - 1
	e = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = e + 16
	if g == A {
		goto i
	}
	base.MemoryCopy(m, B, c, g)
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(Q)
	m.StepsLeft = b - 1
	C = Fn4823(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3556(m, C, l0, S, T, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	D = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3556(m, ac, l0, l1+16, p, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn3556(m, Y, l0, Z, aa, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	g = h - c
	goto h
c:
	r = f + -5
	s = f + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto k
	}
	x = u
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O != 0 {
		x = z
		o = o + y
		goto l
	}
	h = z
	goto d
g:
	i = c + 1
	if i&3 == 0 {
		f = i
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		h = i
		goto d
	}
	j = c + 2
	if j&3 == 0 {
		f = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		h = j
		goto d
	}
	q = 3
	k = c + q
	if k&q == 0 {
		f = k
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		h = k
		goto d
	}
	l = c + 4
	if l&3 != 0 {
		h = l
		goto d
	}
	f = l
	goto c
}
func Fn944(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, t, G, u, H, e, f, I, d, J, K, g, L, v, w int32
	var j, k, x, y, N, O, z, h, A, i, B, P, l, C, Q, n int32
	var o, p, q, r, R, S, D, T, U, V, s, W, X, Y, E, Z int32
	var aa int32
	F = m.G0
	c = F - 32
	m.G0 = c
	t = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == t {
		goto e
	}
	u = 1
	m.StepsLeft = b - 1
	Fn3420(m, u, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	n = e
	o = e
	p = t
	q = e
	r = e
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, o, q, n, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	D = Fn842(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	s = c + 8
	if s == U {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = X
g:
	*(*int32)(unsafe.Add(a, _consts[91])) = V
	*(*int32)(unsafe.Add(a, _consts[90])) = 1
	m.StepsLeft = b - 1
	Fn942(m, c+16, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = c + 8
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[90])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, _consts[91])) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto f
e:
	f = l0 + 48
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 8 {
		l = d
		goto h
	}
	if d == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if g == d {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if v != 0 {
		goto j
	}
	B = 0
k:
	if B != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	l = P
h:
	C = 1
	if l != 0 {
		goto l
	}
	n = 18
	o = C
	p = 9
	q = I
	r = f
	goto d
a:
	m.StepsLeft = b
	return
b:
	B = i
	goto k
i:
	z = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == d)
	if h == d {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto m
	}
	i = A
	goto b
j:
	w = v + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w + -1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+284))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != d {
		w = k
		j = j + 4
		goto n
	}
	i = y
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 0
	o = C
	p = 3
	q = Q + 16
	r = f
	goto d
}
func Fn956(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, j, d, w, x, k, y, z, e, A, B, l int32
	var C, D, f, E, F, n, G, H, g, h, o, p, q, r, I, J int32
	var s, K, L, N, O, P int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 3 {
		goto d
	}
	i = 3
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	o = 1
	p = j
	q = j
e:
	r = 0
	m.StepsLeft = b - 1
	Fn3421(m, o, p, r, r, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn842(m, J)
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
	Fn955(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto f
d:
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 4 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
h:
	e = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
j:
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto c
a:
	m.StepsLeft = b
	return
b:
	o = 9
	p = g
	q = h
	goto e
g:
	k = 1
	m.StepsLeft = b - 1
	y = Fn3446(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = k
		h = d
		goto b
	}
	goto h
i:
	l = 2
	m.StepsLeft = b - 1
	C = Fn3446(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = l
		h = e
		goto b
	}
	goto j
k:
	n = 3
	m.StepsLeft = b - 1
	G = Fn3446(m, f, c+4, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	g = n
	h = f
	goto b
}
func Fn968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, c, u, K, v, L, l, h, N, w, x, O, P, Q, d, y int32
	var R, e, S, i, T, j, U, k, V, n, f, z, A, B, C, o int32
	var D, E, F, p, G, H, W, g, I, q, r, s, t, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_ = Z
	J = m.G0
	c = J - 16
	m.G0 = c
	u = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K == u {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	Fn3420(m, v, v)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	q = l
	r = u
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, r, q, 0, s, t)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	Y = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Z = Fn3473(m, l1, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	ad = Fn969(m, ab+-24, ac, c+8)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = af
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5416(m, ah)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
g:
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	d = w
i:
	if d == 0 {
		goto f
	}
	y = 16
	R = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + y
	if e&3 == 0 {
		f = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if S != 0 {
		goto j
	}
	I = e - e
k:
	if R == I {
		goto f
	}
	q = 1
	r = 9
	s = y
	t = h
	goto d
a:
	m.StepsLeft = a
	return
h:
	x = 1
	m.StepsLeft = a - 1
	O = Fn3453(m, h, c+12, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		q = x
		r = 9
		s = 16
		t = h
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Q
	goto i
c:
	I = g - e
	goto k
b:
	z = f + -5
	A = f + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto l
	}
	F = C
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		F = H
		p = p + G
		goto m
	}
	g = H
	goto c
j:
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		g = k
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, h, x, i, y, d, e, z, j, k, A, B, l, n, o int32
	var p, C, q, r, f, D, s, t, E, u, g, F, G, H, v, I int32
	var J, K, L int32
	w = m.G0
	c = w - 16
	m.G0 = c
	h = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x == h {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	l = d
	n = h
	o = d
	p = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, n, o, 0, l, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	f = r + 16
	D = *(*int32)(unsafe.Add(b, uint32(r)+12))
	s = *(*int32)(unsafe.Add(b, _consts[94]))
	if s != 0 {
		t = s
		goto f
	}
	t = 9004296
f:
	E = m.G0
	u = 16
	g = E - u
	m.G0 = g
	m.StepsLeft = a - 1
	F = Fn626(m, g+12, f, t)
	b = m.M
	a = m.StepsLeft
	m.G0 = g + u
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn6840(m, 0, 8, 8498992, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
d:
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z != 6 {
		goto h
	}
	q = e
	goto c
a:
	m.StepsLeft = a
	return
h:
	j = c + 12
	k = 1
	m.StepsLeft = a - 1
	A = Fn3453(m, e, j, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		q = j
		goto c
	}
	l = 4
	n = 9
	o = k
	p = e
	goto e
g:
	H = 0
	v = *(*int32)(unsafe.Add(b, _consts[95]))
	if v == H {
		goto i
	}
	m.StepsLeft = a - 1
	Fn5416(m, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(b, _consts[95])) = J
i:
	m.StepsLeft = a - 1
	K = Fn5426(m, f, D)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[95])) = K
	goto b
}
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, g, q, r, s, h, t, c, i, u, v int32
	var d, e, w, f, x, y int32
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if j == 0 {
		goto f
	}
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if l == k {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5095(m, 11165576)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = o
g:
	if l1 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto b
	}
	if l5 == 2 {
		goto c
	}
	if l5 == 8 {
		goto c
	}
	if l5 == 64 {
		goto c
	}
	g = 0
	m.StepsLeft = b - 1
	Fn6840(m, g, 8192, 8503921, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[99])) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r&64 != 0 {
		h = 6
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	h = 262
h:
	*(*int32)(unsafe.Add(a, _consts[98])) = h
b:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto e
	}
	if l5 == 2 {
		d = c
		goto d
	}
	if l5 == 8 {
		d = c
		goto d
	}
	if l5 == 64 {
		d = c
		goto d
	}
	i = 0
	m.StepsLeft = b - 1
	Fn6840(m, i, 8192, 8503921, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = v
d:
	m.StepsLeft = b - 1
	e = Fn5420(m, d+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, e, l1+16, f)
i:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(x)
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = y
	goto b
}
func Fn1105(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, j, w, k, x, l, g, y, n, o, z, A, p, q, r int32
	var s, B, C, f, D, e, c, E, t, h, i, F, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	j = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w == j {
		goto c
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	p = l
	q = j
	r = l
d:
	s = 0
	m.StepsLeft = a - 1
	Fn3421(m, q, p, s, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto f
	}
	e = 1
g:
	m.StepsLeft = a - 1
	c = Fn5415(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(t)
	h = f
	i = e + 15
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(F)
	u = int32(uint32(h) >> 3)
	if u != 0 {
		h = u
		i = i + -1
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto e
i:
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = C
	goto b
c:
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
a:
	m.StepsLeft = a
	return
j:
	o = 1
	m.StepsLeft = a - 1
	z = Fn3446(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	p = o
	q = 9
	r = g
	goto d
f:
	D = base.I32_div_u_s((34-base.I32_clz(f))&255, int32(3))
	e = D
	goto g
}
func Fn1115(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, g, x, h, e, y, z, i, A, B, f, C, j, k int32
	var D, E, l, n, o, p, q, r, F, G, d, s, H, I, J, t int32
	var u, K, L, N, O int32
	_, _ = I, L
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto f
	}
	g = 2
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	o = 1
	p = h
	q = h
g:
	r = 0
	m.StepsLeft = b - 1
	Fn3421(m, o, p, r, r, q)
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
	if d != 0 {
		goto h
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	I = Fn3405(m, H, s, 8448423, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
	goto c
f:
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 4 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
k:
	f = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != 4 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = j
	goto c
a:
	m.StepsLeft = b
	return
d:
	o = 9
	p = l
	q = n
	goto g
j:
	i = 1
	m.StepsLeft = b - 1
	A = Fn3446(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = i
		n = e
		goto d
	}
	goto k
l:
	k = 2
	m.StepsLeft = b - 1
	D = Fn3446(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	l = k
	n = f
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto e
	}
	if t != -2147483648 {
		goto e
	}
	u = 0
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	L = Fn3405(m, K, u, 8443104, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = base.I32_div_s(t, d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, e, i, r, s, j, f, t, u, v, c, w, x, y, k int32
	var z, l, n, A, B, C, D, E, o, F, G, g, h, p, H, I int32
	q = m.G0
	d = q - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = i
d:
	f = 0
	m.StepsLeft = a - 1
	Fn3421(m, j, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, _consts[96]))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+27)))
	if v&2 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn4805(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(d))) = x
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8391962, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	l = z + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
c:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if s&8 == 0 {
		goto e
	}
	j = 11
	goto d
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	n = l0 + 48
	m.StepsLeft = a - 1
	A = Fn4836(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C != 7 {
		o = e
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+24))
	o = E
h:
	m.StepsLeft = a - 1
	F = Fn5201(m, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	g = 0
	h = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == g {
		goto b
	}
	p = g + 1
	m.StepsLeft = a - 1
	Fn1252(m, A, l1, h, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = p
	h = h + 16
	goto i
}
func Fn1272(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, e, o, A, B, p, i, C, j, k, q, f, D, r, s int32
	var E, t, u, v, F, G, H, I, w, g, J, h, K, L, x, N int32
	var O, P, c, y, l, n, Q, R, S, T int32
	_ = R
	z = m.G0
	d = z - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto f
	}
	o = 1
	m.StepsLeft = a - 1
	Fn3420(m, o, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = o
g:
	i = 0
	m.StepsLeft = a - 1
	Fn3421(m, p, e, i, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	j = 0
	k = l0 + 32
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == j {
		goto j
	}
	q = j + 1
	f = k + 16
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k+24))))
	if D == 7 {
		j = q
		k = f
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if r != 10 {
		t = f
		u = r
		goto k
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s)+16)))
	t = s + 8
	u = E
k:
	v = u & 255
	switch v {
	case 0:
		w = 8464064
		goto d
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = a - 1
	I = Fn3416(m, v)
	b = m.M
	a = m.StepsLeft
	g = I
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a - 1
	Fn3432(m, q, 8457245, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if B&8 == 0 {
		goto h
	}
	p = 11
	goto g
a:
	m.StepsLeft = a
	return
j:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if K == 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if L&192 != 0 {
		goto e
	}
	x = 1
	N = *(*int32)(unsafe.Add(b, uint32(h)))
	if N == x {
		c = h
		y = x
		goto o
	}
e:
	m.StepsLeft = a - 1
	O = Fn5221(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	y = 0
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	l = e + -1
	n = l0 + 64
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	R = Fn1268(m, c, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = l + -1
	n = n + 16
	goto p
d:
	g = w
	goto c
m:
	w = 8477836
	goto d
l:
	g = 8481809
	goto c
n:
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	g = H + 16
	goto c
q:
	if y == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = T + 1
	goto b
}
func Fn1366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, j, t, d, k, l, u, v, e, w, n, o, x, y int32
	var f, g, h, i, z, A, p, B, C, D, E, q, F, G, H int32
	var I, J int64
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 2 {
		goto e
	}
	j = 2
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = 1
	i = d
c:
	m.StepsLeft = b - 1
	Fn3421(m, h, f, 0, g, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(v+-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	B = Fn1329(m, c, k, p, l1, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 7 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	q = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn5240(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto d
e:
	k = l0 + 48
	l = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 7 {
		goto g
	}
	f = 1
	g = 6
	h = l
	i = k
	goto c
a:
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l0 + 64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		p = n
		goto d
	}
	o = 2
	m.StepsLeft = b - 1
	x = Fn3446(m, e, c+12, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	f = o
	g = 0
	h = l
	i = e
	goto c
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, c, n, o, g, p, v, w, x, e, y, q, h, z, i int32
	var j, k, r, l, A, B, C, s, D, t, E, F, G, H, d int32
	var I, J int64
	f = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f
	p = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c+16, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[103]))
	if x != 0 {
		d = f
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(c)+16))
	e = int32(int64(base.I32_wrap_i64(I)<<(uint(g<<3)%32)) | int64(p))
	y = *(*int32)(unsafe.Add(b, uint32(c)+24))
	q = y + g
	if uint32(q) < 4 {
		g = q
		p = e
		goto c
	}
	if l1 != -1 {
		goto d
	}
	d = e
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	h = l1 + 1
	if h&l1 == 0 {
		d = e & l1
		goto a
	}
	z = base.I32_rem_u_s(int32(-1), h)
	i = e
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(-2-z) {
		goto f
	}
	if j == 50 {
		goto g
	}
	k = 0
	r = k
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, c+16, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, _consts[103]))
	if C != 0 {
		d = k
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(c)+16))
	s = int32(int64(base.I32_wrap_i64(J)<<(uint(l<<3)%32)) | int64(r))
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	t = D + l
	if 4 <= uint32(t) {
		i = s
		j = j + 1
		goto e
	}
	r = s
	l = t
	goto h
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	F = 0
	G = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	Fn5351(m, G, 8413147, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = F
	goto a
f:
	E = base.I32_rem_u_s(i, h)
	d = E
	goto a
}
func Fn1390(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, d, w, x, h, i, y, j, e, z, A, k, B, C, f int32
	var D, l, n, E, F, G, g, o, H, I, J, p, q, r, s, t int32
	var u, K int32
	v = m.G0
	c = v - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn1385(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = 1
	if d == h {
		goto e
	}
	if uint32(d) < 3 {
		goto f
	}
e:
	i = 2
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	r = j
	s = h
	t = j
g:
	u = 0
	m.StepsLeft = b - 1
	Fn3421(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 4 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
i:
	f = l0 + 64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 4 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	g = l
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o <= g {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560638, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	r = p
	s = 9
	t = q
	goto g
h:
	k = 1
	m.StepsLeft = b - 1
	B = Fn3446(m, e, c+12, k)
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
	goto i
j:
	n = 2
	m.StepsLeft = b - 1
	E = Fn3446(m, f, c+8, n)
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
	goto k
l:
	m.StepsLeft = b - 1
	I = Fn1387(m, o, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
}
func Fn1392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, x, i, j, y, k, f, z, A, l, B, C, g int32
	var D, n, o, E, F, G, d, h, H, I, J, K, p, q, r, s int32
	var t, u, L int32
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn1385(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = 1
	if e == i {
		goto e
	}
	if uint32(e) < 3 {
		goto f
	}
e:
	j = 2
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	r = k
	s = i
	t = k
g:
	u = 0
	m.StepsLeft = b - 1
	Fn3421(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 4 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
i:
	g = l0 + 64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	d = n
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h <= d {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn1387(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
c:
	r = p
	s = 9
	t = q
	goto g
h:
	l = 1
	m.StepsLeft = b - 1
	B = Fn3446(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = f
		q = l
		goto c
	}
	goto i
j:
	o = 2
	m.StepsLeft = b - 1
	E = Fn3446(m, g, c+8, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = g
		q = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
	goto k
l:
	m.StepsLeft = b - 1
	J = Fn1387(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
}
func Fn1393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, g, u, h, v, i, f, w, j, k, x, y, l, n, o int32
	var p, z, A, e, B, c, C, q, D, E, F, G, H, r, I, J int32
	var K, L, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	l = i
	n = g
	o = i
e:
	p = 0
	m.StepsLeft = b - 1
	Fn3421(m, n, l, p, p, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if 0 < e {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = A
	goto c
d:
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 4 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	e = j
	goto c
a:
	m.StepsLeft = b
	return
h:
	k = 1
	m.StepsLeft = b - 1
	x = Fn3446(m, f, d+12, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	l = k
	n = 9
	o = f
	goto e
f:
	m.StepsLeft = b - 1
	c = Fn5415(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = c + 16
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	E = Fn1122(m, q, D, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(q+J))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L&64 != 0 {
		goto j
	}
	s = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
j:
	s = 6
	goto k
}
func Fn1405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, l, y, n, z, f, g, A, o, p, B, C, q, r, s int32
	var t, D, E, h, i, d, F, u, e, j, k, v, w, G, H, I int32
	x = m.G0
	c = x - 16
	m.G0 = c
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == l {
		goto c
	}
	n = 1
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	q = f
	r = l
	s = f
	t = f
d:
	m.StepsLeft = b - 1
	Fn3421(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	d = Fn5419(m, i, 2, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 16
	e = d + u
	j = h + u
	k = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto g
	}
	v = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	e = e + 2
	j = j + v
	k = k + -1
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = E
	goto b
c:
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	h = o
	goto b
a:
	m.StepsLeft = b
	return
i:
	p = 1
	m.StepsLeft = b - 1
	B = Fn3453(m, g, c+12, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	q = p
	r = 9
	s = g
	t = 4
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
	goto e
}
func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, g, p, q, h, i, j, r, k, s, l, t, u, v int32
	var n, w, o, x, y, d int32
	base.MemoryFill(m, l2, int32(0), int32(256))
	f = l0 + l1
	b = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(b) {
		goto f
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	g = b + 3
	if uint32(f) <= uint32(g) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if p != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(b)+2)))
	if q != 46 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if uint32(h) < uint32(e) {
		goto b
	}
	i = (h-e)&255 + 1
	if i == 0 {
		goto g
	}
	base.MemoryFill(m, l2+e, int32(1), i)
g:
	d = g
a:
	b = d + 1
	goto e
f:
	m.StepsLeft = a
	return
b:
	j = b + 1
	if uint32(f) <= uint32(j) {
		goto c
	}
	if e != 46 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if r != 46 {
		goto c
	}
	if uint32(l0) < uint32(b) {
		goto h
	}
	k = 0
	m.StepsLeft = a - 1
	Fn6840(m, k, 2, 8564808, k)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	d = b
	goto a
c:
	y = 1
	*(*uint8)(unsafe.Add(c, uint32(l2+e))) = uint8(y)
	d = b
	goto a
h:
	if uint32(b+2) < uint32(f) {
		goto i
	}
	l = 0
	m.StepsLeft = a - 1
	Fn6840(m, l, 2, 8564754, l)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = b
		goto a
	}
d:
	m.StepsLeft = a
	return
i:
	u = int32(*(*uint8)(unsafe.Add(c, uint32(b+-1))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(b)+2)))
	if uint32(u) <= uint32(v) {
		goto j
	}
	n = 0
	m.StepsLeft = a - 1
	Fn6840(m, n, 2, 8471199, n)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	d = b
	goto a
j:
	o = 0
	m.StepsLeft = a - 1
	Fn6840(m, o, 2, 8490776, o)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	d = b
	goto a
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, x, e, y, z, A, k, B, l, n, o, C, D, E int32
	var f, p, F, g, h, q, G, i, H, r, s, t, I, j, u, J int32
	var K, L, N, v, O int32
	w = m.G0
	c = w - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 6 {
		l = l1
		n = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	if e&65280 == 0 {
		k = e
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	k = A
f:
	if k&255 != 6 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = c + 16
	n = B
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	f = l
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p == 7 {
		goto i
	}
	if p == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3429(m, 2, 7, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if f != c+16 {
		goto k
	}
	v = f
l:
	m.StepsLeft = b - 1
	Fn5095(m, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	o = c + 16
	m.StepsLeft = b - 1
	C = Fn3454(m, o, c+12, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn3429(m, 1, 4, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		v = c + 16
		goto l
	}
a:
	m.StepsLeft = b
	return
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1425(m, K, L, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if h == g {
		j = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G == 1 {
		t = q
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn4802(m, h)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch H + -1 {
	case 0:
		t = i
		goto d
	case 1:
		goto m
	default:
		j = g
	}
c:
	u = j
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn5353(m, 8458913, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = I + 16
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r != 0 {
		goto o
	}
	s = 8456567
p:
	u = s
	goto n
o:
	s = r + 16
	goto p
}
func Fn1435(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, g, h, i, E, d, e, F, j, k, G, H, l, n, I int32
	var o, f, J, p, q, K, L, r, s, N, t, u, v, O, P, w int32
	var x, y, z, A, B, C, Q int32
	D = m.G0
	c = D - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = -3
	if uint32(h) < uint32(g+h) {
		goto c
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	z = i
	A = d
	B = d
	C = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, z, B, 0, A, C)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F != 6 {
		goto f
	}
	l = e
g:
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	I = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if g != 1 {
		goto h
	}
	o = 0
	t = o
	u = o
i:
	m.StepsLeft = a - 1
	v = Fn1434(m, n+16, I, u, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	P = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if P&64 != 0 {
		goto j
	}
	w = 262
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = w
	goto e
a:
	m.StepsLeft = a
	return
b:
	z = 9
	A = 4
	B = x
	C = y
	goto d
f:
	j = c + 12
	k = 1
	m.StepsLeft = a - 1
	G = Fn3453(m, e, j, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		x = k
		y = e
		goto b
	}
	l = j
	goto g
h:
	f = l0 + 64
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if J != 6 {
		goto l
	}
	r = f
m:
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	N = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = N
	u = s + 16
	goto i
l:
	p = c + 8
	q = 2
	m.StepsLeft = a - 1
	K = Fn3453(m, f, p, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		x = q
		y = f
		goto b
	}
	r = p
	goto m
j:
	w = 6
	goto k
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, d, p, e, q, r, s, g, t, h, i, j, u, v, w int32
	var f, x, k, y, z, A, l, B, C, D, n, E int32
	o = m.G0
	b = o - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		h = l1
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if e&65280 == 0 {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = s
c:
	if g&255 != 6 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	i = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = h
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x != 4 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = k
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1437(m, l0, B, l)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	if f != b+16 {
		goto i
	}
	n = f
j:
	m.StepsLeft = c - 1
	Fn5095(m, n)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return
d:
	j = b + 16
	m.StepsLeft = c - 1
	u = Fn3454(m, j, b+12, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		f = j
		goto e
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = b + 16
		goto j
	}
a:
	m.StepsLeft = c
	return
k:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 0, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
f:
	m.StepsLeft = c - 1
	y = Fn3447(m, l2, b+8, 2)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = A
	goto g
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, al, x, a1, am, y, W, c, d, o, j, an, a2, z, ao, ap int32
	var A, a3, B, aq, ar, C, a4, D, as, at, au, E, a5, av, k, e int32
	var f, a6, O, X, a7, aw, ax, ay, Y, Z, P, r, s, Q, az, a8 int32
	var aA, aB, aC, aa, aD, aE, aF, a9, g, p, l, aG, ba, F, aH, aI int32
	var G, bb, H, aJ, aK, I, bc, J, aL, aM, aN, K, bd, aO, n, h int32
	var i, be, R, ab, bf, aP, aQ, aR, ac, ad, S, t, u, T, aS, bg int32
	var aT, v, bh, ae, af, ag, aU, aV, aW, aX, aY, ah, bi, L, U, ai int32
	var V, bj, aZ, q, N, bk, bl, bm, bn, a0, aj, ak int32
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if -1 < l3 {
		x = l3
		goto q
	}
	al = w + l3
	if al < 0 {
		goto r
	}
	x = al
q:
	if uint32(x) <= uint32(w) {
		goto s
	}
r:
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto t
	}
	m.StepsLeft = a
	return
s:
	am = 16
	y = l2 + am
	W = l1 + am
	c = W + x
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d {
	case 0:
		ak = c
		goto f
	case 1:
		goto u
	default:
	}
	aC = w - x
	if uint32(aC) < uint32(d) {
		goto e
	}
	aa = W + w
	if uint32(aC) < 1024 {
		goto v
	}
	if 8 < uint32(d) {
		goto w
	}
v:
	aD = d + -2
	aE = aa - d
	aF = d + -1
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(y+aF))))
	g = c
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) < uint32(g) {
		goto e
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	l = aE + 1 - g
	aG = 0
	if g&3 == aG {
		goto j
	}
	if l == 0 {
		goto j
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ba != p&255 {
		goto y
	}
	t = g
	u = l
c:
	T = t
	aS = u
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bg != p&255 {
		goto A
	}
	v = T
B:
	if v == 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v+aF))))
	if a9&255 != bh {
		goto C
	}
	ae = 0
	if aD == ae {
		ah = ae
		goto k
	}
	af = l2 + 17
	ag = v + 1
	aU = aD
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if aV != aW {
		goto E
	}
	aX = 1
	aY = aU + -1
	if aY != 0 {
		af = af + aX
		ag = ag + aX
		aU = aY
		goto D
	}
	ah = ae
k:
	if ah == 0 {
		ak = v
		goto f
	}
C:
	g = v + 1
	goto x
t:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0))) = ak - W
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return
l:
	if aj != 0 {
		ak = aj
		goto f
	}
	goto e
u:
	o = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	j = w - x
	an = 0
	if c&3 == an {
		goto m
	}
	if j == 0 {
		goto m
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a2 != o&255 {
		goto F
	}
	r = c
	s = j
d:
	Q = r
	az = s
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if a8 != o&255 {
		goto H
	}
	aB = Q
I:
	aj = aB
	goto l
g:
	aB = 0
	goto I
a:
	if k == 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if a6 == o&255 {
		Z = e
		P = f
		goto n
	}
	if uint32(f) < 4 {
		Z = e
		P = f
		goto n
	}
	O = e
	X = f
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(O)))
	aw = a7 ^ o&255*16843009
	ax = -2139062144
	if (16843008-aw|aw)&ax != ax {
		r = O
		s = X
		goto d
	}
	ay = O + 4
	Y = X + -4
	if 3 < uint32(Y) {
		O = ay
		X = Y
		goto J
	}
	Z = ay
	P = Y
n:
	if P == 0 {
		goto g
	}
	r = Z
	s = P
	goto d
m:
	k = base.B2i32(j != an)
	e = c
	f = j
	goto a
F:
	z = j + -1
	ao = 0
	ap = base.B2i32(z != ao)
	A = c + 1
	if A&3 == ao {
		k = ap
		e = A
		f = z
		goto a
	}
	if z == 0 {
		k = ap
		e = A
		f = z
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if a3 == o&255 {
		r = A
		s = z
		goto d
	}
	B = j + -2
	aq = 0
	ar = base.B2i32(B != aq)
	C = c + 2
	if C&3 == aq {
		k = ar
		e = C
		f = B
		goto a
	}
	if B == 0 {
		k = ar
		e = C
		f = B
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a4 == o&255 {
		r = C
		s = B
		goto d
	}
	D = j + -3
	as = 0
	at = base.B2i32(D != as)
	au = 3
	E = c + au
	if E&au == as {
		k = at
		e = E
		f = D
		goto a
	}
	if D == 0 {
		k = at
		e = E
		f = D
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a5 == o&255 {
		r = E
		s = D
		goto d
	}
	av = j + -4
	k = base.B2i32(av != 0)
	e = c + 4
	f = av
	goto a
H:
	aA = az + -1
	if aA != 0 {
		Q = Q + 1
		az = aA
		goto G
	}
	goto g
w:
	bi = m.G0
	L = bi - 1024
	m.G0 = L
	if uint32(aa-c) <= uint32(d+-1) {
		goto h
	}
	U = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != 1024 {
		goto L
	}
	ai = y
	V = d
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		goto N
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	*(*int32)(unsafe.Add(b, uint32(L+bj<<2))) = V
	ai = ai + 1
	V = V + -1
	goto M
i:
	v = 0
	goto B
b:
	if n == 0 {
		goto i
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if be == p&255 {
		ad = h
		S = i
		goto o
	}
	if uint32(i) < 4 {
		ad = h
		S = i
		goto o
	}
	R = h
	ab = i
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = *(*int32)(unsafe.Add(b, uint32(R)))
	aP = bf ^ p&255*16843009
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		t = R
		u = ab
		goto c
	}
	aR = R + 4
	ac = ab + -4
	if 3 < uint32(ac) {
		R = aR
		ab = ac
		goto O
	}
	ad = aR
	S = ac
o:
	if S == 0 {
		goto i
	}
	t = ad
	u = S
	goto c
j:
	n = base.B2i32(l != aG)
	h = g
	i = l
	goto b
y:
	F = l + -1
	aH = 0
	aI = base.B2i32(F != aH)
	G = g + 1
	if G&3 == aH {
		n = aI
		h = G
		i = F
		goto b
	}
	if F == 0 {
		n = aI
		h = G
		i = F
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == p&255 {
		t = G
		u = F
		goto c
	}
	H = l + -2
	aJ = 0
	aK = base.B2i32(H != aJ)
	I = g + 2
	if I&3 == aJ {
		n = aK
		h = I
		i = H
		goto b
	}
	if H == 0 {
		n = aK
		h = I
		i = H
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bc == p&255 {
		t = I
		u = H
		goto c
	}
	J = l + -3
	aL = 0
	aM = base.B2i32(J != aL)
	aN = 3
	K = g + aN
	if K&aN == aL {
		n = aM
		h = K
		i = J
		goto b
	}
	if J == 0 {
		n = aM
		h = K
		i = J
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bd == p&255 {
		t = K
		u = J
		goto c
	}
	aO = l + -4
	n = base.B2i32(aO != 0)
	h = g + 4
	i = aO
	goto b
A:
	aT = aS + -1
	if aT != 0 {
		T = T + 1
		aS = aT
		goto z
	}
	goto i
E:
	ah = aV - aW
	goto k
P:
	aj = a0
	goto l
p:
	m.G0 = L + 1024
	goto P
h:
	a0 = 0
	goto p
L:
	*(*int32)(unsafe.Add(b, uint32(L+U))) = d + 1
	U = U + 4
	goto K
N:
	aZ = aa - d
	q = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) < uint32(q) {
		goto h
	}
	N = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == N {
		a0 = q
		goto p
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(y+N))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(q+N))))
	if bk == bl {
		N = N + 1
		goto R
	}
	if q == aZ {
		goto h
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(q+d))))
	bn = *(*int32)(unsafe.Add(b, uint32(L+bm<<2)))
	q = q + bn
	goto Q
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, d, p, e, q, r, s, g, t, h, i, j, u, v, w int32
	var f, x, k, y, z, A, l, B, C, D, n, E int32
	o = m.G0
	b = o - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		h = l1
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if e&65280 == 0 {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = s
c:
	if g&255 != 6 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	i = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = h
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x != 4 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = k
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1463(m, l0, B, l, 1, 0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	if f != b+16 {
		goto i
	}
	n = f
j:
	m.StepsLeft = c - 1
	Fn5095(m, n)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return
d:
	j = b + 16
	m.StepsLeft = c - 1
	u = Fn3454(m, j, b+12, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		f = j
		goto e
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = b + 16
		goto j
	}
a:
	m.StepsLeft = c
	return
k:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 0, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
f:
	m.StepsLeft = c - 1
	y = Fn3447(m, l2, b+8, 2)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = A
	goto g
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, e, p, q, r, g, s, h, i, j, t, u, v int32
	var f, w, x, k, y, z, A, B, l, C int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		h = l1
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if e&65280 == 0 {
		g = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = r
d:
	if g&255 != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = h
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if w == 7 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 6, l2)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	if f != b+16 {
		goto h
	}
	l = f
i:
	m.StepsLeft = c - 1
	Fn5095(m, l)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	j = b + 16
	m.StepsLeft = c - 1
	t = Fn3454(m, j, b+12, 1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = j
		goto f
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = b + 16
		goto i
	}
a:
	m.StepsLeft = c
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
		z = *(*int32)(unsafe.Add(a, _consts[106]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn1476(m, l0, k, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u := m.M
	var d, v, e, w, F, Q, R, x, f, g, b, G, q, H, I, y int32
	var z, r, h, S, T, ak, al, U, V, W, X, i, A, j, B, J int32
	var Y, Z, C, k, l, c, K, s, L, N, D, E, t, n, aa, ab int32
	var am, an, ac, ad, ae, af, ao, o, ag, ah, O, p, ai, aj, P int32
	d = l0
	v = l1
	e = l2
	w = l3
	F = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = e + w
	R = d + v
	x = 0
	f = x
	g = x
	b = x
	G = x
	q = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(R) <= uint32(q) {
		goto i
	}
	H = f
	I = g
	y = b
	z = G
	r = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Q) <= uint32(r) {
		goto k
	}
	h = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = q + h
	if uint32(R) <= uint32(S) {
		goto b
	}
	T = r + h
	if uint32(Q) <= uint32(T) {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(u, uint32(S))))
	al = int32(*(*uint8)(unsafe.Add(u, uint32(T))))
	if ak != al {
		goto b
	}
	h = h + 1
	goto l
m:
	m.StepsLeft = a
	return P + F
i:
	if b != 0 {
		goto n
	}
	P = 0
e:
	goto m
k:
	f = H
	g = I
	b = y
	G = z
	q = q + 1
	goto h
b:
	if uint32(h) <= uint32(y) {
		U = H
		V = I
		W = y
		X = z
		goto o
	}
	U = q - d
	V = r - e
	W = h
	X = z + 1
o:
	H = U
	I = V
	y = W
	z = X
	r = r + 1
	goto j
n:
	if f == 0 {
		p = b
		goto a
	}
	if g == 0 {
		p = b
		goto a
	}
	if uint32(G) < 2 {
		p = b
		goto a
	}
	i = d
	A = f
	j = e
	B = g
	J = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = j + B
	Z = i + A
	C = 0
	k = C
	l = C
	c = C
	K = C
	s = i
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Z) <= uint32(s) {
		goto r
	}
	L = k
	N = l
	D = c
	E = K
	t = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(t) {
		goto t
	}
	n = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = s + n
	if uint32(Z) <= uint32(aa) {
		goto c
	}
	ab = t + n
	if uint32(Y) <= uint32(ab) {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(u, uint32(aa))))
	an = int32(*(*uint8)(unsafe.Add(u, uint32(ab))))
	if am != an {
		goto c
	}
	n = n + 1
	goto u
a:
	ai = b + f
	if uint32(v) <= uint32(ai) {
		P = p
		goto e
	}
	aj = b + g
	if uint32(w) <= uint32(aj) {
		P = p
		goto e
	}
	d = d + f + b
	v = v - ai
	e = e + g + b
	w = w - aj
	F = p + F
	goto g
v:
	p = O + J + b
	goto a
r:
	if c != 0 {
		goto w
	}
	O = 0
f:
	goto v
t:
	k = L
	l = N
	c = D
	K = E
	s = s + 1
	goto q
c:
	if uint32(n) <= uint32(D) {
		ac = L
		ad = N
		ae = D
		af = E
		goto x
	}
	ac = s - i
	ad = t - j
	ae = n
	af = E + 1
x:
	L = ac
	N = ad
	D = ae
	E = af
	t = t + 1
	goto s
w:
	if k == 0 {
		o = c
		goto d
	}
	if l == 0 {
		o = c
		goto d
	}
	if uint32(K) < 2 {
		o = c
		goto d
	}
	m.StepsLeft = a - 1
	ao = Fn1484(m, i, k, j, l)
	u = m.M
	a = m.StepsLeft
	o = ao + c
d:
	ag = c + k
	if uint32(A) <= uint32(ag) {
		O = o
		goto f
	}
	ah = c + l
	if uint32(B) <= uint32(ah) {
		O = o
		goto f
	}
	i = i + k + c
	A = A - ag
	j = j + l + c
	B = B - ah
	J = o + J
	goto p
}
func Fn1506(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, e, v, h, w, f, g, x, i, j, y, z, k, l, n, A int32
	var o, B, C, d, D, c, E, F, G, p, H, I, J, K, q, r int32
	var s, t, L int32
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == 2 {
		goto c
	}
	h = 2
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	q = 1
	r = f
	s = f
	t = f
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, t, 0, s, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 6 {
		goto e
	}
	k = g
f:
	l = l0 + 64
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	A = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	o = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 10 {
		c = l
		goto g
	}
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	D = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if D != 0 {
		goto h
	}
	c = d + 8
g:
	m.StepsLeft = a - 1
	Fn5096(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = c
i:
	m.StepsLeft = a - 1
	H = Fn5426(m, n+16, A)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, 3, H, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	i = e + 12
	j = 1
	m.StepsLeft = a - 1
	y = Fn3453(m, g, i, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		k = i
		goto f
	}
	q = 9
	r = g
	s = 4
	t = j
	goto d
h:
	m.StepsLeft = a - 1
	F = Fn3551(m, d, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	p = d + 8
	goto i
}
func Fn1516(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, n, e, A, f, g, B, o, p, C, D, q, E, d, F int32
	var r, s, G, H, t, h, I, u, v, w, i, j, k, l, J, x int32
	var K, y, L, N, O int32
	z = m.G0
	c = z - 16
	m.G0 = c
	n = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(n) < uint32(e) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	i = f
	j = n
	k = f
	l = f
b:
	m.StepsLeft = a - 1
	Fn3421(m, j, l, 0, i, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	x = 16
	K = *(*int32)(unsafe.Add(b, uint32(t)))
	if h != 0 {
		goto g
	}
	y = 0
h:
	m.StepsLeft = a - 1
	L = Fn1118(m, E+x, K+x, h, y, 0, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -3 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3413(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
e:
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B != 6 {
		goto i
	}
	q = g
j:
	E = *(*int32)(unsafe.Add(b, uint32(q)))
	d = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if F == 6 {
		t = d
		goto k
	}
	r = c + 8
	s = 2
	m.StepsLeft = a - 1
	G = Fn3453(m, d, r, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		v = d
		w = s
		goto d
	}
	t = r
k:
	h = e + -2
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if I&8 == 0 {
		goto f
	}
	if h != 0 {
		goto l
	}
	u = 2
m:
	i = 0
	j = 11
	k = d
	l = u
	goto b
a:
	m.StepsLeft = a
	return
d:
	i = 4
	j = 9
	k = v
	l = w
	goto b
i:
	o = c + 12
	p = 1
	m.StepsLeft = a - 1
	C = Fn3453(m, g, o, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		v = g
		w = p
		goto d
	}
	q = o
	goto j
l:
	u = e
	goto m
g:
	y = l0 + 80
	goto h
}
func Fn1519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, v, j, w, f, g, x, k, l, y, z, n, o, p int32
	var q, A, B, h, d, e, C, r, s, D, E, F, t, G, H, I int32
	var J int64
	_ = H
	u = m.G0
	c = u - 32
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == i {
		goto d
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	n = f
	o = f
	p = i
	q = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d == r {
		goto f
	}
	base.MemoryCopy(m, s, h+16, d)
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(s+d))) = uint8(D)
	if uint32(d) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9193864
	m.StepsLeft = b - 1
	E = Fn1378(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	m.StepsLeft = b - 1
	H = Fn1518(m, c+8, t+16, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = B
	goto c
d:
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	h = k
	goto c
a:
	m.StepsLeft = b
	return
h:
	l = 1
	m.StepsLeft = b - 1
	y = Fn3453(m, g, c+28, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	n = l
	o = 4
	p = 9
	q = g
	goto e
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, r, O, P, l, Q, s, R, t, S, T, u, U, g, n int32
	var V, v, w, o, x, i, j, W, y, X, Y, z, p, A, q, B int32
	var C, D, Z, E, c, d, aa, ab, ac, F, ad, G, ae, H, I, k int32
	var af, ag, h, J, K, ah, ai, aj, ak, al, am, an, L, ao, e int32
	_, _ = ak, am
	N = m.G0
	f = N - 16
	m.G0 = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O + 1
	if r == 10 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 8 {
		e = 0
		goto b
	}
	if l2 != 0 {
		c = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 1 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if s == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 1 {
		c = l1
		goto a
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(t)+228))
	if S != 0 {
		c = l1
		goto a
	}
	T = 0
	u = t + 40
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(U)+264))
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(n+(V|v)<<2)))
	if w == -1 {
		goto d
	}
	o = n + w
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == g {
		q = o
		goto e
	}
	i = o
	j = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if W != v {
		goto c
	}
	if j == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != X {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn7207(m, j+16, g+16, y)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		q = i
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto d
	}
	p = n + z
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != g {
		i = p
		j = A
		goto k
	}
	q = p
e:
	B = q
l:
	if B != 0 {
		c = l1
		goto a
	}
	e = T
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aa&4 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) <= uint32(d) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ac + d<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		h = F
		goto g
	}
f:
	h = 0
g:
	if h == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 10 {
		goto o
	}
	e = J
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Z == D {
		goto p
	}
	E = l1
q:
	c = E
	goto a
d:
	B = 0
	goto l
p:
	E = C + D
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	m.StepsLeft = b - 1
	ak = Fn5239(m, l0, d, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn5239(m, l0, d+1, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
	e = 0
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ae|d)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto f
	}
	k = G + I
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if af != d {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ag == 0 {
		h = k
		goto g
	}
s:
	H = k + 12
	goto r
o:
	K = -1
	if J == K {
		e = K
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah + -1
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ai
	goto b
h:
	m.StepsLeft = b
	return 0
}
func Fn1559(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, p, q, d, g, r, s, E, h, F, G, e, t, i, u int32
	var v, H, j, f, w, k, x, l, I, n, J, y, K, o, z, A int32
	var B, L, C, N int32
	D = m.G0
	c = D - 32
	m.G0 = c
	p = c + 31
	if -1 < l1 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l1
	g = c + 30
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	E = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(E)
	h = g + -1
	if 9 < uint32(d) {
		d = s
		g = h
		goto b
	}
	F = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(F)
	j = h
c:
	f = p - j
	w = f + 3
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		n = w
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(I) {
		o = k
		z = x
		A = l
		goto e
	}
	n = l
d:
	m.StepsLeft = a - 1
	Fn5447(m, l0, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = K
	A = n
e:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = A
	B = o + z
	L = 14953
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(L)
	C = B + 18
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, C, j, f)
g:
	N = 59
	*(*uint8)(unsafe.Add(b, uint32(C+f))) = uint8(N)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(G)
	e = l1
	t = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t + -1
	u = 10
	v = base.I32_div_u_s(e, u)
	H = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(H)
	if 9 < uint32(e) {
		e = v
		t = i
		goto h
	}
	j = i
	goto c
f:
	m.StepsLeft = a
	return
}
func Fn1572(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, j, q, f, e, g, h, r, c, k, s, l, t, u, d int32
	var n, v, o, w, x, y int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5251(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, j)
	b = m.M
	a = m.StepsLeft
g:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	e = f
	g = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(r) <= uint32(g) {
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(h+e)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	l = s + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(u+e+4)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	o = v + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
c:
	e = e + 8
	g = g + 1
	goto h
d:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(y)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	if l1 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7239(m, h)
	b = m.M
	a = m.StepsLeft
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto d
j:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, l, u, v, k, c, w, h, x, y, n, z, A, e, q int32
	var B, r, C, d, D, i, o, E, F, f, s, G, t, H, g int32
	p = 9205040
	if l2 != 0 {
		g = p
		goto a
	}
	if l0 == 0 {
		goto f
	}
	j = 0
	if l0 == j {
		k = j
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn5198(m, 11246732, l0)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		k = j
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if u != 13 {
		k = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	k = v
c:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return g
f:
	switch l1 {
	case 0, 1:
		g = p
		goto a
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	g = 0
	goto a
h:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7235369726244254305
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if d == i {
		f = i
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5198(m, 11246732, d)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		f = i
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E != 13 {
		f = i
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	f = F
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		g = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		g = f
		goto a
	}
	if s&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	c = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(h)
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = y
	if c == h {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn5198(m, 11246732, c)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		e = h
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if z != 13 {
		e = h
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	e = A
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		g = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	r = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		g = e
		goto a
	}
	if q&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b
	return e
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return f
}
func Fn1673(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, h, y, d, e, z, A, i, B, C, f, D, j, k int32
	var E, F, G, l, n, H, o, I, J, K, L, p, g, q, r, s int32
	var t, u, v, N int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == 2 {
		goto d
	}
	h = 2
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	s = 1
	t = d
	u = d
	v = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, s, u, 0, t, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
h:
	f = l0 + 64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 6 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	l = j
j:
	m.StepsLeft = b - 1
	n = Fn1669(m, l, 9205040)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	g = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto f
a:
	m.StepsLeft = b
	return
c:
	s = 9
	t = 4
	u = q
	v = r
	goto e
g:
	i = 1
	m.StepsLeft = b - 1
	B = Fn3453(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		q = i
		r = e
		goto c
	}
	goto h
i:
	k = 2
	m.StepsLeft = b - 1
	E = Fn3453(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		q = k
		r = f
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = G
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		g = 3
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	K = m.T0[o].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	p = 2
m:
	g = p
	goto b
l:
	p = 3
	goto m
}
func Fn1753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, U, d, y, V, W, l, n, X, z, o, A int32
	var f, g, Y, B, Z, aa, C, p, D, q, r, ab, E, ac, F, G int32
	var h, e, H, ad, ae, s, t, af, I, u, J, i, j, ag, K, ah int32
	var ai, L, v, N, w, x, aj, ak, O, al, am, an, ao, ap, aq, ar int32
	var as, P, at, k int32
	_, _, _ = V, ad, an
	Q = m.G0
	c = Q - 64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 60
	m.StepsLeft = b - 1
	S = Fn3462(m, R, 8523688, c+48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto j
	}
	U = 11249224
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		l = y
		goto k
	}
	m.StepsLeft = b - 1
	V = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = W
k:
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	X = *(*int32)(unsafe.Add(a, _consts[111]))
	z = *(*int32)(unsafe.Add(a, uint32(n+(X|l)<<2)))
	if z == -1 {
		goto e
	}
	o = n + z
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A == d {
		q = o
		goto f
	}
	f = o
	g = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y != l {
		goto b
	}
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != Z {
		goto b
	}
	m.StepsLeft = b - 1
	aa = Fn7207(m, g+16, d+16, B)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		q = f
		goto f
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == -1 {
		goto e
	}
	p = n + C
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D != d {
		f = p
		g = D
		goto l
	}
	q = p
f:
	r = q
m:
	if r != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 16
	E = 2
	m.StepsLeft = b - 1
	Fn6840(m, 0, E, 8482564, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = E
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
j:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	if G != 0 {
		goto o
	}
	h = 11249224
p:
	if h == U {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		s = H
		goto r
	}
	m.StepsLeft = b - 1
	ad = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = ae
r:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(t+(af|s)<<2)))
	if I == -1 {
		goto g
	}
	u = t + I
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == e {
		w = u
		goto h
	}
	i = u
	j = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s {
		goto d
	}
	if j == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != ah {
		goto d
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, j+16, e+16, K)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		w = i
		goto h
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto g
	}
	v = t + L
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N != e {
		i = v
		j = N
		goto s
	}
	w = v
h:
	x = w
t:
	if x == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj != F {
		goto i
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + O
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8482604, c+O)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = 3
	goto c
e:
	r = 0
	goto m
i:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	an = Fn2960(m, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aq = Fn2958(m, ap, F)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		k = 3
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 16
	P = 2
	m.StepsLeft = b - 1
	Fn6840(m, 0, P, 8442132, c+32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = P
	goto c
o:
	h = G
	goto p
g:
	x = 0
	goto t
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, f, g, h, d, e, o, i, p, q, r, s, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a - 1
	l = Fn1790(m, l0, l3, c+12, l4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	j = -1
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
c:
	f = l1 & 65535
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if o == 1 {
		i = 8
		p = (f<<(uint(i)%32) | int32(uint32(f)>>(uint(i)%32))) & 65535
		*(*uint16)(unsafe.Add(b, uint32(e)+2)) = uint16(p)
		*(*int32)(unsafe.Add(b, _consts[4])) = 52
	}
	d = d + 4
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn1789(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = -1
	goto d
f:
	if l5 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = h
g:
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn1793(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = q
	goto b
}
func Fn1869(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	a = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(a) < uint32(l1) {
		goto c
	}
	c = 1
a:
	m.StepsLeft = d
	return c
c:
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
	default:
		c = b
		goto a
	case 4:
		goto d
	}
e:
	a = f + 1
	goto b
d:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto e
	default:
		c = b
		goto a
	}
}
func Fn1914(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	a = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(a) < uint32(l1) {
		goto c
	}
	c = 1
a:
	m.StepsLeft = d
	return c
c:
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
	default:
		c = b
		goto a
	case 4:
		goto d
	}
e:
	a = f + 1
	goto b
d:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto e
	default:
		c = b
		goto a
	}
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var a, g, c, h, i, j, f, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l1 == 0 {
		b = a
		goto a
	}
	if l2 != 1 {
		goto b
	}
	if uint32(l1) <= uint32(l0) {
		b = a
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if g != 47 {
		b = a
		goto a
	}
b:
	c = l0
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(c) < uint32(l1) {
		goto d
	}
	b = 1
a:
	m.StepsLeft = d
	return b
d:
	h = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch h + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = c
	default:
		b = a
		goto a
	case 4:
		goto e
	}
f:
	c = f + 1
	goto c
e:
	if l1-c < 3 {
		b = a
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(c)+1)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(c)+2)))
	switch j + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = c + 2
		goto f
	default:
		b = a
		goto a
	}
}
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	a = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(a) < uint32(l1) {
		goto c
	}
	c = 1
a:
	m.StepsLeft = d
	return c
c:
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
	default:
		c = b
		goto a
	case 4:
		goto d
	}
e:
	a = f + 1
	goto b
d:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto e
	default:
		c = b
		goto a
	}
}
func Fn1923(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	a = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(a) < uint32(l1) {
		goto c
	}
	c = 1
a:
	m.StepsLeft = d
	return c
c:
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
	default:
		c = b
		goto a
	case 4:
		goto d
	}
e:
	a = f + 1
	goto b
d:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto e
	default:
		c = b
		goto a
	}
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, g, b, h, x, y, e, f, z, c, i, n, j, o, A, B int32
	var C, D, k, E, p, F, q, r, s, G, t, H, u, l, I, J int32
	var K, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = w
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(g) < uint32(l2) {
		goto f
	}
	m.StepsLeft = d
	return 0
g:
	m.StepsLeft = d
	return 15
f:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if 127 < uint32(b) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(b)
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	g = v
	goto e
c:
	goto g
h:
	if 194727 < uint32(b) {
		c = 65535
		goto a
	}
	if 65517 < uint32(b) {
		goto i
	}
	if 939 <= uint32(b+-167) {
		goto j
	}
	e = -334
	f = 10776912
b:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1+e))))
	c = z
a:
	i = c & 65535
	if i != 65535 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto l
	}
	m.StepsLeft = d
	return 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(k+2) {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 65535
	r = 157
	s = base.I32_div_u_s(i&q, r)
	G = s + -127
	*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(G)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t + H
	l = i - s*r
	if 62 < uint32(l&q) {
		goto m
	}
	I = l | 64
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	goto d
i:
	if uint32(b) < 131210 {
		c = 65535
		goto a
	}
	if 172369 <= uint32(b) {
		goto n
	}
	e = -262420
	f = 10847168
	goto b
j:
	if uint32(b) < 8211 {
		c = 65535
		goto a
	}
	if !(40882 <= uint32(b)) {
		e = -16422
		f = 10778800
		goto b
	}
	if uint32(b) <= 64011 {
		c = 65535
		goto a
	}
	e = -128024
	f = 10844144
	goto b
n:
	if uint32(b) < 194708 {
		c = 65535
		goto a
	}
	if b == 194727 {
		c = 65535
		goto a
	}
	e = -389416
	f = 10929488
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) < uint32(j+o) {
		goto c
	}
	if j == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, B+o, n, j)
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + D
	goto d
m:
	J = l + 98
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(J)
	goto d
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, k, c, l, v, n, w, o, x, p, y, b, g, h, z int32
	var e, i, q, r, s, t, A, u, B, f int32
	d = l3
	if 127 < uint32(d) {
		goto d
	}
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + j
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	f = j
a:
	return base.I32_extend8_s(f)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 8254 {
		goto e
	}
	if d == 165 {
		l = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + l
		v = 92
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
		f = l
		goto a
	}
	if uint32(c+2) <= uint32(l2) {
		goto f
	}
	f = 254
	goto a
e:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + n
	w = 126
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	f = n
	goto a
f:
	if 62 < uint32(d+-65377) {
		goto g
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + o
	x = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
	y = d + 64
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(y)
h:
	f = 2
	goto a
g:
	if d == 8722 {
		goto i
	}
	b = d
j:
	if 65510 < uint32(b) {
		e = 65535
		goto b
	}
	if 13261 < uint32(b) {
		goto k
	}
	if 939 <= uint32(b+-167) {
		goto l
	}
	g = -334
	h = 11100128
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h+b<<1+g))))
	e = z
b:
	i = e & 65535
	if i == 65535 {
		f = 255
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + q
	r = 94
	s = base.I32_div_u_s(i&65535, r)
	t = -95
	A = s + t
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + q
	B = i - s*r + t
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(B)
	goto h
i:
	b = 65293
	goto j
k:
	if uint32(b) < 19968 {
		e = 65535
		goto b
	}
	if 40865 <= uint32(b) {
		goto m
	}
	g = -39936
	h = 11112128
	goto c
l:
	if uint32(b) <= 8207 {
		e = 65535
		goto b
	}
	g = -16416
	h = 11102016
	goto c
m:
	if uint32(b) < 63785 {
		e = 65535
		goto b
	}
	if b == 65510 {
		e = 65535
		goto b
	}
	g = -127570
	h = 11153936
	goto c
}
func Fn2180(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var j, a, d, k, c, n, o, l, p, q, i, r, s, h, e, f int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = j + -1
	d = 1
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(a+1) <= uint32(l1) {
		goto e
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = k & 255
	if -1 < k {
		e = c
		f = a
		goto a
	}
	if c&224 != 192 {
		goto f
	}
	if d < 2 {
		h = a
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	e = c<<6&1984 | n&127
	f = a
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = g
	return e
b:
	e = 2097151
	f = h
	goto a
e:
	h = a + 1
	goto b
c:
	e = 2097151
	f = j + -4
	goto a
f:
	if c&240 != 224 {
		goto g
	}
	if d < 3 {
		h = a
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	l = 127
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	e = o&l<<6 | c<<12&61440 | p&l
	f = a
	goto a
g:
	if c&248 != 240 {
		goto h
	}
	if d < 4 {
		h = a
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	i = 127
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	e = q&i<<12 | c<<18&1835008 | r&i<<6 | s&i
	f = a
	goto a
h:
	if base.B2i32(3 < d) == 0 {
		a = a + -1
		d = d + 1
		goto d
	}
	goto c
	goto c
}
func Fn2213(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, h, i, d, a int32
	if 1114110 < uint32(l0) {
		a = 9370640
		goto b
	}
	if 205743 < uint32(l0) {
		goto c
	}
	if 83526 < uint32(l0) {
		goto d
	}
	if 57344 < uint32(l0) {
		goto e
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[113]))))
	return e<<2 + 9370640
b:
	return a
a:
	a = 9370640
	goto b
c:
	if uint32(l0) < 917505 {
		goto a
	}
	if 983040 < uint32(l0) {
		goto f
	}
	if 917999 < uint32(l0) {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[114]))))
	return i<<2 + 9370640
d:
	if uint32(l0) < 90368 {
		goto a
	}
	if 101640 < uint32(l0) {
		goto h
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[115]))))
	return g<<2 + 9370640
e:
	if uint32(l0) < 63743 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[116]))))
	return f<<2 + 9370640
h:
	if uint32(l0) < 110576 {
		goto a
	}
	c = 2
	h = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(c)%32))+uint32(_consts[117])))
	return h<<(uint(c)%32) + 9370640
f:
	if uint32(l0) < 1048573 {
		goto a
	}
	d = 9370864
	if uint32(l0) < 1048577 {
		a = d
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		a = d
		goto b
	}
	goto a
g:
	if l0 != 983040 {
		goto a
	}
	a = 9370864
	goto b
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, g, h, u, d, H, v, k, w, l, I, J, K, L, e int32
	var N, O, i, n, c, o, P, p, x, Q, y, z, R, q, r, S int32
	var A, s, B, T, C, U, j, D, E, V, F, W, G int32
	if l3 != 0 {
		G = l3
		goto d
	}
	t = l0 + l1<<2
	f = l0
	g = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(f) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if 128 <= uint32(h) {
		goto i
	}
	d = 1
a:
	if d != 0 {
		goto j
	}
	m.StepsLeft = b
	return 12
d:
	m.StepsLeft = b
	return G
h:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	if uint32(H+g+2) <= uint32(v) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	w = 2
	l = g + (v-k)<<(uint(w)%32) + w
	if k != l2 {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn1958(m, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	e = I
m:
	if e != 0 {
		goto n
	}
	m.StepsLeft = b
	return 2
j:
	f = f + 4
	g = g + d
	goto g
i:
	if !(2048 <= uint32(h)) {
		d = 2
		goto a
	}
	if !(65536 <= uint32(h)) {
		d = 3
		goto a
	}
	if uint32(h) < 1114112 {
		goto o
	}
	u = 0
p:
	d = u
	goto a
o:
	u = 4
	goto p
e:
	i = l0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(i) {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if 127 < uint32(c) {
		goto s
	}
	j = c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = D + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
f:
	i = i + 4
	goto q
k:
	m.StepsLeft = b - 1
	K = Fn1959(m, k, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		e = K
		goto m
	}
l:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1]))) = e + l
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = e
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = e + (O - N)
	goto e
r:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = E + 1
	V = 46
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(V)
	F = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(F)
	G = F
	goto d
c:
	goto f
s:
	if 2047 < uint32(c) {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	if uint32(n) < uint32(o+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = o + 1
	P = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(P)
	j = c&63 | -128
	goto b
t:
	if 65535 < uint32(c) {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	if uint32(n) < uint32(p+3) {
		goto c
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = p + x
	Q = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Q)
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = y + x
	z = 63
	R = int32(uint32(c)>>6)&z | 128
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	j = c&z | -128
	goto b
u:
	if !(uint32(c) <= 1114111) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	if uint32(n) < uint32(q+4) {
		goto c
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = q + r
	S = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(S)
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = A + r
	s = 63
	B = 128
	T = int32(uint32(c)>>12)&s | B
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118]))) = C + r
	U = int32(uint32(c)>>6)&s | B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	j = c&s | -128
	goto b
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, c, e, x, g, y, z, o, l, p, A, B, q, n, C int32
	var D, E, r, F, G, h, H, I, i, j, J, K, s, t, L, u int32
	var v, N, w, d int32
	_ = B
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = 3
	c = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l4) <= uint32(c) {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e == 92 {
		goto g
	}
	if e != 47 {
		goto e
	}
d:
	if uint32(0-f) < 4294967294 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(k) <= uint32(l) {
		goto h
	}
	m.StepsLeft = b - 1
	p = Fn2269(m, l0, l, l^-1+k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	if p != 0 {
		d = p
		goto a
	}
h:
	B = base.B2i32(uint32(c) < uint32(l4))
	if uint32(c) < uint32(l4) {
		goto j
	}
	q = l4 + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if uint32(c) < uint32(l4) {
		goto l
	}
	n = l4
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if f != 1 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != 7 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(E) < 3 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 25 < uint32((F&223+-65)&255) {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if G == 58 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = H + -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = h + I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(h) {
		s = i
		goto p
	}
	j = i + -1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J != 47 {
		i = j
		goto o
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(K)
	s = j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s - h
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
e:
	if l5 == 0 {
		goto q
	}
	if base.B2i32(e == 63)|base.B2i32(e == 35) != 0 {
		goto d
	}
q:
	if e == 46 {
		o = c
		goto r
	}
	g = 0
	if e != 37 {
		d = g
		goto a
	}
	if uint32(l4) < uint32(c+3) {
		d = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if y != 50 {
		d = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if z|32 != 101 {
		d = g
		goto a
	}
	o = c + 2
r:
	f = f + -1
	c = o + 1
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 1 {
		goto d
	}
	goto e
i:
	m.StepsLeft = b
	return 0
j:
	q = c
	goto k
l:
	n = c + 1
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if t == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = t + -1
	v = L + u
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N != 47 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	d = w
	goto a
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, b, d, r, s, t, k, u, l, v, h, w, n, x, y, i int32
	var o, p, z, j, g, A, B, q, e int32
	f = 3
	b = l1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 92 {
		goto i
	}
	if d != 47 {
		goto d
	}
c:
	if uint32(0-f) < 4294967294 {
		e = l1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 7 {
		goto e
	}
	l = 1
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	if v != l {
		goto e
	}
	h = l3 + 1
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	n = 0
	if uint32(w+-1-h) < 2 {
		i = n
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((x&223+-65)&255) {
		i = n
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = base.B2i32(y == 58)
f:
	if i != 0 {
		goto b
	}
	if f == 1 {
		p = l
		goto g
	}
b:
	e = b
a:
	m.StepsLeft = c
	return e
d:
	if l7 == 0 {
		goto j
	}
	if base.B2i32(d == 63)|base.B2i32(d == 35) != 0 {
		goto c
	}
j:
	if d == 46 {
		k = b
		goto k
	}
	if d != 37 {
		e = l1
		goto a
	}
	if uint32(l2) < uint32(b+3) {
		e = l1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s != 50 {
		e = l1
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t|32 != 101 {
		e = l1
		goto a
	}
	k = b + 2
k:
	f = f + -1
	b = k + 1
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 1 {
		goto c
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = p + -1
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = z
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = j + -1
	if uint32(g) <= uint32(l3) {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+-2))))
	if A != 47 {
		j = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	q = g
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	goto b
e:
	if f != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o == 0 {
		goto b
	}
	p = o
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = B
	goto n
}
func Fn2349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, s, h, t, u, v, i, w, x, y, e int32
	var j, f, z, k, l, A, n, B, g, C, D, E, F, G, H, I int32
	var J, K int32
	_ = w
	o = m.G0
	c = o - 32
	m.G0 = c
	if l5 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if p == 0 {
		e = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429888, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if l3 == f {
		k = f
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = z
e:
	l = 16
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l6 != 0 {
		goto f
	}
	n = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+l, A, k, n, l4^1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	if l4 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if u&16 != 0 {
		i = h
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = v
j:
	m.StepsLeft = b - 1
	w = Fn3473(m, l1, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = y
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	H = Fn2350(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	n = c + l
	goto g
i:
	m.StepsLeft = b - 1
	E = Fn2350(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(e+-4))) = g
	goto b
}
func Fn2365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, s, Q, t, R, k, l, u, v, S, T, U, V, n, c int32
	var W, e, X, h, Y, i, Z, j, aa, o, f, w, x, y, z, p int32
	var A, B, C, q, D, E, ab, g, F, G, H, I, J, K, ac, ad int32
	var L, N, O, ae, af, r, ag, ah, ai, aj int32
	_ = ai
	P = m.G0
	d = P - 32
	m.G0 = d
	s = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == s {
		goto g
	}
	t = 1
	m.StepsLeft = b - 1
	Fn3420(m, t, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	H = k
	I = s
	J = k
	K = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, I, K, 0, H, J)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	r = m.T0[af].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ah = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	m.StepsLeft = b - 1
	ai = Fn1930(m, ah, d+8, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto j
	}
	L = 262
k:
	N = L
	goto e
l:
	N = 1
	goto e
g:
	l = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto m
	}
	v = 1
	if u == v {
		n = 0
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn3453(m, l, d+28, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		G = v
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = U
o:
	if c == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X != 0 {
		goto p
	}
	F = e - e
q:
	if W == F {
		goto i
	}
	G = 1
n:
	H = 17
	I = 9
	J = l
	K = G
	goto h
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	c = n
	goto o
m:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	n = V
	goto f
c:
	F = g - e
	goto q
b:
	w = f + -5
	x = f + -4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto r
	}
	C = z
	q = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		C = E
		q = q + D
		goto s
	}
	g = E
	goto c
p:
	h = c + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		g = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z == 0 {
		g = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa == 0 {
		g = j
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		g = o
		goto c
	}
	f = o
	goto b
j:
	L = 6
	goto k
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, e, n, o, g, h, p, q, r, s, t, u, i, v int32
	var f, w, j, x, y, k int32
	_, _ = q, x
	d = 0
	l = m.G0
	c = l - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn2428(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8430553, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2348(m, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	f = 0
	if e == f {
		k = f
		goto e
	}
	j = f
f:
	m.StepsLeft = a - 1
	x = Fn2924(m, e, 3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = j
e:
	m.G0 = c + 592
	m.StepsLeft = a
	return k
g:
	m.StepsLeft = a - 1
	Fn2348(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 1
	goto f
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+588))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if h != 0 {
		goto h
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8431282, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h + 16
	m.StepsLeft = a - 1
	q = Fn2942(m, e, 8581073, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn2429(m, e, c+64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 4294967195 < uint32(s+-300) {
		goto g
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 64
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8434323, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, e, n, o, g, h, p, q, r, s, t, u, i, v int32
	var f, w, j, x, y, k int32
	_, _ = q, x
	d = 0
	l = m.G0
	c = l - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn2428(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8430553, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2348(m, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	f = 0
	if e == f {
		k = f
		goto e
	}
	j = f
f:
	m.StepsLeft = a - 1
	x = Fn2924(m, e, 3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = j
e:
	m.G0 = c + 592
	m.StepsLeft = a
	return k
g:
	m.StepsLeft = a - 1
	Fn2348(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 1
	goto f
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+588))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if h != 0 {
		goto h
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8431282, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h + 16
	m.StepsLeft = a - 1
	q = Fn2942(m, e, 8581092, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn2429(m, e, c+64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 4294967195 < uint32(s+-300) {
		goto g
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 64
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, e, l, d, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_ = B
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 11159660
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 11163756 <= uint32(e) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	n = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f < 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn3476(m, c, 8392762, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn3478(m, c, 8439950, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn3482(m, c, 8469330, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8423074, 7, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d)+24)))
	m.StepsLeft = a - 1
	B = Fn5232(m, y, z, A, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(b, uint32(d)+12))
		d = D
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	e = e + 4
	goto e
h:
	m.StepsLeft = a - 1
	Fn3479(m, c, 8392762, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2515(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, D, p, E, h, q, F, r, s, t, u, G, c, v, H, w int32
	var I, x, i, j, k, d, J, y, K, z, e, l, n, f, L, A int32
	var N, O, B, C, g int32
	o = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == o {
		goto d
	}
	p = 1
	m.StepsLeft = a - 1
	Fn3420(m, p, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = 0
	r = h
	s = o
	t = h
	u = h
e:
	m.StepsLeft = a - 1
	Fn3421(m, s, r, 0, u, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	c = *(*int32)(unsafe.Add(b, uint32(q)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if v == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if H&4 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if w == v {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	x = 0
	i = w << 4
	j = x
	k = I
	d = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if J == 0 {
		y = d
		goto i
	}
	if j != d {
		goto j
	}
	y = d + 1
i:
	i = i + -16
	j = j + 1
	k = k + 16
	d = y
	goto h
d:
	q = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto f
	}
	r = 1
	s = 9
	t = q
	u = 6
	goto e
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
a:
	g = 3
	goto b
j:
	g = 2
	goto b
g:
	K = *(*int32)(unsafe.Add(b, uint32(c)+20))
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = z + 20
	l = z
	n = K * 24
	f = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	if L == 0 {
		B = f
		goto l
	}
	A = 2
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	if N != 0 {
		g = A
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(e+-4)))
	if O != f {
		g = A
		goto b
	}
	B = f + 1
l:
	C = 24
	e = e + C
	l = l + C
	n = n + -24
	f = B
	goto k
}
func Fn2554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, j, k, A, d, l, B, f, C, n, o, D, g, p, E int32
	var q, F, G, e, r, H, s, t, I, u, v, w, J, K, L, N int32
	var x, h, O, y, i int32
	z = m.G0
	c = z - 32
	m.G0 = c
	if l0 == 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 10 {
		d = l0
		l = j
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	d = k + 8
	l = A
g:
	switch l&255 + -4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		u = d
		v = s
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = I
j:
	w = v & 255
	switch w {
	case 0:
		x = 8464064
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	N = Fn3416(m, w)
	a = m.M
	b = m.StepsLeft
	h = N
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn5355(m, 8403937, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	i = -1
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
f:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[120]))) = uint8(y)
	i = y
	goto e
a:
	r = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121]))) = e
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = uint8(H)
	i = 0
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	f = Fn190(m, B, c+28)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == 0 {
		e = f
		goto a
	}
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n + o
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8435481, c+o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p&64 != 0 {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	q = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = f
		goto a
	}
	if p&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
b:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = f
	goto a
d:
	h = x
	goto c
l:
	x = 8477836
	goto d
k:
	h = 8481809
	goto c
m:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = L + 16
	goto c
}
func Fn2591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if k == 0 {
		f = c
		goto a
	}
	if k != 10 {
		l = e
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	l = u + 8
f:
	v = *(*int32)(unsafe.Add(b, _consts[122]))
	w = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a - 1
	n = Fn4849(m, l, 8462775, v, w)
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
	y = Fn562(m, n, 536870915, g+12, 1)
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
	if uint32(p) <= uint32(h) {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if A != d {
		h = h + 4
		goto g
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d <= B {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
i:
	f = c + 1
a:
	e = e + (r<<1&8 ^ 24)
	i = i + -1
	c = f
	goto d
e:
	m.G0 = g + 16
	m.StepsLeft = a
	return base.B2i32(c != 0)
b:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(p))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = o + 1
	goto c
}
func Fn2611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, l, x, d, n, y, e, z, A, B, C, D, o, p int32
	var q, r, E, F, f, g, s, G, H, I, t, J, K, u, h, i int32
	var j, k, L int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto e
	}
	l = 2
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	h = d
	i = 1
	j = d
	k = d
b:
	m.StepsLeft = b - 1
	Fn3421(m, i, j, 0, k, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	n = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 9 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, _consts[122]))
	if z == A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if B == C {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	h = n
	i = q
	j = o
	k = r
	goto b
a:
	m.StepsLeft = b
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F + -2 {
	case 0:
		goto l
	case 1:
		f = 1
		goto d
	default:
	}
	g = 2
	s = l0 + 64
	m.StepsLeft = b - 1
	G = Fn3443(m, s, c+15, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		h = s
		i = 9
		j = g
		k = g
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	t = I
m:
	m.StepsLeft = b - 1
	J = Fn2933(m, E, 1, t&255, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto f
h:
	q = o
	goto i
j:
	r = 0
	goto k
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	t = f
	goto m
l:
	f = 0
	goto d
n:
	u = 2
	goto o
}
func Fn2620(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, i, E, j, F, e, k, G, f, H, I, J, K, L, l int32
	var n, o, p, q, r, s, t, N, u, g, v, O, P, w, x, Q int32
	var R, y, S, T, U, V, c, z, A, W, X, h, Y, B, C int32
	_ = S
	D = m.G0
	d = D - 16
	m.G0 = d
	i = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == i {
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	q = e
	r = e
	s = i
	t = e
g:
	m.StepsLeft = b - 1
	Fn3421(m, s, q, 0, r, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	u = 536870915
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = 0
	m.StepsLeft = b - 1
	O = Fn562(m, g, u, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		y = u
		goto e
	}
	w = 536870913
	x = 0
	m.StepsLeft = b - 1
	Q = Fn562(m, g, w, x, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		y = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	k = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 9 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	if H == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	if J == K {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	if n != 0 {
		goto i
	}
	o = 9
j:
	if n != 0 {
		goto k
	}
	p = 14
l:
	q = l
	r = p
	s = o
	t = k
	goto g
a:
	m.StepsLeft = b
	return
i:
	o = l
	goto j
k:
	p = 0
	goto l
e:
	m.StepsLeft = b - 1
	S = Fn562(m, g, y, d+12, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = m.G0
	c = V - 32
	m.G0 = c
	m.StepsLeft = b - 1
	z = Fn6952(m, U, c+8)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		h = z
		goto b
	}
	A = 59
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W != 2 {
		h = A
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&36 != 0 {
		h = A
		goto b
	}
	B = 1
m:
	m.G0 = c + 32
	if B != 0 {
		goto n
	}
	C = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto c
b:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = h
	B = Y
	goto m
n:
	C = 3
	goto o
}
func Fn2621(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, l, x, d, n, y, e, z, A, B, C, D, o, p int32
	var q, r, f, E, F, s, t, G, H, g, h, i, j, I, J, k int32
	var K, L, N, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto f
	}
	l = 2
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	g = d
	h = d
	i = 1
	j = d
b:
	m.StepsLeft = b - 1
	Fn3421(m, i, g, 0, h, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if uint32(k) < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8523732, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = J
	goto d
f:
	n = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 9 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, _consts[122]))
	if z == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if B == C {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if p != 0 {
		goto j
	}
	q = 9
k:
	if p != 0 {
		goto l
	}
	r = 14
m:
	g = o
	h = r
	i = q
	j = n
	goto b
a:
	m.StepsLeft = b
	return
e:
	f = l0 + 64
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	k = s
	goto d
j:
	q = o
	goto k
l:
	r = 0
	goto m
n:
	t = 2
	m.StepsLeft = b - 1
	G = Fn3446(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	g = t
	h = 0
	i = 9
	j = f
	goto b
g:
	m.StepsLeft = b - 1
	L = Fn708(m, E, k)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto o
	}
	u = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto c
o:
	u = 2
	goto p
}
func Fn2634(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, l, x, n, y, g, h, z, A, o, B, C, p, q, r int32
	var s, D, t, i, j, k, E, d, F, e, G, f, H, u, v, I int32
	var J, K, L, N int32
	_ = L
	w = m.G0
	c = w - 16
	m.G0 = c
	l = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == l {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	p = g
	q = g
	r = l
	s = g
g:
	m.StepsLeft = b - 1
	Fn3421(m, r, p, 0, q, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	t = 11252760
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i != 0 {
		goto i
	}
	d = 0
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn252(m, F, d, 512)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if u&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&128 == 0 {
		goto j
	}
	if v&15 != 8 {
		goto k
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K != 11 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn4814(m, l1, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto d
a:
	m.StepsLeft = b
	return
l:
	o = 1
	m.StepsLeft = b - 1
	B = Fn3453(m, h, c+12, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	p = o
	q = 4
	r = 9
	s = h
	goto g
i:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 1 {
		d = k
		goto e
	}
	if k != 0 {
		d = k
		goto e
	}
m:
	t = i + 32
	goto h
k:
	m.StepsLeft = b - 1
	Fn5099(m, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2635(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, q, P, r, Q, k, l, R, s, S, T, t, u, v, w int32
	var U, x, y, z, A, V, W, X, h, Y, i, Z, B, j, aa, n int32
	var d, C, D, E, F, o, G, H, I, p, J, K, ab, f, e, g int32
	var ac, L, N, ad int32
	O = m.G0
	c = O - 48
	m.G0 = c
	q = 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P == q {
		goto g
	}
	r = 1
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	t = k
	u = q
	v = k
	w = k
h:
	m.StepsLeft = a - 1
	Fn3421(m, u, v, 0, t, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return
e:
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if z == 4 {
		goto i
	}
	if z == 16 {
		A = 2
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
g:
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R != 6 {
		goto j
	}
	x = l
	goto e
a:
	m.StepsLeft = a
	return
j:
	s = 1
	m.StepsLeft = a - 1
	S = Fn3453(m, l, c, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		x = c
		goto e
	}
	t = 4
	u = 9
	v = s
	w = l
	goto h
f:
	m.StepsLeft = a - 1
	V = Fn7051(m, A, y+16, c, 40)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
i:
	A = 1
	goto f
k:
	if c&3 == 0 {
		d = c
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if X != 0 {
		goto l
	}
	e = c - c
m:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	L = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	N = g + 16
	if e == L {
		goto n
	}
	base.MemoryCopy(m, N, c, e)
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ad = 0
	*(*uint8)(unsafe.Add(b, uint32(N+e))) = uint8(ad)
	goto d
c:
	e = f - c
	goto m
b:
	C = d + -5
	D = d + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	o = D + E
	G = *(*int32)(unsafe.Add(b, uint32(o)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = o
		goto o
	}
	I = F
	p = o
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ab != 0 {
		I = K
		p = p + J
		goto p
	}
	f = K
	goto c
l:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Z == 0 {
		f = i
		goto c
	}
	B = 3
	j = c + B
	if j&B == 0 {
		d = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aa == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	d = n
	goto b
}
func Fn2788(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, r, d, s, e, t, f, u, g int32
	var v, h, w, i, x, y int32
	_ = x
	j = m.G0
	c = j - 16384
	m.G0 = c
	m.StepsLeft = a - 1
	Fn134(m, 11248812)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[124]))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[124])) = 0
b:
	d = *(*int32)(unsafe.Add(b, _consts[125]))
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[125])) = 0
d:
	e = *(*int32)(unsafe.Add(b, _consts[126]))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[126])) = 0
e:
	f = *(*int32)(unsafe.Add(b, _consts[127]))
	if f == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = 0
f:
	g = *(*int32)(unsafe.Add(b, _consts[128]))
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(b, _consts[129]))
	if h == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	i = *(*int32)(unsafe.Add(b, _consts[130]))
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	x = m.T0[i].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	m.G0 = c + 16384
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[131]))
	if o == n {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if p&255 != 0 {
		goto b
	}
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn2782(m, c, 16384)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 16384 {
		goto j
	}
	goto b
	goto b
}
func Fn2800(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, r, e, c, s, i, j, k, l, t, u, v, w int32
	var x, y, f, g, z, A, n, h int32
	var B, C int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if p != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	if q != 0 {
		h = -1
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5420(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	j = c + 16
	if e == i {
		goto d
	}
	base.MemoryCopy(m, j, r, e)
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(j+e))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	l = Fn5225(m, 11249048, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	g = -1
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		h = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		h = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	h = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if u&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn5420(m, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	g = 0
	goto f
g:
	m.StepsLeft = b - 1
	x = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto h
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, k, y, l, n, z, e, A, B, C, D, E, o, p int32
	var q, r, f, F, G, s, t, H, I, J, u, v, w, K, g, h int32
	var i, j, L int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	g = d
	h = 1
	i = l
	j = l
b:
	m.StepsLeft = b - 1
	Fn3421(m, h, j, 0, g, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 9 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	if A == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	if C == D {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if p != 0 {
		goto g
	}
	q = 9
h:
	if p != 0 {
		goto i
	}
	r = 14
j:
	g = r
	h = q
	i = n
	j = o
	goto b
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 64
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 4 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = s
l:
	v = 2
	if k == v {
		goto m
	}
	w = l0 + 80
n:
	m.StepsLeft = b - 1
	Fn2859(m, F, u, v, w, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
g:
	q = o
	goto h
i:
	r = 0
	goto j
k:
	t = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		g = d
		h = 9
		i = f
		j = t
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = J
	goto l
m:
	w = 0
	goto n
}
func Fn2882(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, f, v, w, x, R, k, l, S, y, T, U, V, c, W, d int32
	var X, h, Y, i, Z, j, aa, n, e, z, A, B, C, o, D, E int32
	var F, p, G, H, ab, g, I, J, K, L, q, r, s, t, ac, ad int32
	var ae, af, N, O, ag, u, ah, ai, P int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	w = -3
	if uint32(w) < uint32(v+w) {
		goto h
	}
	x = 1
	m.StepsLeft = a - 1
	Fn3420(m, x, 2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	q = k
	r = x
	s = k
	t = k
e:
	m.StepsLeft = a - 1
	Fn3421(m, r, t, 0, q, s)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	m.G0 = f + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	ah = Fn2963(m, c+16, 8, u)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto j
	}
	P = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = P
	goto i
f:
	N = *(*int32)(unsafe.Add(b, _consts[135]))
	if N != 0 {
		u = N
		goto d
	}
	m.StepsLeft = a - 1
	O = Fn2973(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[135])) = O
	u = O
	goto d
l:
	ad = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	ae = Fn4848(m, J, 8398149, ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = ae
	goto d
h:
	l = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = y
	c = y
n:
	if c == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = c + 16
	if d&3 == 0 {
		e = d
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if X != 0 {
		goto o
	}
	I = d - d
p:
	if W == I {
		goto g
	}
q:
	q = 16
	r = 9
	s = l
	t = 1
	goto e
a:
	m.StepsLeft = a
	return
g:
	if v == 1 {
		goto f
	}
	J = l0 + 64
	K = 9
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == K {
		goto l
	}
	if L == 1 {
		goto f
	}
	q = 15
	r = K
	s = J
	t = 2
	goto e
m:
	m.StepsLeft = a - 1
	T = Fn3453(m, l, f+12, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = V
	goto n
c:
	I = g - d
	goto p
b:
	z = e + -5
	A = e + -4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto r
	}
	F = C
	p = o
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ab != 0 {
		F = H
		p = p + G
		goto s
	}
	g = H
	goto c
o:
	h = c + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == 0 {
		g = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Z == 0 {
		g = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aa == 0 {
		g = j
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	e = n
	goto b
j:
	P = 3
	goto k
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, c, h, u, f, Q, v, w, x, y, l, n, o, g, p int32
	var z, q, i, R, A, S, T, B, U, C, d, V, W, X, Y, D int32
	var E, r, F, j, G, H, Z, aa, e, I, J, s, K, k, L, N int32
	var ab, ac, ad int32
	var O int64
	t = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	if l1 == t {
		goto c
	}
	h = c + 16
	u = 0
	m.StepsLeft = b - 1
	f = Fn714(m, l0, l1, l2, u, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto i
	}
	x = h
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
c:
	l = l0 + 20
	o = c + 8
	p = c + 16
	q = 0
	y = l
	n = o
	g = p
	z = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i == 0 {
		C = z
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == R {
		goto l
	}
	A = 0
m:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	B = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, g, n, A, l3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 2 {
		C = B
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	l = i + 24
	o = g
	p = n
	q = 2
	y = l
	n = o
	g = p
	z = q
	goto k
a:
	m.StepsLeft = b
	return 0
i:
	x = w
	goto j
d:
	switch C {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		goto e
	default:
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
l:
	A = c + 28
	goto m
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	k = J
g:
	if k != 0 {
		N = k
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto q
	}
	N = L
p:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ab
q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn717(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto b
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	X = Fn2935(m, l0, V, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < X {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	j = E
h:
	if j != 0 {
		H = j
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto u
	}
	H = G
t:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn717(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 0 {
		j = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	j = r
	goto h
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		k = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	k = s
	goto g
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if s&1 != 0 {
		g = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == u {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, 0, l0+96)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = z
b:
	if g != 9205580 {
		j = l2
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = A
d:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	k = l1
	e = l2
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		p = f
		goto f
	}
	if uint32(j) < uint32(e) {
		goto g
	}
	n = e
h:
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
		goto j
	}
	o = c
k:
	p = o
f:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if (F^B)&8 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = K + c
	k = k + c
	e = e - c
	f = c + f
	goto e
g:
	n = j
	goto h
j:
	o = f
	goto k
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, l, f, aV, Z, aW, aX, aY, aZ, s, a0, t, a1, u, a2, aa int32
	var v, a3, F, g, ab, ac, ad, ae, G, af, ag, ah, H, ai, aj, a4 int32
	var n, w, ak, c, I, o, d, al, e, a5, a6, a7, a8, a9, ba, bb int32
	var bc, h, bd, am, J, be, an, K, bf, ao, L, bg, ap, N, bh, aq int32
	var O, bi, ar, as, bj, P, at, bk, au, av, x, bl, Q, bm, bn, R int32
	var bo, bp, bq, br, y, bs, z, bt, aw, A, bu, S, i, ax, ay, az int32
	var aA, T, aB, aC, aD, U, aE, aF, bv, p, aG, bw, bx, q, by, bz int32
	var B, bA, aH, bB, j, bC, aI, bD, bE, bF, bG, V, bH, C, bI, D int32
	var bJ, aJ, E, bK, W, k, aK, aL, aM, aN, X, aO, aP, aQ, Y, aR int32
	var aS, bL, r, aT, bM, bN int32
	_ = bM
	aU = m.G0
	l = aU - 16
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(aV) {
		goto r
	}
	s = f
i:
	if l1&3 == 0 {
		g = l1
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a0 != 0 {
		goto s
	}
	w = l1 - l1
t:
	ak = 0
	c = 5381
	I = ak
	o = ak
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + I
	al = w + o
	if uint32(al) < 8 {
		goto v
	}
	e = 33
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+a5)*e+a6)*e+a7)*e+a8)*e+a9)*e+ba)*e+bb)*e + bc
	I = I + 8
	o = o + -8
	goto u
r:
	m.StepsLeft = b - 1
	Z = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aX&64 != 0 {
		s = Z
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = aZ
	goto i
b:
	m.StepsLeft = b
	return
j:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if by != 10 {
		B = l3
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = bz + 8
w:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bA == 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
x:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(bC) {
		goto y
	}
	V = j
k:
	if l2&3 == 0 {
		k = l2
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH != 0 {
		goto z
	}
	aT = l2 - l2
A:
	m.StepsLeft = b - 1
	bM = Fn5232(m, V, l2, aT, B)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return
d:
	w = n - l1
	goto t
a:
	ab = g + -5
	ac = g + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	G = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = G
		goto B
	}
	ah = ae
	H = G
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 != 0 {
		ah = aj
		H = H + ai
		goto C
	}
	n = aj
	goto d
s:
	t = l1 + 1
	if t&3 == 0 {
		g = t
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 == 0 {
		n = t
		goto d
	}
	u = l1 + 2
	if u&3 == 0 {
		g = u
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == 0 {
		n = u
		goto d
	}
	aa = 3
	v = l1 + aa
	if v&aa == 0 {
		g = v
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a3 == 0 {
		n = v
		goto d
	}
	F = l1 + 4
	if F&3 != 0 {
		n = F
		goto d
	}
	g = F
	goto a
D:
	if R != 0 {
		q = R
		goto j
	}
	m.StepsLeft = b - 1
	bo = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&3 == 0 {
		i = l1
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if br != 0 {
		goto E
	}
	aG = l1 - l1
F:
	m.StepsLeft = b - 1
	bw = Fn5232(m, bq, l1, aG, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	q = bw
	goto j
v:
	h = l1 - o
	switch al {
	default:
		P = c
	case 1:
		goto G
	case 2:
		aq = c
		O = h
		goto l
	case 3:
		goto H
	case 4:
		ao = c
		L = h
		goto m
	case 5:
		goto I
	case 6:
		am = c
		J = h
		goto n
	case 7:
		goto J
	}
K:
	at = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = at + (bk|P)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != -1 {
		goto M
	}
	R = 0
N:
	goto D
o:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	P = ar*33 + bj
	goto K
l:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ar = aq*33 + bi
	as = O + 1
	goto o
p:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aq = ap*33 + bh
	O = N + 1
	goto l
m:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ap = ao*33 + bg
	N = L + 1
	goto p
q:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ao = an*33 + bf
	L = K + 1
	goto m
n:
	be = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	an = am*33 + be
	K = J + 1
	goto q
J:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	am = c*33 + bd
	J = l1 - o + 1
	goto n
G:
	ar = c
	as = h
	goto o
H:
	ap = c
	N = h
	goto p
I:
	an = c
	K = h
	goto q
M:
	x = at + av
	bl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bl != P|-2147483648 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bm != w {
		goto h
	}
	m.StepsLeft = b - 1
	bn = Fn7207(m, Q+16, l1, w)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		R = x
		goto N
	}
h:
	au = x + 12
	goto L
f:
	aG = p - l1
	goto F
e:
	ax = i + -5
	ay = i + -4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 4
	aA = ax + az
	T = ay + az
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = T
		goto O
	}
	aD = aA
	U = T
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 1
	aF = aD + aE
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bv != 0 {
		aD = aF
		U = U + aE
		goto P
	}
	p = aF
	goto f
E:
	y = l1 + 1
	if y&3 == 0 {
		i = y
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bs == 0 {
		p = y
		goto f
	}
	z = l1 + 2
	if z&3 == 0 {
		i = z
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bt == 0 {
		p = z
		goto f
	}
	aw = 3
	A = l1 + aw
	if A&aw == 0 {
		i = A
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 0 {
		p = A
		goto f
	}
	S = l1 + 4
	if S&3 != 0 {
		p = S
		goto f
	}
	i = S
	goto e
y:
	m.StepsLeft = b - 1
	aI = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bE&64 != 0 {
		V = aI
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + -1
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	V = bG
	goto k
g:
	aT = r - l2
	goto A
c:
	aK = k + -5
	aL = k + -4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	X = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = X
		goto Q
	}
	aQ = aN
	Y = X
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bL != 0 {
		aQ = aS
		Y = Y + aR
		goto R
	}
	r = aS
	goto g
z:
	C = l2 + 1
	if C&3 == 0 {
		k = C
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bI == 0 {
		r = C
		goto g
	}
	D = l2 + 2
	if D&3 == 0 {
		k = D
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ == 0 {
		r = D
		goto g
	}
	aJ = 3
	E = l2 + aJ
	if E&aJ == 0 {
		k = E
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bK == 0 {
		r = E
		goto g
	}
	W = l2 + 4
	if W&3 != 0 {
		r = W
		goto g
	}
	k = W
	goto c
}
func Fn3034(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, c, B, l, n, o, p, C, q, r, s, t, u, d, v int32
	var D, w, E, F, e, f, g, h, G, x, H, I, i, y, j, k int32
	var J int32
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(B)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto f
	}
	p = 1
	m.StepsLeft = b - 1
	Fn3420(m, p, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	e = q
	f = z
	g = p
	h = q
c:
	m.StepsLeft = b - 1
	Fn3421(m, g, f, 0, e, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn3033(m, l1, l0+16, u, k, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
d:
	j = y
	k = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	y = i
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = I
	k = 0
	goto b
i:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	j = x
	k = H
	goto b
f:
	r = l0 + 48
	s = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 8 {
		goto j
	}
	u = r
k:
	if n == 1 {
		y = l
		goto d
	}
	d = l0 + 64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch v + -6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto i
	default:
	}
	if v == 1 {
		i = 0
		goto e
	}
m:
	w = 2
	m.StepsLeft = b - 1
	E = Fn3453(m, d, c+12, w)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	e = 33
	f = w
	g = s
	h = d
	goto c
a:
	m.StepsLeft = b
	return
j:
	if t != 1 {
		e = 19
		f = 1
		g = s
		h = r
		goto c
	}
	u = 0
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = D
	goto e
}
func Fn3059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, H, r, s, g, h, t, u, I, J, v, d, w, e, x int32
	var i, y, K, z, L, N, A, B, O, C, j, k, D, E, P, Q int32
	var R, S, f, l, n, F, T, G, U, V, o, W, X, Y, Z, c int32
	p = 1
	if l0 == l1 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q&8 == 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if H&1 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if r != 0 {
		goto h
	}
	x = 0
i:
	c = x
a:
	m.StepsLeft = a
	return c
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	if q&131072 != 0 {
		z = i
		goto j
	}
	m.StepsLeft = a - 1
	y = Fn4822(m, i, 0, 1152)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	z = y
j:
	m.StepsLeft = a - 1
	L = Fn3059(m, z, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		c = p
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if A != 0 {
		goto k
	}
	m.StepsLeft = a
	return 0
c:
	x = e
	goto i
g:
	v = l0
l:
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
		goto l
	}
	e = w
	goto c
h:
	s = r + 1
	g = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s + -1
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		e = u
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	J = *(*int32)(unsafe.Add(b, uint32(I+g)))
	if J != l1 {
		s = h
		g = g + 4
		goto m
	}
	e = u
	goto c
b:
	m.StepsLeft = a
	return 0
k:
	B = 4
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if O&B == 0 {
		goto n
	}
	C = -1
	j = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = C + 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	E = base.B2i32(uint32(k) < uint32(D))
	if uint32(D) <= uint32(k) {
		c = E
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	Q = *(*int32)(unsafe.Add(b, uint32(P+j)))
	m.StepsLeft = a - 1
	R = Fn3059(m, Q, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		c = E
		goto a
	}
	C = k
	j = j + 4
	goto o
n:
	f = 0
	l = A
	n = B
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = base.B2i32(uint32(f) < uint32(l))
	if uint32(l) <= uint32(f) {
		c = F
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	G = T + n
	U = *(*int32)(unsafe.Add(b, uint32(G+-4)))
	V = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	o = Fn4822(m, U, V, 1152)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if o == 0 {
		goto e
	}
	if o == l0 {
		goto e
	}
	m.StepsLeft = a - 1
	X = Fn3059(m, o, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		c = F
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	f = f + 1
	l = Z
	n = n + 8
	goto p
}
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, e, f, n, g, z, h, A, o, B, p, q int32
	var r, s, C, t, D, u, E, i, F, j, G, k, H, I, v, l int32
	var J, K int32
	var L int64
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x&33554431 == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	m.StepsLeft = b - 1
	c = Fn4900(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		h = e
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto e
	}
	h = g
d:
	m.StepsLeft = b - 1
	Fn5447(m, l0, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = B
e:
	if e == 0 {
		goto f
	}
	s = 16
	base.MemoryCopy(m, q+r+s, c+s, e)
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	u = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	if l3 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
	k = 1
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
	l = k
j:
	J = 32
	*(*uint8)(unsafe.Add(a, uint32(v+l+15))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(G) {
		v = i
		l = j
		goto j
	}
	k = j
	goto i
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, Y, C, D, Z, aa, p, q, ab, E, r, F, h, i, ac int32
	var G, ad, ae, H, s, I, t, u, J, af, ag, K, ah, e, g, L int32
	var N, v, w, x, ai, y, c, aj, O, j, P, z, ak, al, k, am int32
	var an, ao, A, Q, R, l, S, n, B, T, o, U, ap, V, aq, W int32
	var ar, d int32
	_ = Z
	X = m.G0
	f = X - 16
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y == 0 {
		goto l
	}
	C = l0 + 84
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 0 {
		p = D
		goto m
	}
	m.StepsLeft = b - 1
	Z = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = aa
m:
	q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q+(ab|p)<<2)))
	if E == -1 {
		goto f
	}
	r = q + E
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == l1 {
		t = r
		goto g
	}
	h = r
	i = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ac != p {
		goto d
	}
	if i == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != ad {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn7207(m, i+16, l1+16, G)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		t = h
		goto g
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == -1 {
		goto f
	}
	s = q + H
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != l1 {
		h = s
		i = I
		goto n
	}
	t = s
g:
	u = t
o:
	if u != 0 {
		goto p
	}
l:
	J = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af != 0 {
		d = J
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag == 0 {
		d = J
		goto a
	}
	K = -1
	if l2 != 0 {
		d = K
		goto a
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	d = K
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
p:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g&14 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[137]))
	if L != 0 {
		c = L
		goto q
	}
	N = 11252760
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	if v != 0 {
		goto s
	}
	y = 0
h:
	c = y
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aj == c {
		goto c
	}
	if g&8 == 0 {
		goto i
	}
	if c == 0 {
		goto b
	}
	if c == l0 {
		goto b
	}
	O = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if j == 0 {
		goto u
	}
	if j != c {
		O = j
		goto t
	}
u:
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5198(m, c+84, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(P)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ak&4 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if al == c {
		k = z
		goto v
	}
b:
	k = 0
v:
	if k == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = k
	U = am
x:
	if U&16 == 0 {
		d = o
		goto a
	}
	if l2 != 0 {
		d = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + V
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + V
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	d = o
	goto a
f:
	u = 0
	goto o
e:
	m.StepsLeft = b
	return 0
j:
	W = -1
	if l2 != 0 {
		d = W
		goto a
	}
	m.StepsLeft = b - 1
	Fn3123(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	d = W
	goto a
c:
	o = e
	U = g
	goto x
s:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ai != 1 {
		y = x
		goto h
	}
	if x != 0 {
		y = x
		goto h
	}
y:
	N = v + 32
	goto r
i:
	if g&4 == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != l0 {
		d = 0
		goto a
	}
	goto j
w:
	if g&1 != 0 {
		goto c
	}
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	A = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if c != 0 {
		goto A
	}
	T = 0
B:
	if T == 0 {
		goto j
	}
	goto c
A:
	Q = 1
	if A == c {
		B = Q
		goto k
	}
	R = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if l == 0 {
		goto D
	}
	if l != c {
		R = l
		goto C
	}
D:
	if l != 0 {
		B = Q
		goto k
	}
	S = c
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if n == A {
		goto F
	}
	if n != 0 {
		S = n
		goto E
	}
F:
	B = base.B2i32(n != 0)
k:
	T = B
	goto B
}
func Fn3134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, e, U, C, D, V, W, n, o, X, E, p, F, g, h, Y int32
	var G, Z, aa, H, q, I, r, s, ab, ac, ad, f, d, J, K, t int32
	var u, v, ae, w, c, af, L, i, N, x, ag, ah, y, z, ai, aj int32
	var A, O, P, j, Q, k, B, R, ak, l, al, S, am int32
	_ = V
	T = m.G0
	e = T - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if U == 0 {
		goto k
	}
	C = l0 + 84
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 0 {
		n = D
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = W
l:
	o = *(*int32)(unsafe.Add(a, uint32(C)+16))
	X = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o+(X|n)<<2)))
	if E == -1 {
		goto g
	}
	p = o + E
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F == l1 {
		r = p
		goto h
	}
	g = p
	h = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != Z {
		goto d
	}
	m.StepsLeft = b - 1
	aa = Fn7207(m, h+16, l1+16, G)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		r = g
		goto h
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	q = o + H
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if I != l1 {
		g = q
		h = I
		goto m
	}
	r = q
h:
	s = r
n:
	if s != 0 {
		goto o
	}
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&14 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	if J != 0 {
		c = J
		goto p
	}
	K = 11252760
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	if t != 0 {
		goto r
	}
	w = 0
i:
	c = w
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af == c {
		goto f
	}
	if d&8 == 0 {
		goto s
	}
	if c == 0 {
		goto b
	}
	if c == l0 {
		goto b
	}
	L = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if i == 0 {
		goto u
	}
	if i != c {
		L = i
		goto t
	}
u:
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn5198(m, c+84, l1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(N)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ag&4 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ah == c {
		y = x
		goto v
	}
b:
	y = 0
v:
	if y == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if d&16 != 0 {
		l = z
		goto c
	}
	if z&16 == 0 {
		l = z
		goto c
	}
w:
	if d&1 != 0 {
		goto f
	}
s:
	if d&4 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ai != l0 {
		goto a
	}
y:
	m.StepsLeft = b - 1
	Fn3123(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto a
g:
	s = 0
	goto n
e:
	m.StepsLeft = b
	return
c:
	if l&16 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + S
	*(*int32)(unsafe.Add(a, uint32(e))) = al + S
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	goto a
f:
	l = d
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae != 1 {
		w = v
		goto i
	}
	if v != 0 {
		w = v
		goto i
	}
z:
	K = t + 32
	goto q
x:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if c != 0 {
		goto A
	}
	R = 0
B:
	if R != 0 {
		l = d
		goto c
	}
	goto y
A:
	O = 1
	if A == c {
		B = O
		goto j
	}
	P = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if j == 0 {
		goto D
	}
	if j != c {
		P = j
		goto C
	}
D:
	if j != 0 {
		B = O
		goto j
	}
	Q = c
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if k == A {
		goto F
	}
	if k != 0 {
		Q = k
		goto E
	}
F:
	B = base.B2i32(k != 0)
j:
	R = B
	goto B
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, o, J, c, K, L, N, p, O, q, P, r, s, f, Q, R int32
	var g, t, d, S, T, h, k, U, u, e, V, W, X, v, Y, w int32
	var Z, x, y, i, aa, ab, l, z, ac, ad, ae, A, af, ag, ah, ai int32
	var aj, B, ak, C, al, D, E, j, am, an, n, F, ao, ap, aq, G int32
	var ar, as, H, at int32
	_ = J
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[139])) = I
	o = 11253624
	J = 11253576
	c = int32(uint32(l0) >> 3)
	K = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if K&4 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[141]))
	if uint32(L) <= uint32(c) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	p = N + c<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if O != 0 {
		g = p
		goto c
	}
b:
	g = 0
c:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t & -4
	switch t&3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (at - H) >> 4
	m.StepsLeft = b
	return 0
j:
	q = *(*int32)(unsafe.Add(a, _consts[142]))
	P = *(*int32)(unsafe.Add(a, _consts[143]))
	r = q + (P|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	f = q + s
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Q != c {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if R == 0 {
		g = f
		goto c
	}
n:
	r = f + 12
	goto m
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&4 == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ai) <= uint32(c) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = aj + c<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ak != 0 {
		n = B
		goto e
	}
d:
	n = 0
e:
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	ao = *(*int32)(unsafe.Add(a, _consts[144]))
	if F != ao {
		G = F
		goto p
	}
	m.StepsLeft = b - 1
	Fn5088(m, o)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[139]))
	G = aq
p:
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	ar = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 13
	as = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = as + 16
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = T
	k = S * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if U == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&3 != 1 {
		goto g
	}
	e = u & -4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V&4 == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(W) <= uint32(c) {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = X + c<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Y != 0 {
		l = v
		goto i
	}
h:
	l = 0
i:
	z = *(*int32)(unsafe.Add(a, _consts[139]))
	ac = *(*int32)(unsafe.Add(a, _consts[144]))
	if z != ac {
		A = z
		goto s
	}
	m.StepsLeft = b - 1
	Fn5088(m, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[139]))
	A = ae
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	af = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 13
	ag = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ag + 16
g:
	h = h + 24
	k = k + -24
	goto q
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = w + (Z|c)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto h
	}
	i = w + y
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != c {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ab == 0 {
		l = i
		goto i
	}
u:
	x = i + 12
	goto t
f:
	m.StepsLeft = b
	return 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (al|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto d
	}
	j = C + E
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if am != c {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if an == 0 {
		n = j
		goto e
	}
w:
	D = j + 12
	goto v
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, j, x, l, n, y, o, p, q, z, f, k, h, A, B int32
	var C, r, D, s, E, t, u, i, F, G, c, H, I, J, v, K int32
	var L, g, N, O, d int32
	var P int64
	w = m.G0
	e = w - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8447900, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = j
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		o = l1
		p = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = y
f:
	if p&255 == 8 {
		goto g
	}
	q = 0
	m.StepsLeft = b - 1
	Fn5353(m, 8409258, q)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	f = l0 + -48
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	h = int32(uint32(k) >> 3)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A&4 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(B) <= uint32(h) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = C + h<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		c = r
		goto d
	}
c:
	c = 0
d:
	if c != 0 {
		goto i
	}
	if l2 == 3 {
		d = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 16
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8447925, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = v
	goto a
i:
	if 1 < uint32(l2+-1) {
		d = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 10 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = c
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = s + (E|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto c
	}
	i = s + u
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if F != h {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if G == 0 {
		c = i
		goto d
	}
k:
	t = i + 12
	goto j
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, w, n, o, x, e, f, y, h, z, A, B, p, C, q int32
	var D, r, s, i, E, F, g, c, G, H, I, t, u, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, d int32
	var j, W, v float64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 10 {
		n = l1
		o = k
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = w
f:
	if o&255 == 8 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5353(m, 8409258, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	e = 0
	f = l0 + -48
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = int32(uint32(y) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z&4 == e {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(A) <= uint32(h) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = B + h<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		g = p
		goto e
	}
d:
	g = 0
e:
	if g == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto i
	}
	c = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -3 {
	case 0:
		goto b
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
		d = e
	}
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
h:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = q + (D|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto d
	}
	i = q + s
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if E != h {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F == 0 {
		g = i
		goto e
	}
s:
	r = i + 12
	goto r
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = base.B2i32(V != 1)
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	c = U + 8
	goto j
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b
	return base.B2i32(T != 0)
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 50 {
		d = 1
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return Q
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto b
	}
	if u == 0 {
		d = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if J != 48 {
		goto b
	}
	d = e
	goto a
l:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(j, j) != 0 {
		v = j
		goto t
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	v = W
t:
	if base.F64_eq(v, float64(0)) != 0 {
		d = e
		goto a
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
}
func Fn3232(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, p, q, r, s, t, u, h, v, i, w, d, e, x, y int32
	var z, A, j, B, C, k, l, D, E, F, f, n, G, H, I, J int32
	var K, L, N, o int32
	_, _ = E, L
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&15 == 1 {
		goto b
	}
	if c&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c | 256
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p != 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if r == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = h
f:
	if i != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w+d<<2))) = l0 | 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&512 != 0 {
		j = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 512
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(j) < 1024 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k & 1023
	l = int32(uint32(k)>>10) & 1048575
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	if uint32(D) < 524288 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5076(m, l0, l)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn5416(m, l0-C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[145]))
	L = 592
	N = *(*int32)(unsafe.Add(a, _consts[147]))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(K+d<<2))) = N<<(uint(o)%32) | o
	*(*int32)(unsafe.Add(a, _consts[147])) = d
b:
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto f
a:
	m.StepsLeft = b
	return
h:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[148]))
	f = 2
	n = F + l<<(uint(f)%32)
	G = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(n))) = G<<(uint(f)%32) | 1
	H = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = H + -1
	I = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[149])) = (n - I) >> (uint(f) % 32)
	goto d
}
func Fn3279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, h, i, w, e, j, k, x, y, f, l, n, o int32
	var p, q, r, s, z, A, d, B, C, D, E, F, G, H, t, I int32
	var J, K int64
	g = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = 1
	if v == h {
		goto c
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	o = e
	p = e
	q = g
	r = h
	s = e
d:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, q, o, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if B != 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if C == 0 {
		goto g
	}
f:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	Fn5351(m, E, 8494735, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	j = l0 + 48
	k = 0
	m.StepsLeft = b - 1
	x = Fn3457(m, j, k, c+32, c+12, k, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto h
	}
	l = 9
i:
	if f != 0 {
		goto j
	}
	n = 12
k:
	o = n
	p = j
	q = f
	r = l
	s = 1
	goto d
a:
	m.StepsLeft = b
	return
h:
	l = 2
	goto i
j:
	n = 0
	goto k
g:
	base.MemoryCopy(m, d+112, c+32, int32(48))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = G
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = K
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if H == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+120))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	goto b
}
func Fn3302(m *base.Module, l0 int32, l1 int32) {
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
	if uint32(g) < 2 {
		goto g
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	k = h
	l = f
	n = i
	o = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, 0, o, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn3411(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[152])) = s
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e+16, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[103]))
	if E == 0 {
		goto b
	}
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = A
	goto d
f:
	if e != 0 {
		goto i
	}
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = z
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	s = q
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = p
	goto f
g:
	if g == 0 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v + -4 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn3455(m, d, c+12, c+8, j)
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
	l = j
	n = d
	o = 28
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, q, N, O, r, P, Q, s, d, R, t, u, v, S, w, f int32
	var x, T, U, V, W, X, c, y, z, Y, Z, j, k, aa, A, l int32
	var B, g, h, ab, C, ac, ad, D, n, E, o, p, ae, i, af, ag int32
	var F, ah, ai, aj, e, G, H, I, J, K int32
	_ = Y
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&32 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(N) <= uint32(int32(uint32(q+-1)>>2)) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[50]))
	r = *(*int32)(unsafe.Add(a, uint32(O+q)))
	if r != 0 {
		G = r
		goto e
	}
d:
	if l2 != 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if P != 92 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = Q + -1
	m.StepsLeft = b - 1
	d = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	v = l1 + 17
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = S + -1
	f = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = v + f
	if uint32(v+w) <= uint32(x) {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[155]))))
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(U)
	f = f + 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H&l4 != 0 {
		goto n
	}
	I = 3
o:
	if H&l3 == l3 {
		goto p
	}
	J = 2
q:
	K = J
	goto f
a:
	if e != 0 {
		G = e
		goto e
	}
	K = 2
	goto f
j:
	m.StepsLeft = b - 1
	ai = Fn4823(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = ai
	goto a
g:
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != 0 {
		j = z
		goto r
	}
	m.StepsLeft = b - 1
	Y = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = Z
r:
	k = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(aa|j)<<2)))
	if A == -1 {
		goto h
	}
	l = k + A
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == c {
		o = l
		goto i
	}
	g = l
	h = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ab != j {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ac {
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn7207(m, h+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		o = g
		goto i
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto h
	}
	n = k + D
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != c {
		g = n
		h = E
		goto s
	}
	o = n
i:
	p = o
t:
	if p != 0 {
		goto u
	}
	i = 0
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		e = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = i
	goto a
k:
	m.StepsLeft = b - 1
	W = Fn5184(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		c = W
		goto g
	}
b:
	m.StepsLeft = b
	return
w:
	c = d
	goto g
m:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(V)
	goto w
u:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ae
	goto v
h:
	p = 0
	goto t
n:
	I = 2
	goto o
p:
	J = I
	goto q
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, d, q, e, r, s, t, h, u, i, j, k, v, w, x int32
	var f, y, g, z, A, B, l, C, D, n, E, o, F int32
	p = m.G0
	b = p - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		i = l1
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if e&65280 == 0 {
		h = e
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = t
d:
	if h&255 != 6 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = b + 16
	j = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = i
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch y + -2 {
	case 0:
		goto g
	case 1:
		g = 1
		goto b
	default:
	}
	m.StepsLeft = c - 1
	z = Fn3444(m, l2, b+11, 2)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	l = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn3340(m, l0, C, l&1, 8, 3)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	if f != b+16 {
		goto k
	}
	o = f
l:
	m.StepsLeft = c - 1
	Fn5095(m, o)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
k:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	k = b + 16
	m.StepsLeft = c - 1
	v = Fn3454(m, k, b+12, 1)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		f = k
		goto f
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = b + 16
		goto l
	}
a:
	m.StepsLeft = c
	return
h:
	n = 2
	m.StepsLeft = c - 1
	Fn3429(m, n, n, l2)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(g)
	l = g
	goto i
g:
	g = 0
	goto b
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	g = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p < i {
		f = i
		goto e
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e != 6 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5176(m, d, c+12, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	f = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	f = 1
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	if 2 < uint32(e) {
		goto k
	}
	if e != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn3442(m, 8410691, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	j = 5
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	j = 4
	goto f
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
k:
	if e == 3 {
		goto j
	}
	goto c
	goto c
}
func Fn3704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, e, w, c, f, j, x, g, y, z, A, B, C, k, d int32
	var D, l, n, h, E, o, F, p, q, r, s, G, H, t, I, J int32
	var K, L, u int32
	_ = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		r = 6
		s = g
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	q = g
e:
	r = 262
	s = q
d:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	u = l1
f:
	m.StepsLeft = b
	return u + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 0 {
		t = e
		goto g
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 11252440
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	J = Fn5149(m, l0+I, i, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = L
	goto f
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = C + j
	m.StepsLeft = b - 1
	d = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	n = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == l {
		goto h
	}
	base.MemoryCopy(m, n, c+16, h)
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = E + 1
	if o == 0 {
		goto i
	}
	base.MemoryCopy(m, n+h, f+16, o)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B&A&512 | 22
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + F
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	q = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, e, w, c, f, j, x, g, y, z, A, B, C, k, d int32
	var D, l, n, h, E, o, F, p, q, r, s, G, H, t, I, J int32
	var K, L, u int32
	_ = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		r = 6
		s = g
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	q = g
e:
	r = 262
	s = q
d:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	u = l1
f:
	m.StepsLeft = b
	return u + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 0 {
		t = e
		goto g
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 11252440
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	J = Fn5149(m, l0+I, t, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = L
	goto f
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = C + j
	m.StepsLeft = b - 1
	d = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	n = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == l {
		goto h
	}
	base.MemoryCopy(m, n, f+16, h)
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = E + 1
	if o == 0 {
		goto i
	}
	base.MemoryCopy(m, n+h, c+16, o)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B&A&512 | 22
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + F
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	q = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, o, p, q, h, i, j, r, s, t, u, v, w, x int32
	var y, z, A, B, k, C, d, D, E, l int32
	var e, F, n float64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		k = 2
		goto d
	}
	if uint32(g) < 4 {
		k = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch o + -3 {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
b:
	d = 3
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = E
n:
	m.StepsLeft = b
	return l + 28
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = k
	l = l1
	goto n
a:
	d = 2
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto b
	}
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if v == 0 {
		goto b
	}
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	j = 3
	if i == 0 {
		d = j
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if r != 48 {
		goto a
	}
	d = j
	goto c
h:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(e, e) != 0 {
		n = e
		goto o
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	n = F
o:
	if base.F64_eq(n, float64(0)) != 0 {
		goto b
	}
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
}
func Fn3747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, w, j, k, l, n, x, y, z, A, f, c, g int32
	var B, o, C, p, D, E, F, G, q, H, r, s, I, t, J, u int32
	var v, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h != 10 {
		j = e
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = w
f:
	l = k & 255
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l == x {
		goto g
	}
	f = d
	c = 0
a:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
g:
	if !(4 <= uint32(l)) {
		f = d
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, j, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = A
		c = y
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 18 {
		goto i
	}
	if q == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = r
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return u
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	r = 3
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if I != 1 {
		u = s
		goto e
	}
	v = s
	goto d
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J == 1 {
		v = t
		goto d
	}
	u = t
	goto e
}
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, w, j, k, l, n, x, y, z, A, f, c, g int32
	var B, o, C, p, D, E, F, G, q, H, r, s, I, t, J, u int32
	var v, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h != 10 {
		j = e
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = w
f:
	l = k & 255
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l == x {
		goto g
	}
	f = d
	c = 1
a:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
g:
	if !(4 <= uint32(l)) {
		f = d
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, j, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = A
		c = y ^ 1
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 18 {
		goto i
	}
	if q == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = r
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return u
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	r = 3
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if I != 1 {
		u = s
		goto e
	}
	v = s
	goto d
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J == 1 {
		v = t
		goto d
	}
	u = t
	goto e
}
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, o, h, i, j, p, q, r, s, t, k, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	m.StepsLeft = b
	return I
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < D {
		goto j
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto m
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto l
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = N
	n = base.F64_convert_i32_s(z)
	goto d
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != y {
		goto b
	}
	goto a
n:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(B)
	n = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	l = O
	n = P
	goto d
k:
	m.StepsLeft = b - 1
	G = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G != 0 {
		goto a
	}
	goto b
m:
	k = q - r
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, o, h, i, j, p, q, r, s, t, k, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	v = I
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
k:
	m.StepsLeft = b - 1
	K = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < F {
		goto l
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Q
	n = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(D)
	n = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	l = R
	n = S
	goto e
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, o, h, i, j, p, q, r, s, t, k, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	K = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	v = K
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < F {
		goto k
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto l
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Q
	n = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(D)
	n = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	l = R
	n = S
	goto e
l:
	m.StepsLeft = b - 1
	I = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		goto a
	}
	goto b
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, o, h, i, j, p, q, r, s, t, k, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, l, n float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	m.StepsLeft = b
	return J
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < E {
		goto j
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto m
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto l
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = O
	n = base.F64_convert_i32_s(A)
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != z {
		goto b
	}
	goto a
n:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(C)
	n = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	l = P
	n = Q
	goto d
k:
	m.StepsLeft = b - 1
	H = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H != 0 {
		goto a
	}
	goto b
m:
	k = q - r
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, o, h, i, j, p, q, r, s, t, k, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	v = J
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
k:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto l
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = R
	n = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(E)
	n = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	l = S
	n = T
	goto e
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, o, h, i, j, p, q, r, s, t, k, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	L = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	v = L
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(n, l) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto k
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto l
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = R
	n = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(E)
	n = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	l = S
	n = T
	goto e
l:
	m.StepsLeft = b - 1
	J = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto a
	}
	goto b
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, o, h, i, j, p, q, r, s, t, k, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	m.StepsLeft = b
	return I
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < D {
		goto j
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto m
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto l
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = N
	n = base.F64_convert_i32_s(z)
	goto d
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == y {
		goto b
	}
	goto a
n:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(B)
	n = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	l = O
	n = P
	goto d
k:
	m.StepsLeft = b - 1
	G = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G == 0 {
		goto a
	}
	goto b
m:
	k = q - r
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, o, h, i, j, p, q, r, s, t, k, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	v = I
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
k:
	m.StepsLeft = b - 1
	K = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto a
	}
	goto b
e:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < F {
		goto l
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Q
	n = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(D)
	n = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	l = R
	n = S
	goto e
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, o, h, i, j, p, q, r, s, t, k, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, l, n float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	K = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	v = K
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < F {
		goto k
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto l
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Q
	n = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(D)
	n = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	l = R
	n = S
	goto e
l:
	m.StepsLeft = b - 1
	I = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I == 0 {
		goto a
	}
	goto b
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, o, h, i, j, p, q, r, s, t, k, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, l, n float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	m.StepsLeft = b
	return J
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < E {
		goto j
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto m
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto l
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = O
	n = base.F64_convert_i32_s(A)
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == z {
		goto b
	}
	goto a
n:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(C)
	n = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	l = P
	n = Q
	goto d
k:
	m.StepsLeft = b - 1
	H = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H == 0 {
		goto a
	}
	goto b
m:
	k = q - r
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, o, h, i, j, p, q, r, s, t, k, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	v = J
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
k:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto a
	}
	goto b
e:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto l
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = R
	n = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(E)
	n = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	l = S
	n = T
	goto e
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, o, h, i, j, p, q, r, s, t, k, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y + -4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	L = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	v = L
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(n, l) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto k
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto l
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	o = 16
	h = 0
	if g == h {
		k = h
		goto f
	}
	i = e + o
	j = f + o
	p = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != r {
		goto n
	}
	s = 1
	t = p + -1
	if t != 0 {
		i = i + s
		j = j + s
		p = t
		goto m
	}
	k = h
f:
	if k != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = R
	n = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.F64_convert_i32_s(E)
	n = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	l = S
	n = T
	goto e
l:
	m.StepsLeft = b - 1
	J = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto a
	}
	goto b
n:
	k = q - r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, g, r, s, c, d, t, u, h, v, w, x, y, z, k int32
	var A, f, B, e, C, l, D, E, F, i, G, H, j, I, n, J int32
	var o, K, L, N int32
	var O, P int64
	_ = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if r != 12 {
		c = g
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s
f:
	d = l0 + p
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		i = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 10 {
		f = c
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if v == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	y = Fn3636(m, c, d, 2, int32(uint32(x)>>31))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if I == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N + 28
c:
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(i))) = P
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = O
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	l = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	k = h + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if A == 0 {
		i = k
		goto c
	}
	f = k
	goto d
b:
	m.StepsLeft = b
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, A, B, d, o, p, C, i, t, j, D, q, r, u int32
	var k, g, E, v, w, F, x, e, G, H, I, J, K, h, L, N int32
	var O, s, l, P, Q, R, y, S, T, U, n int32
	z = m.G0
	c = z - 16
	m.G0 = c
	f = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch A + -4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn3622(m, l0, f, c, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	switch I + -4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	n = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if P&4 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Q) <= uint32(l) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = R + l<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if S != 0 {
		n = y
		goto d
	}
f:
	m.StepsLeft = b - 1
	T = Fn5243(m, l0, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	n = T
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	l = s
	goto e
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	s = O
	goto g
b:
	m.StepsLeft = b - 1
	L = Fn5230(m, l0, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	n = L
	goto d
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	f = H + 8
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		h = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < o {
		goto n
	}
	if o != 45 {
		h = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((C+-58)&255) < 246 {
		h = d
		goto b
	}
n:
	i = d + 16
	t = c + 12
	j = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = base.B2i32(D == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(i+q))))
	if uint32(p) < 2 {
		goto o
	}
	if r == 48 {
		e = j
		goto a
	}
o:
	u = p - q
	if 10 < u {
		e = j
		goto a
	}
	if r < 51 {
		goto p
	}
	if u == 10 {
		e = j
		goto a
	}
p:
	k = q + 1
	g = r + -48
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	if p != k {
		goto r
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 45 {
		goto s
	}
	v = 0
	if g+-1 < v {
		e = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - g
t:
	e = 1
a:
	if e == 0 {
		h = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = G
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	s = B
	goto g
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	x = (F + -48) & 255
	if 9 < uint32(x) {
		e = j
		goto a
	}
	k = k + 1
	g = g*10 + x
	goto q
s:
	w = 0
	if g < w {
		e = w
		goto a
	}
	goto t
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	h = K
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, v, w, e, x, f, o, p, y, g, q, h, r, z, A int32
	var c, B, C, D, E, d, F, i, G, H, j, s, I, J, k, K int32
	var t, L, u, N, O, P int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v != 0 {
		e = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11252440
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 12 {
		g = f
		q = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	g = p
	q = y
f:
	if q&255 != 10 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = h + 8
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == 0 {
		c = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn3917(m, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = r
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + H
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
a:
	m.StepsLeft = b
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[158])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto g
}
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, e, h, o, b, p, q, r, i, s, t, u, v, w, g, x int32
	var y, j, z, A, f, B, C, D, k, E, F, l, G, d int32
	var H, I, J, K int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = h + o
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = r<<1 + 6
	if int32(uint32(q)>>(uint(i)%32))&3 == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 10 {
		d = l1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if int32(uint32(w)>>(uint(i)%32))&2 != 0 {
		d = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	g = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494179, j)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = A
a:
	m.StepsLeft = c
	return d + 28
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 10 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn5410(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		d = l1
		goto a
	}
b:
	m.StepsLeft = c
	return 0
d:
	K = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = l1
	goto a
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F == 0 {
		d = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	d = l1
	goto a
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, p, q, r, i, j, k, s, t, u, v, w, x int32
	var y, z, A, B, C, l, D, d, E, F, n int32
	var e, G, o float64
	f = 3
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == f {
		l = f
		goto d
	}
	if uint32(h) < 4 {
		l = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p + -3 {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
b:
	d = 2
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = F
n:
	m.StepsLeft = b
	return n + 28
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = l
	n = l1
	goto n
a:
	d = 3
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C == 0 {
		goto b
	}
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	c = A + 8
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z == 0 {
		goto b
	}
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if v == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if w == 0 {
		goto b
	}
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 2
	if j == 0 {
		d = k
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if s != 48 {
		goto a
	}
	d = k
	goto c
h:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(e, e) != 0 {
		o = e
		goto o
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)))
	o = G
o:
	if base.F64_eq(o, float64(0)) != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
}
func Fn4054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, s, t, I, e, j, J, u, v, k, w, g, h, K, x int32
	var L, N, y, l, z, n, o, O, P, f, Q, p, R, S, A, T int32
	var U, V, d, i, W, B, X, Y, C, D, E, q, Z, r, aa, ab int32
	var c, F, ac int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if s != 0 {
		d = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(I)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j+(J|u)<<2)))
	if v == -1 {
		goto d
	}
	k = j + v
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == e {
		n = k
		goto e
	}
	g = k
	h = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != u {
		goto a
	}
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != L {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn7207(m, h+16, e+16, x)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		n = g
		goto e
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto d
	}
	l = j + y
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != e {
		g = l
		h = z
		goto g
	}
	n = l
e:
	o = n
h:
	if o != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn4055(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b
	return O
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+44))
	B = i + W + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X == 1 {
		E = B
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(C) < uint32(i) {
		goto k
	}
	D = i
l:
	E = Y + B - D
j:
	q = E << 4
	Z = *(*int32)(unsafe.Add(a, _consts[160]))
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	if uint32(q) <= uint32(Z-r) {
		goto m
	}
	m.StepsLeft = b - 1
	aa = Fn3574(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	F = 262144
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
i:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Q != 2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if p&1 == 0 {
		A = p
		goto o
	}
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	S = *(*int32)(unsafe.Add(a, uint32(R+p)))
	A = S
o:
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3646(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = f
	d = f
	goto c
d:
	o = 0
	goto h
b:
	m.StepsLeft = b
	return 0
k:
	D = C
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[161])) = r + q
	c = r
	F = 0
	goto n
}
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, j, s, e, t, u, v, k, d, w, x, g, y, z, l int32
	var n, A, h, o, B, f, C, p, D, E, q, i int32
	var F, G int64
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = j + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(u)>>(uint(v<<1+6)%32))&3 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 10 {
		goto d
	}
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
e:
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	q = d
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	i = l1
a:
	m.StepsLeft = c
	return i + 28
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
	goto g
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	Fn3620(m, l0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = z
		goto a
	}
f:
	m.StepsLeft = c
	return 0
h:
	if g&65280 == 0 {
		f = b
		goto b
	}
	if g&255 != 10 {
		h = b
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if A == 0 {
		f = n
		goto b
	}
	h = n
i:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	f = h
b:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	i = l1
	goto a
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, p, e, q, r, s, t, h, j, u, f, v, k, w int32
	var l, x, d, y, z, A, B, C, D, n, E, o, F, G, H int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p&1 == 0 {
		goto d
	}
	if g == 10 {
		goto e
	}
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
f:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	d = c
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	m.StepsLeft = b - 1
	A = Fn5240(m, z, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	d = c
	goto b
d:
	if g != 0 {
		h = c
		j = g
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	h = 11252440
	j = t
g:
	if j&255 != 10 {
		f = h
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	f = u + 8
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, j, k, x, e, l, y, n, z, o, f, A, B, g, C int32
	var c, p, q, D, E, F, G, H, r, I, J, h, K, s, L, t int32
	var N, O, P, i, Q, u, R, v, S, T, U int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 12 {
		e = d
		l = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	e = k
	l = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l&255 + -8 {
	case 0:
		o = e
		goto c
	default:
	case 2:
		goto g
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 28
c:
	f = l0 + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	p = B
i:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, q, p, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if z != 8 {
		goto a
	}
	o = n + 8
	goto c
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = g
	p = g
	goto i
b:
	m.StepsLeft = b
	return 0
}
func Fn4378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, v, h, k, w, e, i, l, j, x, d, y, z, A int32
	var B, n, o, C, D, E, p, F, G, H, I, f, J, q, r, s int32
	var g int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t != 0 {
		c = l1
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 11252440
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v + -6 {
	case 0:
		goto f
	default:
		g = 0
	case 2:
		goto g
	}
c:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < f {
		s = f
		goto h
	}
	r = q + f
	if r < 0 {
		goto b
	}
	s = r
h:
	if uint32(s) < uint32(q) {
		g = 1
		goto c
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, p, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = base.B2i32(H != 0)
	goto c
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 4 {
		o = c
		goto i
	}
	if h != 10 {
		e = c
		i = h
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	e = k + 8
	i = w
j:
	l = i & 255
	if uint32(l) < 6 {
		n = i
		goto k
	}
	if l != 6 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < x {
		goto b
	}
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	z = Fn5102(m, j+16, y, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 4 {
		g = d
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	n = B
k:
	if n&255 != 4 {
		goto l
	}
	o = e
i:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	f = C
	goto d
l:
	m.StepsLeft = b - 1
	D = Fn5109(m, e, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto d
}
func Fn4392(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3655(m, i, s, c+12, t+u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = B
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 12 < uint32(f) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(D)>>(uint(f<<1)%32))&64 != 0 {
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + J
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	h = l1 + 28
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	H = Fn4389(m, l0, l1, f, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto d
g:
	l = f + -1
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(n) {
		o = l
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if E&64 == 0 {
		goto e
	}
	o = n
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o<<4)+11)))
	if G&2 == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn4404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, d, t, c, j, k, f, l, u, n, v, w, x, y, o int32
	var z, e, A, B, g, C, p, D, E, h, F, q, G, r, H, I int32
	var J int32
	var K int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = i + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = j + -1
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(k) < uint32(l) {
		n = k
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if u&64 == 0 {
		goto b
	}
	n = l
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n<<4)+11)))
	if w&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3614(m, f, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
f:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if F == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 28
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if p&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn4406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, j, s, t, c, k, u, d, l, n, f, o, v, p, w int32
	var x, y, z, q, A, e, B, C, h, D, r, E, F int32
	var G int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j == 0 {
		goto e
	}
	if j != 10 {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s + 8
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = k + u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l + -1
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(n) < uint32(o) {
		p = n
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if v&64 == 0 {
		goto b
	}
	p = o
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+p<<4)+11)))
	if x&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3614(m, f, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
g:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if r&65280 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto d
}
func Fn4413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, x, f, i, j, k, l, y, n, z, A, o, B, C, p int32
	var c, d, D, g, E, q, F, r, G, H, I, J, s, K, t, L int32
	var u, N, v, w, O, P int32
	h = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(e)>>(uint(i)%32))&h != 0 {
		n = f
		goto g
	}
	j = 2
	if i != 10 {
		c = h
		d = j
		goto a
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if int32(uint32(e)>>(uint(y)%32))&k == 0 {
		c = k
		d = j
		goto a
	}
	n = l + 8
g:
	if e != 512 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	o = Fn5264(m, 11252012, A)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto h
	}
	p = 0
i:
	if p != 0 {
		goto b
	}
	c = 1
	d = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	if I == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
b:
	c = 0
	d = 3
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = C
	goto i
d:
	m.StepsLeft = b
	return 0
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s == 18 {
		goto k
	}
	if s == 34 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = d
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	O = Fn3659(m, l0, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
f:
	m.StepsLeft = b
	return v
l:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		m.StepsLeft = b
		return l1 + 56
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if L != 1 {
		v = t
		goto f
	}
	w = t
	goto e
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N == 1 {
		w = u
		goto e
	}
	v = u
	goto f
}
func Fn4414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, e, f, g, u, v, h, i, w, x, y, j, z, A, k int32
	var B, C, l, c, n, D, o, p, E, q, F, r, s, G, H int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if int32(uint32(d)>>(uint(f)%32))&1 != 0 {
		j = e
		goto b
	}
	g = 0
	if f == 10 {
		goto g
	}
	if f != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	if v != 0 {
		goto h
	}
	h = 1
	c = int32(uint32(d)>>(uint(h)%32)) & h
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto i
	}
	if n == 34 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	o = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = o
	m.StepsLeft = b
	return l1 + 28
b:
	if d != 512 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	k = Fn5264(m, 11252012, A)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	l = 0
n:
	if l != 0 {
		goto d
	}
	c = 0
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(d)>>(uint(w)%32))&1 == 0 {
		c = g
		goto a
	}
	j = i + 8
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	c = 1
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = C
	goto n
e:
	m.StepsLeft = b - 1
	G = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return G
f:
	m.StepsLeft = b
	return r
j:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
k:
	o = 3
	goto l
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if E != 1 {
		r = p
		goto f
	}
	s = p
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if F == 1 {
		s = q
		goto e
	}
	r = q
	goto f
}
func Fn4420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, d, u, v, c, w, h, i, j, x, y, z, A, k, l int32
	var B, n, o, p, C, D, E, F, q, f, G, H, r, I, J, K int32
	var s, L, N, O, g int32
	var P int64
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u != 7 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = P
	i = l0 + v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	m.StepsLeft = b - 1
	j = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	y = Fn5217(m, j, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+12)) = y
	g = l1 + 28
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 10 {
		n = d
		o = k
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = B
f:
	p = o & 255
	switch p {
	case 0:
		q = 8464064
		goto d
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn3416(m, p)
	a = m.M
	b = m.StepsLeft
	f = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+12)) = -1
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	if J == r {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = K
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	f = q
	goto c
h:
	q = 8477836
	goto d
g:
	f = 8481809
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if L != 1 {
		g = s
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto b
}
func Fn4456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, c, e, q, f, r, s, g, t, u, d, h, v, w, i int32
	var x, y, z, A, B, C, D, E, l, F, G, j, H, n, I, o int32
	var J, K, L int32
	k = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	d = k
	h = s
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	m.StepsLeft = b - 1
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if y != 15 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return L + 28
e:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4452(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, i, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, j, k, l, q, r, e, n, f, s, g, t, u, d, h int32
	var v, w, i, x, y, z, A, B, C, D, E, o, F, G int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l != 0 {
		e = k
		n = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	e = 11252440
	n = r
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&255 != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	h = s
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	m.StepsLeft = b - 1
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if y != 15 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return G + 28
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn4452(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, i, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, D, E, c, F, f, G, o, p, j, k, q, r, H, I int32
	var s, g, t, h, u, J, K, l, d, n, L, v, N, w, O, P int32
	var Q, R, x, S, y, z, T, A, U, B, C, V, W int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D + -8 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
j:
	l = i
	d = 0
b:
	n = l0 + l
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if L == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
i:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	e = K + 8
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if c == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f == c {
		l = i
		d = 1
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if G&1 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if o != 0 {
		goto m
	}
	u = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = J
	d = u
	goto b
a:
	u = h
	goto n
l:
	s = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == c)
	if g == c {
		h = t
		goto a
	}
	if g != 0 {
		s = g
		goto o
	}
	h = t
	goto a
m:
	p = o + 1
	j = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = p + -1
	q = 0
	r = base.B2i32(k != q)
	if k == q {
		h = r
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+284))
	I = *(*int32)(unsafe.Add(a, uint32(H+j)))
	if I != c {
		p = k
		j = j + 4
		goto p
	}
	h = r
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 18 {
		goto q
	}
	if x == 34 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	y = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = y
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
f:
	m.StepsLeft = b
	return B
r:
	if d != 0 {
		goto u
	}
	m.StepsLeft = b
	return l1 + 56
q:
	if d == 0 {
		goto v
	}
	m.StepsLeft = b
	return l1 + 56
s:
	y = 3
	goto t
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if T != 1 {
		B = z
		goto f
	}
	C = z
	goto e
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if U == 1 {
		C = A
		goto e
	}
	B = A
	goto f
}
func Fn4469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, C, f, D, l, n, i, j, o, p, E int32
	var F, q, g, r, h, s, G, H, I, d, J, K, t, L, u, v int32
	var N, w, O, x, y, P, Q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k + -8 {
	case 0:
		goto h
	case 1:
		goto c
	case 2:
		goto i
	default:
	}
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3620(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	d = 0
d:
	J = *(*int32)(unsafe.Add(b, _consts[103]))
	if J == 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return K
j:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t == 18 {
		goto l
	}
	if t == 34 {
		goto m
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	u = 2
o:
	*(*int32)(unsafe.Add(b, uint32(l0+L)+8)) = u
	m.StepsLeft = a
	return l1 + 28
i:
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	e = H + 8
	goto g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn4831(m, 0, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if c == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(C)+16))
	if f != c {
		goto q
	}
	d = 1
	goto d
p:
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+G)+8)) = 0
	goto k
b:
	m.StepsLeft = a
	return 0
q:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if l != 0 {
		goto s
	}
	s = 0
t:
	d = s
	goto d
a:
	s = h
	goto t
r:
	q = f
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto a
	}
	if g != 0 {
		q = g
		goto u
	}
	h = r
	goto a
s:
	n = l + 1
	i = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n + -1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+284))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		n = j
		i = i + 4
		goto v
	}
	h = p
	goto a
e:
	m.StepsLeft = a - 1
	P = Fn3659(m, l0, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = a
	return P
f:
	m.StepsLeft = a
	return x
m:
	if d != 0 {
		goto w
	}
	m.StepsLeft = a
	return l1 + 56
l:
	if d == 0 {
		goto x
	}
	m.StepsLeft = a
	return l1 + 56
n:
	u = 3
	goto o
x:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if N != 1 {
		x = v
		goto f
	}
	y = v
	goto e
w:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if O == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, e, t, f, g, u, h, i, v, w, x, y, z int32
	var A, B, c, C, D, j, E, k, l, F, n, G, o, p, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s + -8 {
	case 0:
		f = d
		goto a
	default:
	case 2:
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
b:
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = A & 1
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, u, i, v+h&-2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	c = y ^ i
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if t != 8 {
		goto h
	}
	f = e + 8
	goto a
c:
	m.StepsLeft = b
	return 0
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	H = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.StepsLeft = b
	return H
e:
	m.StepsLeft = b
	return o
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if F != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if G == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, e, j, k, E, c, l, n, o, F, p, q, r, G int32
	var H, I, J, s, f, K, L, t, N, h, O, u, P, v, Q, R int32
	var S, w, T, x, U, V, g, W, X, y, Y, i, Z, z, aa, A int32
	var ab, ac, ad, B int32
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch j + -8 {
	case 0:
		w = e
		goto c
	default:
		c = e
		l = j
	case 2:
		goto g
	}
h:
	if l&255 == 8 {
		w = c
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 10 {
		p = c
		q = n
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = F
i:
	r = q & 255
	switch r {
	case 0:
		s = 8464064
		goto d
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn3416(m, r)
	a = m.M
	b = m.StepsLeft
	f = J
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8431018, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = t
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if O == t {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = S
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + T
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	g = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		y = 6
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	y = 262
n:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = ad + 28
	goto m
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	c = k + 8
	l = E
	goto h
d:
	f = s
	goto a
k:
	s = 8477836
	goto d
j:
	f = 8481809
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = I + 16
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4517(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, o, p, q, r, s, t, u, d, g, v, h, e, i, w int32
	var j, f, x, y, k, z, A, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if n&2 == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	o = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c
	return o
d:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if h&65280 != 0 {
		f = g
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 == 0 {
		goto c
	}
	f = i
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto g
}
func Fn4528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, s, e, t, u, d, f, v, h, w, x int32
	var g, y, i, z, j, A, B, C, k, D, E, F, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if n&2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 10 {
		d = e
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	d = u + 8
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if h&65280 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if C != 4 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if k <= D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto h
}
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return q
c:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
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
	if j != 0 {
		e = i
		k = j
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	e = 11252440
	k = v
d:
	if k&255 != 10 {
		d = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	d = w + 8
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 == 0 {
		l = g
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	l = z
f:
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
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto h
}
func Fn4609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, u, g, h, v, i, w, j, x, y, z, d, A, e int32
	var B, k, C, l, D, E, F, G, n, H, o, p, I, q, J, r int32
	var s, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u + -7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4608(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
b:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	y = Fn4607(m, x, f, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto h
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if v == 7 {
		j = h
		goto b
	}
	i = h
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto j
	}
	if n == 34 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
	o = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = o
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return r
k:
	if d != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	o = 3
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if I != 1 {
		r = p
		goto e
	}
	s = p
	goto d
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J == 1 {
		s = q
		goto d
	}
	r = q
	goto e
}
func Fn4613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, c, v, g, h, w, i, x, j, y, z, A, d, B int32
	var e, C, k, D, l, E, F, G, H, n, I, o, p, J, q, K int32
	var r, s, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4608(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn4607(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto j
	}
	if n == 34 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
	o = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
e:
	m.StepsLeft = b
	return r
k:
	if d != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	o = 3
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J != 1 {
		r = p
		goto e
	}
	s = p
	goto d
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K == 1 {
		s = q
		goto d
	}
	r = q
	goto e
}
func Fn4615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, c, v, g, h, w, i, x, j, y, z, A, d, B int32
	var e, C, k, D, l, E, F, G, H, n, I, o, p, J, q, K int32
	var r, s, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4608(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn4607(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto h
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto j
	}
	if n == 34 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
	o = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
e:
	m.StepsLeft = b
	return r
k:
	if d != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	o = 3
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J != 1 {
		r = p
		goto e
	}
	s = p
	goto d
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K == 1 {
		s = q
		goto d
	}
	r = q
	goto e
}
func Fn4621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, h, d, e, i, j, x, k, l, y, n, z, A, B, c, f int32
	var g, C, o, D, p, E, F, G, H, q, I, r, s, J, t, K int32
	var u, v, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 10 {
		k = e
		l = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = x
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	n = l & 255
	if y == n {
		goto g
	}
	c = 0
	f = d
a:
	g = l0 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
b:
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
g:
	if !(4 <= uint32(n)) {
		c = 1
		f = d
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5164(m, h, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c = z
		f = B
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 18 {
		goto i
	}
	if q == 34 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = r
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.StepsLeft = b
	return L
e:
	m.StepsLeft = b
	return u
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	r = 3
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J != 1 {
		u = s
		goto e
	}
	v = s
	goto d
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K == 1 {
		v = t
		goto d
	}
	u = t
	goto e
}
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, h, i, x, j, k, l, e, n, y, z, A, B, f, c int32
	var g, C, o, D, p, E, F, G, H, q, I, r, s, J, t, K int32
	var u, v, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h != 10 {
		j = d
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = x
f:
	l = k & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l == y {
		goto g
	}
	f = e
	c = 0
a:
	g = l0 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
b:
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
g:
	if !(4 <= uint32(l)) {
		f = e
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5164(m, j, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = B
		c = z
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 18 {
		goto i
	}
	if q == 34 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = r
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.StepsLeft = b
	return L
e:
	m.StepsLeft = b
	return u
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	r = 3
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J != 1 {
		u = s
		goto e
	}
	v = s
	goto d
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K == 1 {
		v = t
		goto d
	}
	u = t
	goto e
}
func Fn4626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, t, f, h, g, i, u, v, d, j, w, x, y, c int32
	var z, A, k, B, l, n, C, o, D, p, q, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s != 10 {
		f = e
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t + 8
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if i == 0 {
		goto g
	}
	if i != 10 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	d = u + 8
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == w {
		goto h
	}
	c = 0
b:
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	if z == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A
g:
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	if !(4 <= uint32(j)) {
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5164(m, f, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	c = x
	goto b
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k == 18 {
		goto j
	}
	if k == 34 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	l = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = l
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	E = Fn3659(m, l0, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.StepsLeft = b
	return E
e:
	m.StepsLeft = b
	return p
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	l = 3
	goto m
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C != 1 {
		p = n
		goto e
	}
	q = n
	goto d
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if D == 1 {
		q = o
		goto d
	}
	p = o
	goto e
}
func Fn4763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, g, x, y, c, d, z, A, B, l, C, n, D, o, p int32
	var h, E, F, j, e, q, r, s, G, k, t, H, i, I, u, J int32
	var K, L, N, O, P, v int32
	var Q int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 7 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(c) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = B + c<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		e = l
		goto c
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3609(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
i:
	m.StepsLeft = b
	return v + 28
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4165(m, g, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4169(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q&65280 == 0 {
		i = e
		goto e
	}
	if q&255 != 10 {
		k = e
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		i = s
		goto e
	}
	k = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	i = k
e:
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(u))) = Q
	v = l1
	goto i
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (D|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != -1 {
		goto l
	}
	j = 0
m:
	if j == 0 {
		goto b
	}
	e = j
	goto c
l:
	h = n + p
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != c {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F == 0 {
		j = h
		goto m
	}
n:
	o = h + 12
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn4786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, d, t, h, i, u, v, j, k, w, x, y, z, A, f int32
	var l, B, n, C, D, E, F, g, o, G, p, q, H, r, e int32
	var I int64
	_, _ = x, C
	s = m.G0
	c = s - 48
	m.G0 = c
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	m.StepsLeft = b - 1
	d = Fn4904(m, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 16
	i = d + h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = v + h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if w&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn4906(m, k, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b - 1
	Fn5353(m, 8478835, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 2147483647
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		e = f
		goto b
	}
	if l&128 == 0 {
		q = f
		goto c
	}
	r = f
e:
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	e = r
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = q
	goto b
d:
	m.StepsLeft = b - 1
	C = Fn4906(m, k, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	m.StepsLeft = b - 1
	Fn5353(m, 8478991, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = -2147483648
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		e = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	p = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	if o&128 != 0 {
		r = g
		goto e
	}
	q = g
	goto c
}
func Fn4792(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, A, c, B, k, l, n, C, D, E, e, o, d, p, F, q int32
	var G, r, H, s, t, f, u, g, I, v, J, w, x, h, y, z int32
	var K, i, L int32
	var N int64
	_ = D
	j = 0
	A = m.G0
	c = A - 192
	m.G0 = c
	B = 11253020
	k = -1
	l = j
	n = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 1 {
		d = l
		p = n
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if C != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[164])) = 2672
f:
	D = 256
	E = *(*int32)(unsafe.Add(b, _consts[165]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[165])) = e
	o = c + 12
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = o
	d = E
	p = 0
e:
	if p != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, _consts[166]))
	q = F
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5259(m, 11252608, 2673)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[166]))
	if q != r {
		q = r
		goto i
	}
	m.StepsLeft = a - 1
	Fn3227(m, B)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(b, _consts[165])) = d
	m.G0 = c + 192
	m.StepsLeft = a
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = int32(m.ExcTag)
	N = int64(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, _consts[165])) = d
	s = *(*int32)(unsafe.Add(b, _consts[145]))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[167]))
	if uint32(t) < 2 {
		goto b
	}
	f = s + 4
	u = t<<2 + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g&1 != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = I | 256
n:
	v = u + -4
	if v != 0 {
		f = f + 4
		u = v
		goto m
	}
b:
	goto j
k:
	w = int32(N)
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(w+4)))
	h = *(*int32)(unsafe.Add(b, uint32(w)))
	y = c + 12
	z = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(h)))
	if K == y {
		goto o
	}
	i = 0
p:
	if i != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn6904(m, h, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = i
	l = d
	n = x
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = z
	goto p
}
func Fn4854(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, z, c, l, n, o, p, A, B, q, d, g, h, r, i, s int32
	var e, C, D, t, E, u, F, G, H, v, w, j, x, y, I, k int32
	var J int32
	var K int64
	f = 0
	z = m.G0
	c = z - 192
	m.G0 = c
	l = -1
	n = f
	o = f
	p = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 1 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, _consts[165]))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	q = 0
	d = A
	g = B
f:
	h = q
	r = p
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h {
	case 0:
		goto g
	default:
	}
	if r != 0 {
		goto h
	}
	e = g + -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == -1 {
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = C + (D<<1&8^24)*e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(t)+8)))
	if E == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	F = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if F <= -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4844(m, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto k
	}
b:
	e = e + -1
	goto i
e:
	q = 1
	d = n
	g = o
	goto f
g:
	i = c + 16
	*(*int32)(unsafe.Add(b, _consts[165])) = i
	s = c + 12
	if s != 0 {
		*(*int32)(unsafe.Add(b, uint32(i)+4)) = 1
		*(*int32)(unsafe.Add(b, uint32(i))) = s
		h = 1
		r = 0
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(b, _consts[165])) = d
	h = 0
	goto a
j:
	*(*int32)(unsafe.Add(b, _consts[165])) = d
	m.G0 = c + 192
	m.StepsLeft = a
	return
k:
	H = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	m.StepsLeft = a
	return
l:
	v = int32(K)
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(v+4)))
	j = *(*int32)(unsafe.Add(b, uint32(v)))
	x = c + 12
	y = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if y == 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(j)))
	if I == x {
		goto n
	}
	k = 0
o:
	if k != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn6904(m, j, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = k
	n = d
	o = g
	p = w
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = y
	goto o
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, w, x, g, y, z, d, h, l, c, A, B, i, n, o int32
	var p, q, j, r, s, C, t, D, u, v, k int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == e {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 == 0 {
		k = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = x
e:
	u = t
	v = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	k = v
a:
	m.StepsLeft = b
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if l3 != 0 {
		goto g
	}
	m.StepsLeft = b
	return -1
d:
	g = l0 + 16
	if uint32(f) < 3 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y != 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8487452, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	goto b
i:
	d = l0 + 17
	h = f + -2
	m.StepsLeft = b - 1
	l = Fn7206(m, d, 0, h)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto k
	}
	c = h
l:
	if uint32(h) <= uint32(c) {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g+c+1))))
	if A == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8487423, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
j:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	i = 0
	n = d + c + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - c + -2
	m.StepsLeft = b - 1
	q = Fn7206(m, n, i, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto o
	}
	j = p
p:
	if c+j+2 == o {
		goto q
	}
	r = j + 1
r:
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + s + 2
	if l3 == 0 {
		k = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = C - s + -2
	goto e
k:
	c = l - d
	goto l
o:
	j = q - n
	goto p
q:
	r = i
	goto r
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = D
	v = -1
	goto f
}
func Fn4913(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, i, f, o, p, q, c, r, d, s, t, g, u, v, e, w int32
	var j, x, k, l, y, z, h, A, B int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(p)
	q = 12333
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	m.StepsLeft = b
	return l0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v & -513
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, h+17, h+16, d)
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(B)
	m.StepsLeft = b
	return l0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0 - i
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = x + 1
	if k == j {
		goto g
	}
	l = 16
	base.MemoryCopy(m, e+l, c+l, k)
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		h = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + -1
	h = e
	goto c
}
func Fn4927(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var v, e, k, l, g, w, n, o, x, p, y, q, h, f int32
	var a, r, i, s, b, t, j, u float64
	v = m.G0
	e = v - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	switch k + -5 {
	case 0:
		goto e
	default:
		n = k
	case 2:
		f = 0
		goto a
	}
f:
	if n&255 != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = 0
	o = 0
	x = *(*int32)(unsafe.Add(d, uint32(l0)))
	m.StepsLeft = c - 1
	p = Fn5176(m, x, o, e+8)
	d = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if p == 0 {
		f = o
		goto a
	}
	if p != 5 {
		goto b
	}
	q = 0
	b = *(*float64)(unsafe.Add(d, uint32(e)+8))
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		h = q
		goto c
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto h
	}
	if base.F64_lt(b, float64(-2.147483648e+09)) == 0 {
		goto i
	}
h:
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), t)), b)
	if base.F64_lt(j, float64(0)) != 0 {
		goto j
	}
	u = j
k:
	h = base.I32_trunc_sat_f64_u(u)
c:
	if base.F64_ne(b, base.F64_convert_i32_s(h)) != 0 {
		f = q
		goto a
	}
b:
	f = 1
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	l = 0
	a = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 9218868437227405311 < base.I64_reinterpret_f64(a)&9223372036854775807 {
		g = l
		goto d
	}
	if base.F64_gt(a, float64(2.147483647e+09)) != 0 {
		goto l
	}
	if base.F64_lt(a, float64(-2.147483648e+09)) == 0 {
		goto m
	}
l:
	r = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(a, base.F64_mul(base.F64_trunc(base.F64_mul(a, float64(2.3283064365386963e-10))), r)), a)
	if base.F64_lt(i, float64(0)) != 0 {
		goto n
	}
	s = i
o:
	g = base.I32_trunc_sat_f64_u(s)
d:
	if base.F64_ne(a, base.F64_convert_i32_s(g)) != 0 {
		f = l
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	n = w
	goto f
m:
	g = base.I32_trunc_sat_f64_s(a)
	goto d
n:
	s = base.F64_add(base.F64_ceil(i), r)
	goto o
g:
	m.StepsLeft = c
	return 0
i:
	h = base.I32_trunc_sat_f64_s(b)
	goto c
j:
	u = base.F64_add(base.F64_ceil(j), t)
	goto k
}
func Fn4980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, r, g, k, s, e, c, h, d, t, u, v, w, l int32
	var x, y, z, A, n, B, C, D, f, E, F, o, G, H, i int32
	_ = p
	p = 11252060
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1 <= j {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto c
	}
	k = l1 + 8
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	e = l0
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(s) {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h + -159 {
	case 0:
		goto j
	case 1, 2:
		goto d
	case 3:
		goto k
	default:
	}
	if h != 62 {
		goto d
	}
i:
	m.StepsLeft = b
	return base.B2i32(e == 0)
c:
	m.StepsLeft = b
	return 1
f:
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	g = q + r*(j+-1)
	goto g
b:
	e = i
	c = c + -12
	goto h
d:
	if e < 2 {
		goto c
	}
	if h == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	f = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(F)
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
l:
	i = e + -1
	goto b
j:
	m.StepsLeft = b - 1
	n = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 671
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	i = e
	goto b
k:
	m.StepsLeft = b - 1
	d = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(u)
	v = 162
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	if l1 == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(l)
	if l != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	x = Fn4920(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	i = e
	goto b
a:
	m.StepsLeft = b
	return 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	goto e
}
func Fn5078(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var y, n, h, o, p, e, q, c, f, i, r, s, t, d, z, g int32
	var j, k, u, l, v, w, A, B, x, C int32
	_ = y
	y = 0
	n = 1
	h = *(*int32)(unsafe.Add(b, _consts[150]))
	o = *(*int32)(unsafe.Add(b, _consts[146]))
	if h+n == o {
		goto b
	}
	if h == 0 {
		x = n
		goto c
	}
	p = -4
	e = *(*int32)(unsafe.Add(b, _consts[148]))
	q = 2
	c = e + 4
	f = e + o<<(uint(q)%32) + p
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(c) {
		goto d
	}
	i = c + -4
	r = p - e + c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = r + s
	d = i + s
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	if z&3 != 1 {
		i = d
		r = t
		goto e
	}
	g = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = g + -4
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k&3 == 1 {
		g = j
		goto f
	}
	u = g + 0
	if uint32(u) <= uint32(d) {
		c = d
		f = u
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	l = t >> 2
	if uint32(l) < 524288 {
		v = l
		goto g
	}
	v = l&524287 | 524288
g:
	w = k & -4
	A = *(*int32)(unsafe.Add(b, uint32(w)+4))
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = A&-1073740801 + v<<10
	if uint32(e+h<<(uint(q)%32)) < uint32(j) {
		c = i + 8
		f = j
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(b, _consts[150]))
	x = B + 1
c:
	C = 0
	*(*int32)(unsafe.Add(b, _consts[146])) = x
	*(*int32)(unsafe.Add(b, _consts[149])) = C
b:
	m.StepsLeft = a
	return
}
func Fn5122(m *base.Module, l0 int32) float64 {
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
	switch j + -1 {
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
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
	if u != -1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
l:
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if B == 5 {
		goto m
	}
	h = float64(1)
n:
	e = h
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r != 0 {
		goto o
	}
	g = float64(0)
p:
	e = g
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn143(m, o+16, 0)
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
o:
	g = float64(1)
	goto p
m:
	h = F
	goto n
}
func Fn5245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, h, i, j, k, l, u, v, c, f, w, n, o, x int32
	var y, g, e, z, p, q, r, A, B, C, D int32
	var E int64
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i + h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 24
	u = base.I32_div_u_s((l1-k)>>4*l, l)
	if j != u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = j
	f = i<<4 + k + -24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w == 0 {
		c = c + -1
		f = f + -16
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(n) < uint32(c) {
		goto d
	}
	o = c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	if v&16711680 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	y = *(*int32)(unsafe.Add(a, _consts[173]))
	g = x * 12
	e = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != l0 {
		goto g
	}
	p = e + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(q) < uint32(c) {
		goto h
	}
	r = c
i:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
g:
	g = g + -12
	e = e + 12
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	o = n
	goto e
h:
	r = q
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto l
k:
	m.StepsLeft = b
	return
}
func Fn5286(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var a, f, c, d, u, v, w, x, y, z, A, B, C, g, l, D int32
	var h, n, E, i, o, F, j, p, G, k, q, H, r, s, I, t int32
	a = l0
	f = l1
	c = 5381
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !(uint32(f) < 8) {
		d = 33
		u = int32(*(*int8)(unsafe.Add(b, uint32(a))))
		v = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
		w = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
		x = int32(*(*int8)(unsafe.Add(b, uint32(a+3))))
		y = int32(*(*int8)(unsafe.Add(b, uint32(a+4))))
		z = int32(*(*int8)(unsafe.Add(b, uint32(a+5))))
		A = int32(*(*int8)(unsafe.Add(b, uint32(a+6))))
		B = int32(*(*int8)(unsafe.Add(b, uint32(a+7))))
		a = a + 8
		f = f + -8
		c = (((((((c*d+u)*d+v)*d+w)*d+x)*d+y)*d+z)*d+A)*d + B
		goto g
	}
	switch f {
	default:
		t = c
	case 1:
		goto h
	case 2:
		k = a
		q = c
		goto a
	case 3:
		goto i
	case 4:
		i = a
		o = c
		goto b
	case 5:
		goto j
	case 6:
		g = a
		l = c
		goto c
	case 7:
		goto k
	}
l:
	m.StepsLeft = e
	return t | -2147483648
d:
	I = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	t = s*33 + I
	goto l
a:
	H = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	r = k + 1
	s = q*33 + H
	goto d
e:
	G = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	k = j + 1
	q = p*33 + G
	goto a
b:
	F = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	j = i + 1
	p = o*33 + F
	goto e
f:
	E = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = h + 1
	o = n*33 + E
	goto b
c:
	D = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	h = g + 1
	n = l*33 + D
	goto f
k:
	C = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	g = a + 1
	l = c*33 + C
	goto c
h:
	r = a
	s = c
	goto d
i:
	j = a
	p = c
	goto e
j:
	h = a
	n = c
	goto f
}
func Fn5415(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, v, w, x, j, d, f, k, g, y, l, n, h, o int32
	var p, q, e, i, z, A, r, s, B, C, D, E, F, G, H int32
	t = 0
	c = *(*int32)(unsafe.Add(b, _consts[174]))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u == t {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
b:
	j = 8
	if uint32(j) < uint32(l0) {
		goto c
	}
	d = j
d:
	if 3072 < uint32(l0) {
		goto e
	}
	f = d + -1
	if 64 < uint32(l0) {
		goto f
	}
	g = int32(uint32(f) >> 3)
g:
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = g << 2
	n = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[175])))
	h = y + n
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(h) < uint32(o) {
		goto h
	}
	p = h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	q = c + l + 20
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	A = *(*int32)(unsafe.Add(b, uint32(e+n+-4)))
	r = z ^ A
	s = 16711935
	if i != base.I32_rotr(r&s, int32(8))|base.I32_rotr(r, int32(24))&s {
		goto l
	}
k:
	*(*int32)(unsafe.Add(b, uint32(q))) = i
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	d = l0
	goto d
l:
	m.StepsLeft = a - 1
	Fn5368(m, 8501855)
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
	if 2093056 < uint32(l0) {
		goto m
	}
	m.StepsLeft = a - 1
	D = Fn5378(m, c, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
f:
	k = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-k)%32)) - k<<2 + 104
	goto g
h:
	p = o
	goto i
j:
	m.StepsLeft = a - 1
	B = Fn5377(m, c, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
m:
	m.StepsLeft = a - 1
	F = Fn5379(m, c, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
}
func Fn5438(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, s, t, u, v, w, x, h, i, k, j, l, y, f, n int32
	var z, e, g, A, B, C, o, p, D, E, q, r int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[174]))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == d {
		h = d
		i = d
		k = d
		j = d
		l = d
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+216))
	u = *(*int32)(unsafe.Add(a, uint32(b)+212))
	v = *(*int32)(unsafe.Add(a, uint32(b)+208))
	w = *(*int32)(unsafe.Add(a, uint32(b)+204))
	x = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h = w
	i = v
	k = u
	j = x
	l = t
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if y != 1 {
		goto a
	}
	f = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 30 {
		goto a
	}
	n = f << 2
	z = *(*int32)(unsafe.Add(a, uint32(b+20+n)))
	e = z
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	C = *(*int32)(unsafe.Add(a, uint32(e+B+-4)))
	o = A ^ C
	p = 16711935
	if g == base.I32_rotr(o&p, int32(8))|base.I32_rotr(o, int32(24))&p {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	Fn5368(m, 8501855)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	Fn5371(m, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if l0 != 0 {
		goto h
	}
	if i != 0 {
		goto d
	}
	if h != 0 {
		goto d
	}
	q = 0
	if j == q {
		r = q
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	r = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
h:
	m.StepsLeft = c
	return
g:
	f = f + 1
	goto f
c:
	m.StepsLeft = c
	return
}
func Fn5441(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, d, h, r, s, t, i, u, e, v, j, f, w, k, l int32
	var n, g, o, x, y, p, z, A, B int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[174]))
	if l0 == c {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	d = l0 - q
	m.StepsLeft = b - 1
	h = Fn5385(m, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	if s != 1 {
		goto c
	}
	if h == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	base.MemoryFill(m, d, t, h)
c:
	i = d & 2097151
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5380(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = d & -2097152
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != c {
		goto f
	}
	j = int32(uint32(i) >> 12)
	f = *(*int32)(unsafe.Add(a, uint32(e|j<<2)+416))
	if !(-1 < f) {
		w = *(*int32)(unsafe.Add(a, uint32(c)+8))
		k = f << 2 & 124
		l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = w - l
		n = c + k
		g = *(*int32)(unsafe.Add(a, uint32(n)+20))
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		o = 16711935
		x = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(d+l+-4))) = base.I32_rotr(g&o, int32(8)) | base.I32_rotr(g, int32(24))&o ^ x
		*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
		m.StepsLeft = b
		return
	}
	if d&4095 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = f & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - p<<12
	m.StepsLeft = b - 1
	Fn5381(m, c, e, j, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var j, d, s, A, k, t, u, v, l, h, n, o, B, b, c, w int32
	var x, p, q, y, z, e, f, g, r int32
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = j
	if l2 < j {
		goto b
	}
	if uint32(l1) <= uint32(d) {
		goto b
	}
	s = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch A + -43 {
	case 0:
		goto g
	default:
		l = l3
		h = d
		n = s
		o = s
	case 2:
		goto h
	}
c:
	if uint32(l1) <= uint32(h) {
		r = j
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32((B+-48)&255) {
		r = j
		goto d
	}
	b = h
	c = 0
i:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(l1) <= uint32(b) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 9 < uint32((w+-48)&255) {
		goto e
	}
	x = b + 1
	p = c*10 + w + -48
	if uint32(p) <= uint32(l) {
		b = x
		c = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l4
	e = x
	f = 0
	g = p
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	r = f
d:
	m.StepsLeft = i
	return r
f:
	l = l3
	h = u
	n = v
	o = 0
	goto c
b:
	u = d
	v = 0
	goto f
h:
	t = 1
	u = d + t
	v = t
	goto f
g:
	k = 1
	l = l3 - l2
	h = d + k
	n = k
	o = k
	goto c
e:
	q = 1
	if base.B2i32(l2 < 0)|(n^q) != 0 {
		e = b
		f = q
		g = c
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 126
		y = 0
		e = b
		f = y
		g = y
		goto a
	}
	if o != 0 {
		e = b
		f = q
		g = c + l2
		goto a
	}
	if !(c <= l2) {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 115
		e = b
		f = 0
		g = c
		goto a
	}
	z = 1
	e = b
	f = z
	g = l2 - c + z
	goto a
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	h := m.M
	var a, b, f, i, j, k, p, g, c, d, l, q, n, o int32
	a = l0
	b = 0
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	f = *(*int32)(unsafe.Add(h, uint32(a)))
	i = int32(uint32(f) >> 16)
	switch i + -32768 {
	case 0:
		g = 0
		goto b
	case 1:
		goto d
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto e
	case 3:
		goto f
	default:
	case 13:
		goto g
	case 24:
		goto h
	case 25:
		goto i
	case 41, 45, 47, 49, 51:
		goto j
	}
	if f <= -1 {
		c = a
		d = b
		goto a
	}
	n = a
	o = b
k:
	a = n + 4
	b = o
	goto c
a:
	l = i & 32767
	if uint32(l) <= 63 {
		goto l
	}
	m.StepsLeft = e
	return 0
b:
	m.StepsLeft = e
	return g
g:
	if l1 != 1 {
		c = a
		d = b
		goto a
	}
	g = a
	goto b
i:
	if b != 0 {
		goto m
	}
	m.StepsLeft = e
	return a
d:
	if b|l1 != 0 {
		c = a
		d = b
		goto a
	}
	g = a
	goto b
e:
	c = a
	d = b + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(h, uint32(a)+4))
	c = a + p<<2
	d = b
	goto a
h:
	k = f & 65535
	if uint32(k+-27) < 2 {
		goto n
	}
	if 1 < uint32(k+-15) {
		c = a
		d = b
		goto a
	}
	c = a + 4
	d = b
	goto a
f:
	if 9 < uint32(f&65534) {
		goto o
	}
	j = 0
p:
	c = a + j
	d = b
	goto a
o:
	j = 4
	goto p
n:
	c = a + 8
	d = b
	goto a
m:
	c = a
	d = b + -1
	goto a
l:
	q = int32(*(*uint8)(unsafe.Add(h, uint32(l)+uint32(_consts[176]))))
	n = c + q<<2
	o = d
	goto k
}
func Fn5535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, q, H, c, I, h, J, i, K, r, j, L, l, d, s, t int32
	var u, v, n, w, x, y, o, z, A, N, e, B, O, P, f, C int32
	var D, Q, E, g, F, G, R, k int32
	if l1 != 0 {
		goto e
	}
	p = -34
	if 15 < uint32(l0) {
		k = p
		goto c
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		goto f
	}
	if l0 == 10 {
		goto g
	}
	if l0 != 11 {
		k = p
		goto c
	}
	m.StepsLeft = a
	return 17
c:
	m.StepsLeft = a
	return k
h:
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = l1 + g
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[178]))))
	if G == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(G)
	g = g + 1
	goto i
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return E + 1
l:
	O = 0
	P = *(*int32)(unsafe.Add(b, _consts[177]))
	f = O
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = l1 + f
	D = int32(*(*uint8)(unsafe.Add(b, uint32(P+f))))
	if D == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(D)
	f = f + 1
	goto m
g:
	H = 0
	c = *(*int32)(unsafe.Add(b, _consts[177]))
	if c&3 == H {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I != 0 {
		goto o
	}
	B = c - c
p:
	E = B
	goto d
e:
	switch l0 {
	case 0:
		goto q
	case 1, 8, 13:
		goto r
	default:
		k = -34
		goto c
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto h
	case 12:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
f:
	m.StepsLeft = a
	return 4
z:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1088
	m.StepsLeft = a
	return 0
r:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return q
v:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 250
	m.StepsLeft = a
	return 0
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	m.StepsLeft = a
	return 0
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	m.StepsLeft = a
	return 0
s:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	m.StepsLeft = a
	return 0
x:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 20000000
	m.StepsLeft = a
	return 0
w:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	m.StepsLeft = a
	return 0
y:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a
	return 0
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a
	return 0
b:
	B = e - c
	goto p
a:
	s = d + -5
	t = d + -4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(b, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto A
	}
	y = v
	o = n
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N != 0 {
		y = A
		o = o + z
		goto B
	}
	e = A
	goto b
o:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		e = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		e = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
	goto a
C:
	E = f
	goto d
n:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(Q)
	goto C
D:
	k = g + 1
	goto c
j:
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(R)
	goto D
}
func Fn5543(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var aj, i, A, ak, d, b, al, g, am, an, ao, ap, aq, B, ar, C int32
	var D, as, E, at, F, G, au, H, I, av, aw, ax, ay, az, aA, J int32
	var j, e, c, aB, h, aC, aD, aE, aF, aG, K, aH, L, N, aI, O int32
	var aJ, P, Q, aK, R, S, aL, aM, aN, aO, aP, aQ, T, k, aR, U int32
	var aS, V, aT, v, l, aU, aV, n, aW, s, aX, t, aY, u, aZ, w int32
	var o, W, X, Y, Z, x, aa, ab, ac, y, ad, ae, a0, q, p, r int32
	var a1, af, ag, a2, a3, a4, z, ah, ai int32
	_ = aR
	aj = m.G0
	i = aj - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != 0 {
		ah = A
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = i + 8
	if b != 0 {
		goto k
	}
	j = 4
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = i + 12
	if c != 0 {
		goto l
	}
	k = 4
d:
	aR = base.B2i32(j < 0)
	if j < 0 {
		goto m
	}
	if -1 < k {
		goto n
	}
m:
	if j < 0 {
		goto o
	}
	U = k
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	m.StepsLeft = f - 1
	Fn6840(m, 0, 2, 8513089, i)
	a = m.M
	f = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	z = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	ah = z
j:
	m.G0 = i + 16
	m.StepsLeft = f
	return ah
k:
	if d == 0 {
		j = -51
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if al != 1346589253 {
		j = -31
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g&1 == 0 {
		j = -32
		goto c
	}
	switch int32(19) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 16:
		goto H
	case 17:
		goto I
	case 18:
		goto J
	case 19:
		goto K
	case 20:
		goto L
	case 21:
		goto M
	case 22:
		goto N
	case 23:
		goto O
	case 24:
		goto P
	case 25:
		goto Q
	case 26:
		goto R
	default:
		J = -34
	}
S:
	j = J
	goto c
h:
	j = -55
	goto c
a:
	J = 0
	goto S
N:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto a
L:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
I:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	goto a
J:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	goto a
H:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto a
G:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	goto a
F:
	I = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == -1 {
		goto h
	}
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>13) & 1
	goto a
C:
	G = 0
	if g&128 == G {
		H = G
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+92))
	H = au
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>7) & 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>10) & 1
	goto a
Q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == -1 {
		goto h
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>11) & 1
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>22) & 1
	goto a
P:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at<<3 + 88
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = g << 25 >> 31 & (d + 20)
	goto a
w:
	D = 0
	if g&16 == D {
		E = D
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+88))
	E = as
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
x:
	if g&16 != 0 {
		goto V
	}
	C = int32(uint32(g)>>8) & 2
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	goto a
R:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	goto a
M:
	B = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != -1 {
		goto a
	}
	goto h
v:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	goto a
u:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	goto a
t:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	goto a
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	goto a
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	goto a
V:
	C = 1
	goto W
l:
	if e == 0 {
		k = -51
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if aB != 1346589253 {
		k = -31
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h&1 == 0 {
		k = -32
		goto d
	}
	switch int32(18) {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 14:
		goto al
	case 15:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 22:
		goto at
	case 23:
		goto au
	case 24:
		goto av
	case 25:
		goto aw
	case 26:
		goto ax
	default:
		T = -34
	}
ay:
	k = T
	goto d
i:
	k = -55
	goto d
b:
	T = 0
	goto ay
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	goto b
ar:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
ao:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	goto b
ap:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	goto b
an:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	goto b
am:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	goto b
al:
	S = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == -1 {
		goto i
	}
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto b
ai:
	Q = 0
	if h&128 == Q {
		R = Q
		goto az
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+92))
	R = aK
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto b
aw:
	P = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == -1 {
		goto i
	}
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto b
av:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ<<3 + 88
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = h << 25 >> 31 & (e + 20)
	goto b
ac:
	N = 0
	if h&16 == N {
		O = N
		goto aA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+88))
	O = aI
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto b
ad:
	if h&16 != 0 {
		goto aB
	}
	L = int32(uint32(h)>>8) & 2
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto b
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto b
as:
	K = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != -1 {
		goto b
	}
	goto i
ab:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	goto b
aa:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	goto b
Z:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	goto b
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	goto b
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto b
aB:
	L = 1
	goto aC
n:
	m.StepsLeft = f - 1
	V = Fn5424(m, ak+1, 4)
	a = m.M
	f = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto g
	}
	v = l0
aD:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if v == 0 {
		z = V
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	n = l + 2
	if n&3 == 0 {
		o = n
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aW != 0 {
		goto aE
	}
	p = n - n
aF:
	m.StepsLeft = f - 1
	r = Fn5415(m, p&-8+24)
	a = m.M
	f = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	af = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ag = r + 16
	if p == af {
		goto aG
	}
	base.MemoryCopy(m, ag, n, p)
aG:
	*(*int32)(unsafe.Add(a, uint32(V+aU<<10+aV<<2))) = r
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+p))) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3 + a4
	v = v + -1
	goto aD
o:
	U = j
	goto p
g:
	m.StepsLeft = f
	return 0
f:
	p = q - n
	goto aF
e:
	W = o + -5
	X = o + -4
aH:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	Y = 4
	Z = W + Y
	x = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = x
		goto aH
	}
	ac = Z
	y = x
aI:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ad = 1
	ae = ac + ad
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a0 != 0 {
		ac = ae
		y = y + ad
		goto aI
	}
	q = ae
	goto f
aE:
	ai = 3
	s = l + ai
	if s&ai == 0 {
		o = s
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		q = s
		goto f
	}
	t = l + 4
	if t&3 == 0 {
		o = t
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		q = t
		goto f
	}
	u = l + 5
	if u&3 == 0 {
		o = u
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		q = u
		goto f
	}
	w = l + 6
	if w&3 != 0 {
		q = w
		goto f
	}
	o = w
	goto e
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, g, h, i, j, k, d, l, n, o, p, e, q, a, r, s int64
	var t, u, v, w, x, y int64
	var f, z int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(b, uint32(l0)))
	h = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	f = base.I32_wrap_i64(h) & 15
	if f == 0 {
		l = c
		n = g
	} else {
		z = f << 3
		i = *(*int64)(unsafe.Add(b, uint32(l1)))
		if uint32(f) < 9 {
			k = c
			d = int64(uint64(i) >> (uint(base.I64_extend_i32_u(64-z)) % 64))
		} else {
			j = int64(uint64(h) >> (uint(base.I64_extend_i32_u(128-z)) % 64))
			k = (int64(uint64(j*5545529020109919103)>>31)|j*5659660229084708864)*-8663945395140668459 ^ c
			d = i
		}
		l = k
		n = (int64(uint64(d*-8663945395140668459)>>33)|d*-8601547726154366976)*5545529020109919103 ^ g
	}
	o = base.I64_extend_i32_u(l2)
	p = l ^ o
	e = n ^ o + p
	q = e + p
	a = 33
	r = -49064778989728563
	s = (int64(uint64(q)>>(uint(a)%64)) ^ q) * r
	t = -4265267296055464877
	u = (int64(uint64(s)>>(uint(a)%64)) ^ s) * t
	v = int64(uint64(u)>>(uint(a)%64)) ^ u
	w = (int64(uint64(e)>>(uint(a)%64)) ^ e) * r
	x = (int64(uint64(w)>>(uint(a)%64)) ^ w) * t
	y = v + (int64(uint64(x)>>(uint(a)%64)) ^ x)
	*(*int64)(unsafe.Add(b, uint32(l3))) = y
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = y + v
	return
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, i, e, v, w, d, l, x, n, o, y, z, j int32
	var A, B, C, D, k, f, p, E, g, h, F, q, r, G, H, I int32
	var J, K, L, N, O int32
	_ = N
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = t * 24
	e = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&4 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != l0 {
		goto a
	}
g:
	if l1 == base.B2i32(l&16 == 0) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&16 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+32))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y + z<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 12 {
		k = j
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	f = B
i:
	if f == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 0 {
		goto a
	}
	if p != 10 {
		g = f
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = E + 8
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if q&65280 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&128 == 0 {
		goto k
	}
	if r&15 != 8 {
		goto l
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 11 {
		goto m
	}
	m.StepsLeft = b - 1
	J = Fn4814(m, c, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if J != 0 {
		goto c
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	N = Fn5226(m, L, w, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
a:
	i = i + -24
	e = e + 24
	goto f
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	f = k
	goto i
h:
	if o&512 != 0 {
		k = 0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+28))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C + (D+-32)&-16
	goto b
l:
	m.StepsLeft = b - 1
	Fn5099(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn6150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, g, p, q, h, r, d, i, e, s, t int32
	var j, u, v, w, x int32
	var y, z, A int64
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	if f != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[179]))
	if p == q {
		goto a
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if s&2 == 0 {
		goto h
	}
	if e != 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	m.StepsLeft = b - 1
	Fn5966(m, c+24, l1, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u&33554431 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
h:
	if e == 0 {
		goto c
	}
	goto d
j:
	z = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn5966(m, c+16, l1, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
i:
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn5966(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, i, j, u, v, k, w, c, x, l, n, y, z, g int32
	var A, B, C, D, h, d, o, E, e, f, F, p, q, G, H, I int32
	var J, K, L, N int32
	_ = K
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if i != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	if j == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	if u == v {
		goto b
	}
h:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8408976, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8412761, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8412761, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&16 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	g = y + z<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 12 {
		h = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	d = B
k:
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto e
	}
	if o != 10 {
		e = d
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E + 8
l:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if p&65280 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&128 == 0 {
		goto m
	}
	if q&15 != 8 {
		goto n
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I != 11 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	K = Fn4814(m, l1, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	d = h
	goto k
j:
	if n&512 != 0 {
		h = 0
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+28))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = C + (D+-32)&-16
	goto c
n:
	m.StepsLeft = b - 1
	Fn5099(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, i, t, u, v, w int32
	var j, e, x, y, z, A, B, C, D, E, F, k, f, G, H, I int32
	var J, K, L, N int32
	_, _ = C, L
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	if d != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[179]))
	if q == r {
		goto b
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
g:
	m.StepsLeft = b - 1
	u = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(w)+36))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		k = j
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn5949(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+320))
	m.StepsLeft = b - 1
	C = Fn5226(m, z, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = F
h:
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn5949(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+324))
	m.StepsLeft = b - 1
	L = Fn5226(m, I, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, c, h, s, t, i, u, v, w, x, j, y int32
	var k, l, z, A, f, B, C, d, g, D, n, E, F, G, H, I int32
	var J int32
	_ = I
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(r+-16)))
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[179]))
	if s == t {
		goto b
	}
h:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	v = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if x&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if j == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	k = *(*int32)(unsafe.Add(a, uint32(y+j)))
	if k == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto d
	}
i:
	m.StepsLeft = b - 1
	z = Fn3464(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
d:
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = C
	g = B * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if D == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if E&64 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	Fn6195(m, c, F, n, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn5241(m, H, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = d + 24
	g = g + -24
	goto j
c:
	f = c + 128
	goto d
}
func Fn6205(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, d, f, g, h, t, e, u, v, i, w, x, j, k int32
	var l, n, y, z, o, A, p, B, C, D, q, E, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s+-32)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 2 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn3420(m, h, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = f
	k = 0
	l = h
f:
	n = 0
	m.StepsLeft = b - 1
	Fn3421(m, j, l, n, n, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if d == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch z {
	case 0, 3:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+184))
	B = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[181]))
	if C == d {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, _consts[96])) = D
g:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn3369(m, l1, q, E, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = l0
	G = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = B
	goto b
e:
	if g == 0 {
		goto c
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 4 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	goto c
a:
	m.StepsLeft = b
	return
h:
	i = 1
	m.StepsLeft = b - 1
	w = Fn3446(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	j = 9
	k = e
	l = i
	goto f
d:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8502443, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6253(m *base.Module, l0 int32) int32 {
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
	if l&16777216 == 0 {
		goto g
	}
	n = c + 64
	q = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if uint32(q) < 1073741824 {
		goto h
	}
	m.StepsLeft = a - 1
	r = Fn121(m, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return c + 88
i:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if x != 7 {
		goto j
	}
	m.StepsLeft = a
	return c
g:
	if l&33554432 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	c = w + -64
	goto f
h:
	t = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if t != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn3113(m, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
j:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(y) < 1073741824 {
		e = i
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn118(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	j = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if A != 0 {
		k = j
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = B
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return k
c:
	g = f + 24
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(o) < 2 {
		k = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if J&64 != 0 {
		p = h
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = o + -1
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	p = K
l:
	m.StepsLeft = a - 1
	L = Fn5221(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = L
	k = g
	goto b
e:
	G = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if G != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn3113(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = e
	goto c
k:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(D) < 1073741824 {
		e = d
		goto e
	}
	m.StepsLeft = a - 1
	E = Fn121(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
	goto c
}
func Fn6317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, f, g, h, q, r, i, s, t, u, j, v, w, x int32
	var y, c, z, A, k, B, C, l, D, n, E, F, G, H, I, J int32
	var d, K, L, N, O int32
	_, _ = z, K
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8507004, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = l0 + 44
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	m.StepsLeft = b - 1
	Fn333(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5095(m, s+i*40+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	if u != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	if v == w {
		goto b
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	m.StepsLeft = b - 1
	z = Fn349(m, x, y, f, 8459903, 11, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	k = Fn5417(m, g, 40)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if n == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = 0
	m.StepsLeft = b - 1
	K = Fn349(m, I, J, l0+24, 8454075, 14, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(N)
	m.StepsLeft = b - 1
	Fn6318(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn6325(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn3462(m, u, 8568273, b)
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
	if x != 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(e+-88)))
	if k != 0 {
		goto f
	}
	l = 0
	m.StepsLeft = c - 1
	Fn5351(m, l, 8507004, l)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+-84)))
	if f <= y {
		j = f
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
f:
	n = k + j*40
	g = n + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o&65280 == 0 {
		d = g
		goto c
	}
	if o&255 != 10 {
		h = g
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		d = q
		goto c
	}
	h = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	d = h
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto a
}
func Fn6400(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, X, h, Y, A, Z, aa, ab, ac, ad, ae, af, ag int32
	var e, c, q, r, ah, i, B, j, ai, s, t, C, k, g, aj, D int32
	var E, ak, F, f, l, al, am, an, G, ao, H, ap, I, J, n, aq int32
	var ar, u, K, as, at, v, w, au, L, x, N, o, p, av, O, aw int32
	var ax, P, y, Q, z, R, S, T int32
	_, _ = af, as
	U = m.G0
	d = U - 32
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	m.StepsLeft = b - 1
	W = Fn3462(m, V, 8523688, d+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W == -1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(h+-48)))
	if Y != -1 {
		goto j
	}
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8507004, A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+-39))))
	if aa&1 != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 16
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	af = Fn3405(m, ae, ad, 8559127, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 47 < q {
		goto l
	}
	if q != 45 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((ah+-58)&255) < 246 {
		goto b
	}
l:
	i = c + 16
	B = d + 28
	j = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = base.B2i32(ai == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(i+s))))
	if uint32(r) < 2 {
		goto m
	}
	if t == 48 {
		f = j
		goto a
	}
m:
	C = r - s
	if 10 < C {
		f = j
		goto a
	}
	if t < 51 {
		goto n
	}
	if C == 10 {
		f = j
		goto a
	}
n:
	k = s + 1
	g = t + -48
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	if r != k {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj != 45 {
		goto q
	}
	D = 0
	if g+-1 < D {
		f = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - g
r:
	f = 1
a:
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al&4 == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(am) <= uint32(l) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = an + l<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ao != 0 {
		u = G
		goto g
	}
f:
	u = 0
g:
	S = u
t:
	if S != 0 {
		goto u
	}
	T = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto d
b:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != 0 {
		v = K
		goto w
	}
	m.StepsLeft = b - 1
	as = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = at
w:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w+(au|v)<<2)))
	if L == -1 {
		goto h
	}
	x = w + L
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if N == c {
		z = x
		goto i
	}
	o = x
	p = N
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if av != v {
		goto e
	}
	if p == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != aw {
		goto e
	}
	m.StepsLeft = b - 1
	ax = Fn7207(m, p+16, c+16, O)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		z = o
		goto i
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if P == -1 {
		goto h
	}
	y = w + P
	Q = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Q != c {
		o = y
		p = Q
		goto x
	}
	z = y
i:
	R = z
y:
	S = R
	goto t
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	F = (ak + -48) & 255
	if 9 < uint32(F) {
		f = j
		goto a
	}
	k = k + 1
	g = g*10 + F
	goto o
q:
	E = 0
	if g < E {
		f = E
		goto a
	}
	goto r
s:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = H + (ap|l)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto f
	}
	n = H + J
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != l {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar == 0 {
		u = n
		goto g
	}
A:
	I = n + 12
	goto z
h:
	R = 0
	goto y
u:
	T = 3
	goto v
}
func Fn6403(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, q, g, r, k, s, c, e, l, t, h, f, u int32
	var v, w, x, y, z, A, B, C, D, E, F, i, j int32
	_, _ = w, A
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	p = Fn3462(m, o, 8466404, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(g+-48)))
	if r != -1 {
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8507004, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 1
	if uint32(e) < uint32(int32(uint32(c)>>(uint(e)%32))&e+c&e+int32(uint32(c)>>2)&e+int32(uint32(c)>>3)&e) {
		goto g
	}
	l = 0
h:
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8525155, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	h = g + -40
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if c&1 != 0 {
		goto c
	}
	if f&1 == 0 {
		goto c
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	w = Fn3385(m, v, 8488753, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	l = -1
	goto h
c:
	if c&8 != 0 {
		goto d
	}
	if f&8 == 0 {
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	A = Fn3385(m, z, 8488703, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
d:
	if c&256 == 0 {
		i = c
		j = f
		goto e
	}
	if f&256 != 0 {
		i = c
		j = f
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	m.StepsLeft = b - 1
	Fn5254(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	i = F
	j = E
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = i&65535 | j&-65536
	goto b
}
func Fn6451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, c, I, p, J, f, K, L, N, g, O, P, Q, h, R int32
	var S, T, i, U, V, W, q, l, X, r, s, Y, t, Z, aa, u int32
	var v, w, n, ab, d, e, x, ac, o, y, z, ad, A, ae, B, C int32
	var j, D, k, E, F int32
	var af, ag int64
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (G-int32(uint32(H^-1)>>30)&1)<<4+136)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	base.MemoryFill(m, c, p, int32(88))
	if l1 == p {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	m.StepsLeft = b - 1
	f = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(L)
	N = 8316
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b - 1
	g = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(P)
	Q = 8224
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	m.StepsLeft = b - 1
	h = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(S)
	T = 11644
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	m.StepsLeft = b - 1
	i = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(V)
	W = 11612
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
d:
	l = c + 88
	m.StepsLeft = b - 1
	Fn3215(m, l, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == r {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if Y&2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if t == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[50]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+t)))
	u = aa
e:
	v = c + 120
	w = s << 4
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab == 1 {
		goto f
	}
	d = n
	e = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	ac = *(*int32)(unsafe.Add(a, uint32(d+x)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if z&65280 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
h:
	A = 12
	ae = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ae
	B = 16
	C = d + B
	if C != n+w {
		d = C
		e = e + B
		goto g
	}
b:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	u = l0 + 28
	goto e
f:
	j = n
	D = w
	k = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ag
	E = 16
	F = D + -16
	if F != 0 {
		j = j + E
		D = F
		k = k + E
		goto i
	}
	goto b
	goto b
}
func Fn6471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, g, t, j, u, c, v, w, h, i, k, l, e, f, x int32
	var n, o, y, d, z, A, p, B, C, q, D int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	if t != 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8499515, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	c = Fn6458(m, g+-4168)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	d = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		p = 6
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	if c == 0 {
		goto b
	}
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		d = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(k) <= uint32(i) {
		d = h
		goto c
	}
	l = i + 1
	e = k - l
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e == n {
		goto i
	}
	base.MemoryCopy(m, o, h+l+16, e)
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(y)
	goto h
}
func Fn6474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, O, c, P, s, Q, e, R, k, S, l, T, n, U, o, f int32
	var t, u, v, w, p, x, y, z, q, A, B, V, g, C, D, d int32
	var W, E, F, r, G, H, X, j, h, i, Y, I, J, Z, aa, ab int32
	var K, ac, ad, ae, L, af, ag int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[186])))
	if P != 0 {
		goto h
	}
	s = 0
	m.StepsLeft = a - 1
	Fn5351(m, s, 8499515, s)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	e = c + -4104
	if e&3 == 0 {
		f = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[187]))))
	if R != 0 {
		goto i
	}
	C = e - e
j:
	D = 0
	m.StepsLeft = a - 1
	d = Fn1434(m, e, C, D, D)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = d + 16
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	r = F
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto l
	}
	j = 0
m:
	if j == 0 {
		goto n
	}
	h = F + (j - E ^ -1)
	m.StepsLeft = a - 1
	i = Fn5415(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = h
	I = 0
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(i))) = 94489280513
	J = i + 16
	if h == I {
		goto o
	}
	base.MemoryCopy(m, J, j+1, h)
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(J+h))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if aa&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)))
	K = ab + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = K
	if K != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
n:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if ad&64 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)))
	L = ae + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = L
	if L != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(b, _consts[106]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = ag
	goto d
c:
	C = g - e
	goto j
b:
	t = f + -5
	u = f + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	p = u + v
	x = *(*int32)(unsafe.Add(b, uint32(p)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = p
		goto p
	}
	z = w
	q = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	V = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if V != 0 {
		z = B
		q = q + A
		goto q
	}
	g = B
	goto c
i:
	k = c + -4103
	if k&3 == 0 {
		f = k
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[188]))))
	if S == 0 {
		g = k
		goto c
	}
	l = c + -4102
	if l&3 == 0 {
		f = l
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[189]))))
	if T == 0 {
		g = l
		goto c
	}
	n = c + -4101
	if n&3 == 0 {
		f = n
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[190]))))
	if U == 0 {
		g = n
		goto c
	}
	o = c + -4100
	if o&3 != 0 {
		g = o
		goto c
	}
	f = o
	goto b
f:
	j = H
	goto m
l:
	G = r + -1
	H = G + E
	X = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if X != 46 {
		r = G
		goto k
	}
	goto f
	goto f
}
func Fn6475(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, e, w, x, y, z, n, A, d, B, j, f, o, p int32
	var g, q, k, C, D, r, E, s, F, h, i, G, H, t, I, J int32
	var u int32
	l = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	x = Fn3462(m, w, 8411084, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	if z != 0 {
		goto d
	}
	n = 0
	m.StepsLeft = b - 1
	Fn5351(m, n, 8499515, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn6458(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.B2i32(f != 0) & base.B2i32(uint32(f) < uint32(o))
	if p != 0 {
		goto f
	}
	g = j + 16
g:
	if p != 0 {
		goto h
	}
	q = 0
i:
	k = o + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		h = k
		i = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	r = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		h = k
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = k
	i = g
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn1434(m, i, h, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if J&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = F
	i = s + 16
	goto b
f:
	g = j + f + 17
	goto g
h:
	q = f ^ -1
	goto i
j:
	u = 6
	goto k
}
func Fn6586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn5243(m, l0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	if l2 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if i&65280 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
b:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = c
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	if l2 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if j&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	k = d
	goto f
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	goto c
}
func Fn6593(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, C, k, D, f, l, E, n, o, p, q, F, G, g int32
	var H, I, J, r, s, t, K, u, v, L, d, N, w, O, P, Q int32
	var h, x, y, z, R, i, A, S, e, T int32
	var U int64
	_ = P
	B = m.G0
	c = B - 16
	m.G0 = c
	j = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == j {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	n = f
	o = f
	p = j
	q = f
f:
	m.StepsLeft = b - 1
	Fn3421(m, p, o, 0, n, q)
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
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = G + -64
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	I = Fn6587(m, c+8, g, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	l = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto g
	}
	n = 18
	o = 1
	p = 9
	q = l
	goto f
a:
	m.StepsLeft = b
	return
h:
	r = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	t = Fn5198(m, g, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		v = t
		goto c
	}
j:
	d = 0
k:
	m.StepsLeft = b - 1
	Fn6589(m, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	w = 0
	O = *(*int32)(unsafe.Add(a, _consts[191]))
	m.StepsLeft = b - 1
	P = Fn3405(m, O, w, 8496615, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
	goto k
i:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	u = Fn5264(m, g, K)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto j
	}
	v = u
	goto c
l:
	h = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&65280 == 0 {
		e = h
		goto d
	}
	if x&255 != 10 {
		i = h
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if R == 0 {
		e = z
		goto d
	}
	i = z
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	e = i
d:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	goto b
}
func Fn6671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, p, H, I, J, d, j, K, L, N, u, O, v, P, w int32
	var x, k, Q, R, e, f, q, S, T, U, y, V, z, W, A, B int32
	var l, X, Y, g, h, r, Z, aa, ab, C, ac, D, ad, E, F, n int32
	var ae, af, i, ag, ah, ai, aj, ak, al, am, an, s, ao, ap, aq, o int32
	var t, ar, as, at, au, av int32
	_ = al
	G = m.G0
	c = G - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	I = Fn3462(m, H, 8470412, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K&4 == j {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(L) <= uint32(j) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = N + 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O != 0 {
		e = u
		goto e
	}
d:
	e = 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if S&4 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(T) <= uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = U + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if V != 0 {
		g = y
		goto g
	}
f:
	g = 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Z&4 == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aa) <= uint32(r) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = ab + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ac != 0 {
		i = C
		goto i
	}
h:
	i = 0
i:
	if e == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag != 4 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 7 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ai == 7 {
		goto m
	}
a:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[191]))
	m.StepsLeft = b - 1
	al = Fn3385(m, ak, 8516417, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + (P|j)<<2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto d
	}
	k = v + x
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Q != j {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if R == 0 {
		e = k
		goto e
	}
o:
	w = k + 12
	goto n
k:
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = z + (W|q)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto f
	}
	l = z + B
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != q {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Y == 0 {
		g = l
		goto g
	}
q:
	A = l + 12
	goto p
l:
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = D + (ad|r)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto h
	}
	n = D + F
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != r {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if af == 0 {
		i = n
		goto i
	}
s:
	E = n + 12
	goto r
m:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(p+-28))) = an
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	o = ap
	t = aq
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto u
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if ar == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+-40)))
	m.StepsLeft = b - 1
	Fn6642(m, as, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
v:
	o = o + (ao<<1&8 ^ 24)
	t = t + -1
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3471(m, p, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, f, w, n, x, y, z, A, o, h, i, B, C, D int32
	var p, j, c, E, q, r, F, G, d, e, k, H, I, J, K, L int32
	var s, N, O, P, l, Q, R, S, t, T int32
	_, _ = J, Q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn3115(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = g + -16
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	z = Fn5201(m, x+y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	o = 0
	h = o
	i = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if h < B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = 0
	j = C
	c = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E&4 == 0 {
		goto i
	}
	d = c
	e = p
	k = c + 16
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn5228(m, I, e, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if L == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
b:
	p = e
	j = j + -1
	c = k
	goto h
a:
	m.StepsLeft = b
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	l = P + i
	m.StepsLeft = b - 1
	Q = Fn5240(m, O, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if S == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
j:
	h = h + 1
	i = i + 16
	goto f
i:
	q = c + 24
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 12 {
		d = c
		e = r
		k = q
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G
	e = r
	k = q
	goto c
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, c, ad, n, ae, y, z, af, A, ag, ah, B, C, D, o int32
	var ai, e, f, E, aj, p, F, G, ak, H, al, I, J, i, K, j int32
	var L, N, q, am, an, ao, g, h, r, s, ap, O, aq, P, ar, as int32
	var Q, at, d, R, au, av, t, u, aw, S, v, T, k, l, ax, U int32
	var ay, az, V, w, W, x, X, Y, aA, aB, Z int32
	var aa, aC, aD int64
	_ = au
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (ab-int32(uint32(ac^-1)>>30)&1)<<4+64)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	n = c + 16
	m.StepsLeft = b - 1
	Fn3215(m, n, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == y {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if af&2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if A == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+A)))
	B = ah
h:
	C = c + 48
	D = z << 4
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == 1 {
		goto i
	}
	e = o
	f = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	aj = *(*int32)(unsafe.Add(a, uint32(e+E)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 8
	G = *(*int32)(unsafe.Add(a, uint32(e+F)))
	*(*int32)(unsafe.Add(a, uint32(f+F))) = G
	*(*int32)(unsafe.Add(a, uint32(f+E))) = aj
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if G&65280 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
k:
	H = 12
	al = *(*int32)(unsafe.Add(a, uint32(e+H)))
	*(*int32)(unsafe.Add(a, uint32(f+H))) = al
	I = 16
	J = e + I
	if J != o+D {
		e = J
		f = f + I
		goto j
	}
d:
	if l1 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+-16)))
	m.StepsLeft = b - 1
	Fn6689(m, c, q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+-12)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = an
	h = ao
	r = q << 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = O
	*(*int32)(unsafe.Add(a, uint32(h+4))) = ap
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if O&65280 == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
m:
	P = 16
	g = g + P
	h = h + P
	r = r + -16
	goto l
b:
	m.StepsLeft = b
	return 0
e:
	B = l0 + 28
	goto h
i:
	i = o
	K = D
	j = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aD
	L = 16
	N = K + -16
	if N != 0 {
		i = i + L
		K = N
		j = j + L
		goto n
	}
	goto d
a:
	ar = *(*int32)(unsafe.Add(a, _consts[192]))
	if l0 == ar {
		goto o
	}
	as = 0
	Q = l0 + 40
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	d = *(*int32)(unsafe.Add(a, uint32(at)+300))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R != 0 {
		t = R
		goto p
	}
	m.StepsLeft = b - 1
	au = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = av
p:
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(u+(aw|t)<<2)))
	if S == -1 {
		goto f
	}
	v = u + S
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if T == d {
		x = v
		goto g
	}
	k = v
	l = T
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != t {
		goto c
	}
	if l == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != ay {
		goto c
	}
	m.StepsLeft = b - 1
	az = Fn7207(m, l+16, d+16, U)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		x = k
		goto g
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == -1 {
		goto f
	}
	w = u + V
	W = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if W != d {
		k = w
		l = W
		goto q
	}
	x = w
g:
	X = x
r:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aB = *(*int32)(unsafe.Add(a, _consts[192]))
	if aA == aB {
		goto s
	}
	Z = Y
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
o:
	m.StepsLeft = b
	return n
f:
	X = 0
	goto r
s:
	Z = as
	goto t
}
func Fn6819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, c, l, n, o, A, p, f, B, C, q, D, E, g, F int32
	var G, r, H, I, s, t, u, v, w, x, y, J, d, h, K, L int32
	var i, N, O, P, j, e, Q, R, S, T, U, V, W, X, Y int32
	_ = X
	k = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = -3
	if uint32(n) < uint32(l+n) {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	v = o
	w = k
	x = p
	y = p
h:
	m.StepsLeft = b - 1
	Fn3421(m, v, w, 0, x, y)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if K != 8 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = L
e:
	e = j
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&64 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429411, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
n:
	if l == 1 {
		goto c
	}
	g = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto c
a:
	m.StepsLeft = b
	return
f:
	v = 9
	w = s
	x = t
	y = u
	goto h
m:
	q = 1
	m.StepsLeft = b - 1
	D = Fn3453(m, f, c+12, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto n
	}
	s = q
	t = 4
	u = f
	goto f
o:
	r = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, g, c+8, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	s = r
	t = 0
	u = g
	goto f
l:
	m.StepsLeft = b - 1
	T = Fn3467(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	X = Fn6820(m, l1, V, W, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
d:
	e = 0
	goto k
j:
	if h != 0 {
		j = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N != 1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O != 0 {
		j = 0
		goto e
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = P
	goto i
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, e, i, g, h, t, c, j, u, v, q, k, w, d int32
	var x, l, r int32
	var f, s int64
	if l3&1327360 != 0 {
		goto b
	}
	n = 3
	o = l3 & n
	if o == n {
		goto b
	}
	if o == 0 {
		goto b
	}
	if l3&16 == 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(b, _consts[4])) = 28
	m.StepsLeft = a
	return -1
f:
	if l2 == 0 {
		goto g
	}
	if l2&4 == 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(b, _consts[4])) = 28
	m.StepsLeft = a
	return -1
h:
	if l1 == 0 {
		*(*int32)(unsafe.Add(b, _consts[4])) = 28
		m.StepsLeft = a
		return -1
	}
	p = l1 + 24
	if !(uint32(l1) <= uint32(p)) {
		*(*int32)(unsafe.Add(b, _consts[4])) = 48
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	e = Fn7236(m, p)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[4])) = 48
		m.StepsLeft = a
		return -1
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l1
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(e))) = l2
	i = e + 24
	if l3&32 != 0 {
		goto i
	}
	g = l1
	h = i
	f = l5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = m.G0
	c = t - 48
	m.G0 = c
	if -1 < f {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 28
	d = -1
c:
	m.G0 = c + 48
	if -1 < d {
		goto l
	}
	x = *(*int32)(unsafe.Add(b, _consts[4]))
	if x == 27 {
		l = g
		r = h
		s = f
		goto d
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return i
i:
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, i, int32(0), l1)
	goto a
d:
	if l != 0 {
		g = l
		h = r
		f = s
		goto j
	}
	goto a
l:
	if d == 0 {
		goto a
	}
	l = g - d
	r = h + d
	s = f + base.I64_extend_i32_u(d)
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = h
	m.StepsLeft = a - 1
	j = Fn6956(m, l4, c+40, 1, f, c+36)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto m
	}
	if j != 76 {
		k = j
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn6952(m, l4, c+8)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		k = 76
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if v&2 != 0 {
		goto n
	}
	q = 8
o:
	k = q
e:
	*(*int32)(unsafe.Add(b, _consts[4])) = k
	d = -1
	goto c
m:
	w = *(*int32)(unsafe.Add(b, uint32(c)+36))
	d = w
	goto c
n:
	q = 70
	goto o
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, E, b, F, l, n, o, G, d, p, H, I, J, q, i int32
	var e, g, f, r, K, s, L, N, t, u, v, j, w, x, y, z int64
	var A, B, C, D, h int64
	k = l1
	E = m.G0
	b = E - 112
	m.G0 = b
	if 1 < uint32(k) {
		i = 28
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(k)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(l) {
		i = 28
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	if g < 0 {
		h = e
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	f = 0
	r = 1000000000
	o = b + 20
	G = m.G0
	d = G - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if g|int64(-9223372036854775807-1) != f {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
c:
	m.StepsLeft = c - 1
	Fn7264(m, d, r, f, g, f)
	a = m.M
	c = m.StepsLeft
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	m.G0 = d + 48
	t = -1
	u = 0
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = u - v&1
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if base.B2i32(j^v != u)|base.B2i32(H != 0) != 0 {
		h = t
		goto a
	}
	if j < 0 {
		h = t
		goto a
	}
	w = -1
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	y = x + base.I64_extend_i32_u(l)
	z = 0
	A = base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) + j
	B = z - A&1
	if B < z {
		goto f
	}
	C = y
g:
	if B^A != 0 {
		goto h
	}
	D = C
i:
	h = D
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	m.StepsLeft = c - 1
	I = Fn6975(m, b+64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (I|J)&65535 != 0 {
		goto j
	}
	q = 0
k:
	i = q
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return i
d:
	if uint64(g) < 2 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn7266(m, d+16, -1, 9223372036854775807, r, f)
	a = m.M
	c = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(d)+16))
	s = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if f == s {
		goto l
	}
	p = base.B2i32(uint64(s) < uint64(f))
m:
	if p != 0 {
		goto e
	}
	goto c
l:
	p = base.B2i32(uint64(K) < uint64(g))
	goto m
f:
	C = w
	goto g
h:
	D = w
	goto i
j:
	q = 58
	goto k
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, e, aj, ak, i, C, al, am, D, j, an, ao, ap, aq, E, f int32
	var ar, F, G, as, k, t, l, H, I, c, at, p, au, q, av, J int32
	var r, aw, u, g, K, L, N, O, v, P, Q, R, w, S, T, ax int32
	var n, d, U, x, y, z, V, W, X, Y, Z, A, s, ay, aa, ab int32
	var az, ac, ad, aA, o, h, ae, af, B, ag, ah int32
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[193])))
	if aj&1 != 0 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[193])))
	if ak&1 != 0 {
		goto d
	}
	i = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn6957(m, i, e+8)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto j
	}
	if C != 8 {
		goto e
	}
	al = 1
	*(*uint8)(unsafe.Add(b, _consts[193])) = uint8(al)
d:
	m.G0 = e + 16
	E = l0 + -1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = E + 1
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ar == 47 {
		E = f
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(b, _consts[194]))
	if G == F {
		goto l
	}
	as = *(*int32)(unsafe.Add(b, _consts[195]))
	k = F
	t = G
	l = -1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 3
	I = as + t<<(uint(H)%32)
	c = *(*int32)(unsafe.Add(b, uint32(I+-8)))
	if c&H == 0 {
		g = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if at != 0 {
		goto n
	}
	d = c - c
o:
	if l == -1 {
		goto p
	}
	if uint32(d) <= uint32(k) {
		o = k
		h = l
		goto c
	}
p:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if d != 0 {
		goto q
	}
	if U&255 != 47 {
		goto f
	}
q:
	x = 0
	if d == x {
		A = x
		goto g
	}
	y = f
	z = c
	V = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if W != X {
		goto s
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		y = y + Y
		z = z + Y
		V = Z
		goto r
	}
	A = x
g:
	if A != 0 {
		o = k
		h = l
		goto c
	}
	if d == 0 {
		ac = U
		goto t
	}
	s = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(c+-1+s))))
	if ay != 47 {
		ab = s
		goto v
	}
	aa = s + -1
	if aa != 0 {
		s = aa
		goto u
	}
	ab = 0
v:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(f+ab))))
	ac = az
t:
	ad = ac & 255
	if ad == 47 {
		goto f
	}
	if ad != 0 {
		o = k
		h = l
		goto c
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	aA = *(*int32)(unsafe.Add(b, uint32(I+-4)))
	o = d
	h = aA
c:
	ae = t + -1
	if ae != 0 {
		k = o
		t = ae
		l = h
		goto m
	}
	if h != -1 {
		goto w
	}
l:
	*(*int32)(unsafe.Add(b, _consts[4])) = 44
	m.StepsLeft = a
	return -1
h:
	m.StepsLeft = a - 1
	Fn7002(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a - 1
	Fn7002(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if am != 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	j = Fn7235(m, D+1)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	an = Fn6958(m, i, j, D)
	b = m.M
	a = m.StepsLeft
	if an != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ap = 0
	*(*uint8)(unsafe.Add(b, uint32(j+ao))) = uint8(ap)
	m.StepsLeft = a - 1
	aq = Fn7027(m, i, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7238(m, j)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto h
	}
x:
	i = i + 1
	goto i
w:
	af = f + o + -1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = af + 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ag == 47 {
		af = B
		goto y
	}
	if ag != 0 {
		goto z
	}
	ah = 8558067
A:
	*(*int32)(unsafe.Add(b, uint32(l2))) = ah
	m.StepsLeft = a
	return h
b:
	d = n - c
	goto o
a:
	K = g + -5
	L = g + -4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	v = L + N
	P = *(*int32)(unsafe.Add(b, uint32(v)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = v
		goto B
	}
	R = O
	w = v
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ax != 0 {
		R = T
		w = w + S
		goto C
	}
	n = T
	goto b
n:
	p = c + 1
	if p&3 == 0 {
		g = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if au == 0 {
		n = p
		goto b
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if av == 0 {
		n = q
		goto b
	}
	J = 3
	r = c + J
	if r&J == 0 {
		g = r
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aw == 0 {
		n = r
		goto b
	}
	u = c + 4
	if u&3 != 0 {
		n = u
		goto b
	}
	g = u
	goto a
s:
	A = W - X
	goto g
z:
	ah = B
	goto A
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, q, c, r, J, s, t, K, L, e, u, v, N, k, w, d int32
	var f, l, x, y, O, P, g, Q, z, i, R, A, B, C, D, S int32
	var E, T, n, U, h, F, G, H, V, j, o, W, p int32
	I = m.G0
	q = 16
	c = I - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = J - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = m.G0
	e = L - q
	m.G0 = e
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	m.StepsLeft = b - 1
	v = Fn6964(m, K, c, t, e+12)
	a = m.M
	b = m.StepsLeft
	if v == u {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = v
	k = -1
e:
	m.G0 = e + 16
	w = s + l2
	if k == w {
		goto a
	}
	d = k
	f = c
	l = t
	x = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < d {
		goto g
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | 32
	if l == 2 {
		p = y
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - P
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + W
	p = l2
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = N
	goto e
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto h
	}
	z = 0
i:
	i = f + z
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(g) < uint32(d) {
		goto j
	}
	A = 0
k:
	B = d - A
	*(*int32)(unsafe.Add(a, uint32(i))) = R + B
	if uint32(g) < uint32(d) {
		goto l
	}
	C = 4
m:
	D = f + C
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = S - B
	E = x - d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = l - Q
	U = m.G0
	h = U - 16
	m.G0 = h
	F = -1
	if F < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	j = F
c:
	m.G0 = h + 16
	if E != j {
		d = j
		f = i
		l = n
		x = E
		goto f
	}
	goto a
h:
	z = 8
	goto i
j:
	A = g
	goto k
l:
	C = 12
	goto m
n:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	m.StepsLeft = b - 1
	H = Fn6964(m, T, i, n, h+12)
	a = m.M
	b = m.StepsLeft
	if H != G {
		*(*int32)(unsafe.Add(a, _consts[4])) = H
		j = -1
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = V
	goto c
}
